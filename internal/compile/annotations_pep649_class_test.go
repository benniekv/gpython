// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Class, method, generic and conditional annotation compiler tests for
// phase 30 (PEP 649): class __annotate_func__ and Hidden conditional cell,
// method and generic-function annotation scopes, and conditional annotation
// collection. Shared helpers live in annotations_pep649_test.go.

package compile

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/vm"
)

// TestPEP649CompileClassAnnotations checks class annotations compile into a
// classdict-scoped __annotate__ function stored as __annotate_func__ at the
// end of the class body, with no eager annotation evaluation.
func TestPEP649CompileClassAnnotations(t *testing.T) {
	module := compileImportCode(t, "class C:\n    a: int = 1\n    b: str\n")
	cls := findCode(module, "C")
	if cls == nil {
		t.Fatal("class code C not found")
	}
	if len(cls.Cellvars) != 1 || cls.Cellvars[0] != "__classdict__" {
		t.Errorf("class C Cellvars = %v, want [__classdict__]", cls.Cellvars)
	}
	if !annotationHasName(cls.Names, "__annotate_func__") {
		t.Errorf("class C names %v lack __annotate_func__", cls.Names)
	}
	if annotationHasName(cls.Names, "__annotations__") {
		t.Errorf("class C names %v unexpectedly contain __annotations__", cls.Names)
	}
	cinsts := decodeCode(t, []byte(cls.Code))
	if got := annotationCountOp(cinsts, vm.LOAD_LOCALS); got != 1 {
		t.Errorf("class C LOAD_LOCALS = %d, want 1", got)
	}
	if got := annotationCountOp(cinsts, vm.STORE_DEREF); got != 1 {
		t.Errorf("class C STORE_DEREF = %d, want 1", got)
	}
	if got := annotationCountOp(cinsts, vm.STORE_SUBSCR); got != 0 {
		t.Errorf("class C STORE_SUBSCR = %d, want 0 (lazy annotations)", got)
	}
	if got := pep649HasNameArg(cinsts, vm.STORE_NAME, cls, "__annotations__"); got {
		t.Error("class C stores __annotations__ directly")
	}
	if got := pep649HasNameArg(cinsts, vm.STORE_NAME, cls, "__annotate_func__"); !got {
		t.Error("class C does not store __annotate_func__")
	}

	anns := pep649CollectCodes(cls, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("class C __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if len(ann.Freevars) != 1 || ann.Freevars[0] != "__classdict__" {
		t.Errorf("class annotate freevars = %v, want [__classdict__]", ann.Freevars)
	}
	if got := pep649StringConsts(ann); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("class annotate keys = %v, want [a b]", got)
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if got := annotationCountOp(ainsts, vm.LOAD_FROM_DICT_OR_GLOBALS); got != 2 {
		t.Errorf("class annotate LOAD_FROM_DICT_OR_GLOBALS = %d, want 2", got)
	}
	if got := pep649CountArg(ainsts, vm.COMPARE_OP, vm.PyCmp_IN); got != 0 {
		t.Errorf("unconditional class annotate IN guards = %d, want 0", got)
	}
	if got := annotationCountOp(ainsts, vm.STORE_SUBSCR); got != 2 {
		t.Errorf("class annotate STORE_SUBSCR = %d, want 2", got)
	}

	// A class with no annotations has no __annotate__ code and does not
	// store __annotate_func__ (CPython 3.15 class pass).
	empty := compileImportCode(t, "class D:\n    pass\n")
	dcls := findCode(empty, "D")
	if dcls == nil {
		t.Fatal("class code D not found")
	}
	if annotationHasName(dcls.Names, "__annotate_func__") {
		t.Errorf("unannotated class D names %v unexpectedly contain __annotate_func__", dcls.Names)
	}
	if got := pep649CollectCodes(dcls, "__annotate__"); len(got) != 0 {
		t.Errorf("unannotated class D __annotate__ code objects = %d, want 0", len(got))
	}
}

// TestPEP649CompileClassConditionalAnnotations checks a class with a
// conditional annotation gets the hidden __conditional_annotations__ cell
// initialized at class body start, records only conditional indexes there and
// closes its annotate function over the cell.
func TestPEP649CompileClassConditionalAnnotations(t *testing.T) {
	module := compileImportCode(t, "class C:\n    if False:\n        a: int\n    z: float\n")
	cls := findCode(module, "C")
	if cls == nil {
		t.Fatal("class code C not found")
	}
	wantCells := []string{"__classdict__", "__conditional_annotations__"}
	if len(cls.Cellvars) != len(wantCells) {
		t.Fatalf("class C Cellvars = %v, want %v", cls.Cellvars, wantCells)
	}
	for i, want := range wantCells {
		if cls.Cellvars[i] != want {
			t.Errorf("class C Cellvars[%d] = %q, want %q", i, cls.Cellvars[i], want)
		}
	}
	cinsts := decodeCode(t, []byte(cls.Code))
	if got := annotationCountOp(cinsts, vm.BUILD_SET); got != 1 {
		t.Errorf("class C BUILD_SET = %d, want 1", got)
	}
	if got := annotationCountOp(cinsts, vm.STORE_DEREF); got != 2 {
		t.Errorf("class C STORE_DEREF = %d, want 2 (classdict and conditional set)", got)
	}
	if got := annotationCountOp(cinsts, vm.SET_ADD); got != 1 {
		t.Errorf("class C SET_ADD = %d, want 1 (only the conditional annotation)", got)
	}

	anns := pep649CollectCodes(cls, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("class C __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	free := map[string]bool{}
	for _, name := range ann.Freevars {
		free[name] = true
	}
	for _, want := range []string{"__classdict__", "__conditional_annotations__"} {
		if !free[want] {
			t.Errorf("class annotate freevars = %v, lack %q", ann.Freevars, want)
		}
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if got := pep649CountArg(ainsts, vm.COMPARE_OP, vm.PyCmp_IN); got != 1 {
		t.Errorf("class annotate IN guards = %d, want 1", got)
	}
	if got := annotationCountOp(ainsts, vm.LOAD_FROM_DICT_OR_GLOBALS); got != 2 {
		t.Errorf("class annotate LOAD_FROM_DICT_OR_GLOBALS = %d, want 2", got)
	}
	if got := annotationCountOp(ainsts, vm.STORE_SUBSCR); got != 2 {
		t.Errorf("class annotate STORE_SUBSCR = %d, want 2", got)
	}
	if got := pep649StringConsts(ann); len(got) != 2 || got[0] != "a" || got[1] != "z" {
		t.Errorf("class annotate keys = %v, want [a z]", got)
	}
}

// TestPEP649CompileMethodAnnotations checks a method's annotations compile
// into a classdict closure attached to the method with
// SET_FUNCTION_ATTRIBUTE 16, while the class itself stores no
// __annotate_func__.
func TestPEP649CompileMethodAnnotations(t *testing.T) {
	module := compileImportCode(t, "class C:\n    def m(self, x: int) -> str:\n        pass\n")
	cls := findCode(module, "C")
	if cls == nil {
		t.Fatal("class code C not found")
	}
	if len(cls.Cellvars) != 1 || cls.Cellvars[0] != "__classdict__" {
		t.Errorf("class C Cellvars = %v, want [__classdict__]", cls.Cellvars)
	}
	if annotationHasName(cls.Names, "__annotate_func__") {
		t.Errorf("class C with only method annotations names %v contain __annotate_func__", cls.Names)
	}
	cinsts := decodeCode(t, []byte(cls.Code))
	if got := pep649CountArg(cinsts, vm.SET_FUNCTION_ATTRIBUTE, 16); got != 1 {
		t.Errorf("class C SET_FUNCTION_ATTRIBUTE 16 = %d, want 1 for method m", got)
	}
	anns := pep649CollectCodes(cls, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("class C __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if len(ann.Freevars) != 1 || ann.Freevars[0] != "__classdict__" {
		t.Errorf("method annotate freevars = %v, want [__classdict__]", ann.Freevars)
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if got := annotationCountOp(ainsts, vm.LOAD_FROM_DICT_OR_GLOBALS); got != 2 {
		t.Errorf("method annotate LOAD_FROM_DICT_OR_GLOBALS = %d, want 2", got)
	}
}

// TestPEP649CompileGenericFunctionAnnotations checks a generic function's
// annotation function is built in its type parameter wrapper, closes over the
// type parameter and is attached with SET_FUNCTION_ATTRIBUTE 16 before
// SET_FUNCTION_TYPE_PARAMS.
func TestPEP649CompileGenericFunctionAnnotations(t *testing.T) {
	code := compileImportCode(t, "def f[T](x: T) -> T:\n    return x\n")
	wrapper := findCode(code, "<generic parameters of f>")
	if wrapper == nil {
		t.Fatal("generic function wrapper not found")
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	if got := pep649CountArg(winsts, vm.SET_FUNCTION_ATTRIBUTE, 16); got != 1 {
		t.Errorf("wrapper SET_FUNCTION_ATTRIBUTE 16 = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.SET_FUNCTION_TYPE_PARAMS); got != 1 {
		t.Errorf("wrapper SET_FUNCTION_TYPE_PARAMS = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.BINARY_SUBSCR); got != 0 {
		t.Errorf("wrapper BINARY_SUBSCR = %d, want 0 (annotations no longer evaluated eagerly)", got)
	}
	anns := pep649CollectCodes(wrapper, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("wrapper __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if len(ann.Freevars) != 1 || ann.Freevars[0] != "T" {
		t.Errorf("generic annotate freevars = %v, want [T]", ann.Freevars)
	}
	if got := pep649StringConsts(ann); len(got) != 2 || got[0] != "x" || got[1] != "return" {
		t.Errorf("generic annotate keys = %v, want [x return]", got)
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if got := annotationCountOp(ainsts, vm.LOAD_DEREF); got != 2 {
		t.Errorf("generic annotate LOAD_DEREF = %d, want 2 (T for both annotations)", got)
	}
}

// TestPEP649ConditionalAnnotationCollection covers every compound-statement
// branch of the compiler's annotation collector with constructed AST nodes,
// including async-for/async-with and try* forms that cannot appear at module
// or class level in valid parsed source.
func TestPEP649ConditionalAnnotationCollection(t *testing.T) {
	ann := func(cond bool) *ast.AnnAssign {
		_ = cond
		return &ast.AnnAssign{
			Target:     &ast.Name{Id: "x", Ctx: ast.Store},
			Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
			Simple:     1,
		}
	}
	nonSimple := &ast.AnnAssign{
		Target:     &ast.Attribute{Attr: "x", Ctx: ast.Store},
		Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
		Simple:     0,
	}
	nonNameSimple := &ast.AnnAssign{
		Target:     &ast.Attribute{Attr: "x", Ctx: ast.Store},
		Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
		Simple:     1,
	}
	stmts := func(s ast.Stmt) []ast.Stmt { return []ast.Stmt{s} }
	one := stmts(ann(false))

	cases := []struct {
		name  string
		input []ast.Stmt
		force bool
		want  int
		cond  bool
	}{
		{"direct", one, false, 1, false},
		{"force conditional", one, true, 1, true},
		{"non-simple skipped", stmts(nonSimple), false, 0, false},
		{"simple non-name skipped", stmts(nonNameSimple), false, 0, false},
		{"nested function skipped", stmts(&ast.FunctionDef{Body: one}), false, 0, false},
		{"nested class skipped", stmts(&ast.ClassDef{Body: one}), false, 0, false},
		{"if body", stmts(&ast.If{Body: one}), false, 1, true},
		{"if orelse", stmts(&ast.If{Orelse: one}), false, 1, true},
		{"for body", stmts(&ast.For{Body: one}), false, 1, true},
		{"for orelse", stmts(&ast.For{Orelse: one}), false, 1, true},
		{"async for body", stmts(&ast.AsyncFor{Body: one}), false, 1, true},
		{"async for orelse", stmts(&ast.AsyncFor{Orelse: one}), false, 1, true},
		{"while body", stmts(&ast.While{Body: one}), false, 1, true},
		{"while orelse", stmts(&ast.While{Orelse: one}), false, 1, true},
		{"with body", stmts(&ast.With{Body: one}), false, 1, true},
		{"async with body", stmts(&ast.AsyncWith{Body: one}), false, 1, true},
		{"try body", stmts(&ast.Try{Body: one}), false, 1, true},
		{"try handler", stmts(&ast.Try{Handlers: []*ast.ExceptHandler{{Body: one}}}), false, 1, true},
		{"try orelse", stmts(&ast.Try{Orelse: one}), false, 1, true},
		{"try finalbody", stmts(&ast.Try{Finalbody: one}), false, 1, true},
		{"trystar body", stmts(&ast.TryStar{Body: one}), false, 1, true},
		{"trystar handler", stmts(&ast.TryStar{Handlers: []*ast.ExceptHandler{{Body: one}}}), false, 1, true},
		{"trystar orelse", stmts(&ast.TryStar{Orelse: one}), false, 1, true},
		{"trystar finalbody", stmts(&ast.TryStar{Finalbody: one}), false, 1, true},
		{"match case body", stmts(&ast.Match{Cases: []*ast.MatchCase{{Body: one}}}), false, 1, true},
	}
	for _, tc := range cases {
		var out []annotationEntry
		collectStmtAnnotations(tc.input, false, tc.force, &out)
		if len(out) != tc.want {
			t.Errorf("%s: collected %d entries, want %d", tc.name, len(out), tc.want)
			continue
		}
		if tc.want > 0 && (out[0].key != "x" || out[0].conditional != tc.cond) {
			t.Errorf("%s: entry = %+v, want key x conditional %v", tc.name, out[0], tc.cond)
		}
	}
}
