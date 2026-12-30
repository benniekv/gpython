// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 30 symtable changes: the synthesized __annotate__
// AnnotationBlock scopes for module, class and function annotations (PEP 649),
// the `.format` parameter, the module __conditional_annotations__ symbol and
// class ConditionalAnnotations flag, classdict scopes for class annotations
// and annotated methods, closure analysis for nested function annotations and
// PEP 695 type parameter annotation scopes.
//
// Measured from CPython 3.15.2/3.15.3's symtable module:
//   - a module/class annotation scope is an ANNOTATION child named
//     "__annotate__" with a `.format` parameter;
//   - function definitions always get an annotation child (even with no
//     annotations, containing only `.format`), while lambdas do not;
//   - class annotation scopes are classdict scopes (__classdict__ free) when
//     they contain annotations; an unannotated method's annotation scope has
//     only `.format` and does not mark the class NeedsClassDict;
//   - a function annotation scope defined in a function is nested and sees
//     that function's locals as free/cell variables;
//   - a generic function's annotation scope is a nested child of its type
//     parameter scope with the type parameters free.
//
// Recorded deviations from CPython's symtable: gpython has no is_annotated
// symbol attribute (the target is an ordinary DefLocal), a class's
// __conditional_annotations__ is recorded as a global Use symbol matching
// CPython's reported symbol while the compiler keeps it in a hidden cell, and
// TypeAliasBlock/TypeVariableBlock scopes still have no `.format` parameter
// (phase 28 deviation, kept because their thunks are zero-argument).

package symtable

import (
	"testing"

	"github.com/go-python/gpython/ast"
)

