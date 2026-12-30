// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the bytearray builtin type pulled forward for phase 54.

package pytypes_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// newByteArray calls bytearray(*args, **kwargs).
func newByteArray(t *testing.T, args pytypes.Tuple, kwargs pytypes.StringDict) *pytypes.ByteArray {
	t.Helper()
	obj, err := pytypes.Call(pytypes.ByteArrayType, args, kwargs)
	if err != nil {
		t.Fatalf("bytearray(%v) failed: %v", args, err)
	}
	ba, ok := obj.(*pytypes.ByteArray)
	if !ok {
		t.Fatalf("bytearray returned %T", obj)
	}
	return ba
}

// TestByteArrayConstruction covers every constructor form and error.
func TestByteArrayConstruction(t *testing.T) {
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{}, pytypes.NewStringDict())); got != "bytearray(b'')" {
		t.Errorf("empty = %s", got)
	}
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{pytypes.Int(3)}, pytypes.NewStringDict())); got != "bytearray(b'\\x00\\x00\\x00')" {
		t.Errorf("bytearray(3) = %s", got)
	}
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{pytypes.Bytes("ab")}, pytypes.NewStringDict())); got != "bytearray(b'ab')" {
		t.Errorf("bytearray(bytes) = %s", got)
	}
	other := newByteArray(t, pytypes.Tuple{pytypes.Bytes("xy")}, pytypes.NewStringDict())
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{other}, pytypes.NewStringDict())); got != "bytearray(b'xy')" {
		t.Errorf("bytearray(bytearray) = %s", got)
	}
	list := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(255)})
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{list}, pytypes.NewStringDict())); got != "bytearray(b'\\x01\\xff')" {
		t.Errorf("bytearray(list) = %s", got)
	}
	enc := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: pytypes.String("utf-8")})
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{pytypes.String("hé")}, enc)); got != "bytearray(b'h\\xc3\\xa9')" {
		t.Errorf("bytearray(str, utf-8) = %s", got)
	}
	latin := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: pytypes.String("latin-1")})
	if got := pytypes.DebugRepr(newByteArray(t, pytypes.Tuple{pytypes.String("é")}, latin)); got != "bytearray(b'\\xe9')" {
		t.Errorf("bytearray(str, latin-1) = %s", got)
	}
	errCases := []struct {
		name string
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{"negative", pytypes.Tuple{pytypes.Int(-1)}, pytypes.NewStringDict(), "negative count"},
		{"str no encoding", pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict(), "string argument without an encoding"},
		{"enc no source", nil, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: pytypes.String("utf-8")}), "encoding or errors without sequence argument"},
		{"bad byte", pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(256)})}, pytypes.NewStringDict(), "byte must be in range"},
		{"bad item", pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.String("x")})}, pytypes.NewStringDict(), "cannot be interpreted as an integer"},
		{"extra kw", pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "nope", Value: pytypes.Int(1)}), "unexpected keyword"},
		{"too many", pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3), pytypes.Int(4)}, pytypes.NewStringDict(), "at most"},
		{"unknown encoding", pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: pytypes.String("bogus")}), "unknown encoding"},
	}
	for _, tc := range errCases {
		_, err := pytypes.Call(pytypes.ByteArrayType, tc.args, tc.kw)
		if err == nil {
			t.Errorf("%s: succeeded, want error %q", tc.name, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %q, want substring %q", tc.name, err.Error(), tc.want)
		}
	}
}

