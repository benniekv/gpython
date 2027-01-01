// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Opcodes from opcodes.h
//
// This table is gpython's own instruction set, not CPython 3.15 bytecode.
// The original opcodes keep CPython 3.4's exact numeric values (for example
// IMPORT_NAME is 108, IMPORT_FROM is 109, IMPORT_STAR is 84 and
// HAVE_ARGUMENT is 90). CPython 3.15 numbers the same names differently
// (IMPORT_NAME is 72, IMPORT_FROM is 71, there is no IMPORT_STAR, and
// HAVE_ARGUMENT is 41) and has 248 opcodes of its own. The CPython 3.15
// opcodes gpython needs for later phases are appended above the 3.4 range
// starting at 149, so a gpython instruction number must never be compared
// with CPython 3.15's disassembly without translating the name first.
//
// gpython also keeps the expanded BINARY_* and INPLACE_* family (one opcode
// per operator) rather than CPython 3.11+'s unified BINARY_OP; the spec's
// Layer 6 recommends keeping it. See the BINARY_* group below. IMPORT_STAR
// likewise stays at 84: phase 14 kept the standalone opcode, so gpython does
// not add CPython 3.15's CALL_INTRINSIC_1/2 replacement for it. Layer 6
// names no PEP 634 pattern-matching opcodes, so none are defined here; phase
// 25 must add the MATCH_* opcodes it needs when pattern matching lands. The
// remaining Layer 6 names (NOT_TAKEN, BINARY_OP, CALL_INTRINSIC_1/2,
// LOAD_FAST_LOAD_FAST, LOAD_COMMON_CONSTANT) are optional CPython
// optimisations the spec says gpython can skip.
package vm

// Type for OpCodes
type OpCode byte

