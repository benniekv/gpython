// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file unit-tests the error helpers of pegen_errors.go and the
// invalid_* action dispatch of pegen_invalid_actions.go: expression names,
// invalid targets, token ranges and raise locations, the conditional actions
// that return NULL, the dispatch completeness over every Invalid* action
// entry point, and the two-pass fallback including the streaming path.

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// pegErrFields returns the compared fields of p's SyntaxError after Finalize,
// or ok=false when p has no error.
func pegErrFields(p *pegenrt.Parser, src string) (typ pegenrt.ErrType, msg string, line, col, endLine, endCol int, ok bool) {
	se, is := p.Err().(*pegenrt.SyntaxError)
	if !is {
		return 0, "", 0, 0, 0, 0, false
	}
	se.Finalize([]byte(src))
	return se.Type, se.Message, se.Line, se.Col, se.EndLine, se.EndCol, true
}

// TestActGetExprName checks the expression-kind names CPython puts in error
// messages.
func TestActGetExprName(t *testing.T) {
	nameConst := func(v pytypes.Object) *ast.NameConstant {
		return &ast.NameConstant{Value: v}
	}
	cases := []struct {
		v    any
		want string
	}{
		{pegenrt.Token{Kind: "NAME", Text: "x"}, "name"},
		{pegenrt.Token{Kind: "NUMBER", Text: "1"}, "literal"},
		{&ast.Name{Id: "x"}, "name"},
		{&ast.Attribute{Attr: "a"}, "attribute"},
		{&ast.Subscript{}, "subscript"},
		{&ast.Starred{}, "starred"},
		{&ast.List{}, "list"},
		{&ast.Tuple{}, "tuple"},
		{&ast.Lambda{}, "lambda"},
		{&ast.Call{}, "function call"},
		{&ast.BinOp{}, "expression"},
		{&ast.BoolOp{}, "expression"},
		{&ast.UnaryOp{}, "expression"},
		{&ast.GeneratorExp{}, "generator expression"},
		{&ast.Yield{}, "yield expression"},
		{&ast.YieldFrom{}, "yield expression"},
		{&ast.ListComp{}, "list comprehension"},
		{&ast.SetComp{}, "set comprehension"},
		{&ast.DictComp{}, "dict comprehension"},
		{&ast.Dict{}, "dict literal"},
		{&ast.Set{}, "set display"},
		{&ast.JoinedStr{}, "f-string expression"},
		{&ast.FormattedValue{}, "f-string expression"},
		{nameConst(pytypes.None), "None"},
		{nameConst(pytypes.True), "True"},
		{nameConst(pytypes.False), "False"},
		{&ast.Ellipsis{}, "ellipsis"},
		{&ast.Num{}, "literal"},
		{&ast.Str{}, "literal"},
		{&ast.Bytes{}, "literal"},
		{&ast.Compare{}, "comparison"},
		{&ast.IfExp{}, "conditional expression"},
		{&ast.NamedExpr{}, "named expression"},
	}
	for _, tc := range cases {
		if got := actGetExprName(tc.v); got != tc.want {
			t.Errorf("actGetExprName(%T) = %q, want %q", tc.v, got, tc.want)
		}
	}
}

