// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 28 symtable: the PEP 695 type parameter scope wrapping
// generic functions, classes and type aliases, the DefTypeParam flag, the
// lazy alias value scope, the type variable bound/default scopes, class
// namespace capture (__classdict__) and the compile-time SyntaxErrors.
// Measured against CPython 3.15.2's symtable module; documented deviations:
// gpython has no __annotate__ annotation scope yet (phase 30), no .format
// parameter on annotation scopes, and no .generic_base implementation local.

package symtable

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// findTypedChild finds the first child of st with the given type and name.
func findTypedChild(t *testing.T, st *SymTable, typ BlockType, name string) *SymTable {
	t.Helper()
	for _, child := range st.Children {
		if child.Type == typ && child.Name == name {
			return child
		}
	}
	var got []string
	for _, child := range st.Children {
		got = append(got, child.Type.String()+":"+child.Name)
	}
	t.Fatalf("child %v named %q not found in %q; children: %v", typ, name, st.Name, got)
	return nil
}

// TestTypeParamsFunctionScope checks that a generic function's module child is
// the TypeParamsBlock wrapping the function, that the type parameter carries
// DefTypeParam and becomes a cell when the body closes over it, and that the
// function body sees T as a free variable.
func TestTypeParamsFunctionScope(t *testing.T) {
	mod, st := parseSymTable(t,
		"def f[T](x: T) -> T:\n"+
			"    return T\n")
	tp := findModuleChild(t, st, "f")
	if tp.Type != TypeParamsBlock || tp.Name != "f" {
		t.Errorf("module child = %v %q, want TypeParamsBlock \"f\"", tp.Type, tp.Name)
	}
	if st.FindChild(mod.Body[0]) != tp {
		t.Error("module FindChild(FunctionDef) is not the TypeParamsBlock")
	}
	if got := tp.Symbols["T"].Flags; got&DefTypeParam == 0 || got&DefLocal == 0 {
		t.Errorf("T flags = %v, want DefLocal|DefTypeParam", got)
	}
	if got := tp.GetScope("T"); got != ScopeCell {
		t.Errorf("T scope in type parameter block = %v, want ScopeCell", got)
	}
	if got := tp.Symbols[".defaults"].Flags; got&DefParam == 0 {
		t.Errorf(".defaults flags = %v, want DefParam", got)
	}
	if len(tp.Varnames) != 1 || tp.Varnames[0] != ".defaults" {
		t.Errorf("type parameter Varnames = %v, want [.defaults]", tp.Varnames)
	}
	if len(tp.TypeParamScopes) != 0 {
		t.Errorf("TypeParamScopes = %v, want none for unbound type parameter", tp.TypeParamScopes)
	}
	body := findTypedChild(t, tp, FunctionBlock, "f")
	if got := body.GetScope("x"); got != ScopeLocal {
		t.Errorf("x scope = %v, want ScopeLocal", got)
	}
	if got := body.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in f = %v, want ScopeFree", got)
	}
	if body.Symbols["T"].Flags&DefUse == 0 {
		t.Errorf("T flags in f = %v, want DefUse", body.Symbols["T"].Flags)
	}
}

