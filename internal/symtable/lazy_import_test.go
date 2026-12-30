// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 32 symtable change: a lazy from-star import binds and
// marks optImportStar without the plain "import * only allowed at module
// level" error, leaving that error and the compiler's lazy placement
// validation to handle the lazy form, and lazy from-import names bind as
// DefImport exactly like plain imports.

package symtable

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// lazySymTable parses src and builds its symbol table.
func lazySymTable(t *testing.T, src string) (*SymTable, error) {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	return NewSymTable(parsed, "<lazy>")
}

// lazyChildOfType returns the first child symbol table of the given block
// type, or nil.
func lazyChildOfType(st *SymTable, typ BlockType) *SymTable {
	for _, child := range st.Children {
		if child.Type == typ {
			return child
		}
	}
	return nil
}

// TestSymTableLazyStarImport checks that the module-level and function-level
// lazy star imports build a symbol table (the compiler reports the lazy
// errors later) and set optImportStar, while the plain star import keeps its
// module-level-only SyntaxError.
func TestSymTableLazyStarImport(t *testing.T) {
	st, err := lazySymTable(t, "lazy from os import *\n")
	if err != nil {
		t.Fatalf("module lazy star import failed: %v", err)
	}
	if st.Unoptimized&optImportStar == 0 {
		t.Error("module lazy star import did not set optImportStar")
	}

	st, err = lazySymTable(t, "def f():\n    lazy from os import *\n")
	if err != nil {
		t.Fatalf("function lazy star import failed: %v", err)
	}
	fn := lazyChildOfType(st, FunctionBlock)
	if fn == nil {
		t.Fatalf("children = %#v, want a FunctionBlock", st.Children)
	}
	if fn.Unoptimized&optImportStar == 0 {
		t.Error("function lazy star import did not set optImportStar")
	}

	st, err = lazySymTable(t, "class C:\n    lazy from os import *\n")
	if err != nil {
		t.Fatalf("class lazy star import failed: %v", err)
	}
	cls := lazyChildOfType(st, ClassBlock)
	if cls == nil {
		t.Fatalf("children = %#v, want a ClassBlock", st.Children)
	}
	if cls.Unoptimized&optImportStar == 0 {
		t.Error("class lazy star import did not set optImportStar")
	}

	_, err = lazySymTable(t, "def f():\n    from os import *\n")
	if err == nil {
		t.Fatal("plain function star import succeeded, want SyntaxError")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || !pytypes.IsException(pytypes.SyntaxError, exc) {
		t.Fatalf("plain function star import error = %#v, want SyntaxError", err)
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 || !strings.Contains(string(args[0].(pytypes.String)), "import * only allowed at module level") {
		t.Errorf("plain function star import message = %#v, want import * only allowed at module level", exc.Args)
	}
}

// TestSymTableLazyFromNames checks that lazy from-import events bind each
// non-star alias as DefImport, with the as-name winning and dotted from-import
// names staying intact.
func TestSymTableLazyFromNames(t *testing.T) {
	st, err := lazySymTable(t, "lazy from a.b import c, d as e\n")
	if err != nil {
		t.Fatalf("NewSymTable failed: %v", err)
	}
	for _, name := range []string{"c", "e"} {
		sym, ok := st.Symbols[name]
		if !ok {
			t.Errorf("symbol %q missing from %v", name, st.Symbols)
			continue
		}
		if sym.Flags&DefImport == 0 {
			t.Errorf("symbol %q flags = %v, want DefImport", name, sym.Flags)
		}
	}
	if _, ok := st.Symbols["d"]; ok {
		t.Error("aliased name d was bound in addition to e")
	}
}
