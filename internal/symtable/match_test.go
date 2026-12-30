// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 25 symtable handling of pattern matching: a match
// statement creates no scope, every capture form (capture/as, star, mapping
// rest) binds in the enclosing scope, subject/guard/key/class names are uses,
// and nested functions still create child scopes with the usual closure rules.

package symtable

import (
	"testing"
)

// TestMatchCapturesAreLocals checks that all capture forms bind locals of the
// enclosing function with no child scope for the match statement.
func TestMatchCapturesAreLocals(t *testing.T) {
	_, st := parseSymTable(t,
		"def f(s, g):\n"+
			"    match s:\n"+
			"        case [a, *rest]:\n"+
			"            x = a\n"+
			"        case {\"k\": v, **rem} if g:\n"+
			"            y = v\n"+
			"        case p as q:\n"+
			"            z = q\n")
	f := findModuleChild(t, st, "f")
	if len(f.Children) != 0 {
		t.Errorf("f has children %v, want none for a match statement", childNames(f))
	}
	for _, name := range []string{"a", "rest", "v", "rem", "p", "q", "x", "y", "z"} {
		if got := f.GetScope(name); got != ScopeLocal {
			t.Errorf("f scope of %s = %v, want ScopeLocal", name, got)
		}
		if f.Symbols[name].Flags&DefLocal == 0 {
			t.Errorf("%s flags = %v, want DefLocal", name, f.Symbols[name].Flags)
		}
	}
	// The subject s and guard g are uses, so only the parameters bind them.
	if got := f.GetScope("s"); got != ScopeLocal {
		t.Errorf("f scope of s = %v, want ScopeLocal parameter", got)
	}
	if got := f.GetScope("g"); got != ScopeLocal {
		t.Errorf("f scope of g = %v, want ScopeLocal parameter", got)
	}
}

// TestMatchValueClassAndMappingUses checks that names in value patterns,
// mapping keys, class patterns and guards are recorded as uses (free or
// global), not bindings.
func TestMatchValueClassAndMappingUses(t *testing.T) {
	_, st := parseSymTable(t,
		"def f(s):\n"+
			"    match s:\n"+
			"        case Color.RED:\n"+
			"            pass\n"+
			"        case {key.k: v}:\n"+
			"            pass\n"+
			"        case C(v) if guard():\n"+
			"            pass\n")
	f := findModuleChild(t, st, "f")
	for _, name := range []string{"Color", "key", "C", "guard"} {
		got := f.GetScope(name)
		if got != ScopeGlobalImplicit && got != ScopeGlobalExplicit && got != ScopeFree {
			t.Errorf("f scope of %s = %v, want use (global/free)", name, got)
		}
		if f.Symbols[name].Flags&DefUse == 0 {
			t.Errorf("%s flags = %v, want DefUse", name, f.Symbols[name].Flags)
		}
	}
}

// TestMatchClosureCell checks that a capture referenced by a nested function
// becomes a cell of the enclosing function while the match itself remains in
// that function's scope.
func TestMatchClosureCell(t *testing.T) {
	_, st := parseSymTable(t,
		"def outer(s):\n"+
			"    match s:\n"+
			"        case [a]:\n"+
			"            def inner():\n"+
			"                return a\n"+
			"    return inner\n")
	outer := findModuleChild(t, st, "outer")
	inner := findModuleChild(t, outer, "inner")
	if got := outer.GetScope("a"); got != ScopeCell {
		t.Errorf("outer scope of a = %v, want ScopeCell", got)
	}
	if got := inner.GetScope("a"); got != ScopeFree {
		t.Errorf("inner scope of a = %v, want ScopeFree", got)
	}
	if len(outer.Children) != 1 {
		t.Errorf("outer children = %v, want only inner", childNames(outer))
	}
}

// TestMatchClassBodyScope checks that a match in a class body binds captures
// as class locals and that a nested function does not close over them, as
// CPython's class scope rules require.
func TestMatchClassBodyScope(t *testing.T) {
	_, st := parseSymTable(t,
		"class C:\n"+
			"    match [1, 2]:\n"+
			"        case [a, b]:\n"+
			"            def g():\n"+
			"                return a\n")
	class := findModuleChild(t, st, "C")
	if got := class.GetScope("a"); got != ScopeLocal {
		t.Errorf("class scope of a = %v, want ScopeLocal", got)
	}
	if got := class.GetScope("b"); got != ScopeLocal {
		t.Errorf("class scope of b = %v, want ScopeLocal", got)
	}
	g := findModuleChild(t, class, "g")
	got := g.GetScope("a")
	if got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("g scope of a = %v, want global (class binding not visible in method)", got)
	}
}

// TestMatchModuleScope checks module-level match captures and a nested
// function's view of them.
func TestMatchModuleScope(t *testing.T) {
	_, st := parseSymTable(t,
		"match [1]:\n"+
			"    case [a]:\n"+
			"        def g():\n"+
			"            return a\n")
	if got := st.GetScope("a"); got != ScopeLocal {
		t.Errorf("module scope of a = %v, want ScopeLocal", got)
	}
	g := findModuleChild(t, st, "g")
	got := g.GetScope("a")
	if got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("g scope of a = %v, want global (module binding)", got)
	}
}

// TestMatchOrAndNestedCaptures checks that an or-pattern binds the shared
// names once and nested match captures stay in the same scope.
func TestMatchOrAndNestedCaptures(t *testing.T) {
	_, st := parseSymTable(t,
		"def f(s):\n"+
			"    match s:\n"+
			"        case [x, 1] | [1, x]:\n"+
			"            match [x]:\n"+
			"                case [y]:\n"+
			"                    return y\n")
	f := findModuleChild(t, st, "f")
	if len(f.Children) != 0 {
		t.Errorf("f children = %v, want none", childNames(f))
	}
	for _, name := range []string{"x", "y"} {
		if got := f.GetScope(name); got != ScopeLocal {
			t.Errorf("f scope of %s = %v, want ScopeLocal", name, got)
		}
	}
}