// TestTypeParamsClassScope checks the generic class scope chain: type
// parameters and bases in the TypeParamsBlock, __type_params__,
// __parameters__ and the .type_params capture in the class body, and a
// method closing over T.
func TestTypeParamsClassScope(t *testing.T) {
	_, st := parseSymTable(t,
		"class C[T](list[T]):\n"+
			"    x = T\n"+
			"    def m(self):\n"+
			"        return T\n")
	tp := findModuleChild(t, st, "C")
	if tp.Type != TypeParamsBlock {
		t.Fatalf("module child type = %v, want TypeParamsBlock", tp.Type)
	}
	if got := tp.Symbols["T"].Flags; got&DefTypeParam == 0 {
		t.Errorf("T flags = %v, want DefTypeParam", got)
	}
	if got := tp.GetScope("T"); got != ScopeCell {
		t.Errorf("T scope in type parameter block = %v, want ScopeCell", got)
	}
	if got := tp.GetScope(".type_params"); got != ScopeCell {
		t.Errorf(".type_params scope = %v, want ScopeCell", got)
	}
	if got := tp.GetScope("list"); got != ScopeGlobalImplicit {
		t.Errorf("list scope in bases = %v, want ScopeGlobalImplicit", got)
	}
	cls := findTypedChild(t, tp, ClassBlock, "C")
	if got := cls.GetScope("__type_params__"); got != ScopeLocal {
		t.Errorf("__type_params__ scope = %v, want ScopeLocal", got)
	}
	if got := cls.GetScope("__parameters__"); got != ScopeLocal {
		t.Errorf("__parameters__ scope = %v, want ScopeLocal", got)
	}
	if got := cls.GetScope(".type_params"); got != ScopeFree {
		t.Errorf(".type_params scope in class = %v, want ScopeFree", got)
	}
	if got := cls.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in class body = %v, want ScopeFree", got)
	}
	if cls.NeedsClassDict {
		t.Error("class C NeedsClassDict = true, want false for a module-level generic class")
	}
	method := findTypedChild(t, cls, FunctionBlock, "m")
	if got := method.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in method m = %v, want ScopeFree", got)
	}
}

// TestTypeParamsAliasScopes checks the lazy type alias value scope for a
// generic and a plain alias, including the bound type variable scope.
func TestTypeParamsAliasScopes(t *testing.T) {
	mod, st := parseSymTable(t,
		"type X[T: int] = list[T]\n"+
			"type Y = int\n")
	tp := findModuleChild(t, st, "X")
	if tp.Type != TypeParamsBlock || tp.Name != "X" {
		t.Fatalf("X child = %v %q, want TypeParamsBlock X", tp.Type, tp.Name)
	}
	if got := tp.Symbols["T"].Flags; got&DefTypeParam == 0 {
		t.Errorf("T flags = %v, want DefTypeParam", got)
	}
	if got := tp.GetScope("T"); got != ScopeCell {
		t.Errorf("T scope = %v, want ScopeCell (used by the alias value)", got)
	}
	alias := findTypedChild(t, tp, TypeAliasBlock, "X")
	if got := alias.GetScope("list"); got != ScopeGlobalImplicit {
		t.Errorf("list scope in alias value = %v, want ScopeGlobalImplicit", got)
	}
	if got := alias.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in alias value = %v, want ScopeFree", got)
	}
	if _, hasFormat := alias.Symbols[".format"]; hasFormat {
		t.Error("alias scope has .format, want gpython's no-.format deviation")
	}
	y := findModuleChild(t, st, "Y")
	if y.Type != TypeAliasBlock || y.Name != "Y" {
		t.Errorf("Y child = %v %q, want TypeAliasBlock Y", y.Type, y.Name)
	}
	if got := y.GetScope("int"); got != ScopeGlobalImplicit {
		t.Errorf("int scope in Y = %v, want ScopeGlobalImplicit", got)
	}
	// The bound expression gets its own TypeVariableBlock scope named T.
	tv := mod.Body[0].(*ast.TypeAlias).TypeParams[0]
	scopes := tp.TypeParamScopes[tv]
	if len(scopes) != 1 {
		t.Fatalf("TypeParamScopes[T] len = %d, want 1", len(scopes))
	}
	if scopes[0].Type != TypeVariableBlock || scopes[0].Name != "T" {
		t.Errorf("bound scope = %v %q, want TypeVariableBlock T", scopes[0].Type, scopes[0].Name)
	}
	if got := scopes[0].GetScope("int"); got != ScopeGlobalImplicit {
		t.Errorf("int scope in bound = %v, want ScopeGlobalImplicit", got)
	}
	if _, hasFormat := scopes[0].Symbols[".format"]; hasFormat {
		t.Error("bound scope has .format, want gpython's no-.format deviation")
	}
}