// TestActInvalidTarget checks _PyPegen_get_invalid_target for the container
// and Starred/Compare cases of each target kind.
func TestActInvalidTarget(t *testing.T) {
	num := &ast.Num{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, N: pytypes.Int(1)}
	name := &ast.Name{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, Id: "x"}
	list := &ast.List{Elts: []ast.Expr{name, num}}
	got := actInvalidTarget(list, actStarTargets)
	if got != num {
		t.Errorf("list target invalid = %#v, want the Num element", got)
	}
	tup := &ast.Tuple{Elts: []ast.Expr{name}}
	if got := actInvalidTarget(tup, actStarTargets); got != nil {
		t.Errorf("tuple of names invalid = %#v, want nil", got)
	}
	star := &ast.Starred{Value: num}
	if got := actInvalidTarget(star, actStarTargets); got != num {
		t.Errorf("starred StarTargets invalid = %#v, want Num", got)
	}
	if got := actInvalidTarget(star, actDelTargets); got != star {
		t.Errorf("starred DelTargets invalid = %#v, want Starred", got)
	}
	cmpIn := &ast.Compare{Left: num, Ops: []ast.CmpOp{ast.In}}
	if got := actInvalidTarget(cmpIn, actForTargets); got != num {
		t.Errorf("for compare-in invalid = %#v, want Left Num", got)
	}
	cmpEq := &ast.Compare{Left: num, Ops: []ast.CmpOp{ast.Eq}}
	if got := actInvalidTarget(cmpEq, actForTargets); got != nil {
		t.Errorf("for compare-eq invalid = %#v, want nil", got)
	}
	if got := actInvalidTarget(pegenrt.Token{Kind: "NAME", Text: "x"}, actStarTargets); got != nil {
		t.Errorf("NAME token target invalid = %#v, want nil", got)
	}
	tokNum := pegenrt.Token{Kind: "NUMBER", Text: "1"}
	if got := actInvalidTarget(tokNum, actStarTargets); got != tokNum {
		t.Errorf("NUMBER token target invalid = %#v, want token", got)
	}
	if got := actInvalidTarget(&ast.Attribute{}, actStarTargets); got != nil {
		t.Errorf("attribute target invalid = %#v, want nil", got)
	}
}

// TestActRaiseHelpers checks the location and range selection of the RAISE_*
// helpers: fill vs current token, known location, known range, starting-from
// and the indentation error type.
func TestActRaiseHelpers(t *testing.T) {
	// RAISE_SYNTAX_ERROR uses the last filled token (tokens[fill-1]).
	src := "a b\n"
	p := pegenrt.New([]pegenrt.Token{
		{Kind: "NAME", Text: "a", Line: 1, Col: 1},
		{Kind: "NAME", Text: "b", Line: 1, Col: 3},
		{Kind: "NEWLINE", Line: 1, Col: 4},
	})
	p.SetSource([]byte(src))
	p.ExpectKind("NAME")
	if _, ok := p.ExpectLiteral("="); ok {
		t.Fatal("ExpectLiteral(=) matched b")
	}
	actRaiseSyntaxError(p, "boom")
	typ, msg, line, col, endLine, endCol, ok := pegErrFields(p, src)
	if !ok || typ != pegenrt.SyntaxErr || msg != "boom" || line != 1 || col != 3 || endLine != 1 || endCol != 4 {
		t.Errorf("RAISE_SYNTAX_ERROR = %v %q %d:%d-%d:%d ok=%v", typ, msg, line, col, endLine, endCol, ok)
	}

	// RAISE_SYNTAX_ERROR_ON_NEXT_TOKEN uses the token at the mark even when a
	// failed alternative filled further tokens.
	src = "a b c\n"
	q := pegenrt.New([]pegenrt.Token{
		{Kind: "NAME", Text: "a", Line: 1, Col: 1},
		{Kind: "NAME", Text: "b", Line: 1, Col: 3},
		{Kind: "NAME", Text: "c", Line: 1, Col: 5},
		{Kind: "NEWLINE", Line: 1, Col: 6},
	})
	q.SetSource([]byte(src))
	q.ExpectKind("NAME")
	mark := q.Mark()
	q.ExpectKind("NAME")
	q.ExpectKind("NAME")
	q.ExpectLiteral("=")
	q.Reset(mark)
	actRaiseSyntaxErrorNext(q, "next")
	_, msg, line, col, endLine, endCol, ok = pegErrFields(q, src)
	if !ok || msg != "next" || line != 1 || col != 3 || endLine != 1 || endCol != 4 {
		t.Errorf("ON_NEXT_TOKEN = %q %d:%d-%d:%d ok=%v, want b at 1:3-1:4", msg, line, col, endLine, endCol, ok)
	}

	// KNOWN_LOCATION and KNOWN_RANGE use the bound tokens' ranges.
	r := pegenrt.New(nil)
	r.SetSource([]byte("a + b\n"))
	tokA := pegenrt.Token{Kind: "NAME", Text: "a", Line: 1, Col: 1}
	tokB := pegenrt.Token{Kind: "NAME", Text: "b", Line: 1, Col: 5}
	actRaiseSyntaxErrorAt(r, tokA, "at")
	_, msg, line, col, endLine, endCol, _ = pegErrFields(r, "a + b\n")
	if msg != "at" || line != 1 || col != 1 || endLine != 1 || endCol != 2 {
		t.Errorf("KNOWN_LOCATION = %q %d:%d-%d:%d", msg, line, col, endLine, endCol)
	}
	rr := pegenrt.New(nil)
	rr.SetSource([]byte("a + b\n"))
	actRaiseSyntaxErrorRange(rr, tokA, tokB, "range")
	_, msg, line, col, endLine, endCol, _ = pegErrFields(rr, "a + b\n")
	if msg != "range" || line != 1 || col != 1 || endLine != 1 || endCol != 6 {
		t.Errorf("KNOWN_RANGE = %q %d:%d-%d:%d", msg, line, col, endLine, endCol)
	}

	// STARTING_FROM ends at the tokenizer cursor (last filled token end).
	s := pegenrt.New([]pegenrt.Token{
		{Kind: "NAME", Text: "import", Line: 1, Col: 1},
		{Kind: "NEWLINE", Line: 1, Col: 7},
	})
	s.SetSource([]byte("import\n"))
	s.ExpectKind("NAME")
	s.ExpectKind("NEWLINE")
	actRaiseSyntaxErrorStartingFrom(s, tokA, "did")
	_, msg, line, col, endLine, endCol, _ = pegErrFields(s, "import\n")
	if msg != "did" || line != 1 || col != 1 || endLine != 1 || endCol != 7 {
		t.Errorf("STARTING_FROM = %q %d:%d-%d:%d", msg, line, col, endLine, endCol)
	}

	// RAISE_INDENTATION_ERROR records IndentationError.
	ind := pegenrt.New([]pegenrt.Token{{Kind: "NAME", Text: "x", Line: 2, Col: 1}})
	ind.SetSource([]byte("if x:\npass\n"))
	ind.ExpectKind("NAME")
	actRaiseIndentationError(ind, "indent")
	typ, msg, line, _, _, _, _ = pegErrFields(ind, "if x:\npass\n")
	if typ != pegenrt.IndentationErr || msg != "indent" || line != 2 {
		t.Errorf("INDENTATION_ERROR = %v %q line %d", typ, msg, line)
	}
}

