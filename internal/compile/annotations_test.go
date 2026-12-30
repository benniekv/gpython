// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 21 compiler changes: the code emitted for PEP 526
// annotated assignments at module, class and function scope, the annotation
// name tuple and argument counts for annotated functions, and the PEP 570
// Posonlyargcount / Argcount / Varnames layout.
//
// Recorded deviations:
//   - A function-local annotation emits no annotation code and is not
//     evaluated, matching CPython 3.15; a bare local annotation leaves the
//     name local, and gpython's do_LOAD_FAST raises NameError for an unbound
//     local where CPython raises UnboundLocalError (pre-existing FIXME in
//     internal/vm/eval.go, recorded here because the annotation probe exposes it).
//   - Module/class annotation setup is emitted as ordinary bytecode (a
//     synthetic try/except for a module, a store for a class) instead of
//     CPython 3.6-3.13's SETUP_ANNOTATIONS opcode, because internal/vm/opcodes_test.go
//     fixes the opcode list at 129 entries and may not be edited here.
//   - Module-level annotations are evaluated eagerly at definition time;
//     CPython 3.15 defers them through __annotate__ (PEP 649, phase 30).

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// annotationCountOp counts instructions with opcode op.
func annotationCountOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// annotationIndexOp returns the index of the first opcode op, or -1.
func annotationIndexOp(insts []decodedInstr, op vm.OpCode) int {
	for i, instr := range insts {
		if instr.op == op {
			return i
		}
	}
	return -1
}

// annotationHasName reports whether names contains name.
func annotationHasName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

// annotationHasStringConst reports whether code's constants contain the
// string want.
func annotationHasStringConst(code *pytypes.Code, want string) bool {
	for _, c := range code.Consts {
		if s, ok := c.(pytypes.String); ok && string(s) == want {
			return true
		}
	}
	return false
}

// annotationHasIntConst reports whether code's constants contain the int want.
func annotationHasIntConst(code *pytypes.Code, want int64) bool {
	for _, c := range code.Consts {
		if n, ok := c.(pytypes.Int); ok && int64(n) == want {
			return true
		}
	}
	return false
}

// TestAnnAssignCompileModule checks a simple module-level annotation assigns
// the value, evaluates the annotation and stores it in __annotations__ after
// the assignment.
func TestAnnAssignCompileModule(t *testing.T) {
	code := compileImportCode(t, "x: int = 1\n")
	insts := decodeCode(t, []byte(code.Code))

	for _, name := range []string{"x", "int", "__annotations__"} {
		if !annotationHasName(code.Names, name) {
			t.Errorf("module code names %v lack %q", code.Names, name)
		}
	}
	if !annotationHasStringConst(code, "x") {
		t.Errorf("module code constants %v lack annotation key \"x\"", code.Consts)
	}
	if !annotationHasIntConst(code, 1) {
		t.Errorf("module code constants %v lack value 1", code.Consts)
	}
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 1 {
		t.Errorf("STORE_SUBSCR count = %d, want 1 (the annotation store)", got)
	}
	storeNameX := -1
	storeSubscr := annotationIndexOp(insts, vm.STORE_SUBSCR)
	for i, instr := range insts {
		if instr.op == vm.STORE_NAME && int(instr.arg) < len(code.Names) && code.Names[instr.arg] == "x" {
			storeNameX = i
			break
		}
	}
	if storeNameX < 0 {
		t.Fatalf("no STORE_NAME x in %+v", insts)
	}
	if !(storeNameX < storeSubscr) {
		t.Errorf("STORE_NAME x at %d is not before STORE_SUBSCR at %d; CPython 3.15 assigns the value before storing the annotation", storeNameX, storeSubscr)
	}
}

