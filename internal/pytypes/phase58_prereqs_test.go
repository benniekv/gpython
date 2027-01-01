// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 58 pulled-forward pytypes prerequisites: bytearray
// translate and int, bytes.translate(None), complex strings, float spelling
// and hashes, BaseException.__init__, dict_keys subtraction, Iterate's
// StopIteration handling and the qualified call error name.

package pytypes

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// wantErrText converts a returned error into its CPython exception text.
func wantErrText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if exc, ok := err.(*Exception); ok {
		text, serr := StrAsString(exc)
		if serr != nil {
			t.Fatalf("StrAsString failed: %v", serr)
		}
		return text
	}
	return err.Error()
}

// TestFloatStrSpecial checks CPython's nan/inf/-inf/-0.0 spelling.
func TestFloatStrSpecial(t *testing.T) {
	cases := []struct {
		in   Float
		want string
	}{
		{Float(0), "0.0"},
		{Float(1.5), "1.5"},
		{Float(math.NaN()), "nan"},
		{Float(math.Inf(1)), "inf"},
		{Float(math.Inf(-1)), "-inf"},
		{Float(math.Copysign(0, -1)), "-0.0"},
	}
	for _, tc := range cases {
		got, err := floatStr(tc.in)
		if err != nil {
			t.Fatalf("floatStr(%v): %v", tc.in, err)
		}
		if got != Object(String(tc.want)) {
			t.Errorf("floatStr(%v) = %v, want %s", tc.in, got, tc.want)
		}
	}
}

// TestHashes checks float and bigint hashes agree with equal ints and are
// deterministic.
func TestHashes(t *testing.T) {
	if h := hashFloat(1.0); h != 1 {
		t.Errorf("hashFloat(1.0) = %d, want 1", h)
	}
	if h := hashFloat(math.Copysign(0, -1)); h != 0 {
		t.Errorf("hashFloat(-0.0) = %d, want 0", h)
	}
	a, b := hashFloat(2.5), hashFloat(2.5)
	if a != b {
		t.Error("hashFloat(2.5) not deterministic")
	}
	small := (*BigInt)(big.NewInt(5))
	if h := hashBigInt(small); h != 5 {
		t.Errorf("hashBigInt(5) = %d, want 5", h)
	}
	large := (*BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))
	ha, hb := hashBigInt(large), hashBigInt(large)
	if ha != hb {
		t.Error("hashBigInt large not deterministic")
	}
	if _, err := hashObject(Float(2.5)); err != nil {
		t.Errorf("hashObject(Float) failed: %v", err)
	}
	if _, err := hashObject(large); err != nil {
		t.Errorf("hashObject(BigInt) failed: %v", err)
	}
}

// TestIntFromStringLike checks the int(x, base) string-like conversion.
func TestIntFromStringLike(t *testing.T) {
	ba := &ByteArray{data: []byte("101")}
	cases := []struct {
		obj  Object
		base int
		want string
	}{
		{Bytes("101"), 2, "5"},
		{ba, 2, "5"},
		{String("42"), 10, "42"},
	}
	for _, tc := range cases {
		got, ok, err := intFromStringLike(tc.obj, tc.base)
		if err != nil || !ok {
			t.Fatalf("intFromStringLike(%v,%d) = %v, %v, %v", tc.obj, tc.base, got, ok, err)
		}
		rep, _ := ReprAsString(got)
		if rep != tc.want {
			t.Errorf("intFromStringLike(%v,%d) = %s, want %s", tc.obj, tc.base, rep, tc.want)
		}
	}
	if _, ok, err := intFromStringLike(Int(3), 10); ok || err != nil {
		t.Errorf("intFromStringLike(Int) = ok %v err %v, want false nil", ok, err)
	}
	if _, ok, err := intFromStringLike(&MemoryView{data: []byte("11"), obj: Bytes("11"), read: true, format: "B"}, 2); ok || err != nil {
		t.Errorf("intFromStringLike(MemoryView) = ok %v err %v, want false nil", ok, err)
	}
	if _, ok, err := intFromStringLike(String("zz"), 10); !ok || err == nil {
		t.Errorf("intFromStringLike bad literal = ok %v err %v, want true error", ok, err)
	}
}

// TestBytesTranslateTable checks the None identity table and type errors.
func TestBytesTranslateTable(t *testing.T) {
	tbl, err := bytesTranslateTable(None)
	if err != nil || len(tbl) != 256 || tbl[65] != 65 {
		t.Errorf("bytesTranslateTable(None) = %v, %v", len(tbl), err)
	}
	if _, err := bytesTranslateTable(Int(1)); err == nil {
		t.Error("bytesTranslateTable(1) accepted")
	}
	out, err := Bytes("abcdef").Translate(Tuple{None, Bytes("ace")}, StringDict{})
	if err != nil || string(out.(Bytes)) != "bdf" {
		t.Errorf("translate(None, delete) = %v, %v, want bdf", out, err)
	}
	if _, err := Bytes("abc").Translate(Tuple{Bytes("ab")}, StringDict{}); err == nil {
		t.Error("short translate table accepted")
	}
}

