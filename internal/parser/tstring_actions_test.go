// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// Tests for phase 31 (PEP 750 t-strings) error texts and positions and the
// t-string action helpers: CPython 3.15.2's measured SyntaxError contract, the
// debug-expression stripper and the TemplateStr/concatenation actions.

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestPegTStringErrors checks CPython 3.15.2's exact SyntaxError texts and
// positions for the invalid t-string forms.
func TestPegTStringErrors(t *testing.T) {
	cases := []struct {
		src  string
		want fpepError
	}{
		{`t"abc`, fpepError{"unterminated t-string literal (detected at line 1)", 1, 1, 1, 1}},
		{`t"""abc`, fpepError{"unterminated triple-quoted t-string literal (detected at line 1)", 1, 1, 1, 1}},
		{`t"}"`, fpepError{"t-string: single '}' is not allowed", 1, 3, 1, 3}},
		{`t"{}"`, fpepError{"t-string: valid expression required before '}'", 1, 4, 1, 5}},
		{`t"{x"`, fpepError{"t-string: expecting '}'", 1, 5, 1, 5}},
		{`t"{"`, fpepError{"t-string: expecting '}'", 1, 4, 1, 4}},
		{`t"{{{"`, fpepError{"t-string: expecting '}'", 1, 6, 1, 6}},
		{`t"{x!}"`, fpepError{"t-string: missing conversion character", 1, 6, 1, 7}},
		{`t"{x! r}"`, fpepError{"t-string: conversion type must come right after the exclamation mark", 1, 5, 1, 8}},
		{`t"{x!rs}"`, fpepError{"t-string: invalid conversion character 'rs': expected 's', 'r', or 'a'", 1, 6, 1, 8}},
		{`t"{x!1}"`, fpepError{"t-string: invalid conversion character", 1, 6, 1, 7}},
		{`t"{!r}"`, fpepError{"t-string: valid expression required before '!'", 1, 4, 1, 5}},
		{`t"{:}"`, fpepError{"t-string: valid expression required before ':'", 1, 4, 1, 5}},
		{`t"{=}"`, fpepError{"t-string: valid expression required before '='", 1, 4, 1, 5}},
		{`t"{x!r!s}"`, fpepError{"t-string: expecting ':' or '}'", 1, 7, 1, 8}},
		{`t"{lambda x: x}"`, fpepError{"t-string: lambda expressions are not allowed without parentheses", 1, 4, 1, 13}},
		{`t"{1 +}"`, fpepError{"t-string: expecting '=', or '!', or ':', or '}'", 1, 6, 1, 7}},
		{`t"{-=}"`, fpepError{"t-string: expecting a valid expression after '{'", 1, 4, 1, 6}},
		{`t"{x:{w}"`, fpepError{"t-string: expecting '}', or format specs", 1, 9, 1, 10}},
		{`t"{x:{{}}"`, fpepError{"t-string: expecting '}', or format specs", 1, 6, 1, 6}},
		{`t"{x:{w"`, fpepError{"t-string: expecting '}'", 1, 8, 1, 8}},
		{`t"{x'}"`, fpepError{"unterminated string literal (detected at line 1)", 1, 5, 1, 5}},
		{"t\"{x:>\n}\"", fpepError{"t-string: newlines are not allowed in format specifiers for single quoted t-strings", 1, 7, 1, 7}},
		{"t\"{x:\n}\"", fpepError{"t-string: newlines are not allowed in format specifiers for single quoted t-strings", 1, 6, 1, 6}},
		{`t"{x)]}"`, fpepError{"t-string: unmatched ')'", 1, 5, 1, 5}},
		{`t"{x(}"`, fpepError{"closing parenthesis '}' does not match opening parenthesis '('", 1, 6, 1, 6}},
		{`t"{x[}"`, fpepError{"closing parenthesis '}' does not match opening parenthesis '['", 1, 6, 1, 6}},
		{`t"a{`, fpepError{"'{' was never closed", 1, 4, 1, 0}},
		{`t"{x # comment}"`, fpepError{"'{' was never closed", 1, 3, 1, 0}},
		{`t"{x:{w:{p:{q}}}}"`, fpepError{"t-string: expressions nested too deeply", 1, 11, 1, 11}},
		{"t\"{x:>\"}\"", fpepError{"unterminated string literal (detected at line 1)", 1, 9, 1, 9}},
		{"t\"{x:\"}\"", fpepError{"unterminated string literal (detected at line 1)", 1, 8, 1, 8}},
		{`t"a" "b"`, fpepError{"cannot mix t-string literals with string or bytes literals", 1, 1, 1, 9}},
		{`t"a" f"b"`, fpepError{"cannot mix t-string literals with string or bytes literals", 1, 1, 1, 10}},
		{`f"a" t"b"`, fpepError{"cannot mix t-string literals with string or bytes literals", 1, 1, 1, 10}},
		{`t"a" b"b"`, fpepError{"cannot mix t-string literals with string or bytes literals", 1, 1, 1, 10}},
		{`t"a" t"b" "c"`, fpepError{"cannot mix t-string literals with string or bytes literals", 1, 6, 1, 14}},
		{`T"{x"`, fpepError{"t-string: expecting '}'", 1, 5, 1, 5}},
		{`T"}"`, fpepError{"t-string: single '}' is not allowed", 1, 3, 1, 3}},
		{`TR"{x"`, fpepError{"t-string: expecting '}'", 1, 6, 1, 6}},
		{`rt"{x"`, fpepError{"t-string: expecting '}'", 1, 6, 1, 6}},
		{"t\"{x'}\"", fpepError{"unterminated string literal (detected at line 1)", 1, 5, 1, 5}},
	}
	for _, test := range cases {
		fpepCheckError(t, test.src, test.want)
	}
}