const (
	// Instruction opcodes for compiled code

	POP_TOP     OpCode = 1
	ROT_TWO     OpCode = 2
	ROT_THREE   OpCode = 3
	DUP_TOP     OpCode = 4
	DUP_TOP_TWO OpCode = 5
	NOP         OpCode = 9

	UNARY_POSITIVE OpCode = 10
	UNARY_NEGATIVE OpCode = 11
	UNARY_NOT      OpCode = 12

	UNARY_INVERT OpCode = 15

	// gpython keeps the expanded BINARY_* and INPLACE_* set rather than
	// CPython 3.11+'s unified BINARY_OP. The spec's Layer 6 recommends
	// keeping it because gpython has its own bytecode format; BINARY_OP is
	// deliberately absent.
	BINARY_POWER OpCode = 19

	BINARY_MULTIPLY OpCode = 20

	BINARY_MODULO        OpCode = 22
	BINARY_ADD           OpCode = 23
	BINARY_SUBTRACT      OpCode = 24
	BINARY_SUBSCR        OpCode = 25
	BINARY_FLOOR_DIVIDE  OpCode = 26
	BINARY_TRUE_DIVIDE   OpCode = 27
	INPLACE_FLOOR_DIVIDE OpCode = 28
	INPLACE_TRUE_DIVIDE  OpCode = 29

	STORE_MAP        OpCode = 54
	INPLACE_ADD      OpCode = 55
	INPLACE_SUBTRACT OpCode = 56
	INPLACE_MULTIPLY OpCode = 57

	INPLACE_MODULO OpCode = 59
	STORE_SUBSCR   OpCode = 60
	DELETE_SUBSCR  OpCode = 61

	BINARY_LSHIFT OpCode = 62
	BINARY_RSHIFT OpCode = 63
	BINARY_AND    OpCode = 64
	BINARY_XOR    OpCode = 65
	BINARY_OR     OpCode = 66
	INPLACE_POWER OpCode = 67
	GET_ITER      OpCode = 68
	// STORE_LOCALS is opcode 69 in CPython 3.4's opcode table ("store TOS
	// in f_locals"). gpython's own compiler never emits it because a
	// gpython class body writes into the frame locals directly, but a class
	// body compiled by CPython 3.4 begins LOAD_FAST __locals__ ;
	// STORE_LOCALS and the frozen 3.4 importlib bootstrap is such a code
	// object. Without the handler the VM fell through to do_ILLEGAL and
	// `import importlib` failed with SystemError: 'Illegal opcode'.
	STORE_LOCALS     OpCode = 69
	PRINT_EXPR       OpCode = 70
	LOAD_BUILD_CLASS OpCode = 71
	YIELD_FROM       OpCode = 72

	INPLACE_LSHIFT OpCode = 75
	INPLACE_RSHIFT OpCode = 76
	INPLACE_AND    OpCode = 77
	INPLACE_XOR    OpCode = 78
	INPLACE_OR     OpCode = 79
	BREAK_LOOP     OpCode = 80
	WITH_CLEANUP   OpCode = 81

	RETURN_VALUE OpCode = 83
	IMPORT_STAR  OpCode = 84

	YIELD_VALUE OpCode = 86
	POP_BLOCK   OpCode = 87
	END_FINALLY OpCode = 88
	POP_EXCEPT  OpCode = 89

	HAVE_ARGUMENT OpCode = 90 // OpCodes from here have an argument:

	// STORE_NAME shares value 90 with HAVE_ARGUMENT, as in CPython 3.4. The
	// stringer-generated name table has one entry for 90 and labels it
	// HAVE_ARGUMENT (the first constant with that value), so OpCode(90).String()
	// reports HAVE_ARGUMENT even for a STORE_NAME instruction. Dispatch is
	// unaffected: jumpTable[90] is do_STORE_NAME.
	STORE_NAME      OpCode = 90 // Index in name list
	DELETE_NAME     OpCode = 91 // ""
	UNPACK_SEQUENCE OpCode = 92 // Number of sequence items
	FOR_ITER        OpCode = 93
	UNPACK_EX       OpCode = 94 // Num items before variable part + (Num items after variable part << 8)

	STORE_ATTR    OpCode = 95 // Index in name list
	DELETE_ATTR   OpCode = 96 // ""
	STORE_GLOBAL  OpCode = 97 // ""
	DELETE_GLOBAL OpCode = 98 // ""

	LOAD_CONST  OpCode = 100 // Index in const list
	LOAD_NAME   OpCode = 101 // Index in name list
	BUILD_TUPLE OpCode = 102 // Number of tuple items
	BUILD_LIST  OpCode = 103 // Number of list items
	BUILD_SET   OpCode = 104 // Number of set items
	BUILD_MAP   OpCode = 105 // Always zero for now
	LOAD_ATTR   OpCode = 106 // Index in name list
	COMPARE_OP  OpCode = 107 // Comparison operator
	// IMPORT_NAME's opcode number is gpython's 3.4-era 108, NOT CPython
	// 3.15's 72: gpython's bytecode is a different instruction set and
	// keeps the 3.4 opcode numbers (IMPORT_FROM 109, IMPORT_STAR 84;
	// CPython 3.15 has no IMPORT_STAR, using CALL_INTRINSIC_1 with
	// INTRINSIC_IMPORT_STAR instead). The ARGUMENT of IMPORT_NAME uses
	// CPython 3.15's packed shape: bits 2 and up index co_names and the
	// low two bits are the import mode, encoded with ImportNameArg.
	IMPORT_NAME OpCode = 108 // (co_names index << 2) | import mode
	IMPORT_FROM OpCode = 109 // Index in name list

	JUMP_FORWARD         OpCode = 110 // Number of bytes to skip
	JUMP_IF_FALSE_OR_POP OpCode = 111 // Target byte offset from beginning of code
	JUMP_IF_TRUE_OR_POP  OpCode = 112 // ""
	JUMP_ABSOLUTE        OpCode = 113 // ""
	POP_JUMP_IF_FALSE    OpCode = 114 // ""
	POP_JUMP_IF_TRUE     OpCode = 115 // ""

	LOAD_GLOBAL OpCode = 116 // Index in name list

	CONTINUE_LOOP OpCode = 119 // Start of loop (absolute)
	SETUP_LOOP    OpCode = 120 // Target address (relative)
	SETUP_EXCEPT  OpCode = 121 // ""
	SETUP_FINALLY OpCode = 122 // ""

	LOAD_FAST   OpCode = 124 // Local variable number
	STORE_FAST  OpCode = 125 // Local variable number
	DELETE_FAST OpCode = 126 // Local variable number

	RAISE_VARARGS OpCode = 130 // Number of raise arguments (1, 2 or 3)
	// CALL_FUNCTION_XXX opcodes defined below depend on this definition
	CALL_FUNCTION OpCode = 131 // #args + (#kwargs<<8)
	MAKE_FUNCTION OpCode = 132 // #defaults + #kwdefaults<<8 + #annotations<<16
	BUILD_SLICE   OpCode = 133 // Number of items

	MAKE_CLOSURE OpCode = 134 // same as MAKE_FUNCTION
	LOAD_CLOSURE OpCode = 135 // Load free variable from closure
	LOAD_DEREF   OpCode = 136 // Load and dereference from closure cell
	STORE_DEREF  OpCode = 137 // Store into cell
	DELETE_DEREF OpCode = 138 // Delete closure cell

	// The next 3 opcodes must be contiguous and satisfy
	// (CALL_FUNCTION_VAR - CALL_FUNCTION) & 3 == 1
	CALL_FUNCTION_VAR    OpCode = 140 // #args + (#kwargs<<8)
	CALL_FUNCTION_KW     OpCode = 141 // #args + (#kwargs<<8)
	CALL_FUNCTION_VAR_KW OpCode = 142 // #args + (#kwargs<<8)

	SETUP_WITH OpCode = 143

	// Support for opargs more than 16 bits long
	EXTENDED_ARG OpCode = 144

	LIST_APPEND OpCode = 145
	SET_ADD     OpCode = 146
	MAP_ADD     OpCode = 147

	LOAD_CLASSDEREF OpCode = 148 // New in Python 3.4

	// CPython 3.15 opcodes needed by later phases (phase 17). Their numeric
	// values are gpython's own: they continue after LOAD_CLASSDEREF at 149
	// and have no relation to CPython 3.15's numbers. Every one of these has
	// a stub handler in internal/vm/jumptable.go that raises a SystemError naming the
	// opcode and the phase that will implement it, so an emitted stub fails
	// loudly instead of silently doing nothing.
	//
	// The argument layout follows CPython 3.15's instruction shape: an opcode
	// whose 3.15 counterpart takes no argument is listed in hasArgExcept
	// so HAS_ARG reports false even though the number is above
	// HAVE_ARGUMENT.

	// PEP 448 general unpacking at call sites and in displays (phase 18).
	// CALL_FUNCTION_EX takes no argument in 3.15; the callable, positional
	// arguments and keyword mapping are on the stack.
	CALL_FUNCTION_EX OpCode = 149
	// CALL_KW is CPython 3.15's keyword-call opcode, replacing the absent
	// KW_NAMES (phase 18).
	CALL_KW OpCode = 150
	// LIST_EXTEND extends the list at the given stack position with TOS
	// (phase 18).
	LIST_EXTEND OpCode = 151
	// DICT_MERGE merges TOS into the mapping at the given stack position,
	// reporting duplicate keys (phase 18).
	DICT_MERGE OpCode = 152
	// DICT_UPDATE updates the mapping at the given stack position with TOS
	// (phase 18).
	DICT_UPDATE OpCode = 153
	// SET_UPDATE updates the set at the given stack position with TOS. The
	// layer 6 table lists only DICT_MERGE/DICT_UPDATE, but PEP 448 set
	// displays ({*a}) need this opcode in phase 18.
	SET_UPDATE OpCode = 154
	// LIST_TO_TUPLE converts TOS from a list to a tuple for star unpacking
	// (phase 18). CPython 3.15 replaced it with the INTRINSIC_LIST_TO_TUPLE
	// intrinsic; gpython keeps the standalone opcode because Layer 6 names
	// it and gpython is not adding the intrinsic opcodes yet. It takes no
	// argument.
	LIST_TO_TUPLE OpCode = 155

	// 3.9 comparison opcodes named in Layer 6. gpython's compiler still
	// emits COMPARE_OP for these operations; they are defined here for the
	// later compiler alignment that moves comparisons to the 3.15 shape.
	// No Part D phase schedules that emission yet.
	CONTAINS_OP OpCode = 156
	IS_OP       OpCode = 157

	// PEP 498 f-strings (phase 20). FORMAT_SIMPLE and FORMAT_WITH_SPEC take
	// no argument in CPython 3.15; the conversion is performed by a separate
	// CONVERT_VALUE opcode there. FORMAT_VALUE does not exist in 3.15 and is
	// deliberately absent.
	FORMAT_SIMPLE    OpCode = 158
	FORMAT_WITH_SPEC OpCode = 159
	// BUILD_STRING concatenates the given number of strings on the stack
	// (phase 20).
	BUILD_STRING OpCode = 160

	// Cell variables and PEP 709 comprehension inlining (phases 22 and 23).
	// Phase 22's walrus operator uses gpython's existing cell allocation
	// (Code.Cellvars and the closure cells made by MAKE_CLOSURE) rather than
	// MAKE_CELL or COPY_FREE_VARS, so those two remain stubs for phase 23;
	// internal/vm/opcodes_test.go still pins them in the stub table.
	MAKE_CELL      OpCode = 161
	COPY_FREE_VARS OpCode = 162
	// LOAD_FAST_AND_CLEAR and END_FOR were added for PEP 709 (phase 23) and
	// are implemented by that phase. END_FOR takes no argument in CPython
	// 3.15.
	LOAD_FAST_AND_CLEAR OpCode = 163
	END_FOR             OpCode = 164

	// PEP 654 exception groups and except* (phase 24). POP_EXCEPT already
	// exists above at its 3.4 number 89 and is reused by phase 24. The
	// argument-less handlers are listed in hasArgExcept.
	CHECK_EG_MATCH    OpCode = 165
	CHECK_EXC_MATCH   OpCode = 166
	PUSH_EXC_INFO     OpCode = 167
	CLEANUP_THROW     OpCode = 168
	RERAISE           OpCode = 169
	WITH_EXCEPT_START OpCode = 170
	COPY              OpCode = 171
	SWAP              OpCode = 172
	RESUME            OpCode = 173

	// PEP 634 pattern matching (phase 25) is not represented here: Layer 6
	// of 02-gpython-work-plan.md names no MATCH_* opcode, so phase 17 does
	// not invent one. Phase 25 adds the opcodes its code shape needs.

	// PEP 649 deferred annotations and __annotate__ (phase 30).
	// SET_FUNCTION_ATTRIBUTE sets one function attribute selected by its
	// argument (CPython 3.15 flags: 1 defaults, 2 kwdefaults, 4 annotations,
	// 8 closure, 16 annotate) with the function on TOS and the value below.
	SET_FUNCTION_ATTRIBUTE OpCode = 174

	// CONVERT_VALUE converts TOS with the f-string conversion named by its
	// argument: 1 is str(), 2 is repr(), 3 is ascii() (phase 20). CPython
	// 3.15 numbers it differently (its CONVERT_VALUE takes the same 1/2/3
	// argument); gpython appends it after the phase 17 block because gpython
	// bytecode is not CPython bytecode. Phase 17 named this as the conversion
	// opcode phase 20 would need instead of a combined FORMAT_VALUE.
	CONVERT_VALUE OpCode = 175

	// Phase 24 opcodes appended above the phase 17 block because gpython
	// bytecode is not CPython bytecode. CPython 3.15 performs the except*
	// reraising step through CALL_INTRINSIC_2 INTRINSIC_PREP_RERAISE_STAR and
	// branches on None with POP_JUMP_IF_NONE/POP_JUMP_IF_NOT_NONE; gpython
	// has no intrinsic opcodes, so it adds PREP_RERAISE_STAR (argless; pops
	// the exceptions list and the original exception and pushes the result
	// of py.PrepReraiseStar) and the two None branches, which take absolute
	// jump targets like the other POP_JUMP_IF_* opcodes.
	PREP_RERAISE_STAR    OpCode = 176
	POP_JUMP_IF_NONE     OpCode = 177
	POP_JUMP_IF_NOT_NONE OpCode = 178

	// PEP 634 pattern matching opcodes (phase 25), appended above the phase
	// 24 block. They follow CPython 3.15's stack effects: MATCH_MAPPING,
	// MATCH_SEQUENCE and GET_LEN peek TOS and push a bool/len (net +1);
	// MATCH_KEYS peeks the subject and keys and pushes the values tuple or
	// None (net +1); MATCH_CLASS pops subject, class and keyword-name tuple
	// and pushes a values tuple or None (net -2). The argument-less ones are
	// listed in hasArgExcept.
	MATCH_MAPPING  OpCode = 179
	MATCH_SEQUENCE OpCode = 180
	MATCH_KEYS     OpCode = 181
	MATCH_CLASS    OpCode = 182
	GET_LEN        OpCode = 183

	// PEP 492 async and await (phase 26), appended above the phase 25 block.
	// gpython bytecode is not CPython 3.15's, so these are gpython's own
	// numbers and shapes. The argument-less ones are listed in
	// hasArgExcept.
	//
	// GET_AWAITABLE replaces TOS with the iterator to drive. Its argument
	// selects CPython 3.15's error wording: 0 is ordinary await, 1 is
	// __aenter__ in async with, 2 is __aexit__ in async with.
	GET_AWAITABLE OpCode = 184
	// GET_AITER replaces TOS with iterable.__aiter__(), validating the
	// result implements __anext__ (the `async for` errors).
	GET_AITER OpCode = 185
	// GET_ANEXT peeks the async iterator on TOS and pushes
	// iterator.__anext__() (the awaitable) on top of it.
	GET_ANEXT OpCode = 186
	// END_ASYNC_FOR is the exception handler entry for an async for loop:
	// it consumes the caught exception and, when it is StopAsyncIteration,
	// pops the async iterator and continues after the loop; otherwise it
	// re-raises the exception.
	END_ASYNC_FOR OpCode = 187
	// BEFORE_ASYNC_WITH resolves __aexit__ and __aenter__ from the context
	// manager on TOS, pushes the bound __aexit__ and the awaitable returned
	// by calling __aenter__().
	BEFORE_ASYNC_WITH OpCode = 188
	// SETUP_ASYNC_WITH is SETUP_FINALLY's block push for an async with
	// statement; its argument is a relative handler offset.
	SETUP_ASYNC_WITH OpCode = 189
	// SEND drives the awaitable iterator on the stack below the value to
	// send. Its argument is the absolute target of END_SEND on
	// StopIteration; a yielded value stays above the iterator for
	// YIELD_VALUE.
	SEND OpCode = 190
	// END_SEND removes the awaitable iterator below the await result left
	// by SEND on StopIteration.
	END_SEND OpCode = 191
	// ASYNC_GEN_WRAP marks TOS as an async generator user yield value so the
	// async generator runtime can tell it from an await suspension.
	ASYNC_GEN_WRAP OpCode = 192
	// ASYNC_WITH_CLEANUP prepares the async with cleanup call: it performs
	// WITH_CLEANUP's stack analysis, calls __aexit__, and pushes a flag (1
	// when an exception is being handled) under the awaitable.
	ASYNC_WITH_CLEANUP OpCode = 193
	// ASYNC_WITH_CLEANUP_FINISH pops the awaited __aexit__ result and the
	// flag pushed by ASYNC_WITH_CLEANUP, turning a true result during
	// exception handling into whySilenced for END_FINALLY.
	ASYNC_WITH_CLEANUP_FINISH OpCode = 194

	// PEP 695 type parameters and the type statement (phase 28), appended
	// above the phase 26 block. gpython bytecode is not CPython 3.15's:
	// CPython builds type parameters, type aliases and generic bases through
	// CALL_INTRINSIC_1/2 with INTRINSIC_TYPEVAR, INTRINSIC_TYPEALIAS and
	// friends; gpython has no intrinsic opcodes, so each runtime operation is
	// its own opcode. The argument-less ones are listed in hasArgExcept.
	//
	// LOAD_LOCALS pushes the current frame's class namespace (the mapping
	// CPython 3.15's LOAD_LOCALS loads) so a class body can store it in the
	// hidden __classdict__ cell used by PEP 695 annotation scopes.
	LOAD_LOCALS OpCode = 195
	// LOAD_FROM_DICT_OR_GLOBALS looks name (its argument is a co_names index)
	// up in the mapping on TOS and falls back to globals/builtins, popping
	// the mapping. It is CPython 3.15's opcode of the same name, used by
	// annotation scopes inside a class to see the class namespace.
	LOAD_FROM_DICT_OR_GLOBALS OpCode = 196
	// BUILD_TYPE_PARAM builds a TypeVar, TypeVarTuple or ParamSpec from the
	// name, bound thunk and default thunk on the stack. Its argument is the
	// kind: 0 TypeVar, 1 TypeVarTuple, 2 ParamSpec (py.TypeParamKind*).
	BUILD_TYPE_PARAM OpCode = 197
	// MAKE_TYPE_ALIAS builds a typing.TypeAliasType from the type parameter
	// tuple, lazy value thunk, name and qualname on the stack.
	MAKE_TYPE_ALIAS OpCode = 198
	// SET_FUNCTION_TYPE_PARAMS pops a function and its __type_params__ tuple
	// and pushes the function back after setting the attribute.
	SET_FUNCTION_TYPE_PARAMS OpCode = 199
	// UNPACKED_ALIAS replaces TOS with the starred GenericAlias CPython
	// creates for a TypeVarTuple default like *tuple[int, ...].
	UNPACKED_ALIAS OpCode = 200

	// PEP 750 t-strings (phase 31), appended above the phase 28 block.
	// CPython 3.15 builds an Interpolation and a Template with the
	// BUILD_INTERPOLATION and BUILD_TEMPLATE opcodes; gpython numbers its
	// own opcodes from 201 and uses the same stack shape and
	// BUILD_INTERPOLATION argument encoding (bit 0: a format spec is on
	// the stack; bits 2..3: 0 none, 1 's', 2 'r', 3 'a'; base 2 for the
	// value and expression-source operands). BUILD_TEMPLATE is argless and
	// is listed in hasArgExcept.
	BUILD_INTERPOLATION OpCode = 201
	// BUILD_TEMPLATE pops the interpolations tuple and the strings tuple
	// and pushes a string.templatelib.Template.
	BUILD_TEMPLATE OpCode = 202

	// The matrix-multiply operator @ (phase 55). gpython numbers its own
	// expanded binary and inplace families, so these sit at the end of the
	// opcode range rather than beside BINARY_MULTIPLY.
	BINARY_MATRIX_MULTIPLY  OpCode = 203
	INPLACE_MATRIX_MULTIPLY OpCode = 204
)

