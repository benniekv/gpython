// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Internal unit tests for the unicodedata database, name, normalization and
// grapheme helpers.

package unicodedata

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestDatabaseLookups checks the record, type, old-version and decomposition
// index lookups and the numeric map.
func TestDatabaseLookups(t *testing.T) {
	if got := CategoryNames[getRecord('A').Category]; got != "Lu" {
		t.Errorf("category(A) = %q, want Lu", got)
	}
	if got := getRecord(0x110000); got != DatabaseRecords[0] {
		t.Errorf("record(0x110000) = %+v, want default", got)
	}
	tr := getTypeRecord('0')
	if tr.Flags&decimalMask == 0 || tr.Decimal != 0 {
		t.Errorf("type(0) = %+v, want decimal 0", tr)
	}
	if v, ok := numericValueForCode(0xbd); !ok || v != 0.5 {
		t.Errorf("numeric(0xbd) = %v, %v, want 0.5", v, ok)
	}
	if _, ok := numericValueForCode('A'); ok {
		t.Error("numeric('A') unexpectedly present")
	}
	old := getOldRecord(0x20ac)
	if old.Category != 255 {
		t.Errorf("old record for U+20AC category = %d, want 255 (unchanged)", old.Category)
	}
	if old := getOldRecord(0x1f600); old.Category != 0 {
		t.Errorf("old record for U+1F600 category = %d, want 0 (unassigned in 3.2)", old.Category)
	}
	index, prefix, count := getDecompRecord(false, 0xe9)
	if prefix != 0 || count != 2 || DecompData[index] != 0x65 || DecompData[index+1] != 0x301 {
		t.Errorf("decomp(e9) = index %d prefix %d count %d", index, prefix, count)
	}
	if _, _, count := getDecompRecord(true, 0x20ac); count != 0 {
		t.Errorf("old unassigned decomposition count = %d, want 0", count)
	}
	if f := findNfcIndex(CompFirstRanges, 'A'); f < 0 {
		t.Error("findNfcIndex(A) = -1")
	}
	if f := findNfcIndex(CompFirstRanges, 0x10ffff); f != -1 {
		t.Errorf("findNfcIndex(10ffff) = %d, want -1", f)
	}
	if CompTotalLast != 72 {
		t.Errorf("CompTotalLast = %d, want 72", CompTotalLast)
	}
}

