// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file ports the error-message helpers of CPython 3.15's
// Parser/pegen_errors.c, Parser/pegen.h and Parser/action_helpers.c that the
// invalid_* rules of Grammar/python.gram call.  The raw error location is
// stored in pegenrt.SyntaxError the way CPython passes it to
// _PyPegen_raise_error_known_location (1-based line, byte offset), and
// Finalize turns it into the character offsets CPython reports.

import (
	"reflect"
	"strconv"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// actTargetsType is TARGETS_TYPE in pegen.h.
type actTargetsType int

// The target kinds _PyPegen_get_invalid_target distinguishes.
const (
	actStarTargets actTargetsType = iota
	actDelTargets
	actForTargets
)

// actIsNil reports whether v is nil, including a typed nil pointer.
func actIsNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		return rv.IsNil()
	}
	return false
}

// actSpan is the source range of a binding: its start and end positions and
// whether the end is known.
type actSpan struct {
	start  pegenrt.Position
	end    pegenrt.Position
	hasEnd bool
}

// actRange returns the source range of v, a token, AST node or nil.  For an
// AST node the end comes from the node-end table recorded by runPegenAction.
func actRange(p *pegenrt.Parser, v any) (actSpan, bool) {
	if actIsNil(v) {
		return actSpan{}, false
	}
	switch x := v.(type) {
	case pegenrt.Token:
		start, end, hasEnd := p.TokenRange(x)
		return actSpan{start: start, end: end, hasEnd: hasEnd}, true
	case ast.Ast:
		start := pegenrt.Position{Line: x.GetLineno(), Col: x.GetColOffset()}
		if start.Line == 0 {
			start.Line = 1
		}
		if end, ok := p.NodeEnd(v); ok {
			return actSpan{start: start, end: end, hasEnd: true}, true
		}
		return actSpan{start: start, end: start}, true
	}
	return actSpan{}, false
}

// actRangeOf returns the range of v, panicking never; a missing binding has
// no range.
func actRangeOf(p *pegenrt.Parser, v any) actSpan {
	sp, ok := actRange(p, v)
	if !ok {
		return actSpan{}
	}
	return sp
}

// actSetError records an error if the parser has no error yet and returns
// nil (the value a failed C action returns).
func actSetError(p *pegenrt.Parser, typ pegenrt.ErrType, line, col, endLine, endCol int, msg string) any {
	if p.Failed() {
		return nil
	}
	p.SetError(&pegenrt.SyntaxError{
		Type:    typ,
		Line:    line,
		Col:     col,
		EndLine: endLine,
		EndCol:  endCol,
		Message: msg,
	})
	return nil
}

// actRaiseAtToken is _PyPegen_raise_error with the fill/mark token
// selection: useMark false reports the last filled token, useMark true the
// current token at the mark, as RAISE_SYNTAX_ERROR and
// RAISE_SYNTAX_ERROR_ON_NEXT_TOKEN do.
func actRaiseAtToken(p *pegenrt.Parser, useMark bool, typ pegenrt.ErrType, msg string) any {
	if p.Failed() {
		return nil
	}
	tok, ok := p.ErrorToken(useMark)
	if !ok {
		return actSetError(p, typ, 0, 0, 0, -1, msg)
	}
	if tok.Kind == "ENDMARKER" {
		pos := p.EndmarkerErrorPosition(tok)
		return actSetError(p, typ, pos.Line, pos.Col, pos.Line, -1, msg)
	}
	start, end, hasEnd := p.TokenRange(tok)
	col := start.Col + 1
	endLine, endCol := end.Line, -1
	if hasEnd {
		endCol = end.Col + 1
	}
	return actSetError(p, typ, start.Line, col, endLine, endCol, msg)
}

// actRaiseSyntaxError is RAISE_SYNTAX_ERROR(msg).
func actRaiseSyntaxError(p *pegenrt.Parser, msg string) any {
	return actRaiseAtToken(p, false, pegenrt.SyntaxErr, msg)
}

// actRaiseSyntaxErrorNext is RAISE_SYNTAX_ERROR_ON_NEXT_TOKEN(msg).
func actRaiseSyntaxErrorNext(p *pegenrt.Parser, msg string) any {
	return actRaiseAtToken(p, true, pegenrt.SyntaxErr, msg)
}

