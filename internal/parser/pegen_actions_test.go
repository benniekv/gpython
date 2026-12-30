// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file tests the action layer of Grammar/python.gram at the action
// boundary: token normalisation, literal decoding, starred expressions,
// assignment targets, argument lists, string concatenation, f-string
// helpers and the unsupported type-parameter alternative.

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// newActionParser returns a runtime parser over a few tokens with an
// AltSpan covering the first token, for calling actions directly.
func newActionParser() *pegenrt.Parser {
	p := pegenrt.New([]pegenrt.Token{
		{Kind: "NAME", Text: "x", Line: 2, Col: 5},
		{Kind: "NAME", Text: "y", Line: 2, Col: 7},
	})
	p.SetAltSpan(0, 1)
	return p
}

// TestActionExprFromToken checks that default-action tokens become the
// expression nodes the goyacc parser builds.
func TestActionExprFromToken(t *testing.T) {
	name := actExpr(pegenrt.Token{Kind: "NAME", Text: "x", Line: 1, Col: 3})
	n, ok := name.(*ast.Name)
	if !ok || n.Id != "x" || n.Ctx != ast.Load {
		t.Errorf("NAME token expression = %#v", name)
	}
	if n.GetLineno() != 1 || n.GetColOffset() != 2 {
		t.Errorf("NAME position = %d:%d, want 1:2", n.GetLineno(), n.GetColOffset())
	}

	num := actExpr(pegenrt.Token{Kind: "NUMBER", Text: "0x10", Line: 1, Col: 1})
	nn, ok := num.(*ast.Num)
	if !ok || nn.N != pytypes.Int(16) {
		t.Errorf("NUMBER token expression = %#v", num)
	}

	str := actExpr(pegenrt.Token{Kind: "STRING", Text: `b"a\nb"`, Line: 1, Col: 1})
	sb, ok := str.(*ast.Bytes)
	if !ok || string(sb.S) != "a\nb" {
		t.Errorf("STRING token expression = %#v", str)
	}

	if actExpr(nil) != nil {
		t.Error("nil binding did not normalise to nil")
	}
}

// TestActionStarredExpressions checks the starred-expression actions in both
// Load context (expression) and Store context (assignment target).
func TestActionStarredExpressions(t *testing.T) {
	p := newActionParser()
	lit := pegenrt.Token{Kind: "OP", Text: "*", Line: 1, Col: 1}
	val := &ast.Name{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1, ColOffset: 4}}, Id: "a", Ctx: ast.Load}

	got := actionStarExpression0(p, lit, val)
	star, ok := got.(*ast.Starred)
	if !ok || star.Ctx != ast.Load || star.Value != val {
		t.Fatalf("actionStarExpression0 = %#v", got)
	}

	target := actionStarTarget0(p, lit, actExpr(pegenrt.Token{Kind: "NAME", Text: "b", Line: 1, Col: 5}))
	starTarget, ok := target.(*ast.Starred)
	if !ok || starTarget.Ctx != ast.Store {
		t.Fatalf("actionStarTarget0 = %#v", target)
	}
	inner, ok := starTarget.Value.(*ast.Name)
	if !ok || inner.Ctx != ast.Store {
		t.Errorf("starred target value context = %#v", starTarget.Value)
	}
}

// TestActionAssignmentTargets checks that a tuple assignment target keeps
// every element, with Store context, and that a parenthesised target keeps
// its context.
func TestActionAssignmentTargets(t *testing.T) {
	p := newActionParser()
	a := actionStarAtom0(p, pegenrt.Token{Kind: "NAME", Text: "a", Line: 1, Col: 1}).(*ast.Name)
	b := actionStarAtom0(p, pegenrt.Token{Kind: "NAME", Text: "b", Line: 1, Col: 4}).(*ast.Name)
	got := actionStarTargets1(p, a, []any{b}, pegenrt.Token{Kind: "NEWLINE"})
	tup, ok := got.(*ast.Tuple)
	if !ok || tup.Ctx != ast.Store || len(tup.Elts) != 2 {
		t.Fatalf("actionStarTargets1 = %#v", got)
	}
	for i, e := range tup.Elts {
		n, ok := e.(*ast.Name)
		if !ok || n.Ctx != ast.Store {
			t.Errorf("element %d = %#v, want Name Store", i, e)
		}
	}
	if tup.Elts[0].(*ast.Name).Id != "a" || tup.Elts[1].(*ast.Name).Id != "b" {
		t.Errorf("tuple target names = %v", ast.Dump(tup))
	}

	paren := actionStarAtom1(p, pegenrt.Token{Kind: "OP", Text: "("}, a, pegenrt.Token{Kind: "OP", Text: ")"})
	pn, ok := paren.(*ast.Name)
	if !ok || pn.Ctx != ast.Store {
		t.Errorf("actionStarAtom1 = %#v", paren)
	}
}

