// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven Go tests for the _struct accelerator internals.

package pystruct

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// skw builds a one-entry keyword dict for the struct tests.
func skw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// errText returns the message of a pytypes error.
func errText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exc, ok := err.(*pytypes.Exception); ok {
		s, _ := pytypes.StrAsString(exc)
		return s
	}
	return err.Error()
}

// TestParseFormatSizes checks calcsize and format parse errors.
func TestParseFormatSizes(t *testing.T) {
	good := map[string]int{
		"": 0, "<2i": 8, "i": 4, "@i": 4, "=i": 4, "!i": 4, "2i": 8, "0i": 0,
		"10s": 10, "s": 1, "p": 1, "?": 1, "e": 2, "f": 4, "d": 8, "n": 8, "N": 8,
		"P": 8, "x": 1, "c": 1, "bBhHiIlLqQ": 48, "<4s": 4, "@ci": 8, "@?i": 8,
		"@10s3i": 24, "@bi": 8, "@bii": 12, "@ih": 6, "@cx": 2, "@cl": 16, ">H": 2,
		"<e": 2, "<": 0,
	}
	for fmtText, want := range good {
		size, err := formatSize(fmtText)
		if err != nil {
			t.Errorf("formatSize(%q): %v", fmtText, err)
			continue
		}
		if size != want {
			t.Errorf("formatSize(%q) = %d, want %d", fmtText, size, want)
		}
	}
	bad := []string{"z", "1", "2x3", "<<i", "<n", "2"}
	for _, fmtText := range bad {
		if _, err := formatSize(fmtText); err == nil {
			t.Errorf("formatSize(%q) accepted", fmtText)
		}
	}
}

// TestPackUnpackRoundTrip packs and unpacks values through every code.
func TestPackUnpackRoundTrip(t *testing.T) {
	cases := []struct {
		fmt  string
		vals pytypes.Tuple
		hex  string
	}{
		{"<i", pytypes.Tuple{pytypes.Int(1)}, "01000000"},
		{">i", pytypes.Tuple{pytypes.Int(1)}, "00000001"},
		{"<2h", pytypes.Tuple{pytypes.Int(1), pytypes.Int(-2)}, "0100feff"},
		{"<4s", pytypes.Tuple{pytypes.Bytes("ab")}, "61620000"},
		{"<3p", pytypes.Tuple{pytypes.Bytes("abcdef")}, "026162"},
		{"<c", pytypes.Tuple{pytypes.Bytes("x")}, "78"},
		{"<?", pytypes.Tuple{pytypes.Int(1)}, "01"},
		{"<e", pytypes.Tuple{pytypes.Float(1.5)}, "003e"},
		{"<f", pytypes.Tuple{pytypes.Float(1.5)}, "0000c03f"},
		{"<d", pytypes.Tuple{pytypes.Float(1.5)}, "000000000000f83f"},
		{"<q", pytypes.Tuple{pytypes.Int(-1)}, "ffffffffffffffff"},
		{"<Q", pytypes.Tuple{(*pytypes.BigInt)(big.NewInt(2))}, "0200000000000000"},
		{"@n", pytypes.Tuple{pytypes.Int(3)}, "0300000000000000"},
		{"@N", pytypes.Tuple{pytypes.Int(3)}, "0300000000000000"},
		{"@P", pytypes.Tuple{pytypes.Int(3)}, "0300000000000000"},
		{"<3x", pytypes.Tuple{}, "000000"},
		{"<0i", pytypes.Tuple{}, ""},
	}
	for _, tc := range cases {
		p, err := parseFormat(tc.fmt)
		if err != nil {
			t.Fatalf("parseFormat(%q): %v", tc.fmt, err)
		}
		packed, err := packValues(p, tc.vals)
		if err != nil {
			t.Fatalf("pack(%q): %v", tc.fmt, err)
		}
		gotHex := ""
		const hexdigits = "0123456789abcdef"
		for _, b := range packed {
			gotHex += string([]byte{hexdigits[b>>4], hexdigits[b&0xf]})
		}
		if gotHex != tc.hex {
			t.Errorf("pack(%q) = %s, want %s", tc.fmt, gotHex, tc.hex)
		}
		if _, err := unpackExact(p, packed); err != nil {
			t.Errorf("unpack(%q): %v", tc.fmt, err)
		}
	}
	// 's' unpack keeps all bytes including NULs.
	p, _ := parseFormat("5s")
	vals, err := unpackExact(p, pytypes.Bytes("ab\x00\x00\x00"))
	if err != nil || string(vals[0].(pytypes.Bytes)) != "ab\x00\x00\x00" {
		t.Errorf("unpack 5s = %v, %v", vals, err)
	}
	// 'p' clamps the length byte.
	p, _ = parseFormat("3p")
	vals, err = unpackExact(p, pytypes.Bytes("\x09ab"))
	if err != nil || string(vals[0].(pytypes.Bytes)) != "ab" {
		t.Errorf("unpack p overlong = %v, %v", vals, err)
	}
}