// TestNameHelpers checks the name lookup helpers, aliases, named sequences
// and error texts.
func TestNameHelpers(t *testing.T) {
	cases := []struct {
		cp   int
		old  bool
		want string
		ok   bool
	}{
		{'A', false, "LATIN CAPITAL LETTER A", true},
		{0xac00, false, "HANGUL SYLLABLE GA", true},
		{0x4e2d, false, "CJK UNIFIED IDEOGRAPH-4E2D", true},
		{0xf0000, false, "", false},
		{0x110000, false, "", false},
		{0x20ac, true, "EURO SIGN", true},
		{0xd7ff, false, "", false},
	}
	for _, tc := range cases {
		got, ok := getUcName(tc.old, tc.cp)
		if got != tc.want || ok != tc.ok {
			t.Errorf("getUcName(%v, %#x) = %q, %v; want %q, %v", tc.old, tc.cp, got, ok, tc.want, tc.ok)
		}
	}
	if !isAlias(NameAliasesStart) || isAlias(NameAliasesEnd) {
		t.Error("isAlias range wrong")
	}
	if !isNamedSeq(NamedSequencesStart) || isNamedSeq(NamedSequencesEnd) {
		t.Error("isNamedSeq range wrong")
	}
	if findPrefixID(0xac00) != 0 || findPrefixID(0x4e2d) != 1 || findPrefixID(0) != -1 {
		t.Error("findPrefixID wrong")
	}
	if asciiUpperByte('a') != 'A' || asciiUpperByte('1') != '1' {
		t.Error("asciiUpperByte wrong")
	}
	if !asciiHasPrefixFold("latin capital letter a", "LATIN ") || asciiHasPrefixFold("la", "LATIN ") {
		t.Error("asciiHasPrefixFold wrong")
	}

	got, ok := getCode("latin capital letter a")
	if !ok || got != 'A' {
		t.Errorf("getCode lower = %q, %v", got, ok)
	}
	for _, name := range []string{"HANGUL SYLLABLE GA", "CJK UNIFIED IDEOGRAPH-4E00", "TANGUT IDEOGRAPH-17000"} {
		code, ok := getCode(name)
		if !ok {
			t.Errorf("getCode(%q) failed", name)
			continue
		}
		back, ok := getUcName(false, int(code))
		if !ok || back != name {
			t.Errorf("round trip %q = %q, %v", name, back, ok)
		}
	}
	if _, ok := getCode("HANGUL SYLLABLE ZZ"); ok {
		t.Error("getCode accepted a bad Hangul syllable")
	}
	if _, ok := getCode("CJK UNIFIED IDEOGRAPH-0000"); ok {
		t.Error("getCode accepted a leading-zero hex suffix")
	}
	if _, ok := getCode("NOT A NAME"); ok {
		t.Error("getCode accepted a missing name")
	}
	if v := parseHexCode("4E00"); v != 0x4e00 {
		t.Errorf("parseHexCode = %#x", v)
	}
	if v := parseHexCode("abc"); v != -1 {
		t.Errorf("parseHexCode short = %v, want -1", v)
	}
	if v := parseHexCode("110000"); v != -1 {
		t.Errorf("parseHexCode out of range = %v, want -1", v)
	}
	if l, pos := findSyllable("GA", hangulLCount, 0); l != 1 || pos != 0 {
		t.Errorf("findSyllable = %d, %d", l, pos)
	}

	if name, err := lookupName(false, "NULL"); err != nil || name != "\x00" {
		t.Errorf("lookupName(NULL) = %q, %v", name, err)
	}
	if name, err := lookupName(false, "KEYCAP DIGIT ZERO"); err != nil || name != "0\ufe0f\u20e3" {
		t.Errorf("lookupName(named seq) = %q, %v", name, err)
	}
	if _, err := lookupName(false, "NOT A NAME"); !pytypes.IsException(pytypes.KeyError, err) {
		t.Errorf("lookupName bad = %v, want KeyError", err)
	}
	if _, err := lookupName(false, string(make([]byte, NameMaxLen+1))); !pytypes.IsException(pytypes.KeyError, err) {
		t.Errorf("lookupName long = %v, want KeyError", err)
	}
	if _, err := lookupName(true, "NULL"); !pytypes.IsException(pytypes.KeyError, err) {
		t.Errorf("lookupName old alias = %v, want KeyError", err)
	}
	if got := lookupDawgPacked([]byte("LATIN CAPITAL LETTER A")); got < 0 {
		t.Errorf("lookupDawgPacked = %d", got)
	}
	if got := lookupDawgPacked([]byte("NOT A NAME")); got != -1 {
		t.Errorf("lookupDawgPacked missing = %d, want -1", got)
	}
	if got := dawgNodeDescendantCount(0); got == 0 {
		t.Error("dawgNodeDescendantCount(0) = 0")
	}
	if s, ok := inverseDawgLookup(4, 0); ok {
		t.Errorf("inverseDawgLookup small buffer succeeded with %q", s)
	}
}

