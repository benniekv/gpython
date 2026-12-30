// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Nested-function, generic and conditional annotation scope tests for
// phase 30 (PEP 649). Shared helpers live in annotations_pep649_test.go.

package symtable

import (
	"testing"

	"github.com/go-python/gpython/ast"
)

// TestPEP649NestedFunctionClosure checks a nested function's annotation scope
// is nested, sees the enclosing local as a free variable and converts that
// local into a cell.
func TestPEP649NestedFunctionClosure(t *testing.T) {
	mod, st := parseSymTable(t, "def outer():\n    y = int\n    def inner(x: y): pass\n")
	outerFn := mod.Body[0].(*ast.FunctionDef)
	innerFn := outerFn.Body[1].(*ast.FunctionDef)
	outer := findTypedChild(t, st, FunctionBlock, "outer")
	ann := outer.AnnotateScopes[innerFn]
	if ann == nil {
		t.Fatal("outer AnnotateScopes lacks inner")
	}
	if !ann.Nested {
		t.Error("nested inner annotation scope Nested = false, want true")
	}
	if got := ann.GetScope("y"); got != ScopeFree {
		t.Errorf("y scope in inner annotation = %v, want ScopeFree", got)
	}
	if got := outer.GetScope("y"); got != ScopeCell {
		t.Errorf("y scope in outer = %v, want ScopeCell", got)
	}
}

// TestPEP649GenericAnnotationScopes checks generic function/class annotation
// scopes live under the type parameter scope with the type parameters free.
func TestPEP649GenericAnnotationScopes(t *testing.T) {
	mod, st := parseSymTable(t,
		"def f[T](x: T) -> T:\n    pass\n"+
			"class C[T]:\n    a: T\n    def m(self, x: T) -> T: pass\n")
	fn := mod.Body[0].(*ast.FunctionDef)
	tp := st.FindChild(fn)
	if tp == nil || tp.Type != TypeParamsBlock {
		t.Fatalf("f type params scope = %v, want TypeParamsBlock", tp)
	}
	fann := tp.AnnotateScopes[fn]
	if fann == nil {
		t.Fatal("f type params AnnotateScopes lacks f")
	}
	if !fann.Nested {
		t.Error("generic function annotation scope Nested = false, want true")
	}
	if got := fann.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in generic function annotation = %v, want ScopeFree", got)
	}

	cls := findTypedChild(t, findModuleChild(t, st, "C"), ClassBlock, "C")
	if !cls.Nested {
		t.Error("generic class C Nested = false, want true")
	}
	if cls.OwnAnnotate == nil {
		t.Fatal("generic class C OwnAnnotate is nil")
	}
	if got := cls.OwnAnnotate.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in generic class annotation = %v, want ScopeFree", got)
	}
	if got := cls.OwnAnnotate.GetScope("__classdict__"); got != ScopeFree {
		t.Errorf("__classdict__ scope in generic class annotation = %v, want ScopeFree", got)
	}
	methodAnn := cls.AnnotateScopes[clsMethodNode(t, cls, mod)]
	if methodAnn == nil {
		t.Fatal("generic class method annotation scope not found")
	}
	if got := methodAnn.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in generic method annotation = %v, want ScopeFree", got)
	}
	if got := methodAnn.GetScope("__classdict__"); got != ScopeFree {
		t.Errorf("__classdict__ scope in generic method annotation = %v, want ScopeFree", got)
	}
}