// actRaiseIndentationError is RAISE_INDENTATION_ERROR(msg).
func actRaiseIndentationError(p *pegenrt.Parser, msg string) any {
	return actRaiseAtToken(p, false, pegenrt.IndentationErr, msg)
}

// actRaiseKnownLocation is RAISE_SYNTAX_ERROR_KNOWN_LOCATION(a, msg).
func actRaiseKnownLocation(p *pegenrt.Parser, typ pegenrt.ErrType, v any, msg string) any {
	if p.Failed() {
		return nil
	}
	sp := actRangeOf(p, v)
	col := sp.start.Col + 1
	endLine, endCol := sp.start.Line, -1
	if sp.hasEnd {
		endLine = sp.end.Line
		endCol = sp.end.Col + 1
	}
	return actSetError(p, typ, sp.start.Line, col, endLine, endCol, msg)
}

// actRaiseSyntaxErrorAt is RAISE_SYNTAX_ERROR_KNOWN_LOCATION(a, msg).
func actRaiseSyntaxErrorAt(p *pegenrt.Parser, v any, msg string) any {
	return actRaiseKnownLocation(p, pegenrt.SyntaxErr, v, msg)
}

// actRaiseKnownRange is RAISE_SYNTAX_ERROR_KNOWN_RANGE(a, b, msg): the error
// starts at a and ends at b.
func actRaiseKnownRange(p *pegenrt.Parser, typ pegenrt.ErrType, a, b any, msg string) any {
	if p.Failed() {
		return nil
	}
	sa := actRangeOf(p, a)
	sb := actRangeOf(p, b)
	col := sa.start.Col + 1
	endLine, endCol := sa.start.Line, -1
	if sb.start.Line != 0 {
		endLine = sb.start.Line
		endCol = sb.start.Col + 1
		if sb.hasEnd {
			endLine = sb.end.Line
			endCol = sb.end.Col + 1
		}
	} else if sa.hasEnd {
		endLine = sa.end.Line
		endCol = sa.end.Col + 1
	}
	return actSetError(p, typ, sa.start.Line, col, endLine, endCol, msg)
}

// actRaiseSyntaxErrorRange is RAISE_SYNTAX_ERROR_KNOWN_RANGE(a, b, msg).
func actRaiseSyntaxErrorRange(p *pegenrt.Parser, a, b any, msg string) any {
	return actRaiseKnownRange(p, pegenrt.SyntaxErr, a, b, msg)
}

// actRaiseStartingFrom is RAISE_SYNTAX_ERROR_STARTING_FROM(a, msg): the
// error starts at a and ends at the tokenizer cursor (CURRENT_POS).
func actRaiseStartingFrom(p *pegenrt.Parser, typ pegenrt.ErrType, v any, msg string) any {
	if p.Failed() {
		return nil
	}
	sp := actRangeOf(p, v)
	col := sp.start.Col + 1
	endLine, endCol := sp.start.Line, -1
	if cur, ok := p.CurrentEnd(); ok {
		endLine = cur.Line
		endCol = cur.Col
	}
	return actSetError(p, typ, sp.start.Line, col, endLine, endCol, msg)
}

// actRaiseSyntaxErrorStartingFrom is
// RAISE_SYNTAX_ERROR_STARTING_FROM(a, msg).
func actRaiseSyntaxErrorStartingFrom(p *pegenrt.Parser, v any, msg string) any {
	return actRaiseStartingFrom(p, pegenrt.SyntaxErr, v, msg)
}

// actIntString formats an integer for an error message without passing a
// variable format string to fmt.Sprintf.
func actIntString(n int) string {
	return strconv.Itoa(n)
}