// TestActRaiseMissingComma checks the level>0 and legacy-statement guards of
// _PyPegen_raise_error_for_missing_comma.
func TestActRaiseMissingComma(t *testing.T) {
	// Inside parentheses: the range covers a through b.
	p := pegenrt.New([]pegenrt.Token{
		{Kind: "OP", Text: "(", Line: 1, Col: 1},
		{Kind: "NAME", Text: "a", Line: 1, Col: 2},
		{Kind: "NAME", Text: "b", Line: 1, Col: 4},
		{Kind: "OP", Text: ")", Line: 1, Col: 5},
	})
	src := "(a b)\n"
	p.SetSource([]byte(src))
	p.ExpectLiteral("(")
	a, _ := p.ExpectKind("NAME")
	b, _ := p.ExpectKind("NAME")
	actRaiseMissingComma(p, a, b)
	_, msg, line, col, endLine, endCol, ok := pegErrFields(p, src)
	if !ok || msg != "invalid syntax. Perhaps you forgot a comma?" ||
		line != 1 || col != 2 || endLine != 1 || endCol != 5 {
		t.Errorf("missing comma = %q %d:%d-%d:%d ok=%v", msg, line, col, endLine, endCol, ok)
	}

	// At level 0 the helper declines to raise (returns NULL without error).
	q := pegenrt.New([]pegenrt.Token{
		{Kind: "NAME", Text: "a", Line: 1, Col: 1},
		{Kind: "NAME", Text: "b", Line: 1, Col: 3},
	})
	q.ExpectKind("NAME")
	q.ExpectKind("NAME")
	ta := pegenrt.Token{Kind: "NAME", Text: "a", Line: 1, Col: 1}
	tb := pegenrt.Token{Kind: "NAME", Text: "b", Line: 1, Col: 3}
	if actRaiseMissingComma(q, ta, tb) != nil || q.Err() != nil {
		t.Errorf("level 0 missing comma raised %v", q.Err())
	}
	// A legacy print statement declines as well, even inside parentheses.
	r := pegenrt.New([]pegenrt.Token{
		{Kind: "OP", Text: "(", Line: 1, Col: 1},
		{Kind: "NAME", Text: "print", Line: 1, Col: 2},
		{Kind: "NAME", Text: "x", Line: 1, Col: 8},
	})
	r.ExpectLiteral("(")
	pa := pegenrt.Token{Kind: "NAME", Text: "print", Line: 1, Col: 2}
	px := pegenrt.Token{Kind: "NAME", Text: "x", Line: 1, Col: 8}
	if actRaiseMissingComma(r, pa, px) != nil || r.Err() != nil {
		t.Errorf("legacy missing comma raised %v", r.Err())
	}
}

