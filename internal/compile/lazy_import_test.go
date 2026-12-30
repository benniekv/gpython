// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 32 lazy import compilation: a PEP 810 lazy import emits
// IMPORT_NAME mode 1 (the low two bits of the packed argument), the plain
// mode 0/2 rules stay unchanged, and the measured CPython 3.15.2 compile-time
// SyntaxError messages and statement ranges are produced for every illegal
// placement and for lazy star imports.

package compile

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// lazyCompileSyntaxError compiles src, requires a SyntaxError, and returns
// its message and the four measured position attributes.
func lazyCompileSyntaxError(t *testing.T, src string) (msg string, lineno, offset, endLineno, endOffset int) {
	t.Helper()
	_, err := Compile(src, "<lazy>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Fatalf("Compile(%q) succeeded, want SyntaxError", src)
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*pytypes.Exception)
		if !ok {
			t.Fatalf("Compile(%q) error value is %T, want *pytypes.Exception", src, e.Value)
		}
	default:
		t.Fatalf("Compile(%q) error is %T, want *pytypes.Exception", src, err)
	}
	if !pytypes.IsException(pytypes.SyntaxError, exc) {
		t.Fatalf("Compile(%q) error type is %v, want SyntaxError", src, exc.Type())
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("Compile(%q) args = %#v, want a message", src, exc.Args)
	}
	msgStr, ok := args[0].(pytypes.String)
	if !ok {
		t.Fatalf("Compile(%q) message = %#v, want str", src, args[0])
	}
	getInt := func(key string) int {
		v, ok := exc.Dict.Get(key)
		if !ok {
			t.Fatalf("Compile(%q) error has no %s: %v", src, key, exc.Dict)
		}
		n, ok := v.(pytypes.Int)
		if !ok {
			t.Fatalf("Compile(%q) error %s = %#v, want int", src, key, v)
		}
		out, convErr := n.GoInt()
		if convErr != nil {
			t.Fatalf("Compile(%q) error %s = %v: %v", src, key, v, convErr)
		}
		return out
	}
	return string(msgStr), getInt("lineno"), getInt("offset"), getInt("end_lineno"), getInt("end_offset")
}

// TestLazyImportMode checks mode 1 for lazy Import and ImportFrom at module
// scope and inside the constructs that stay in module scope, and checks that
// plain imports keep phase 14's modes (including a with body, which CPython
// does not treat as an exception handler).
func TestLazyImportMode(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		codeName string
		want     []struct {
			module string
			mode   uint32
		}
	}{
		{
			name: "lazy import",
			src:  "lazy import a",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import as",
			src:  "lazy import a.b as c",
			want: []struct {
				module string
				mode   uint32
			}{{"a.b", vm.ImportModeLazy}},
		},
		{
			name: "lazy import multiple",
			src:  "lazy import a, b",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}, {"b", vm.ImportModeLazy}},
		},
		{
			name: "lazy from",
			src:  "lazy from a import b",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy from relative",
			src:  "lazy from .a import b",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import in if",
			src:  "if 1:\n    lazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import in for",
			src:  "for i in []:\n    lazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import in while",
			src:  "while 0:\n    lazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import in with",
			src:  "with open('/dev/null') as f:\n    lazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import in match",
			src:  "match 1:\n    case 1:\n        lazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeLazy}},
		},
		{
			name: "lazy import after future",
			src:  "from __future__ import annotations\nlazy import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"__future__", vm.ImportModeEager}, {"a", vm.ImportModeLazy}},
		},
		{
			name: "plain import module",
			src:  "import a",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}},
		},
		{
			name: "plain import in with is eager",
			src:  "with open('/dev/null') as f:\n    import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}},
		},
		{
			name:     "plain import in with inside function is forced eager",
			src:      "def f():\n    with open('/dev/null') as x:\n        import a\n",
			codeName: "f",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "plain from star is forced eager",
			src:  "from a import *",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code := compileImportCode(t, tc.src)
			if tc.codeName != "" {
				code = findCode(code, tc.codeName)
				if code == nil {
					t.Fatalf("code object %q not found", tc.codeName)
				}
			}
			got := decodeImportNames(t, code)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d IMPORT_NAME instructions %+v, want %d", len(got), got, len(tc.want))
			}
			for i, want := range tc.want {
				if got[i].name != want.module || got[i].mode != want.mode {
					t.Errorf("IMPORT_NAME[%d] = %q mode %d, want %q mode %d",
						i, got[i].name, got[i].mode, want.module, want.mode)
				}
				wantRaw := vm.ImportNameArg(uint32(got[i].nameIndex), want.mode)
				if got[i].raw != wantRaw {
					t.Errorf("IMPORT_NAME[%d] raw arg = %d, want %d", i, got[i].raw, wantRaw)
				}
			}
		})
	}
}

