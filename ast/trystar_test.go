// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 24 AST node: ast.TryStar mirrors CPython 3.15's
// TryStar(body, handlers, orelse, finalbody), has its own ASTType and is
// walked by ast.Walk like ast.Try. The handlers remain ordinary
// ExceptHandler nodes; the star-ness lives in the statement node.

package ast_test

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseTryStar parses src and returns its first statement as *ast.TryStar.
func parseTryStar(t *testing.T, src string) *ast.TryStar {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	m, ok := mod.(*ast.Module)
	if !ok || len(m.Body) == 0 {
		t.Fatalf("ParseString(%q) returned %#v, want a module with a statement", src, mod)
	}
	ts, ok := m.Body[0].(*ast.TryStar)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.TryStar", m.Body[0])
	}
	return ts
}

// TestTryStarASTShape checks TryStar's fields, Type name and Dump rendering
// against CPython 3.15's ast.dump for the same source.
func TestTryStarASTShape(t *testing.T) {
	ts := parseTryStar(t, "try:\n    x\nexcept* ValueError as e:\n    y\nelse:\n    z\nfinally:\n    w\n")
	if len(ts.Body) != 1 || len(ts.Handlers) != 1 || len(ts.Orelse) != 1 || len(ts.Finalbody) != 1 {
		t.Fatalf("TryStar field lengths = body %d handlers %d orelse %d finalbody %d, want 1 each",
			len(ts.Body), len(ts.Handlers), len(ts.Orelse), len(ts.Finalbody))
	}
	h := ts.Handlers[0]
	name, ok := h.ExprType.(*ast.Name)
	if !ok || name.Id != "ValueError" {
		t.Errorf("handler ExprType = %#v, want Name(ValueError)", h.ExprType)
	}
	if h.Name != "e" {
		t.Errorf("handler Name = %q, want %q", h.Name, "e")
	}
	if len(h.Body) != 1 {
		t.Errorf("handler Body length = %d, want 1", len(h.Body))
	}
	if got := ts.Type().Name; got != "TryStar" {
		t.Errorf("Type().Name = %q, want %q", got, "TryStar")
	}
	if ast.TryStarType.Name != "TryStar" {
		t.Errorf("TryStarType.Name = %q, want %q", ast.TryStarType.Name, "TryStar")
	}
	want := "TryStar(body=[Expr(value=Name(id='x', ctx=Load()))], " +
		"handlers=[ExceptHandler(type=Name(id='ValueError', ctx=Load()), name='e', " +
		"body=[Expr(value=Name(id='y', ctx=Load()))])], " +
		"orelse=[Expr(value=Name(id='z', ctx=Load()))], " +
		"finalbody=[Expr(value=Name(id='w', ctx=Load()))])"
	if got := ast.Dump(ts); got != want {
		t.Errorf("Dump(TryStar) = %q, want %q", got, want)
	}
}

// TestTryStarWalk checks that ast.Walk visits the body, handlers, orelse and
// finalbody of a TryStar like it does for ast.Try.
func TestTryStarWalk(t *testing.T) {
	ts := parseTryStar(t, "try:\n    x\nexcept* ValueError as e:\n    y\nelse:\n    z\nfinally:\n    w\n")
	var seen []string
	ast.Walk(ts, func(n ast.Ast) bool {
		switch node := n.(type) {
		case *ast.TryStar:
			seen = append(seen, "TryStar")
		case *ast.ExceptHandler:
			seen = append(seen, "ExceptHandler")
		case *ast.Name:
			seen = append(seen, string(node.Id))
		}
		return true
	})
	want := []string{"TryStar", "x", "ExceptHandler", "ValueError", "y", "z", "w"}
	if len(seen) != len(want) {
		t.Fatalf("Walk visited %v, want %v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("Walk[%d] = %q, want %q (all: %v)", i, seen[i], want[i], seen)
		}
	}
}

// TestTryStarTupleType checks that a parenthesised tuple in except* parses as
// one handler whose type is a Tuple, as CPython 3.15 does.
func TestTryStarTupleType(t *testing.T) {
	ts := parseTryStar(t, "try:\n    pass\nexcept* (ValueError, TypeError):\n    pass\n")
	tuple, ok := ts.Handlers[0].ExprType.(*ast.Tuple)
	if !ok || len(tuple.Elts) != 2 {
		t.Fatalf("handler type = %#v, want Tuple of 2 elements", ts.Handlers[0].ExprType)
	}
}
