// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the CPython 3.15 AST shape of PEP 448 general unpacking:
// a call's * argument is a Starred in Args and its ** argument is a Keyword
// with an empty Arg, a dict display's ** entry has a nil key, and class
// bases use the same Starred/Keyword shape.

package ast_test

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parsePep448 parses src in exec mode and returns the module AST.
func parsePep448(t *testing.T, src string) *ast.Module {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	m, ok := mod.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Module", src, mod)
	}
	return m
}

// firstExpr returns the first expression statement's value in mod.
func firstExpr(t *testing.T, mod *ast.Module) ast.Expr {
	t.Helper()
	if len(mod.Body) == 0 {
		t.Fatal("module has no statements")
	}
	stmt, ok := mod.Body[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.ExprStmt", mod.Body[0])
	}
	return stmt.Value
}

// TestPep448CallShape checks that a call's args and keywords carry Starred
// and an empty-Arg Keyword, matching CPython 3.15.
func TestPep448CallShape(t *testing.T) {
	expr := firstExpr(t, parsePep448(t, "f(1, *a, 2, *b, x=3, **d, **e)"))
	call, ok := expr.(*ast.Call)
	if !ok {
		t.Fatalf("expression is %T, want *ast.Call", expr)
	}
	if _, ok := call.Func.(*ast.Name); !ok {
		t.Fatalf("Call.Func is %T, want *ast.Name", call.Func)
	}
	if len(call.Args) != 4 {
		t.Fatalf("Call.Args has %d items, want 4", len(call.Args))
	}
	if _, ok := call.Args[0].(*ast.Num); !ok {
		t.Errorf("Args[0] is %T, want *ast.Num", call.Args[0])
	}
	star, ok := call.Args[1].(*ast.Starred)
	if !ok {
		t.Fatalf("Args[1] is %T, want *ast.Starred", call.Args[1])
	}
	if name, ok := star.Value.(*ast.Name); !ok || name.Id != "a" || star.Ctx != ast.Load {
		t.Errorf("Args[1] = %#v, want Starred(Name(a), Load)", star)
	}
	if _, ok := call.Args[2].(*ast.Num); !ok {
		t.Errorf("Args[2] is %T, want *ast.Num", call.Args[2])
	}
	if _, ok := call.Args[3].(*ast.Starred); !ok {
		t.Errorf("Args[3] is %T, want *ast.Starred", call.Args[3])
	}
	if len(call.Keywords) != 3 {
		t.Fatalf("Call.Keywords has %d items, want 3", len(call.Keywords))
	}
	if kw := call.Keywords[0]; kw.Arg != "x" {
		t.Errorf("Keywords[0].Arg = %q, want %q", kw.Arg, "x")
	}
	for i, want := range []string{"d", "e"} {
		kw := call.Keywords[i+1]
		if kw.Arg != "" {
			t.Errorf("Keywords[%d].Arg = %q, want empty for ** unpacking", i+1, kw.Arg)
		}
		name, ok := kw.Value.(*ast.Name)
		if !ok || name.Id != ast.Identifier(want) {
			t.Errorf("Keywords[%d].Value = %#v, want Name(%s)", i+1, kw.Value, want)
		}
	}
}

// TestPep448DisplayShapes checks list, tuple, set and dict displays with
// Starred elements and nil dict keys.
func TestPep448DisplayShapes(t *testing.T) {
	list, ok := firstExpr(t, parsePep448(t, "[*a, b]")).(*ast.List)
	if !ok || len(list.Elts) != 2 {
		t.Fatalf("list display = %#v, want List with 2 elements", list)
	}
	if _, ok := list.Elts[0].(*ast.Starred); !ok {
		t.Errorf("list element 0 is %T, want *ast.Starred", list.Elts[0])
	}

	tuple, ok := firstExpr(t, parsePep448(t, "(*a, b)")).(*ast.Tuple)
	if !ok || len(tuple.Elts) != 2 {
		t.Fatalf("tuple display = %#v, want Tuple with 2 elements", tuple)
	}
	if _, ok := tuple.Elts[0].(*ast.Starred); !ok {
		t.Errorf("tuple element 0 is %T, want *ast.Starred", tuple.Elts[0])
	}

	set, ok := firstExpr(t, parsePep448(t, "{*a, b}")).(*ast.Set)
	if !ok || len(set.Elts) != 2 {
		t.Fatalf("set display = %#v, want Set with 2 elements", set)
	}
	if _, ok := set.Elts[0].(*ast.Starred); !ok {
		t.Errorf("set element 0 is %T, want *ast.Starred", set.Elts[0])
	}

	dict, ok := firstExpr(t, parsePep448(t, "{**a, 'b': 2, **c}")).(*ast.Dict)
	if !ok {
		t.Fatalf("dict display is %T, want *ast.Dict", dict)
	}
	if len(dict.Keys) != 3 || len(dict.Values) != 3 {
		t.Fatalf("dict keys/values = %d/%d, want 3/3", len(dict.Keys), len(dict.Values))
	}
	if dict.Keys[0] != nil {
		t.Errorf("dict Keys[0] = %#v, want nil for ** unpacking", dict.Keys[0])
	}
	if _, ok := dict.Keys[1].(*ast.Str); !ok {
		t.Errorf("dict Keys[1] is %T, want *ast.Str", dict.Keys[1])
	}
	if dict.Keys[2] != nil {
		t.Errorf("dict Keys[2] = %#v, want nil for ** unpacking", dict.Keys[2])
	}
}

