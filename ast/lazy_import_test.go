// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 32 lazy import AST fields: Import.IsLazy and
// ImportFrom.IsLazy carry CPython 3.15's is_lazy value, Dump names the field
// is_lazy in CPython's position and omits it when 0 (the golden-preserving
// convention of is_async), and Walk still visits the aliases.

package ast_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseLazyModule parses src in exec mode and returns its module node.
func parseLazyModule(t *testing.T, src string) *ast.Module {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	mod, ok := parsed.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) = %T, want *ast.Module", src, parsed)
	}
	return mod
}

// TestLazyImportASTFields checks the is_lazy values and node positions for
// plain, lazy and aliased forms, including the relative and star forms.
func TestLazyImportASTFields(t *testing.T) {
	tests := []struct {
		name       string
		src        string
		wantImport bool
		wantLazy   int
		wantName   string
		wantAsName string
		wantModule string
		wantLevel  int
		wantLine   int
		wantCol    int
	}{
		{name: "lazy import", src: "lazy import os\n", wantImport: true, wantLazy: 1, wantName: "os", wantLine: 1, wantCol: 0},
		{name: "lazy import as", src: "lazy import os as o\n", wantImport: true, wantLazy: 1, wantName: "os", wantAsName: "o", wantLine: 1, wantCol: 0},
		{name: "lazy import dotted", src: "lazy import os.path\n", wantImport: true, wantLazy: 1, wantName: "os.path", wantLine: 1, wantCol: 0},
		{name: "plain import", src: "import os\n", wantImport: true, wantLazy: 0, wantName: "os", wantLine: 1, wantCol: 0},
		{name: "import lazy name", src: "import lazy\n", wantImport: true, wantLazy: 0, wantName: "lazy", wantLine: 1, wantCol: 0},
		{name: "lazy from", src: "lazy from os import path\n", wantImport: false, wantLazy: 1, wantModule: "os", wantName: "path", wantLine: 1, wantCol: 0},
		{name: "lazy from relative", src: "lazy from ..os import path as p\n", wantImport: false, wantLazy: 1, wantModule: "os", wantName: "path", wantAsName: "p", wantLevel: 2, wantLine: 1, wantCol: 0},
		{name: "lazy from star", src: "lazy from os import *\n", wantImport: false, wantLazy: 1, wantModule: "os", wantName: "*", wantLine: 1, wantCol: 0},
		{name: "plain from", src: "from os import path\n", wantImport: false, wantLazy: 0, wantModule: "os", wantName: "path", wantLine: 1, wantCol: 0},
		{name: "indented lazy from", src: "def f():\n    lazy from os import path\n", wantImport: false, wantLazy: 1, wantModule: "os", wantName: "path", wantLine: 2, wantCol: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mod := parseLazyModule(t, tc.src)
			stmt := mod.Body[0]
			if tc.name == "indented lazy from" {
				fn, ok := stmt.(*ast.FunctionDef)
				if !ok || len(fn.Body) != 1 {
					t.Fatalf("statement = %#v, want FunctionDef with one statement", stmt)
				}
				stmt = fn.Body[0]
			}
			if tc.wantImport {
				imp, ok := stmt.(*ast.Import)
				if !ok {
					t.Fatalf("statement is %T, want *ast.Import", stmt)
				}
				if imp.IsLazy != tc.wantLazy {
					t.Errorf("IsLazy = %d, want %d", imp.IsLazy, tc.wantLazy)
				}
				if len(imp.Names) != 1 {
					t.Fatalf("Names has %d entries, want 1", len(imp.Names))
				}
				if imp.Names[0].Name != ast.Identifier(tc.wantName) {
					t.Errorf("Name = %q, want %q", imp.Names[0].Name, tc.wantName)
				}
				if imp.Names[0].AsName != ast.Identifier(tc.wantAsName) {
					t.Errorf("AsName = %q, want %q", imp.Names[0].AsName, tc.wantAsName)
				}
				if got := imp.Type().Name; got != "Import" {
					t.Errorf("Type().Name = %q, want Import", got)
				}
			} else {
				imp, ok := stmt.(*ast.ImportFrom)
				if !ok {
					t.Fatalf("statement is %T, want *ast.ImportFrom", stmt)
				}
				if imp.IsLazy != tc.wantLazy {
					t.Errorf("IsLazy = %d, want %d", imp.IsLazy, tc.wantLazy)
				}
				if imp.Module != ast.Identifier(tc.wantModule) {
					t.Errorf("Module = %q, want %q", imp.Module, tc.wantModule)
				}
				if imp.Level != tc.wantLevel {
					t.Errorf("Level = %d, want %d", imp.Level, tc.wantLevel)
				}
				if len(imp.Names) != 1 {
					t.Fatalf("Names has %d entries, want 1", len(imp.Names))
				}
				if imp.Names[0].Name != ast.Identifier(tc.wantName) {
					t.Errorf("Name = %q, want %q", imp.Names[0].Name, tc.wantName)
				}
				if imp.Names[0].AsName != ast.Identifier(tc.wantAsName) {
					t.Errorf("AsName = %q, want %q", imp.Names[0].AsName, tc.wantAsName)
				}
				if got := imp.Type().Name; got != "ImportFrom" {
					t.Errorf("Type().Name = %q, want ImportFrom", got)
				}
			}
			if stmt.GetLineno() != tc.wantLine || stmt.GetColOffset() != tc.wantCol {
				t.Errorf("position = %d:%d, want %d:%d", stmt.GetLineno(), stmt.GetColOffset(), tc.wantLine, tc.wantCol)
			}
		})
	}
}