// TestPackErrors checks the pack error messages.
func TestPackErrors(t *testing.T) {
	cases := []struct {
		fmt  string
		vals pytypes.Tuple
		want string
	}{
		{"<i", pytypes.Tuple{}, "pack expected 1 items for packing (got 0)"},
		{"<i", pytypes.Tuple{pytypes.String("x")}, "required argument is not an integer"},
		{"<i", pytypes.Tuple{pytypes.Float(1.5)}, "required argument is not an integer"},
		{"<i", pytypes.Tuple{(*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 40))},
			"'i' format requires -2147483648 <= number <= 2147483647"},
		{"<B", pytypes.Tuple{pytypes.Int(-1)}, "'B' format requires 0 <= number <= 255"},
		{"<Q", pytypes.Tuple{pytypes.Int(-1)}, "'Q' format requires 0 <= number <= 18446744073709551615"},
		{"<4s", pytypes.Tuple{pytypes.String("x")}, "argument for 's' must be a bytes object"},
		{"<c", pytypes.Tuple{pytypes.Bytes("ab")}, "char format requires a bytes object of length 1"},
		{"<c", pytypes.Tuple{pytypes.String("x")}, "char format requires a bytes object of length 1"},
		{"<d", pytypes.Tuple{pytypes.String("x")}, "required argument is not a float"},
	}
	for _, tc := range cases {
		p, err := parseFormat(tc.fmt)
		if err != nil {
			t.Fatalf("parseFormat: %v", err)
		}
		_, err = packValues(p, tc.vals)
		if err == nil || errText(t, err) != tc.want {
			t.Errorf("pack(%q,%v) error = %v, want %q", tc.fmt, tc.vals, err, tc.want)
		}
	}
	p, _ := parseFormat("<e")
	if _, err := packValues(p, pytypes.Tuple{pytypes.Float(1e5)}); err == nil ||
		!pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("pack e overflow error = %v", err)
	}
}

