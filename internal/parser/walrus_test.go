// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the PEP 572 walrus grammar: `:=` tokenization, every legal
// expression position, the AST shape of NamedExpr and the SyntaxError texts
// for the illegal positions.
//
// Recorded deviations from CPython 3.15:
//   - A malformed walrus target kind whose CPython wording is context
//     dependent collapses to "expression" in namedExprDescription.
//   - A syntax error at end of input without a trailing newline keeps the
//     pre-existing goyacc/lexer "unexpected EOF while parsing" text; the
//     reject cases include a trailing newline for CPython's "invalid syntax".
//   - The lexer's f-string field scanner treats the colon of a top-level
//     `:=` as the format-spec separator, matching CPython 3.15 (measured:
//     f"{x := 1}" is legal and means x formatted with the spec "= 1");
//     parentheses are required for an assignment expression in a field.
//
// The comprehension iterable, iteration-variable rebinding and class-body
// SyntaxErrors are raised by symtable at compile time; they are tested in
// internal/compile/walrus_test.go.
//
// Other recorded deviations: f(1 := 2) and class C(1 := 2) report "cannot use
// assignment expressions with literal" where CPython reports "invalid syntax";
// a tuple assignment target such as (x := 1), y = 2, 3 reports "cannot assign
// to named expression" where CPython's PEG diagnostic differs; and decorators
// remain dotted_name-only, so @(x := dec) is rejected where CPython 3.15
// accepts it (pre-existing grammar limitation).

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// walrusSyntaxText returns the SyntaxError message of err, or "" when err is
// not a SyntaxError.
func walrusSyntaxText(err error) string {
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

// TestWalrusLexerToken checks that ":=" is scanned as the COLONEQUAL token.
func TestWalrusLexerToken(t *testing.T) {
	toks, err := LexString("x := 1", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("LexString failed: %v", err)
	}
	found := false
	for _, tok := range toks {
		if tok.token == COLONEQUAL {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("lexing \"x := 1\" did not produce COLONEQUAL: %v", toks)
	}
	if got := tokenToString[COLONEQUAL]; got != ":=" {
		t.Errorf("tokenToString[COLONEQUAL] = %q, want %q", got, ":=")
	}
}

// TestWalrusGrammarAccepts checks the legal PEP 572 positions across the
// grammar: parenthesized expressions, tests, displays, comprehensions, calls,
// subscripts, defaults, lambda bodies and f-string fields.
func TestWalrusGrammarAccepts(t *testing.T) {
	validExec := []string{
		"(x := 1)",
		"x = (y := 1)",
		"x = ((y := 1))",
		"x = (y := (z := 1))",
		"x = (y := 1) + 2",
		"x = (y := 1) if c else 2",
		"x = 1 if (y := 2) else 3",
		"x = (y := 1, 2)",
		"x = ((y := 1), 2)",
		"if (n := len(a)) > 0:\n    pass\n",
		"if n := len(a):\n    pass\n",
		"if False:\n    pass\nelif n := 1:\n    pass\n",
		"while (n := len(a)) > 0:\n    pass\n",
		"while n := len(a):\n    pass\n",
		"f(x := 1)",
		"f(a=(x := 1))",
		"f(y := 1, z=2)",
		"f(*(x := 1))",
		"class C(x := object): pass",
		"def f(x=(y := 1)): pass",
		"def f(x=(y := 1)): return x",
		"lambda: (x := 1)",
		"lambda x=(y := 1): x",
		"lambda x: (y := x)",
		"x = [y := 1]",
		"x = [y := 1, z]",
		"x = {y := 1}",
		"x = {y := 1, z}",
		"x = {1: (y := 2)}",
		"x = [y := z for z in a]",
		"x = {y := z for z in a}",
		"x = (y := z for z in a)",
		"x = [y := z for z in a if (w := z)]",
		"x = [z for z in a if (y := z)]",
		"x = [(y := 1) for z in a]",
		"x = [z for z in a if (w := z)]",
		"a[y := 1]",
		"a[(y := 1)]",
		"a[x := 1, y := 2]",
		"assert (x := 1)",
		"assert (x := 1), 'm'",
		"assert x, (y := 1)",
		"def f():\n    return (x := 1)\n",
		"with (x := 1) as y:\n    pass\n",
		"for x in (y := a):\n    pass\n",
		"x = [* (y := a)]",
		"x = {**(y := d)}",
		// f"{(x := 1)}" is the parenthesized walrus field; f"{x := 1}" is
		// x with the format spec "= 1", which CPython 3.15 accepts.
		"r = f\"{(x := 1)}\"",
		"r = f\"{x := 1}\"",
		"r = f\"{(x := 1):>10}\"",
		"r = f\"{(x := 1)!r}\"",
	}
	for _, src := range validExec {
		if _, err := ParseString(src, pytypes.ExecMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
		}
	}
}

// TestWalrusGrammarAST checks the NamedExpr AST built in each accepted
// position: the target is always a Store-context Name and the value is the
// right-hand expression.
func TestWalrusGrammarAST(t *testing.T) {
	mod, err := ParseString("(x := 1 + 2)", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	named, ok := mod.(*ast.Expression).Body.(*ast.NamedExpr)
	if !ok {
		t.Fatalf("body is %T, want *ast.NamedExpr", mod.(*ast.Expression).Body)
	}
	target, ok := named.Target.(*ast.Name)
	if !ok || target.Id != "x" || target.Ctx != ast.Store {
		t.Errorf("Target = %#v, want Name(x, Store)", named.Target)
	}
	if _, ok := named.Value.(*ast.BinOp); !ok {
		t.Errorf("Value = %T, want *ast.BinOp", named.Value)
	}

	mod, err = ParseString("if n := 1:\n    pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(if) failed: %v", err)
	}
	ifNode := mod.(*ast.Module).Body[0].(*ast.If)
	if _, ok := ifNode.Test.(*ast.NamedExpr); !ok {
		t.Errorf("if Test = %T, want *ast.NamedExpr", ifNode.Test)
	}

	mod, err = ParseString("while n := 1:\n    pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(while) failed: %v", err)
	}
	whileNode := mod.(*ast.Module).Body[0].(*ast.While)
	if _, ok := whileNode.Test.(*ast.NamedExpr); !ok {
		t.Errorf("while Test = %T, want *ast.NamedExpr", whileNode.Test)
	}

	mod, err = ParseString("f(x := 1)", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(call) failed: %v", err)
	}
	call := mod.(*ast.Expression).Body.(*ast.Call)
	if len(call.Args) != 1 {
		t.Fatalf("call Args len = %d, want 1", len(call.Args))
	}
	if _, ok := call.Args[0].(*ast.NamedExpr); !ok {
		t.Errorf("call Args[0] = %T, want *ast.NamedExpr", call.Args[0])
	}

	mod, err = ParseString("[y := 1]", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(list) failed: %v", err)
	}
	list := mod.(*ast.Expression).Body.(*ast.List)
	if _, ok := list.Elts[0].(*ast.NamedExpr); !ok {
		t.Errorf("list Elts[0] = %T, want *ast.NamedExpr", list.Elts[0])
	}

	mod, err = ParseString("{y := 1}", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(set) failed: %v", err)
	}
	set := mod.(*ast.Expression).Body.(*ast.Set)
	if _, ok := set.Elts[0].(*ast.NamedExpr); !ok {
		t.Errorf("set Elts[0] = %T, want *ast.NamedExpr", set.Elts[0])
	}

	mod, err = ParseString("a[b := 1]", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(subscript) failed: %v", err)
	}
	sub := mod.(*ast.Expression).Body.(*ast.Subscript)
	idx, ok := sub.Slice.(*ast.Index)
	if !ok {
		t.Fatalf("subscript Slice = %T, want *ast.Index", sub.Slice)
	}
	if _, ok := idx.Value.(*ast.NamedExpr); !ok {
		t.Errorf("subscript index = %T, want *ast.NamedExpr", idx.Value)
	}
}

// TestWalrusFStringFieldGrammar checks the measured CPython 3.15 f-string
// behaviour: a parenthesized walrus field is a NamedExpr, while an
// unparenthesized `x := 1` is x with the format specification "= 1".
func TestWalrusFStringFieldGrammar(t *testing.T) {
	mod, err := ParseString(`f"{(x := 1)}"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(parenthesized f-string walrus) failed: %v", err)
	}
	joined, ok := mod.(*ast.Expression).Body.(*ast.JoinedStr)
	if !ok || len(joined.Values) != 1 {
		t.Fatalf("f-string body = %#v, want JoinedStr with one value", mod.(*ast.Expression).Body)
	}
	fv, ok := joined.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("field is %T, want *ast.FormattedValue", joined.Values[0])
	}
	if _, ok := fv.Value.(*ast.NamedExpr); !ok {
		t.Errorf("field Value = %T, want *ast.NamedExpr", fv.Value)
	}

	mod, err = ParseString(`f"{x := 1}"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(unparenthesized f-string walrus) failed: %v", err)
	}
	joined, ok = mod.(*ast.Expression).Body.(*ast.JoinedStr)
	if !ok || len(joined.Values) != 1 {
		t.Fatalf("f-string body = %#v, want JoinedStr with one value", mod.(*ast.Expression).Body)
	}
	fv, ok = joined.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("field is %T, want *ast.FormattedValue", joined.Values[0])
	}
	if name, ok := fv.Value.(*ast.Name); !ok || name.Id != "x" {
		t.Errorf("field Value = %#v, want Name(x) (the colon starts a format spec)", fv.Value)
	}
	spec, ok := fv.FormatSpec.(*ast.JoinedStr)
	if !ok || len(spec.Values) != 1 {
		t.Fatalf("FormatSpec = %#v, want JoinedStr with \"= 1\"", fv.FormatSpec)
	}
	if s, ok := spec.Values[0].(*ast.Str); !ok || string(s.S) != "= 1" {
		t.Errorf("FormatSpec value = %#v, want Str(\"= 1\")", spec.Values[0])
	}
}