// TestByteArrayMethods covers indexing, slicing, assignment, iteration,
// hashing, equality, concatenation, contains, find, take_bytes and append.
func TestByteArrayMethods(t *testing.T) {
	ba := newByteArray(t, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if n, err := ba.M__len__(); err != nil || n != pytypes.Int(3) {
		t.Errorf("len = %v, %v", n, err)
	}
	if b, err := ba.M__getitem__(pytypes.Int(1)); err != nil || b != pytypes.Int('b') {
		t.Errorf("ba[1] = %v, %v", b, err)
	}
	if b, err := ba.M__getitem__(pytypes.Int(-1)); err != nil || b != pytypes.Int('c') {
		t.Errorf("ba[-1] = %v, %v", b, err)
	}
	if _, err := ba.M__getitem__(pytypes.Int(9)); err == nil {
		t.Error("ba[9] succeeded")
	}
	sl := pytypes.NewSlice(pytypes.Int(1), pytypes.Int(3), pytypes.Int(1))
	if s, err := ba.M__getitem__(sl); err != nil || pytypes.DebugRepr(s) != "bytearray(b'bc')" {
		t.Errorf("ba[1:3] = %v, %v", s, err)
	}
	rev := pytypes.NewSlice(pytypes.None, pytypes.None, pytypes.Int(-1))
	if s, err := ba.M__getitem__(rev); err != nil || pytypes.DebugRepr(s) != "bytearray(b'cba')" {
		t.Errorf("ba[::-1] = %v, %v", s, err)
	}
	// Set integer index.
	if _, err := ba.M__setitem__(pytypes.Int(0), pytypes.Int('z')); err != nil {
		t.Errorf("setitem int: %v", err)
	}
	if b, _ := ba.M__getitem__(pytypes.Int(0)); b != pytypes.Int('z') {
		t.Errorf("after setitem ba[0] = %v", b)
	}
	for _, tc := range []struct {
		key, val pytypes.Object
		want     string
	}{
		{pytypes.Int(0), pytypes.Int(256), "byte must be in range"},
		{pytypes.Int(9), pytypes.Int(1), "index out of range"},
		{pytypes.Int(0), pytypes.String("x"), "cannot be interpreted as an integer"},
	} {
		if _, err := ba.M__setitem__(tc.key, tc.val); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("setitem(%v,%v) error = %v, want %q", tc.key, tc.val, err, tc.want)
		}
	}
	// Slice assignment with bytes and iterable, extension slice mismatch and
	// step assignment.
	ba2 := newByteArray(t, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	one := pytypes.NewSlice(pytypes.Int(1), pytypes.Int(2), pytypes.Int(1))
	if _, err := ba2.M__setitem__(one, pytypes.Bytes("XY")); err != nil || pytypes.DebugRepr(ba2) != "bytearray(b'aXYc')" {
		t.Errorf("slice assign bytes = %v, %v", pytypes.DebugRepr(ba2), err)
	}
	if _, err := ba2.M__setitem__(one, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(90)})); err != nil || pytypes.DebugRepr(ba2) != "bytearray(b'aZYc')" {
		t.Errorf("slice assign list = %v, %v", pytypes.DebugRepr(ba2), err)
	}
	ext := pytypes.NewSlice(pytypes.Int(0), pytypes.Int(5), pytypes.Int(2))
	extWrong := pytypes.NewSlice(pytypes.Int(0), pytypes.Int(5), pytypes.Int(2))
	if _, err := ba2.M__setitem__(extWrong, pytypes.Bytes("X")); err == nil || !strings.Contains(err.Error(), "extended slice") {
		t.Errorf("extended slice mismatch error = %v", err)
	}
	if _, err := ba2.M__setitem__(ext, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(65), pytypes.Int(66)})); err != nil {
		t.Errorf("extended slice assign: %v", err)
	}
	if _, err := ba2.M__setitem__(one, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(999)})); err == nil {
		t.Error("slice assign invalid byte succeeded")
	}
	if _, err := ba2.M__setitem__(one, pytypes.NewListFromItems([]pytypes.Object{pytypes.String("x")})); err == nil {
		t.Error("slice assign non-int succeeded")
	}
	if _, err := ba2.M__setitem__(one, pytypes.Int(1)); err == nil {
		t.Error("slice assign non-iterable succeeded")
	}
	// Iterator.
	itObj, err := ba.M__iter__()
	if err != nil {
		t.Fatalf("iter: %v", err)
	}
	it := itObj.(pytypes.I_iterator)
	var vals []byte
	for {
		item, err := it.M__next__()
		if err != nil {
			break
		}
		vals = append(vals, byte(item.(pytypes.Int)))
	}
	if string(vals) != "zbc" {
		t.Errorf("iter values = %v", string(vals))
	}
	// repr/str/bytes.
	if _, err := ba.M__repr__(); err != nil {
		t.Errorf("repr err = %v", err)
	}
	if s, err := ba.M__str__(); err != nil || s != pytypes.String("bytearray(b'zbc')") {
		t.Errorf("str = %v, %v", s, err)
	}
	if b, err := ba.M__bytes__(); err != nil || string(b.(pytypes.Bytes)) != "zbc" {
		t.Errorf("bytes() = %v, %v", b, err)
	}
	// Equality and concatenation.
	if eq, err := ba.M__eq__(pytypes.Bytes("zbc")); err != nil || eq != pytypes.True {
		t.Errorf("eq bytes = %v, %v", eq, err)
	}
	if eq, err := ba.M__eq__(pytypes.Bytes("x")); err != nil || eq != pytypes.False {
		t.Errorf("ne bytes = %v, %v", eq, err)
	}
	if ne, err := ba.M__ne__(pytypes.Bytes("x")); err != nil || ne != pytypes.True {
		t.Errorf("M__ne__ = %v, %v", ne, err)
	}
	if v, err := ba.M__eq__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("eq int = %v, %v", v, err)
	}
	if v, err := ba.M__ne__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("ne int = %v, %v", v, err)
	}
	added, err := ba.M__add__(pytypes.Bytes("!"))
	if err != nil || pytypes.DebugRepr(added) != "bytearray(b'zbc!')" {
		t.Errorf("ba + b'!' = %v, %v", added, err)
	}
	if v, err := ba.M__add__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("ba + 1 = %v, %v", v, err)
	}
	iadd, err := ba.M__iadd__(pytypes.Bytes("?"))
	if err != nil || iadd != ba || pytypes.DebugRepr(ba) != "bytearray(b'zbc?')" {
		t.Errorf("ba += b'?' = %v, %v", iadd, err)
	}
	if v, err := ba.M__iadd__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("ba += 1 = %v, %v", v, err)
	}
	// Contains.
	if v, err := ba.M__contains__(pytypes.Int('z')); err != nil || v != pytypes.True {
		t.Errorf("contains int = %v, %v", v, err)
	}
	if v, err := ba.M__contains__(pytypes.Bytes("bc")); err != nil || v != pytypes.True {
		t.Errorf("contains bytes = %v, %v", v, err)
	}
	if v, err := ba.M__contains__(pytypes.Bytes("")); err != nil || v != pytypes.True {
		t.Errorf("contains empty = %v, %v", v, err)
	}
	if v, err := ba.M__contains__(pytypes.Int('!')); err != nil || v != pytypes.False {
		t.Errorf("contains missing int = %v, %v", v, err)
	}
	if _, err := ba.M__contains__(pytypes.Int(256)); err == nil {
		t.Error("contains(256) succeeded")
	}
	if _, err := ba.M__contains__(pytypes.String("z")); err == nil {
		t.Error("contains str succeeded")
	}
	// find and take_bytes and append.
	ba3 := newByteArray(t, pytypes.Tuple{pytypes.Bytes("abca")}, pytypes.NewStringDict())
	find := func(args ...pytypes.Object) (pytypes.Object, error) {
		return byteArrayFindQuick(ba3, args)
	}
	if v, err := find(pytypes.Int('a')); err != nil || v != pytypes.Int(0) {
		t.Errorf("find(a) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Int('a'), pytypes.Int(1)); err != nil || v != pytypes.Int(3) {
		t.Errorf("find(a, 1) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Bytes("ca"), pytypes.Int(0), pytypes.Int(3)); err != nil || v != pytypes.Int(-1) {
		t.Errorf("find(ca,0,3) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Int('a'), pytypes.Int(-2)); err != nil || v != pytypes.Int(3) {
		t.Errorf("find(a,-2) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Int('a'), pytypes.Int(0), pytypes.Int(-2)); err != nil || v != pytypes.Int(0) {
		t.Errorf("find(a,0,-2) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Int('a'), pytypes.Int(9)); err != nil || v != pytypes.Int(-1) {
		t.Errorf("find(a,9) = %v, %v", v, err)
	}
	if v, err := find(pytypes.Int('a'), pytypes.Int(3), pytypes.Int(1)); err != nil || v != pytypes.Int(-1) {
		t.Errorf("find(a,3,1) = %v, %v", v, err)
	}
	if _, err := find(pytypes.Int(999)); err == nil {
		t.Error("find(999) succeeded")
	}
	if _, err := find(pytypes.String("a")); err == nil {
		t.Error("find('a') succeeded")
	}
	// take_bytes and append and SreBuffer.
	take, err := callMethod(ba3, "take_bytes", nil, pytypes.NewStringDict())
	if err != nil || string(take.(pytypes.Bytes)) != "abca" {
		t.Errorf("take_bytes = %v, %v", take, err)
	}
	if _, err := callMethod(ba3, "take_bytes", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("take_bytes(1) succeeded")
	}
	if _, err := callMethod(ba3, "append", pytypes.Tuple{pytypes.Int('d')}, pytypes.NewStringDict()); err != nil {
		t.Fatalf("append(d): %v", err)
	}
	if string(ba3.SreBuffer()) != "abcad" {
		t.Errorf("after append SreBuffer = %q", ba3.SreBuffer())
	}
	for _, tc := range []struct {
		name string
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{"append noargs", pytypes.Tuple{}, pytypes.NewStringDict(), "takes exactly one argument"},
		{"append kw", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)}), "takes no keyword arguments"},
		{"append big", pytypes.Tuple{pytypes.Int(999)}, pytypes.NewStringDict(), "byte must be in range"},
		{"append str", pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict(), "cannot be interpreted as an integer"},
		{"find noargs", pytypes.Tuple{}, pytypes.NewStringDict(), "between 1 and 3"},
		{"find too many", pytypes.Tuple{pytypes.Int(1), pytypes.Int(0), pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict(), "between 1 and 3"},
		{"find kw", pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)}), "takes no keyword arguments"},
		{"find bad start", pytypes.Tuple{pytypes.Int(1), pytypes.String("a")}, pytypes.NewStringDict(), "cannot be interpreted as an integer"},
	} {
		if _, err := callMethod(ba3, strings.Split(tc.name, " ")[0], tc.args, tc.kw); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", tc.name, err, tc.want)
		}
	}
	// bytearray is unhashable.
	if _, err := pytypes.Hash(ba); err == nil || !strings.Contains(err.Error(), "unhashable") {
		t.Errorf("Hash(bytearray) = %v", err)
	}
}

// byteArrayFindQuick calls bytearray.find with the given positional arguments.
func byteArrayFindQuick(ba *pytypes.ByteArray, args []pytypes.Object) (pytypes.Object, error) {
	return callMethod(ba, "find", pytypes.Tuple(args), pytypes.NewStringDict())
}

// callMethod looks up and calls a method registered on the bytearray type.
func callMethod(ba pytypes.Object, name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	m, err := pytypes.GetAttrString(ba, name)
	if err != nil {
		return nil, err
	}
	return pytypes.Call(m, args, kwargs)
}
