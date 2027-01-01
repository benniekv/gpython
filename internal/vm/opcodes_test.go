// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 17: the opcode name table, the 3.15 opcode definitions,
// their HAS_ARG rule, their stub dispatch handlers and the phase 14
// IMPORT_NAME argument helpers.

package vm

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// opcodeName is one entry of the canonical opcode list. The list exists so
// the name-table test can check the stringer output against an independent
// enumeration of the defined opcodes rather than against itself.
type opcodeName struct {
	op   OpCode
	name string
}

// definedOpcodes lists every distinct opcode value in internal/vm/opcodes.go. Value 90
// has two constants, HAVE_ARGUMENT and STORE_NAME; the stringer-generated
// table labels the value HAVE_ARGUMENT because that constant is declared
// first, so that is the expected name here. STORE_NAME still dispatches
// through jumpTable[STORE_NAME] and is the real instruction at that number.
var definedOpcodes = []opcodeName{
	{POP_TOP, "POP_TOP"},
	{ROT_TWO, "ROT_TWO"},
	{ROT_THREE, "ROT_THREE"},
	{DUP_TOP, "DUP_TOP"},
	{DUP_TOP_TWO, "DUP_TOP_TWO"},
	{NOP, "NOP"},
	{UNARY_POSITIVE, "UNARY_POSITIVE"},
	{UNARY_NEGATIVE, "UNARY_NEGATIVE"},
	{UNARY_NOT, "UNARY_NOT"},
	{UNARY_INVERT, "UNARY_INVERT"},
	{BINARY_POWER, "BINARY_POWER"},
	{BINARY_MULTIPLY, "BINARY_MULTIPLY"},
	{BINARY_MODULO, "BINARY_MODULO"},
	{BINARY_ADD, "BINARY_ADD"},
	{BINARY_SUBTRACT, "BINARY_SUBTRACT"},
	{BINARY_SUBSCR, "BINARY_SUBSCR"},
	{BINARY_FLOOR_DIVIDE, "BINARY_FLOOR_DIVIDE"},
	{BINARY_TRUE_DIVIDE, "BINARY_TRUE_DIVIDE"},
	{INPLACE_FLOOR_DIVIDE, "INPLACE_FLOOR_DIVIDE"},
	{INPLACE_TRUE_DIVIDE, "INPLACE_TRUE_DIVIDE"},
	{STORE_MAP, "STORE_MAP"},
	{INPLACE_ADD, "INPLACE_ADD"},
	{INPLACE_SUBTRACT, "INPLACE_SUBTRACT"},
	{INPLACE_MULTIPLY, "INPLACE_MULTIPLY"},
	{INPLACE_MODULO, "INPLACE_MODULO"},
	{STORE_SUBSCR, "STORE_SUBSCR"},
	{DELETE_SUBSCR, "DELETE_SUBSCR"},
	{BINARY_LSHIFT, "BINARY_LSHIFT"},
	{BINARY_RSHIFT, "BINARY_RSHIFT"},
	{BINARY_AND, "BINARY_AND"},
	{BINARY_XOR, "BINARY_XOR"},
	{BINARY_OR, "BINARY_OR"},
	{INPLACE_POWER, "INPLACE_POWER"},
	{GET_ITER, "GET_ITER"},
	{STORE_LOCALS, "STORE_LOCALS"},
	{PRINT_EXPR, "PRINT_EXPR"},
	{LOAD_BUILD_CLASS, "LOAD_BUILD_CLASS"},
	{YIELD_FROM, "YIELD_FROM"},
	{INPLACE_LSHIFT, "INPLACE_LSHIFT"},
	{INPLACE_RSHIFT, "INPLACE_RSHIFT"},
	{INPLACE_AND, "INPLACE_AND"},
	{INPLACE_XOR, "INPLACE_XOR"},
	{INPLACE_OR, "INPLACE_OR"},
	{BREAK_LOOP, "BREAK_LOOP"},
	{WITH_CLEANUP, "WITH_CLEANUP"},
	{RETURN_VALUE, "RETURN_VALUE"},
	{IMPORT_STAR, "IMPORT_STAR"},
	{YIELD_VALUE, "YIELD_VALUE"},
	{POP_BLOCK, "POP_BLOCK"},
	{END_FINALLY, "END_FINALLY"},
	{POP_EXCEPT, "POP_EXCEPT"},
	{HAVE_ARGUMENT, "HAVE_ARGUMENT"},
	{DELETE_NAME, "DELETE_NAME"},
	{UNPACK_SEQUENCE, "UNPACK_SEQUENCE"},
	{FOR_ITER, "FOR_ITER"},
	{UNPACK_EX, "UNPACK_EX"},
	{STORE_ATTR, "STORE_ATTR"},
	{DELETE_ATTR, "DELETE_ATTR"},
	{STORE_GLOBAL, "STORE_GLOBAL"},
	{DELETE_GLOBAL, "DELETE_GLOBAL"},
	{LOAD_CONST, "LOAD_CONST"},
	{LOAD_NAME, "LOAD_NAME"},
	{BUILD_TUPLE, "BUILD_TUPLE"},
	{BUILD_LIST, "BUILD_LIST"},
	{BUILD_SET, "BUILD_SET"},
	{BUILD_MAP, "BUILD_MAP"},
	{LOAD_ATTR, "LOAD_ATTR"},
	{COMPARE_OP, "COMPARE_OP"},
	{IMPORT_NAME, "IMPORT_NAME"},
	{IMPORT_FROM, "IMPORT_FROM"},
	{JUMP_FORWARD, "JUMP_FORWARD"},
	{JUMP_IF_FALSE_OR_POP, "JUMP_IF_FALSE_OR_POP"},
	{JUMP_IF_TRUE_OR_POP, "JUMP_IF_TRUE_OR_POP"},
	{JUMP_ABSOLUTE, "JUMP_ABSOLUTE"},
	{POP_JUMP_IF_FALSE, "POP_JUMP_IF_FALSE"},
	{POP_JUMP_IF_TRUE, "POP_JUMP_IF_TRUE"},
	{LOAD_GLOBAL, "LOAD_GLOBAL"},
	{CONTINUE_LOOP, "CONTINUE_LOOP"},
	{SETUP_LOOP, "SETUP_LOOP"},
	{SETUP_EXCEPT, "SETUP_EXCEPT"},
	{SETUP_FINALLY, "SETUP_FINALLY"},
	{LOAD_FAST, "LOAD_FAST"},
	{STORE_FAST, "STORE_FAST"},
	{DELETE_FAST, "DELETE_FAST"},
	{RAISE_VARARGS, "RAISE_VARARGS"},
	{CALL_FUNCTION, "CALL_FUNCTION"},
	{MAKE_FUNCTION, "MAKE_FUNCTION"},
	{BUILD_SLICE, "BUILD_SLICE"},
	{MAKE_CLOSURE, "MAKE_CLOSURE"},
	{LOAD_CLOSURE, "LOAD_CLOSURE"},
	{LOAD_DEREF, "LOAD_DEREF"},
	{STORE_DEREF, "STORE_DEREF"},
	{DELETE_DEREF, "DELETE_DEREF"},
	{CALL_FUNCTION_VAR, "CALL_FUNCTION_VAR"},
	{CALL_FUNCTION_KW, "CALL_FUNCTION_KW"},
	{CALL_FUNCTION_VAR_KW, "CALL_FUNCTION_VAR_KW"},
	{SETUP_WITH, "SETUP_WITH"},
	{EXTENDED_ARG, "EXTENDED_ARG"},
	{LIST_APPEND, "LIST_APPEND"},
	{SET_ADD, "SET_ADD"},
	{MAP_ADD, "MAP_ADD"},
	{LOAD_CLASSDEREF, "LOAD_CLASSDEREF"},
	{CALL_FUNCTION_EX, "CALL_FUNCTION_EX"},
	{CALL_KW, "CALL_KW"},
	{LIST_EXTEND, "LIST_EXTEND"},
	{DICT_MERGE, "DICT_MERGE"},
	{DICT_UPDATE, "DICT_UPDATE"},
	{SET_UPDATE, "SET_UPDATE"},
	{LIST_TO_TUPLE, "LIST_TO_TUPLE"},
	{CONTAINS_OP, "CONTAINS_OP"},
	{IS_OP, "IS_OP"},
	{FORMAT_SIMPLE, "FORMAT_SIMPLE"},
	{FORMAT_WITH_SPEC, "FORMAT_WITH_SPEC"},
	{BUILD_STRING, "BUILD_STRING"},
	{MAKE_CELL, "MAKE_CELL"},
	{COPY_FREE_VARS, "COPY_FREE_VARS"},
	{LOAD_FAST_AND_CLEAR, "LOAD_FAST_AND_CLEAR"},
	{END_FOR, "END_FOR"},
	{CHECK_EG_MATCH, "CHECK_EG_MATCH"},
	{CHECK_EXC_MATCH, "CHECK_EXC_MATCH"},
	{PUSH_EXC_INFO, "PUSH_EXC_INFO"},
	{CLEANUP_THROW, "CLEANUP_THROW"},
	{RERAISE, "RERAISE"},
	{WITH_EXCEPT_START, "WITH_EXCEPT_START"},
	{COPY, "COPY"},
	{SWAP, "SWAP"},
	{RESUME, "RESUME"},
	{SET_FUNCTION_ATTRIBUTE, "SET_FUNCTION_ATTRIBUTE"},
	{CONVERT_VALUE, "CONVERT_VALUE"},
	// Phase 24 additions (mechanical opcode-list entries for the three
	// opcodes appended above the phase 17 block).
	{PREP_RERAISE_STAR, "PREP_RERAISE_STAR"},
	{POP_JUMP_IF_NONE, "POP_JUMP_IF_NONE"},
	{POP_JUMP_IF_NOT_NONE, "POP_JUMP_IF_NOT_NONE"},
	// Phase 25 additions (mechanical opcode-list entries for the five
	// pattern-matching opcodes appended above the phase 24 block).
	{MATCH_MAPPING, "MATCH_MAPPING"},
	{MATCH_SEQUENCE, "MATCH_SEQUENCE"},
	{MATCH_KEYS, "MATCH_KEYS"},
	{MATCH_CLASS, "MATCH_CLASS"},
	{GET_LEN, "GET_LEN"},
	// Phase 26 additions (mechanical opcode-list entries for the async/await
	// opcodes appended above the phase 25 block).
	{GET_AWAITABLE, "GET_AWAITABLE"},
	{GET_AITER, "GET_AITER"},
	{GET_ANEXT, "GET_ANEXT"},
	{END_ASYNC_FOR, "END_ASYNC_FOR"},
	{BEFORE_ASYNC_WITH, "BEFORE_ASYNC_WITH"},
	{SETUP_ASYNC_WITH, "SETUP_ASYNC_WITH"},
	{SEND, "SEND"},
	{END_SEND, "END_SEND"},
	{ASYNC_GEN_WRAP, "ASYNC_GEN_WRAP"},
	{ASYNC_WITH_CLEANUP, "ASYNC_WITH_CLEANUP"},
	{ASYNC_WITH_CLEANUP_FINISH, "ASYNC_WITH_CLEANUP_FINISH"},
	// Phase 28 additions (mechanical opcode-list entries for the PEP 695
	// type parameter and type statement opcodes appended above the phase 26
	// block).
	{LOAD_LOCALS, "LOAD_LOCALS"},
	{LOAD_FROM_DICT_OR_GLOBALS, "LOAD_FROM_DICT_OR_GLOBALS"},
	{BUILD_TYPE_PARAM, "BUILD_TYPE_PARAM"},
	{MAKE_TYPE_ALIAS, "MAKE_TYPE_ALIAS"},
	{SET_FUNCTION_TYPE_PARAMS, "SET_FUNCTION_TYPE_PARAMS"},
	{UNPACKED_ALIAS, "UNPACKED_ALIAS"},
	// Phase 31 additions (mechanical opcode-list entries for the PEP 750
	// t-string opcodes appended above the phase 28 block).
	{BUILD_INTERPOLATION, "BUILD_INTERPOLATION"},
	{BUILD_TEMPLATE, "BUILD_TEMPLATE"},
	// Phase 55 additions: the matrix-multiply operator.
	{BINARY_MATRIX_MULTIPLY, "BINARY_MATRIX_MULTIPLY"},
	{INPLACE_MATRIX_MULTIPLY, "INPLACE_MATRIX_MULTIPLY"},
}

