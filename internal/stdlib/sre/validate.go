// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// SRE bytecode validation, a port of the _validate outer/inner/charset
// checks in Modules/_sre/sre.c.

package sre

// validateOuter implements _validate_outer.
func validateOuter(code []uint32, groups int) bool {
	if groups < 0 || groups > maxGroups || len(code) == 0 ||
		code[len(code)-1] != SREOpSuccess {
		return false
	}
	return validateInner(code, 0, len(code)-1, groups) == 0
}

// validateCharset implements _validate_charset over code[pc:end].
func validateCharset(code []uint32, pc, end int) int {
	for pc < end {
		if pc >= end {
			return -1
		}
		op := code[pc]
		pc++
		switch op {
		case SREOpNegate:
		case SREOpLiteral:
			if pc >= end {
				return -1
			}
			pc++
		case SREOpRange, SREOpRangeUniIgnore:
			if pc+1 >= end {
				return -1
			}
			pc += 2
		case SREOpCharset:
			offset := 256 / 32 // 256-bit bitmap, 8 SRE_CODE words
			if offset > end-pc {
				return -1
			}
			pc += offset
		case SREOpBigcharset:
			if pc >= end {
				return -1
			}
			count := code[pc]
			pc++
			offset := 256 / 4 // 256-byte table in 64 SRE_CODE words
			if offset > end-pc {
				return -1
			}
			for i := 0; i < 256; i++ {
				word := code[pc+i/4]
				b := byte(word >> (8 * uint(i%4)))
				if uint32(b) >= count {
					return -1
				}
			}
			pc += offset
			blocks := int(count) * (256 / 32)
			if blocks > end-pc {
				return -1
			}
			pc += blocks
		case SREOpCategory:
			if pc >= end {
				return -1
			}
			arg := code[pc]
			pc++
			if arg >= SRECategoryCount {
				return -1
			}
		default:
			return -1
		}
	}
	return 0
}