// TestLazyImportLazyBytecode pins the exact emitted instructions for a lazy
// import (mode 1 at name index 0 gives argument 1) and a lazy from-import.
func TestLazyImportLazyBytecode(t *testing.T) {
	t.Run("lazy import a", func(t *testing.T) {
		code := compileImportCode(t, "lazy import a")
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 1}, // index 0 << 2 | mode 1
			{vm.STORE_NAME, 0},
			{vm.LOAD_CONST, 1},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})
	t.Run("lazy from a import b", func(t *testing.T) {
		code := compileImportCode(t, "lazy from a import b")
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 1}, // index 0 << 2 | mode 1
			{vm.IMPORT_FROM, 1},
			{vm.STORE_NAME, 1},
			{vm.POP_TOP, 0},
			{vm.LOAD_CONST, 2},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})
}

// TestLazyImportCompileErrors checks every measured CPython 3.15.2 lazy
// import compile-time error: message, placement precedence, statement start
// and end positions, and the multiline, comment, semicolon and backslash
// range shapes.
func TestLazyImportCompileErrors(t *testing.T) {
	tests := []struct {
		name                  string
		src                   string
		msg                   string
		line, offset, endLine int
		endOffset             int
	}{
		{
			name: "function",
			src:  "def f():\n    lazy import os\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "async function",
			src:  "async def f():\n    lazy import os\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "class",
			src:  "class C:\n    lazy import os\n",
			msg:  "lazy import not allowed inside classes",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "from import in function",
			src:  "def f():\n    lazy from os import path\n",
			msg:  "lazy from ... import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 29,
		},
		{
			name: "from import in class",
			src:  "class C:\n    lazy from os import path\n",
			msg:  "lazy from ... import not allowed inside classes",
			line: 2, offset: 5, endLine: 2, endOffset: 29,
		},
		{
			name: "try body",
			src:  "try:\n    lazy import os\nexcept ImportError:\n    pass\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "except handler",
			src:  "try:\n    pass\nexcept ImportError:\n    lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 4, offset: 5, endLine: 4, endOffset: 19,
		},
		{
			name: "finally body",
			src:  "try:\n    pass\nfinally:\n    lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 4, offset: 5, endLine: 4, endOffset: 19,
		},
		{
			name: "try finally body",
			src:  "try:\n    lazy import os\nfinally:\n    pass\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "try else",
			src:  "try:\n    pass\nexcept ImportError:\n    pass\nelse:\n    lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 6, offset: 5, endLine: 6, endOffset: 19,
		},
		{
			name: "try star",
			src:  "try:\n    lazy import os\nexcept* ImportError:\n    pass\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "try else inside function",
			src:  "def f():\n    try:\n        pass\n    except ImportError:\n        pass\n    else:\n        lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 7, offset: 9, endLine: 7, endOffset: 23,
		},
		{
			name: "try star else",
			src:  "try:\n    pass\nexcept* ImportError:\n    pass\nelse:\n    lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 6, offset: 5, endLine: 6, endOffset: 19,
		},
		{
			name: "try else from import inside function",
			src:  "def f():\n    try:\n        pass\n    except ImportError:\n        pass\n    else:\n        lazy from os import path\n",
			msg:  "lazy from ... import not allowed inside try/except blocks",
			line: 7, offset: 9, endLine: 7, endOffset: 33,
		},
		{
			name: "try star handler",
			src:  "try:\n    pass\nexcept* ImportError:\n    lazy import os\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 4, offset: 5, endLine: 4, endOffset: 19,
		},
		{
			name: "from import in try",
			src:  "try:\n    lazy from os import path\nexcept ImportError:\n    pass\n",
			msg:  "lazy from ... import not allowed inside try/except blocks",
			line: 2, offset: 5, endLine: 2, endOffset: 29,
		},
		{
			name: "lazy star at module",
			src:  "lazy from os import *\n",
			msg:  "lazy from ... import * is not allowed",
			line: 1, offset: 1, endLine: 1, endOffset: 22,
		},
		{
			name: "lazy star in function",
			src:  "def f():\n    lazy from os import *\n",
			msg:  "lazy from ... import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 26,
		},
		{
			name: "lazy star in class",
			src:  "class C:\n    lazy from os import *\n",
			msg:  "lazy from ... import not allowed inside classes",
			line: 2, offset: 5, endLine: 2, endOffset: 26,
		},
		{
			name: "lazy star in try",
			src:  "try:\n    lazy from os import *\nfinally:\n    pass\n",
			msg:  "lazy from ... import not allowed inside try/except blocks",
			line: 2, offset: 5, endLine: 2, endOffset: 26,
		},
		{
			name: "class nested in try",
			src:  "try:\n    class C:\n        lazy import os\nfinally:\n    pass\n",
			msg:  "lazy import not allowed inside classes",
			line: 3, offset: 9, endLine: 3, endOffset: 23,
		},
		{
			name: "function nested in try",
			src:  "try:\n    def f():\n        lazy import os\nfinally:\n    pass\n",
			msg:  "lazy import not allowed inside functions",
			line: 3, offset: 9, endLine: 3, endOffset: 23,
		},
		{
			name: "try inside function wins over function scope",
			src:  "def f():\n    try:\n        lazy import os\n    except ImportError:\n        pass\n",
			msg:  "lazy import not allowed inside try/except blocks",
			line: 3, offset: 9, endLine: 3, endOffset: 23,
		},
		{
			name: "class nested in function",
			src:  "def f():\n    class C:\n        lazy from os import path\n",
			msg:  "lazy from ... import not allowed inside classes",
			line: 3, offset: 9, endLine: 3, endOffset: 33,
		},
		{
			name: "multiple names",
			src:  "def f():\n    lazy import a, b\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 21,
		},
		{
			name: "trailing comment",
			src:  "def f():\n    lazy import os  # hi\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "semicolon",
			src:  "def f():\n    lazy import os; pass\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 2, endOffset: 19,
		},
		{
			name: "multiline parenthesised",
			src:  "def f():\n    lazy from os import (\n        path,\n    )\n",
			msg:  "lazy from ... import not allowed inside functions",
			line: 2, offset: 5, endLine: 4, endOffset: 6,
		},
		{
			name: "backslash continuation",
			src:  "def f():\n    lazy import \\\n        os\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 3, endOffset: 11,
		},
		{
			name: "multiple names with continuation",
			src:  "def f():\n    lazy import os, \\\n        sys\n",
			msg:  "lazy import not allowed inside functions",
			line: 2, offset: 5, endLine: 3, endOffset: 12,
		},
		{
			name: "lazy star with comment",
			src:  "lazy from os import *  # hi\n",
			msg:  "lazy from ... import * is not allowed",
			line: 1, offset: 1, endLine: 1, endOffset: 22,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg, line, offset, endLine, endOffset := lazyCompileSyntaxError(t, tc.src)
			if msg != tc.msg || line != tc.line || offset != tc.offset || endLine != tc.endLine || endOffset != tc.endOffset {
				t.Errorf("error = %q %d:%d-%d:%d, want %q %d:%d-%d:%d",
					msg, line, offset, endLine, endOffset,
					tc.msg, tc.line, tc.offset, tc.endLine, tc.endOffset)
			}
		})
	}
}

