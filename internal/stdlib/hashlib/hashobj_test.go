// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the shared hash object, its Python type surface and the
// argument conversion helpers.

package hashlib

import (
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// kw builds a single-entry keyword dict for tests.
func kw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// TestHashTypeSurface checks the hash type methods, properties and the
// read-only attribute errors.
func TestHashTypeSurface(t *testing.T) {
	h := NewHash(hashType, LookupAlg("sha256"))
	if _, err := testMethod(t, h, "update", pytypes.Bytes("abc")); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	attr, err := pytypes.GetAttrString(h, "hexdigest")
	if err != nil {
		t.Fatalf("get hexdigest: %v", err)
	}
	out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
	if err != nil || out != pytypes.Object(pytypes.String("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad")) {
		t.Errorf("hexdigest = %v, %v", out, err)
	}
	if got, err := testMethod(t, h, "digest"); err != nil || !strings.HasPrefix(hexOf(got), "ba7816") {
		t.Errorf("digest = %v, %v", got, err)
	}
	copied, err := testMethod(t, h, "copy")
	if err != nil {
		t.Fatalf("copy failed: %v", err)
	}
	ch := copied.(*Hash)
	if ch.Name() != "sha256" || ch.DigestSize() != 32 || ch.BlockSize() != 64 {
		t.Errorf("copied hash attrs = %s %d %d", ch.Name(), ch.DigestSize(), ch.BlockSize())
	}
	if _, err := testMethod(t, copied, "update", pytypes.Bytes("x")); err != nil {
		t.Errorf("copied update: %v", err)
	}
	if got, _ := pytypes.GetAttrString(h, "name"); got != pytypes.Object(pytypes.String("sha256")) {
		t.Errorf("name attr = %v", got)
	}
	if got, _ := pytypes.GetAttrString(h, "digest_size"); got != pytypes.Object(pytypes.Int(32)) {
		t.Errorf("digest_size attr = %v", got)
	}
	if got, _ := pytypes.GetAttrString(h, "block_size"); got != pytypes.Object(pytypes.Int(64)) {
		t.Errorf("block_size attr = %v", got)
	}
	if _, err := pytypes.SetAttrString(h, "name", pytypes.String("x")); err == nil ||
		!strings.Contains(testErrorText(t, err), "is not writable") {
		t.Errorf("set name error = %v", err)
	}
	repr, _ := h.M__repr__()
	if !strings.HasPrefix(string(repr.(pytypes.String)), "<sha256 _hashlib.HASH object @") {
		t.Errorf("repr = %v", repr)
	}
	if err := WriteHashData(h, []byte("x")); err != nil {
		t.Errorf("WriteHashData: %v", err)
	}
	md5h := NewHash(md5TestType(t), LookupAlg("md5"))
	if rep, _ := md5h.M__repr__(); !strings.HasPrefix(string(rep.(pytypes.String)), "<_md5.md5 object at") {
		t.Errorf("md5 repr = %v", rep)
	}
}

// md5TestType builds an unregistered fixed hash type named md5 in _md5.
func md5TestType(t *testing.T) *pytypes.Type {
	t.Helper()
	typ := NewFixedHashType("md5", "_md5", "", "update doc", nil)
	if err := typ.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	return typ
}

// hexOf returns the hex encoding of a Python bytes object.
func hexOf(obj pytypes.Object) string {
	b := obj.(pytypes.Bytes)
	const digits = "0123456789abcdef"
	out := make([]byte, 0, len(b)*2)
	for _, c := range b {
		out = append(out, digits[c>>4], digits[c&0xf])
	}
	return string(out)
}

// TestHashMethodErrors checks the argument errors of the hash methods.
func TestHashMethodErrors(t *testing.T) {
	h := NewHash(md5TestType(t), LookupAlg("md5"))
	cases := []struct {
		name string
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{"update", pytypes.Tuple{}, pytypes.NewStringDict(), "takes exactly one argument (0 given)"},
		{"update", pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b")}, pytypes.NewStringDict(), "takes exactly one argument (2 given)"},
		{"update", pytypes.Tuple{pytypes.Bytes("a")}, kw("data", pytypes.Bytes("b")), "takes no keyword arguments"},
		{"update", pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
		{"update", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict(), "object supporting the buffer API required"},
		{"digest", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict(), "takes no arguments (1 given)"},
		{"digest", pytypes.Tuple{}, kw("x", pytypes.Int(1)), "takes no keyword arguments"},
		{"hexdigest", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict(), "takes no arguments (1 given)"},
		{"copy", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict(), "copy() takes no arguments"},
		{"copy", pytypes.Tuple{}, kw("x", pytypes.Int(1)), "copy() takes no arguments"},
	}
	for _, tc := range cases {
		_, err := testMethod(t, h, tc.name, tc.args...)
		if tc.kw.Len() != 0 {
			attr, _ := pytypes.GetAttrString(h, tc.name)
			_, err = pytypes.Call(attr, tc.args, tc.kw)
		}
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("%s(%v,%v) error = %v, want %q", tc.name, tc.args, tc.kw, err, tc.want)
		}
	}
	if got := h.Name(); got != "md5" {
		t.Errorf("Name = %q", got)
	}
}

// TestHashXOFMethods checks digest(length) and hexdigest(length) plus their
// argument errors.
func TestHashXOFMethods(t *testing.T) {
	h := NewHash(hashXOFType, LookupAlg("shake_128"))
	if _, err := testMethod(t, h, "update", pytypes.Bytes("abc")); err != nil {
		t.Fatalf("update: %v", err)
	}
	dig, err := testMethod(t, h, "digest", pytypes.Int(4))
	if err != nil || hexOf(dig) != "5881092d" {
		t.Errorf("digest(4) = %v, %v", dig, err)
	}
	hexd, err := testMethod(t, h, "hexdigest", pytypes.Int(4))
	if err != nil || hexd != pytypes.Object(pytypes.String("5881092d")) {
		t.Errorf("hexdigest(4) = %v, %v", hexd, err)
	}
	copied, err := testMethod(t, h, "copy")
	if err != nil {
		t.Fatalf("copy: %v", err)
	}
	if _, err := testMethod(t, copied, "update", pytypes.Bytes("d")); err != nil {
		t.Fatalf("copy update: %v", err)
	}
	if got, err := testMethod(t, h, "hexdigest", pytypes.Int(8)); err != nil || got != pytypes.Object(pytypes.String("5881092dd818bf5c")) {
		t.Errorf("original hexdigest after copy update = %v, %v", got, err)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{}, pytypes.NewStringDict(), "missing required argument 'length' (pos 1)"},
		{pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict(), "takes at most 1 argument (2 given)"},
		{pytypes.Tuple{}, kw("length", pytypes.Int(1)), ""},
		{pytypes.Tuple{}, kw("size", pytypes.Int(1)), "missing required argument 'length' (pos 1)"},
		{pytypes.Tuple{pytypes.Int(-1)}, pytypes.NewStringDict(), "length cannot be negative"},
		{pytypes.Tuple{pytypes.String("2")}, pytypes.NewStringDict(), "cannot be interpreted as an integer"},
	}
	for _, tc := range errCases {
		attr, _ := pytypes.GetAttrString(h, "digest")
		_, err := pytypes.Call(attr, tc.args, tc.kw)
		if tc.want == "" {
			if err != nil {
				t.Errorf("digest keyword length = %v", err)
			}
			continue
		}
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("digest(%v,%v) error = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
	attr, _ := pytypes.GetAttrString(h, "digest")
	_, err = pytypes.Call(attr, nil, kw("length", pytypes.Int(1)))
	_ = err
	_, err = pytypes.Call(attr, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "length", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "extra", Value: pytypes.Int(1)}))
	if err == nil || !strings.Contains(testErrorText(t, err), "takes at most 1 keyword argument (2 given)") {
		t.Errorf("two keyword args error = %v", err)
	}
}

// TestBytesLikeHelpers checks both bytes-like converters.
func TestBytesLikeHelpers(t *testing.T) {
	ba, err := pytypes.ByteArrayNew(pytypes.ByteArrayType, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("ByteArrayNew: %v", err)
	}
	mv, err := pytypes.Call(pytypes.MemoryViewType, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("memoryview: %v", err)
	}
	for _, obj := range []pytypes.Object{pytypes.Bytes("abc"), ba, mv} {
		got, err := BytesLikeHash(obj)
		if err != nil || string(got) != "abc" {
			t.Errorf("BytesLikeHash(%T) = %q, %v", obj, got, err)
		}
		got, err = BytesLike(obj)
		if err != nil || string(got) != "abc" {
			t.Errorf("BytesLike(%T) = %q, %v", obj, got, err)
		}
	}
	if _, err := BytesLikeHash(pytypes.String("x")); err == nil ||
		testErrorText(t, err) != "Strings must be encoded before hashing" {
		t.Errorf("BytesLikeHash(str) = %v", err)
	}
	if _, err := BytesLike(pytypes.String("x")); err == nil ||
		!strings.Contains(testErrorText(t, err), "a bytes-like object is required, not 'str'") {
		t.Errorf("BytesLike(str) = %v", err)
	}
	if _, err := BytesLikeHash(pytypes.Int(1)); err == nil ||
		testErrorText(t, err) != "object supporting the buffer API required" {
		t.Errorf("BytesLikeHash(int) = %v", err)
	}
	if _, err := BytesLike(pytypes.Int(1)); err == nil ||
		!strings.Contains(testErrorText(t, err), "a bytes-like object is required, not 'int'") {
		t.Errorf("BytesLike(int) = %v", err)
	}
}

// TestParseSingleDataArg checks the shared constructor parser.
func TestParseSingleDataArg(t *testing.T) {
	data, err := ParseSingleDataArg("md5", pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil || string(data) != "abc" {
		t.Errorf("positional = %q, %v", data, err)
	}
	data, err = ParseSingleDataArg("md5", nil, kw("data", pytypes.Bytes("ab")))
	if err != nil || string(data) != "ab" {
		t.Errorf("keyword = %q, %v", data, err)
	}
	if _, err := ParseSingleDataArg("md5", nil, kw("usedforsecurity", pytypes.False)); err != nil {
		t.Errorf("usedforsecurity = %v", err)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b")}, pytypes.NewStringDict(), "takes at most 1 positional argument (2 given)"},
		{pytypes.Tuple{pytypes.Bytes("a")}, kw("data", pytypes.Bytes("b")), "multiple values for argument 'data'"},
		{pytypes.Tuple{}, kw("foo", pytypes.Int(1)), "unexpected keyword argument 'foo'"},
		{pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
	}
	for _, tc := range errCases {
		if _, err := ParseSingleDataArg("md5", tc.args, tc.kw); err == nil ||
			!strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("ParseSingleDataArg(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
}

// TestIntegerHelpers checks the integer conversion helpers used by the hash
// and blake2 constructors.
func TestIntegerHelpers(t *testing.T) {
	if n, err := intArg(pytypes.Int(7)); err != nil || n != 7 {
		t.Errorf("intArg(int) = %d, %v", n, err)
	}
	if n, err := intArg(pytypes.True); err != nil || n != 1 {
		t.Errorf("intArg(True) = %d, %v", n, err)
	}
	bigInt := (*pytypes.BigInt)(big.NewInt(42))
	if n, err := intArg(bigInt); err != nil || n != 42 {
		t.Errorf("intArg(BigInt) = %d, %v", n, err)
	}
	huge := (*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))
	if _, err := intArg(huge); err == nil || !strings.Contains(testErrorText(t, err), "too large") {
		t.Errorf("intArg(huge) = %v", err)
	}
	if _, err := intRangeArg(pytypes.Float(1.5), "x", 0, 5); err == nil ||
		!strings.Contains(testErrorText(t, err), "'float' object cannot be interpreted") {
		t.Errorf("intRangeArg(float) = %v", err)
	}
	if _, err := intRangeArg(pytypes.Int(9), "x", 0, 5); err == nil ||
		testErrorText(t, err) != "'x' must be between 0 and 5" {
		t.Errorf("intRangeArg(range) = %v", err)
	}
	if n, err := uintArg(pytypes.Int(9), "leaf_size", 10); err != nil || n != 9 {
		t.Errorf("uintArg = %d, %v", n, err)
	}
	if _, err := uintArg(pytypes.Int(-1), "leaf_size", 10); err == nil ||
		testErrorText(t, err) != "Cannot convert negative int" {
		t.Errorf("uintArg negative = %v", err)
	}
	if _, err := uintArg(pytypes.Int(11), "leaf_size", 10); err == nil ||
		testErrorText(t, err) != "'leaf_size' is too large" {
		t.Errorf("uintArg large = %v", err)
	}
	if _, err := uintArg(huge, "leaf_size", 10); err == nil ||
		testErrorText(t, err) != "'leaf_size' is too large" {
		t.Errorf("uintArg big large = %v", err)
	}
	if _, err := uintArg(pytypes.String("x"), "leaf_size", 10); err == nil ||
		!strings.Contains(testErrorText(t, err), "cannot be interpreted as an integer") {
		t.Errorf("uintArg str = %v", err)
	}
	if _, err := lengthArg(pytypes.Int(-1)); err == nil || testErrorText(t, err) != "length cannot be negative" {
		t.Errorf("lengthArg(-1) = %v", err)
	}
	if n, err := IntArg(pytypes.Int(3)); err != nil || n != 3 {
		t.Errorf("IntArg = %d, %v", n, err)
	}
	if n, err := IntRangeArg(pytypes.Int(3), "x", 0, 5); err != nil || n != 3 {
		t.Errorf("IntRangeArg = %d, %v", n, err)
	}
	if n, err := UintArg(pytypes.Int(3), "x", 5); err != nil || n != 3 {
		t.Errorf("UintArg = %d, %v", n, err)
	}
}

// TestReadOnlyConstant checks the constant property helper.
func TestReadOnlyConstant(t *testing.T) {
	prop := ReadOnlyConstant("_sha3.sha3_256", "_capacity_bits", pytypes.Int(512))
	if got, err := prop.Fget(nil); err != nil || got != pytypes.Object(pytypes.Int(512)) {
		t.Errorf("Fget = %v, %v", got, err)
	}
	if err := prop.Fset(nil, pytypes.Int(1)); err == nil ||
		testErrorText(t, err) != "attribute '_capacity_bits' of '_sha3.sha3_256' objects is not writable" {
		t.Errorf("Fset = %v", err)
	}
	if err := prop.Fdel(nil); err == nil ||
		testErrorText(t, err) != "attribute '_capacity_bits' of '_sha3.sha3_256' objects is not writable" {
		t.Errorf("Fdel = %v", err)
	}
	// NewFixedHashType exposes a property from the extra map.
	typ := NewFixedHashType("x", "_x", "", "doc", map[string]pytypes.Object{"attr": prop})
	if err := typ.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	h := NewFixedHash(typ, "x", 64, 16, LookupAlg("md5").New())
	if got, err := pytypes.GetAttrString(h, "attr"); err != nil || got != pytypes.Object(pytypes.Int(512)) {
		t.Errorf("extra attr = %v, %v", got, err)
	}
}

// TestNewXOFHashType checks the XOF type's constructor refusal and properties.
func TestNewXOFHashType(t *testing.T) {
	typ := NewXOFHashType("xof", "_xof", "doc", "update doc", nil)
	if err := typ.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	if _, err := typ.New(typ, nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(testErrorText(t, err), "cannot create '_xof.xof' instances") {
		t.Errorf("New error = %v", err)
	}
	h := NewHash(typ, LookupAlg("shake_256"))
	if err := WriteHashData(h, []byte("abc")); err != nil {
		t.Errorf("WriteHashData xof: %v", err)
	}
	if out, err := testMethod(t, h, "hexdigest", pytypes.Int(2)); err != nil || out != pytypes.Object(pytypes.String("4833")) {
		t.Errorf("shake_256 hexdigest(2) = %v, %v", out, err)
	}
}