// TestPep448AssignmentAndSubscriptShapes checks a starred assignment target
// and starred subscript dimensions.
func TestPep448AssignmentAndSubscriptShapes(t *testing.T) {
	assign, ok := parsePep448(t, "[*a, b] = x").Body[0].(*ast.Assign)
	if !ok {
		t.Fatal("statement is not *ast.Assign")
	}
	target, ok := assign.Targets[0].(*ast.List)
	if !ok {
		t.Fatalf("assignment target is %T, want *ast.List", assign.Targets[0])
	}
	if star, ok := target.Elts[0].(*ast.Starred); !ok || star.Ctx != ast.Store {
		t.Errorf("target element 0 = %#v, want Starred with Store context", target.Elts[0])
	}

	sub := firstExpr(t, parsePep448(t, "x[*i]"))
	subscript, ok := sub.(*ast.Subscript)
	if !ok {
		t.Fatalf("expression is %T, want *ast.Subscript", sub)
	}
	index, ok := subscript.Slice.(*ast.Index)
	if !ok {
		t.Fatalf("x[*i] slice is %T, want *ast.Index (gpython keeps the 3.4 wrapper)", subscript.Slice)
	}
	tuple, ok := index.Value.(*ast.Tuple)
	if !ok || len(tuple.Elts) != 1 {
		t.Fatalf("x[*i] index value = %#v, want Tuple with one element", index.Value)
	}
	if _, ok := tuple.Elts[0].(*ast.Starred); !ok {
		t.Errorf("x[*i] element is %T, want *ast.Starred", tuple.Elts[0])
	}

	mixed := firstExpr(t, parsePep448(t, "x[a:b, *c]"))
	mixedSub, ok := mixed.(*ast.Subscript)
	if !ok {
		t.Fatalf("x[a:b, *c] is %T, want *ast.Subscript", mixed)
	}
	// Deviation from CPython 3.15: CPython's AST has a plain Tuple here;
	// gpython keeps the 3.4 ExtSlice wrapper, with the starred dimension as
	// an Index whose value is Starred.
	ext, ok := mixedSub.Slice.(*ast.ExtSlice)
	if !ok || len(ext.Dims) != 2 {
		t.Fatalf("x[a:b, *c] slice = %#v, want ExtSlice with 2 dimensions", mixedSub.Slice)
	}
	if _, ok := ext.Dims[0].(*ast.Slice); !ok {
		t.Errorf("Dims[0] is %T, want *ast.Slice", ext.Dims[0])
	}
	dimIndex, ok := ext.Dims[1].(*ast.Index)
	if !ok {
		t.Errorf("Dims[1] is %T, want *ast.Index", ext.Dims[1])
	} else if _, ok := dimIndex.Value.(*ast.Starred); !ok {
		t.Errorf("Dims[1].Value is %T, want *ast.Starred", dimIndex.Value)
	}
}

// TestPep448ClassShape checks that class bases and keywords use the same
// Starred/empty-Arg-Keyword shape as calls.
func TestPep448ClassShape(t *testing.T) {
	cls, ok := parsePep448(t, "class C(*a, **d): pass").Body[0].(*ast.ClassDef)
	if !ok {
		t.Fatal("statement is not *ast.ClassDef")
	}
	if len(cls.Bases) != 1 {
		t.Fatalf("ClassDef.Bases has %d items, want 1", len(cls.Bases))
	}
	if _, ok := cls.Bases[0].(*ast.Starred); !ok {
		t.Errorf("Bases[0] is %T, want *ast.Starred", cls.Bases[0])
	}
	if len(cls.Keywords) != 1 || cls.Keywords[0].Arg != "" {
		t.Errorf("Keywords = %#v, want one keyword with empty Arg", cls.Keywords)
	}
}

// TestPep448Walk checks that Walk visits the Starred and mapping values
// added by PEP 448.
func TestPep448Walk(t *testing.T) {
	mod := parsePep448(t, "f(*a, **d)")
	seen := map[string]bool{}
	ast.Walk(mod, func(node ast.Ast) bool {
		seen[ast.Dump(node)] = true
		return true
	})
	for _, want := range []string{
		"Starred(value=Name(id='a', ctx=Load()), ctx=Load())",
		"Keyword(arg=None, value=Name(id='d', ctx=Load()))",
	} {
		if !seen[want] {
			t.Errorf("Walk did not visit %s", want)
		}
	}
}