// TestTypeParamsBoundAndDefaultScopes checks bound and default each get their
// own type variable scope in source order and can see the type parameters.
func TestTypeParamsBoundAndDefaultScopes(t *testing.T) {
	parsed, st := parseSymTable(t,
		"type X[T: int = list[T, str]] = T\n")
	tp := findModuleChild(t, st, "X")
	alias := parsed.Body[0].(*ast.TypeAlias)
	tv := alias.TypeParams[0]
	scopes := tp.TypeParamScopes[tv]
	if len(scopes) != 2 {
		t.Fatalf("TypeParamScopes[T] len = %d, want 2 (bound then default)", len(scopes))
	}
	if scopes[0].Type != TypeVariableBlock || scopes[0].Name != "T" ||
		scopes[1].Type != TypeVariableBlock || scopes[1].Name != "T" {
		t.Errorf("scopes = %v/%q, %v/%q", scopes[0].Type, scopes[0].Name, scopes[1].Type, scopes[1].Name)
	}
	if got := scopes[0].GetScope("int"); got != ScopeGlobalImplicit {
		t.Errorf("int scope in bound = %v, want ScopeGlobalImplicit", got)
	}
	if got := scopes[1].GetScope("list"); got != ScopeGlobalImplicit {
		t.Errorf("list scope in default = %v, want ScopeGlobalImplicit", got)
	}
	// T referenced in its own default becomes free in the default scope and a
	// cell in the type parameter block.
	if got := scopes[1].GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in default = %v, want ScopeFree", got)
	}
	if got := tp.GetScope("T"); got != ScopeCell {
		t.Errorf("T scope = %v, want ScopeCell", got)
	}
}

// TestTypeParamsDefaultsOuter checks function default values are parsed in the
// enclosing scope (they cannot see the type parameters), while annotations
// are parsed in the type parameter scope. .kwdefaults appears only when a
// keyword-only parameter has a default.
func TestTypeParamsDefaultsOuter(t *testing.T) {
	_, st := parseSymTable(t,
		"G = 1\n"+
			"def f[T](x=G, *, z=2) -> T:\n"+
			"    pass\n")
	tp := findModuleChild(t, st, "f")
	if tp.Type != TypeParamsBlock {
		t.Fatalf("f child type = %v, want TypeParamsBlock", tp.Type)
	}
	if got := tp.GetScope("G"); got != ScopeInvalid {
		t.Errorf("G scope in type parameter block = %v, want absent (defaults are outer)", got)
	}
	if got := tp.GetScope("T"); got != ScopeLocal {
		t.Errorf("T scope = %v, want ScopeLocal (only the annotation uses it)", got)
	}
	if got := tp.Symbols["T"].Flags; got&DefUse == 0 || got&DefTypeParam == 0 {
		t.Errorf("T flags = %v, want DefTypeParam|DefUse", got)
	}
	// G is a module global read by the default expression.
	if _, hasG := st.Symbols["G"]; !hasG {
		t.Error("module symbols lack G")
	} else if st.Symbols["G"].Flags&DefLocal == 0 {
		t.Errorf("module G flags = %v, want DefLocal", st.Symbols["G"].Flags)
	}
	if got := tp.Varnames; len(got) != 2 || got[0] != ".defaults" || got[1] != ".kwdefaults" {
		t.Errorf("Varnames = %v, want [.defaults .kwdefaults]", got)
	}

	// A keyword-only parameter without a default does not need .kwdefaults.
	_, st2 := parseSymTable(t, "def g[T](*, z):\n    pass\n")
	tp2 := findModuleChild(t, st2, "g")
	if got := tp2.Varnames; len(got) != 1 || got[0] != ".defaults" {
		t.Errorf("Varnames = %v, want [.defaults] for no keyword default", got)
	}
}

