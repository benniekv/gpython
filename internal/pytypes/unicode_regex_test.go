// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the exported Unicode predicate helpers used by _sre.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestUnicodeRegexPredicates checks the simple case mappings and predicates
// against CPython 3.15.2 values for representative code points.
func TestUnicodeRegexPredicates(t *testing.T) {
	type c struct {
		cp        rune
		lower     rune
		upper     rune
		cased     bool
		decimal   bool
		alnum     bool
		space     bool
		linebreak bool
	}
	// The values below were measured on CPython 3.15.2 (_sre.unicode_tolower,
	// unicode_iscased and the UNI category opcodes).
	cases := []c{
		{'A', 'a', 'A', true, false, true, false, false},
		{'a', 'a', 'A', true, false, true, false, false},
		{0x130, 'i', 0x130, true, false, true, false, false},
		{0xdf, 0xdf, 'S', true, false, true, false, false},
		{0x1e9e, 0xdf, 0x1e9e, true, false, true, false, false},
		{0x0149, 0x0149, 0x2bc, true, false, true, false, false},
		{0x1e96, 0x1e96, 'H', true, false, true, false, false},
		{0xfb00, 0xfb00, 'F', true, false, true, false, false},
		{0x212a, 'k', 0x212a, true, false, true, false, false},
		{0x1fbe, 0x1fbe, 0x399, true, false, true, false, false},
		{0x345, 0x345, 0x399, true, false, false, false, false},
		{0x10400, 0x10428, 0x10400, true, false, true, false, false},
		{0xaa, 0xaa, 0xaa, false, false, true, false, false},
		{0xba, 0xba, 0xba, false, false, true, false, false},
		{0xb2, 0xb2, 0xb2, false, false, true, false, false},
		{'5', '5', '5', false, true, true, false, false},
		{0x660, 0x660, 0x660, false, true, true, false, false},
		{0x2160, 0x2170, 0x2160, true, false, true, false, false},
		{0x4e00, 0x4e00, 0x4e00, false, false, true, false, false},
		{0x1f600, 0x1f600, 0x1f600, false, false, false, false, false},
		{' ', ' ', ' ', false, false, false, true, false},
		{0x2028, 0x2028, 0x2028, false, false, false, true, true},
		{0x85, 0x85, 0x85, false, false, false, true, true},
		{0x1c, 0x1c, 0x1c, false, false, false, true, true},
		{0xfeff, 0xfeff, 0xfeff, false, false, false, false, false},
		{0x200b, 0x200b, 0x200b, false, false, false, false, false},
	}
	for _, tc := range cases {
		if got := pytypes.UnicodeToLower(tc.cp); got != tc.lower {
			t.Errorf("UnicodeToLower(%#x) = %#x, want %#x", tc.cp, got, tc.lower)
		}
		if got := pytypes.UnicodeToUpper(tc.cp); got != tc.upper {
			t.Errorf("UnicodeToUpper(%#x) = %#x, want %#x", tc.cp, got, tc.upper)
		}
		if got := pytypes.UnicodeIsCased(tc.cp); got != tc.cased {
			t.Errorf("UnicodeIsCased(%#x) = %v, want %v", tc.cp, got, tc.cased)
		}
		if got := pytypes.UnicodeIsDecimal(tc.cp); got != tc.decimal {
			t.Errorf("UnicodeIsDecimal(%#x) = %v, want %v", tc.cp, got, tc.decimal)
		}
		if got := pytypes.UnicodeIsAlnum(tc.cp); got != tc.alnum {
			t.Errorf("UnicodeIsAlnum(%#x) = %v, want %v", tc.cp, got, tc.alnum)
		}
		if got := pytypes.UnicodeIsSpace(tc.cp); got != tc.space {
			t.Errorf("UnicodeIsSpace(%#x) = %v, want %v", tc.cp, got, tc.space)
		}
		if got := pytypes.UnicodeIsLinebreak(tc.cp); got != tc.linebreak {
			t.Errorf("UnicodeIsLinebreak(%#x) = %v, want %v", tc.cp, got, tc.linebreak)
		}
	}
	// Out-of-range code points pass through unchanged and are not linebreaks.
	if pytypes.UnicodeToLower(0x110000) != 0x110000 || pytypes.UnicodeToUpper(0x110000) != 0x110000 {
		t.Error("out-of-range mapping changed the code point")
	}
	if pytypes.UnicodeIsCased(0x110000) || pytypes.UnicodeIsDecimal(0x110000) ||
		pytypes.UnicodeIsAlnum(0x110000) || pytypes.UnicodeIsSpace(0x110000) ||
		pytypes.UnicodeIsLinebreak(0x110000) {
		t.Error("out-of-range predicate returned true")
	}
	// Every linebreak code point is listed.
	for _, cp := range []rune{0x0a, 0x0b, 0x0c, 0x0d, 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029} {
		if !pytypes.UnicodeIsLinebreak(cp) {
			t.Errorf("UnicodeIsLinebreak(%#x) = false", cp)
		}
	}
}
