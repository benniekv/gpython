// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 29 on the VM side: the runtime values of the PEP 701
// f-string forms (same-quote nested strings, nesting, backslashes, comments,
// debug '=', nested format specs, multiline expressions and arbitrary
// expressions) through the existing FORMAT_SIMPLE, FORMAT_WITH_SPEC,
// CONVERT_VALUE and BUILD_STRING opcodes, plus the parse error raised when a
// module contains an invalid f-string.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestFStringPEP701Runtime checks the values produced by the PEP 701 forms.
func TestFStringPEP701Runtime(t *testing.T) {
	prelude := "d = {'k': 'v'}\nx = 'hi'\ny = 3\nw = 5\np = 2\na = [1, 2, 3]\n"
	tests := []struct {
		expr string
		want string
	}{
		{`f"{d["k"]}"`, "v"},
		{`f"{f"{x}"}"`, "hi"},
		{`f"{f"{f"{f"{f"{1+1}"}"}"}"}"`, "2"},
		{`f"{f"{f"{f"{f"{f"{f"{1}"}"}"}"}"}"}"`, "1"},
		{`f"{'\n'!r}"`, `'\n'`},
		{`f"{'\t'!r}"`, `'\t'`},
		{`f"{'\\'!r}"`, `'\\'`},
		{`rf"\n{x}"`, `\nhi`},
		{"f\"\"\"{x  # comment\n}\"\"\"", "hi"},
		{"f\"\"\"{x # comment\n+ '!'}\"\"\"", "hi!"},
		{"f\"\"\"{x +\n '!'}\"\"\"", "hi!"},
		{"f\"\"\" {1 + \\\n2} \"\"\"", " 3 "},
		{`f"{{{{}}}}"`, "{{}}"},
		{`f"\"{x}\""`, `"hi"`},
		{`f"{x!r}"`, "'hi'"},
		{`f"{x=}"`, "x='hi'"},
		{`f"{x = }"`, "x = 'hi'"},
		{`f"{ x = }"`, " x = 'hi'"},
		{`f"{x=!r}"`, "x='hi'"},
		{`f"{x = !s}"`, "x = hi"},
		{`f"{x=:>10}"`, "x=        hi"},
		{`f"{x = :>10}"`, "x =         hi"},
		{`f"{x + '!' = }"`, "x + '!' = 'hi!'"},
		{"f\"\"\"{x # c\n=}\"\"\"", "x \n='hi'"},
		{`f"{y:{w}.{p}f}"`, " 3.00"},
		{`f"{x!r:>10}"`, "      'hi'"},
		{`f"{y:{w:{p}}}"`, "    3"},
		{`f"{x:}"`, "hi"},
		{`f"{x=:{w}}"`, "x=hi   "},
		{`f"{(lambda v: v * 2)(3)}"`, "6"},
		{`f"{(x := 7)}"`, "7"},
		{`f"{ {'a': 1}['a'] }"`, "1"},
		{`f"{a[1:2]}"`, "[2]"},
		{`f"{a[::2]}"`, "[1, 3]"},
		{`f"{[1, *a]}"`, "[1, 1, 2, 3]"},
		{`f"{*a,}"`, "(1, 2, 3)"},
		{`f"{ {**d, 'x': 2}['x'] }"`, "2"},
		{`f"{x if y else 'no'}"`, "hi"},
		{`f"{[v * 2 for v in a]}"`, "[2, 4, 6]"},
		{`f"{ {str(v): v for v in a} }"`, "{'1': 1, '2': 2, '3': 3}"},
		{`f"{x, y}"`, "('hi', 3)"},
	}
	for _, test := range tests {
		src := prelude + "result = " + test.expr + "\n"
		globals, err := runFStringSource(t, src)
		if err != nil {
			typename, text := fstringErrorParts(t, err)
			t.Errorf("%s: runtime error %s: %s", test.expr, typename, text)
			continue
		}
		gotObj, ok := globals.Get("result")
		if !ok {
			t.Errorf("%s: result missing", test.expr)
			continue
		}
		got, err := pytypes.StrAsString(gotObj)
		if err != nil {
			t.Errorf("%s: StrAsString(result) failed: %v", test.expr, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s = %q, want %q", test.expr, got, test.want)
		}
	}
}

// TestFStringPEP701YieldRuntime checks yield inside a replacement field.
func TestFStringPEP701YieldRuntime(t *testing.T) {
	src := "def gen():\n    yield f\"{(yield 'inner')!r}\"\n" +
		"g = gen()\nfirst = next(g)\nsecond = g.send('sent')\n"
	globals, err := runFStringSource(t, src)
	if err != nil {
		typename, text := fstringErrorParts(t, err)
		t.Fatalf("runtime error %s: %s", typename, text)
	}
	for name, want := range map[string]string{"first": "inner", "second": "'sent'"} {
		obj, ok := globals.Get(name)
		if !ok {
			t.Errorf("%s missing", name)
			continue
		}
		got, err := pytypes.StrAsString(obj)
		if err != nil || got != want {
			t.Errorf("%s = %q (%v), want %q", name, got, err, want)
		}
	}
}

// TestFStringPEP701CompileError checks that a module with an invalid f-string
// fails to compile with CPython 3.15.2's message.
func TestFStringPEP701CompileError(t *testing.T) {
	_, err := compile.Compile("result = f\"{x!z}\"\n", "<fstring>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Fatal("Compile succeeded, want SyntaxError")
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		exc, _ = e.Value.(*pytypes.Exception)
	}
	if exc == nil {
		t.Fatalf("Compile error = %T %v, want *pytypes.Exception", err, err)
	}
	if exc.Base.Name != "SyntaxError" {
		t.Errorf("exception type = %q, want SyntaxError", exc.Base.Name)
	}
	got, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString failed: %v", strErr)
	}
	want := "f-string: invalid conversion character 'z': expected 's', 'r', or 'a'"
	if got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
}