// TestOpcodeNameTable checks that every defined opcode has a distinct name,
// that the stringer map has one entry per distinct opcode value, and that
// the phase 17 opcodes occupy the documented 149..174 block.
func TestOpcodeNameTable(t *testing.T) {
	if got, want := len(_OpCode_map), len(definedOpcodes); got != want {
		t.Errorf("len(_OpCode_map) = %d, want %d defined opcodes", got, want)
	}
	seen := make(map[OpCode]string, len(definedOpcodes))
	seenValue := make(map[byte]string, len(definedOpcodes))
	for _, entry := range definedOpcodes {
		if prev, ok := seen[entry.op]; ok {
			t.Errorf("opcode value %d defined twice: %s and %s", entry.op, prev, entry.name)
		}
		seen[entry.op] = entry.name
		if prev, ok := seenValue[byte(entry.op)]; ok {
			t.Errorf("opcode byte %d reused by %s and %s", entry.op, prev, entry.name)
		}
		seenValue[byte(entry.op)] = entry.name
		if got, ok := _OpCode_map[entry.op]; !ok {
			t.Errorf("opcode %s (%d) has no stringer name entry", entry.name, entry.op)
		} else if got != entry.name {
			t.Errorf("opcode %s (%d) stringer name = %q", entry.name, entry.op, got)
		}
		if got := entry.op.String(); got != entry.name {
			t.Errorf("OpCode(%d).String() = %q, want %q", entry.op, got, entry.name)
		}
	}
	if len(seen) != len(definedOpcodes) {
		t.Errorf("definedOpcodes has %d entries but %d distinct values", len(definedOpcodes), len(seen))
	}
	if got, want := len(seenValue), len(_OpCode_map); got != want {
		t.Errorf("distinct opcode bytes = %d, stringer map entries = %d", got, want)
	}

	// The phase 17 block must stay contiguous and above the 3.4 range.
	if CALL_FUNCTION_EX != 149 || SET_FUNCTION_ATTRIBUTE != 174 {
		t.Errorf("phase 17 opcode block = %d..%d, want 149..174", CALL_FUNCTION_EX, SET_FUNCTION_ATTRIBUTE)
	}
	if CALL_FUNCTION_EX <= LOAD_CLASSDEREF {
		t.Errorf("CALL_FUNCTION_EX %d does not follow LOAD_CLASSDEREF %d", CALL_FUNCTION_EX, LOAD_CLASSDEREF)
	}
	if int(SET_FUNCTION_ATTRIBUTE)-int(CALL_FUNCTION_EX)+1 != 26 {
		t.Errorf("phase 17 block width = %d, want 26", int(SET_FUNCTION_ATTRIBUTE)-int(CALL_FUNCTION_EX)+1)
	}
	if _, ok := _OpCode_map[CALL_FUNCTION_EX]; !ok {
		t.Errorf("stringer map missing first phase 17 opcode")
	}
	if _, ok := _OpCode_map[SET_FUNCTION_ATTRIBUTE]; !ok {
		t.Errorf("stringer map missing last phase 17 opcode")
	}
}

