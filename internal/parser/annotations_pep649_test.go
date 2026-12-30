// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 30: PEP 649 deferred annotations do not change the parser's
// AST (measured from CPython 3.15.2/3.15.3 using ast.dump: AnnAssign keeps
// target/annotation/value/simple, function arg/returns annotations stay on
// Arg.Annotation and FunctionDef.Returns, class AnnAssign nodes are unchanged,
// and PEP 695 type_params are unchanged) and the existing annotation syntax
// errors still surface with CPython's texts.
//
// Recorded deviation: CPython 3.15's parser rejects a named expression inside
// an annotation (`def f(x: (y := 1)): pass`) with the SyntaxError "named
// expression cannot be used within an annotation"; gpython's parser accepts
// it, so no test asserts that error here (the phase 30 production work does
// not touch the parser).

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestPEP649AnnotationParserAST checks the production parser produces the
// unchanged annotation AST for module, class, function and generic forms.
func TestPEP649AnnotationParserAST(t *testing.T) {
	astNode, err := ParseString("x: int = 1\ndef f(a: Mark) -> Ret: pass\nclass C[T]:\n    b: T\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	mod, ok := astNode.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString returned %T, want *ast.Module", astNode)
	}
	if len(mod.Body) != 3 {
		t.Fatalf("module statements = %d, want 3", len(mod.Body))
	}
	assign, ok := mod.Body[0].(*ast.AnnAssign)
	if !ok {
		t.Fatalf("statement 0 is %T, want *ast.AnnAssign", mod.Body[0])
	}
	if name, ok := assign.Target.(*ast.Name); !ok || name.Id != "x" || assign.Simple != 1 {
		t.Errorf("AnnAssign target/simple = %#v/%d, want Name(x)/1", assign.Target, assign.Simple)
	}
	if name, ok := assign.Annotation.(*ast.Name); !ok || name.Id != "int" {
		t.Errorf("AnnAssign annotation = %#v, want Name(int)", assign.Annotation)
	}
	fn, ok := mod.Body[1].(*ast.FunctionDef)
	if !ok {
		t.Fatalf("statement 1 is %T, want *ast.FunctionDef", mod.Body[1])
	}
	if len(fn.Args.Args) != 1 || string(fn.Args.Args[0].Arg) != "a" {
		t.Fatalf("f args = %#v, want [a]", fn.Args.Args)
	}
	if name, ok := fn.Args.Args[0].Annotation.(*ast.Name); !ok || name.Id != "Mark" {
		t.Errorf("f arg annotation = %#v, want Name(Mark)", fn.Args.Args[0].Annotation)
	}
	if name, ok := fn.Returns.(*ast.Name); !ok || name.Id != "Ret" {
		t.Errorf("f returns = %#v, want Name(Ret)", fn.Returns)
	}
	cls, ok := mod.Body[2].(*ast.ClassDef)
	if !ok {
		t.Fatalf("statement 2 is %T, want *ast.ClassDef", mod.Body[2])
	}
	if len(cls.TypeParams) != 1 {
		t.Fatalf("class C type params = %d, want 1", len(cls.TypeParams))
	}
	cann, ok := cls.Body[0].(*ast.AnnAssign)
	if !ok {
		t.Fatalf("class body statement is %T, want *ast.AnnAssign", cls.Body[0])
	}
	if name, ok := cann.Annotation.(*ast.Name); !ok || name.Id != "T" {
		t.Errorf("class annotation = %#v, want Name(T)", cann.Annotation)
	}
}

// TestPEP649AnnotationParserErrors checks the existing annotation syntax
// errors measured from CPython 3.15.2/3.15.3 keep their texts.
func TestPEP649AnnotationParserErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"1: int\n", "illegal target for annotation"},
		{"x, y: int\n", "only single target (not tuple) can be annotated"},
		{"[x, y]: int\n", "only single target (not list) can be annotated"},
	}
	for _, tc := range tests {
		_, err := ParseString(tc.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", tc.src)
			continue
		}
		exc, ok := err.(*pytypes.Exception)
		if !ok || exc.Type() != pytypes.SyntaxError {
			t.Errorf("ParseString(%q) error = %T, want SyntaxError", tc.src, err)
			continue
		}
		args := exc.Args.(pytypes.Tuple)
		msg := string(args[0].(pytypes.String))
		if msg != tc.want {
			t.Errorf("ParseString(%q) error = %q, want %q", tc.src, msg, tc.want)
		}
	}
}