// TestComplexString checks complex(str) parsing and error texts.
func TestComplexString(t *testing.T) {
	cases := []struct {
		in   string
		real float64
		imag float64
	}{
		{"1", 1, 0},
		{" 2.5 ", 2.5, 0},
		{"1+2j", 1, 2},
		{"1-2j", 1, -2},
		{"j", 0, 1},
		{"-j", 0, -1},
		{"(3-4j)", 3, -4},
		{"2e2j", 0, 200},
	}
	for _, tc := range cases {
		obj, err := complexFromString(tc.in)
		if err != nil {
			t.Fatalf("complex(%q): %v", tc.in, err)
		}
		c := complex128(obj.(Complex))
		if real(c) != tc.real || imag(c) != tc.imag {
			t.Errorf("complex(%q) = %v, want (%v,%v)", tc.in, c, tc.real, tc.imag)
		}
	}
	for _, bad := range []string{"", "abc", "1+", "1+2x"} {
		_, err := complexFromString(bad)
		if err == nil || wantErrText(t, err) != "complex() arg is a malformed string" {
			t.Errorf("complex(%q) error = %v", bad, err)
		}
	}
	if _, err := ComplexNew(ComplexType, Tuple{String("1"), Int(2)}, StringDict{}); err == nil ||
		!strings.Contains(wantErrText(t, err), "can't take second arg") {
		t.Errorf("complex('1', 2) error = %v", err)
	}
	obj, err := ComplexNew(ComplexType, Tuple{Int(2)}, StringDict{})
	if err != nil {
		t.Errorf("ComplexNew(2): %v", err)
	} else if complex128(obj.(Complex)) != 2+0i {
		t.Errorf("ComplexNew(2) = %v", obj)
	}
}

// TestByteArrayTranslate checks the pulled-forward bytearray.translate method.
func TestByteArrayTranslate(t *testing.T) {
	ba := &ByteArray{data: []byte("abc")}
	table := make(Bytes, 256)
	for i := range table {
		table[i] = byte(i)
	}
	res, err := byteArrayTranslate(ba, Tuple{Bytes(table)}, StringDict{})
	if err != nil {
		t.Fatalf("translate: %v", err)
	}
	if string(res.(*ByteArray).data) != "abc" {
		t.Errorf("translate = %q", res.(*ByteArray).data)
	}
	res, err = byteArrayTranslate(ba, Tuple{None, Bytes("b")}, StringDict{})
	if err != nil || string(res.(*ByteArray).data) != "ac" {
		t.Errorf("translate(None, delete b) = %v, %v", res, err)
	}
	_, err = byteArrayTranslate(ba, Tuple{}, StringDict{})
	if err == nil {
		t.Error("translate() with no args accepted")
	}
	_, err = byteArrayTranslate(ba, Tuple{Bytes(table), Bytes(""), Bytes("")}, StringDict{})
	if err == nil {
		t.Error("translate() with three args accepted")
	}
	_, err = byteArrayTranslate(ba, Tuple{Bytes("ab")}, StringDict{})
	if err == nil {
		t.Error("translate() with short table accepted")
	}
	_, err = byteArrayTranslate(ba, Tuple{Bytes(table), Bytes("a")}, NewStringDictFromItems(DictItem{Key: "delete", Value: Bytes("b")}))
	if err == nil {
		t.Error("translate() got multiple delete accepted")
	}
	_, err = byteArrayTranslate(ba, Tuple{Bytes(table)}, NewStringDictFromItems(DictItem{Key: "bogus", Value: Int(1)}))
	if err == nil {
		t.Error("translate() accepted an unknown keyword")
	}
	_, err = byteArrayTranslate(ba, Tuple{Int(1)}, StringDict{})
	if err == nil {
		t.Error("translate() accepted an int table")
	}
	if _, err := byteArrayTranslate(Int(1), Tuple{Bytes(table)}, StringDict{}); err == nil {
		t.Error("byteArrayTranslate on int accepted")
	}
	mv := &MemoryView{data: []byte("ab"), obj: Bytes("ab"), read: true, format: "B"}
	if data, err := byteArrayTranslateData(mv); err != nil || string(data) != "ab" {
		t.Errorf("byteArrayTranslateData(memoryview) = %q, %v", data, err)
	}
}