// TestAnnAssignCompileModuleBare checks a bare module annotation stores only
// the annotation and has no value assignment.
func TestAnnAssignCompileModuleBare(t *testing.T) {
	code := compileImportCode(t, "x: int\n")
	insts := decodeCode(t, []byte(code.Code))
	if !annotationHasStringConst(code, "x") {
		t.Errorf("constants %v lack annotation key \"x\"", code.Consts)
	}
	if annotationHasIntConst(code, 1) {
		t.Errorf("constants %v unexpectedly contain the value 1", code.Consts)
	}
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 1 {
		t.Errorf("STORE_SUBSCR count = %d, want 1", got)
	}
	for i, instr := range insts {
		if instr.op == vm.STORE_NAME && int(instr.arg) < len(code.Names) && code.Names[instr.arg] == "x" {
			t.Errorf("bare annotation emitted STORE_NAME x at instruction %d", i)
		}
	}
}

// TestAnnAssignCompileComplexTarget checks a non-simple target assigns the
// value and neither evaluates nor stores the annotation.
func TestAnnAssignCompileComplexTarget(t *testing.T) {
	tests := []string{
		"o.x: int = 1\n",
		"a[0]: int = 1\n",
		"(x): int = 1\n",
	}
	for _, src := range tests {
		code := compileImportCode(t, src)
		if annotationHasName(code.Names, "__annotations__") {
			t.Errorf("%q: names %v unexpectedly contain __annotations__", src, code.Names)
		}
		if annotationHasName(code.Names, "int") {
			t.Errorf("%q: names %v unexpectedly contain the annotation name int", src, code.Names)
		}
		if got := annotationCountOp(decodeCode(t, []byte(code.Code)), vm.STORE_SUBSCR); got != 0 {
			// x[0]: int = 1 has one STORE_SUBSCR for the target assignment,
			// not for an annotation; the annotation test is the Names check
			// above, so only require that no annotation name is referenced.
			_ = got
		}
	}
	// The attribute and parenthesized-name forms do not use STORE_SUBSCR at
	// all; the subscript target uses it once for the assignment.
	if got := annotationCountOp(decodeCode(t, []byte(compileImportCode(t, "o.x: int = 1\n").Code)), vm.STORE_SUBSCR); got != 0 {
		t.Errorf("o.x: int = 1 STORE_SUBSCR count = %d, want 0", got)
	}
	if got := annotationCountOp(decodeCode(t, []byte(compileImportCode(t, "a[0]: int = 1\n").Code)), vm.STORE_SUBSCR); got != 1 {
		t.Errorf("a[0]: int = 1 STORE_SUBSCR count = %d, want 1 (the subscript assignment)", got)
	}
}

// TestAnnAssignCompileFunctionLocal checks a function-local annotation is
// not stored or evaluated; only the value assignment is compiled.
func TestAnnAssignCompileFunctionLocal(t *testing.T) {
	module := compileImportCode(t, "def f():\n    x: int = 5\n    return x\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if annotationHasName(f.Names, "__annotations__") {
		t.Errorf("function f names %v unexpectedly contain __annotations__", f.Names)
	}
	if annotationHasName(f.Names, "int") {
		t.Errorf("function f names %v unexpectedly contain int; the local annotation must not be evaluated", f.Names)
	}
	if len(f.Varnames) == 0 || f.Varnames[0] != "x" {
		t.Errorf("function f Varnames = %v, want [x ...]", f.Varnames)
	}
	insts := decodeCode(t, []byte(f.Code))
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 0 {
		t.Errorf("function f STORE_SUBSCR count = %d, want 0", got)
	}
	if got := annotationCountOp(insts, vm.STORE_FAST); got != 1 {
		t.Errorf("function f STORE_FAST count = %d, want 1 (the value assignment)", got)
	}

	bare := findCode(compileImportCode(t, "def g():\n    y: str\n    return 1\n"), "g")
	if bare == nil {
		t.Fatal("nested code g not found")
	}
	if annotationHasName(bare.Names, "str") || annotationHasName(bare.Names, "__annotations__") {
		t.Errorf("bare local annotation helper names = %v, want neither str nor __annotations__", bare.Names)
	}
	if got := annotationCountOp(decodeCode(t, []byte(bare.Code)), vm.STORE_FAST); got != 0 {
		t.Errorf("bare local annotation STORE_FAST count = %d, want 0", got)
	}
	if annotationHasName(bare.Varnames, "y") {
		t.Errorf("bare local annotation g Varnames = %v, want no y (CPython 3.15 omits an unused annotated local from co_varnames)", bare.Varnames)
	}

	// A used bare local annotation still leaves the name local; CPython
	// 3.15 raises UnboundLocalError on the load, gpython's do_LOAD_FAST
	// raises NameError (pre-existing FIXME recorded in internal/vm/eval.go).
	used := findCode(compileImportCode(t, "def h():\n    y: str\n    return y\n"), "h")
	if used == nil {
		t.Fatal("nested code h not found")
	}
	if !annotationHasName(used.Varnames, "y") {
		t.Errorf("used bare local annotation h Varnames = %v, want y", used.Varnames)
	}
	if annotationHasName(used.Names, "str") || annotationHasName(used.Names, "__annotations__") {
		t.Errorf("used bare local annotation h names = %v, want neither str nor __annotations__", used.Names)
	}
}

