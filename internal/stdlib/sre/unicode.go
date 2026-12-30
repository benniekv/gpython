// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Character predicates, categories and position checks for the SRE engine.

package sre

import "github.com/go-python/gpython/internal/pytypes"

// asciiIsDigit reports whether ch is an ASCII decimal digit, matching
// CPython's SRE_IS_DIGIT macro.
func asciiIsDigit(ch uint32) bool {
	return ch >= '0' && ch <= '9'
}

// asciiIsSpace reports whether ch is an ASCII whitespace character, matching
// CPython's SRE_IS_SPACE macro (C isspace).
func asciiIsSpace(ch uint32) bool {
	switch ch {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}
	return false
}

// asciiIsAlnum reports whether ch is an ASCII letter or digit (C isalnum in
// the C locale).
func asciiIsAlnum(ch uint32) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

// asciiIsWord reports whether ch is an ASCII word character, matching
// CPython's SRE_IS_WORD macro.
func asciiIsWord(ch uint32) bool {
	return ch <= 'z' && (asciiIsAlnum(ch) || ch == '_')
}

// isLinebreak reports whether ch is the ASCII line break '\n', matching
// CPython's SRE_IS_LINEBREAK macro used by anchors and the ANY opcode.
func isLinebreak(ch uint32) bool {
	return ch == '\n'
}

// lowerASCII returns CPython's sre_lower_ascii: ASCII A-Z lowercased, every
// other character unchanged.
func lowerASCII(ch uint32) uint32 {
	if ch < 128 && ch >= 'A' && ch <= 'Z' {
		return ch + ('a' - 'A')
	}
	return ch
}

// upperASCII returns the ASCII uppercase mapping used by the locale helpers.
func upperASCII(ch uint32) uint32 {
	if ch < 128 && ch >= 'a' && ch <= 'z' {
		return ch - ('a' - 'A')
	}
	return ch
}

// lowerLocale returns CPython's sre_lower_locale for bytes and LOCALE
// patterns: C tolower on 0..255 and the value unchanged above 255.
func lowerLocale(ch uint32) uint32 {
	if ch < 256 {
		return lowerASCII(ch)
	}
	return ch
}

// upperLocale returns CPython's sre_upper_locale.
func upperLocale(ch uint32) uint32 {
	if ch < 256 {
		return upperASCII(ch)
	}
	return ch
}

// lowerUnicode returns CPython's sre_lower_unicode (simple lowercase map).
func lowerUnicode(ch uint32) uint32 {
	if ch > 0x10ffff {
		return ch
	}
	return uint32(pytypes.UnicodeToLower(rune(ch)))
}

// upperUnicode returns CPython's sre_upper_unicode (simple uppercase map).
func upperUnicode(ch uint32) uint32 {
	if ch > 0x10ffff {
		return ch
	}
	return uint32(pytypes.UnicodeToUpper(rune(ch)))
}

// localeIsWord reports whether ch is a word character in the C locale for
// bytes patterns (SRE_LOC_IS_WORD: isalnum on 0..255 plus underscore).
func localeIsWord(ch uint32) bool {
	if ch > 255 {
		return false
	}
	return asciiIsAlnum(ch) || ch == '_'
}

// unicodeIsWord reports whether ch is a Unicode word character
// (Py_UNICODE_ISALNUM plus underscore).
func unicodeIsWord(ch uint32) bool {
	if ch > 0x10ffff {
		return false
	}
	return pytypes.UnicodeIsAlnum(rune(ch)) || ch == '_'
}

// charLocIgnore reports whether the locale-lowercase or locale-uppercase
// form of ch equals the pattern character, matching char_loc_ignore in sre.c.
func charLocIgnore(pattern, ch uint32) bool {
	return ch == pattern || lowerLocale(ch) == pattern || upperLocale(ch) == pattern
}

// sreCategory implements sre_category for every SRE_CATEGORY_* value.
func sreCategory(category uint32, ch uint32) bool {
	switch category {
	case SRECategoryDigit:
		return asciiIsDigit(ch)
	case SRECategoryNotDigit:
		return !asciiIsDigit(ch)
	case SRECategorySpace:
		return asciiIsSpace(ch)
	case SRECategoryNotSpace:
		return !asciiIsSpace(ch)
	case SRECategoryWord:
		return asciiIsWord(ch)
	case SRECategoryNotWord:
		return !asciiIsWord(ch)
	case SRECategoryLinebreak:
		return isLinebreak(ch)
	case SRECategoryNotLinebreak:
		return !isLinebreak(ch)
	case SRECategoryLocWord:
		return localeIsWord(ch)
	case SRECategoryLocNotWord:
		return !localeIsWord(ch)
	case SRECategoryUniDigit:
		return ch <= 0x10ffff && pytypes.UnicodeIsDecimal(rune(ch))
	case SRECategoryUniNotDigit:
		return !(ch <= 0x10ffff && pytypes.UnicodeIsDecimal(rune(ch)))
	case SRECategoryUniSpace:
		return ch <= 0x10ffff && pytypes.UnicodeIsSpace(rune(ch))
	case SRECategoryUniNotSpace:
		return !(ch <= 0x10ffff && pytypes.UnicodeIsSpace(rune(ch)))
	case SRECategoryUniWord:
		return unicodeIsWord(ch)
	case SRECategoryUniNotWord:
		return !unicodeIsWord(ch)
	case SRECategoryUniLinebreak:
		return ch <= 0x10ffff && pytypes.UnicodeIsLinebreak(rune(ch))
	case SRECategoryUniNotLinebreak:
		return !(ch <= 0x10ffff && pytypes.UnicodeIsLinebreak(rune(ch)))
	}
	return false
}

// sreAt implements the SRE(at) position test. All positions are character
// offsets into state.chars, beginning is 0 and state.end is the clamped
// endpos.
func (st *sreState) sreAt(ptr int, at uint32) bool {
	switch at {
	case SREAtBeginning, SREAtBeginningString:
		return ptr == 0
	case SREAtBeginningLine:
		return ptr == 0 || isLinebreak(st.chars[ptr-1])
	case SREAtEnd:
		return (st.end-ptr == 1 && isLinebreak(st.chars[ptr])) || ptr == st.end
	case SREAtEndLine:
		return ptr == st.end || isLinebreak(st.chars[ptr])
	case SREAtEndString:
		return ptr == st.end
	case SREAtBoundary:
		that := ptr > 0 && asciiIsWord(st.chars[ptr-1])
		this := ptr < st.end && asciiIsWord(st.chars[ptr])
		return this != that
	case SREAtNonBoundary:
		that := ptr > 0 && asciiIsWord(st.chars[ptr-1])
		this := ptr < st.end && asciiIsWord(st.chars[ptr])
		return this == that
	case SREAtLocBoundary:
		that := ptr > 0 && localeIsWord(st.chars[ptr-1])
		this := ptr < st.end && localeIsWord(st.chars[ptr])
		return this != that
	case SREAtLocNonBoundary:
		that := ptr > 0 && localeIsWord(st.chars[ptr-1])
		this := ptr < st.end && localeIsWord(st.chars[ptr])
		return this == that
	case SREAtUniBoundary:
		that := ptr > 0 && unicodeIsWord(st.chars[ptr-1])
		this := ptr < st.end && unicodeIsWord(st.chars[ptr])
		return this != that
	case SREAtUniNonBoundary:
		that := ptr > 0 && unicodeIsWord(st.chars[ptr-1])
		this := ptr < st.end && unicodeIsWord(st.chars[ptr])
		return this == that
	}
	return false
}
