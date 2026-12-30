// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the CPython 3.15 AST shape of PEP 526 variable annotations and
// PEP 570 positional-only parameters: AnnAssign's target/annotation/value/
// simple fields, Arguments.posonlyargs, the arg node without posonly/kwonly
// flags, Walk coverage of AnnAssign and Dump output for the new fields.
//
// Deviation recorded: CPython 3.15's ast.dump with show_empty=False omits an
// empty posonlyargs; gpython's Dump omits it too (ast/dump.go), so the CPython
// 3.4 grammar golden data stays unchanged while a non-empty posonlyargs is
// printed with the 3.15 field name.

package ast_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// annotationParse parses src in exec mode and returns the module AST.
func annotationParse(t *testing.T, src string) *ast.Module {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	module, ok := mod.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Module", src, mod)
	}
	return module
}

// annotationFirstStmt parses src and returns its first statement as an
// *ast.AnnAssign.
func annotationFirstStmt(t *testing.T, src string) *ast.AnnAssign {
	t.Helper()
	module := annotationParse(t, src)
	if len(module.Body) != 1 {
		t.Fatalf("%q has %d statements, want 1", src, len(module.Body))
	}
	ann, ok := module.Body[0].(*ast.AnnAssign)
	if !ok {
		t.Fatalf("%q statement is %T, want *ast.AnnAssign", src, module.Body[0])
	}
	return ann
}

// TestAnnAssignASTShape checks the field values CPython 3.15 produces for a
// simple annotated assignment, a bare annotation, an attribute target and a
// parenthesised name target.
func TestAnnAssignASTShape(t *testing.T) {
	ann := annotationFirstStmt(t, "x: int = 1")
	name, ok := ann.Target.(*ast.Name)
	if !ok || name.Id != "x" || name.Ctx != ast.Store {
		t.Errorf("x: int = 1 target = %#v, want Name(id='x', ctx=Store())", ann.Target)
	}
	annotation, ok := ann.Annotation.(*ast.Name)
	if !ok || annotation.Id != "int" {
		t.Errorf("x: int = 1 annotation = %#v, want Name(id='int')", ann.Annotation)
	}
	value, ok := ann.Value.(*ast.Num)
	if !ok || value.N != pytypes.Int(1) {
		t.Errorf("x: int = 1 value = %#v, want Num(n=1)", ann.Value)
	}
	if ann.Simple != 1 {
		t.Errorf("x: int = 1 simple = %d, want 1", ann.Simple)
	}

	bare := annotationFirstStmt(t, "x: int")
	if bare.Value != nil {
		t.Errorf("x: int value = %#v, want nil", bare.Value)
	}
	if bare.Simple != 1 {
		t.Errorf("x: int simple = %d, want 1", bare.Simple)
	}

	attr := annotationFirstStmt(t, "self.x: int = 1")
	attrTarget, ok := attr.Target.(*ast.Attribute)
	if !ok || attrTarget.Attr != "x" || attrTarget.Ctx != ast.Store {
		t.Errorf("self.x: int = 1 target = %#v, want Attribute(attr='x', ctx=Store())", attr.Target)
	}
	if attr.Simple != 0 {
		t.Errorf("self.x: int = 1 simple = %d, want 0", attr.Simple)
	}

	paren := annotationFirstStmt(t, "(x): int = 1")
	parenName, ok := paren.Target.(*ast.Name)
	if !ok || parenName.Id != "x" {
		t.Errorf("(x): int = 1 target = %#v, want Name(id='x')", paren.Target)
	}
	if paren.Simple != 0 {
		t.Errorf("(x): int = 1 simple = %d, want 0", paren.Simple)
	}
}

// TestAnnAssignDump checks the 3.15 field names and order in Dump output.
func TestAnnAssignDump(t *testing.T) {
	ann := annotationFirstStmt(t, "x: int = 1")
	dump := ast.Dump(ann)
	wantPrefix := "AnnAssign(target=Name(id='x', ctx=Store()), annotation=Name(id='int', ctx=Load()), value="
	if !strings.HasPrefix(dump, wantPrefix) {
		t.Errorf("Dump = %q, want prefix %q", dump, wantPrefix)
	}
	if !strings.HasSuffix(dump, ", simple=1)") {
		t.Errorf("Dump = %q, want suffix \", simple=1)\"", dump)
	}
}

// TestAnnAssignDumpZeroSimple checks simple=0 is printed for a non-simple
// target, as CPython's AnnAssign.simple is an int rather than a bool.
func TestAnnAssignDumpZeroSimple(t *testing.T) {
	ann := annotationFirstStmt(t, "x[0]: int = 1")
	if !strings.HasSuffix(ast.Dump(ann), ", simple=0)") {
		t.Errorf("Dump = %q, want suffix \", simple=0)\"", ast.Dump(ann))
	}
}

// TestAnnAssignWalk checks that Walk visits the target, annotation and value
// of an AnnAssign node and their child nodes.
func TestAnnAssignWalk(t *testing.T) {
	ann := annotationFirstStmt(t, "self.x: int = 1")
	var kinds []string
	ast.Walk(ann, func(node ast.Ast) bool {
		if node != nil {
			kinds = append(kinds, node.Type().Name)
		}
		return true
	})
	want := map[string]bool{"AnnAssign": true, "Attribute": true, "Name": true, "Num": true}
	for _, kind := range kinds {
		delete(want, kind)
	}
	for kind := range want {
		t.Errorf("Walk did not visit a %s node; visited %v", kind, kinds)
	}
}

