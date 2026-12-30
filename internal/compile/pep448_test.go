// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 18 compiler emission of PEP 448 unpacking: CALL_KW for
// keyword calls, CALL_FUNCTION_EX for calls with * or ** unpacking,
// LIST_EXTEND/LIST_TO_TUPLE for list and tuple displays and call argument
// lists, SET_UPDATE for set displays and DICT_UPDATE/DICT_MERGE for dict
// displays and call keywords. Simple displays and simple calls must keep
// their cheaper BUILD_* and CALL_FUNCTION forms.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// pep448Has reports whether code contains op with the given argument.
func pep448Has(t *testing.T, code *pytypes.Code, wantOp vm.OpCode, wantArg uint32, checkArg bool) bool {
	t.Helper()
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op != wantOp {
			continue
		}
		if !checkArg || instr.arg == wantArg {
			return true
		}
	}
	return false
}

// pep448Count counts instructions with opcode op in code.
func pep448Count(t *testing.T, code *pytypes.Code, wantOp vm.OpCode) int {
	t.Helper()
	n := 0
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op == wantOp {
			n++
		}
	}
	return n
}

// pep448ArgFor returns the argument of the first opcode op in code.
func pep448ArgFor(t *testing.T, code *pytypes.Code, wantOp vm.OpCode) (uint32, bool) {
	t.Helper()
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op == wantOp {
			return instr.arg, true
		}
	}
	return 0, false
}

// TestPep448SimpleCallUnchanged checks that calls without unpacking keep
// CALL_FUNCTION (no CALL_KW/CALL_FUNCTION_EX).
func TestPep448SimpleCallUnchanged(t *testing.T) {
	code := compileImportCode(t, "f(1, 2)")
	if !pep448Has(t, code, vm.CALL_FUNCTION, 2, true) {
		t.Error("f(1, 2) does not emit CALL_FUNCTION 2")
	}
	if pep448Count(t, code, vm.CALL_FUNCTION_EX) != 0 || pep448Count(t, code, vm.CALL_KW) != 0 {
		t.Error("f(1, 2) emitted an unpacking call opcode")
	}
}

// TestPep448KeywordCallUsesCallKW checks that keyword calls without
// unpacking emit CALL_KW with the total value count and names tuple.
func TestPep448KeywordCallUsesCallKW(t *testing.T) {
	tests := []struct {
		src     string
		wantArg uint32
	}{
		{"f(a=1)", 1},
		{"f(1, a=2)", 2},
		{"f(1, a=2, b=3)", 3},
	}
	for _, test := range tests {
		code := compileImportCode(t, test.src)
		arg, ok := pep448ArgFor(t, code, vm.CALL_KW)
		if !ok {
			t.Errorf("%s did not emit CALL_KW", test.src)
			continue
		}
		if arg != test.wantArg {
			t.Errorf("%s CALL_KW arg = %d, want %d", test.src, arg, test.wantArg)
		}
		if pep448Count(t, code, vm.CALL_FUNCTION) != 0 || pep448Count(t, code, vm.CALL_FUNCTION_EX) != 0 {
			t.Errorf("%s emitted an old call opcode alongside CALL_KW", test.src)
		}
	}
}

// TestPep448UnpackCallUsesCallFunctionEX checks that any * or ** call emits
// CALL_FUNCTION_EX with LIST_EXTEND/LIST_TO_TUPLE and DICT_MERGE as needed.
func TestPep448UnpackCallUsesCallFunctionEX(t *testing.T) {
	tests := []struct {
		src        string
		wantExtend int
		wantMerge  int
		wantTuple  bool
	}{
		{"f(*a)", 1, 0, true},
		{"f(*a, *b)", 2, 0, true},
		{"f(**d)", 0, 1, false},
		{"f(*a, **d)", 1, 1, true},
		{"f(*a, *b, x=1, **c, **d)", 2, 3, true},
		{"f(1, *a, 2)", 1, 0, true},
	}
	for _, test := range tests {
		code := compileImportCode(t, test.src)
		if pep448Count(t, code, vm.CALL_FUNCTION_EX) != 1 {
			t.Errorf("%s CALL_FUNCTION_EX count = %d, want 1", test.src, pep448Count(t, code, vm.CALL_FUNCTION_EX))
		}
		if got := pep448Count(t, code, vm.LIST_EXTEND); got != test.wantExtend {
			t.Errorf("%s LIST_EXTEND count = %d, want %d", test.src, got, test.wantExtend)
		}
		if got := pep448Count(t, code, vm.DICT_MERGE); got != test.wantMerge {
			t.Errorf("%s DICT_MERGE count = %d, want %d", test.src, got, test.wantMerge)
		}
		if got := pep448Count(t, code, vm.LIST_TO_TUPLE); (got > 0) != test.wantTuple {
			t.Errorf("%s LIST_TO_TUPLE count = %d, want presence %v", test.src, got, test.wantTuple)
		}
		for _, old := range []vm.OpCode{vm.CALL_FUNCTION, vm.CALL_FUNCTION_VAR, vm.CALL_FUNCTION_KW, vm.CALL_FUNCTION_VAR_KW} {
			if pep448Count(t, code, old) != 0 {
				t.Errorf("%s emitted old call opcode %v", test.src, old)
			}
		}
	}
}

