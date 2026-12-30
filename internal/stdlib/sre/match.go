// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The SRE bytecode matching loop (SRE(match) in Modules/_sre/sre_lib.h).

package sre

import "github.com/go-python/gpython/internal/pytypes"

// matchStep is the result of executing an opcode that can either finish the
// current match() call or hand a new (pc, ptr) back to its dispatch loop.
type matchStep struct {
	status int
	cont   bool
	pc     int
	ptr    int
}

// done returns a step that terminates the match with status (1 success, 0
// failure).
func done(status int) matchStep {
	return matchStep{status: status}
}

// next returns a step that continues dispatch at pc with ptr.
func next(pc, ptr int) matchStep {
	return matchStep{cont: true, pc: pc, ptr: ptr}
}

// illegalOpcode returns CPython's internal error for an opcode that only
// belongs inside a charset.
func illegalOpcode() error {
	return pytypes.ExceptionNewf(pytypes.RuntimeError, "internal error in regular expression engine")
}

// match executes the SRE bytecode starting at code[pc] with the input pointer
// at ptr. toplevel is true for a top-level match call (so SUCCESS enforces
// fullmatch and must_advance). It returns 1 on success and 0 on failure.
func (st *sreState) match(code []uint32, pc int, ptr int, toplevel bool) (int, error) {
	end := st.end

	// Entrance: skip an optimization INFO block and enforce its minimum
	// width (the INFO skip in sre_lib.h).
	if pc < len(code) && code[pc] == SREOpInfo {
		if code[pc+3] != 0 && end-ptr < int(code[pc+3]) {
			return 0, nil
		}
		pc = pc + 1 + int(code[pc+1])
	}

	for {
		if pc >= len(code) {
			return 0, illegalOpcode()
		}
		op := code[pc]
		pc++
		switch op {
		case SREOpMark:
			i := int(code[pc])
			if i&1 != 0 {
				st.lastindex = i/2 + 1
			}
			if i > st.lastmark {
				// Intervening marks are set to -1 so they read as unset.
				for j := st.lastmark + 1; j < i; j++ {
					st.mark[j] = -1
				}
				st.lastmark = i
			}
			st.mark[i] = ptr
			pc++

		case SREOpLiteral:
			if ptr >= end || st.chars[ptr] != code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpNotLiteral:
			if ptr >= end || st.chars[ptr] == code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpSuccess:
			if toplevel && ((st.matchAll && ptr != st.end) ||
				(st.mustAdvance && ptr == st.start)) {
				return 0, nil
			}
			st.ptr = ptr
			return 1, nil

		case SREOpAt:
			if !st.sreAt(ptr, code[pc]) {
				return 0, nil
			}
			pc++

		case SREOpCategory:
			if ptr >= end || !sreCategory(code[pc], st.chars[ptr]) {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpAny:
			if ptr >= end || isLinebreak(st.chars[ptr]) {
				return 0, nil
			}
			ptr++

		case SREOpAnyAll:
			if ptr >= end {
				return 0, nil
			}
			ptr++

		case SREOpIn:
			if ptr >= end || !st.charset(code, pc+1, st.chars[ptr]) {
				return 0, nil
			}
			pc += int(code[pc])
			ptr++

		case SREOpLiteralIgnore:
			if ptr >= end || lowerASCII(st.chars[ptr]) != code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpLiteralUniIgnore:
			if ptr >= end || lowerUnicode(st.chars[ptr]) != code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpLiteralLocIgnore:
			if ptr >= end || !charLocIgnore(code[pc], st.chars[ptr]) {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpNotLiteralIgnore:
			if ptr >= end || lowerASCII(st.chars[ptr]) == code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpNotLiteralUniIgnore:
			if ptr >= end || lowerUnicode(st.chars[ptr]) == code[pc] {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpNotLiteralLocIgnore:
			if ptr >= end || charLocIgnore(code[pc], st.chars[ptr]) {
				return 0, nil
			}
			pc++
			ptr++

		case SREOpInIgnore:
			if ptr >= end || !st.charset(code, pc+1, lowerASCII(st.chars[ptr])) {
				return 0, nil
			}
			pc += int(code[pc])
			ptr++

		case SREOpInUniIgnore:
			if ptr >= end || !st.charset(code, pc+1, lowerUnicode(st.chars[ptr])) {
				return 0, nil
			}
			pc += int(code[pc])
			ptr++

		case SREOpInLocIgnore:
			if ptr >= end || !st.charsetLocIgnore(code, pc+1, st.chars[ptr]) {
				return 0, nil
			}
			pc += int(code[pc])
			ptr++

		case SREOpJump, SREOpInfo:
			pc += int(code[pc])

		case SREOpBranch:
			step, err := st.matchBranch(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpGroupref:
			groupref := int(code[pc]) * 2
			if groupref >= st.lastmark {
				return 0, nil
			}
			p, e := st.mark[groupref], st.mark[groupref+1]
			if p < 0 || e < 0 || e < p {
				return 0, nil
			}
			for p < e {
				if ptr >= end || st.chars[ptr] != st.chars[p] {
					return 0, nil
				}
				p++
				ptr++
			}
			pc++

		case SREOpGrouprefIgnore:
			step, err := st.matchGrouprefIgnore(code, pc, ptr, lowerASCII)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpGrouprefUniIgnore:
			step, err := st.matchGrouprefIgnore(code, pc, ptr, lowerUnicode)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpGrouprefLocIgnore:
			step, err := st.matchGrouprefIgnore(code, pc, ptr, lowerLocale)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpGrouprefExists:
			groupref := int(code[pc]) * 2
			skip := int(code[pc+1])
			if groupref >= st.lastmark {
				pc += skip
				continue
			}
			p, e := st.mark[groupref], st.mark[groupref+1]
			if p < 0 || e < 0 || e < p {
				pc += skip
				continue
			}
			pc += 2

		case SREOpAssert:
			skip := int(code[pc])
			back := int(code[pc+1])
			if ptr < back {
				return 0, nil
			}
			st.ptr = ptr - back
			ret, err := st.match(code, pc+2, ptr-back, false)
			if err != nil {
				return 0, err
			}
			if ret == 0 {
				return 0, nil
			}
			pc += skip

		case SREOpAssertNot:
			skip := int(code[pc])
			back := int(code[pc+1])
			if ptr >= back {
				savedLastmark := st.lastmark
				savedLastindex := st.lastindex
				if st.repeat != nil {
					st.markPush(savedLastmark)
				}
				ret, err := st.match(code, pc+2, ptr-back, false)
				if err != nil {
					return 0, err
				}
				if ret != 0 {
					if st.repeat != nil {
						st.markPopDiscard(savedLastmark)
					}
					return 0, nil
				}
				if st.repeat != nil {
					st.markPop(savedLastmark)
				}
				st.lastmark = savedLastmark
				st.lastindex = savedLastindex
			}
			pc += skip

		case SREOpFailure:
			return 0, nil

		case SREOpRepeatOne:
			step, err := st.matchRepeatOne(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpMinRepeatOne:
			step, err := st.matchMinRepeatOne(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpPossessiveRepeatOne:
			step, err := st.matchPossessiveRepeatOne(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpRepeat:
			step, err := st.matchRepeat(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpMaxUntil:
			step, err := st.matchMaxUntil(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpMinUntil:
			step, err := st.matchMinUntil(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpPossessiveRepeat:
			step, err := st.matchPossessiveRepeat(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		case SREOpAtomicGroup:
			step, err := st.matchAtomicGroup(code, pc, ptr, toplevel)
			if err != nil {
				return 0, err
			}
			if step.cont {
				pc, ptr = step.pc, step.ptr
				continue
			}
			return step.status, nil

		default:
			return 0, illegalOpcode()
		}
	}
}

// matchGrouprefIgnore matches a backreference with one of the ignore-case
// mapping functions.
func (st *sreState) matchGrouprefIgnore(code []uint32, pc, ptr int,
	lower func(uint32) uint32) (matchStep, error) {
	groupref := int(code[pc]) * 2
	if groupref >= st.lastmark {
		return done(0), nil
	}
	p, e := st.mark[groupref], st.mark[groupref+1]
	if p < 0 || e < 0 || e < p {
		return done(0), nil
	}
	end := st.end
	for p < e {
		if ptr >= end || lower(st.chars[ptr]) != lower(st.chars[p]) {
			return done(0), nil
		}
		p++
		ptr++
	}
	return next(pc+1, ptr), nil
}
