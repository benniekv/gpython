// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 23 compiler change: list, set and dict comprehensions
// compile inline in the enclosing code object with LOAD_FAST_AND_CLEAR and
// END_FOR instead of a nested <listcomp>/<setcomp>/<dictcomp> function.
// Generator expressions still compile to a nested <genexpr> function.

package compile

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// countCompOp counts instructions with opcode op in insts.
func countCompOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// indexCompOp returns the index of the first instruction with opcode op and
// argument arg, or -1.
func indexCompOp(insts []decodedInstr, op vm.OpCode, arg uint32) int {
	for i, instr := range insts {
		if instr.op == op && instr.arg == arg {
			return i
		}
	}
	return -1
}

// countCompOpName counts instructions of opcode op whose argument indexes
// names[wantName].
func countCompOpName(insts []decodedInstr, names []string, op vm.OpCode, wantName string) int {
	idx := walrusNameIndex(names, wantName)
	if idx < 0 {
		return 0
	}
	return countCompOpWithArg(insts, op, uint32(idx))
}

// countCompOpWithArg counts instructions with opcode op and argument arg.
func countCompOpWithArg(insts []decodedInstr, op vm.OpCode, arg uint32) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op && instr.arg == arg {
			n++
		}
	}
	return n
}

// hiddenCompName returns the first hidden varname containing substr, or "".
func hiddenCompName(code *pytypes.Code, substr string) string {
	for name := range code.HiddenVarnames {
		if strings.Contains(name, substr) {
			return name
		}
	}
	return ""
}

// TestInlinedComprehensionNoNestedCode checks that list, set and dict
// comprehensions leave no nested <listcomp>/<setcomp>/<dictcomp> code object,
// emit LOAD_FAST_AND_CLEAR and END_FOR in the enclosing function, and add the
// iteration variable to the enclosing co_varnames (CPython 3.15's f.__code__
// has x in co_varnames and no <listcomp> constant).
func TestInlinedComprehensionNoNestedCode(t *testing.T) {
	for _, test := range []struct {
		src  string
		name string
	}{
		{"def f(lst):\n    return [x * 2 for x in lst]\n", "<listcomp>"},
		{"def f(lst):\n    return {x * 2 for x in lst}\n", "<setcomp>"},
		{"def f(lst):\n    return {x: x for x in lst}\n", "<dictcomp>"},
	} {
		module := compileImportCode(t, test.src)
		f := findCode(module, "f")
		if f == nil {
			t.Fatalf("nested code f not found for %q", test.src)
		}
		if nested := findCode(module, test.name); nested != nil {
			t.Errorf("%q: found nested %s code, want inline", test.src, test.name)
		}
		if walrusNameIndex(f.Varnames, "x") < 0 {
			t.Errorf("%q: f Varnames = %v, want x", test.src, f.Varnames)
		}
		insts := decodeCode(t, []byte(f.Code))
		if got := countCompOp(insts, vm.LOAD_FAST_AND_CLEAR); got < 2 {
			t.Errorf("%q: LOAD_FAST_AND_CLEAR count = %d, want at least 2 (save and restore)", test.src, got)
		}
		if got := countCompOp(insts, vm.END_FOR); got < 1 {
			t.Errorf("%q: END_FOR count = %d, want at least 1", test.src, got)
		}
	}
}

