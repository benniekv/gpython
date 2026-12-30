// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Charset matching for the SRE engine (SRE(charset) and
// SRE(charset_loc_ignore) in Modules/_sre/sre_lib.h).

package sre

// charset reports whether ch is a member of the compiled charset set that
// starts at code[pc]. The charset ends with an SRE_OP_FAILURE word and
// SRE_OP_NEGATE flips the result.
func (st *sreState) charset(code []uint32, pc int, ch uint32) bool {
	ok := true
	for {
		op := code[pc]
		pc++
		switch op {
		case SREOpFailure:
			return !ok
		case SREOpLiteral:
			if ch == code[pc] {
				return ok
			}
			pc++
		case SREOpCategory:
			if sreCategory(code[pc], ch) {
				return ok
			}
			pc++
		case SREOpCharset:
			if ch < 256 && (code[pc+int(ch/32)]&(1<<(ch&31))) != 0 {
				return ok
			}
			pc += 256 / 32
		case SREOpRange:
			if code[pc] <= ch && ch <= code[pc+1] {
				return ok
			}
			pc += 2
		case SREOpRangeUniIgnore:
			if code[pc] <= ch && ch <= code[pc+1] {
				return ok
			}
			uch := upperUnicode(ch)
			if code[pc] <= uch && uch <= code[pc+1] {
				return ok
			}
			pc += 2
		case SREOpNegate:
			ok = !ok
		case SREOpBigcharset:
			count := int(code[pc])
			pc++
			// The 256-byte block index table is stored as 64 SRE_CODE
			// words; C reads the bytes of the native representation, which
			// the compiler produced with memoryview.cast('I'), so the bytes
			// are little-endian on every supported host.
			var block int = -1
			if ch < 0x10000 {
				idx := int(ch >> 8)
				word := code[pc+idx/4]
				block = int((word >> (8 * uint(idx%4))) & 0xff)
			}
			pc += 256 / 4
			if block >= 0 {
				bit := block*256 + int(ch&255)
				if code[pc+bit/32]&(1<<(uint(bit)&31)) != 0 {
					return ok
				}
			}
			pc += count * (256 / 32)
		default:
			return false
		}
	}
}

// charsetLocIgnore is CPython's SRE(charset_loc_ignore): match the locale
// lowercase and uppercase forms of ch against every set member, so that a
// negated set complements after case folding.
func (st *sreState) charsetLocIgnore(code []uint32, pc int, ch uint32) bool {
	lo := lowerLocale(ch)
	up := upperLocale(ch)
	if up == lo {
		return st.charset(code, pc, lo)
	}
	ok := true
	for {
		op := code[pc]
		pc++
		switch op {
		case SREOpFailure:
			return !ok
		case SREOpLiteral:
			if lo == code[pc] || up == code[pc] {
				return ok
			}
			pc++
		case SREOpCategory:
			if sreCategory(code[pc], lo) || sreCategory(code[pc], up) {
				return ok
			}
			pc++
		case SREOpCharset:
			if (lo < 256 && code[pc+int(lo/32)]&(1<<(lo&31)) != 0) ||
				(up < 256 && code[pc+int(up/32)]&(1<<(up&31)) != 0) {
				return ok
			}
			pc += 256 / 32
		case SREOpRange:
			if (code[pc] <= lo && lo <= code[pc+1]) || (code[pc] <= up && up <= code[pc+1]) {
				return ok
			}
			pc += 2
		case SREOpNegate:
			ok = !ok
		default:
			return false
		}
	}
}