// TestLazyStatementEndFallback covers the compiler's source-less fallback and
// the CRLF, out-of-range and UTF-8 column paths of the statement end scanner.
func TestLazyStatementEndFallback(t *testing.T) {
	node := &ast.Import{
		StmtBase: ast.StmtBase{Pos: ast.Pos{Lineno: 3, ColOffset: 4}},
		Names:    []*ast.Alias{{Name: "os"}},
	}
	c := newCompiler(nil, compilerScopeModule)
	if line, col := c.lazyStmtEnd(node); line != 3 || col != 5 {
		t.Errorf("source-less lazyStmtEnd = %d:%d, want 3:5", line, col)
	}
	c.source = "x = 1\n"
	if line, col := c.lazyStmtEnd(node); line != 3 || col != 5 {
		t.Errorf("out-of-range line lazyStmtEnd = %d:%d, want 3:5", line, col)
	}
	c.source = "abc\n"
	nodeAt := &ast.Import{StmtBase: ast.StmtBase{Pos: ast.Pos{Lineno: 1, ColOffset: 4}}}
	if line, col := c.lazyStmtEnd(nodeAt); line != 1 || col != 5 {
		t.Errorf("column past newline lazyStmtEnd = %d:%d, want 1:5", line, col)
	}
	c.source = "abc"
	if line, col := c.lazyStmtEnd(nodeAt); line != 1 || col != 5 {
		t.Errorf("column past source lazyStmtEnd = %d:%d, want 1:5", line, col)
	}
	// A closing bracket at depth 0 is not valid import syntax, but the
	// scanner must not let the depth go negative on malformed input.
	c.source = "lazy import )\n"
	nodeAt.StmtBase.Pos = ast.Pos{Lineno: 1, ColOffset: 0}
	if line, col := c.lazyStmtEnd(nodeAt); line != 1 || col != 14 {
		t.Errorf("unbalanced close bracket lazyStmtEnd = %d:%d, want 1:14", line, col)
	}
	c.source = "lazy import os"
	if line, col := c.lazyStmtEnd(nodeAt); line != 1 || col != 15 {
		t.Errorf("end-of-source lazyStmtEnd = %d:%d, want 1:15", line, col)
	}

	crlf := newCompiler(nil, compilerScopeModule)
	crlf.source = "def f():\r\n    lazy import \\\r\n        os\r\n"
	crlfNode := &ast.Import{
		StmtBase: ast.StmtBase{Pos: ast.Pos{Lineno: 2, ColOffset: 4}},
		Names:    []*ast.Alias{{Name: "os"}},
	}
	if line, col := crlf.lazyStmtEnd(crlfNode); line != 3 || col != 11 {
		t.Errorf("CRLF lazyStmtEnd = %d:%d, want 3:11", line, col)
	}
	crlf.source = "lazy import os\r\n"
	crlfNode.StmtBase.Pos = ast.Pos{Lineno: 1, ColOffset: 0}
	if line, col := crlf.lazyStmtEnd(crlfNode); line != 1 || col != 15 {
		t.Errorf("CRLF statement lazyStmtEnd = %d:%d, want 1:15", line, col)
	}

	utf8 := newCompiler(nil, compilerScopeModule)
	utf8.source = "# \u00e9\nlazy import os\n"
	utf8Node := &ast.Import{
		StmtBase: ast.StmtBase{Pos: ast.Pos{Lineno: 2, ColOffset: 0}},
		Names:    []*ast.Alias{{Name: "os"}},
	}
	if line, col := utf8.lazyStmtEnd(utf8Node); line != 2 || col != 15 {
		t.Errorf("UTF-8 line lazyStmtEnd = %d:%d, want 2:15", line, col)
	}
}