// TestNormalizationHelpers checks the normalization forms, quick check and
// old-version normalization paths.
func TestNormalizationHelpers(t *testing.T) {
	if !isASCII([]rune("abc")) || isASCII([]rune("é")) {
		t.Error("isASCII wrong")
	}
	if !runesEqual([]rune("ab"), []rune("ab")) || runesEqual([]rune("ab"), []rune("a")) || runesEqual([]rune("a"), []rune("b")) {
		t.Error("runesEqual wrong")
	}
	cases := []struct {
		form  string
		input string
		want  string
	}{
		{"NFD", "\u00e9", "e\u0301"},
		{"NFC", "e\u0301", "\u00e9"},
		{"NFKD", "\ufb01", "fi"},
		{"NFKC", "fi", "fi"},
		{"NFKC", "\u212b", "\u00c5"},
		{"NFD", "\uac00", "\u1100\u1161"},
		{"NFC", "\u1100\u1161", "\uac00"},
	}
	for _, tc := range cases {
		got, err := normalizeForm(false, tc.form, []rune(tc.input))
		if err != nil || string(got) != tc.want {
			t.Errorf("normalizeForm(%s, %q) = %q, %v; want %q", tc.form, tc.input, string(got), err, tc.want)
		}
	}
	if _, err := normalizeForm(false, "BAD", []rune("a")); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("normalizeForm bad form = %v, want ValueError", err)
	}
	if got, err := normalizeForm(false, "BAD", nil); err != nil || len(got) != 0 {
		t.Errorf("normalizeForm empty = %q, %v", string(got), err)
	}
	if ok, err := isNormalizedForm(false, "NFC", []rune("é")); err != nil || !ok {
		t.Errorf("isNormalizedForm NFC = %v, %v", ok, err)
	}
	if ok, err := isNormalizedForm(false, "NFC", []rune("e\u0301")); err != nil || ok {
		t.Errorf("isNormalizedForm decomposed = %v, %v", ok, err)
	}
	if ok, err := isNormalizedForm(false, "BAD", nil); err != nil || !ok {
		t.Errorf("isNormalizedForm empty bad = %v, %v", ok, err)
	}
	if _, err := isNormalizedForm(false, "BAD", []rune("a")); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("isNormalizedForm bad form = %v, want ValueError", err)
	}
	if got := isNormalizedQuickcheck(false, []rune("abc"), true, false, false); got != quickYes {
		t.Errorf("quickcheck ascii = %d, want YES", got)
	}
	if got := isNormalizedQuickcheck(true, []rune("é"), false, false, false); got != quickMaybe {
		t.Errorf("quickcheck old = %d, want MAYBE", got)
	}
	if got, err := normalizeForm(true, "NFD", []rune("\u00e9")); err != nil || string(got) != "e\u0301" {
		t.Errorf("normalizeForm old = %q, %v", string(got), err)
	}
	if got := nfdNfkd(false, []rune("\u1e9b\u0323"), false); string(got) != "ſ\u0323\u0307" {
		t.Errorf("nfdNfkd combining order = %q", string(got))
	}
}

