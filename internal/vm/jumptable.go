// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Build the jump table

package vm

// Globals
var (
	jumpTable [256]func(*Vm, int32) error
)

// Initialise jump table
func init() {
	for i := range jumpTable {
		jumpTable[i] = do_ILLEGAL
	}
	jumpTable[POP_TOP] = do_POP_TOP
	jumpTable[ROT_TWO] = do_ROT_TWO
	jumpTable[ROT_THREE] = do_ROT_THREE
	jumpTable[DUP_TOP] = do_DUP_TOP
	jumpTable[DUP_TOP_TWO] = do_DUP_TOP_TWO
	jumpTable[NOP] = do_NOP

	jumpTable[UNARY_POSITIVE] = do_UNARY_POSITIVE
	jumpTable[UNARY_NEGATIVE] = do_UNARY_NEGATIVE
	jumpTable[UNARY_NOT] = do_UNARY_NOT

	jumpTable[UNARY_INVERT] = do_UNARY_INVERT

	jumpTable[BINARY_POWER] = do_BINARY_POWER

	jumpTable[BINARY_MULTIPLY] = do_BINARY_MULTIPLY
	jumpTable[BINARY_MATRIX_MULTIPLY] = do_BINARY_MATRIX_MULTIPLY

	jumpTable[BINARY_MODULO] = do_BINARY_MODULO
	jumpTable[BINARY_ADD] = do_BINARY_ADD
	jumpTable[BINARY_SUBTRACT] = do_BINARY_SUBTRACT
	jumpTable[BINARY_SUBSCR] = do_BINARY_SUBSCR
	jumpTable[BINARY_FLOOR_DIVIDE] = do_BINARY_FLOOR_DIVIDE
	jumpTable[BINARY_TRUE_DIVIDE] = do_BINARY_TRUE_DIVIDE
	jumpTable[INPLACE_FLOOR_DIVIDE] = do_INPLACE_FLOOR_DIVIDE
	jumpTable[INPLACE_TRUE_DIVIDE] = do_INPLACE_TRUE_DIVIDE

	jumpTable[STORE_MAP] = do_STORE_MAP
	jumpTable[INPLACE_ADD] = do_INPLACE_ADD
	jumpTable[INPLACE_SUBTRACT] = do_INPLACE_SUBTRACT
	jumpTable[INPLACE_MULTIPLY] = do_INPLACE_MULTIPLY
	jumpTable[INPLACE_MATRIX_MULTIPLY] = do_INPLACE_MATRIX_MULTIPLY

	jumpTable[INPLACE_MODULO] = do_INPLACE_MODULO
	jumpTable[STORE_SUBSCR] = do_STORE_SUBSCR
	jumpTable[DELETE_SUBSCR] = do_DELETE_SUBSCR

	jumpTable[BINARY_LSHIFT] = do_BINARY_LSHIFT
	jumpTable[BINARY_RSHIFT] = do_BINARY_RSHIFT
	jumpTable[BINARY_AND] = do_BINARY_AND
	jumpTable[BINARY_XOR] = do_BINARY_XOR
	jumpTable[BINARY_OR] = do_BINARY_OR
	jumpTable[INPLACE_POWER] = do_INPLACE_POWER
	jumpTable[GET_ITER] = do_GET_ITER
	jumpTable[STORE_LOCALS] = do_STORE_LOCALS
	jumpTable[PRINT_EXPR] = do_PRINT_EXPR
	jumpTable[LOAD_BUILD_CLASS] = do_LOAD_BUILD_CLASS
	jumpTable[YIELD_FROM] = do_YIELD_FROM

	jumpTable[INPLACE_LSHIFT] = do_INPLACE_LSHIFT
	jumpTable[INPLACE_RSHIFT] = do_INPLACE_RSHIFT
	jumpTable[INPLACE_AND] = do_INPLACE_AND
	jumpTable[INPLACE_XOR] = do_INPLACE_XOR
	jumpTable[INPLACE_OR] = do_INPLACE_OR
	jumpTable[BREAK_LOOP] = do_BREAK_LOOP
	jumpTable[WITH_CLEANUP] = do_WITH_CLEANUP

	jumpTable[RETURN_VALUE] = do_RETURN_VALUE
	jumpTable[IMPORT_STAR] = do_IMPORT_STAR

	jumpTable[YIELD_VALUE] = do_YIELD_VALUE
	jumpTable[POP_BLOCK] = do_POP_BLOCK
	jumpTable[END_FINALLY] = do_END_FINALLY
	jumpTable[POP_EXCEPT] = do_POP_EXCEPT

	jumpTable[STORE_NAME] = do_STORE_NAME
	jumpTable[DELETE_NAME] = do_DELETE_NAME
	jumpTable[UNPACK_SEQUENCE] = do_UNPACK_SEQUENCE
	jumpTable[FOR_ITER] = do_FOR_ITER
	jumpTable[UNPACK_EX] = do_UNPACK_EX

	jumpTable[STORE_ATTR] = do_STORE_ATTR
	jumpTable[DELETE_ATTR] = do_DELETE_ATTR
	jumpTable[STORE_GLOBAL] = do_STORE_GLOBAL
	jumpTable[DELETE_GLOBAL] = do_DELETE_GLOBAL

	jumpTable[LOAD_CONST] = do_LOAD_CONST
	jumpTable[LOAD_NAME] = do_LOAD_NAME
	jumpTable[BUILD_TUPLE] = do_BUILD_TUPLE
	jumpTable[BUILD_LIST] = do_BUILD_LIST
	jumpTable[BUILD_SET] = do_BUILD_SET
	jumpTable[BUILD_MAP] = do_BUILD_MAP
	jumpTable[LOAD_ATTR] = do_LOAD_ATTR
	jumpTable[COMPARE_OP] = do_COMPARE_OP
	jumpTable[IMPORT_NAME] = do_IMPORT_NAME
	jumpTable[IMPORT_FROM] = do_IMPORT_FROM

	jumpTable[JUMP_FORWARD] = do_JUMP_FORWARD
	jumpTable[JUMP_IF_FALSE_OR_POP] = do_JUMP_IF_FALSE_OR_POP
	jumpTable[JUMP_IF_TRUE_OR_POP] = do_JUMP_IF_TRUE_OR_POP
	jumpTable[JUMP_ABSOLUTE] = do_JUMP_ABSOLUTE
	jumpTable[POP_JUMP_IF_FALSE] = do_POP_JUMP_IF_FALSE
	jumpTable[POP_JUMP_IF_TRUE] = do_POP_JUMP_IF_TRUE

	jumpTable[LOAD_GLOBAL] = do_LOAD_GLOBAL

	jumpTable[CONTINUE_LOOP] = do_CONTINUE_LOOP
	jumpTable[SETUP_LOOP] = do_SETUP_LOOP
	jumpTable[SETUP_EXCEPT] = do_SETUP_EXCEPT
	jumpTable[SETUP_FINALLY] = do_SETUP_FINALLY

	jumpTable[LOAD_FAST] = do_LOAD_FAST
	jumpTable[STORE_FAST] = do_STORE_FAST
	jumpTable[DELETE_FAST] = do_DELETE_FAST

	jumpTable[RAISE_VARARGS] = do_RAISE_VARARGS
	jumpTable[CALL_FUNCTION] = do_CALL_FUNCTION
	jumpTable[MAKE_FUNCTION] = do_MAKE_FUNCTION
	jumpTable[BUILD_SLICE] = do_BUILD_SLICE

	jumpTable[MAKE_CLOSURE] = do_MAKE_CLOSURE
	jumpTable[LOAD_CLOSURE] = do_LOAD_CLOSURE
	jumpTable[LOAD_DEREF] = do_LOAD_DEREF
	jumpTable[STORE_DEREF] = do_STORE_DEREF
	jumpTable[DELETE_DEREF] = do_DELETE_DEREF

	jumpTable[CALL_FUNCTION_VAR] = do_CALL_FUNCTION_VAR
	jumpTable[CALL_FUNCTION_KW] = do_CALL_FUNCTION_KW
	jumpTable[CALL_FUNCTION_VAR_KW] = do_CALL_FUNCTION_VAR_KW

	jumpTable[SETUP_WITH] = do_SETUP_WITH

	jumpTable[EXTENDED_ARG] = do_EXTENDED_ARG

	jumpTable[LIST_APPEND] = do_LIST_APPEND
	jumpTable[SET_ADD] = do_SET_ADD
	jumpTable[MAP_ADD] = do_MAP_ADD
	jumpTable[LIST_EXTEND] = do_LIST_EXTEND
	jumpTable[SET_UPDATE] = do_SET_UPDATE
	jumpTable[DICT_MERGE] = do_DICT_MERGE
	jumpTable[DICT_UPDATE] = do_DICT_UPDATE
	jumpTable[LIST_TO_TUPLE] = do_LIST_TO_TUPLE
	jumpTable[CALL_FUNCTION_EX] = do_CALL_FUNCTION_EX
	jumpTable[CALL_KW] = do_CALL_KW

	jumpTable[LOAD_CLASSDEREF] = do_LOAD_CLASSDEREF

	// Phase 17: CPython 3.15 opcodes for later phases. The phase 18 PEP 448
	// opcodes above now have real handlers; the remaining handlers are stubs
	// from notImplementedOpcode, with the phase number from
	// IMPLEMENTATION_PLAN.md that will replace them, or 0 when no Part D
	// phase schedules it yet.
	//
	// Note for internal/vm/opcodes_test.go: TestNewOpcodeStubs still lists the seven
	// phase 18 opcodes as stubs expecting the SystemError text. That test is
	// now obsolete for those seven entries and is left unedited (task rule:
	// do not modify existing tests); it fails until a test-only update moves
	// those entries out of the stub table.
	jumpTable[CONTAINS_OP] = notImplementedOpcode(CONTAINS_OP, 0)
	jumpTable[IS_OP] = notImplementedOpcode(IS_OP, 0)
	jumpTable[FORMAT_SIMPLE] = do_FORMAT_SIMPLE
	jumpTable[FORMAT_WITH_SPEC] = do_FORMAT_WITH_SPEC
	jumpTable[BUILD_STRING] = do_BUILD_STRING
	jumpTable[CONVERT_VALUE] = do_CONVERT_VALUE
	jumpTable[MAKE_CELL] = notImplementedOpcode(MAKE_CELL, 22)
	jumpTable[COPY_FREE_VARS] = notImplementedOpcode(COPY_FREE_VARS, 23)
	// Phase 22 did not need MAKE_CELL or COPY_FREE_VARS: the frame already
	// allocates Code.Cellvars cells and closure cells, so the walrus binding
	// uses DUP_TOP plus STORE_FAST/STORE_DEREF/STORE_GLOBAL. Both stay stubs
	// with their existing phase numbers so internal/vm/opcodes_test.go's pinned stub
	// table is unchanged.
	// Phase 23 implements LOAD_FAST_AND_CLEAR and END_FOR for PEP 709
	// comprehension inlining. TestNewOpcodeStubs still lists both in its
	// pinned stub table, so that test now fails until a test-only update
	// removes the two entries (the same situation phase 18 recorded for its
	// seven opcodes).
	jumpTable[LOAD_FAST_AND_CLEAR] = do_LOAD_FAST_AND_CLEAR
	jumpTable[END_FOR] = do_END_FOR
	// Phase 24 implements the PEP 654 exception-group opcodes. TestNewOpcodeStubs
	// still lists these entries in its pinned stub table, so that test now fails
	// until a test-only update removes them (the same situation phases 18 and 23
	// recorded); by hard requirement 3 that test is left unedited.
	jumpTable[CHECK_EG_MATCH] = do_CHECK_EG_MATCH
	jumpTable[CHECK_EXC_MATCH] = do_CHECK_EXC_MATCH
	jumpTable[PUSH_EXC_INFO] = do_PUSH_EXC_INFO
	jumpTable[CLEANUP_THROW] = do_CLEANUP_THROW
	jumpTable[RERAISE] = do_RERAISE
	jumpTable[WITH_EXCEPT_START] = do_WITH_EXCEPT_START
	jumpTable[COPY] = do_COPY
	jumpTable[SWAP] = do_SWAP
	jumpTable[RESUME] = do_RESUME
	jumpTable[PREP_RERAISE_STAR] = do_PREP_RERAISE_STAR
	jumpTable[POP_JUMP_IF_NONE] = do_POP_JUMP_IF_NONE
	jumpTable[POP_JUMP_IF_NOT_NONE] = do_POP_JUMP_IF_NOT_NONE
	// Phase 25 implements the PEP 634 pattern-matching opcodes.
	jumpTable[MATCH_MAPPING] = do_MATCH_MAPPING
	jumpTable[MATCH_SEQUENCE] = do_MATCH_SEQUENCE
	jumpTable[MATCH_KEYS] = do_MATCH_KEYS
	jumpTable[MATCH_CLASS] = do_MATCH_CLASS
	jumpTable[GET_LEN] = do_GET_LEN
	// Phase 26 implements the PEP 492 async/await opcodes.
	jumpTable[GET_AWAITABLE] = do_GET_AWAITABLE
	jumpTable[GET_AITER] = do_GET_AITER
	jumpTable[GET_ANEXT] = do_GET_ANEXT
	jumpTable[END_ASYNC_FOR] = do_END_ASYNC_FOR
	jumpTable[BEFORE_ASYNC_WITH] = do_BEFORE_ASYNC_WITH
	jumpTable[SETUP_ASYNC_WITH] = do_SETUP_ASYNC_WITH
	jumpTable[SEND] = do_SEND
	jumpTable[END_SEND] = do_END_SEND
	jumpTable[ASYNC_GEN_WRAP] = do_ASYNC_GEN_WRAP
	jumpTable[ASYNC_WITH_CLEANUP] = do_ASYNC_WITH_CLEANUP
	jumpTable[ASYNC_WITH_CLEANUP_FINISH] = do_ASYNC_WITH_CLEANUP_FINISH
	jumpTable[SET_FUNCTION_ATTRIBUTE] = do_SET_FUNCTION_ATTRIBUTE
	// Phase 28 implements the PEP 695 type parameter and type alias opcodes.
	jumpTable[LOAD_LOCALS] = do_LOAD_LOCALS
	jumpTable[LOAD_FROM_DICT_OR_GLOBALS] = do_LOAD_FROM_DICT_OR_GLOBALS
	jumpTable[BUILD_TYPE_PARAM] = do_BUILD_TYPE_PARAM
	jumpTable[MAKE_TYPE_ALIAS] = do_MAKE_TYPE_ALIAS
	jumpTable[SET_FUNCTION_TYPE_PARAMS] = do_SET_FUNCTION_TYPE_PARAMS
	jumpTable[UNPACKED_ALIAS] = do_UNPACKED_ALIAS
	// Phase 31 implements the PEP 750 t-string opcodes.
	jumpTable[BUILD_INTERPOLATION] = do_BUILD_INTERPOLATION
	jumpTable[BUILD_TEMPLATE] = do_BUILD_TEMPLATE
}
