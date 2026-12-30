// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Direct opcode-level tests for the SRE match loop and repeat counter that
// complement the differential probe by exercising every simple opcode branch.

package sre

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// runMatch executes code at pc over subject starting at ptr.
func runMatch(t *testing.T, code []uint32, subject string, ptr int, toplevel bool) (int, *sreState, error) {
	t.Helper()
	st := &sreState{
		chars:   []uint32{},
		length:  len([]rune(subject)),
		subject: pytypes.String(subject),
		end:     len([]rune(subject)),
		mark:    make([]int, 8),
	}
	for i := range st.mark {
		st.mark[i] = -1
	}
	for _, r := range subject {
		st.chars = append(st.chars, uint32(r))
	}
	st.lastmark = -1
	st.lastindex = -1
	st.ptr = ptr
	status, err := st.match(code, 0, ptr, toplevel)
	return status, st, err
}

// TestMatchSimpleOpcodes covers the NOT_LITERAL, IGNORE and IN_IGNORE
// branches of the match loop directly.
func TestMatchSimpleOpcodes(t *testing.T) {
	ok := func(name string, code []uint32, subject string, ptr int, want int) *sreState {
		t.Helper()
		status, st, err := runMatch(t, code, subject, ptr, true)
		if err != nil {
			t.Fatalf("%s: unexpected error %v", name, err)
		}
		if status != want {
			t.Errorf("%s: status = %d, want %d", name, status, want)
		}
		return st
	}
	ok("not literal", []uint32{SREOpNotLiteral, 'a', SREOpSuccess}, "b", 0, 1)
	ok("not literal fail", []uint32{SREOpNotLiteral, 'a', SREOpSuccess}, "a", 0, 0)
	ok("not literal end", []uint32{SREOpNotLiteral, 'a', SREOpSuccess}, "", 0, 0)
	ok("literal ignore", []uint32{SREOpLiteralIgnore, 'a', SREOpSuccess}, "A", 0, 1)
	ok("literal ignore fail", []uint32{SREOpLiteralIgnore, 'a', SREOpSuccess}, "b", 0, 0)
	ok("literal uni ignore", []uint32{SREOpLiteralUniIgnore, 0x69, SREOpSuccess}, "İ", 0, 1)
	ok("literal uni ignore fail", []uint32{SREOpLiteralUniIgnore, 'a', SREOpSuccess}, "b", 0, 0)
	ok("literal loc ignore", []uint32{SREOpLiteralLocIgnore, 'a', SREOpSuccess}, "A", 0, 1)
	ok("literal loc ignore fail", []uint32{SREOpLiteralLocIgnore, 'a', SREOpSuccess}, "b", 0, 0)
	ok("not literal ignore", []uint32{SREOpNotLiteralIgnore, 'a', SREOpSuccess}, "B", 0, 1)
	ok("not literal ignore fail", []uint32{SREOpNotLiteralIgnore, 'a', SREOpSuccess}, "A", 0, 0)
	ok("not literal uni ignore", []uint32{SREOpNotLiteralUniIgnore, 0x69, SREOpSuccess}, "b", 0, 1)
	ok("not literal uni ignore fail", []uint32{SREOpNotLiteralUniIgnore, 0x69, SREOpSuccess}, "İ", 0, 0)
	ok("not literal loc ignore", []uint32{SREOpNotLiteralLocIgnore, 'a', SREOpSuccess}, "B", 0, 1)
	ok("not literal loc ignore fail", []uint32{SREOpNotLiteralLocIgnore, 'a', SREOpSuccess}, "A", 0, 0)

	// IN_IGNORE/IN_UNI_IGNORE/IN_LOC_IGNORE set: literal 'a'.
	set := []uint32{SREOpLiteral, 'a', SREOpFailure}
	inIgnore := append([]uint32{SREOpInIgnore, uint32(len(set) + 1)}, set...)
	inIgnore = append(inIgnore, SREOpSuccess)
	ok("in ignore", inIgnore, "A", 0, 1)
	ok("in ignore fail", inIgnore, "B", 0, 0)
	inUni := append([]uint32{SREOpInUniIgnore, uint32(len(set) + 1)}, set...)
	inUni = append(inUni, SREOpSuccess)
	ok("in uni ignore", inUni, "A", 0, 1)
	ok("in uni ignore fail", inUni, "B", 0, 0)
	inLoc := append([]uint32{SREOpInLocIgnore, uint32(len(set) + 1)}, set...)
	inLoc = append(inLoc, SREOpSuccess)
	ok("in loc ignore", inLoc, "A", 0, 1)
	ok("in loc ignore fail", inLoc, "B", 0, 0)

	// Positive assertion with insufficient lookbehind room fails; negative
	// assertion with insufficient lookbehind room succeeds.
	ok("assert back too far", []uint32{SREOpAssert, 5, 2, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, "a", 1, 0)
	ok("assert not back too far", []uint32{SREOpAssertNot, 5, 2, SREOpLiteral, 'a', SREOpSuccess, SREOpSuccess}, "a", 1, 1)
	// Groupref ignore variants over a matched group 1.
	marks := []uint32{SREOpMark, 0, SREOpLiteral, 'a', SREOpMark, 1}
	grpIgnore := append(append([]uint32{}, marks...), SREOpGrouprefIgnore, 0, SREOpSuccess)
	ok("groupref ignore", grpIgnore, "aA", 0, 1)
	ok("groupref ignore fail", grpIgnore, "ab", 0, 0)
	grpUni := append(append([]uint32{}, marks...), SREOpGrouprefUniIgnore, 0, SREOpSuccess)
	ok("groupref uni ignore", grpUni, "aA", 0, 1)
	grpLoc := append(append([]uint32{}, marks...), SREOpGrouprefLocIgnore, 0, SREOpSuccess)
	ok("groupref loc ignore", grpLoc, "aA", 0, 1)
	ok("groupref missing", []uint32{SREOpGroupref, 1, SREOpSuccess}, "a", 0, 0)
	ok("groupref inverted marks", []uint32{SREOpMark, 1, SREOpLiteral, 'a', SREOpMark, 0, SREOpGroupref, 0, SREOpSuccess}, "a", 0, 0)
	// success with matchAll/mustAdvance checks.
	status, _, err := runMatch(t, []uint32{SREOpSuccess}, "ab", 1, true)
	if err != nil || status != 1 {
		t.Errorf("prefix success = %d, %v", status, err)
	}
}

// TestCountOps exercises every branch of SRE(count).
func TestCountOps(t *testing.T) {
	newState := func(subject string, ptr, end int) *sreState {
		st := &sreState{subject: pytypes.String(subject), end: end, ptr: ptr,
			mark: make([]int, 8)}
		for _, r := range subject {
			st.chars = append(st.chars, uint32(r))
		}
		st.length = len(st.chars)
		return st
	}
	check := func(name string, st *sreState, code []uint32, max int, want int) {
		t.Helper()
		got, err := st.count(code, 0, max)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != want {
			t.Errorf("%s: count = %d, want %d", name, got, want)
		}
	}
	st := newState("aaab", 0, 4)
	check("literal", st, []uint32{SREOpLiteral, 'a', SREOpSuccess}, t2i(maxRepeat), 3)
	check("literal max", st, []uint32{SREOpLiteral, 'a', SREOpSuccess}, 2, 2)
	check("not literal", st, []uint32{SREOpNotLiteral, 'a', SREOpSuccess}, t2i(maxRepeat), 0)
	st = newState("baa", 0, 3)
	check("not literal advance", st, []uint32{SREOpNotLiteral, 'a', SREOpSuccess}, t2i(maxRepeat), 1)
	st = newState("AAA", 0, 3)
	check("literal ignore", st, []uint32{SREOpLiteralIgnore, 'a', SREOpSuccess}, t2i(maxRepeat), 3)
	check("literal uni ignore", st, []uint32{SREOpLiteralUniIgnore, 'a', SREOpSuccess}, t2i(maxRepeat), 3)
	check("literal loc ignore", st, []uint32{SREOpLiteralLocIgnore, 'a', SREOpSuccess}, t2i(maxRepeat), 3)
	check("not literal ignore", st, []uint32{SREOpNotLiteralIgnore, 'z', SREOpSuccess}, t2i(maxRepeat), 3)
	check("not literal uni ignore", st, []uint32{SREOpNotLiteralUniIgnore, 'z', SREOpSuccess}, t2i(maxRepeat), 3)
	check("not literal loc ignore", st, []uint32{SREOpNotLiteralLocIgnore, 'z', SREOpSuccess}, t2i(maxRepeat), 3)
	st = newState("aab", 0, 3)
	check("any", st, []uint32{SREOpAny, SREOpSuccess}, t2i(maxRepeat), 3)
	st = newState("a\nb", 0, 3)
	check("any linebreak", st, []uint32{SREOpAny, SREOpSuccess}, t2i(maxRepeat), 1)
	check("any all", st, []uint32{SREOpAnyAll, SREOpSuccess}, t2i(maxRepeat), 3)
	st = newState("aaab", 0, 4)
	check("in", st, []uint32{SREOpIn, 3, SREOpLiteral, 'a', SREOpFailure}, t2i(maxRepeat), 3)
	// Generic subpattern path: a backreference consumes one character per
	// recursive match call and updates state.ptr.
	st = newState("aaa", 0, 3)
	st.mark[0], st.mark[1] = 0, 1
	st.lastmark = 1
	check("generic", st, []uint32{SREOpGroupref, 0, SREOpSuccess}, t2i(maxRepeat), 3)
	if st.ptr != 3 {
		t.Errorf("generic count left ptr = %d, want 3", st.ptr)
	}
	// Generic error propagation.
	st = newState("a", 0, 1)
	if _, err := st.count([]uint32{SREOpCharset}, 0, 10); err == nil {
		t.Error("generic count illegal opcode succeeded")
	}
}

// t2i truncates maxRepeat to the platform int without overflow on 64-bit.
func t2i(v uint32) int { return int(v) }

// TestParseIndexAndMatchIndex covers the index conversion helpers.
type testIndexObj struct{ v pytypes.Int }

func (o testIndexObj) Type() *pytypes.Type { return pytypes.ObjectType }
func (o testIndexObj) M__index__() (pytypes.Int, error) {
	return o.v, nil
}

// TestParseIndex exercises parseIndex for ints, bools, __index__ objects and
// the error cases.
func TestParseIndex(t *testing.T) {
	if v, err := parseIndex(pytypes.Int(5), "x"); err != nil || v != 5 {
		t.Errorf("Int(5) = %d, %v", v, err)
	}
	if v, err := parseIndex(pytypes.True, "x"); err != nil || v != 1 {
		t.Errorf("True = %d, %v", v, err)
	}
	if v, err := parseIndex(pytypes.False, "x"); err != nil || v != 0 {
		t.Errorf("False = %d, %v", v, err)
	}
	if v, err := parseIndex(testIndexObj{7}, "x"); err != nil || v != 7 {
		t.Errorf("testIndexObj = %d, %v", v, err)
	}
	if _, err := parseIndex(pytypes.String("x"), "x"); err == nil ||
		!strings.Contains(err.Error(), "cannot be interpreted as an integer") {
		t.Errorf("String error = %v", err)
	}
	if _, err := parseIndex(pytypes.Float(1), "x"); err == nil {
		t.Error("Float accepted")
	}
}

// TestMatchGetIndexAndSubjectLength covers name lookups, __index__ objects,
// the bytearray subject length path and long-repr truncation.
func TestMatchGetIndexAndSubjectLength(t *testing.T) {
	p := mustCompile(t, pytypes.String("(a)"), 0,
		[]uint32{SREOpMark, 0, SREOpLiteral, 'a', SREOpMark, 1, SREOpSuccess}, 1,
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)}),
		pytypes.Tuple{pytypes.String("x")})
	obj, err := patternPrefixmatch(p, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("match: %v", err)
	}
	m := obj.(*Match)
	if idx, err := m.matchGetIndex(testIndexObj{1}); err != nil || idx != 1 {
		t.Errorf("matchGetIndex(__index__) = %d, %v", idx, err)
	}
	if idx, err := m.matchGetIndex(pytypes.Int(1)); err != nil || idx != 1 {
		t.Errorf("matchGetIndex(1) = %d, %v", idx, err)
	}
	if idx, err := m.matchGetIndex(pytypes.String("x")); err != nil || idx != 1 {
		t.Errorf("matchGetIndex('x') = %d, %v", idx, err)
	}
	if _, err := m.matchGetIndex(pytypes.String("nope")); err == nil {
		t.Error("unknown name succeeded")
	}
	if _, err := m.matchGetIndex(pytypes.Int(-1)); err == nil {
		t.Error("negative index succeeded")
	}
	// Bytearray subject length through SreBuffer.
	baObj, err := pytypes.Call(pytypes.ByteArrayType, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatal(err)
	}
	bp := mustCompile(t, pytypes.Bytes("a"), 0, []uint32{SREOpLiteral, 'a', SREOpSuccess}, 0,
		pytypes.StringDict{}, pytypes.Tuple{})
	bmObj, err := patternPrefixmatch(bp, pytypes.Tuple{baObj}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("bytearray match: %v", err)
	}
	bm := bmObj.(*Match)
	if bm.subjectLength() != 1 {
		t.Errorf("bytearray subjectLength = %d, want 1", bm.subjectLength())
	}
	if s, err := bm.getsliceByIndex(0, pytypes.None); err != nil || string(s.(pytypes.Bytes)) != "a" {
		t.Errorf("bytearray slice = %v, %v", s, err)
	}
	// Long match repr truncates the repr to 50 characters.
	long := strings.Repeat("x", 60)
	repeatCode := []uint32{SREOpRepeatOne, 6, 0, maxRepeat, SREOpLiteral, 'x', SREOpSuccess, SREOpSuccess}
	lp := mustCompile(t, pytypes.String("x*"), 0, repeatCode, 0, pytypes.StringDict{}, pytypes.Tuple{})
	lmObj, err := patternPrefixmatch(lp, pytypes.Tuple{pytypes.String(long)}, pytypes.NewStringDict())
	if err != nil {
		t.Fatal(err)
	}
	repr, err := lmObj.(*Match).M__repr__()
	if err != nil {
		t.Fatal(err)
	}
	wantRepr := "<re.Match object; span=(0, 60), match='" + strings.Repeat("x", 49) + ">"
	if string(repr.(pytypes.String)) != wantRepr {
		t.Errorf("long repr = %q, want %q", repr, wantRepr)
	}
}