// Rich comparison opcodes
const (
	PyCmp_LT = iota
	PyCmp_LE
	PyCmp_EQ
	PyCmp_NE
	PyCmp_GT
	PyCmp_GE
	PyCmp_IN
	PyCmp_NOT_IN
	PyCmp_IS
	PyCmp_IS_NOT
	PyCmp_EXC_MATCH
	PyCmp_BAD
)

// HAS_ARG reports whether op is followed by a two-byte little-endian
// argument (optionally extended by EXTENDED_ARG). The 3.4 opcodes use the
// HAVE_ARGUMENT threshold; the phase 17 additions are numbered above it, so
// the ones whose CPython 3.15 counterpart takes no argument are listed in
// hasArgExcept and report false.
func (op OpCode) HAS_ARG() bool {
	if op < HAVE_ARGUMENT {
		return false
	}
	return !hasArgExcept(op)
}

// hasArgExcept reports whether op is a phase 17 opcode that takes no
// argument even though its number is at or above HAVE_ARGUMENT. Each entry
// matches CPython 3.15's instruction metadata: an opcode whose 3.15
// counterpart has no operand cannot consume an argument byte on gpython's
// stack either. This is the only place where the HAVE_ARGUMENT threshold is
// not the whole rule.
func hasArgExcept(op OpCode) bool {
	switch op {
	case CALL_FUNCTION_EX, LIST_TO_TUPLE,
		FORMAT_SIMPLE, FORMAT_WITH_SPEC,
		END_FOR,
		CHECK_EG_MATCH, CHECK_EXC_MATCH, PUSH_EXC_INFO, CLEANUP_THROW,
		WITH_EXCEPT_START, PREP_RERAISE_STAR,
		MATCH_MAPPING, MATCH_SEQUENCE, MATCH_KEYS, GET_LEN,
		GET_AITER, GET_ANEXT, END_ASYNC_FOR, BEFORE_ASYNC_WITH,
		END_SEND, ASYNC_GEN_WRAP, ASYNC_WITH_CLEANUP,
		ASYNC_WITH_CLEANUP_FINISH,
		LOAD_LOCALS, MAKE_TYPE_ALIAS, SET_FUNCTION_TYPE_PARAMS,
		UNPACKED_ALIAS, BUILD_TEMPLATE,
		BINARY_MATRIX_MULTIPLY, INPLACE_MATRIX_MULTIPLY:
		return true
	default:
		return false
	}
}

