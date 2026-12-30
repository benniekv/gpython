// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The SRE repeat counter and search driver (SRE(count) and SRE(search) in
// Modules/_sre/sre_lib.h).

package sre

// count counts the number of repetitions of the single-character item at
// code[pc], at most maxcount, starting at state.ptr. It returns the count and
// leaves state.ptr unchanged except for the generic recursive case, matching
// SRE(count) in sre_lib.h.
func (st *sreState) count(code []uint32, pc, maxcount int) (int, error) {
	ptr := st.ptr
	end := st.end
	if maxcount < end-ptr && maxcount != maxRepeat {
		end = ptr + maxcount
	}
	switch code[pc] {
	case SREOpIn:
		for ptr < end && st.charset(code, pc+2, st.chars[ptr]) {
			ptr++
		}
	case SREOpAny:
		for ptr < end && !isLinebreak(st.chars[ptr]) {
			ptr++
		}
	case SREOpAnyAll:
		ptr = end
	case SREOpLiteral:
		chr := code[pc+1]
		for ptr < end && st.chars[ptr] == chr {
			ptr++
		}
	case SREOpLiteralIgnore:
		chr := code[pc+1]
		for ptr < end && lowerASCII(st.chars[ptr]) == chr {
			ptr++
		}
	case SREOpLiteralUniIgnore:
		chr := code[pc+1]
		for ptr < end && lowerUnicode(st.chars[ptr]) == chr {
			ptr++
		}
	case SREOpLiteralLocIgnore:
		chr := code[pc+1]
		for ptr < end && charLocIgnore(chr, st.chars[ptr]) {
			ptr++
		}
	case SREOpNotLiteral:
		chr := code[pc+1]
		for ptr < end && st.chars[ptr] != chr {
			ptr++
		}
	case SREOpNotLiteralIgnore:
		chr := code[pc+1]
		for ptr < end && lowerASCII(st.chars[ptr]) != chr {
			ptr++
		}
	case SREOpNotLiteralUniIgnore:
		chr := code[pc+1]
		for ptr < end && lowerUnicode(st.chars[ptr]) != chr {
			ptr++
		}
	case SREOpNotLiteralLocIgnore:
		chr := code[pc+1]
		for ptr < end && !charLocIgnore(chr, st.chars[ptr]) {
			ptr++
		}
	default:
		// Repeated single-character subpattern: match one item at a time.
		for st.ptr < end {
			ret, err := st.match(code, pc, st.ptr, false)
			if err != nil {
				return 0, err
			}
			if ret == 0 {
				break
			}
		}
		return st.ptr - ptr, nil
	}
	return ptr - st.ptr, nil
}

// search scans the [start, end] slice for a match of code, returning 1 and
// leaving state.start/state.ptr on the match, or 0 if none matched.
//
// Deviation from CPython 3.15: sre.c's prefix and charset fast paths are
// skipped so every candidate start position goes through match(); the
// observable match result, positions and captures are identical, only the
// scan does more work. The INFO minimum-width early reject is kept.
func (st *sreState) search(code []uint32) (int, error) {
	ptr := st.start
	end := st.end
	if ptr > end {
		return 0, nil
	}
	mainPc := 0
	if len(code) > 0 && code[0] == SREOpInfo {
		if code[3] != 0 && end-ptr < int(code[3]) {
			return 0, nil
		}
		mainPc = 1 + int(code[1])
	}
	st.start = ptr
	st.ptr = ptr
	status, err := st.match(code, mainPc, ptr, true)
	if err != nil {
		return 0, err
	}
	st.mustAdvance = false
	if status == 0 && mainPc+1 < len(code) && code[mainPc] == SREOpAt &&
		(code[mainPc+1] == SREAtBeginning || code[mainPc+1] == SREAtBeginningString) {
		st.start = end
		st.ptr = end
		return 0, nil
	}
	for status == 0 && ptr < end {
		ptr++
		st.lastmark = -1
		st.lastindex = -1
		st.start = ptr
		st.ptr = ptr
		status, err = st.match(code, mainPc, ptr, false)
		if err != nil {
			return 0, err
		}
	}
	return status, nil
}