// validateInner implements _validate_inner. It returns -1 on failure, 0 on
// success and 1 when the last op is JUMP.
func validateInner(code []uint32, pc, end, groups int) int {
	if pc > end {
		return -1
	}
	for pc < end {
		if pc >= end {
			return -1
		}
		op := code[pc]
		pc++
		switch op {
		case SREOpMark:
			if pc >= end {
				return -1
			}
			arg := code[pc]
			pc++
			if uint64(arg) >= uint64(2)*uint64(groups) {
				return -1
			}

		case SREOpLiteral, SREOpNotLiteral,
			SREOpLiteralIgnore, SREOpNotLiteralIgnore,
			SREOpLiteralUniIgnore, SREOpNotLiteralUniIgnore,
			SREOpLiteralLocIgnore, SREOpNotLiteralLocIgnore:
			if pc >= end {
				return -1
			}
			pc++

		case SREOpSuccess, SREOpFailure:

		case SREOpAt:
			if pc >= end {
				return -1
			}
			arg := code[pc]
			pc++
			if arg >= SREAtcodeCount {
				return -1
			}

		case SREOpAny, SREOpAnyAll:

		case SREOpIn, SREOpInIgnore, SREOpInUniIgnore, SREOpInLocIgnore:
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok {
				return -1
			}
			if int(skip) < 2 || int(skip)-2 > end-pc {
				return -1
			}
			if validateCharset(code, pc, pc+int(skip)-2) != 0 {
				return -1
			}
			if code[pc+int(skip)-2] != SREOpFailure {
				return -1
			}
			pc += int(skip) - 1

		case SREOpInfo:
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok {
				return -1
			}
			newcode := pc + int(skip) - 1
			if pc+3 > end || newcode < pc || newcode > end {
				return -1
			}
			flags := code[pc]
			pc++
			pc++ // min
			pc++ // max
			if flags & ^uint32(SreInfoPrefix|SreInfoLiteral|SreInfoCharset) != 0 {
				return -1
			}
			if flags&SreInfoPrefix != 0 && flags&SreInfoCharset != 0 {
				return -1
			}
			if flags&SreInfoLiteral != 0 && flags&SreInfoPrefix == 0 {
				return -1
			}
			if flags&SreInfoPrefix != 0 {
				if pc+1 >= end {
					return -1
				}
				prefixLen := int(code[pc])
				pc += 2 // length and skip
				if prefixLen > newcode-pc {
					return -1
				}
				pc += prefixLen
				if prefixLen > newcode-pc {
					return -1
				}
				for i := 0; i < prefixLen; i++ {
					if code[pc+i] >= uint32(prefixLen) {
						return -1
					}
				}
				pc += prefixLen
			}
			if flags&SreInfoCharset != 0 {
				if newcode-1 < pc || validateCharset(code, pc, newcode-1) != 0 {
					return -1
				}
				if newcode-1 >= len(code) || code[newcode-1] != SREOpFailure {
					return -1
				}
				pc = newcode
			} else if pc != newcode {
				return -1
			}

		case SREOpBranch:
			target := -1
			for {
				skip, ok := getSkip(code, &pc, end, 0)
				if !ok {
					return -1
				}
				if skip == 0 {
					break
				}
				if int(skip) < 3 || int(skip)-3 > end-pc {
					return -1
				}
				if validateInner(code, pc, pc+int(skip)-3, groups) != 0 {
					return -1
				}
				pc += int(skip) - 3
				if pc >= end {
					return -1
				}
				if code[pc] != SREOpJump {
					return -1
				}
				pc++
				skip2, ok := getSkip(code, &pc, end, 0)
				if !ok {
					return -1
				}
				t := pc + int(skip2) - 1
				if target == -1 {
					target = t
				} else if t != target {
					return -1
				}
			}
			if pc != target {
				return -1
			}

		case SREOpRepeatOne, SREOpMinRepeatOne, SREOpPossessiveRepeatOne:
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok || pc+1 >= end {
				return -1
			}
			min := code[pc]
			max := code[pc+1]
			pc += 2
			if min > max || max > maxRepeat {
				return -1
			}
			if int(skip) < 4 || int(skip)-4 > end-pc {
				return -1
			}
			if validateInner(code, pc, pc+int(skip)-4, groups) != 0 {
				return -1
			}
			pc += int(skip) - 4
			if pc >= end || code[pc] != SREOpSuccess {
				return -1
			}
			pc++

		case SREOpRepeat, SREOpPossessiveRepeat:
			op1 := op
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok || pc+1 >= end {
				return -1
			}
			min := code[pc]
			max := code[pc+1]
			pc += 2
			if min > max || max > maxRepeat {
				return -1
			}
			if int(skip) < 3 || int(skip)-3 > end-pc {
				return -1
			}
			if validateInner(code, pc, pc+int(skip)-3, groups) != 0 {
				return -1
			}
			pc += int(skip) - 3
			if pc >= end {
				return -1
			}
			op2 := code[pc]
			pc++
			if op1 == SREOpPossessiveRepeat {
				if op2 != SREOpSuccess {
					return -1
				}
			} else if op2 != SREOpMaxUntil && op2 != SREOpMinUntil {
				return -1
			}

		case SREOpAtomicGroup:
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok || int(skip) < 2 || int(skip)-2 > end-pc {
				return -1
			}
			if validateInner(code, pc, pc+int(skip)-2, groups) != 0 {
				return -1
			}
			pc += int(skip) - 2
			if pc >= end || code[pc] != SREOpSuccess {
				return -1
			}
			pc++

		case SREOpGroupref, SREOpGrouprefIgnore, SREOpGrouprefUniIgnore, SREOpGrouprefLocIgnore:
			if pc >= end {
				return -1
			}
			arg := code[pc]
			pc++
			if uint64(arg) >= uint64(groups) {
				return -1
			}

		case SREOpGrouprefExists:
			if pc >= end {
				return -1
			}
			arg := code[pc]
			pc++
			if uint64(arg) >= uint64(groups) {
				return -1
			}
			if pc >= end {
				return -1
			}
			skipWord := pc
			skip := code[pc]
			if int64(skip)-1 > int64(end-pc) || skip < 1 {
				return -1
			}
			rc := validateInner(code, skipWord+1, skipWord+int(skip)-1, groups)
			if rc == 1 {
				cur := skipWord + int(skip) - 2
				if cur < skipWord || cur >= end {
					return -1
				}
				skipno := code[cur]
				cur++
				if int64(skipno)-1 > int64(end-cur) || skipno < 1 {
					return -1
				}
				rc = validateInner(code, cur, cur+int(skipno)-1, groups)
				if rc != 0 {
					return -1
				}
				pc = cur + int(skipno) - 1
			} else {
				if rc != 0 {
					return -1
				}
				pc = skipWord + int(skip) - 1
			}

		case SREOpAssert, SREOpAssertNot:
			skip, ok := getSkip(code, &pc, end, 0)
			if !ok || pc >= end {
				return -1
			}
			backPos := pc
			pc++ // back width argument
			if int(skip) < 2 || int(skip)-2 > end-backPos {
				return -1
			}
			if validateInner(code, backPos+1, backPos+int(skip)-2, groups) != 0 {
				return -1
			}
			pc = backPos + int(skip) - 2
			if pc >= end || code[pc] != SREOpSuccess {
				return -1
			}
			pc++

		case SREOpJump:
			if pc+1 != end {
				return -1
			}
			return 1

		default:
			return -1
		}
	}
	return 0
}

// getSkip implements GET_SKIP_ADJ: it reads a skip word at *pc, checks that
// skip-adj fits in the remaining words before end, and advances *pc past the
// skip word.
func getSkip(code []uint32, pc *int, end int, adj int64) (uint32, bool) {
	if *pc >= end {
		return 0, false
	}
	skip := code[*pc]
	if int64(skip) < adj || int64(skip)-adj > int64(end-*pc) {
		return 0, false
	}
	*pc++
	return skip, true
}