// Import modes packed into the low two bits of IMPORT_NAME's argument,
// matching CPython 3.15's bytecodes.c handler. Modes 0 and 2 are the only
// ones gpython's compiler emits; mode 1 belongs to the `lazy import`
// syntax (phase 32) and the lazy runtime (phase 15).
const (
	// ImportModeEager is a plain module-scope import (mode 0).
	ImportModeEager uint32 = 0
	// ImportModeLazy is a PEP 810 lazy import (mode 1). gpython's
	// compiler does not emit it yet.
	ImportModeLazy uint32 = 1
	// ImportModeForcedEager is a forced eager import (mode 2): inside
	// non-module scope, inside try/except/finally, or from a import *.
	ImportModeForcedEager uint32 = 2
	// ImportModeReserved is the reserved fourth encoding (mode 3); the
	// compiler never emits it.
	ImportModeReserved uint32 = 3
)

// ImportNameArg packs a co_names index and an import mode into the
// IMPORT_NAME opcode's argument the way CPython 3.15 does: the name index
// shifts left two bits and the mode occupies the low two bits.
func ImportNameArg(nameIndex, mode uint32) uint32 {
	return (nameIndex << 2) | (mode & 0x03)
}

// ImportNameIndex extracts the co_names index from a packed IMPORT_NAME
// opcode argument.
func ImportNameIndex(oparg int32) int32 {
	return oparg >> 2
}

// ImportNameMode extracts the import mode from a packed IMPORT_NAME opcode
// argument.
func ImportNameMode(oparg int32) uint32 {
	return uint32(oparg & 0x03)
}