// TestOpcodeHasArg checks the HAS_ARG rule: existing opcodes keep the
// HAVE_ARGUMENT threshold, and the phase 17 additions follow CPython 3.15's
// instruction metadata.
func TestOpcodeHasArg(t *testing.T) {
	arglessNew := map[OpCode]bool{
		CALL_FUNCTION_EX:  true,
		LIST_TO_TUPLE:     true,
		FORMAT_SIMPLE:     true,
		FORMAT_WITH_SPEC:  true,
		END_FOR:           true,
		CHECK_EG_MATCH:    true,
		CHECK_EXC_MATCH:   true,
		PUSH_EXC_INFO:     true,
		CLEANUP_THROW:     true,
		WITH_EXCEPT_START: true,
		PREP_RERAISE_STAR: true,
		// Phase 25 pattern-matching opcodes with no CPython 3.15 argument.
		MATCH_MAPPING:  true,
		MATCH_SEQUENCE: true,
		MATCH_KEYS:     true,
		GET_LEN:        true,
		// Phase 26 async/await opcodes with no argument.
		GET_AITER:                 true,
		GET_ANEXT:                 true,
		END_ASYNC_FOR:             true,
		BEFORE_ASYNC_WITH:         true,
		END_SEND:                  true,
		ASYNC_GEN_WRAP:            true,
		ASYNC_WITH_CLEANUP:        true,
		ASYNC_WITH_CLEANUP_FINISH: true,
		// Phase 28 PEP 695 opcodes with no argument.
		LOAD_LOCALS:              true,
		MAKE_TYPE_ALIAS:          true,
		SET_FUNCTION_TYPE_PARAMS: true,
		UNPACKED_ALIAS:           true,
		// Phase 31 PEP 750 opcodes with no argument.
		BUILD_TEMPLATE: true,
		// Phase 55 matrix-multiply opcodes, expanded BINARY_/INPLACE_ family.
		BINARY_MATRIX_MULTIPLY:  true,
		INPLACE_MATRIX_MULTIPLY: true,
	}
	if len(arglessNew) != 30 {
		t.Fatalf("test table has %d argless new opcodes, want 30", len(arglessNew))
	}
	for _, entry := range definedOpcodes {
		want := entry.op >= HAVE_ARGUMENT
		if entry.op >= CALL_FUNCTION_EX {
			want = !arglessNew[entry.op]
		}
		if got := entry.op.HAS_ARG(); got != want {
			t.Errorf("opcode %s (%d).HAS_ARG() = %v, want %v", entry.name, entry.op, got, want)
		}
	}
}