// TestWalrusComprehensionSyntaxParsesButDeferred checks the comprehension
// semantics that symtable rejects at compile time: the parser accepts the
// parenthesized walrus in an iterable and the rebinding target syntactically.
func TestWalrusComprehensionSyntaxParsesButDeferred(t *testing.T) {
	validSyntax := []string{
		"x = [y := z for y in a]",
		"x = [y for z in (w := a)]",
		"x = [y := z for z in a if (z := 1)]",
		"class C:\n    x = [y := 1 for _ in [0]]\n",
	}
	for _, src := range validSyntax {
		if _, err := ParseString(src, pytypes.ExecMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v (this error belongs to symtable)", src, err)
		}
	}
}

// TestWalrusGrammarRejects checks the parse-time PEP 572 rejections with
// CPython 3.15's exact SyntaxError texts. Each source ends in a newline to
// avoid the pre-existing goyacc EOF wording.
func TestWalrusGrammarRejects(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{"(1 := 2)\n", "cannot use assignment expressions with literal"},
		{"(a.b := 1)\n", "cannot use assignment expressions with attribute"},
		{"(a[0] := 1)\n", "cannot use assignment expressions with subscript"},
		{"(f() := 1)\n", "cannot use assignment expressions with function call"},
		{"(x + 1 := 2)\n", "cannot use assignment expressions with expression"},
		{"if a.b := 1:\n    pass\n", "cannot use assignment expressions with attribute"},
		{"if x + 1 := 2:\n    pass\n", "cannot use assignment expressions with expression"},
		{"x = (1 := 2)\n", "cannot use assignment expressions with literal"},
		{"x = [1 := 2]\n", "cannot use assignment expressions with literal"},
		{"x = {1 := 2}\n", "cannot use assignment expressions with literal"},
		{"a[1 := 2]\n", "cannot use assignment expressions with literal"},
		{"(x := 1) = 2\n", "cannot assign to named expression here. Maybe you meant '==' instead of '='?"},
		{"[(x := 1)] = [2]\n", "cannot assign to named expression"},
		{"x = (y := 1) = 2\n", "cannot assign to named expression"},
		{"x := 1\n", "invalid syntax"},
		{"x = y := 1\n", "invalid syntax"},
		{"x = y := z = 1\n", "invalid syntax"},
		{"(x := 1) += 1\n", "'named expression' is an illegal expression for augmented assignment"},
		{"for (x := 1) in a:\n    pass\n", "cannot assign to named expression"},
		{"with a as (x := 1):\n    pass\n", "cannot assign to named expression"},
		{"del (x := 1)\n", "cannot delete named expression"},
		{"(x := 1): int\n", "illegal target for annotation"},
		{"def f():\n    return x := 1\n", "invalid syntax"},
		{"f(a=x := 1)\n", "invalid syntax"},
		{"f(**x := 1)\n", "invalid syntax"},
		{"lambda x := 1: x\n", "invalid syntax"},
		{"def f(x = y := 1): pass\n", "invalid syntax"},
		{"if x := 1, 2:\n    pass\n", "invalid syntax"},
		{"x = [z for z in a if y := z]\n", "invalid syntax"},
		{`f"{(1 := 2)}"` + "\n", "cannot use assignment expressions with literal"},
	}
	for _, test := range tests {
		_, err := ParseString(test.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		if got := walrusSyntaxText(err); got != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, got, test.msg)
		}
	}
}
