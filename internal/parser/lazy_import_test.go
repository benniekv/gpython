// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 32 parser layer: the lazy soft keyword sets IsLazy on
// Import and ImportFrom, stays an ordinary name everywhere else, and the
// invalid 'from ... lazy import' rule reports CPython 3.15.2's message and
// range.

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseLazyStmt parses src in exec mode and returns its first statement.
func parseLazyStmt(t *testing.T, src string) ast.Stmt {
	t.Helper()
	parsed, err := ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	mod, ok := parsed.(*ast.Module)
	if !ok || len(mod.Body) == 0 {
		t.Fatalf("ParseString(%q) = %#v, want a module with one statement", src, parsed)
	}
	return mod.Body[0]
}

// lazySyntaxErrorParts returns the exception message and the four position
// attributes of a parser error.
func lazySyntaxErrorParts(t *testing.T, err error) (msg string, lineno, offset, endLineno, endOffset int) {
	t.Helper()
	if err == nil {
		t.Fatal("expected a syntax error, got nil")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T, want *pytypes.Exception", err)
	}
	if !pytypes.IsException(pytypes.SyntaxError, exc) {
		t.Fatalf("error type is %v, want SyntaxError", exc.Type())
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("SyntaxError args = %#v, want a message", exc.Args)
	}
	msgStr, ok := args[0].(pytypes.String)
	if !ok {
		t.Fatalf("SyntaxError message = %#v, want str", args[0])
	}
	msg = string(msgStr)
	getInt := func(key string) int {
		v, ok := exc.Dict.Get(key)
		if !ok {
			t.Fatalf("SyntaxError has no %s: %v", key, exc.Dict)
		}
		n, ok := v.(pytypes.Int)
		if !ok {
			t.Fatalf("SyntaxError %s = %#v, want int", key, v)
		}
		out, convErr := n.GoInt()
		if convErr != nil {
			t.Fatalf("SyntaxError %s = %v: %v", key, v, convErr)
		}
		return out
	}
	return string(msg), getInt("lineno"), getInt("offset"), getInt("end_lineno"), getInt("end_offset")
}

// TestLazyImportParserAST checks IsLazy and positions for every lazy and
// plain import form the actions build.
func TestLazyImportParserAST(t *testing.T) {
	tests := []struct {
		name       string
		src        string
		wantImport bool
		wantLazy   int
		wantModule string
		wantLevel  int
		wantName   string
		wantAsName string
		wantLine   int
		wantCol    int
	}{
		{name: "lazy import", src: "lazy import os\n", wantImport: true, wantLazy: 1, wantName: "os", wantLine: 1, wantCol: 0},
		{name: "lazy import as", src: "lazy import os as o\n", wantImport: true, wantLazy: 1, wantName: "os", wantAsName: "o", wantLine: 1, wantCol: 0},
		{name: "lazy import multiple", src: "lazy import os, sys\n", wantImport: true, wantLazy: 1, wantName: "os", wantLine: 1, wantCol: 0},
		{name: "plain import", src: "import os\n", wantImport: true, wantLazy: 0, wantName: "os", wantLine: 1, wantCol: 0},
		{name: "lazy from", src: "lazy from os import path\n", wantLazy: 1, wantModule: "os", wantName: "path", wantLine: 1, wantCol: 0},
		{name: "lazy from as", src: "lazy from os import path as p\n", wantLazy: 1, wantModule: "os", wantName: "path", wantAsName: "p", wantLine: 1, wantCol: 0},
		{name: "lazy from relative", src: "lazy from ..os import path\n", wantLazy: 1, wantModule: "os", wantName: "path", wantLevel: 2, wantLine: 1, wantCol: 0},
		{name: "lazy from dots only", src: "lazy from . import x\n", wantLazy: 1, wantModule: "", wantName: "x", wantLevel: 1, wantLine: 1, wantCol: 0},
		{name: "lazy from star", src: "lazy from os import *\n", wantLazy: 1, wantModule: "os", wantName: "*", wantLine: 1, wantCol: 0},
		{name: "plain from", src: "from os import path\n", wantLazy: 0, wantModule: "os", wantName: "path", wantLine: 1, wantCol: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt := parseLazyStmt(t, tc.src)
			var gotLazy, gotLevel int
			var gotModule string
			var gotNames []*ast.Alias
			if tc.wantImport {
				imp, ok := stmt.(*ast.Import)
				if !ok {
					t.Fatalf("statement is %T, want *ast.Import", stmt)
				}
				gotLazy, gotNames = imp.IsLazy, imp.Names
			} else {
				imp, ok := stmt.(*ast.ImportFrom)
				if !ok {
					t.Fatalf("statement is %T, want *ast.ImportFrom", stmt)
				}
				gotLazy, gotLevel, gotModule, gotNames = imp.IsLazy, imp.Level, string(imp.Module), imp.Names
			}
			if gotLazy != tc.wantLazy {
				t.Errorf("IsLazy = %d, want %d", gotLazy, tc.wantLazy)
			}
			if gotLevel != tc.wantLevel {
				t.Errorf("Level = %d, want %d", gotLevel, tc.wantLevel)
			}
			if gotModule != tc.wantModule {
				t.Errorf("Module = %q, want %q", gotModule, tc.wantModule)
			}
			if len(gotNames) == 0 || gotNames[0].Name != ast.Identifier(tc.wantName) {
				t.Fatalf("Names[0] = %#v, want %q", gotNames, tc.wantName)
			}
			if gotNames[0].AsName != ast.Identifier(tc.wantAsName) {
				t.Errorf("AsName = %q, want %q", gotNames[0].AsName, tc.wantAsName)
			}
			if stmt.GetLineno() != tc.wantLine || stmt.GetColOffset() != tc.wantCol {
				t.Errorf("position = %d:%d, want %d:%d", stmt.GetLineno(), stmt.GetColOffset(), tc.wantLine, tc.wantCol)
			}
		})
	}
}