// TestPEP649ConditionalAnnotationHelpers covers every compound-statement
// branch of the symtable's conditional-annotation detector directly with
// constructed AST nodes, including async-for/async-with and try* forms that
// cannot appear at module or class level in valid parsed source.
func TestPEP649ConditionalAnnotationHelpers(t *testing.T) {
	ann := func() *ast.AnnAssign {
		return &ast.AnnAssign{
			Target:     &ast.Name{Id: "x", Ctx: ast.Store},
			Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
			Simple:     1,
		}
	}
	nonSimple := func() *ast.AnnAssign {
		return &ast.AnnAssign{
			Target:     &ast.Attribute{Attr: "x", Ctx: ast.Store},
			Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
			Simple:     0,
		}
	}
	stmts := func(s ast.Stmt) []ast.Stmt { return []ast.Stmt{s} }
	one := stmts(ann())

	cases := []struct {
		name  string
		input []ast.Stmt
		want  bool
	}{
		{"direct annotation not conditional", one, false},
		{"direct non-simple annotation not conditional", stmts(nonSimple()), false},
		{"nested function annotation ignored", stmts(&ast.FunctionDef{Body: one}), false},
		{"nested class annotation ignored", stmts(&ast.ClassDef{Body: one}), false},
		{"if body", stmts(&ast.If{Body: one}), true},
		{"if orelse", stmts(&ast.If{Orelse: one}), true},
		{"if no annotation", stmts(&ast.If{Body: stmts(&ast.Pass{})}), false},
		{"for body", stmts(&ast.For{Body: one}), true},
		{"for orelse", stmts(&ast.For{Orelse: one}), true},
		{"async for body", stmts(&ast.AsyncFor{Body: one}), true},
		{"async for orelse", stmts(&ast.AsyncFor{Orelse: one}), true},
		{"while body", stmts(&ast.While{Body: one}), true},
		{"while orelse", stmts(&ast.While{Orelse: one}), true},
		{"with body", stmts(&ast.With{Body: one}), true},
		{"async with body", stmts(&ast.AsyncWith{Body: one}), true},
		{"try body", stmts(&ast.Try{Body: one}), true},
		{"try handler", stmts(&ast.Try{Handlers: []*ast.ExceptHandler{{Body: one}}}), true},
		{"try orelse", stmts(&ast.Try{Orelse: one}), true},
		{"try finalbody", stmts(&ast.Try{Finalbody: one}), true},
		{"try with no annotation", stmts(&ast.Try{Body: stmts(&ast.Pass{})}), false},
		{"trystar body", stmts(&ast.TryStar{Body: one}), true},
		{"trystar handler", stmts(&ast.TryStar{Handlers: []*ast.ExceptHandler{{Body: one}}}), true},
		{"trystar orelse", stmts(&ast.TryStar{Orelse: one}), true},
		{"trystar finalbody", stmts(&ast.TryStar{Finalbody: one}), true},
		{"match case body", stmts(&ast.Match{Cases: []*ast.MatchCase{{Body: one}}}), true},
		{"match no annotation", stmts(&ast.Match{Cases: []*ast.MatchCase{{Body: stmts(&ast.Pass{})}}}), false},
	}
	for _, tc := range cases {
		if got := stmtsHaveConditionalAnnotation(tc.input); got != tc.want {
			t.Errorf("%s: stmtsHaveConditionalAnnotation = %v, want %v", tc.name, got, tc.want)
		}
	}

	if !stmtsContainAnnotation(one) {
		t.Error("stmtsContainAnnotation(direct simple annotation) = false, want true")
	}
	if stmtsContainAnnotation(stmts(nonSimple())) {
		t.Error("stmtsContainAnnotation(non-simple) = true, want false")
	}
	if stmtsContainAnnotation(stmts(&ast.FunctionDef{Body: one})) {
		t.Error("stmtsContainAnnotation(nested function) = true, want false")
	}
	if stmtsContainAnnotation(stmts(&ast.ClassDef{Body: one})) {
		t.Error("stmtsContainAnnotation(nested class) = true, want false")
	}

	// Nested compounds exercise every recursive branch of stmtsContainAnnotation.
	nestedCases := []struct {
		name string
		node ast.Stmt
	}{
		{"if body", &ast.If{Body: one}},
		{"if orelse", &ast.If{Orelse: one}},
		{"for body", &ast.For{Body: one}},
		{"for orelse", &ast.For{Orelse: one}},
		{"async for body", &ast.AsyncFor{Body: one}},
		{"async for orelse", &ast.AsyncFor{Orelse: one}},
		{"while body", &ast.While{Body: one}},
		{"while orelse", &ast.While{Orelse: one}},
		{"with body", &ast.With{Body: one}},
		{"async with body", &ast.AsyncWith{Body: one}},
		{"try body", &ast.Try{Body: one}},
		{"try handler", &ast.Try{Handlers: []*ast.ExceptHandler{{Body: one}}}},
		{"try orelse", &ast.Try{Orelse: one}},
		{"try finalbody", &ast.Try{Finalbody: one}},
		{"trystar body", &ast.TryStar{Body: one}},
		{"trystar handler", &ast.TryStar{Handlers: []*ast.ExceptHandler{{Body: one}}}},
		{"trystar orelse", &ast.TryStar{Orelse: one}},
		{"trystar finalbody", &ast.TryStar{Finalbody: one}},
		{"match case", &ast.Match{Cases: []*ast.MatchCase{{Body: one}}}},
	}
	for _, tc := range nestedCases {
		if !stmtsContainAnnotation(stmts(tc.node)) {
			t.Errorf("stmtsContainAnnotation(%s) = false, want true", tc.name)
		}
	}
}

// TestPEP649ArgumentAnnotationsPresent checks every parameter kind is seen by
// the classdict-need detector, including posonly, vararg, kwonly and kwarg.
func TestPEP649ArgumentAnnotationsPresent(t *testing.T) {
	mod, _ := parseSymTable(t, "def f(a: A, /, b: B, *args: C, c: D, **kw: E) -> R:\n    pass\n")
	fdef := mod.Body[0].(*ast.FunctionDef)
	if !argumentAnnotationsPresent(fdef.Args, fdef.Returns) {
		t.Error("argumentAnnotationsPresent(all annotated) = false, want true")
	}
	if argumentAnnotationsPresent(&ast.Arguments{}, nil) {
		t.Error("argumentAnnotationsPresent(empty) = true, want false")
	}
	if argumentAnnotationsPresent(nil, nil) {
		t.Error("argumentAnnotationsPresent(nil, nil) = true, want false")
	}
	if !argumentAnnotationsPresent(&ast.Arguments{Posonlyargs: []*ast.Arg{{Annotation: &ast.Name{}}}}, nil) {
		t.Error("argumentAnnotationsPresent(posonly) = false, want true")
	}
	if !argumentAnnotationsPresent(&ast.Arguments{Args: []*ast.Arg{{Annotation: &ast.Name{}}}}, nil) {
		t.Error("argumentAnnotationsPresent(args) = false, want true")
	}
	if !argumentAnnotationsPresent(&ast.Arguments{Vararg: &ast.Arg{Annotation: &ast.Name{}}}, nil) {
		t.Error("argumentAnnotationsPresent(vararg) = false, want true")
	}
	if !argumentAnnotationsPresent(&ast.Arguments{Kwonlyargs: []*ast.Arg{{Annotation: &ast.Name{}}}}, nil) {
		t.Error("argumentAnnotationsPresent(kwonly) = false, want true")
	}
	if !argumentAnnotationsPresent(&ast.Arguments{Kwarg: &ast.Arg{Annotation: &ast.Name{}}}, nil) {
		t.Error("argumentAnnotationsPresent(kwarg) = false, want true")
	}
	if !argumentAnnotationsPresent(nil, &ast.Name{}) {
		t.Error("argumentAnnotationsPresent(returns) = false, want true")
	}
}
