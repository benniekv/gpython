// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"strings"
	"testing"
)

// TestPhase63OSError covers OSError construction, errno subclasses, attribute
// defaults and str() formatting.
func TestPhase63OSError(t *testing.T) {
	e := NewOSError(2, OSErrorStrerror(2), String("/no/such"))
	if e.Base != FileNotFoundError {
		t.Fatalf("base for errno 2 = %v; want FileNotFoundError", e.Base.Name)
	}
	if v, ok := e.Dict.Get("errno"); !ok || v != Object(Int(2)) {
		t.Errorf("errno = %v, %v", v, ok)
	}
	if v, ok := e.Dict.Get("strerror"); !ok || v != Object(String("No such file or directory")) {
		t.Errorf("strerror = %v, %v", v, ok)
	}
	if v, ok := e.Dict.Get("filename"); !ok || v != Object(String("/no/such")) {
		t.Errorf("filename = %v, %v", v, ok)
	}
	if _, ok := e.Dict.Get("filename2"); ok {
		t.Error("filename2 set without a fourth argument")
	}
	s, err := e.M__str__()
	if err != nil {
		t.Fatal(err)
	}
	if want := "[Errno 2] No such file or directory: '/no/such'"; s != Object(String(want)) {
		t.Errorf("str(OSError) = %q; want %q", s, want)
	}
	for errnoVal, want := range map[int]*Type{
		11: BlockingIOError, 32: BrokenPipeError, 10: ChildProcessError,
		103: ConnectionAbortedError, 111: ConnectionRefusedError,
		104: ConnectionResetError, 17: FileExistsError, 21: IsADirectoryError,
		20: NotADirectoryError, 13: PermissionError, 3: ProcessLookupError,
		110: TimeoutError, 1: PermissionError, 38: OSError,
	} {
		got := NewOSError(errnoVal, OSErrorStrerror(errnoVal), nil).Base
		if got != want {
			t.Errorf("errno %d maps to %s; want %s", errnoVal, got.Name, want.Name)
		}
	}
	plain := NewOSError(99999, OSErrorStrerror(99999), nil)
	if plain.Base != OSError || !strings.Contains(plain.Error(), "Unknown error 99999") {
		t.Errorf("unknown errno = %v, %q", plain.Base, plain.Error())
	}
	if OSErrorStrerror(13) != "Permission denied" || OSErrorStrerror(21) != "Is a directory" {
		t.Errorf("strerror texts = %q, %q", OSErrorStrerror(13), OSErrorStrerror(21))
	}
	// OSError() with no errno args has None for the errno attributes.
	noArgs, err := ExceptionNew(OSError, Tuple{}, StringDict{})
	if err != nil {
		t.Fatal(err)
	}
	exc := noArgs.(*Exception)
	for _, name := range []string{"errno", "strerror", "filename", "filename2"} {
		v, err := exc.M__getattr__(name)
		if err != nil || v != Object(None) {
			t.Errorf("OSError.%s = %v, %v; want None", name, v, err)
		}
	}
	// getattr on a non-OSError stays an AttributeError.
	other, _ := ExceptionNew(ValueError, Tuple{String("x")}, StringDict{})
	if _, err := other.(*Exception).M__getattr__("errno"); err == nil {
		t.Error("ValueError.errno resolved")
	}
	fname2 := NewOSError(17, OSErrorStrerror(17), String("a"))
	fname2.Dict.Set("filename2", String("b"))
	str2, _ := fname2.M__str__()
	if want := "[Errno 17] File exists: 'a' -> 'b'"; str2 != Object(String(want)) {
		t.Errorf("filename2 str = %q; want %q", str2, want)
	}
}

// TestPhase63HandledException covers the per-context handled-exception state
// used by bare raise across function calls.
func TestPhase63HandledException(t *testing.T) {
	ctx := &hookContext{}
	if got := GetHandledException(ctx); got.IsSet() {
		t.Errorf("fresh context handled exception = %v", got)
	}
	SetHandledException(ctx, ExceptionInfo{Type: ValueError, Value: &Exception{Base: ValueError}})
	got := GetHandledException(ctx)
	if !got.IsSet() || got.Type != ValueError {
		t.Errorf("handled exception = %v", got)
	}
	other := &hookContext{}
	if got := GetHandledException(other); got.IsSet() {
		t.Error("handled exception leaked between contexts")
	}
	SetHandledException(ctx, ExceptionInfo{})
	if got := GetHandledException(ctx); got.IsSet() {
		t.Errorf("cleared handled exception = %v", got)
	}
	SetHandledException(nil, ExceptionInfo{Type: ValueError})
	if got := GetHandledException(nil); got.IsSet() {
		t.Error("nil context handled exception set")
	}
}

// TestPhase63ContainsAndEncoding covers list/tuple __contains__ and the bytes
// and str encoding constructor paths added for the carried modules.
func TestPhase63ContainsAndEncoding(t *testing.T) {
	l := NewListFromItems([]Object{String("a"), String("b")})
	if got, err := listContains(Object(ListType), Tuple{l, String("b")}); err != nil || got != Object(True) {
		t.Errorf("list.__contains__(b) = %v, %v", got, err)
	}
	if got, err := listContains(Object(ListType), Tuple{l, String("z")}); err != nil || got != Object(False) {
		t.Errorf("list.__contains__(z) = %v, %v", got, err)
	}
	if got, err := listContains(l, Tuple{String("a")}); err != nil || got != Object(True) {
		t.Errorf("bound list contains = %v, %v", got, err)
	}
	if v, _ := ListType.Dict.Get("__contains__"); v == nil {
		t.Error("list.__contains__ method missing from list type")
	}
	if _, err := listContains(Object(ListType), Tuple{}); err == nil {
		t.Error("list.__contains__() accepted")
	}
	tup := Tuple{String("x"), Int(1)}
	if got, err := tupleContains(Object(TupleType), Tuple{tup, Int(1)}); err != nil || got != Object(True) {
		t.Errorf("tuple.__contains__(1) = %v, %v", got, err)
	}
	if got, err := tupleContains(tup, Tuple{String("q")}); err != nil || got != Object(False) {
		t.Errorf("tuple contains q = %v, %v", got, err)
	}
	if v, _ := TupleType.Dict.Get("__contains__"); v == nil {
		t.Error("tuple.__contains__ method missing from tuple type")
	}
	if _, err := tupleContains(Object(TupleType), Tuple{}); err == nil {
		t.Error("tuple.__contains__() accepted")
	}
	// str(bytes, 'latin1') decodes instead of returning the bytes repr.
	s, err := StrNew(StringType, Tuple{Bytes{'a', 0xe9}, String("latin1")}, StringDict{})
	if err != nil || s != Object(String("aé")) {
		t.Errorf("str(bytes, latin1) = %q, %v", s, err)
	}
	if _, err := StrNew(StringType, Tuple{String("x"), String("latin1")}, StringDict{}); err == nil {
		t.Error("str(str, latin1) accepted")
	}
	// bytes(str, 'ascii') encodes through the string encoder.
	b, err := BytesNew(BytesType, Tuple{String("abc"), String("ascii")}, StringDict{})
	if err != nil || string(b.(Bytes)) != "abc" {
		t.Errorf("bytes(str, ascii) = %v, %v", b, err)
	}
	if _, err := BytesNew(BytesType, Tuple{String("é"), String("ascii")}, StringDict{}); err == nil {
		t.Error("bytes(non-ascii, ascii) accepted")
	}
	if _, err := BytesNew(BytesType, Tuple{String("a"), Int(1)}, StringDict{}); err == nil {
		t.Error("bytes(str, int encoding) accepted")
	}
}