// TestLazyImportParserAuxiliary checks forms around the soft keyword: a lazy
// import inside a function still parses (the compiler rejects it), and
// `lazy` stays an ordinary NAME in assignments, targets, parameters, alias
// names and attribute names.
func TestLazyImportParserAuxiliary(t *testing.T) {
	fn, ok := parseLazyStmt(t, "def f():\n    lazy import os\n").(*ast.FunctionDef)
	if !ok || len(fn.Body) != 1 {
		t.Fatalf("function body = %#v, want one statement", fn)
	}
	imp, ok := fn.Body[0].(*ast.Import)
	if !ok || imp.IsLazy != 1 {
		t.Fatalf("function statement = %#v, want lazy Import", fn.Body[0])
	}
	if imp.GetLineno() != 2 || imp.GetColOffset() != 4 {
		t.Errorf("nested Import position = %d:%d, want 2:4", imp.GetLineno(), imp.GetColOffset())
	}

	assign, ok := parseLazyStmt(t, "lazy = 1\n").(*ast.Assign)
	if !ok {
		t.Fatal("lazy = 1 is not an Assign")
	}
	if _, ok := assign.Targets[0].(*ast.Name); !ok {
		t.Errorf("lazy = 1 target is %T, want *ast.Name", assign.Targets[0])
	}
	if _, ok := parseLazyStmt(t, "lazy.x = 1\n").(*ast.Assign); !ok {
		t.Fatal("lazy.x = 1 is not an Assign")
	}
	call, ok := parseLazyStmt(t, "lazy(1)\n").(*ast.ExprStmt)
	if !ok {
		t.Fatal("lazy(1) is not an ExprStmt")
	}
	if fn, ok := call.Value.(*ast.Call); !ok {
		t.Errorf("lazy(1) value is %T, want *ast.Call", call.Value)
	} else if name, ok := fn.Func.(*ast.Name); !ok || name.Id != "lazy" {
		t.Errorf("lazy(1) func = %#v, want Name(lazy)", fn.Func)
	}
	paramFn, ok := parseLazyStmt(t, "def f(lazy):\n    return lazy\n").(*ast.FunctionDef)
	if !ok || len(paramFn.Args.Args) != 1 || paramFn.Args.Args[0].Arg != "lazy" {
		t.Errorf("parameter named lazy not parsed: %#v", paramFn)
	}
	if imp, ok := parseLazyStmt(t, "import os as lazy\n").(*ast.Import); !ok || imp.Names[0].AsName != "lazy" {
		t.Errorf("import os as lazy = %#v, want AsName lazy", imp)
	}
	if imp, ok := parseLazyStmt(t, "lazy from os import path as lazy\n").(*ast.ImportFrom); !ok || imp.Names[0].AsName != "lazy" {
		t.Errorf("lazy from ... as lazy = %#v, want AsName lazy", imp)
	}
	if imp, ok := parseLazyStmt(t, "import lazy\n").(*ast.Import); !ok || imp.Names[0].Name != "lazy" || imp.IsLazy != 0 {
		t.Errorf("import lazy = %#v, want plain Import of lazy", imp)
	}
}

// TestLazyImportInvalidFromRule checks the invalid_import_from rule's
// measured message and range for the 'from ... lazy import' mistake.
func TestLazyImportInvalidFromRule(t *testing.T) {
	tests := []struct {
		name                  string
		src                   string
		msg                   string
		line, offset, endLine int
		endOffset             int
	}{
		{
			name: "absolute", src: "from os lazy import path\n",
			msg:  "use 'lazy from ... ' instead of 'from ... lazy import'",
			line: 1, offset: 9, endLine: 1, endOffset: 13,
		},
		{
			name: "relative name", src: "from .os lazy import path\n",
			msg:  "use 'lazy from ... ' instead of 'from ... lazy import'",
			line: 1, offset: 10, endLine: 1, endOffset: 14,
		},
		{
			name: "short names", src: "from x lazy import y\n",
			msg:  "use 'lazy from ... ' instead of 'from ... lazy import'",
			line: 1, offset: 8, endLine: 1, endOffset: 12,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseString(tc.src, pytypes.ExecMode)
			msg, line, offset, endLine, endOffset := lazySyntaxErrorParts(t, err)
			if msg != tc.msg || line != tc.line || offset != tc.offset || endLine != tc.endLine || endOffset != tc.endOffset {
				t.Errorf("error = %q %d:%d-%d:%d, want %q %d:%d-%d:%d",
					msg, line, offset, endLine, endOffset,
					tc.msg, tc.line, tc.offset, tc.endLine, tc.endOffset)
			}
		})
	}
}

// TestLazyImportFromDotLazyParses checks that 'from . lazy import x' parses
// as the module named lazy without the invalid_import_from error (CPython
// parses it the same way but also emits a SyntaxWarning, which gpython has
// no warnings machinery for).
func TestLazyImportFromDotLazyParses(t *testing.T) {
	stmt, ok := parseLazyStmt(t, "from . lazy import x\n").(*ast.ImportFrom)
	if !ok {
		t.Fatalf("from . lazy import x is %T, want *ast.ImportFrom", stmt)
	}
	if stmt.Module != "lazy" || stmt.Level != 1 || stmt.IsLazy != 0 {
		t.Errorf("parsed as module=%q level=%d is_lazy=%d, want lazy 1 0", stmt.Module, stmt.Level, stmt.IsLazy)
	}
}
