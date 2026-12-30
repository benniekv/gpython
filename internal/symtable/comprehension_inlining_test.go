// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 23 symtable change: list, set and dict comprehensions
// compile inline (PEP 709), so their symbol table is a detached lexical scope
// whose symbols merge into the enclosing scope instead of a child FunctionBlock
// with .0 and _[1] entries. Generator expressions keep the nested function
// scope. The expected facts were measured from CPython 3.15.2/3.15.3
// symtable.symtable: an inlined comprehension has no child entry, and its
// iteration variable appears as a local of the enclosing function or module.

package symtable

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseSymTable parses src in exec mode and returns the analyzed symbol table.
func parseSymTable(t *testing.T, src string) (*ast.Module, *SymTable) {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	mod, ok := parsed.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Module", src, parsed)
	}
	st, err := NewSymTable(mod, "<string>")
	if err != nil {
		t.Fatalf("NewSymTable(%q) failed: %v", src, err)
	}
	return mod, st
}

// findModuleChild returns the analyzed SymTable of the module-level function
// or class named name.
func findModuleChild(t *testing.T, st *SymTable, name string) *SymTable {
	t.Helper()
	for _, child := range st.Children {
		if child.Name == name {
			return child
		}
	}
	t.Fatalf("module child %q not found; children: %v", name, childNames(st))
	return nil
}

// childNames collects child SymTable names for test diagnostics.
func childNames(st *SymTable) []string {
	names := make([]string, 0, len(st.Children))
	for _, child := range st.Children {
		names = append(names, child.Name)
	}
	return names
}

// findCompTable returns the detached inlined comprehension SymTable attached
// to the first AST node of type target in mod.
func findCompTable(t *testing.T, parent *SymTable, mod *ast.Module, target string) (ast.Ast, *SymTable) {
	t.Helper()
	var node ast.Ast
	ast.Walk(mod, func(n ast.Ast) bool {
		if node != nil {
			return false
		}
		switch target {
		case "listcomp":
			if _, ok := n.(*ast.ListComp); ok {
				node = n
			}
		case "setcomp":
			if _, ok := n.(*ast.SetComp); ok {
				node = n
			}
		case "dictcomp":
			if _, ok := n.(*ast.DictComp); ok {
				node = n
			}
		case "genexpr":
			if _, ok := n.(*ast.GeneratorExp); ok {
				node = n
			}
		}
		return node == nil
	})
	if node == nil {
		t.Fatalf("no %s AST node found", target)
	}
	comp := parent.FindChild(node)
	if comp == nil {
		t.Fatalf("no symtable for %s", target)
	}
	return node, comp
}

// TestSymTableInlinedComprehensionHasNoChild checks that a list, set or dict
// comprehension creates no child scope (CPython 3.15 measure), merges its
// iteration variable into the enclosing function as a local, and leaves no .0
// or _[1] entries; a generator expression still creates a nested <genexpr>
// child with .0.
func TestSymTableInlinedComprehensionHasNoChild(t *testing.T) {
	for _, test := range []struct {
		src   string
		scope string
		kind  string
	}{
		{"def f(lst):\n    return [x * 2 for x in lst]\n", "f", "listcomp"},
		{"def f(lst):\n    return {x * 2 for x in lst}\n", "f", "setcomp"},
		{"def f(lst):\n    return {x: x for x in lst}\n", "f", "dictcomp"},
	} {
		mod, st := parseSymTable(t, test.src)
		f := findModuleChild(t, st, test.scope)
		if len(f.Children) != 0 {
			t.Errorf("%s: %s has children %v, want none (PEP 709 inline)", test.kind, test.scope, childNames(f))
		}
		if len(st.Children) != 1 {
			t.Errorf("%s: module children = %v, want only f", test.kind, childNames(st))
		}
		x, ok := f.Symbols["x"]
		if !ok {
			t.Errorf("%s: enclosing %s lacks merged iteration symbol x", test.kind, test.scope)
			continue
		}
		if x.Scope != ScopeLocal {
			t.Errorf("%s: x scope = %v, want ScopeLocal", test.kind, x.Scope)
		}
		if x.Flags&DefLocal == 0 {
			t.Errorf("%s: x flags = %v, want DefLocal", test.kind, x.Flags)
		}
		if _, ok := f.Symbols[".0"]; ok {
			t.Errorf("%s: enclosing %s has synthetic .0 symbol, want none", test.kind, test.scope)
		}
		if _, ok := f.Symbols["_[1]"]; ok {
			t.Errorf("%s: enclosing %s has old _[1] temp symbol, want none", test.kind, test.scope)
		}
		_, comp := findCompTable(t, f, mod, test.kind)
		if !comp.inlinedComprehension {
			t.Errorf("%s: detatched lexical scope is not marked inlined", test.kind)
		}
		if comp.Parent != f {
			t.Errorf("%s: detached scope parent = %v, want f", test.kind, comp.Parent)
		}
		if len(comp.Children) != 0 {
			t.Errorf("%s: detached scope children = %v, want none", test.kind, childNames(comp))
		}
	}

	mod, st := parseSymTable(t, "def f(lst):\n    return (x * 2 for x in lst)\n")
	f := findModuleChild(t, st, "f")
	if len(f.Children) != 1 || f.Children[0].Name != "genexpr" {
		t.Fatalf("genexpr: children = %v, want one <genexpr>", childNames(f))
	}
	g := f.Children[0]
	if _, ok := g.Symbols[".0"]; !ok {
		t.Errorf("genexpr: child missing .0 implicit argument")
	}
	if _, ok := g.Symbols["x"]; !ok {
		t.Errorf("genexpr: child missing iteration variable x")
	}
	if len(st.Children) != 1 {
		t.Errorf("genexpr: module children = %v, want only f", childNames(st))
	}
	_ = mod
}