// TestActTokensAdjacent checks _PyPegen_tokens_are_adjacent.
func TestActTokensAdjacent(t *testing.T) {
	p := pegenrt.New(nil)
	a := pegenrt.Token{Kind: "OP", Text: "<", Line: 1, Col: 1}
	b := pegenrt.Token{Kind: "OP", Text: ">", Line: 1, Col: 2}
	if !actTokensAdjacent(p, a, b) {
		t.Error("adjacent < > reported not adjacent")
	}
	c := pegenrt.Token{Kind: "OP", Text: ">", Line: 1, Col: 4}
	if actTokensAdjacent(p, a, c) {
		t.Error("spaced < > reported adjacent")
	}
	if actTokensAdjacent(p, a, "not a token") {
		t.Error("non-token reported adjacent")
	}
}

// TestActRaiseKvpairNoColon checks the explicit location of invalid_kvpair.
func TestActRaiseKvpairNoColon(t *testing.T) {
	src := "{a: 1, b}\n"
	p := pegenrt.New(nil)
	p.SetSource([]byte(src))
	b := pegenrt.Token{Kind: "NAME", Text: "b", Line: 1, Col: 8}
	actRaiseKvpairNoColon(p, b)
	_, msg, line, col, endLine, endCol, ok := pegErrFields(p, src)
	if !ok || msg != "':' expected after dictionary key" || line != 1 || col != 8 || endLine != 1 || endCol != 0 {
		t.Errorf("kvpair = %q %d:%d-%d:%d ok=%v", msg, line, col, endLine, endCol, ok)
	}
}

// TestInvalidRulesDispatchComplete checks that every Invalid* action entry
// point in pegen_action_names.go is handled by runPegenInvalidAction (none
// falls through to the generic unsupported action).
func TestInvalidRulesDispatchComplete(t *testing.T) {
	src, err := os.ReadFile("pegen_action_names.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`func action(Invalid[A-Za-z0-9]+)\(`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	if len(matches) == 0 {
		t.Fatal("no Invalid action entry points found")
	}
	for _, m := range matches {
		key := m[1]
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("runPegenInvalidAction(%s) panicked: %v", key, r)
				}
			}()
			if _, handled := runPegenInvalidAction(key, pegenrt.New(nil), nil); !handled {
				t.Errorf("runPegenInvalidAction(%s) not handled", key)
			}
		}()
	}
	if _, handled := runPegenInvalidAction("NotAnAction", pegenrt.New(nil), nil); handled {
		t.Error("unknown key reported handled")
	}
}

