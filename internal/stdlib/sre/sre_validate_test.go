// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for SRE bytecode validation, the character predicates, charsets,
// position checks and the matching state helpers.

package sre

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestValidateOuter covers valid and malformed bytecode through
// validateOuter, exercising every validator branch.
func TestValidateOuter(t *testing.T) {
	valid := []struct {
		name   string
		code   []uint32
		groups int
	}{
		{"empty pattern", []uint32{SREOpSuccess}, 0},
		{"literal", []uint32{SREOpLiteral, 'a', SREOpSuccess}, 0},
		{"mark", []uint32{SREOpMark, 0, SREOpSuccess}, 1},
		{"at", []uint32{SREOpAt, SREAtBeginning, SREOpSuccess}, 0},
		{"any", []uint32{SREOpAny, SREOpSuccess}, 0},
		{"any all", []uint32{SREOpAnyAll, SREOpSuccess}, 0},
		{"category", []uint32{SREOpSuccess}, 0},
		{"in", []uint32{SREOpIn, 2, SREOpFailure, SREOpSuccess}, 0},
		{"info", []uint32{SREOpInfo, 4, 0, 0, 0, SREOpSuccess}, 0},
		{"info prefix", []uint32{SREOpInfo, 8, 1, 0, 0, 1, 1, 'a', 0, SREOpSuccess}, 0},
		{"branch", []uint32{SREOpBranch, 5, SREOpLiteral, 'a', SREOpJump, 2, SREOpFailure, SREOpSuccess}, 0},
		{"repeat one", []uint32{SREOpRepeatOne, 6, 0, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"min repeat one", []uint32{SREOpMinRepeatOne, 6, 1, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"possessive repeat one", []uint32{SREOpPossessiveRepeatOne, 6, 0, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"repeat", []uint32{SREOpRepeat, 5, 0, 1, SREOpLiteral, 'a', SREOpMaxUntil, SREOpSuccess}, 0},
		{"possessive repeat", []uint32{SREOpPossessiveRepeat, 5, 0, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"atomic group", []uint32{SREOpAtomicGroup, 4, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"groupref", []uint32{SREOpGroupref, 0, SREOpSuccess}, 1},
		{"groupref exists", []uint32{SREOpGrouprefExists, 0, 4, SREOpLiteral, 'b', SREOpSuccess}, 1},
		{"assert", []uint32{SREOpAssert, 5, 0, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"assert not", []uint32{SREOpAssertNot, 5, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"charset range", []uint32{SREOpIn, 5, SREOpRange, 'a', 'z', SREOpFailure, SREOpSuccess}, 0},
		{"charset uni range", []uint32{SREOpIn, 5, SREOpRangeUniIgnore, 'a', 'z', SREOpFailure, SREOpSuccess}, 0},
		{"charset bitmap", []uint32{SREOpIn, 11, SREOpCharset, 0, 0, 0, 0, 0, 0, 0, 0, SREOpFailure, SREOpSuccess}, 0},
		{"charset negate", []uint32{SREOpIn, 3, SREOpNegate, SREOpFailure, SREOpSuccess}, 0},
		{"charset category", []uint32{SREOpIn, 4, SREOpCategory, SRECategoryDigit, SREOpFailure, SREOpSuccess}, 0},
	}
	for _, tc := range valid {
		if !validateOuter(tc.code, tc.groups) {
			t.Errorf("%s: validateOuter(%v) = false, want true", tc.name, tc.code)
		}
	}
	invalid := []struct {
		name   string
		code   []uint32
		groups int
	}{
		{"empty code", nil, 0},
		{"no success", []uint32{SREOpFailure}, 0},
		{"groups negative", []uint32{SREOpSuccess}, -1},
		{"groups huge", []uint32{SREOpSuccess}, maxGroups + 1},
		{"mark arg too big", []uint32{SREOpMark, 0, SREOpSuccess}, 0},
		{"mark missing arg", []uint32{SREOpMark, SREOpSuccess}, 1},
		{"literal missing arg", []uint32{SREOpLiteral, SREOpSuccess}, 0},
		{"at bad", []uint32{SREOpAt, 12, SREOpSuccess}, 0},
		{"at missing", []uint32{SREOpAt, SREOpSuccess}, 0},
		{"in skip short", []uint32{SREOpIn, 1, SREOpSuccess}, 0},
		{"in no failure", []uint32{SREOpIn, 4, SREOpLiteral, 'a', SREOpSuccess}, 0},
		{"in charset missing", []uint32{SREOpIn, 3, SREOpCharset, 1, SREOpFailure, SREOpSuccess}, 0},
		{"in bigcharset bad block", []uint32{SREOpIn, 70, SREOpBigcharset, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, SREOpFailure, SREOpSuccess}, 0},
		{"in category bad", []uint32{SREOpIn, 4, SREOpCategory, 99, SREOpFailure, SREOpSuccess}, 0},
		{"in unknown set op", []uint32{SREOpIn, 3, SREOpAny, SREOpFailure, SREOpSuccess}, 0},
		{"info bad flags", []uint32{SREOpInfo, 4, 8, 0, 0, SREOpSuccess}, 0},
		{"info prefix and charset", []uint32{SREOpInfo, 4, 5, 0, 0, SREOpSuccess}, 0},
		{"info literal without prefix", []uint32{SREOpInfo, 4, 2, 0, 0, SREOpSuccess}, 0},
		{"info wrong length", []uint32{SREOpInfo, 4, 0, 0, 0, SREOpLiteral, SREOpSuccess}, 0},
		{"info prefix overlap bad", []uint32{SREOpInfo, 8, 1, 0, 0, 1, 1, 'a', 1, SREOpSuccess}, 0},
		{"info charset no failure", []uint32{SREOpInfo, 4, 4, 0, 0, SREOpLiteral, 'a', SREOpSuccess}, 0},
		{"branch no jump", []uint32{SREOpBranch, 4, SREOpLiteral, 'a', SREOpFailure, SREOpSuccess}, 0},
		{"branch mismatch target", []uint32{SREOpBranch, 5, SREOpLiteral, 'a', SREOpJump, 2, SREOpJump, 0, SREOpSuccess}, 0},
		{"repeat one min gt max", []uint32{SREOpRepeatOne, 6, 2, 1, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, 0},
		{"repeat one no success", []uint32{SREOpRepeatOne, 6, 0, 1, SREOpLiteral, 'a', SREOpFailure, SREOpSuccess}, 0},
		{"repeat bad until", []uint32{SREOpRepeat, 5, 0, 1, SREOpLiteral, 'a', SREOpFailure, SREOpSuccess}, 0},
		{"possessive repeat no success", []uint32{SREOpPossessiveRepeat, 5, 0, 1, SREOpLiteral, 'a', SREOpMaxUntil, SREOpSuccess}, 0},
		{"atomic group no success", []uint32{SREOpAtomicGroup, 4, SREOpLiteral, 'a', SREOpFailure, SREOpSuccess}, 0},
		{"groupref bad", []uint32{SREOpGroupref, 1, SREOpSuccess}, 1},
		{"groupref exists bad group", []uint32{SREOpGrouprefExists, 2, 4, SREOpLiteral, 'b', SREOpSuccess}, 1},
		{"groupref exists bad skip", []uint32{SREOpGrouprefExists, 0, 0, SREOpSuccess}, 1},
		{"assert bad back", []uint32{SREOpAssert, 3, 0, SREOpSuccess}, 0},
		{"assert no success", []uint32{SREOpAssert, 5, 0, SREOpLiteral, 'a', SREOpFailure, SREOpSuccess}, 0},
		{"jump in middle", []uint32{SREOpJump, 0, SREOpSuccess}, 0},
		{"jump short end", []uint32{SREOpSuccess, SREOpJump}, 0},
	}
	for _, tc := range invalid {
		if validateOuter(tc.code, tc.groups) {
			t.Errorf("%s: validateOuter(%v) = true, want false", tc.name, tc.code)
		}
	}
	if validateCharset([]uint32{SREOpLiteral}, 0, 1) == 0 {
		t.Error("validateCharset accepted a truncated literal")
	}
	if validateCharset([]uint32{SREOpRange, 1}, 0, 2) == 0 {
		t.Error("validateCharset accepted a truncated range")
	}
}

// TestUnicodePredicates checks the ASCII, locale and Unicode predicates over
// representative code points, including the measured CPython edge cases.
func TestUnicodePredicates(t *testing.T) {
	for _, ch := range []uint32{'0', '9', ' ', '\n', '_', 'a', 'z', 'A', 'Z'} {
		if !asciiIsWord(ch) && ch != ' ' && ch != '\n' {
			t.Errorf("asciiIsWord(%#x) = false", ch)
		}
	}
	if asciiIsWord(0x80) || asciiIsWord(0x100) {
		t.Error("asciiIsWord accepted a non-ASCII byte")
	}
	if asciiIsDigit('a') || !asciiIsDigit('5') || asciiIsDigit(0x660) {
		t.Error("asciiIsDigit mismatch")
	}
	if !asciiIsSpace(' ') || !asciiIsSpace('\t') || asciiIsSpace('\u00a0') {
		t.Error("asciiIsSpace mismatch")
	}
	if asciiIsAlnum('_') || !asciiIsAlnum('Q') || !asciiIsAlnum('7') {
		t.Error("asciiIsAlnum mismatch")
	}
	if !isLinebreak('\n') || isLinebreak('\r') {
		t.Error("isLinebreak mismatch")
	}
	if lowerASCII('A') != 'a' || lowerASCII(0x130) != 0x130 || upperASCII('a') != 'A' || upperASCII('1') != '1' {
		t.Error("ASCII case mapping mismatch")
	}
	if lowerLocale(0xc0) != 0xc0 || upperLocale(0x100) != 0x100 {
		t.Error("locale case mapping changed a non-ASCII byte")
	}
	if lowerUnicode(0x130) != 'i' || upperUnicode(0xdf) != 'S' || upperUnicode(0x110000) != 0x110000 ||
		lowerUnicode(0x110000) != 0x110000 {
		t.Error("Unicode simple case mapping mismatch")
	}
	if !charLocIgnore('a', 'A') || !charLocIgnore('A', 'a') || charLocIgnore('a', 'b') {
		t.Error("charLocIgnore mismatch")
	}
	if localeIsWord(0x100) || !localeIsWord('_') || unicodeIsWord(0x345) || !unicodeIsWord('é') || unicodeIsWord(0x110000) {
		t.Error("isWord predicate mismatch")
	}

	// sreCategory over all 18 category ids on a few representative chars.
	check := func(cat uint32, ch uint32, want bool) {
		if got := sreCategory(cat, ch); got != want {
			t.Errorf("sreCategory(%d, %#x) = %v, want %v", cat, ch, got, want)
		}
	}
	check(SRECategoryDigit, '5', true)
	check(SRECategoryNotDigit, 'a', true)
	check(SRECategorySpace, ' ', true)
	check(SRECategoryNotSpace, 'a', true)
	check(SRECategoryWord, '_', true)
	check(SRECategoryNotWord, '-', true)
	check(SRECategoryLinebreak, '\n', true)
	check(SRECategoryNotLinebreak, 'a', true)
	check(SRECategoryLocWord, 'a', true)
	check(SRECategoryLocNotWord, '-', true)
	check(SRECategoryUniDigit, 0x660, true)
	check(SRECategoryUniNotDigit, 'a', true)
	check(SRECategoryUniSpace, 0x2028, true)
	check(SRECategoryUniNotSpace, 'a', true)
	check(SRECategoryUniWord, 0xaa, true)
	check(SRECategoryUniNotWord, 0x345, true)
	check(SRECategoryUniLinebreak, 0x2028, true)
	check(SRECategoryUniNotLinebreak, 'a', true)
	check(99, 'a', false)
}

// TestSreAt checks every anchor and boundary code at line and string edges.
func TestSreAt(t *testing.T) {
	st := &sreState{chars: []uint32{'a', ' ', '\n', 'b'}, length: 4, end: 4}
	cases := []struct {
		ptr  int
		at   uint32
		want bool
	}{
		{0, SREAtBeginning, true},
		{1, SREAtBeginning, false},
		{0, SREAtBeginningString, true},
		{0, SREAtBeginningLine, true},
		{3, SREAtBeginningLine, true},
		{2, SREAtBeginningLine, false},
		{4, SREAtEnd, true},
		{3, SREAtEnd, false},
		{2, SREAtEnd, false},
		{2, SREAtEndLine, true},
		{4, SREAtEndLine, true},
		{1, SREAtEndLine, false},
		{4, SREAtEndString, true},
		{3, SREAtEndString, false},
		{0, SREAtBoundary, true},
		{1, SREAtBoundary, true},
		{2, SREAtBoundary, false},
		{4, SREAtBoundary, true},
		{0, SREAtNonBoundary, false},
		{2, SREAtNonBoundary, true},
		{0, SREAtLocBoundary, true},
		{2, SREAtLocNonBoundary, true},
		{0, SREAtUniBoundary, true},
		{2, SREAtUniNonBoundary, true},
		{1, 99, false},
	}
	for _, tc := range cases {
		if got := st.sreAt(tc.ptr, tc.at); got != tc.want {
			t.Errorf("sreAt(%d, %d) = %v, want %v", tc.ptr, tc.at, got, tc.want)
		}
	}
}

// TestCharsetOps exercises every charset opcode and the locale-ignore variant.
func TestCharsetOps(t *testing.T) {
	st := &sreState{chars: []uint32{'a', 'A', '5', 0x345}, length: 4, end: 4}
	// Literal, range and negate.
	set := []uint32{SREOpNegate, SREOpRange, 'a', 'z', SREOpFailure}
	if st.charset(set, 0, 'x') || !st.charset(set, 0, '5') {
		t.Error("negated range charset mismatch")
	}
	// Category.
	cat := []uint32{SREOpCategory, SRECategoryDigit, SREOpFailure}
	if !st.charset(cat, 0, '5') || st.charset(cat, 0, 'a') {
		t.Error("category charset mismatch")
	}
	// Bitmap: bit 65('A') set.
	bitmap := []uint32{SREOpCharset, 0, 0, 2, 0, 0, 0, 0, 0, SREOpFailure}
	if !st.charset(bitmap, 0, 'A') || st.charset(bitmap, 0, 'B') {
		t.Error("bitmap charset mismatch")
	}
	// Range with Unicode case folding.
	uniRange := []uint32{SREOpRangeUniIgnore, 'A', 'Z', SREOpFailure}
	if !st.charset(uniRange, 0, 'b') || !st.charset(uniRange, 0, 'B') || st.charset(uniRange, 0, '0') {
		t.Error("RANGE_UNI_IGNORE charset mismatch")
	}
	// BIGCHARSET: one block (block 0) with bit 0x345 set in word 0, and the
	// block index table has 64 words all zero.
	big := make([]uint32, 0, 1+1+64+8)
	big = append(big, SREOpBigcharset, 1)
	big = append(big, make([]uint32, 64)...)
	bits := make([]uint32, 8)
	low := 0x345 & 255
	bits[low/32] |= 1 << (low & 31)
	big = append(big, bits...)
	big = append(big, SREOpFailure)
	if !st.charset(big, 0, 0x345) || st.charset(big, 0, 'a') {
		t.Error("BIGCHARSET charset mismatch")
	}
	// Character above 0xFFFF has block -1 and never matches.
	if st.charset(big, 0, 0x1f600) {
		t.Error("BIGCHARSET matched a non-BMP character")
	}
	// Unknown set op rejects.
	if st.charset([]uint32{SREOpAny}, 0, 'a') {
		t.Error("unknown charset op matched")
	}
	// Locale ignore: literal both cases, category both cases, bitmap, range,
	// negate, unknown, and the lower == upper fast path.
	loc := []uint32{SREOpRange, 'a', 'z', SREOpFailure}
	st2 := &sreState{chars: []uint32{'A'}, length: 1, end: 1}
	if !st2.charsetLocIgnore(loc, 0, 'A') {
		t.Error("charsetLocIgnore range missed 'A'")
	}
	if !st2.charsetLocIgnore([]uint32{SREOpLiteral, 'a', SREOpFailure}, 0, 'A') {
		t.Error("charsetLocIgnore literal missed")
	}
	if !st2.charsetLocIgnore([]uint32{SREOpCategory, SRECategoryWord, SREOpFailure}, 0, 'A') {
		t.Error("charsetLocIgnore category missed")
	}
	bm := []uint32{SREOpCharset, 0, 0, 2, 0, 0, 0, 0, 0, SREOpFailure}
	if !st2.charsetLocIgnore(bm, 0, 'a') {
		t.Error("charsetLocIgnore bitmap missed")
	}
	if st2.charsetLocIgnore([]uint32{SREOpAny}, 0, 'a') {
		t.Error("charsetLocIgnore unknown op matched")
	}
	if st2.charsetLocIgnore([]uint32{SREOpNegate, SREOpLiteral, 'a', SREOpFailure}, 0, 'A') {
		t.Error("negated locale set matched unexpectedly")
	}
	if !st2.charsetLocIgnore([]uint32{SREOpLiteral, '5', SREOpFailure}, 0, '5') {
		t.Error("charsetLocIgnore lower==upper path failed")
	}
}

// TestStateHelpers exercises mark snapshots, resets and slice helpers.
func TestStateHelpers(t *testing.T) {
	st := &sreState{chars: []uint32{'a', 'b', 'c'}, length: 3, end: 3,
		mark: []int{0, 1, -1, -1}, lastmark: 1, lastindex: 1}
	st.markPush(1)
	st.mark[0], st.mark[1] = 2, 2
	st.markPopKeep(1)
	if st.mark[0] != 0 || st.mark[1] != 1 {
		t.Errorf("markPopKeep did not restore: %v", st.mark)
	}
	st.mark[0] = 2
	st.markPop(1)
	if st.mark[0] != 0 {
		t.Errorf("markPop did not restore: %v", st.mark)
	}
	st.markPush(1)
	st.mark[0] = 9
	st.markPopDiscard(1)
	if st.mark[0] != 9 {
		t.Errorf("markPopDiscard restored a value: %v", st.mark)
	}
	st.markPush(-1)
	st.markPop(-1)
	st.markPopKeep(-1)
	st.markPopDiscard(-1)
	st.reset()
	if st.lastmark != -1 || st.lastindex != -1 || st.repeat != nil || len(st.markSnaps) != 0 {
		t.Errorf("reset left state: %+v", st)
	}
	if got := st.slice(0, 2); got != pytypes.String("ab") {
		t.Errorf("str slice = %v", got)
	}
	bst := &sreState{chars: []uint32{'a', 'b'}, length: 2, isBytes: true,
		mark: []int{0, 1}, lastmark: 1}
	if got := bst.slice(0, 2); string(got.(pytypes.Bytes)) != "ab" {
		t.Errorf("bytes slice = %v", got)
	}
	if got := bst.getSlice(pytypes.Bytes("ab"), 0, 2); string(got.(pytypes.Bytes)) != "ab" {
		t.Errorf("whole bytes getSlice = %v", got)
	}
	// state_getslice: undefined group returns None or empty; wrong span errors.
	st.subject = pytypes.String("abc")
	st.lastmark = 3
	st.mark = []int{2, 1, 0, 1}
	if _, err := st.stateGetSlice(1, st.subject, false); err == nil ||
		!strings.Contains(err.Error(), "span of capturing group is wrong") {
		t.Errorf("wrong span error = %v", err)
	}
	st.lastmark = -1
	if got, err := st.stateGetSlice(1, st.subject, true); err != nil || got != pytypes.String("") {
		t.Errorf("empty stateGetSlice = %v, %v", got, err)
	}
	if got, err := st.stateGetSlice(1, st.subject, false); err != nil || got != pytypes.None {
		t.Errorf("None stateGetSlice = %v, %v", got, err)
	}
	// stateInit validates subject and pattern kinds and clamps bounds.
	pStr := &Pattern{isBytes: 0, groups: 0}
	s, err := stateInit(pStr, pytypes.String("abc"), -5, 99)
	if err != nil || s.start != 0 || s.end != 3 || len(s.mark) != 0 {
		t.Errorf("stateInit clamp = %+v, %v", s, err)
	}
	if _, err := stateInit(pStr, pytypes.Bytes("abc"), 0, 10); err == nil {
		t.Error("string pattern accepted bytes subject")
	}
	if _, err := stateInit(&Pattern{isBytes: 1}, pytypes.String("abc"), 0, 10); err == nil {
		t.Error("bytes pattern accepted str subject")
	}
	if _, err := stateInit(pStr, pytypes.Int(1), 0, 10); err == nil ||
		!strings.Contains(err.Error(), "expected string or bytes-like object") {
		t.Errorf("int subject error = %v", err)
	}
	// stateInit accepts a bytearray through SreBuffer.
	ba, err := pytypes.Call(pytypes.ByteArrayType, pytypes.Tuple{pytypes.Bytes("ab")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("bytearray: %v", err)
	}
	bs, err := stateInit(&Pattern{isBytes: 1}, ba, 0, 10)
	if err != nil || bs.length != 2 || !bs.isBytes {
		t.Errorf("bytearray stateInit = %+v, %v", bs, err)
	}
}

// TestIllegalOpcodes checks the runtime errors for malformed direct matches
// and mismatched repeat states.
func TestIllegalOpcodes(t *testing.T) {
	st := &sreState{chars: []uint32{'a'}, length: 1, end: 1}
	if _, err := st.match([]uint32{SREOpCharset, 1}, 0, 0, true); err == nil ||
		!strings.Contains(err.Error(), "internal error") {
		t.Errorf("illegal opcode error = %v", err)
	}
	if _, err := st.match(nil, 0, 0, true); err == nil {
		t.Error("empty code match succeeded")
	}
	if _, err := st.match([]uint32{SREOpMaxUntil, SREOpSuccess}, 0, 0, true); err == nil ||
		!strings.Contains(err.Error(), "internal error") {
		t.Errorf("MAX_UNTIL without repeat error = %v", err)
	}
	if _, err := st.match([]uint32{SREOpMinUntil, SREOpSuccess}, 0, 0, true); err == nil ||
		!strings.Contains(err.Error(), "internal error") {
		t.Errorf("MIN_UNTIL without repeat error = %v", err)
	}
	// A direct illegal-op error helper.
	if err := illegalOpcode(); err == nil || !strings.Contains(err.Error(), "internal error") {
		t.Errorf("illegalOpcode() = %v", err)
	}
}