// actGetExprName is _PyPegen_get_expr_name: the expression kind name CPython
// uses in messages such as "cannot assign to ...".
func actGetExprName(v any) string {
	switch x := v.(type) {
	case pegenrt.Token:
		switch x.Kind {
		case "NAME":
			return "name"
		default:
			return "literal"
		}
	case *ast.Attribute:
		return "attribute"
	case *ast.Subscript:
		return "subscript"
	case *ast.Starred:
		return "starred"
	case *ast.Name:
		return "name"
	case *ast.List:
		return "list"
	case *ast.Tuple:
		return "tuple"
	case *ast.Lambda:
		return "lambda"
	case *ast.Call:
		return "function call"
	case *ast.BoolOp, *ast.BinOp, *ast.UnaryOp:
		return "expression"
	case *ast.GeneratorExp:
		return "generator expression"
	case *ast.Yield, *ast.YieldFrom:
		return "yield expression"
	case *ast.ListComp:
		return "list comprehension"
	case *ast.SetComp:
		return "set comprehension"
	case *ast.DictComp:
		return "dict comprehension"
	case *ast.Dict:
		return "dict literal"
	case *ast.Set:
		return "set display"
	case *ast.JoinedStr, *ast.FormattedValue:
		return "f-string expression"
	case *ast.TemplateStr, *ast.Interpolation:
		return "t-string expression"
	case *ast.NameConstant:
		switch x.Value {
		case pytypes.None:
			return "None"
		case pytypes.True:
			return "True"
		case pytypes.False:
			return "False"
		}
		return "None"
	case *ast.Ellipsis:
		return "ellipsis"
	case *ast.Num, *ast.Str, *ast.Bytes:
		return "literal"
	case *ast.Compare:
		return "comparison"
	case *ast.IfExp:
		return "conditional expression"
	case *ast.NamedExpr:
		return "named expression"
	}
	return "expression"
}

// actInvalidTarget is _PyPegen_get_invalid_target: it returns the first node
// that is not a valid assignment/for/del target, or nil when e is valid.  A
// pegenrt.Token stands for the expression its default action passes through.
func actInvalidTarget(e any, targetsType actTargetsType) any {
	if actIsNil(e) {
		return nil
	}
	switch x := e.(type) {
	case pegenrt.Token:
		switch x.Kind {
		case "NAME":
			return nil
		default:
			return x
		}
	case *ast.List:
		for _, elt := range x.Elts {
			if bad := actInvalidTarget(elt, targetsType); bad != nil {
				return bad
			}
		}
		return nil
	case *ast.Tuple:
		for _, elt := range x.Elts {
			if bad := actInvalidTarget(elt, targetsType); bad != nil {
				return bad
			}
		}
		return nil
	case *ast.Starred:
		if targetsType == actDelTargets {
			return x
		}
		return actInvalidTarget(x.Value, targetsType)
	case *ast.Compare:
		if targetsType == actForTargets {
			if len(x.Ops) > 0 && x.Ops[0] == ast.In {
				return actInvalidTarget(x.Left, targetsType)
			}
			return nil
		}
		return x
	case *ast.Name, *ast.Subscript, *ast.Attribute:
		return nil
	}
	return e
}

// actRaiseInvalidTarget is _RAISE_SYNTAX_ERROR_INVALID_TARGET.
func actRaiseInvalidTarget(p *pegenrt.Parser, targetsType actTargetsType, e any) any {
	bad := actInvalidTarget(e, targetsType)
	if bad == nil {
		return nil
	}
	name := actGetExprName(bad)
	prefix := "cannot assign to "
	if targetsType == actDelTargets {
		prefix = "cannot delete "
	}
	return actRaiseSyntaxErrorAt(p, bad, prefix+name)
}

// actCheckLegacyStmt is _PyPegen_check_legacy_stmt: print and exec used as
// statements without parentheses.
func actCheckLegacyStmt(v any) bool {
	var name string
	switch x := v.(type) {
	case *ast.Name:
		name = string(x.Id)
	case pegenrt.Token:
		if x.Kind == "NAME" {
			name = x.Text
		}
	}
	return name == "print" || name == "exec"
}

// actRaiseMissingComma is _PyPegen_raise_error_for_missing_comma.
func actRaiseMissingComma(p *pegenrt.Parser, a, b any) any {
	if p.Failed() || actCheckLegacyStmt(a) {
		return nil
	}
	// Only inside parentheses or brackets (tokenizer level > 0).
	mark := p.Mark()
	if mark <= 0 || p.TokenLevel(mark-1) == 0 {
		return nil
	}
	sa := actRangeOf(p, a)
	sb := actRangeOf(p, b)
	msg := "invalid syntax. Perhaps you forgot a comma?"
	if sa.hasEnd && sa.end.Line > sa.start.Line {
		return actSetError(p, pegenrt.SyntaxErr, sa.end.Line, sa.start.Col+1,
			sa.end.Line, sa.end.Col+1, msg)
	}
	endLine, endCol := sa.start.Line, -1
	if sb.start.Line != 0 {
		endLine = sb.start.Line
		if sb.hasEnd {
			endLine = sb.end.Line
			endCol = sb.end.Col + 1
		}
	}
	return actSetError(p, pegenrt.SyntaxErr, sa.start.Line, sa.start.Col+1, endLine, endCol, msg)
}

