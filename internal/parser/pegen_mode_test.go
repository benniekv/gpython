// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// Tests that the production Parse/ParseString dispatch and the pegen
// entry ParsePegASTMode support all three compile modes and convert parser
// errors to the pytypes.SyntaxError family with the CPython 3.15.2 attributes.

import (
	"bytes"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestPegASTModeEval checks that eval mode uses the eval start rule.
func TestPegASTModeEval(t *testing.T) {
	mod, _, ok, err := ParsePegASTMode([]byte("x + 1"), pytypes.EvalMode)
	if err != nil || !ok {
		t.Fatalf("ParsePegASTMode(eval): ok=%v err=%v", ok, err)
	}
	expr, isExpr := mod.(*ast.Expression)
	if !isExpr {
		t.Fatalf("eval mode returned %T, want *ast.Expression", mod)
	}
	bin, isBin := expr.Body.(*ast.BinOp)
	if !isBin {
		t.Fatalf("eval body is %T, want *ast.BinOp", expr.Body)
	}
	if name, isName := bin.Left.(*ast.Name); !isName || name.Id != "x" {
		t.Errorf("binop left = %#v, want Name(x)", bin.Left)
	}
}

// TestPegASTModeSingle checks that single mode uses the interactive start
// rule and returns an *ast.Interactive module.
func TestPegASTModeSingle(t *testing.T) {
	mod, _, ok, err := ParsePegASTMode([]byte("x = 1\n"), pytypes.SingleMode)
	if err != nil || !ok {
		t.Fatalf("ParsePegASTMode(single): ok=%v err=%v", ok, err)
	}
	inter, isInter := mod.(*ast.Interactive)
	if !isInter {
		t.Fatalf("single mode returned %T, want *ast.Interactive", mod)
	}
	if len(inter.Body) != 1 {
		t.Fatalf("interactive body has %d statements, want 1", len(inter.Body))
	}
	if _, isAssign := inter.Body[0].(*ast.Assign); !isAssign {
		t.Errorf("interactive statement is %T, want *ast.Assign", inter.Body[0])
	}
}

// TestPegASTModeSingleCompound checks that a compound statement in single
// mode gets the NEWLINE the interactive grammar expects after its DEDENT, with
// and without a trailing blank line.
func TestPegASTModeSingleCompound(t *testing.T) {
	for _, src := range []string{
		"for i in range(3):\n    x = i\n",
		"for i in range(3):\n    x = i\n\n",
		"if x: pass\n",
	} {
		mod, _, ok, err := ParsePegASTMode([]byte(src), pytypes.SingleMode)
		if err != nil || !ok {
			t.Errorf("ParsePegASTMode(single, %q): ok=%v err=%v", src, ok, err)
			continue
		}
		inter, isInter := mod.(*ast.Interactive)
		if !isInter || len(inter.Body) != 1 {
			t.Errorf("single mode %q returned %T with body %v, want one-statement Interactive", src, mod, inter)
		}
	}
}

// TestPegASTModeErrorPositions checks that eval and single mode errors carry
// the parser's line and column through the two-pass error protocol.
func TestPegASTModeErrorPositions(t *testing.T) {
	_, _, ok, err := ParsePegASTMode([]byte("x +"), pytypes.EvalMode)
	if ok || err == nil {
		t.Fatalf("eval invalid: ok=%v err=%v", ok, err)
	}
	se, isSyntax := err.(*pegenrt.SyntaxError)
	if !isSyntax {
		t.Fatalf("eval invalid error is %T, want *pegenrt.SyntaxError", err)
	}
	if se.Line != 1 || se.Col != 4 {
		t.Errorf("eval invalid position = %d:%d, want 1:4", se.Line, se.Col)
	}

	_, _, ok, err = ParsePegASTMode([]byte("x =\n"), pytypes.SingleMode)
	if ok || err == nil {
		t.Fatalf("single invalid: ok=%v err=%v", ok, err)
	}
	se, isSyntax = err.(*pegenrt.SyntaxError)
	if !isSyntax {
		t.Fatalf("single invalid error is %T, want *pegenrt.SyntaxError", err)
	}
	if se.Line != 1 || se.Col != 4 {
		t.Errorf("single invalid position = %d:%d, want 1:4", se.Line, se.Col)
	}
}

// TestParseDispatchModes checks that Parse dispatches to the pegen parser for
// exec, eval and single and returns the matching ast.Mod type.
func TestParseDispatchModes(t *testing.T) {
	mod, err := Parse(bytes.NewBufferString("x = 1\n"), "exec.py", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("Parse(exec): %v", err)
	}
	if _, ok := mod.(*ast.Module); !ok {
		t.Errorf("exec mode returned %T, want *ast.Module", mod)
	}
	mod, err = Parse(bytes.NewBufferString("x + 1"), "eval.py", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("Parse(eval): %v", err)
	}
	if _, ok := mod.(*ast.Expression); !ok {
		t.Errorf("eval mode returned %T, want *ast.Expression", mod)
	}
	mod, err = Parse(bytes.NewBufferString("x = 1\n"), "single.py", pytypes.SingleMode)
	if err != nil {
		t.Fatalf("Parse(single): %v", err)
	}
	if _, ok := mod.(*ast.Interactive); !ok {
		t.Errorf("single mode returned %T, want *ast.Interactive", mod)
	}
}

// TestParseErrorConversion checks the pytypes.SyntaxError conversion contract:
// message in Args, filename, lineno, offset, end_lineno and end_offset in the
// exception dictionary.
func TestParseErrorConversion(t *testing.T) {
	_, err := Parse(bytes.NewBufferString("x =\n"), "virtual.py", pytypes.ExecMode)
	if err == nil {
		t.Fatal("Parse accepted invalid source")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T, want *pytypes.Exception", err)
	}
	if exc.Type() != pytypes.SyntaxError {
		t.Errorf("exception type = %v, want SyntaxError", exc.Type())
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) != 1 {
		t.Fatalf("exception args = %#v, want one message", exc.Args)
	}
	if _, ok := args[0].(pytypes.String); !ok {
		t.Errorf("exception message is %T, want pytypes.String", args[0])
	}
	checks := map[string]pytypes.Object{
		"filename":   pytypes.String("virtual.py"),
		"lineno":     pytypes.Int(1),
		"offset":     pytypes.Int(4),
		"end_lineno": pytypes.Int(1),
		"end_offset": pytypes.Int(5),
	}
	for key, want := range checks {
		got, ok := exc.Dict.Get(key)
		if !ok || got != want {
			t.Errorf("SyntaxError.%s = %#v (ok=%v), want %#v", key, got, ok, want)
		}
	}
	if line, ok := exc.Dict.Get("line"); !ok || line != pytypes.String("x =\n") {
		t.Errorf("SyntaxError.line = %#v (ok=%v), want %q", line, ok, "x =\n")
	}
}

// TestParseIndentationErrorType checks that an indentation error from the
// parser becomes pytypes.IndentationError.
func TestParseIndentationErrorType(t *testing.T) {
	_, err := Parse(bytes.NewBufferString("if x:\n"), "indent.py", pytypes.ExecMode)
	if err == nil {
		t.Fatal("Parse accepted invalid indentation")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T, want *pytypes.Exception", err)
	}
	if exc.Type() != pytypes.IndentationError {
		t.Errorf("exception type = %v, want IndentationError", exc.Type())
	}
}