// TestGraphemeHelpers checks the grapheme state helpers and Segment methods.
func TestGraphemeHelpers(t *testing.T) {
	if updateExtPictState(extPictZWJ, GCBOther, true) != extPictMatched {
		t.Error("updateExtPictState ext_pict after ZWJ wrong")
	}
	if updateExtPictState(extPictStarted, GCBExtend, false) != extPictStarted {
		t.Error("updateExtPictState Extend wrong")
	}
	if updateExtPictState(extPictStarted, GCBZwj, false) != extPictZWJ {
		t.Error("updateExtPictState ZWJ wrong")
	}
	if updateExtPictState(extPictStarted, GCBOther, false) != extPictInit {
		t.Error("updateExtPictState reset wrong")
	}
	if updateInCBState(incbInit, InCBConsonant) != incbStarted ||
		updateInCBState(incbLinker, InCBConsonant) != incbMatched ||
		updateInCBState(incbLinker, InCBExtend) != incbLinker ||
		updateInCBState(incbStarted, InCBExtend) != incbStarted ||
		updateInCBState(incbStarted, InCBLinker) != incbLinker ||
		updateInCBState(incbStarted, InCBNone) != incbInit {
		t.Error("updateInCBState wrong")
	}
	if !updateRIFlag(false, GCBRegionalIndicator) || updateRIFlag(true, GCBOther) {
		t.Error("updateRIFlag wrong")
	}
	if graphemeBreak(GCBCr, GCBLf, extPictInit, false, incbInit) {
		t.Error("CR LF should not break")
	}
	if !graphemeBreak(GCBControl, GCBOther, extPictInit, false, incbInit) {
		t.Error("Control should break")
	}
	if graphemeBreak(GCBL, GCBV, extPictInit, false, incbInit) {
		t.Error("L V should not break")
	}
	if !graphemeBreak(GCBRegionalIndicator, GCBRegionalIndicator, extPictInit, true, incbInit) {
		t.Error("odd RI should break")
	}
	if graphemeBreak(GCBPrepend, GCBOther, extPictInit, false, incbInit) {
		t.Error("Prepend should not break")
	}

	it := &graphemeBreakIterator{runes: []rune("e\u0301a"), start: 0, pos: 0, end: 3}
	seg, err := it.M__next__()
	if err != nil {
		t.Fatalf("iterator next failed: %v", err)
	}
	s := seg.(*segment)
	if s.start != 0 || s.end != 2 {
		t.Errorf("first segment = %d:%d", s.start, s.end)
	}
	str, err := s.M__str__()
	if err != nil || str != pytypes.String("e\u0301") {
		t.Errorf("segment str = %v, %v", str, err)
	}
	rep, err := s.M__repr__()
	if err != nil || rep != pytypes.String("<Segment 0:2>") {
		t.Errorf("segment repr = %v, %v", rep, err)
	}
	startObj, err := pytypes.GetAttrString(s, "start")
	if err != nil || startObj != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("segment.start = %v, %v", startObj, err)
	}
	if _, err := pytypes.SetAttrString(s, "start", pytypes.Int(1)); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("segment.start set = %v, want AttributeError", err)
	}
	seg, err = it.M__next__()
	if err != nil {
		t.Fatalf("iterator second next failed: %v", err)
	}
	if s2 := seg.(*segment); s2.start != 2 || s2.end != 3 {
		t.Errorf("second segment = %d:%d", s2.start, s2.end)
	}
	if _, err := it.M__next__(); err != pytypes.StopIteration {
		t.Errorf("iterator exhausted = %v, want StopIteration", err)
	}
	if _, err := segmentType.New(segmentType, pytypes.Tuple{}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("Segment() = %v, want TypeError", err)
	}
	if _, err := graphemeBreakIteratorType.New(graphemeBreakIteratorType, pytypes.Tuple{}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("GraphemeBreakIterator() = %v, want TypeError", err)
	}
}

// TestModuleHelperErrors checks the argument helpers' error branches.
func TestModuleHelperErrors(t *testing.T) {
	if _, err := charArg("category", pytypes.Int(1), false); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("charArg int = %v, want TypeError", err)
	}
	if _, err := charArg("name", pytypes.String("ab"), true); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("charArg long = %v, want TypeError", err)
	}
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})
	if err := noKeywords(&UCD{}, "category", kw); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("noKeywords = %v, want TypeError", err)
	}
	if typeName(pytypes.None) != "None" || typeName(pytypes.Int(1)) != "int" {
		t.Error("typeName wrong")
	}
	if _, err := lookupArg(&pytypes.ByteArray{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("lookupArg bytearray = %v, want TypeError", err)
	}
	if _, err := stringArg("normalize", 1, pytypes.Int(1)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("stringArg int = %v, want TypeError", err)
	}
	if _, _, _, err := charWithDefault(pytypes.None, "name", nil, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("charWithDefault missing = %v, want TypeError", err)
	}
	if _, _, _, err := charWithDefault(pytypes.None, "name", pytypes.Tuple{pytypes.String("A"), pytypes.None, pytypes.None}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("charWithDefault extra = %v, want TypeError", err)
	}
	if _, err := iterGraphemesMethod(pytypes.None, nil, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("iterGraphemes missing = %v, want TypeError", err)
	}
	if _, err := iterGraphemesMethod(pytypes.None, pytypes.Tuple{pytypes.String("a"), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("iterGraphemes bad start succeeded")
	}
	if _, err := iterGraphemesMethod(pytypes.None, pytypes.Tuple{pytypes.String("abcde"), pytypes.Int(-2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("iterGraphemes negative start = %v", err)
	}
}