// TestOpcodeDispatchCoverage checks every defined opcode has a dedicated
// jump-table entry (not the do_ILLEGAL fallback) and every unused byte still
// dispatches to do_ILLEGAL with the documented error.
func TestOpcodeDispatchCoverage(t *testing.T) {
	illegalPtr := reflect.ValueOf(do_ILLEGAL).Pointer()
	for _, entry := range definedOpcodes {
		handler := jumpTable[entry.op]
		if handler == nil {
			t.Errorf("opcode %s (%d) has a nil jump-table entry", entry.name, entry.op)
			continue
		}
		if reflect.ValueOf(handler).Pointer() == illegalPtr {
			t.Errorf("opcode %s (%d) falls through to do_ILLEGAL", entry.name, entry.op)
		}
	}
	defined := make(map[OpCode]bool, len(definedOpcodes))
	for _, entry := range definedOpcodes {
		defined[entry.op] = true
	}
	unusedChecked := 0
	for i := 0; i < 256; i++ {
		op := OpCode(i)
		if defined[op] {
			continue
		}
		unusedChecked++
		if got := op.String(); got != "OpCode("+strconv.Itoa(i)+")" {
			t.Errorf("unused OpCode(%d).String() = %q, want OpCode(%d)", i, got, i)
		}
		if got := reflect.ValueOf(jumpTable[op]).Pointer(); got != illegalPtr {
			t.Errorf("unused opcode %d does not map to do_ILLEGAL", i)
		}
		err := jumpTable[op](&Vm{}, 0)
		text, ok := systemErrorText(err)
		if !ok {
			t.Errorf("unused opcode %d error = %T, want *pytypes.Exception SystemError", i, err)
		} else if text != "Illegal opcode" {
			t.Errorf("unused opcode %d error text = %q, want %q", i, text, "Illegal opcode")
		}
	}
	if unusedChecked == 0 {
		t.Error("no unused opcode bytes were checked")
	}
}

