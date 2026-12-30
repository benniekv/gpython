// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 22 compiler changes: NamedExpr evaluates its value,
// leaves it on the stack and emits the store after it; a walrus inside a
// comprehension binds in the enclosing non-comprehension scope (STORE_GLOBAL
// at module level, STORE_DEREF into an enclosing function cell); and the
// comprehension iterable, iteration-variable rebinding and class-body errors
// are CPython 3.15 SyntaxErrors raised by symtable at compile time.
//
// Recorded deviations from CPython 3.15:
//   - The duplicate is emitted with the existing DUP_TOP opcode rather than
//     3.11+ COPY 1; gpython has no COPY opcode yet (the phase 17 stub is for
//     phase 24) and this avoids adding any opcode to the pinned table.
//   - The comprehension still compiles to a nested function (phase 23 PEP 709
//     inlining is later), so the binding is STORE_DEREF/STORE_GLOBAL from the
//     nested function where 3.15 inlines and uses STORE_FAST/STORE_DEREF in
//     the enclosing function's frame.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// walrusCompileError checks that compiling src fails with a SyntaxError whose
// message is want.
func walrusCompileError(t *testing.T, src, want string) {
	t.Helper()
	_, err := Compile(src, "<string>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Errorf("Compile(%q) succeeded, want SyntaxError %q", src, want)
		return
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Errorf("Compile(%q) error is %T, want *pytypes.Exception SyntaxError", src, err)
		return
	}
	if exc.Type() != pytypes.SyntaxError {
		t.Errorf("Compile(%q) error type = %v, want SyntaxError", src, exc.Type())
		return
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Errorf("Compile(%q) exception args = %#v, want a message", src, exc.Args)
		return
	}
	msg, ok := args[0].(pytypes.String)
	if !ok {
		t.Errorf("Compile(%q) message is %T, want pytypes.String", src, args[0])
		return
	}
	if string(msg) != want {
		t.Errorf("Compile(%q) error = %q, want %q", src, string(msg), want)
	}
}

// walrusIndexOp returns the index of the first instruction with opcode op that
// matches arg when wantArg is non-nil, or -1.
func walrusIndexOp(insts []decodedInstr, op vm.OpCode, arg *uint32) int {
	for i, instr := range insts {
		if instr.op != op {
			continue
		}
		if arg != nil && instr.arg != *arg {
			continue
		}
		return i
	}
	return -1
}

// walrusCountOp counts instructions with opcode op.
func walrusCountOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// walrusNameIndex returns the index in names of want, or -1.
func walrusNameIndex(names []string, want string) int {
	for i, name := range names {
		if name == want {
			return i
		}
	}
	return -1
}

// TestWalrusCompileEmission checks that a NamedExpr emits LOAD_CONST value,
// DUP_TOP, then STORE_NAME for the target, and that the value is stored before
// the surrounding assignment uses it.
func TestWalrusCompileEmission(t *testing.T) {
	code := compileImportCode(t, "x = (y := 1)\n")
	insts := decodeCode(t, []byte(code.Code))

	one := uint32(0)
	for i, c := range code.Consts {
		if n, ok := c.(pytypes.Int); ok && n == 1 {
			one = uint32(i)
			break
		}
	}
	loadOne := walrusIndexOp(insts, vm.LOAD_CONST, &one)
	dup := walrusIndexOp(insts, vm.DUP_TOP, nil)
	yIdx := uint32(walrusNameIndex(code.Names, "y"))
	xIdx := uint32(walrusNameIndex(code.Names, "x"))
	if yIdx == uint32(len(code.Names)) || xIdx == uint32(len(code.Names)) {
		t.Fatalf("module names %v lack x or y", code.Names)
	}
	storeY := walrusIndexOp(insts, vm.STORE_NAME, &yIdx)
	storeX := walrusIndexOp(insts, vm.STORE_NAME, &xIdx)
	if loadOne < 0 || dup < 0 || storeY < 0 || storeX < 0 {
		t.Fatalf("instructions %+v lack load 1 / DUP_TOP / STORE_NAME y / STORE_NAME x", insts)
	}
	if !(loadOne < dup && dup < storeY && storeY < storeX) {
		t.Errorf("order load1=%d dup=%d storeY=%d storeX=%d, want load < dup < store y < store x",
			loadOne, dup, storeY, storeX)
	}
	if got := walrusCountOp(insts, vm.DUP_TOP); got != 1 {
		t.Errorf("DUP_TOP count = %d, want 1", got)
	}
	for _, op := range []vm.OpCode{vm.MAKE_CELL, vm.COPY_FREE_VARS, vm.LOAD_FAST_AND_CLEAR} {
		if got := walrusCountOp(insts, op); got != 0 {
			t.Errorf("module code uses %v %d times; phase 22 needs no new opcode", op, got)
		}
	}
}

// TestWalrusCompileFunctionLocal checks a walrus in a function binds a fast
// local with DUP_TOP then STORE_FAST and that the value is still on the stack.
func TestWalrusCompileFunctionLocal(t *testing.T) {
	module := compileImportCode(t, "def f():\n    y = (x := 5)\n    return x + y\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if walrusNameIndex(f.Varnames, "x") < 0 || walrusNameIndex(f.Varnames, "y") < 0 {
		t.Errorf("f Varnames = %v, want x and y", f.Varnames)
	}
	insts := decodeCode(t, []byte(f.Code))
	dup := walrusIndexOp(insts, vm.DUP_TOP, nil)
	xIdx := uint32(walrusNameIndex(f.Varnames, "x"))
	yIdx := uint32(walrusNameIndex(f.Varnames, "y"))
	storeX := walrusIndexOp(insts, vm.STORE_FAST, &xIdx)
	storeY := walrusIndexOp(insts, vm.STORE_FAST, &yIdx)
	if dup < 0 || storeX < 0 || storeY < 0 {
		t.Fatalf("instructions %+v lack DUP_TOP / STORE_FAST x / STORE_FAST y", insts)
	}
	if !(dup < storeX && storeX < storeY) {
		t.Errorf("order dup=%d storeX=%d storeY=%d, want dup < store x < store y", dup, storeX, storeY)
	}
	if got := walrusCountOp(insts, vm.MAKE_CELL); got != 0 {
		t.Errorf("function code uses MAKE_CELL %d times, want 0", got)
	}
}