// TestStripInterpolationDebugExpr checks the debug-expression stripper's edge
// cases: no '=', trailing whitespace and line continuations, Unicode
// whitespace and the ASCII separators CPython treats as whitespace.
func TestStripInterpolationDebugExpr(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"x", "x"},
		{"x=", "x"},
		{"x= ", "x"},
		{"x =\n", "x "},
		{"x= \n", "x"},
		{"x=\\\n", "x"},
		{"=\n", ""},
		{"", ""},
		{"x=\u00a0", "x"},
		{"x=\x1c", "x"},
		{"x =", "x "},
		{"=x", "=x"},
	}
	for _, test := range cases {
		if got := stripInterpolationDebugExpr(test.in); got != test.want {
			t.Errorf("stripInterpolationDebugExpr(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

// TestActTemplateStrDecode covers actTemplateStr's decode and flatten paths
// directly: a nil entry, an empty piece and a piece that decodes to nothing.
func TestActTemplateStrDecode(t *testing.T) {
	start := tstringStartToken(`t"`)
	piece := &ast.Str{S: "a"}
	got := actTemplateStr(start, []ast.Expr{piece, nil, &ast.Str{S: ""}})
	tstr, ok := got.(*ast.TemplateStr)
	if !ok {
		t.Fatalf("actTemplateStr = %T, want *ast.TemplateStr", got)
	}
	if len(tstr.Values) != 1 || string(tstr.Values[0].(*ast.Str).S) != "a" {
		t.Errorf("actTemplateStr values = %#v, want one 'a'", tstr.Values)
	}
	raw := actTemplateStr(tstringStartToken(`tr"`), []ast.Expr{&ast.Str{S: `\n`}})
	if got := string(raw.(*ast.TemplateStr).Values[0].(*ast.Str).S); got != `\n` {
		t.Errorf("raw actTemplateStr = %q, want backslash-n", got)
	}
	// A line-continuation escape decodes to the empty string and is dropped.
	dropped := actTemplateStr(tstringStartToken(`t"`), []ast.Expr{&ast.Str{S: "\\\n"}})
	if got := dropped.(*ast.TemplateStr); len(got.Values) != 0 {
		t.Errorf("empty decode actTemplateStr = %#v, want no values", got.Values)
	}
	// A debug JoinedStr wrapper is flattened and a non-literal value kept.
	debug := &ast.JoinedStr{Values: []ast.Expr{&ast.Str{S: "x="}, &ast.Interpolation{Str: "x"}}}
	flattened := actTemplateStr(tstringStartToken(`t"`), []ast.Expr{debug})
	if got := flattened.(*ast.TemplateStr); len(got.Values) != 2 {
		t.Errorf("debug wrapper actTemplateStr values = %#v, want 2", got.Values)
	}
	num := &ast.Num{N: pytypes.Int(1)}
	kept := actTemplateStr(tstringStartToken(`t"`), []ast.Expr{num})
	if got := kept.(*ast.TemplateStr); len(got.Values) != 1 || got.Values[0] != num {
		t.Errorf("non-literal actTemplateStr values = %#v, want the Num", got.Values)
	}
}

// TestActConcatenateTStrings covers the JoinedStr, non-literal and empty-piece
// branches of the adjacent t-string concatenation action.
func TestActConcatenateTStrings(t *testing.T) {
	joined := &ast.JoinedStr{Values: []ast.Expr{&ast.Str{S: "a"}}}
	num := &ast.Num{N: pytypes.Int(1)}
	first := &ast.TemplateStr{Values: []ast.Expr{&ast.Str{S: ""}}}
	got := actConcatenateTStrings(nil, []ast.Expr{
		joined, num, first, &ast.TemplateStr{Values: []ast.Expr{&ast.Str{S: "b"}, &ast.Str{S: "c"}}},
	}, ast.Pos{Lineno: 1, ColOffset: 2})
	tstr, ok := got.(*ast.TemplateStr)
	if !ok {
		t.Fatalf("actConcatenateTStrings = %T, want *ast.TemplateStr", got)
	}
	if len(tstr.Values) != 3 {
		t.Fatalf("values = %#v, want [Str 'a', Num, Str 'bc']", tstr.Values)
	}
	if got := string(tstr.Values[0].(*ast.Str).S); got != "a" {
		t.Errorf("values[0] = %q, want a", got)
	}
	if tstr.Values[1] != num {
		t.Errorf("values[1] = %#v, want the Num", tstr.Values[1])
	}
	if got := string(tstr.Values[2].(*ast.Str).S); got != "bc" {
		t.Errorf("values[2] = %q, want bc", got)
	}
	if tstr.Pos.Lineno != 1 || tstr.Pos.ColOffset != 2 {
		t.Errorf("pos = %d:%d, want 1:2", tstr.Pos.Lineno, tstr.Pos.ColOffset)
	}
}
