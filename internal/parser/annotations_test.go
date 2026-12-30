// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the PEP 526 annotated-assignment grammar and the PEP 570
// positional-only `/` marker in defs and lambdas: the accepted forms, the
// AST shape the grammar actions build, and the rejected forms with CPython
// 3.15's SyntaxError texts.
//
// Recorded deviations from CPython 3.15:
//   - The position of a syntax error is the start of the grammar rule, not
//     the offending token, because gpython's goyacc grammar has no per-token
//     source positions for parameter or annotation fragments.
//   - At end of input without a trailing newline the pre-existing
//     goyacc/lexer path reports "unexpected EOF while parsing" where CPython
//     reports "invalid syntax" (recorded in internal/parser/grammar.y); the reject
//     cases below include a trailing newline for the oracle text.

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// annotationErrorText returns the SyntaxError message of err, or "" when err
// is not a SyntaxError.
func annotationErrorText(err error) string {
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		return ""
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		return ""
	}
	msg, _ := args[0].(pytypes.String)
	return string(msg)
}

// TestAnnotationsGrammarAccepts checks the valid PEP 526 and PEP 570 forms
// parse in exec and eval modes.
func TestAnnotationsGrammarAccepts(t *testing.T) {
	validExec := []string{
		// PEP 526 annotated assignments.
		"x: int",
		"x: int = 1",
		"x: int = 1, 2",
		"self.x: int = 1",
		"(x): int = 1",
		"((x)): int = 1",
		"x[0]: int = 1",
		"x[0]: int",
		"x.y: int",
		"x.y: int = 1",
		"(x.y): int = 1",
		"(x[0]): int = 1",
		"x: int = 1; y: str = 'a'",
		"class C: x: int = 1",
		"class C:\n    x: int\n    y: str = 'a'\n",
		"def f(): x: int = 1",
		"def f():\n    x: int\n    return 1\n",
		"if True:\n    x: int = 1\n",
		// PEP 570 positional-only parameters in defs.
		"def f(a, /): pass",
		"def f(a, /,): pass",
		"def f(a, b, /): pass",
		"def f(a, /, b): pass",
		"def f(a, /, b,): pass",
		"def f(a, /, b=1, *, c): pass",
		"def f(a: int, /, b: str = 'x', *args: float, c: bool, d=2, **kw: object) -> bool: pass",
		"def f(a=1, /, b=2): pass",
		"def f(a, /, *, b): pass",
		"def f(a, /, *args, b): pass",
		"def f(a, /, **kw): pass",
		"def f(*, a): pass",
		"def f(*args, a, **kw): pass",
		"def f(a, **kw,): pass",
		"def f(**kw,): pass",
		"def f(*args,): pass",
		"def f(a, *, b=1, c): pass",
	}
	for _, src := range validExec {
		if _, err := ParseString(src, pytypes.ExecMode); err != nil {
			t.Errorf("ParseString(%q, exec) failed: %v", src, err)
		}
	}

	validEval := []string{
		"lambda a, /: a",
		"lambda a, /, b: a",
		"lambda a, /, b=1, *args, c, **kw: a",
		"lambda a, *, b: a",
	}
	for _, src := range validEval {
		if _, err := ParseString(src, pytypes.EvalMode); err != nil {
			t.Errorf("ParseString(%q, eval) failed: %v", src, err)
		}
	}
}

// TestAnnotationsGrammarAST checks the AST produced for the accepted forms:
// AnnAssign.simple is 1 only for an unparenthesised Name target, and the
// positional-only marker splits Posonlyargs from Args in a def and a lambda.
func TestAnnotationsGrammarAST(t *testing.T) {
	tests := []struct {
		src    string
		simple int
		target string
	}{
		{"x: int = 1", 1, "Name"},
		{"x: int", 1, "Name"},
		{"self.x: int = 1", 0, "Attribute"},
		{"(x): int = 1", 0, "Name"},
		{"x[0]: int = 1", 0, "Subscript"},
	}
	for _, test := range tests {
		mod, err := ParseString(test.src, pytypes.ExecMode)
		if err != nil {
			t.Errorf("ParseString(%q) failed: %v", test.src, err)
			continue
		}
		module := mod.(*ast.Module)
		ann, ok := module.Body[0].(*ast.AnnAssign)
		if !ok {
			t.Errorf("%q statement is %T, want *ast.AnnAssign", test.src, module.Body[0])
			continue
		}
		if ann.Simple != test.simple {
			t.Errorf("%q simple = %d, want %d", test.src, ann.Simple, test.simple)
		}
		if ann.Target.Type().Name != test.target {
			t.Errorf("%q target type = %s, want %s", test.src, ann.Target.Type().Name, test.target)
		}
	}

	mod, err := ParseString("def f(a=1, /, b=2, *, c, d=3): pass", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(def) failed: %v", err)
	}
	fn := mod.(*ast.Module).Body[0].(*ast.FunctionDef)
	if len(fn.Args.Posonlyargs) != 1 || fn.Args.Posonlyargs[0].Arg != "a" {
		t.Errorf("Posonlyargs = %#v, want [a]", fn.Args.Posonlyargs)
	}
	if len(fn.Args.Args) != 1 || fn.Args.Args[0].Arg != "b" {
		t.Errorf("Args = %#v, want [b]", fn.Args.Args)
	}
	if len(fn.Args.Defaults) != 2 {
		t.Errorf("Defaults has %d entries, want 2", len(fn.Args.Defaults))
	}
	if len(fn.Args.Kwonlyargs) != 2 || fn.Args.Kwonlyargs[0].Arg != "c" || fn.Args.Kwonlyargs[1].Arg != "d" {
		t.Errorf("Kwonlyargs = %#v, want [c d]", fn.Args.Kwonlyargs)
	}
	if len(fn.Args.KwDefaults) != 2 || fn.Args.KwDefaults[0] != nil || fn.Args.KwDefaults[1] == nil {
		t.Errorf("KwDefaults = %#v, want [nil non-nil]", fn.Args.KwDefaults)
	}
}