// TestNewOpcodeStubs checks each phase 17 opcode's dispatch stub returns the
// documented SystemError naming the opcode and its implementing phase.
func TestNewOpcodeStubs(t *testing.T) {
	stubs := []struct {
		op    OpCode
		name  string
		phase int
	}{
		{CONTAINS_OP, "CONTAINS_OP", 0},
		{IS_OP, "IS_OP", 0},
		{MAKE_CELL, "MAKE_CELL", 22},
		{COPY_FREE_VARS, "COPY_FREE_VARS", 23},
		{LOAD_FAST_AND_CLEAR, "LOAD_FAST_AND_CLEAR", 23},
		{END_FOR, "END_FOR", 23},
		{CHECK_EG_MATCH, "CHECK_EG_MATCH", 24},
		{CHECK_EXC_MATCH, "CHECK_EXC_MATCH", 24},
		{PUSH_EXC_INFO, "PUSH_EXC_INFO", 24},
		{CLEANUP_THROW, "CLEANUP_THROW", 24},
		{RERAISE, "RERAISE", 24},
		{WITH_EXCEPT_START, "WITH_EXCEPT_START", 24},
		{COPY, "COPY", 24},
		{SWAP, "SWAP", 24},
		{RESUME, "RESUME", 24},
		{SET_FUNCTION_ATTRIBUTE, "SET_FUNCTION_ATTRIBUTE", 30},
	}
	if len(stubs) != 16 {
		t.Fatalf("stub table has %d entries, want 16", len(stubs))
	}
	for _, test := range stubs {
		if test.op.String() != test.name {
			t.Errorf("OpCode(%d).String() = %q, want %q", test.op, test.op.String(), test.name)
		}
		err := jumpTable[test.op](&Vm{}, 0)
		text, ok := systemErrorText(err)
		if !ok {
			t.Errorf("%s stub error = %T, want *pytypes.Exception SystemError", test.name, err)
			continue
		}
		var want string
		if test.phase == 0 {
			want = "opcode " + test.name +
				" is not implemented yet (no implementing phase scheduled)"
		} else {
			want = "opcode " + test.name +
				" is not implemented yet (planned for phase " + strconv.Itoa(test.phase) + ")"
		}
		if text != want {
			t.Errorf("%s stub error text = %q, want %q", test.name, text, want)
		}
	}
}