// TestAnnAssignCompileClass checks a class body with a simple annotation
// sets up its own __annotations__ dict and stores the entry.
func TestAnnAssignCompileClass(t *testing.T) {
	module := compileImportCode(t, "class C:\n    a: int = 2\n")
	c := findCode(module, "C")
	if c == nil {
		t.Fatal("nested class code C not found")
	}
	if !annotationHasName(c.Names, "__annotations__") {
		t.Errorf("class C names %v lack __annotations__", c.Names)
	}
	if !annotationHasStringConst(c, "a") {
		t.Errorf("class C constants %v lack annotation key \"a\"", c.Consts)
	}
	insts := decodeCode(t, []byte(c.Code))
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 1 {
		t.Errorf("class C STORE_SUBSCR count = %d, want 1", got)
	}
	foundStoreSetup := false
	for _, instr := range insts {
		if instr.op == vm.STORE_NAME && int(instr.arg) < len(c.Names) && c.Names[instr.arg] == "__annotations__" {
			foundStoreSetup = true
			break
		}
	}
	if !foundStoreSetup {
		t.Errorf("class C did not store the __annotations__ setup dict: %+v", insts)
	}

	d := findCode(compileImportCode(t, "class D:\n    pass\n"), "D")
	if d == nil {
		t.Fatal("nested class code D not found")
	}
	if annotationHasName(d.Names, "__annotations__") {
		t.Errorf("unannotated class D names %v unexpectedly contain __annotations__", d.Names)
	}
}

// TestPosonlyCompileCounts checks Posonlyargcount, Argcount, Kwonlyargcount
// and Varnames for a def and a lambda with the `/` marker.
func TestPosonlyCompileCounts(t *testing.T) {
	module := compileImportCode(t, "def f(a, /, b, *, c): pass\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if f.Argcount != 2 || f.Posonlyargcount != 1 || f.Kwonlyargcount != 1 {
		t.Errorf("def f counts Argcount=%d Posonlyargcount=%d Kwonlyargcount=%d, want 2,1,1",
			f.Argcount, f.Posonlyargcount, f.Kwonlyargcount)
	}
	wantVars := []string{"a", "b", "c"}
	if len(f.Varnames) != len(wantVars) {
		t.Fatalf("def f Varnames = %v, want %v", f.Varnames, wantVars)
	}
	for i, want := range wantVars {
		if f.Varnames[i] != want {
			t.Errorf("def f Varnames[%d] = %q, want %q", i, f.Varnames[i], want)
		}
	}

	noPos := findCode(compileImportCode(t, "def g(a, b): pass\n"), "g")
	if noPos == nil {
		t.Fatal("nested code g not found")
	}
	if noPos.Argcount != 2 || noPos.Posonlyargcount != 0 {
		t.Errorf("def g counts Argcount=%d Posonlyargcount=%d, want 2,0", noPos.Argcount, noPos.Posonlyargcount)
	}

	lam := findCode(compileImportCode(t, "l = lambda a, /, b: a\n"), "<lambda>")
	if lam == nil {
		t.Fatal("nested lambda code not found")
	}
	if lam.Argcount != 2 || lam.Posonlyargcount != 1 {
		t.Errorf("lambda counts Argcount=%d Posonlyargcount=%d, want 2,1", lam.Argcount, lam.Posonlyargcount)
	}
	if len(lam.Varnames) != 2 || lam.Varnames[0] != "a" || lam.Varnames[1] != "b" {
		t.Errorf("lambda Varnames = %v, want [a b]", lam.Varnames)
	}
}