// TestPep448DisplayEmission checks list, tuple, set and dict display
// opcodes, including the unchanged simple BUILD_* forms.
func TestPep448DisplayEmission(t *testing.T) {
	simpleList := compileImportCode(t, "[1, 2]")
	if pep448Count(t, simpleList, vm.BUILD_LIST) != 1 || pep448Count(t, simpleList, vm.LIST_EXTEND) != 0 {
		t.Error("[1, 2] did not keep the single BUILD_LIST form")
	}
	starList := compileImportCode(t, "[*a, 1, *b]")
	if got := pep448Count(t, starList, vm.LIST_EXTEND); got != 2 {
		t.Errorf("[*a, 1, *b] LIST_EXTEND count = %d, want 2", got)
	}
	if pep448Count(t, starList, vm.LIST_APPEND) == 0 {
		t.Error("[*a, 1, *b] did not emit LIST_APPEND for the plain element")
	}

	simpleTuple := compileImportCode(t, "(1, 2)")
	if pep448Count(t, simpleTuple, vm.BUILD_TUPLE) != 1 || pep448Count(t, simpleTuple, vm.LIST_TO_TUPLE) != 0 {
		t.Error("(1, 2) did not keep BUILD_TUPLE")
	}
	starTuple := compileImportCode(t, "(*a, *b)")
	if pep448Has(t, starTuple, vm.LIST_TO_TUPLE, 0, false) == false {
		t.Error("(*a, *b) did not emit LIST_TO_TUPLE")
	}
	if got := pep448Count(t, starTuple, vm.LIST_EXTEND); got != 2 {
		t.Errorf("(*a, *b) LIST_EXTEND count = %d, want 2", got)
	}

	simpleSet := compileImportCode(t, "{1, 2}")
	if pep448Count(t, simpleSet, vm.BUILD_SET) != 1 || pep448Count(t, simpleSet, vm.SET_UPDATE) != 0 {
		t.Error("{1, 2} did not keep BUILD_SET")
	}
	starSet := compileImportCode(t, "{*a, *b}")
	if got := pep448Count(t, starSet, vm.SET_UPDATE); got != 2 {
		t.Errorf("{*a, *b} SET_UPDATE count = %d, want 2", got)
	}

	simpleDict := compileImportCode(t, "{'a': 1, 'b': 2}")
	if pep448Count(t, simpleDict, vm.BUILD_MAP) != 1 || pep448Count(t, simpleDict, vm.DICT_UPDATE) != 0 {
		t.Error("simple dict display did not keep BUILD_MAP/STORE_MAP")
	}
	unpackDict := compileImportCode(t, "{**a, 'b': 2, **c}")
	if got := pep448Count(t, unpackDict, vm.DICT_UPDATE); got != 2 {
		t.Errorf("{**a, 'b': 2, **c} DICT_UPDATE count = %d, want 2", got)
	}
	if pep448Count(t, unpackDict, vm.DICT_MERGE) != 0 {
		t.Error("dict display emitted DICT_MERGE; displays use DICT_UPDATE")
	}
}

// TestPep448AssignmentAndSubscriptEmission checks that a starred assignment
// target still uses UNPACK_EX and a starred subscript builds a tuple with
// LIST_EXTEND/LIST_TO_TUPLE.
func TestPep448AssignmentAndSubscriptEmission(t *testing.T) {
	assign := compileImportCode(t, "[*a, b] = x")
	if arg, ok := pep448ArgFor(t, assign, vm.UNPACK_EX); !ok || arg != 0x100 {
		t.Errorf("[*a, b] = x UNPACK_EX arg = %d (present %v), want 256", arg, ok)
	}
	if pep448Count(t, assign, vm.LIST_EXTEND) != 0 {
		t.Error("assignment target emitted LIST_EXTEND")
	}

	starSub := compileImportCode(t, "x[*a, *b]")
	if got := pep448Count(t, starSub, vm.LIST_EXTEND); got != 2 {
		t.Errorf("x[*a, *b] LIST_EXTEND count = %d, want 2", got)
	}
	if !pep448Has(t, starSub, vm.LIST_TO_TUPLE, 0, false) {
		t.Error("x[*a, *b] did not emit LIST_TO_TUPLE")
	}
	if !pep448Has(t, starSub, vm.BINARY_SUBSCR, 0, false) {
		t.Error("x[*a, *b] did not emit BINARY_SUBSCR")
	}

	mixedSub := compileImportCode(t, "x[a:b, *c]")
	if pep448Count(t, mixedSub, vm.LIST_EXTEND) != 1 {
		t.Errorf("x[a:b, *c] LIST_EXTEND count = %d, want 1", pep448Count(t, mixedSub, vm.LIST_EXTEND))
	}
	if pep448Count(t, mixedSub, vm.BUILD_SLICE) == 0 {
		t.Error("x[a:b, *c] did not build its slice dimension")
	}
	if !pep448Has(t, mixedSub, vm.LIST_TO_TUPLE, 0, false) {
		t.Error("x[a:b, *c] did not emit LIST_TO_TUPLE")
	}
}

// TestPep448DuplicateKeywordCompileError checks the existing compile-time
// duplicate keyword error is still raised for repeated named keywords.
func TestPep448DuplicateKeywordCompileError(t *testing.T) {
	_, err := Compile("f(a=1, a=2)", "<string>", pytypes.EvalMode, 0, true)
	if err == nil {
		t.Fatal("f(a=1, a=2) compiled, want SyntaxError")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Fatalf("error = %T %v, want SyntaxError", err, err)
	}
}