// TestArgumentsPosonlyAST checks the 3.15 arguments node for a signature with
// the `/` marker: posonlyargs before args, keyword-only args in kwonlyargs,
// and no posonly/kwonly field on the arg node.
func TestArgumentsPosonlyAST(t *testing.T) {
	module := annotationParse(t, "def f(a, /, b, *, c): pass\n")
	fn, ok := module.Body[0].(*ast.FunctionDef)
	if !ok {
		t.Fatalf("statement is %T, want *ast.FunctionDef", module.Body[0])
	}
	args := fn.Args
	if len(args.Posonlyargs) != 1 || args.Posonlyargs[0].Arg != "a" {
		t.Errorf("Posonlyargs = %#v, want [a]", args.Posonlyargs)
	}
	if len(args.Args) != 1 || args.Args[0].Arg != "b" {
		t.Errorf("Args = %#v, want [b]", args.Args)
	}
	if len(args.Kwonlyargs) != 1 || args.Kwonlyargs[0].Arg != "c" {
		t.Errorf("Kwonlyargs = %#v, want [c]", args.Kwonlyargs)
	}
	if len(args.KwDefaults) != 1 || args.KwDefaults[0] != nil {
		t.Errorf("KwDefaults = %#v, want [nil]", args.KwDefaults)
	}

	dump := ast.Dump(fn)
	if !strings.Contains(dump, "posonlyargs=[arg(arg='a', annotation=None)]") {
		t.Errorf("Dump of def f(a, /, b, *, c) = %q lacks posonlyargs", dump)
	}
}

// TestArgumentsPosonlyDumpOmittedWhenEmpty checks that an empty posonlyargs
// is omitted from Dump, keeping the 3.4 grammar golden data unchanged and
// matching CPython 3.15's default ast.dump(show_empty=False).
func TestArgumentsPosonlyDumpOmittedWhenEmpty(t *testing.T) {
	module := annotationParse(t, "def f(a): pass\n")
	dump := ast.Dump(module.Body[0])
	if strings.Contains(dump, "posonlyargs") {
		t.Errorf("Dump of def f(a) = %q unexpectedly contains posonlyargs", dump)
	}
	if !strings.Contains(dump, "args=[arg(arg='a', annotation=None)]") {
		t.Errorf("Dump of def f(a) = %q lacks args", dump)
	}
}

// TestArgumentsPosonlyLambdaAST checks the `/` marker in a lambda parameter
// list reaches Posonlyargs.
func TestArgumentsPosonlyLambdaAST(t *testing.T) {
	mod, err := parser.ParseString("lambda a, /, b: a", pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(lambda) failed: %v", err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("returned %T, want *ast.Expression", mod)
	}
	lam, ok := expr.Body.(*ast.Lambda)
	if !ok {
		t.Fatalf("body is %T, want *ast.Lambda", expr.Body)
	}
	if len(lam.Args.Posonlyargs) != 1 || lam.Args.Posonlyargs[0].Arg != "a" {
		t.Errorf("lambda Posonlyargs = %#v, want [a]", lam.Args.Posonlyargs)
	}
	if len(lam.Args.Args) != 1 || lam.Args.Args[0].Arg != "b" {
		t.Errorf("lambda Args = %#v, want [b]", lam.Args.Args)
	}
}

// TestArgumentsPosonlyDefaultsAST checks that positional defaults cover
// posonlyargs and args together, in combined order, while kwonly defaults
// stay aligned with kwonlyargs with nil gaps.
func TestArgumentsPosonlyDefaultsAST(t *testing.T) {
	module := annotationParse(t, "def f(a=1, /, b=2, *, c, d=3): pass\n")
	fn := module.Body[0].(*ast.FunctionDef)
	args := fn.Args
	if len(args.Posonlyargs) != 1 || args.Posonlyargs[0].Arg != "a" {
		t.Errorf("Posonlyargs = %#v, want [a]", args.Posonlyargs)
	}
	if len(args.Args) != 1 || args.Args[0].Arg != "b" {
		t.Errorf("Args = %#v, want [b]", args.Args)
	}
	if len(args.Defaults) != 2 {
		t.Fatalf("Defaults has %d entries, want 2", len(args.Defaults))
	}
	if n, ok := args.Defaults[0].(*ast.Num); !ok || n.N != pytypes.Int(1) {
		t.Errorf("Defaults[0] = %#v, want Num(1)", args.Defaults[0])
	}
	if n, ok := args.Defaults[1].(*ast.Num); !ok || n.N != pytypes.Int(2) {
		t.Errorf("Defaults[1] = %#v, want Num(2)", args.Defaults[1])
	}
	if len(args.Kwonlyargs) != 2 || args.Kwonlyargs[0].Arg != "c" || args.Kwonlyargs[1].Arg != "d" {
		t.Errorf("Kwonlyargs = %#v, want [c d]", args.Kwonlyargs)
	}
	if len(args.KwDefaults) != 2 || args.KwDefaults[0] != nil {
		t.Fatalf("KwDefaults = %#v, want [nil Num(3)]", args.KwDefaults)
	}
	if n, ok := args.KwDefaults[1].(*ast.Num); !ok || n.N != pytypes.Int(3) {
		t.Errorf("KwDefaults[1] = %#v, want Num(3)", args.KwDefaults[1])
	}
}