// TestActionArguments checks the parameter-list builder: a positional-only
// parameter before '/', a positional parameter, a defaulted parameter and a
// keyword-only parameter with a default.
func TestActionArguments(t *testing.T) {
	p := newActionParser()
	mkArg := func(name string, line int, col int) *ast.Arg {
		return actionParam0(p, pegenrt.Token{Kind: "NAME", Text: name, Line: line, Col: col}, nil).(*ast.Arg)
	}
	one := &ast.Num{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1, ColOffset: 1}}, N: pytypes.Int(1)}
	two := &ast.Num{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1, ColOffset: 1}}, N: pytypes.Int(2)}
	notok := pegenrt.Token{}

	// def f(a, /, b, c=1, *args, d=2, **kw)
	slash := []any{mkArg("a", 1, 1)}
	noDefault := []any{mkArg("b", 1, 5)}
	pairC := actionParamWithDefault0(p, mkArg("c", 1, 8), one, notok, notok)
	kwPair := actionParamMaybeDefault0(p, mkArg("d", 1, 13), two, notok, notok)
	star := actionStarEtc1(p,
		pegenrt.Token{Kind: "OP", Text: "*"},
		mkArg("args", 1, 10),
		[]any{kwPair},
		mkArg("kw", 1, 17),
	)
	args := actionParameters0(p, slash, noDefault, []any{pairC}, star).(*ast.Arguments)
	if len(args.Posonlyargs) != 1 || args.Posonlyargs[0].Arg != "a" {
		t.Errorf("Posonlyargs = %#v", args.Posonlyargs)
	}
	if len(args.Args) != 2 || args.Args[0].Arg != "b" || args.Args[1].Arg != "c" {
		t.Errorf("Args = %#v", args.Args)
	}
	if len(args.Defaults) != 1 || args.Defaults[0].(*ast.Num).N != pytypes.Int(1) {
		t.Errorf("Defaults = %#v", args.Defaults)
	}
	if args.Vararg == nil || args.Vararg.Arg != "args" {
		t.Errorf("Vararg = %#v", args.Vararg)
	}
	if len(args.Kwonlyargs) != 1 || args.Kwonlyargs[0].Arg != "d" {
		t.Errorf("Kwonlyargs = %#v", args.Kwonlyargs)
	}
	if len(args.KwDefaults) != 1 || args.KwDefaults[0].(*ast.Num).N != pytypes.Int(2) {
		t.Errorf("KwDefaults = %#v", args.KwDefaults)
	}
	if args.Kwarg == nil || args.Kwarg.Arg != "kw" {
		t.Errorf("Kwarg = %#v", args.Kwarg)
	}

	empty := actionLambdef0(p, pegenrt.Token{Kind: "NAME", Text: "lambda"}, nil, pegenrt.Token{Kind: "OP", Text: ":"}, actExpr(pegenrt.Token{Kind: "NUMBER", Text: "1"})).(*ast.Lambda)
	if empty.Args == nil || len(empty.Args.Args) != 0 {
		t.Errorf("lambda with no params args = %#v", empty.Args)
	}
}

// TestActionCollectCallArgs checks the arguments/args builder: positional,
// starred and keyword arguments land in Args and Keywords in source order
// within each kind, and the class/primary actions copy them off the carrier.
func TestActionCollectCallArgs(t *testing.T) {
	p := newActionParser()
	x := actExpr(pegenrt.Token{Kind: "NAME", Text: "x", Line: 1, Col: 1})
	y := actExpr(pegenrt.Token{Kind: "NAME", Text: "y", Line: 1, Col: 2})
	lit := pegenrt.Token{Kind: "OP", Text: "="}
	starPair := actionKwargOrStarred2(p,
		actionStarredExpression1(p, pegenrt.Token{Kind: "OP", Text: "*"}, y))
	kwPair := actionKwargOrStarred1(p, pegenrt.Token{Kind: "NAME", Text: "k", Line: 1, Col: 3}, lit, x)
	call := actionArgs0(p, []any{x}, actionKwargs0(p, []any{kwPair}, pegenrt.Token{Kind: "OP", Text: ","}, []any{starPair})).(*ast.Call)
	if len(call.Args) != 2 || call.Args[1].(*ast.Starred).Value != y {
		t.Errorf("call Args = %v", ast.Dump(call))
	}
	if len(call.Keywords) != 1 || call.Keywords[0].Arg != "k" {
		t.Errorf("call Keywords = %#v", call.Keywords)
	}
}

