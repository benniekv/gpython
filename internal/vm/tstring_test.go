// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 31 on the VM side: t-strings evaluate to
// string.templatelib.Template objects with Interpolation values carrying the
// measured value, expression text, conversion and format_spec, the
// BUILD_INTERPOLATION and BUILD_TEMPLATE opcodes produce CPython 3.15.2's repr
// for every measured probe, and a bad t-string fails to compile with the
// measured message.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestTStringRuntime checks the runtime Template repr for the measured probes.
func TestTStringRuntime(t *testing.T) {
	prelude := "from string.templatelib import Template, Interpolation\n" +
		"x = 'hi'\ny = 3\nw = 5\np = 2\na = [1, 2, 3]\n"
	cases := []struct {
		expr string
		want string
	}{
		{`t"abc{x}def"`, `Template(strings=('abc', 'def'), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`t"{x!r:>10}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', 'r', '>10'),))`},
		{`t"{x:>{w}}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', None, '>5'),))`},
		{`t"{x=}"`, `Template(strings=('x=', ''), interpolations=(Interpolation('hi', 'x', 'r', ''),))`},
		{`t"{ x = }"`, `Template(strings=(' x = ', ''), interpolations=(Interpolation('hi', ' x ', 'r', ''),))`},
		{`t"{x=:>10}"`, `Template(strings=('x=', ''), interpolations=(Interpolation('hi', 'x', None, '>10'),))`},
		{`t"a{{b}}c"`, `Template(strings=('a{b}c',), interpolations=())`},
		{`t"a" t"b"`, `Template(strings=('ab',), interpolations=())`},
		{`t"a{x}b" t"c"`, `Template(strings=('a', 'bc'), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`tr"\n{x}"`, `Template(strings=('\\n', ''), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`t"\n{x}"`, `Template(strings=('\n', ''), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`t""`, `Template(strings=('',), interpolations=())`},
		{`t"{x}{y}"`, `Template(strings=('', '', ''), interpolations=(Interpolation('hi', 'x', None, ''), Interpolation(3, 'y', None, '')))`},
		{`t"{y:{w}.{p}f}"`, `Template(strings=('', ''), interpolations=(Interpolation(3, 'y', None, '5.2f'),))`},
		{`t"{x!s}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', 's', ''),))`},
		{`t"{x!a}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', 'a', ''),))`},
		{`t"{(lambda v: v * 2)(3)}"`, `Template(strings=('', ''), interpolations=(Interpolation(6, '(lambda v: v * 2)(3)', None, ''),))`},
		{`t"{a[1:2]}"`, `Template(strings=('', ''), interpolations=(Interpolation([2], 'a[1:2]', None, ''),))`},
		{`t"{x, y}"`, `Template(strings=('', ''), interpolations=(Interpolation(('hi', 3), 'x, y', None, ''),))`},
		{`t"{y + 1}"`, `Template(strings=('', ''), interpolations=(Interpolation(4, 'y + 1', None, ''),))`},
		{`t"{x:{w}}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', None, '5'),))`},
		{`t"{x:}"`, `Template(strings=('', ''), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`T"a{x}b"`, `Template(strings=('a', 'b'), interpolations=(Interpolation('hi', 'x', None, ''),))`},
		{`t"{y!r}"`, `Template(strings=('', ''), interpolations=(Interpolation(3, 'y', 'r', ''),))`},
		{`t"pre{x}mid{y}post"`, `Template(strings=('pre', 'mid', 'post'), interpolations=(Interpolation('hi', 'x', None, ''), Interpolation(3, 'y', None, '')))`},
	}
	for _, test := range cases {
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
		got, err := pytypes.ReprAsString(gotObj)
		if err != nil {
			t.Errorf("%s: ReprAsString failed: %v", test.expr, err)
			continue
		}
		if got != test.want {
			t.Errorf("%s repr = %s, want %s", test.expr, got, test.want)
		}
	}
}

// TestTStringRuntimeTypeAndFields checks the runtime type name, module and
// attribute values of a t-string result.
func TestTStringRuntimeTypeAndFields(t *testing.T) {
	src := "from string.templatelib import Template, Interpolation\n" +
		"x = 42\nresult = t\"a{x!r:>8}b\"\n" +
		"tname = type(result).__name__\n" +
		"tmodule = type(result).__module__\n" +
		"strings = result.strings\n" +
		"values = result.values\n" +
		"interps = result.interpolations\n" +
		"i = interps[0]\n" +
		"iexpr = i.expression\n" +
		"iconv = i.conversion\n" +
		"ispec = i.format_spec\n"
	globals, err := runFStringSource(t, src)
	if err != nil {
		typename, text := fstringErrorParts(t, err)
		t.Fatalf("runtime error %s: %s", typename, text)
	}
	checks := map[string]string{
		"tname":   "Template",
		"tmodule": "string.templatelib",
		"strings": "('a', 'b')",
		"values":  "(42,)",
		"interps": "(Interpolation(42, 'x', 'r', '>8'),)",
		"iexpr":   "x",
		"iconv":   "r",
		"ispec":   ">8",
	}
	for name, want := range checks {
		obj, ok := globals.Get(name)
		if !ok {
			t.Errorf("%s missing", name)
			continue
		}
		got, err := pytypes.ReprAsString(obj)
		if err != nil {
			t.Errorf("ReprAsString(%s) failed: %v", name, err)
			continue
		}
		if name == "tname" || name == "tmodule" || name == "iexpr" || name == "iconv" || name == "ispec" {
			// String attributes compare by their text, not a quoted repr.
			text, err := pytypes.StrAsString(obj)
			if err != nil {
				t.Errorf("StrAsString(%s) failed: %v", name, err)
				continue
			}
			if text != want {
				t.Errorf("%s = %q, want %q", name, text, want)
			}
			continue
		}
		if got != want {
			t.Errorf("%s repr = %s, want %s", name, got, want)
		}
	}
}

// TestTStringCompileErrors checks that a module with an invalid t-string
// fails to compile with CPython 3.15.2's message.
func TestTStringCompileErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"def f():\n    return t\"{x!z}\"\n", "t-string: invalid conversion character 'z': expected 's', 'r', or 'a'"},
		{"result = t\"a\" \"b\"\n", "cannot mix t-string literals with string or bytes literals"},
		{"result = t\"}\"\n", "t-string: single '}' is not allowed"},
	}
	for _, test := range cases {
		_, err := compile.Compile(test.src, "<tstring>", pytypes.ExecMode, 0, true)
		if err == nil {
			t.Errorf("Compile(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		var exc *pytypes.Exception
		switch e := err.(type) {
		case *pytypes.Exception:
			exc = e
		case pytypes.ExceptionInfo:
			exc, _ = e.Value.(*pytypes.Exception)
		}
		if exc == nil {
			t.Errorf("Compile(%q) error = %T %v, want *pytypes.Exception", test.src, err, err)
			continue
		}
		if exc.Base.Name != "SyntaxError" {
			t.Errorf("Compile(%q) exception type = %q, want SyntaxError", test.src, exc.Base.Name)
		}
		got, strErr := pytypes.StrAsString(exc)
		if strErr != nil {
			t.Errorf("StrAsString failed: %v", strErr)
			continue
		}
		if got != test.want {
			t.Errorf("Compile(%q) message = %q, want %q", test.src, got, test.want)
		}
	}
}