// TestTypeParamsClassDict checks a PEP 695 annotation scope inside a class
// captures the class namespace: the class is marked NeedsClassDict, the
// annotation scope is ClassDictScope and references the free __classdict__,
// and class-local names are recorded as implicit globals in it.
func TestTypeParamsClassDict(t *testing.T) {
	_, st := parseSymTable(t,
		"class K:\n"+
			"    A = 1\n"+
			"    type Y = A\n"+
			"    class C[T: A]:\n"+
			"        pass\n")
	k := findModuleChild(t, st, "K")
	if k.Type != ClassBlock {
		t.Fatalf("K type = %v, want ClassBlock", k.Type)
	}
	if !k.NeedsClassDict {
		t.Error("K NeedsClassDict = false, want true")
	}
	if _, ok := k.Symbols["__classdict__"]; ok {
		t.Error("K symbols contain __classdict__, want hidden (CPython omits it)")
	}
	alias := findTypedChild(t, k, TypeAliasBlock, "Y")
	if !alias.ClassDictScope {
		t.Error("alias Y ClassDictScope = false, want true")
	}
	if got := alias.GetScope("__classdict__"); got != ScopeFree {
		t.Errorf("__classdict__ scope in alias = %v, want ScopeFree", got)
	}
	if got := alias.GetScope("A"); got != ScopeGlobalImplicit {
		t.Errorf("A scope in alias = %v, want ScopeGlobalImplicit (classdict lookup)", got)
	}
	tp := findTypedChild(t, k, TypeParamsBlock, "C")
	if !tp.ClassDictScope {
		t.Error("type params scope of nested generic class C is not ClassDictScope")
	}
	boundScopes := tp.TypeParamScopes[typeParamNodeNamed(t, tp, "T")]
	if len(boundScopes) != 1 {
		t.Fatalf("C bound scope len = %d, want 1", len(boundScopes))
	}
	if got := boundScopes[0].GetScope("A"); got != ScopeGlobalImplicit {
		t.Errorf("A scope in C bound = %v, want ScopeGlobalImplicit", got)
	}
}

// typeParamNodeNamed returns the type parameter node with the given name from
// a TypeParamsBlock's TypeParamScopes map.
func typeParamNodeNamed(t *testing.T, st *SymTable, name string) ast.Ast {
	t.Helper()
	for node := range st.TypeParamScopes {
		switch v := node.(type) {
		case *ast.TypeVar:
			if string(v.Name) == name {
				return node
			}
		case *ast.TypeVarTuple:
			if string(v.Name) == name {
				return node
			}
		case *ast.ParamSpec:
			if string(v.Name) == name {
				return node
			}
		}
	}
	t.Fatalf("no type parameter named %q in TypeParamScopes", name)
	return nil
}

// TestTypeParamsAliasClosure checks an alias's lazy value captures an
// enclosing function local as a cell and sees it as a free variable.
func TestTypeParamsAliasClosure(t *testing.T) {
	_, st := parseSymTable(t,
		"def outer():\n"+
			"    z = 1\n"+
			"    type A = z\n"+
			"    return A\n")
	outer := findModuleChild(t, st, "outer")
	if got := outer.GetScope("z"); got != ScopeCell {
		t.Errorf("z scope in outer = %v, want ScopeCell", got)
	}
	if got := outer.GetScope("A"); got != ScopeLocal {
		t.Errorf("A scope in outer = %v, want ScopeLocal", got)
	}
	alias := findTypedChild(t, outer, TypeAliasBlock, "A")
	if got := alias.GetScope("z"); got != ScopeFree {
		t.Errorf("z scope in alias = %v, want ScopeFree", got)
	}
}

// typeParamSymTableError returns the SyntaxError message NewSymTable reports
// for src, or "" when NewSymTable succeeds.
func typeParamSymTableError(t *testing.T, src string) string {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	_, err = NewSymTable(parsed, "<string>")
	if err == nil {
		return ""
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Fatalf("NewSymTable(%q) error = %#v, want SyntaxError", src, err)
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("NewSymTable(%q) SyntaxError has no message: %#v", src, exc)
	}
	msg, _ := args[0].(pytypes.String)
	return string(msg)
}

// TestTypeParamsSymTableErrors checks the compile-time SyntaxErrors the
// symtable raises for duplicate type parameters and nonlocal type parameters,
// and that the default-order and global cases are accepted here as CPython
// 3.15's symtable does (the default order check lives in the compiler).
func TestTypeParamsSymTableErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"type X[T, T] = int", "duplicate type parameter 'T'"},
		{"def f[T, T](): pass", "duplicate type parameter 'T'"},
		{"class C[T, T]: pass", "duplicate type parameter 'T'"},
		{"def f[T]():\n    def g():\n        nonlocal T", "nonlocal binding not allowed for type parameter 'T'"},
	}
	for _, tc := range tests {
		if got := typeParamSymTableError(t, tc.src); got != tc.want {
			t.Errorf("NewSymTable(%q) error = %q, want %q", tc.src, got, tc.want)
		}
	}
	for _, src := range []string{
		"type X[T=int, U] = int",
		"def f[T]():\n    global T\n    return T",
	} {
		if got := typeParamSymTableError(t, src); got != "" {
			t.Errorf("NewSymTable(%q) error = %q, want success", src, got)
		}
	}
	// The duplicate message includes the second parameter's position.
	parsed, _ := parser.ParseString("type X[T, T] = int\n", pytypes.ExecMode)
	_, err := NewSymTable(parsed, "<string>")
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error = %#v, want *pytypes.Exception", err)
	}
	off, _ := pytypes.GetAttrString(exc, "offset")
	if off != pytypes.Int(11) {
		t.Errorf("duplicate offset = %v, want 11", off)
	}
	if !strings.Contains(exc.Error(), "duplicate type parameter") {
		t.Errorf("error text = %q", exc.Error())
	}
}