// TestFunctionAnnotationsCompile checks the MAKE_FUNCTION argument carries
// the positional defaults, the kw-only defaults and the annotation name tuple
// in source order including the positional-only parameter and the return.
func TestFunctionAnnotationsCompile(t *testing.T) {
	src := "def f(a: int, /, b: str = 'x', *args: float, c: bool, d=2, **kw: object) -> bool:\n    pass\n"
	module := compileImportCode(t, src)
	insts := decodeCode(t, []byte(module.Code))

	var makeArg uint32
	found := false
	for _, instr := range insts {
		if instr.op == vm.MAKE_FUNCTION || instr.op == vm.MAKE_CLOSURE {
			makeArg = instr.arg
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no MAKE_FUNCTION/MAKE_CLOSURE in module code")
	}
	posdefaults := makeArg & 0xff
	kwdefaults := (makeArg >> 8) & 0xff
	numAnnotations := (makeArg >> 16) & 0x7fff
	if posdefaults != 1 {
		t.Errorf("MAKE_FUNCTION posdefaults = %d, want 1 (b='x')", posdefaults)
	}
	if kwdefaults != 1 {
		t.Errorf("MAKE_FUNCTION kwdefaults = %d, want 1 (d=2)", kwdefaults)
	}
	if numAnnotations != 7 {
		t.Errorf("MAKE_FUNCTION num_annotations = %d, want 7 (six names plus the tuple)", numAnnotations)
	}

	wantNames := []string{"a", "b", "args", "c", "kw", "return"}
	foundTuple := false
	for _, c := range module.Consts {
		tuple, ok := c.(pytypes.Tuple)
		if !ok || len(tuple) != len(wantNames) {
			continue
		}
		matches := true
		for i, want := range wantNames {
			s, ok := tuple[i].(pytypes.String)
			if !ok || string(s) != want {
				matches = false
				break
			}
		}
		if matches {
			foundTuple = true
			break
		}
	}
	if !foundTuple {
		t.Errorf("module constants %v lack the annotation name tuple %v", module.Consts, wantNames)
	}
	for _, name := range []string{"int", "str", "float", "bool", "object"} {
		if !annotationHasName(module.Names, name) {
			t.Errorf("module names %v lack annotation name %q", module.Names, name)
		}
	}
}

// TestAnnotationsCompileSyntaxErrors checks Compile surfaces the parser's
// annotation and parameter SyntaxErrors. The duplicate-parameter case uses
// symtable's recorded 3.4 text "duplicate argument 'a' in function
// definition" where CPython 3.15 says "duplicate parameter 'a'" (the old text
// is asserted by the CPython 3.4 symtable golden data).
func TestAnnotationsCompileSyntaxErrors(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{"1: int\n", "illegal target for annotation"},
		{"x, y: int\n", "only single target (not tuple) can be annotated"},
		{"def f(/, a): pass\n", "at least one parameter must precede /"},
		{"def f(a, /, a): pass\n", "duplicate argument 'a' in function definition"},
	}
	for _, test := range tests {
		_, err := Compile(test.src, "<string>", pytypes.ExecMode, 0, true)
		if err == nil {
			t.Errorf("Compile(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		exc, ok := err.(*pytypes.Exception)
		if !ok || exc.Type() != pytypes.SyntaxError {
			t.Errorf("Compile(%q) error = %T %v, want SyntaxError", test.src, err, err)
			continue
		}
		args := exc.Args.(pytypes.Tuple)
		msg := string(args[0].(pytypes.String))
		if msg != test.msg {
			t.Errorf("Compile(%q) error = %q, want %q", test.src, msg, test.msg)
		}
	}
}
