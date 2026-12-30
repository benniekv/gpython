// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/marshal"
)

// TestSymbolName checks CPython's dot-to-underscore symbol naming.
func TestSymbolName(t *testing.T) {
	cases := map[string]string{
		"foo":                  "_Py_M__foo",
		"importlib._bootstrap": "_Py_M__importlib__bootstrap",
		"a.b.c":                "_Py_M__a_b_c",
	}
	for in, want := range cases {
		if got := symbolName(in); got != want {
			t.Errorf("symbolName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCompileAndMarshalRoundTrip checks the marshalled code reads back as a
// code object with the expected constants.
func TestCompileAndMarshalRoundTrip(t *testing.T) {
	data, err := compileAndMarshal("m", "x = 3\ny = 'hi'\n")
	if err != nil {
		t.Fatalf("compileAndMarshal failed: %v", err)
	}
	obj, err := marshal.ReadObject(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ReadObject failed: %v", err)
	}
	code, ok := obj.(*pytypes.Code)
	if !ok {
		t.Fatalf("ReadObject returned %T, want *pytypes.Code", obj)
	}
	if code.Filename != "<frozen m>" {
		t.Errorf("Filename = %q, want <frozen m>", code.Filename)
	}
	if len(code.Consts) == 0 {
		t.Error("Consts is empty")
	}
}

// TestCompileError checks a syntax error is returned, not panicked.
func TestCompileError(t *testing.T) {
	if _, err := compileAndMarshal("bad", "def (:\n"); err == nil {
		t.Error("compileAndMarshal accepted invalid Python")
	}
}

// TestRenderGoDeterministicFormat checks deterministic gofmt-clean output
// that parses as Go and carries the expected constants.
func TestRenderGoDeterministicFormat(t *testing.T) {
	data := []byte{0x63, 0x00, 0x01, 0xff}
	first, err := renderGo("pkg.sub", true, data, "frozen")
	if err != nil {
		t.Fatalf("renderGo failed: %v", err)
	}
	second, err := renderGo("pkg.sub", true, data, "frozen")
	if err != nil {
		t.Fatalf("renderGo second failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("renderGo is not deterministic")
	}
	formatted, err := format.Source(first)
	if err != nil {
		t.Fatalf("renderGo output does not parse: %v", err)
	}
	if !bytes.Equal(first, formatted) {
		t.Fatal("renderGo output is not gofmt clean")
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "frozen.go", first, parser.AllErrors); err != nil {
		t.Fatalf("generated source does not parse: %v", err)
	}
	text := string(first)
	for _, want := range []string{
		"package frozen",
		`const FrozenModuleName = "pkg.sub"`,
		`const FrozenModuleSymbol = "_Py_M__pkg_sub"`,
		"const FrozenModuleIsPackage = true",
		"pytypes.RegisterFrozenModule",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("rendered source missing %q", want)
		}
	}
}

// TestTestdataExists checks the round-trip fixture is present.
func TestTestdataExists(t *testing.T) {
	if _, err := os.ReadFile("testdata/simple.py"); err != nil {
		t.Fatalf("testdata/simple.py missing: %v", err)
	}
}
