// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Repetition, branch, lookaround and atomic-group opcodes for the SRE match
// loop, ported from Modules/_sre/sre_lib.h.

package sre

// matchBranch implements SRE_OP_BRANCH. pc points at the first branch skip
// word; the branch alternatives end with a zero skip word (the FAILURE
// opcode).
func (st *sreState) matchBranch(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	savedLastmark := st.lastmark
	savedLastindex := st.lastindex
	if st.repeat != nil {
		st.markPush(savedLastmark)
	}
	for code[pc] != 0 {
		op := code[pc+1]
		if op == SREOpLiteral && (ptr >= st.end || st.chars[ptr] != code[pc+2]) {
			pc += int(code[pc])
			continue
		}
		if op == SREOpIn && (ptr >= st.end || !st.charset(code, pc+3, st.chars[ptr])) {
			pc += int(code[pc])
			continue
		}
		st.ptr = ptr
		ret, err := st.match(code, pc+1, ptr, toplevel)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			if st.repeat != nil {
				st.markPopDiscard(savedLastmark)
			}
			return done(1), nil
		}
		if st.repeat != nil {
			st.markPopKeep(savedLastmark)
		}
		st.lastmark = savedLastmark
		st.lastindex = savedLastindex
		pc += int(code[pc])
	}
	if st.repeat != nil {
		st.markPopDiscard(savedLastmark)
	}
	return done(0), nil
}

// matchRepeatOne implements SRE_OP_REPEAT_ONE.
// Operands: <skip> <min> <max> item <SUCCESS> tail.
func (st *sreState) matchRepeatOne(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	min := int(code[pc+1])
	max := int(code[pc+2])
	if min > st.end-ptr {
		return done(0), nil
	}
	st.ptr = ptr
	count, err := st.count(code, pc+3, max)
	if err != nil {
		return done(0), err
	}
	ptr += count
	if count < min {
		return done(0), nil
	}
	tail := pc + int(code[pc])
	if code[tail] == SREOpSuccess && ptr == st.end &&
		!(toplevel && st.mustAdvance && ptr == st.start) {
		st.ptr = ptr
		return done(1), nil
	}
	savedLastmark := st.lastmark
	savedLastindex := st.lastindex
	if st.repeat != nil {
		st.markPush(savedLastmark)
	}
	if code[tail] == SREOpLiteral {
		chr := code[tail+1]
		for {
			for count >= min && (ptr >= st.end || st.chars[ptr] != chr) {
				ptr--
				count--
			}
			if count < min {
				break
			}
			st.ptr = ptr
			ret, err := st.match(code, tail, ptr, toplevel)
			if err != nil {
				return done(0), err
			}
			if ret != 0 {
				if st.repeat != nil {
					st.markPopDiscard(savedLastmark)
				}
				return done(1), nil
			}
			if st.repeat != nil {
				st.markPopKeep(savedLastmark)
			}
			st.lastmark = savedLastmark
			st.lastindex = savedLastindex
			ptr--
			count--
		}
	} else {
		for count >= min {
			st.ptr = ptr
			ret, err := st.match(code, tail, ptr, toplevel)
			if err != nil {
				return done(0), err
			}
			if ret != 0 {
				if st.repeat != nil {
					st.markPopDiscard(savedLastmark)
				}
				return done(1), nil
			}
			if st.repeat != nil {
				st.markPopKeep(savedLastmark)
			}
			st.lastmark = savedLastmark
			st.lastindex = savedLastindex
			ptr--
			count--
		}
	}
	if st.repeat != nil {
		st.markPopDiscard(savedLastmark)
	}
	return done(0), nil
}