// TestSymTableNestedComprehensionsMerge checks that nested list/set/dict
// comprehensions merge every iteration target into the enclosing function as
// locals and create no child scopes, as CPython 3.15 reports (rows, r and c are
// all locals of nested with no child).
func TestSymTableNestedComprehensionsMerge(t *testing.T) {
	mod, st := parseSymTable(t, "def nested(rows):\n    return [[c for c in row] for row in rows]\n")
	f := findModuleChild(t, st, "nested")
	if len(f.Children) != 0 {
		t.Fatalf("nested: children = %v, want none", childNames(f))
	}
	for _, name := range []string{"row", "c"} {
		sym, ok := f.Symbols[name]
		if !ok {
			t.Errorf("nested: missing merged local %q", name)
			continue
		}
		if sym.Scope != ScopeLocal {
			t.Errorf("nested: %q scope = %v, want ScopeLocal", name, sym.Scope)
		}
	}
	if len(st.Children) != 1 {
		t.Errorf("nested: module children = %v, want only nested", childNames(st))
	}
	_ = mod
}

// TestSymTableInlinedComprehensionUsesMerge checks that a name used only in a
// comprehension is merged as a use of the enclosing scope, so a local stays a
// local (not a cell) and an undefined name becomes an implicit global.
func TestSymTableInlinedComprehensionUsesMerge(t *testing.T) {
	_, st := parseSymTable(t, "def f(lst):\n    y = 1\n    return [x + y + undefined for x in lst]\n")
	f := findModuleChild(t, st, "f")
	if f.GetScope("y") != ScopeLocal {
		t.Errorf("y scope = %v, want ScopeLocal", f.GetScope("y"))
	}
	if len(f.Find(ScopeCell, 0)) != 0 {
		t.Errorf("f cellvars = %v, want none (comprehension must not force cells)", f.Find(ScopeCell, 0))
	}
	if f.GetScope("undefined") != ScopeGlobalImplicit {
		t.Errorf("undefined scope = %v, want ScopeGlobalImplicit", f.GetScope("undefined"))
	}
	if f.GetScope("x") != ScopeLocal {
		t.Errorf("x scope = %v, want ScopeLocal", f.GetScope("x"))
	}
}