// pep649ChildAnnotation returns the single AnnotationBlock child named
// "__annotate__" of st, failing if there is not exactly one.
func pep649ChildAnnotation(t *testing.T, st *SymTable) *SymTable {
	t.Helper()
	var found *SymTable
	count := 0
	for _, child := range st.Children {
		if child.Type == AnnotationBlock && child.Name == "__annotate__" {
			found = child
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%s has %d __annotate__ annotation children, want 1; children: %v", st.Name, count, childNames(st))
	}
	return found
}

// TestPEP649ModuleAnnotationScope checks module-level annotations are parsed
// in a module-owned __annotate__ annotation scope, with the module tracking
// __conditional_annotations__ and without an implicit __annotations__ local.
func TestPEP649ModuleAnnotationScope(t *testing.T) {
	_, st := parseSymTable(t, "x: int\ny: str = ''\n")
	if !st.HasAnnotations {
		t.Error("module HasAnnotations = false, want true")
	}
	if st.OwnAnnotate == nil {
		t.Fatal("module OwnAnnotate is nil")
	}
	ann := st.OwnAnnotate
	if ann.Type != AnnotationBlock || ann.Name != "__annotate__" {
		t.Errorf("module OwnAnnotate = %v %q, want AnnotationBlock __annotate__", ann.Type, ann.Name)
	}
	for _, child := range st.Children {
		if child == ann {
			goto foundChild
		}
	}
	t.Error("module OwnAnnotate is not a child of the module scope")
foundChild:
	if ann.Nested {
		t.Error("module annotation scope Nested = true, want false")
	}
	format, ok := ann.Symbols[".format"]
	if !ok {
		t.Fatal("annotation scope lacks .format symbol")
	}
	if format.Flags&DefParam == 0 || format.Flags&DefUse == 0 {
		t.Errorf(".format flags = %v, want DefParam|DefUse", format.Flags)
	}
	if len(ann.Varnames) != 1 || ann.Varnames[0] != ".format" {
		t.Errorf("annotation Varnames = %v, want [.format]", ann.Varnames)
	}
	for _, name := range []string{"int", "str"} {
		if got := ann.GetScope(name); got != ScopeGlobalImplicit {
			t.Errorf("annotation scope %s = %v, want ScopeGlobalImplicit", name, got)
		}
	}
	for _, name := range []string{"x", "y"} {
		if got := st.GetScope(name); got != ScopeLocal {
			t.Errorf("module target %s = %v, want ScopeLocal", name, got)
		}
		if _, inAnn := ann.Symbols[name]; inAnn {
			t.Errorf("annotation scope unexpectedly has target symbol %s", name)
		}
	}
	if _, ok := st.Symbols["__annotations__"]; ok {
		t.Error("module symbols unexpectedly contain __annotations__")
	}
	cond, ok := st.Symbols["__conditional_annotations__"]
	if !ok {
		t.Fatal("module symbols lack __conditional_annotations__")
	}
	if cond.Flags&DefUse == 0 || cond.Scope != ScopeGlobalImplicit {
		t.Errorf("__conditional_annotations__ = flags %v scope %v, want DefUse ScopeGlobalImplicit", cond.Flags, cond.Scope)
	}
}

// TestPEP649ModuleWithoutAnnotations checks a module without simple
// annotations has no annotation scope and no __conditional_annotations__.
func TestPEP649ModuleWithoutAnnotations(t *testing.T) {
	_, st := parseSymTable(t, "x = 1\nclass C:\n    pass\n")
	if st.HasAnnotations || st.OwnAnnotate != nil {
		t.Errorf("module HasAnnotations/OwnAnnotate = %v/%v, want false/nil", st.HasAnnotations, st.OwnAnnotate)
	}
	for _, child := range st.Children {
		if child.Type == AnnotationBlock {
			t.Errorf("module has unexpected annotation child %v %q", child.Type, child.Name)
		}
	}
	if _, ok := st.Symbols["__conditional_annotations__"]; ok {
		t.Error("module without annotations has __conditional_annotations__")
	}
	c := findModuleChild(t, st, "C")
	if c.HasAnnotations || c.OwnAnnotate != nil {
		t.Errorf("class C HasAnnotations/OwnAnnotate = %v/%v, want false/nil", c.HasAnnotations, c.OwnAnnotate)
	}
}

// TestPEP649ClassAnnotationScope checks a class's own annotations live in a
// classdict annotation scope and mark the class NeedsClassDict.
func TestPEP649ClassAnnotationScope(t *testing.T) {
	_, st := parseSymTable(t, "class C:\n    a: int\n    b: str = ''\n")
	c := findModuleChild(t, st, "C")
	if !c.HasAnnotations || c.OwnAnnotate == nil {
		t.Fatal("class C HasAnnotations/OwnAnnotate = false/nil, want true/non-nil")
	}
	if !c.NeedsClassDict {
		t.Error("class C NeedsClassDict = false, want true")
	}
	if c.ConditionalAnnotations {
		t.Error("class C ConditionalAnnotations = true, want false")
	}
	if _, ok := c.Symbols["__conditional_annotations__"]; ok {
		t.Error("unconditional class C has __conditional_annotations__ symbol")
	}
	ann := c.OwnAnnotate
	if ann.Type != AnnotationBlock || ann.Name != "__annotate__" {
		t.Errorf("class C OwnAnnotate = %v %q, want AnnotationBlock __annotate__", ann.Type, ann.Name)
	}
	if !ann.ClassDictScope {
		t.Error("class annotation scope ClassDictScope = false, want true")
	}
	if got := ann.GetScope("__classdict__"); got != ScopeFree {
		t.Errorf("__classdict__ scope in class annotation = %v, want ScopeFree", got)
	}
	for _, name := range []string{"int", "str"} {
		if got := ann.GetScope(name); got != ScopeGlobalImplicit {
			t.Errorf("class annotation %s = %v, want ScopeGlobalImplicit", name, got)
		}
	}
	for _, name := range []string{"a", "b"} {
		if got := c.GetScope(name); got != ScopeLocal {
			t.Errorf("class target %s = %v, want ScopeLocal", name, got)
		}
	}
}

// TestPEP649ClassConditionalAnnotations checks the ConditionalAnnotations
// flag and __conditional_annotations__ symbol for a class annotation inside
// an if statement.
func TestPEP649ClassConditionalAnnotations(t *testing.T) {
	_, st := parseSymTable(t, "class C:\n    if False:\n        a: int\n    z: float\n")
	c := findModuleChild(t, st, "C")
	if !c.ConditionalAnnotations {
		t.Error("class C ConditionalAnnotations = false, want true")
	}
	cond, ok := c.Symbols["__conditional_annotations__"]
	if !ok {
		t.Fatal("conditional class C lacks __conditional_annotations__ symbol")
	}
	if cond.Flags&DefUse == 0 || cond.Scope != ScopeGlobalImplicit {
		t.Errorf("__conditional_annotations__ = flags %v scope %v, want DefUse ScopeGlobalImplicit", cond.Flags, cond.Scope)
	}
	ann := c.OwnAnnotate
	if ann == nil {
		t.Fatal("class C OwnAnnotate is nil")
	}
	for _, name := range []string{"int", "float"} {
		if got := ann.GetScope(name); got != ScopeGlobalImplicit {
			t.Errorf("annotation %s = %v, want ScopeGlobalImplicit", name, got)
		}
	}
	if got := ann.GetScope("__conditional_annotations__"); got != ScopeInvalid {
		t.Errorf("annotation scope has __conditional_annotations__ symbol (%v), want none (compiler injects the hidden free variable)", got)
	}
}

// TestPEP649FunctionAnnotationScope checks function annotations are parsed in
// a sibling __annotate__ scope, defaults stay in the enclosing scope and local
// annotations are not walked.
func TestPEP649FunctionAnnotationScope(t *testing.T) {
	mod, st := parseSymTable(t,
		"def f(x: int, y: str = 'a') -> bool:\n"+
			"    z: int = 1\n"+
			"    return True\n")
	fn := mod.Body[0].(*ast.FunctionDef)
	ann := st.AnnotateScopes[fn]
	if ann == nil {
		t.Fatal("module AnnotateScopes lacks the function definition")
	}
	if ann.Type != AnnotationBlock || ann.Name != "__annotate__" {
		t.Errorf("function annotation scope = %v %q, want AnnotationBlock __annotate__", ann.Type, ann.Name)
	}
	if ann.Nested {
		t.Error("module-level function annotation scope Nested = true, want false")
	}
	if got := ann.Symbols[".format"].Flags; got&DefParam == 0 || got&DefUse == 0 {
		t.Errorf(".format flags = %v, want DefParam|DefUse", got)
	}
	for _, name := range []string{"int", "str", "bool"} {
		if got := ann.GetScope(name); got != ScopeGlobalImplicit {
			t.Errorf("function annotation %s = %v, want ScopeGlobalImplicit", name, got)
		}
	}
	if got := ann.GetScope("z"); got != ScopeInvalid {
		t.Errorf("function annotation scope has local annotation z (%v), want absent", got)
	}
	body := findTypedChild(t, st, FunctionBlock, "f")
	for _, name := range []string{"x", "y", "z"} {
		if got := body.GetScope(name); got != ScopeLocal {
			t.Errorf("function body %s = %v, want ScopeLocal", name, got)
		}
	}
	if got := body.GetScope("int"); got != ScopeInvalid {
		t.Errorf("function body has int symbol (%v), want absent (local annotation not walked)", got)
	}
}

// TestPEP649FunctionWithoutAnnotations checks every function definition has an
// annotation scope even with no annotations, while a lambda has none.
func TestPEP649FunctionWithoutAnnotations(t *testing.T) {
	mod, st := parseSymTable(t, "def f(x):\n    pass\nl = lambda x: x\n")
	fn := mod.Body[0].(*ast.FunctionDef)
	ann := st.AnnotateScopes[fn]
	if ann == nil {
		t.Fatal("module AnnotateScopes lacks unannotated function f")
	}
	if len(ann.Symbols) != 1 {
		t.Errorf("unannotated function annotation scope symbols = %v, want only .format", ann.Symbols)
	}
	if _, ok := ann.Symbols[".format"]; !ok {
		t.Error("unannotated function annotation scope lacks .format")
	}
	if len(st.AnnotateScopes) != 1 {
		t.Errorf("module AnnotateScopes has %d entries, want 1 (no lambda scope)", len(st.AnnotateScopes))
	}
}

// TestPEP649MethodAnnotationScopes checks a class with class annotations and
// annotated methods has separate annotation scopes, and an unannotated method
// gets a bare scope without marking NeedsClassDict.
func TestPEP649MethodAnnotationScopes(t *testing.T) {
	_, st := parseSymTable(t, "class C:\n    a: int\n    def m(self, x: str) -> bool: pass\n")
	c := findModuleChild(t, st, "C")
	annotations := 0
	for _, child := range c.Children {
		if child.Type == AnnotationBlock && child.Name == "__annotate__" {
			annotations++
		}
	}
	if annotations != 2 {
		t.Errorf("class C annotation children = %d, want 2 (class own and method)", annotations)
	}
	if c.OwnAnnotate == nil {
		t.Fatal("class C OwnAnnotate is nil")
	}
	if c.OwnAnnotate.GetScope("int") != ScopeGlobalImplicit {
		t.Errorf("class own annotation int = %v, want ScopeGlobalImplicit", c.OwnAnnotate.GetScope("int"))
	}
	var methodAnn *SymTable
	for _, child := range c.Children {
		if child.Type == AnnotationBlock && child.Name == "__annotate__" && child != c.OwnAnnotate {
			methodAnn = child
		}
	}
	if methodAnn == nil {
		t.Fatal("method annotation scope not found")
	}
	if !methodAnn.ClassDictScope {
		t.Error("method annotation scope ClassDictScope = false, want true")
	}
	if got := methodAnn.GetScope("str"); got != ScopeGlobalImplicit {
		t.Errorf("method annotation str = %v, want ScopeGlobalImplicit", got)
	}
	if got := methodAnn.GetScope("bool"); got != ScopeGlobalImplicit {
		t.Errorf("method annotation bool = %v, want ScopeGlobalImplicit", got)
	}
	method := findTypedChild(t, c, FunctionBlock, "m")
	if method.ClassDictScope {
		t.Error("method body ClassDictScope = true, want false")
	}
	if _, ok := method.Symbols["__classdict__"]; ok {
		t.Error("method body has __classdict__ symbol, want none")
	}

	// An unannotated method still gets an annotation scope (with only
	// .format) but the class does not need the classdict cell.
	_, st2 := parseSymTable(t, "class C:\n    def m(self): pass\n")
	c2 := findModuleChild(t, st2, "C")
	if c2.NeedsClassDict {
		t.Error("class C with unannotated method NeedsClassDict = true, want false")
	}
	ann2 := pep649ChildAnnotation(t, c2)
	if len(ann2.Symbols) != 1 {
		t.Errorf("unannotated method annotation scope symbols = %v, want only .format", ann2.Symbols)
	}
	if ann2.ClassDictScope {
		t.Error("unannotated method annotation scope ClassDictScope = true, want false")
	}
}

// clsMethodNode returns the method FunctionDef node inside class cls in mod.
func clsMethodNode(t *testing.T, cls *SymTable, mod *ast.Module) ast.Ast {
	t.Helper()
	for _, stmt := range mod.Body {
		classDef, ok := stmt.(*ast.ClassDef)
		if !ok || string(classDef.Name) != cls.Name {
			continue
		}
		for _, cstmt := range classDef.Body {
			if fn, ok := cstmt.(*ast.FunctionDef); ok && string(fn.Name) == "m" {
				return fn
			}
		}
	}
	t.Fatalf("method m not found in class %q", cls.Name)
	return nil
}