// matchMinRepeatOne implements SRE_OP_MIN_REPEAT_ONE.
func (st *sreState) matchMinRepeatOne(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	min := int(code[pc+1])
	max := int(code[pc+2])
	if min > st.end-ptr {
		return done(0), nil
	}
	st.ptr = ptr
	count := 0
	if min != 0 {
		ret, err := st.count(code, pc+3, min)
		if err != nil {
			return done(0), err
		}
		if ret < min {
			return done(0), nil
		}
		count = ret
		ptr += count
	}
	tail := pc + int(code[pc])
	if code[tail] == SREOpSuccess &&
		!(toplevel && ((st.matchAll && ptr != st.end) ||
			(st.mustAdvance && ptr == st.start))) {
		st.ptr = ptr
		return done(1), nil
	}
	savedLastmark := st.lastmark
	savedLastindex := st.lastindex
	if st.repeat != nil {
		st.markPush(savedLastmark)
	}
	for code[pc+2] == maxRepeat || count <= max {
		st.ptr = ptr
		ret, err := st.match(code, tail, ptr, toplevel)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			if st.repeat != nil {
				st.markPopDiscard(savedLastmark)
			}
			return done(1), nil
		}
		if st.repeat != nil {
			st.markPopKeep(savedLastmark)
		}
		st.lastmark = savedLastmark
		st.lastindex = savedLastindex
		st.ptr = ptr
		ret, err = st.count(code, pc+3, 1)
		if err != nil {
			return done(0), err
		}
		if ret == 0 {
			break
		}
		ptr++
		count++
	}
	if st.repeat != nil {
		st.markPopDiscard(savedLastmark)
	}
	return done(0), nil
}

// matchPossessiveRepeatOne implements SRE_OP_POSSESSIVE_REPEAT_ONE.
func (st *sreState) matchPossessiveRepeatOne(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	min := int(code[pc+1])
	max := int(code[pc+2])
	if ptr+min > st.end {
		return done(0), nil
	}
	st.ptr = ptr
	count, err := st.count(code, pc+3, max)
	if err != nil {
		return done(0), err
	}
	ptr += count
	if count < min {
		return done(0), nil
	}
	pc += int(code[pc])
	if code[pc] == SREOpSuccess && ptr == st.end &&
		!(toplevel && st.mustAdvance && ptr == st.start) {
		st.ptr = ptr
		return done(1), nil
	}
	return next(pc, ptr), nil
}

// matchRepeat implements SRE_OP_REPEAT, which creates the repeat context the
// MAX_UNTIL and MIN_UNTIL opcodes use.
func (st *sreState) matchRepeat(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	rep := &sreRepeat{count: -1, pattern: pc, lastPtr: -1, prev: st.repeat}
	st.repeat = rep
	st.ptr = ptr
	ret, err := st.match(code, pc+int(code[pc]), ptr, toplevel)
	st.repeat = rep.prev
	if err != nil {
		return done(0), err
	}
	if ret != 0 {
		return done(1), nil
	}
	return done(0), nil
}

// matchMaxUntil implements SRE_OP_MAX_UNTIL.
func (st *sreState) matchMaxUntil(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	rep := st.repeat
	if rep == nil {
		return done(0), illegalOpcode()
	}
	st.ptr = ptr
	count := rep.count + 1
	min := int(code[rep.pattern+1])
	max := int(code[rep.pattern+2])
	if count < min {
		rep.count = count
		ret, err := st.match(code, rep.pattern+3, ptr, toplevel)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			return done(1), nil
		}
		rep.count = count - 1
		st.ptr = ptr
		return done(0), nil
	}
	if (count < max || max == maxRepeat) && st.ptr != rep.lastPtr {
		rep.count = count
		savedLastmark := st.lastmark
		savedLastindex := st.lastindex
		st.markPush(savedLastmark)
		oldLast := rep.lastPtr
		rep.lastPtr = st.ptr
		ret, err := st.match(code, rep.pattern+3, ptr, toplevel)
		rep.lastPtr = oldLast
		if ret != 0 {
			st.markPopDiscard(savedLastmark)
		}
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			return done(1), nil
		}
		st.markPop(savedLastmark)
		st.lastmark = savedLastmark
		st.lastindex = savedLastindex
		rep.count = count - 1
		st.ptr = ptr
	}
	st.repeat = rep.prev
	ret, err := st.match(code, pc, ptr, toplevel)
	st.repeat = rep
	if err != nil {
		return done(0), err
	}
	if ret != 0 {
		return done(1), nil
	}
	st.ptr = ptr
	return done(0), nil
}