// TestLazyImportDump checks that is_lazy appears in CPython's field position
// for a lazy import and is omitted when 0 so the 3.4 golden data does not
// gain is_lazy=0 on plain imports.
func TestLazyImportDump(t *testing.T) {
	lazyImport := ast.Dump(parseLazyModule(t, "lazy import os\n"))
	wantImport := "Module(body=[Import(names=[alias(name='os', asname=None)], is_lazy=1)])"
	if lazyImport != wantImport {
		t.Errorf("lazy import Dump = %q, want %q", lazyImport, wantImport)
	}
	plainImport := ast.Dump(parseLazyModule(t, "import os\n"))
	wantPlainImport := "Module(body=[Import(names=[alias(name='os', asname=None)])])"
	if plainImport != wantPlainImport {
		t.Errorf("plain import Dump = %q, want %q", plainImport, wantPlainImport)
	}
	lazyFrom := ast.Dump(parseLazyModule(t, "lazy from os import path\n"))
	wantFrom := "Module(body=[ImportFrom(module='os', names=[alias(name='path', asname=None)], level=0, is_lazy=1)])"
	if lazyFrom != wantFrom {
		t.Errorf("lazy from Dump = %q, want %q", lazyFrom, wantFrom)
	}
	plainFrom := ast.Dump(parseLazyModule(t, "from os import path\n"))
	if strings.Contains(plainFrom, "is_lazy") {
		t.Errorf("plain from Dump = %q, want no is_lazy field", plainFrom)
	}
}

// TestLazyImportWalk checks that Walk on a lazy import still visits the node
// and its alias children, and that the soft keyword stays an ordinary name in
// assignments and attribute targets.
func TestLazyImportWalk(t *testing.T) {
	mod := parseLazyModule(t, "lazy import os\n")
	var nodes []string
	ast.Walk(mod, func(node ast.Ast) bool {
		nodes = append(nodes, node.Type().Name)
		return true
	})
	want := []string{"Module", "Import", "Alias"}
	if len(nodes) != len(want) {
		t.Fatalf("Walk visited %v, want %v", nodes, want)
	}
	for i := range want {
		if nodes[i] != want[i] {
			t.Errorf("Walk[%d] = %q, want %q", i, nodes[i], want[i])
		}
	}
	if assign, ok := parseLazyModule(t, "lazy = 1\n").Body[0].(*ast.Assign); !ok {
		t.Fatalf("lazy = 1 is %T, want *ast.Assign", assign)
	} else if name, ok := assign.Targets[0].(*ast.Name); !ok || name.Id != "lazy" {
		t.Errorf("lazy = 1 target = %#v, want Name(lazy)", assign.Targets[0])
	}
	if _, ok := parseLazyModule(t, "lazy.x = 1\n").Body[0].(*ast.Assign); !ok {
		t.Fatal("lazy.x = 1 is not an assignment")
	}
}