// TestWalrusCompileComprehensionEnclosingFunction checks that a walrus in a
// comprehension binds a cell in the enclosing function and stores through a
// free-variable STORE_DEREF in the comprehension function.
func TestWalrusCompileComprehensionEnclosingFunction(t *testing.T) {
	module := compileImportCode(t, "def f(a):\n    r = [y := x * 2 for x in a]\n    return y\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	comp := findCode(module, "<listcomp>")
	if comp == nil {
		t.Fatal("nested code <listcomp> not found")
	}
	if walrusNameIndex(f.Cellvars, "y") < 0 {
		t.Errorf("enclosing f Cellvars = %v, want y", f.Cellvars)
	}
	if walrusNameIndex(comp.Freevars, "y") < 0 {
		t.Errorf("comprehension Freevars = %v, want y", comp.Freevars)
	}
	if walrusNameIndex(comp.Varnames, "y") >= 0 {
		t.Errorf("comprehension Varnames = %v unexpectedly contains y", comp.Varnames)
	}
	compInsts := decodeCode(t, []byte(comp.Code))
	if got := walrusCountOp(compInsts, vm.STORE_DEREF); got != 1 {
		t.Errorf("comprehension STORE_DEREF count = %d, want 1", got)
	}
	fInsts := decodeCode(t, []byte(f.Code))
	if got := walrusCountOp(fInsts, vm.LOAD_DEREF); got < 1 {
		t.Errorf("enclosing f LOAD_DEREF count = %d, want at least 1 for return y", got)
	}
}

// TestWalrusCompileComprehensionModule checks that a walrus in a
// module-level comprehension binds a module global and stores with
// STORE_GLOBAL from the comprehension function.
func TestWalrusCompileComprehensionModule(t *testing.T) {
	module := compileImportCode(t, "r = [y := x for x in a]\nout = y\n")
	comp := findCode(module, "<listcomp>")
	if comp == nil {
		t.Fatal("nested code <listcomp> not found")
	}
	if walrusNameIndex(module.Names, "y") < 0 {
		t.Errorf("module Names = %v, want y", module.Names)
	}
	if walrusNameIndex(comp.Names, "y") < 0 {
		t.Errorf("comprehension Names = %v, want y", comp.Names)
	}
	if walrusNameIndex(comp.Freevars, "y") >= 0 {
		t.Errorf("comprehension Freevars = %v unexpectedly contains y at module level", comp.Freevars)
	}
	yIdx := uint32(walrusNameIndex(comp.Names, "y"))
	compInsts := decodeCode(t, []byte(comp.Code))
	if walrusIndexOp(compInsts, vm.STORE_GLOBAL, &yIdx) < 0 {
		t.Errorf("comprehension instructions %+v lack STORE_GLOBAL y (index %d)", compInsts, yIdx)
	}
}

// TestWalrusCompileComprehensionErrors checks the compile-time PEP 572
// SyntaxErrors from symtable with CPython 3.15's exact texts.
func TestWalrusCompileComprehensionErrors(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{"x = [y := z for y in a]\n", "assignment expression cannot rebind comprehension iteration variable 'y'"},
		{"x = [y := z for z in a for y in b]\n", "assignment expression cannot rebind comprehension iteration variable 'y'"},
		{"x = [y for z in a if (z := 1)]\n", "assignment expression cannot rebind comprehension iteration variable 'z'"},
		{"x = [y for z in (w := a)]\n", "assignment expression cannot be used in a comprehension iterable expression"},
		{"x = [a for a in (b := c)]\n", "assignment expression cannot be used in a comprehension iterable expression"},
		{"x = [y := z for z in a for w in (v := b)]\n", "assignment expression cannot be used in a comprehension iterable expression"},
		{"x = [[x := y for y in b] for x in a]\n", "assignment expression cannot rebind comprehension iteration variable 'x'"},
		{"x = [[y := z for z in b] for y in a]\n", "assignment expression cannot rebind comprehension iteration variable 'y'"},
		{"class C:\n    x = [y := 1 for _ in [0]]\n", "assignment expression within a comprehension cannot be used in a class body"},
		{"class C:\n    [y := 1 for _ in [0]]\n", "assignment expression within a comprehension cannot be used in a class body"},
	}
	for _, test := range tests {
		walrusCompileError(t, test.src, test.msg)
	}
}

// TestWalrusCompileValidComprehension checks that a comprehension binding a
// non-iteration name compiles, including when the target is only visible in
// the enclosing scope.
func TestWalrusCompileValidComprehension(t *testing.T) {
	sources := []string{
		"x = [y := z for z in a]\n",
		"x = [z for z in a if (y := z)]\n",
		"x = [y := z for z in a if (y := 1)]\n",
		"x = {y := z for z in a}\n",
		"x = (y := z for z in a)\n",
		"def f(a):\n    return [y := x for x in a]\n",
	}
	for _, src := range sources {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}