// actArgumentsParsingError is _PyPegen_arguments_parsing_error.
func actArgumentsParsingError(p *pegenrt.Parser, e any) any {
	msg := "positional argument follows keyword argument"
	if call, ok := e.(*ast.Call); ok && call != nil {
		for _, kw := range call.Keywords {
			if kw != nil && kw.Arg == "" {
				msg = "positional argument follows keyword argument unpacking"
				break
			}
		}
	}
	return actRaiseSyntaxError(p, msg)
}

// actComprehensionItems normalises a binding holding comprehension values.
func actComprehensionItems(v any) []ast.Comprehension {
	return actComprehensionList(v)
}

// actLastComprehensionItem is _PyPegen_get_last_comprehension_item: the
// last if condition of the comprehension, or its iterable when there is none.
func actLastComprehensionItem(comp ast.Comprehension) ast.Expr {
	if len(comp.Ifs) > 0 {
		return comp.Ifs[len(comp.Ifs)-1]
	}
	return comp.Iter
}

// actNonparenGenexpInCall is _PyPegen_nonparen_genexp_in_call.
func actNonparenGenexpInCall(p *pegenrt.Parser, args any, comprehensions any) any {
	call, ok := args.(*ast.Call)
	if !ok || call == nil || len(call.Args) <= 1 {
		return nil
	}
	comps := actComprehensionItems(comprehensions)
	if len(comps) == 0 {
		return nil
	}
	last := actLastComprehensionItem(comps[len(comps)-1])
	if last == nil {
		return nil
	}
	return actRaiseSyntaxErrorRange(p, call.Args[len(call.Args)-1], last,
		"Generator expression must be parenthesized")
}

// actFirstItem is _PyPegen_seq_first_item for an expression or generic
// sequence binding.
func actFirstItem(v any) any {
	seq := actExprsAny(v)
	if len(seq) == 0 {
		return nil
	}
	return seq[0]
}

// actLastItem is _PyPegen_seq_last_item.
func actLastItem(v any) any {
	seq := actExprsAny(v)
	if len(seq) == 0 {
		return nil
	}
	return seq[len(seq)-1]
}

// actExprsAny returns v as a flat []any sequence without converting its
// elements.
func actExprsAny(v any) []any {
	switch x := v.(type) {
	case nil:
		return nil
	case []any:
		return x
	case []ast.Expr:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out
	case []ast.Stmt:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
		}
		return out
	case pegenrt.Token:
		return []any{x}
	}
	if !actIsNil(v) {
		if _, ok := v.(ast.Ast); ok {
			return []any{v}
		}
		if _, ok := v.(ast.Expr); ok {
			return []any{v}
		}
	}
	return []any{v}
}

// actTokensAdjacent is _PyPegen_tokens_are_adjacent.
func actTokensAdjacent(p *pegenrt.Parser, a, b any) bool {
	tokA, okA := a.(pegenrt.Token)
	tokB, okB := b.(pegenrt.Token)
	if !okA || !okB {
		return false
	}
	_, endA, hasEndA := p.TokenRange(tokA)
	startB, _, _ := p.TokenRange(tokB)
	return hasEndA && endA.Line == startB.Line && endA.Col == startB.Col
}

// actRaiseKvpairNoColon is the explicit RAISE_ERROR_KNOWN_LOCATION call of
// invalid_kvpair: it points at the last byte of the key expression with no
// range (CPython passes end_col_offset - 1 and does not adjust it for the
// end).
func actRaiseKvpairNoColon(p *pegenrt.Parser, a any) any {
	if p.Failed() {
		return nil
	}
	sp := actRangeOf(p, a)
	if !sp.hasEnd {
		return actRaiseSyntaxErrorAt(p, a, "':' expected after dictionary key")
	}
	return actSetError(p, pegenrt.SyntaxErr, sp.end.Line, sp.end.Col,
		sp.end.Line, 0, "':' expected after dictionary key")
}