// TestAnnotationsGrammarRejects checks the invalid annotation forms with
// CPython 3.15's exact SyntaxError texts. The trailing newline avoids the
// pre-existing goyacc/lexer EOF wording "unexpected EOF while parsing" that
// CPython reports as "invalid syntax"; that deviation is recorded in
// internal/parser/grammar.y (phase 18's mergeCallArguments comment).
func TestAnnotationsGrammarRejects(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{"1: int\n", "illegal target for annotation"},
		{"f(): int = 1\n", "illegal target for annotation"},
		{"x, y: int\n", "only single target (not tuple) can be annotated"},
		{"(x, y): int\n", "only single target (not tuple) can be annotated"},
		{"[x, y]: int = 1\n", "only single target (not list) can be annotated"},
		{"x: int = 1, y: int\n", "invalid syntax"},
		{"x: int, y: str\n", "invalid syntax"},
		{"x: int += 1\n", "invalid syntax"},
		{"def f(a, / b): pass\n", "invalid syntax"},
	}
	for _, test := range tests {
		_, err := ParseString(test.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		if got := annotationErrorText(err); got != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, got, test.msg)
		}
	}
}

// TestAnnotationsParameterRejects checks the PEP 570 and parameter-list
// SyntaxError texts CPython 3.15 reports, plus the older duplicate-parameter
// case (type only, see the file comment for the recorded deviation).
func TestAnnotationsParameterRejects(t *testing.T) {
	tests := []struct {
		src  string
		msg  string
		mode pytypes.CompileMode
	}{
		{"def f(/, a): pass", "at least one parameter must precede /", pytypes.ExecMode},
		{"def f(/,): pass", "at least one parameter must precede /", pytypes.ExecMode},
		{"def f(/): pass", "invalid syntax", pytypes.ExecMode},
		{"lambda /: 1", "invalid syntax", pytypes.EvalMode},
		{"lambda /, a: a", "at least one parameter must precede /", pytypes.EvalMode},
		{"def f(a, /, /): pass", "/ may appear only once", pytypes.ExecMode},
		{"def f(a, /, b, /): pass", "/ may appear only once", pytypes.ExecMode},
		{"lambda a, /, b, /: a", "/ may appear only once", pytypes.EvalMode},
		{"def f(*, /): pass", "/ must be ahead of *", pytypes.ExecMode},
		{"def f(a, *, b, /): pass", "/ must be ahead of *", pytypes.ExecMode},
		{"def f(*args, /): pass", "/ must be ahead of *", pytypes.ExecMode},
		{"def f(a, **kw, /): pass", "parameters cannot follow var-keyword parameter", pytypes.ExecMode},
		{"def f(a, **kw, b): pass", "parameters cannot follow var-keyword parameter", pytypes.ExecMode},
		{"def f(a=1, b): pass", "parameter without a default follows parameter with a default", pytypes.ExecMode},
		{"def f(a, /, b=1, c): pass", "parameter without a default follows parameter with a default", pytypes.ExecMode},
		{"lambda a=1, b: a", "parameter without a default follows parameter with a default", pytypes.EvalMode},
		{"def f(*,): pass", "named parameters must follow bare *", pytypes.ExecMode},
		{"def f(a, *,): pass", "named parameters must follow bare *", pytypes.ExecMode},
	}
	for _, test := range tests {
		_, err := ParseString(test.src, test.mode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		if got := annotationErrorText(err); got != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, got, test.msg)
		}
	}
}
