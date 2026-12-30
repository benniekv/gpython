// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests that PEP 649 deferred annotations leave the AST unchanged. Measured
// from CPython 3.15.2/3.15.3's ast.dump (probe 2026-12-30):
//   x: int = 1  -> AnnAssign(target=Name(id='x', ctx=Store()),
//                           annotation=Name(id='int'), value=Constant(1),
//                           simple=1)
//   def f(x: int) -> str: ... -> FunctionDef(name='f',
//       args=arguments(args=[arg(arg='x', annotation=Name(id='int'))]),
//       body=[Expr(value=Constant(value=Ellipsis))], returns=Name(id='str'))
//   class C: a: int -> ClassDef(name='C',
//       body=[AnnAssign(target=Name(id='a', ctx=Store()),
//                       annotation=Name(id='int'), simple=1)])
// No AST node or field was added for PEP 649: the annotation expression stays
// on its AnnAssign/Arg/returns field and the compiler moves it into the
// generated __annotate__ scope.

package ast_test

import (
	"testing"

	"github.com/go-python/gpython/ast"
)

// TestPEP649AnnotationASTUnchanged checks the AnnAssign, function and class
// annotation AST shape is the phase 21/28 shape.
func TestPEP649AnnotationASTUnchanged(t *testing.T) {
	mod := annotationParse(t, "x: int = 1\n")
	ann, ok := mod.Body[0].(*ast.AnnAssign)
	if !ok {
		t.Fatalf("x: int = 1 statement is %T, want *ast.AnnAssign", mod.Body[0])
	}
	if ann.Simple != 1 || ann.Value == nil {
		t.Errorf("AnnAssign simple/value = %d/%v, want 1/non-nil", ann.Simple, ann.Value)
	}
	if name, ok := ann.Target.(*ast.Name); !ok || name.Id != "x" || name.Ctx != ast.Store {
		t.Errorf("AnnAssign target = %#v, want Name(id='x', ctx=Store())", ann.Target)
	}
	if name, ok := ann.Annotation.(*ast.Name); !ok || name.Id != "int" {
		t.Errorf("AnnAssign annotation = %#v, want Name(id='int')", ann.Annotation)
	}

	mod = annotationParse(t, "def f(x: int) -> str: ...\n")
	fn, ok := mod.Body[0].(*ast.FunctionDef)
	if !ok {
		t.Fatalf("def statement is %T, want *ast.FunctionDef", mod.Body[0])
	}
	if len(fn.Args.Args) != 1 || fn.Args.Args[0].Arg != "x" {
		t.Fatalf("f Args = %#v, want [x]", fn.Args.Args)
	}
	if name, ok := fn.Args.Args[0].Annotation.(*ast.Name); !ok || name.Id != "int" {
		t.Errorf("f parameter annotation = %#v, want Name(id='int')", fn.Args.Args[0].Annotation)
	}
	if name, ok := fn.Returns.(*ast.Name); !ok || name.Id != "str" {
		t.Errorf("f returns = %#v, want Name(id='str')", fn.Returns)
	}

	mod = annotationParse(t, "class C:\n    a: T\n")
	cls, ok := mod.Body[0].(*ast.ClassDef)
	if !ok {
		t.Fatalf("class statement is %T, want *ast.ClassDef", mod.Body[0])
	}
	cann, ok := cls.Body[0].(*ast.AnnAssign)
	if !ok {
		t.Fatalf("class body statement is %T, want *ast.AnnAssign", cls.Body[0])
	}
	if name, ok := cann.Annotation.(*ast.Name); !ok || name.Id != "T" {
		t.Errorf("class AnnAssign annotation = %#v, want Name(id='T')", cann.Annotation)
	}
}

// TestPEP649AnnotationWalk checks Walk still visits annotation expressions
// (the parser and AST are unaware of the compiler's __annotate__ split).
func TestPEP649AnnotationWalk(t *testing.T) {
	mod := annotationParse(t, "def f(x: Mark) -> Ret: pass\nclass C:\n    a: Mark\n")
	seen := map[string]bool{}
	ast.Walk(mod, func(node ast.Ast) bool {
		if name, ok := node.(*ast.Name); ok {
			seen[string(name.Id)] = true
		}
		return true
	})
	for _, want := range []string{"Mark", "Ret"} {
		if !seen[want] {
			t.Errorf("Walk did not visit Name(%q); seen %v", want, seen)
		}
	}
}