// TestActionStringConcatenation checks adjacent literal folding, f-string
// piece flattening and the bytes/non-bytes error.
func TestActionStringConcatenation(t *testing.T) {
	p := newActionParser()
	a := &ast.Str{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: "ab"}
	b := &ast.Str{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: "cd"}
	joined := actionStrings1(p, []any{a, b})
	s, ok := joined.(*ast.Str)
	if !ok || string(s.S) != "abcd" {
		t.Fatalf("adjacent strings = %#v", joined)
	}
	if p.Err() != nil {
		t.Fatalf("adjacent strings error: %v", p.Err())
	}

	bs1 := &ast.Bytes{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: pytypes.Bytes("a")}
	bs2 := &ast.Bytes{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: pytypes.Bytes("b")}
	joined = actionStrings1(p, []any{bs1, bs2})
	if bb, ok := joined.(*ast.Bytes); !ok || string(bb.S) != "ab" {
		t.Errorf("adjacent bytes = %#v", joined)
	}

	// JoinedStr pieces flatten and adjacent constants fold.
	fv := &ast.FormattedValue{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, Value: &ast.Name{Id: "x"}, Conversion: -1}
	js := &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, Values: []ast.Expr{
		&ast.Str{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: "a"},
		fv,
	}}
	tail := &ast.Str{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, S: "b"}
	folded := actionStrings1(p, []any{js, tail})
	out, ok := folded.(*ast.JoinedStr)
	if !ok || len(out.Values) != 3 {
		t.Fatalf("joined concatenation = %#v", folded)
	}
	if fmtv, ok := out.Values[1].(*ast.FormattedValue); !ok || fmtv != fv {
		t.Errorf("FormattedValue was not kept in order: %#v", out.Values)
	}

	// Bytes cannot mix with strings.
	p2 := newActionParser()
	mixed := actionStrings1(p2, []any{a, bs1})
	if mixed != nil || p2.Err() == nil || !strings.Contains(p2.Err().Error(), "cannot mix bytes") {
		t.Errorf("mixed bytes result = %#v, err = %v", mixed, p2.Err())
	}
}

// TestActionFStringHelpers checks the f-string conversion, format-spec and
// replacement-field helpers directly.
func TestActionFStringHelpers(t *testing.T) {
	p := newActionParser()
	convTok := pegenrt.Token{Kind: "OP", Text: "!", Line: 1, Col: 4}
	convName := pegenrt.Token{Kind: "NAME", Text: "r", Line: 1, Col: 5}
	conv := actionFstringConversion0(p, convTok, convName)
	if meta, ok := conv.(*actResultTokenWithMetadata); !ok || meta.metadata != "!" {
		t.Fatalf("conversion metadata = %#v", conv)
	}

	specPieces := []any{
		actionFstringFormatSpec0(p, pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: "0", Line: 1, Col: 8}),
	}
	format := actionFstringFullFormatSpec0(p, pegenrt.Token{Kind: "OP", Text: ":", Line: 1, Col: 6}, specPieces)
	val := &ast.Name{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, Id: "x", Ctx: ast.Load}
	field := actionFstringReplacementField0(p,
		pegenrt.Token{Kind: "OP", Text: "{"},
		val,
		pegenrt.Token{},
		conv,
		format,
		pegenrt.Token{Kind: "OP", Text: "}"},
	)
	fv, ok := field.(*ast.FormattedValue)
	if !ok || fv.Conversion != int('r') || fv.FormatSpec == nil {
		t.Fatalf("formatted value = %#v", field)
	}
	spec, ok := fv.FormatSpec.(*ast.JoinedStr)
	if !ok || len(spec.Values) != 1 {
		t.Errorf("format spec = %#v", fv.FormatSpec)
	}

	decoded := actionFstringFormatSpec0(p, pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: `a\nb`})
	if s, ok := decoded.(*ast.Str); !ok || string(s.S) != "a\nb" {
		t.Errorf("decoded f-string constant = %#v", decoded)
	}
}

// TestActionTypeParamsUnsupported pins the recorded deviation: the ast
// package has no TypeVar/TypeAlias nodes yet, so type parameter actions
// report an error instead of building a node.
func TestActionTypeParamsUnsupported(t *testing.T) {
	p := newActionParser()
	got := actionTypeParams1(p, pegenrt.Token{Kind: "OP", Text: "["}, []any{}, pegenrt.Token{Kind: "OP", Text: "]"})
	if got != nil || p.Err() == nil || !strings.Contains(p.Err().Error(), "not supported") {
		t.Errorf("TypeParams1 = %#v, err = %v", got, p.Err())
	}
}

// TestActionAltSpanPosition checks that an action reads its ast position
// from the runtime AltSpan set by the generated parser.
func TestActionAltSpanPosition(t *testing.T) {
	p := newActionParser()
	pass := actionPassStmt0(p, pegenrt.Token{Kind: "NAME", Text: "pass", Line: 2, Col: 5})
	stmt, ok := pass.(*ast.Pass)
	if !ok {
		t.Fatalf("actionPassStmt0 = %#v", pass)
	}
	if stmt.GetLineno() != 2 || stmt.GetColOffset() != 4 {
		t.Errorf("Pass position = %d:%d, want 2:4", stmt.GetLineno(), stmt.GetColOffset())
	}
}