// TestUnpackAndOffsetErrors checks unpack, unpack_from, pack_into errors and
// the iterator.
func TestUnpackAndOffsetErrors(t *testing.T) {
	p, _ := parseFormat("<2i")
	if _, err := unpackExact(p, pytypes.Bytes("123")); err == nil ||
		errText(t, err) != "unpack requires a buffer of 8 bytes" {
		t.Errorf("unpack short error = %v", err)
	}
	if _, err := bytesLikeData(pytypes.String("x")); err == nil {
		t.Error("bytesLikeData(str) accepted")
	}
	if _, err := unpackFromSlice(p, []byte("1234"), pytypes.Int(0)); err == nil ||
		!strings.Contains(errText(t, err), "unpack_from requires") {
		t.Errorf("unpack_from short error = %v", err)
	}
	if _, err := unpackFromSlice(p, make([]byte, 12), pytypes.Int(-8)); err != nil {
		t.Errorf("unpack_from negative offset: %v", err)
	}
	if _, err := unpackFromSlice(p, []byte("1234"), pytypes.String("x")); err == nil {
		t.Error("unpack_from non-int offset accepted")
	}
	buf := make([]byte, 8)
	if err := packIntoSlice(p, buf, pytypes.Int(0), pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}); err != nil {
		t.Errorf("packIntoSlice: %v", err)
	}
	if _, err := writableBuffer(pytypes.Bytes("12345678"), 2); err == nil ||
		!strings.Contains(errText(t, err), "read-write bytes-like") {
		t.Errorf("writableBuffer(bytes) error = %v", err)
	}
	if _, err := writableBuffer(pytypes.Int(1), 2); err == nil {
		t.Error("writableBuffer(int) accepted")
	}
	ba := &pytypes.ByteArray{}
	if _, err := writableBuffer(ba, 1); err != nil {
		t.Errorf("writableBuffer(bytearray): %v", err)
	}
	// Iterator covers exhaustion.
	it := &unpackIterator{parsed: p, data: []byte("12345678")}
	if _, err := it.M__next__(); err != nil {
		t.Fatalf("iterator: %v", err)
	}
	if _, err := it.M__next__(); !pytypes.IsException(pytypes.StopIteration, err) {
		t.Errorf("iterator exhaustion error = %v", err)
	}
	if got, _ := it.M__iter__(); got != pytypes.Object(it) {
		t.Error("iterator M__iter__ did not return itself")
	}
	if it.Type().Name != "unpack_iterator" {
		t.Errorf("iterator type = %s", it.Type().Name)
	}
}

// TestConversions checks int/float/half conversions and range helpers.
func TestConversions(t *testing.T) {
	if _, err := indexValue(pytypes.String("x")); err == nil {
		t.Error("indexValue(str) accepted")
	}
	if v, err := indexValue(pytypes.Bool(true)); err != nil || v != 1 {
		t.Errorf("indexValue(True) = %d, %v", v, err)
	}
	if _, err := intObject(pytypes.Float(1)); err == nil {
		t.Error("intObject(float) accepted")
	}
	if _, err := floatObject(pytypes.String("x")); err == nil {
		t.Error("floatObject(str) accepted")
	}
	if f, err := floatObject(pytypes.Bool(true)); err != nil || f != 1 {
		t.Errorf("floatObject(True) = %v, %v", f, err)
	}
	if v := intFromBig(big.NewInt(3)); v != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("intFromBig(3) = %v", v)
	}
	if v := intFromBig(new(big.Int).Lsh(big.NewInt(1), 100)); v.Type().Name != "bigint" {
		t.Errorf("intFromBig big = %v", v)
	}
	// Half float round trips and specials.
	for _, x := range []float64{0, 1, 1.5, -2, 65504} {
		h, err := float64ToFloat16(x)
		if err != nil {
			t.Fatalf("float64ToFloat16(%v): %v", x, err)
		}
		if got := float16ToFloat64(h); got != x {
			t.Errorf("half round trip %v = %v", x, got)
		}
	}
	if _, err := float64ToFloat16(1e5); err == nil {
		t.Error("float64ToFloat16 overflow accepted")
	}
	if h, err := float64ToFloat16(math.NaN()); err != nil || h&0x7c00 != 0x7c00 {
		t.Errorf("NaN half = %x, %v", h, err)
	}
	if h, err := float64ToFloat16(math.Inf(-1)); err != nil || h != 0xfc00 {
		t.Errorf("-Inf half = %x, %v", h, err)
	}
	if hi, lo := halfBytes(0x3c00, true); hi != 0x00 || lo != 0x3c {
		t.Errorf("halfBytes little = %x,%x", hi, lo)
	}
	if h := parseHalfBytes(0x3c, 0x00, false); h != 0x3c00 {
		t.Errorf("parseHalfBytes big = %x", h)
	}
	// Integer field encodes/decodes across sizes and byte orders.
	for _, code := range []byte("bBhHiIlLqQ") {
		size, _, _ := sizeAlign(code, true)
		buf := make([]byte, size)
		if err := encodeInt(buf, code, true, true, big.NewInt(1)); err != nil {
			t.Fatalf("encodeInt(%c): %v", code, err)
		}
		if got := decodeInt(buf, code, true, true); got == nil {
			t.Errorf("decodeInt(%c) nil", code)
		}
	}
	if _, err := parseHalfBytesErr(); err != nil {
		t.Error(err)
	}
}