// TestImportModeHelpersRoundTrip checks the phase 14 ImportNameArg packing
// and ImportNameIndex/ImportNameMode extraction still round-trip for every
// mode, including the reserved encoding.
func TestImportModeHelpersRoundTrip(t *testing.T) {
	modes := []uint32{
		ImportModeEager,
		ImportModeLazy,
		ImportModeForcedEager,
		ImportModeReserved,
	}
	for _, index := range []uint32{0, 1, 2, 3, 17, 255} {
		for _, mode := range modes {
			arg := ImportNameArg(index, mode)
			if got := uint32(ImportNameIndex(int32(arg))); got != index {
				t.Errorf("ImportNameArg(%d, %d)=%d: ImportNameIndex = %d", index, mode, arg, got)
			}
			if got := ImportNameMode(int32(arg)); got != mode {
				t.Errorf("ImportNameArg(%d, %d)=%d: ImportNameMode = %d", index, mode, arg, got)
			}
			if got := arg & 0x03; got != mode {
				t.Errorf("ImportNameArg(%d, %d)=%d low bits = %d", index, mode, arg, got)
			}
		}
	}
	if got := ImportNameArg(3, 7); got != (3<<2)|3 {
		t.Errorf("ImportNameArg masks mode 7 to 3: got %d", got)
	}
}

// TestOpcodeProbe prints the full opcode name table and verifies that every
// named opcode has a dedicated jump-table entry and that every unused byte
// still returns the documented illegal-opcode error. Run with -v to see the
// table; it is the probe described by phase 17's exit criterion.
func TestOpcodeProbe(t *testing.T) {
	t.Logf("defined opcodes: %d (stringer map entries: %d)", len(definedOpcodes), len(_OpCode_map))
	illegal := reflect.ValueOf(do_ILLEGAL).Pointer()
	dedicated := 0
	for i := 0; i < 256; i++ {
		op := OpCode(i)
		name, ok := _OpCode_map[op]
		if !ok {
			continue
		}
		handler := jumpTable[op]
		status := "ILLEGAL"
		if handler != nil && reflect.ValueOf(handler).Pointer() != illegal {
			status = "dedicated"
			dedicated++
		}
		t.Logf("%3d %-24s %s", op, name, status)
	}
	if dedicated != len(definedOpcodes) {
		t.Errorf("dedicated handlers = %d, want %d", dedicated, len(definedOpcodes))
	}
	unused := 0
	for i := 0; i < 256; i++ {
		op := OpCode(i)
		if _, ok := _OpCode_map[op]; ok {
			continue
		}
		unused++
		err := jumpTable[op](&Vm{}, 0)
		text, ok := systemErrorText(err)
		if !ok || text != "Illegal opcode" {
			t.Errorf("unused opcode %d: error = %v (text %q, ok %v)", i, err, text, ok)
		}
	}
	t.Logf("unused opcode bytes: %d, all return SystemError(Illegal opcode)", unused)
}

// systemErrorText extracts the str() text of err when it is a Python
// SystemError exception, reporting whether the type matched.
func systemErrorText(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		return "", false
	}
	if exc.Base != pytypes.SystemError {
		return "", false
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		return "", false
	}
	return text, true
}