// TestResolveInlinedComprehensionScopes exercises every parent-scope branch of
// ResolveInlinedComprehension: function local, cell, free, explicit global,
// implicit global, class local (hidden), class free, module, nested inlined
// comprehension.
func TestResolveInlinedComprehensionScopes(t *testing.T) {
	check := func(t *testing.T, comp *SymTable, want map[string]Scope) {
		t.Helper()
		for name, scope := range want {
			got := comp.GetScope(name)
			if got != scope {
				t.Errorf("comprehension symbol %q scope = %v, want %v", name, got, scope)
			}
		}
	}

	// Function scope: locals, cell and implicit global.
	mod, st := parseSymTable(t, "def f(a):\n    y = 1\n    return [x + y + a + undefined for x in a]\n")
	f := findModuleChild(t, st, "f")
	_, comp := findCompTable(t, f, mod, "listcomp")
	comp.ResolveInlinedComprehension(f)
	check(t, comp, map[string]Scope{
		"x":         ScopeLocal,
		"y":         ScopeLocal,
		"a":         ScopeLocal,
		"undefined": ScopeGlobalImplicit,
	})

	// Function scope cell: the enclosing local is a cell because a lambda
	// inside the comprehension closes over it.
	mod, st = parseSymTable(t, "def f():\n    y = 1\n    return [x + y for x in [1] if (lambda: y)()]\n")
	f = findModuleChild(t, st, "f")
	if f.GetScope("y") != ScopeCell {
		t.Fatalf("y scope = %v, want ScopeCell", f.GetScope("y"))
	}
	_, comp = findCompTable(t, f, mod, "listcomp")
	comp.ResolveInlinedComprehension(f)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "y": ScopeCell})

	// Free variable from an outer function.
	mod, st = parseSymTable(t, "def outer():\n    z = 1\n    def inner():\n        return [x + z for x in [1]]\n    return inner\n")
	outer := findModuleChild(t, st, "outer")
	inner := findModuleChild(t, outer, "inner")
	_, comp = findCompTable(t, inner, mod, "listcomp")
	comp.ResolveInlinedComprehension(inner)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "z": ScopeFree})

	// Explicit global in the enclosing function.
	mod, st = parseSymTable(t, "def f():\n    global g\n    return [x + g for x in [1]]\n")
	f = findModuleChild(t, st, "f")
	_, comp = findCompTable(t, f, mod, "listcomp")
	comp.ResolveInlinedComprehension(f)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "g": ScopeGlobalExplicit})

	// Class body local z is not visible in the comprehension; an outer
	// function closure z stays free.
	mod, st = parseSymTable(t, "class C:\n    z = 5\n    y = [x + z for x in [1]]\n")
	c := findModuleChild(t, st, "C")
	_, comp = findCompTable(t, c, mod, "listcomp")
	comp.ResolveInlinedComprehension(c)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "z": ScopeGlobalImplicit})

	mod, st = parseSymTable(t, "def outer():\n    z = 7\n    class D:\n        y = [x + z for x in [1]]\n    return D\n")
	outer = findModuleChild(t, st, "outer")
	d := findModuleChild(t, outer, "D")
	_, comp = findCompTable(t, d, mod, "listcomp")
	comp.ResolveInlinedComprehension(d)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "z": ScopeFree})

	// Module scope: a module binding resolves as a global.
	mod, st = parseSymTable(t, "z = 1\nr = [x + z for x in [1]]\n")
	_, comp = findCompTable(t, st, mod, "listcomp")
	comp.ResolveInlinedComprehension(st)
	check(t, comp, map[string]Scope{"x": ScopeLocal, "z": ScopeGlobalImplicit})

	// Nested inlined comprehension: the inner target is a local and the outer
	// target is a local visible to the inner body.
	mod, st = parseSymTable(t, "def f(rows):\n    return [[c + r for c in row] for r in rows]\n")
	f = findModuleChild(t, st, "f")
	_, outerComp := findCompTable(t, f, mod, "listcomp")
	outerComp.ResolveInlinedComprehension(f)
	// Find the inner ListComp under the outer one: outerComp keeps its
	// detached children in LookupChild.
	var innerComp *SymTable
	for n, child := range outerComp.LookupChild {
		if _, ok := n.(*ast.ListComp); ok && child != outerComp {
			innerComp = child
			break
		}
	}
	if innerComp == nil {
		t.Fatal("inner comprehension symtable not found")
	}
	innerComp.ResolveInlinedComprehension(outerComp)
	check(t, innerComp, map[string]Scope{"c": ScopeLocal, "r": ScopeLocal})
}

// TestSymTableInlinedComprehensionErrors checks the PEP 572 errors still fire
// on the inlined path: rebinding an iteration variable, a walrus in an
// iterable, and a walrus in a class-body comprehension.
func TestSymTableInlinedComprehensionErrors(t *testing.T) {
	for _, test := range []struct {
		src string
		msg string
	}{
		{"x = [y := z for y in a]\n", "assignment expression cannot rebind comprehension iteration variable 'y'"},
		{"x = [y for z in (w := a)]\n", "assignment expression cannot be used in a comprehension iterable expression"},
		{"class C:\n    x = [y := 1 for _ in [0]]\n", "assignment expression within a comprehension cannot be used in a class body"},
	} {
		parsed, err := parser.ParseString(test.src, pytypes.ExecMode)
		if err != nil {
			t.Fatalf("ParseString(%q) failed: %v", test.src, err)
		}
		_, err = NewSymTable(parsed, "<string>")
		if err == nil {
			t.Errorf("NewSymTable(%q) succeeded, want %q", test.src, test.msg)
			continue
		}
		exc, ok := err.(*pytypes.Exception)
		if !ok {
			t.Errorf("NewSymTable(%q) error = %T, want *pytypes.Exception", test.src, err)
			continue
		}
		msg, strErr := pytypes.StrAsString(exc)
		if strErr != nil {
			t.Errorf("StrAsString(%q) failed: %v", test.src, strErr)
			continue
		}
		if !strings.Contains(msg, test.msg) {
			t.Errorf("NewSymTable(%q) error = %q, want substring %q", test.src, msg, test.msg)
		}
	}
}
