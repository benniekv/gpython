// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the PEP 448 grammar rules: calls with any order and repetition
// of * and ** unpackings, list/tuple/set/dict displays with unpacking, and
// starred assignment and subscript forms. The invalid orderings are checked
// against the CPython 3.15 messages where gpython reproduces them.
//
// Deviation from CPython 3.15: for the two rejection cases whose error is
// found at end of input ({*a, 1:2} and x[*a:2]), the existing goyacc/lexer
// path reports "unexpected EOF while parsing" where CPython reports "invalid
// syntax". Those cases assert the SyntaxError type only.

package parser

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestPep448GrammarAccepts checks the valid PEP 448 forms parse.
func TestPep448GrammarAccepts(t *testing.T) {
	valid := []string{
		"f(*a, **d)",
		"f(*a, *b, **c, **d)",
		"f(**d, x=1)",
		"f(**d, **e)",
		"f(x=1, *a)",
		"f(*a, x=1, *b)",
		"f(*a, 1, b=2)",
		"f(1, *a, 2, *b, x=3, **c, **d)",
		"f(*a,)",
		"f(**a,)",
		"[*a, *b]",
		"(*a, *b)",
		"{*a, *b}",
		"{**a, **b}",
		"{1:2, **a, 3:4}",
		"{**a, 1:2}",
		"x[*i]",
		"x[a:b, *c]",
		"x[*a, b]",
		"x[*a, *b]",
		"x[*i] = 5",
		"del x[*i]",
		"[*a, b] = x",
		"a = [*x]",
		"for *a, b in x: pass",
		"class C(*a, **d): pass",
		"class C(a, x=1, **d): pass",
	}
	for _, src := range valid {
		if _, err := ParseString(src, pytypes.ExecMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
		}
	}
}

// TestPep448GrammarRejects checks the invalid PEP 448 forms the grammar
// rejects and their CPython 3.15 error texts.
func TestPep448GrammarRejects(t *testing.T) {
	tests := []struct {
		src string
		// msg is the expected SyntaxError text; empty means only the type is
		// checked (see the file comment for the EOF-message deviation).
		msg string
	}{
		{"f(**d, *a)", "iterable argument unpacking follows keyword argument unpacking"},
		{"f(**d, 1)", "positional argument follows keyword argument unpacking"},
		{"f(a=1, 2)", "positional argument follows keyword argument"},
		{"f(a=1, *b, 2)", "positional argument follows keyword argument"},
		{"f(*a, **d, *b)", "iterable argument unpacking follows keyword argument unpacking"},
		{"class C(**d, *a): pass", "iterable argument unpacking follows keyword argument unpacking"},
		{"(*a)", "cannot use starred expression here"},
		{"{*a, 1:2}", ""},
		{"x[*a:2]", ""},
		{"x[**a]", ""},
	}
	for _, test := range tests {
		_, err := ParseString(test.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		exc, ok := err.(*pytypes.Exception)
		if !ok {
			t.Errorf("ParseString(%q) error is %T, want *pytypes.Exception", test.src, err)
			continue
		}
		if exc.Type() != pytypes.SyntaxError {
			t.Errorf("ParseString(%q) error type = %v, want SyntaxError", test.src, exc.Type())
			continue
		}
		if test.msg == "" {
			continue
		}
		args, ok := exc.Args.(pytypes.Tuple)
		if !ok || len(args) == 0 {
			t.Errorf("ParseString(%q) exception args = %#v, want a message", test.src, exc.Args)
			continue
		}
		msg, ok := args[0].(pytypes.String)
		if !ok {
			t.Errorf("ParseString(%q) exception message is %T, want pytypes.String", test.src, args[0])
			continue
		}
		if string(msg) != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, string(msg), test.msg)
		}
	}
}
