// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 24 symtable handling of ast.TryStar: its scope rules
// match ast.Try (the try body, handlers, else and finally are walked in the
// current block; an `except* ... as e` binds e as a local of the enclosing
// function or module, and nested definitions still get child scopes).

package symtable

import (
	"testing"
)

// TestTryStarHandlerBinding checks that the `as e` name of an except*
// handler is a local of the enclosing function, assigned, and that the try
// statement creates no child scope of its own.
func TestTryStarHandlerBinding(t *testing.T) {
	_, st := parseSymTable(t, "def f():\n    try:\n        a\n    except* ValueError as e:\n        b\n")
	f := findModuleChild(t, st, "f")
	if len(f.Children) != 0 {
		t.Errorf("f has children %v, want none for a plain try/except*", childNames(f))
	}
	if got := f.GetScope("e"); got != ScopeLocal {
		t.Errorf("f scope of e = %v, want ScopeLocal", got)
	}
	sym := f.Symbols["e"]
	if sym.Flags&DefLocal == 0 {
		t.Errorf("e flags = %v, want DefLocal", sym.Flags)
	}
	if got := f.GetScope("ValueError"); got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("ValueError scope = %v, want global", got)
	}
}

// TestTryStarModuleAndNestedDef checks module-level except* handling and that
// a function defined inside an except* handler still gets its own child scope.
func TestTryStarModuleAndNestedDef(t *testing.T) {
	_, st := parseSymTable(t,
		"e = 0\ntry:\n    x\nexcept* ValueError as e:\n    def g():\n        return e\n    y\n")
	if got := st.GetScope("e"); got != ScopeLocal {
		t.Errorf("module scope of e = %v, want ScopeLocal (gpython module binding)", got)
	}
	if got := st.GetScope("x"); got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("module scope of x = %v, want global", got)
	}
	g := findModuleChild(t, st, "g")
	if got := g.GetScope("e"); got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("g scope of e = %v, want global (module variable is not a closure cell)", got)
	}
}

// TestTryStarFinallyAndElseScopes checks that names bound in else and finally
// are recorded in the enclosing scope.
func TestTryStarFinallyAndElseScopes(t *testing.T) {
	_, st := parseSymTable(t,
		"def f():\n    try:\n        pass\n    except* ValueError:\n        pass\n    else:\n        q = 1\n    finally:\n        r = 2\n")
	f := findModuleChild(t, st, "f")
	for _, name := range []string{"q", "r"} {
		if got := f.GetScope(name); got != ScopeLocal {
			t.Errorf("f scope of %s = %v, want ScopeLocal", name, got)
		}
	}
}