// matchMinUntil implements SRE_OP_MIN_UNTIL.
func (st *sreState) matchMinUntil(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	rep := st.repeat
	if rep == nil {
		return done(0), illegalOpcode()
	}
	st.ptr = ptr
	count := rep.count + 1
	if count < int(code[rep.pattern+1]) {
		rep.count = count
		ret, err := st.match(code, rep.pattern+3, ptr, toplevel)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			return done(1), nil
		}
		rep.count = count - 1
		st.ptr = ptr
		return done(0), nil
	}
	st.repeat = rep.prev
	savedLastmark := st.lastmark
	savedLastindex := st.lastindex
	if st.repeat != nil {
		st.markPush(savedLastmark)
	}
	ret, err := st.match(code, pc, ptr, toplevel)
	repeatOfTail := st.repeat
	st.repeat = rep
	if err != nil {
		if repeatOfTail != nil {
			st.markPopDiscard(savedLastmark)
		}
		return done(0), err
	}
	if ret != 0 {
		if repeatOfTail != nil {
			st.markPopDiscard(savedLastmark)
		}
		return done(1), nil
	}
	if repeatOfTail != nil {
		st.markPop(savedLastmark)
	}
	st.lastmark = savedLastmark
	st.lastindex = savedLastindex
	st.ptr = ptr
	max := code[rep.pattern+2]
	if (count >= int(max) && max != maxRepeat) || st.ptr == rep.lastPtr {
		return done(0), nil
	}
	rep.count = count
	oldLast := rep.lastPtr
	rep.lastPtr = st.ptr
	ret, err = st.match(code, rep.pattern+3, ptr, toplevel)
	rep.lastPtr = oldLast
	if err != nil {
		return done(0), err
	}
	if ret != 0 {
		return done(1), nil
	}
	rep.count = count - 1
	st.ptr = ptr
	return done(0), nil
}

// matchPossessiveRepeat implements SRE_OP_POSSESSIVE_REPEAT.
func (st *sreState) matchPossessiveRepeat(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	st.ptr = ptr
	rep := &sreRepeat{count: -1, pattern: -1, lastPtr: -1, prev: st.repeat}
	st.repeat = rep
	count := 0
	min := int(code[pc+1])
	max := int(code[pc+2])
	for count < min {
		ret, err := st.match(code, pc+3, st.ptr, false)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			count++
		} else {
			st.ptr = ptr
			st.repeat = rep.prev
			return done(0), nil
		}
	}
	lastPos := -1
	for (count < max || max == maxRepeat) && st.ptr != lastPos {
		savedLastmark := st.lastmark
		savedLastindex := st.lastindex
		st.markPush(savedLastmark)
		lastPos = st.ptr
		ret, err := st.match(code, pc+3, st.ptr, false)
		if err != nil {
			return done(0), err
		}
		if ret != 0 {
			st.markPopDiscard(savedLastmark)
			count++
		} else {
			st.markPop(savedLastmark)
			st.lastmark = savedLastmark
			st.lastindex = savedLastindex
			st.ptr = lastPos
			break
		}
	}
	st.repeat = rep.prev
	tail := pc + int(code[pc]) + 1
	newPtr := st.ptr
	return next(tail, newPtr), nil
}

// matchAtomicGroup implements SRE_OP_ATOMIC_GROUP.
func (st *sreState) matchAtomicGroup(code []uint32, pc, ptr int, toplevel bool) (matchStep, error) {
	st.ptr = ptr
	ret, err := st.match(code, pc+1, ptr, false)
	if err != nil {
		return done(0), err
	}
	if ret == 0 {
		st.ptr = ptr
		return done(0), nil
	}
	tail := pc + int(code[pc])
	newPtr := st.ptr
	return next(tail, newPtr), nil
}