// TestInvalidRuleConditionalActions checks the actions that return NULL
// without an error when their guard does not apply.
func TestInvalidRuleConditionalActions(t *testing.T) {
	// Adjacent <> raises the != hint.
	p := pegenrt.New(nil)
	p.SetSource([]byte("a <> b\n"))
	lt := pegenrt.Token{Kind: "OP", Text: "<", Line: 1, Col: 3}
	gt := pegenrt.Token{Kind: "OP", Text: ">", Line: 1, Col: 4}
	if res, handled := runPegenInvalidAction("InvalidNoteq0", p, []any{lt, gt}); !handled || res != nil {
		t.Fatalf("InvalidNoteq0 adjacent = %v handled=%v", res, handled)
	}
	_, msg, _, _, _, _, _ := pegErrFields(p, "a <> b\n")
	if msg != "invalid syntax.  Maybe you meant '!=' instead of '<>'?" {
		t.Errorf("InvalidNoteq0 msg = %q", msg)
	}
	// Spaced < > declines without setting an error.
	q := pegenrt.New(nil)
	q.SetSource([]byte("a < > b\n"))
	gtSpaced := pegenrt.Token{Kind: "OP", Text: ">", Line: 1, Col: 5}
	if res, handled := runPegenInvalidAction("InvalidNoteq0", q, []any{lt, gtSpaced}); !handled || res != nil || q.Err() != nil {
		t.Errorf("InvalidNoteq0 spaced res=%v handled=%v err=%v", res, handled, q.Err())
	}
	// Non-legacy NAME declines.
	r := pegenrt.New(nil)
	r.SetSource([]byte("foo bar\n"))
	if res, handled := runPegenInvalidAction("InvalidLegacyExpression0", r,
		[]any{pegenrt.Token{Kind: "NAME", Text: "foo", Line: 1, Col: 1}, pegenrt.Token{Kind: "NAME", Text: "bar", Line: 1, Col: 5}}); !handled || res != nil || r.Err() != nil {
		t.Errorf("InvalidLegacyExpression0 nonlegacy res=%v handled=%v err=%v", res, handled, r.Err())
	}
	// Legacy print is recognized.
	if !actCheckLegacyStmt(pegenrt.Token{Kind: "NAME", Text: "print"}) ||
		!actCheckLegacyStmt(&ast.Name{Id: "exec"}) || actCheckLegacyStmt(&ast.Name{Id: "foo"}) {
		t.Error("actCheckLegacyStmt table mismatch")
	}
}

// TestPegErrorTwoPass checks the two-pass error protocol through ParsePegAST:
// a specific invalid_* error, the generic fallback at the furthest token,
// and the streaming path rebuilding a slice for the error pass.
func TestPegErrorTwoPass(t *testing.T) {
	_, _, ok, err := ParsePegAST([]byte("if x\n"))
	se, is := err.(*pegenrt.SyntaxError)
	if ok || !is || se.Message != "expected ':'" || se.Line != 1 || se.Col != 5 || se.EndCol != 6 {
		t.Errorf("if x: ok=%v err=%#v", ok, err)
	}
	_, _, ok, err = ParsePegAST([]byte("x =\n"))
	se, is = err.(*pegenrt.SyntaxError)
	if ok || !is || se.Message != "invalid syntax" || se.Line != 1 || se.Col != 4 || se.EndCol != 5 {
		t.Errorf("x =: ok=%v err=%#v", ok, err)
	}
	// The first structural pass still returns no error for a plain mismatch.
	if ok, _, perr := ParsePeg([]byte("x =\n")); ok || perr != nil {
		t.Errorf("ParsePeg invalid: ok=%v err=%v", ok, perr)
	}
	// A source above the pipeline threshold exercises the streaming first
	// pass; ParsePegAST rescans into a slice for the error pass.
	pad := strings.Repeat("x = 1\n", 12000)
	src := pad + "if x\n"
	_, _, ok, err = ParsePegAST([]byte(src))
	se, is = err.(*pegenrt.SyntaxError)
	if ok || !is || se.Message != "expected ':'" || se.Line != 12001 || se.Col != 5 || se.EndLine != 12001 || se.EndCol != 6 {
		t.Errorf("streaming two-pass: ok=%v err=%#v", ok, err)
	}
}
