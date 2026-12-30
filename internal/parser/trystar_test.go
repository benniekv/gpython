// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 24 pegen action change: TryStmt3 builds an ast.TryStar
// and the ExceptStarBlock actions build ordinary ExceptHandler nodes from
// their shifted bindings (the `except_star_block` rule binds the `*` literal,
// so the expression and block indexes differ from except_block). CPython
// 3.15's parser error texts for the invalid try/except* forms are checked
// too.

package parser

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestParseTryStarForms checks the AST of the except* statement forms,
// including `as`, tuple expressions and else/finally.
func TestParseTryStarForms(t *testing.T) {
	for _, test := range []struct {
		src      string
		wantName string
		wantBody int
	}{
		{"try:\n    pass\nexcept* ValueError:\n    pass\n", "", 1},
		{"try:\n    pass\nexcept* ValueError as e:\n    pass\n", "e", 1},
		{"try:\n    pass\nexcept* (ValueError, TypeError) as e:\n    pass\nelse:\n    pass\nfinally:\n    pass\n", "e", 1},
		{"try:\n    pass\nexcept* A:\n    x = 1\nexcept* B:\n    y = 2\n", "", 1},
	} {
		mod, err := ParseString(test.src, pytypes.ExecMode)
		if err != nil {
			t.Errorf("ParseString(%q) failed: %v", test.src, err)
			continue
		}
		m := mod.(*ast.Module)
		ts, ok := m.Body[0].(*ast.TryStar)
		if !ok {
			t.Errorf("ParseString(%q) built %T, want *ast.TryStar", test.src, m.Body[0])
			continue
		}
		if len(ts.Handlers) == 0 {
			t.Errorf("ParseString(%q) has no handlers", test.src)
			continue
		}
		if got := string(ts.Handlers[0].Name); got != test.wantName {
			t.Errorf("ParseString(%q) handler name = %q, want %q", test.src, got, test.wantName)
		}
		if got := len(ts.Handlers[0].Body); got != test.wantBody {
			t.Errorf("ParseString(%q) handler body length = %d, want %d", test.src, got, test.wantBody)
		}
		if ts.Handlers[0].ExprType == nil {
			t.Errorf("ParseString(%q) handler has nil type", test.src)
		}
		if ts.Handlers[0].GetLineno() == 0 {
			t.Errorf("ParseString(%q) handler line number not set", test.src)
		}
	}
}

// TestParseTryStarElseFinally checks that else and finalbody land on TryStar.
func TestParseTryStarElseFinally(t *testing.T) {
	src := "try:\n    pass\nexcept* ValueError:\n    pass\nelse:\n    a\nfinally:\n    b\n"
	mod, err := ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	ts := mod.(*ast.Module).Body[0].(*ast.TryStar)
	if len(ts.Orelse) != 1 || len(ts.Finalbody) != 1 {
		t.Errorf("orelse/finalbody lengths = %d/%d, want 1/1", len(ts.Orelse), len(ts.Finalbody))
	}
}

// TestExceptStarBlockActionsDirect calls the three ExceptStarBlock actions
// directly with the binding order parser_gen.go uses, pinning the shifted
// indexes (expr at 2, name at 4, body at 4 or 6).
func TestExceptStarBlockActionsDirect(t *testing.T) {
	p := newActionParser()
	star := pegenrt.Token{Kind: "OP", Text: "*"}
	exceptTok := pegenrt.Token{Kind: "NAME", Text: "except"}
	colon := pegenrt.Token{Kind: "OP", Text: ":"}
	nameTok := pegenrt.Token{Kind: "NAME", Text: "e"}
	expr := &ast.Name{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 3, ColOffset: 9}}, Id: "ValueError", Ctx: ast.Load}
	body := []ast.Stmt{&ast.Pass{StmtBase: ast.StmtBase{Pos: ast.Pos{Lineno: 4}}}}

	h1, ok := actionExceptStarBlock1(p, exceptTok, star, expr, colon, body).(*ast.ExceptHandler)
	if !ok || h1.ExprType != expr || len(h1.Body) != 1 || h1.Name != "" {
		t.Errorf("ExceptStarBlock1 = %#v", h1)
	}
	h2, ok := actionExceptStarBlock2(p, exceptTok, star, expr, colon, nameTok, colon, body).(*ast.ExceptHandler)
	if !ok || h2.ExprType != expr || h2.Name != "e" || len(h2.Body) != 1 {
		t.Errorf("ExceptStarBlock2 = %#v", h2)
	}
	h3, ok := actionExceptStarBlock3(p, exceptTok, star, expr, colon, body).(*ast.ExceptHandler)
	if !ok || h3.ExprType != expr || len(h3.Body) != 1 || h3.Name != "" {
		t.Errorf("ExceptStarBlock3 = %#v", h3)
	}
}

// TestParseExceptStarErrors checks CPython 3.15's SyntaxError messages for
// bare except*, mixing except and except*, and the invalid name form.
func TestParseExceptStarErrors(t *testing.T) {
	for _, test := range []struct {
		src  string
		want string
	}{
		{"try:\n    pass\nexcept*:\n    pass\n", "expected one or more exception types"},
		{"try:\n    pass\nexcept ValueError:\n    pass\nexcept* ValueError:\n    pass\n",
			"cannot have both 'except' and 'except*' on the same 'try'"},
		{"try:\n    pass\nexcept* ValueError:\n    pass\nexcept ValueError:\n    pass\n",
			"cannot have both 'except' and 'except*' on the same 'try'"},
		{"try:\n    pass\nexcept* A, B as e:\n    pass\n",
			"multiple exception types must be parenthesized when using 'as'"},
	} {
		mod, err := ParseString(test.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded (%#v), want SyntaxError %q", test.src, mod, test.want)
			continue
		}
		if !strings.Contains(err.Error(), test.want) {
			t.Errorf("ParseString(%q) error = %q, want containing %q", test.src, err.Error(), test.want)
		}
	}
}