// TestBaseExceptionInit checks BaseException.__init__ bound and unbound.
func TestBaseExceptionInit(t *testing.T) {
	excObj, err := ExceptionNew(ValueError, Tuple{String("x")}, StringDict{})
	if err != nil {
		t.Fatalf("ExceptionNew: %v", err)
	}
	exc := excObj.(*Exception)
	if _, err := baseExceptionInit(exc, Tuple{String("y")}, StringDict{}); err != nil {
		t.Fatalf("baseExceptionInit bound: %v", err)
	}
	if args, ok := exc.Args.(Tuple); !ok || len(args) != 1 || args[0] != Object(String("y")) {
		t.Errorf("args = %v, want (y)", exc.Args)
	}
	if _, err := baseExceptionInit(nil, Tuple{exc, String("z")}, StringDict{}); err != nil {
		t.Fatalf("baseExceptionInit unbound: %v", err)
	}
	if args, ok := exc.Args.(Tuple); !ok || len(args) != 1 || args[0] != Object(String("z")) {
		t.Errorf("args after unbound = %v, want (z)", exc.Args)
	}
	if _, err := baseExceptionInit(exc, Tuple{}, NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})); err == nil {
		t.Error("baseExceptionInit accepted keyword arguments")
	}
	if _, err := baseExceptionInit(nil, Tuple{}, StringDict{}); err == nil {
		t.Error("baseExceptionInit accepted a non-exception self")
	}
}

// TestDictKeysSub checks the dict_keys view subtraction, membership, repr and
// iteration.
func TestDictKeysSub(t *testing.T) {
	d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)})
	keys := &dictKeysView{sdict: d, useSdict: true}
	if n, _ := keys.M__len__(); n != Object(Int(2)) {
		t.Errorf("len = %v, want 2", n)
	}
	if has, _ := keys.M__contains__(String("a")); has != Object(True) {
		t.Errorf("contains a = %v", has)
	}
	if has, _ := keys.M__contains__(String("z")); has != Object(False) {
		t.Errorf("contains z = %v", has)
	}
	if has, _ := keys.M__contains__(Int(1)); has != Object(False) {
		t.Errorf("contains 1 = %v", has)
	}
	if rep, _ := keys.M__repr__(); rep != Object(String("dict_keys(['a', 'b'])")) {
		t.Errorf("repr = %v", rep)
	}
	it, err := keys.M__iter__()
	if err != nil {
		t.Fatalf("iter: %v", err)
	}
	item, err := Next(it)
	if err != nil || item != Object(String("a")) {
		t.Errorf("first key = %v, %v", item, err)
	}
	diff, err := keys.M__sub__(NewListFromItems([]Object{String("a")}))
	if err != nil {
		t.Fatalf("sub: %v", err)
	}
	s := diff.(*Set)
	if !s.Contains(String("b")) || s.Contains(String("a")) {
		t.Errorf("difference = %v", diff)
	}
	if _, err := keys.M__sub__(Int(1)); err == nil {
		t.Error("sub with non-iterable accepted")
	}
	fd := &FrozenDict{dict: d}
	fkeys := newDictKeysView(fd)
	if n, _ := fkeys.M__len__(); n != Object(Int(2)) {
		t.Errorf("frozendict keys len = %v", n)
	}
	if rep, _ := fkeys.M__repr__(); rep != Object(String("dict_keys(['a', 'b'])")) {
		t.Errorf("frozendict keys repr = %v", rep)
	}
	if has, _ := fkeys.M__contains__(String("a")); has != Object(True) {
		t.Errorf("frozendict keys contains a = %v", has)
	}
	if _, err := fkeys.M__iter__(); err != nil {
		t.Errorf("frozendict keys iter: %v", err)
	}
}

// TestIteratePythonStopIteration checks Iterate stops on an Exception
// StopIteration as well as the Go sentinel.
func TestIteratePythonStopIteration(t *testing.T) {
	it := &pythonStopIter{}
	var got []string
	err := Iterate(it, func(o Object) bool {
		got = append(got, string(o.(String)))
		return false
	})
	if err != nil {
		t.Fatalf("Iterate: %v", err)
	}
	if strings.Join(got, ",") != "a,b" {
		t.Errorf("items = %v, want a,b", got)
	}
}

// pythonStopIter is a Python-style iterator that raises StopIteration from a
// Python exception object at the end.
type pythonStopIter struct{ n int }

// Type returns the test object's type.
func (it *pythonStopIter) Type() *Type { return ObjectType }

// M__iter__ returns the iterator itself.
func (it *pythonStopIter) M__iter__() (Object, error) { return it, nil }

// M__next__ yields a then b then raises StopIteration.
func (it *pythonStopIter) M__next__() (Object, error) {
	if it.n >= 2 {
		return nil, ExceptionNewf(StopIteration, "done")
	}
	it.n++
	if it.n == 1 {
		return String("a"), nil
	}
	return String("b"), nil
}