// TestTypeParamsVariadicAndAnnotations checks TypeVarTuple/ParamSpec defaults,
// their type variable scopes, and vararg/keyword annotations parsed in the
// type parameter scope.
func TestTypeParamsVariadicAndAnnotations(t *testing.T) {
	mod, st := parseSymTable(t,
		"type X[*Ts = *tuple[int], **P = int] = int\n"+
			"def f[T](*args: T, **kw: T) -> T:\n"+
			"    pass\n")
	tp := findModuleChild(t, st, "X")
	alias := mod.Body[0].(*ast.TypeAlias)
	for _, param := range alias.TypeParams {
		scopes := tp.TypeParamScopes[param]
		if len(scopes) != 1 || scopes[0].Type != TypeVariableBlock {
			t.Fatalf("default scopes for %T = %v, want one TypeVariableBlock", param, scopes)
		}
	}
	if got := tp.Symbols["Ts"].Flags; got&DefTypeParam == 0 {
		t.Errorf("Ts flags = %v, want DefTypeParam", got)
	}
	if got := tp.Symbols["P"].Flags; got&DefTypeParam == 0 {
		t.Errorf("P flags = %v, want DefTypeParam", got)
	}
	ft := findModuleChild(t, st, "f")
	if got := ft.GetScope("args"); got != ScopeInvalid {
		t.Errorf("args scope in type params = %v, want absent (function arg)", got)
	}
	if got := ft.Symbols["T"].Flags; got&DefTypeParam == 0 || got&DefUse == 0 {
		t.Errorf("T flags = %v, want DefTypeParam|DefUse", got)
	}
	body := findTypedChild(t, ft, FunctionBlock, "f")
	for _, name := range []string{"args", "kw"} {
		if got := body.GetScope(name); got != ScopeLocal {
			t.Errorf("%s scope = %v, want ScopeLocal", name, got)
		}
	}
}

// TestTypeParamsInClass checks a generic method inside a class gets a
// class-namespace aware type parameter scope while its body function does not
// inherit the classdict lookup.
func TestTypeParamsInClass(t *testing.T) {
	_, st := parseSymTable(t,
		"class K:\n"+
			"    A = 1\n"+
			"    def f[T]() -> A:\n"+
			"        return T\n")
	k := findModuleChild(t, st, "K")
	if !k.NeedsClassDict {
		t.Error("K NeedsClassDict = false, want true")
	}
	tp := findTypedChild(t, k, TypeParamsBlock, "f")
	if !tp.ClassDictScope {
		t.Error("type parameter scope of class member f is not ClassDictScope")
	}
	if got := tp.GetScope("__classdict__"); got != ScopeFree {
		t.Errorf("__classdict__ scope = %v, want ScopeFree", got)
	}
	if got := tp.GetScope("A"); got != ScopeGlobalImplicit {
		t.Errorf("A scope in annotation = %v, want ScopeGlobalImplicit", got)
	}
	body := findTypedChild(t, tp, FunctionBlock, "f")
	if body.ClassDictScope {
		t.Error("function body f.ClassDictScope = true, want false (methods do not see class namespace)")
	}
	if _, ok := body.Symbols["__classdict__"]; ok {
		t.Error("function body has __classdict__ symbol, want it removed")
	}
	if got := body.GetScope("T"); got != ScopeFree {
		t.Errorf("T scope in body = %v, want ScopeFree", got)
	}
}
