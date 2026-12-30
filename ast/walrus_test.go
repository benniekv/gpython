// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the CPython 3.15 AST shape of the PEP 572 walrus operator:
// NamedExpr with target and value fields, a Store-context Name target, its
// Dump rendering, Walk coverage and its registered Python type.

package ast_test

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseWalrusExpr parses src in eval mode and returns its expression.
func parseWalrusExpr(t *testing.T, src string) ast.Expr {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Expression", src, mod)
	}
	return expr.Body
}

// TestWalrusASTShape checks that a parenthesized walrus expression produces a
// NamedExpr whose target is a Store-context Name and whose value is the
// right-hand expression, using CPython 3.15's field names.
func TestWalrusASTShape(t *testing.T) {
	body := parseWalrusExpr(t, "(x := 1)")
	named, ok := body.(*ast.NamedExpr)
	if !ok {
		t.Fatalf("body is %T, want *ast.NamedExpr", body)
	}
	target, ok := named.Target.(*ast.Name)
	if !ok {
		t.Fatalf("Target is %T, want *ast.Name", named.Target)
	}
	if target.Id != "x" {
		t.Errorf("Target.Id = %q, want %q", target.Id, "x")
	}
	if target.Ctx != ast.Store {
		t.Errorf("Target.Ctx = %v, want Store", target.Ctx)
	}
	value, ok := named.Value.(*ast.Num)
	if !ok {
		t.Fatalf("Value is %T, want *ast.Num", named.Value)
	}
	if value.N != pytypes.Int(1) {
		t.Errorf("Value.N = %v, want 1", value.N)
	}
	if got := named.Type().Name; got != "NamedExpr" {
		t.Errorf("NamedExpr Type name = %q, want %q", got, "NamedExpr")
	}
	if got := ast.Dump(named); got != "NamedExpr(target=Name(id='x', ctx=Store()), value=Num(n=1))" {
		t.Errorf("Dump(NamedExpr) = %q", got)
	}
}

// TestWalrusASTNested checks that NamedExpr nests as a value and appears in
// displays with the expected fields.
func TestWalrusASTNested(t *testing.T) {
	body := parseWalrusExpr(t, "(y := (z := 2))")
	outer, ok := body.(*ast.NamedExpr)
	if !ok {
		t.Fatalf("body is %T, want *ast.NamedExpr", body)
	}
	if name, ok := outer.Target.(*ast.Name); !ok || name.Id != "y" {
		t.Fatalf("outer Target = %#v, want Name(y)", outer.Target)
	}
	inner, ok := outer.Value.(*ast.NamedExpr)
	if !ok {
		t.Fatalf("outer Value is %T, want *ast.NamedExpr", outer.Value)
	}
	if name, ok := inner.Target.(*ast.Name); !ok || name.Id != "z" {
		t.Errorf("inner Target = %#v, want Name(z)", inner.Target)
	}
	if got := ast.Dump(inner); got != "NamedExpr(target=Name(id='z', ctx=Store()), value=Num(n=2))" {
		t.Errorf("Dump(inner) = %q", got)
	}

	list := parseWalrusExpr(t, "[y := 1]")
	if l, ok := list.(*ast.List); !ok || len(l.Elts) != 1 {
		t.Fatalf("[y := 1] body = %#v, want List with one element", list)
	}
}

// TestWalrusASTWalk checks that Walk visits NamedExpr and both its target and
// value, and visits the target before the value.
func TestWalrusASTWalk(t *testing.T) {
	body := parseWalrusExpr(t, "(x := 1)")
	var visited []string
	ast.Walk(body, func(node ast.Ast) bool {
		if node == nil {
			return false
		}
		visited = append(visited, node.Type().Name)
		return true
	})
	want := []string{"NamedExpr", "Name", "Num"}
	if len(visited) != len(want) {
		t.Fatalf("Walk visited %v, want %v", visited, want)
	}
	for i := range want {
		if visited[i] != want[i] {
			t.Errorf("Walk[%d] = %q, want %q", i, visited[i], want[i])
		}
	}
}
