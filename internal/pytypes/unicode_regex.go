// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unicode predicate helpers used by the _sre accelerator.
//
// CPython's Modules/_sre/sre.c uses the Py_UNICODE_* macros from
// Include/cpython/unicodeobject.h, which are backed by the interpreter's
// Unicode databases. gpython keeps the str predicate tables in this package,
// so the regex accelerator reads them through these exported wrappers instead
// of duplicating the generated data.

package pytypes

import "unicode"

// UnicodeToLower returns CPython's simple lowercase mapping of r, the value
// _sre.unicode_tolower and sre_lower_unicode use.
func UnicodeToLower(r rune) rune {
	return unicode.ToLower(r)
}

// UnicodeToUpper returns CPython's simple uppercase mapping of r, the value
// sre_upper_unicode uses for RANGE_UNI_IGNORE charsets and _sre's
// unicode_iscased check.
//
// CPython's Unicode table maps a code point whose full uppercase is
// multi-character (the upperSpecial entries, e.g. U+00DF to "SS") to the
// first code point of that mapping; Go's unicode.ToUpper returns r unchanged
// for those, so the first rune of upperSpecial is used here.
func UnicodeToUpper(r rune) rune {
	if s, ok := upperSpecial[r]; ok {
		for _, rr := range s {
			return rr
		}
	}
	return unicode.ToUpper(r)
}

// UnicodeIsCased reports whether r has a case mapping, matching CPython's
// _sre.unicode_iscased (r differs from its simple lower or upper mapping).
func UnicodeIsCased(r rune) bool {
	return r != UnicodeToLower(r) || r != UnicodeToUpper(r)
}

// UnicodeIsDecimal reports whether r is a Unicode decimal digit (Nd),
// matching Py_UNICODE_ISDECIMAL and _sre's UNI_DIGIT category.
func UnicodeIsDecimal(r rune) bool {
	return unicode.IsDigit(r)
}

// UnicodeIsAlnum reports whether r is a Unicode alphanumeric character,
// matching Py_UNICODE_ISALNUM: a letter, decimal digit, digit or numeric
// character.
func UnicodeIsAlnum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || isDigitRune(r) || isNumericRune(r)
}

// UnicodeIsSpace reports whether r is Unicode whitespace, matching
// Py_UNICODE_ISSPACE (str.isspace).
func UnicodeIsSpace(r rune) bool {
	return isSpaceRune(r)
}

// UnicodeIsLinebreak reports whether r is a Unicode line break for
// Py_UNICODE_ISLINEBREAK (U+000A..U+000D, U+001C..U+001E, U+0085, U+2028 and
// U+2029), measured against _sre's UNI_LINEBREAK category on CPython 3.15.2.
func UnicodeIsLinebreak(r rune) bool {
	switch r {
	case 0x0a, 0x0b, 0x0c, 0x0d, 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}