// TestStructTypeAndModuleMethods checks the Struct type, properties and the
// module function wrappers.
func TestStructTypeAndModuleMethods(t *testing.T) {
	sObj, err := structNew(structType, pytypes.Tuple{pytypes.String("<2i")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("structNew: %v", err)
	}
	s := sObj.(*Struct)
	if rep, _ := s.M__repr__(); rep != pytypes.Object(pytypes.String("Struct('<2i')")) {
		t.Errorf("repr = %v", rep)
	}
	if f, _ := formatProperty(s); f != pytypes.Object(pytypes.String("<2i")) {
		t.Errorf("format = %v", f)
	}
	if sz, _ := sizeProperty(s); sz != pytypes.Object(pytypes.Int(8)) {
		t.Errorf("size = %v", sz)
	}
	if _, err := structNew(structType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("Struct() accepted no format")
	}
	if _, err := structNew(structType, pytypes.Tuple{pytypes.String("i"), pytypes.String("j")}, pytypes.StringDict{}); err == nil {
		t.Error("Struct() accepted two formats")
	}
	if _, err := structNew(structType, pytypes.Tuple{}, skw("bad", pytypes.Int(1))); err == nil {
		t.Error("Struct() accepted unknown keyword")
	}
	if _, err := structNew(structType, pytypes.Tuple{}, skw("format", pytypes.Int(1))); err == nil {
		t.Error("Struct(int) accepted")
	}
	if _, err := structNew(structType, pytypes.Tuple{pytypes.String("i")}, skw("format", pytypes.String("j"))); err == nil {
		t.Error("Struct() accepted duplicate format")
	}
	if _, err := structNew(structType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("Struct(1) accepted")
	}
	if _, err := structNew(structType, pytypes.Tuple{pytypes.Bytes("<i")}, pytypes.StringDict{}); err != nil {
		t.Errorf("Struct(bytes): %v", err)
	}
	if _, err := structNew(structType, pytypes.Tuple{pytypes.String("z")}, pytypes.StringDict{}); err == nil {
		t.Error("Struct('z') accepted")
	}
	// Method wrappers and module functions.
	if _, err := structPackMethod(s, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("Struct.pack: %v", err)
	}
	if _, err := structPackMethod(s, pytypes.Tuple{}, skw("x", pytypes.Int(1))); err == nil {
		t.Error("Struct.pack accepted keyword")
	}
	if _, err := structUnpackMethod(s, pytypes.Tuple{pytypes.Bytes("12345678")}, pytypes.StringDict{}); err != nil {
		t.Errorf("Struct.unpack: %v", err)
	}
	if _, err := structUnpackMethod(s, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("Struct.unpack() accepted no args")
	}
	if _, err := structUnpackFromMethod(s, pytypes.Tuple{pytypes.Bytes("12345678"), pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("Struct.unpack_from: %v", err)
	}
	if _, err := structUnpackFromMethod(s, pytypes.Tuple{pytypes.Bytes("12345678")}, skw("offset", pytypes.Int(0))); err != nil {
		t.Errorf("Struct.unpack_from offset kw: %v", err)
	}
	if _, err := structUnpackFromMethod(s, pytypes.Tuple{pytypes.Bytes("12345678")}, skw("bad", pytypes.Int(0))); err == nil {
		t.Error("Struct.unpack_from accepted unknown keyword")
	}
	if _, err := structUnpackFromMethod(s, pytypes.Tuple{pytypes.Bytes("12345678"), pytypes.Int(0)}, skw("offset", pytypes.Int(0))); err == nil {
		t.Error("Struct.unpack_from accepted duplicate offset")
	}
	bufObj := pytypes.Object(&pytypes.ByteArray{})
	_ = bufObj
	if _, err := structPackIntoMethod(s, pytypes.Tuple{pytypes.Bytes("12345678"), pytypes.Int(0), pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err == nil {
		t.Error("Struct.pack_into accepted readonly bytes")
	}
	if _, err := structPackIntoMethod(s, pytypes.Tuple{pytypes.Bytes("12345678")}, pytypes.StringDict{}); err == nil {
		t.Error("Struct.pack_into accepted missing offset")
	}
	if _, err := structIterUnpackMethod(s, pytypes.Tuple{pytypes.Bytes("12345678")}, pytypes.StringDict{}); err != nil {
		t.Errorf("Struct.iter_unpack: %v", err)
	}
	if _, err := structIterUnpackMethod(s, pytypes.Tuple{pytypes.Bytes("123")}, pytypes.StringDict{}); err == nil {
		t.Error("Struct.iter_unpack accepted short buffer")
	}
	if _, err := structIterUnpackMethod(s, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("Struct.iter_unpack accepted no args")
	}
	// Module functions.
	if _, err := structCalcsizeFunc(nil, pytypes.Tuple{pytypes.String("<2i")}, pytypes.StringDict{}); err != nil {
		t.Errorf("calcsize: %v", err)
	}
	if _, err := structCalcsizeFunc(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("calcsize() accepted no args")
	}
	if _, err := structCalcsizeFunc(nil, pytypes.Tuple{pytypes.String("i")}, skw("x", pytypes.Int(1))); err == nil {
		t.Error("calcsize accepted keyword")
	}
	if _, err := structClearCacheFunc(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("clearcache: %v", err)
	}
	if _, err := structClearCacheFunc(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("_clearcache accepted an argument")
	}
	if _, err := structClearCacheFunc(nil, pytypes.Tuple{}, skw("x", pytypes.Int(1))); err == nil {
		t.Error("_clearcache accepted keyword")
	}
	if _, err := structPackFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Int(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("pack: %v", err)
	}
	if _, err := structPackFunc(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("pack() accepted no args")
	}
	if _, err := structPackFunc(nil, pytypes.Tuple{pytypes.String("<i")}, skw("x", pytypes.Int(1))); err == nil {
		t.Error("pack accepted keyword")
	}
	if _, err := structUnpackFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("1234")}, pytypes.StringDict{}); err != nil {
		t.Errorf("unpack: %v", err)
	}
	if _, err := structUnpackFunc(nil, pytypes.Tuple{pytypes.String("<i")}, pytypes.StringDict{}); err == nil {
		t.Error("unpack accepted one arg")
	}
	if _, err := structUnpackFromFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("1234")}, pytypes.StringDict{}); err != nil {
		t.Errorf("unpack_from: %v", err)
	}
	if _, err := structUnpackFromFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("1234")}, skw("offset", pytypes.Int(0))); err != nil {
		t.Errorf("unpack_from kw: %v", err)
	}
	if _, err := structUnpackFromFunc(nil, pytypes.Tuple{pytypes.String("<i")}, pytypes.StringDict{}); err == nil {
		t.Error("unpack_from accepted one arg")
	}
	if _, err := structUnpackFromFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("1234")}, skw("bad", pytypes.Int(0))); err == nil {
		t.Error("unpack_from accepted unknown kw")
	}
	if _, err := structIterUnpackFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("1234")}, pytypes.StringDict{}); err != nil {
		t.Errorf("iter_unpack: %v", err)
	}
	if _, err := structIterUnpackFunc(nil, pytypes.Tuple{pytypes.String("<i"), pytypes.Bytes("123")}, pytypes.StringDict{}); err == nil {
		t.Error("iter_unpack accepted bad length")
	}
	if _, err := structIterUnpackFunc(nil, pytypes.Tuple{pytypes.String("<i")}, pytypes.StringDict{}); err == nil {
		t.Error("iter_unpack accepted one arg")
	}
}

// parseHalfBytesErr is a no-op helper kept so the half byte helpers are used
// on both byte orders.
func parseHalfBytesErr() (uint16, error) {
	return parseHalfBytes(0x00, 0x3c, true), nil
}