// TestInlinedComprehensionBytecodeShape checks the sequence for
// `def f(lst): return [x * 2 for x in lst]`: the outermost iterable is loaded
// first, the target is saved with LOAD_FAST_AND_CLEAR into a hidden temporary
// fast local, a SETUP_FINALLY cleanup wraps the loop, the loop ends with
// END_FOR, and the target is restored after POP_BLOCK and again in the cleanup
// handler before END_FINALLY.
func TestInlinedComprehensionBytecodeShape(t *testing.T) {
	module := compileImportCode(t, "def f(lst):\n    return [x * 2 for x in lst]\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	insts := decodeCode(t, []byte(f.Code))

	lstIdx := uint32(walrusNameIndex(f.Varnames, "lst"))
	xIdx := uint32(walrusNameIndex(f.Varnames, "x"))
	loadLst := indexCompOp(insts, vm.LOAD_FAST, lstIdx)
	loadClearX := indexCompOp(insts, vm.LOAD_FAST_AND_CLEAR, xIdx)
	if loadLst < 0 || loadClearX < 0 {
		t.Fatalf("instruction stream lacks LOAD_FAST lst (%d) or LOAD_FAST_AND_CLEAR x (%d): %+v", loadLst, loadClearX, insts)
	}
	if loadLst > loadClearX {
		t.Errorf("outermost iterable LOAD_FAST at %d comes after LOAD_FAST_AND_CLEAR at %d", loadLst, loadClearX)
	}
	saveName := hiddenCompName(f, "<save>x#")
	if saveName == "" {
		t.Fatalf("no hidden save temp for x; HiddenVarnames = %v Varnames = %v", f.HiddenVarnames, f.Varnames)
	}
	tempIdx := uint32(walrusNameIndex(f.Varnames, saveName))
	if tempIdx == uint32(len(f.Varnames)) || walrusNameIndex(f.Varnames, saveName) < 0 {
		t.Fatalf("hidden save temp %q not in Varnames %v", saveName, f.Varnames)
	}
	if !f.HiddenVarnames[saveName] {
		t.Errorf("hidden save temp %q not marked in HiddenVarnames", saveName)
	}
	if f.HiddenVarnames["x"] {
		t.Errorf("function-scope target x unexpectedly marked hidden")
	}
	if indexCompOp(insts, vm.STORE_FAST, tempIdx) < 0 {
		t.Errorf("instruction stream lacks STORE_FAST into hidden temp %q", saveName)
	}
	if got := countCompOp(insts, vm.SETUP_FINALLY); got != 1 {
		t.Errorf("SETUP_FINALLY count = %d, want 1", got)
	}
	if countCompOp(insts, vm.END_FINALLY) < 1 {
		t.Errorf("END_FINALLY count = %d, want at least 1", countCompOp(insts, vm.END_FINALLY))
	}
	if countCompOp(insts, vm.END_FOR) < 1 {
		t.Errorf("END_FOR count = %d, want at least 1", countCompOp(insts, vm.END_FOR))
	}
	if countCompOp(insts, vm.BUILD_LIST) < 1 || countCompOp(insts, vm.GET_ITER) < 1 {
		t.Errorf("instruction stream lacks BUILD_LIST or GET_ITER: %+v", insts)
	}
	if countCompOp(insts, vm.MAKE_CLOSURE) != 0 || countCompOp(insts, vm.MAKE_FUNCTION) != 0 {
		t.Errorf("inlined comprehension emitted MAKE_FUNCTION/MAKE_CLOSURE")
	}
	// The restore after the normal loop and the restore in the cleanup path
	// each do LOAD_FAST_AND_CLEAR temp; STORE_FAST x, and the loop target
	// itself stores x once per iteration, so there are three STORE_FAST x
	// instructions.
	if got := countCompOpWithArg(insts, vm.STORE_FAST, xIdx); got != 3 {
		t.Errorf("STORE_FAST x count = %d, want 3 (loop target plus normal and cleanup restore)", got)
	}
	if got := countCompOpWithArg(insts, vm.LOAD_FAST_AND_CLEAR, tempIdx); got != 2 {
		t.Errorf("LOAD_FAST_AND_CLEAR hidden temp count = %d, want 2", got)
	}
}

// TestInlinedComprehensionModuleClassScopes checks that at module and class
// scope the iteration variable lives in a hidden fast local of the enclosing
// code object instead of the module/class namespace, and that a class body
// comprehension reads a class-local name with LOAD_GLOBAL (so it raises
// NameError as CPython 3.15 does) rather than LOAD_NAME.
func TestInlinedComprehensionModuleClassScopes(t *testing.T) {
	module := compileImportCode(t, "r = [x for x in [1, 2]]\n")
	if findCode(module, "<listcomp>") != nil {
		t.Fatal("module comprehension produced nested <listcomp>")
	}
	if walrusNameIndex(module.Names, "x") >= 0 {
		t.Errorf("module Names = %v unexpectedly contains iteration variable x", module.Names)
	}
	hiddenX := hiddenCompName(module, "<comp>x#")
	if hiddenX == "" {
		t.Fatalf("module HiddenVarnames = %v lack hidden iteration slot for x", module.HiddenVarnames)
	}
	if walrusNameIndex(module.Varnames, hiddenX) < 0 {
		t.Errorf("module Varnames = %v lack hidden storage %q", module.Varnames, hiddenX)
	}
	insts := decodeCode(t, []byte(module.Code))
	if countCompOp(insts, vm.LOAD_FAST_AND_CLEAR) < 2 {
		t.Errorf("module instructions lack LOAD_FAST_AND_CLEAR: %+v", insts)
	}
	if countCompOp(insts, vm.END_FOR) < 1 {
		t.Errorf("module instructions lack END_FOR")
	}

	module = compileImportCode(t, "class C:\n    z = 5\n    y = [x + z for x in [1]]\n")
	c := findCode(module, "C")
	if c == nil {
		t.Fatal("class code C not found")
	}
	if findCode(module, "<listcomp>") != nil {
		t.Fatal("class comprehension produced nested <listcomp>")
	}
	cInsts := decodeCode(t, []byte(c.Code))
	if got := countCompOpName(cInsts, c.Names, vm.LOAD_GLOBAL, "z"); got < 1 {
		t.Errorf("class comprehension lacks LOAD_GLOBAL z (got %d), want class names hidden from comprehension", got)
	}
	if got := countCompOpName(cInsts, c.Names, vm.LOAD_NAME, "z"); got != 0 {
		t.Errorf("class comprehension uses LOAD_NAME z %d times, want 0", got)
	}
	hiddenX = hiddenCompName(c, "<comp>x#")
	if hiddenX == "" {
		t.Errorf("class HiddenVarnames = %v lack hidden storage for x", c.HiddenVarnames)
	}
}

// TestNestedComprehensionInline checks that nested comprehensions compile
// inline with a save/restore pair per target and two END_FOR loop exits.
func TestNestedComprehensionInline(t *testing.T) {
	module := compileImportCode(t, "def f(rows):\n    return [[c for c in r] for r in rows]\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if findCode(module, "<listcomp>") != nil {
		t.Fatal("nested comprehension produced a <listcomp> code object")
	}
	for _, name := range []string{"rows", "c", "r"} {
		if walrusNameIndex(f.Varnames, name) < 0 {
			t.Errorf("f Varnames = %v lack %q", f.Varnames, name)
		}
	}
	if hiddenCompName(f, "<save>r#") == "" || hiddenCompName(f, "<save>c#") == "" {
		t.Errorf("f HiddenVarnames = %v lack save temps for r and c", f.HiddenVarnames)
	}
	insts := decodeCode(t, []byte(f.Code))
	if got := countCompOp(insts, vm.END_FOR); got != 2 {
		t.Errorf("END_FOR count = %d, want 2 (one per inlined comprehension)", got)
	}
	if got := countCompOp(insts, vm.LOAD_FAST_AND_CLEAR); got < 4 {
		t.Errorf("LOAD_FAST_AND_CLEAR count = %d, want at least 4 (save and restore of r and c)", got)
	}
}

// TestGeneratorExpressionStillNested checks that a generator expression keeps
// its nested <genexpr> code object (PEP 709 inlines only list/set/dict
// comprehensions), and that its loop also uses the END_FOR pairing.
func TestGeneratorExpressionStillNested(t *testing.T) {
	module := compileImportCode(t, "def f():\n    return (x for x in [1])\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	gen := findCode(f, "<genexpr>")
	if gen == nil {
		t.Fatal("generator expression no longer has a nested <genexpr> code object")
	}
	insts := decodeCode(t, []byte(gen.Code))
	if countCompOp(insts, vm.END_FOR) < 1 {
		t.Errorf("genexpr code lacks END_FOR: %+v", insts)
	}
}

// TestInlinedComprehensionUnpackTargets checks that tuple, list and starred
// iteration targets are collected for save/restore and resolved as fast locals
// of the enclosing function with no nested comprehension code object.
func TestInlinedComprehensionUnpackTargets(t *testing.T) {
	for _, test := range []struct {
		src   string
		names []string
	}{
		{"def f(rows):\n    return [a + b for a, b in rows]\n", []string{"a", "b"}},
		{"def f(rows):\n    return [[a, b] for [a, b] in rows]\n", []string{"a", "b"}},
		{"def f(rows):\n    return [a for a, *b in rows]\n", []string{"a", "b"}},
	} {
		module := compileImportCode(t, test.src)
		if findCode(module, "<listcomp>") != nil {
			t.Errorf("%q: unexpected nested <listcomp>", test.src)
			continue
		}
		f := findCode(module, "f")
		if f == nil {
			t.Errorf("%q: function code f not found", test.src)
			continue
		}
		insts := decodeCode(t, []byte(f.Code))
		for _, name := range test.names {
			if walrusNameIndex(f.Varnames, name) < 0 {
				t.Errorf("%q: f Varnames = %v lack target %q", test.src, f.Varnames, name)
			}
			idx := uint32(walrusNameIndex(f.Varnames, name))
			if got := countCompOpWithArg(insts, vm.STORE_FAST, idx); got < 1 {
				t.Errorf("%q: no STORE_FAST for target %q", test.src, name)
			}
		}
		if countCompOp(insts, vm.LOAD_FAST_AND_CLEAR) < 4 {
			t.Errorf("%q: LOAD_FAST_AND_CLEAR count = %d, want at least 4 for two targets", test.src, countCompOp(insts, vm.LOAD_FAST_AND_CLEAR))
		}
	}
}

// TestInlinedComprehensionWalrusBinding checks that a walrus target in an
// inlined comprehension binds as a fast local of the enclosing function
// (STORE_FAST, not STORE_DEREF through a comprehension function) and as a
// module global with STORE_GLOBAL at module scope.
func TestInlinedComprehensionWalrusBinding(t *testing.T) {
	module := compileImportCode(t, "def f(a):\n    r = [y := x * 2 for x in a]\n    return y\n")
	if findCode(module, "<listcomp>") != nil {
		t.Fatal("comprehension with walrus still produced <listcomp>")
	}
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if walrusNameIndex(f.Cellvars, "y") >= 0 {
		t.Errorf("f Cellvars = %v unexpectedly contains walrus target y", f.Cellvars)
	}
	if walrusNameIndex(f.Varnames, "y") < 0 {
		t.Errorf("f Varnames = %v lack walrus target y", f.Varnames)
	}
	fInsts := decodeCode(t, []byte(f.Code))
	yIdx := uint32(walrusNameIndex(f.Varnames, "y"))
	if countCompOpWithArg(fInsts, vm.STORE_FAST, yIdx) != 1 {
		t.Errorf("f STORE_FAST y count = %d, want 1", countCompOpWithArg(fInsts, vm.STORE_FAST, yIdx))
	}

	module = compileImportCode(t, "r = [y := x for x in a]\nout = y\n")
	if findCode(module, "<listcomp>") != nil {
		t.Fatal("module comprehension with walrus produced <listcomp>")
	}
	moduleInsts := decodeCode(t, []byte(module.Code))
	if got := countCompOpName(moduleInsts, module.Names, vm.STORE_GLOBAL, "y"); got != 1 {
		t.Errorf("module STORE_GLOBAL y count = %d, want 1", got)
	}
}
