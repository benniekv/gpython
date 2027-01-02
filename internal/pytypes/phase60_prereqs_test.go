// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for phase 60 prerequisites in pytypes: the CPython float hash
// and bytearray slice assignment preserving an existing memoryview.

package pytypes

import (
	"math"
	"testing"
)

// TestHashFloatCPython checks hashFloat against CPython 3.15's _Py_HashDouble
// values measured with python3.15.
func TestHashFloatCPython(t *testing.T) {
	cases := map[float64]int64{
		1.5:                  1152921504606846977,
		0.5:                  1152921504606846976,
		2.5:                  1152921504606846978,
		-1.5:                 -1152921504606846977,
		1.0:                  1,
		0.0:                  0,
		3.14159:              326484311674566659,
		1e100:                1822893315824342674,
		math.Inf(1):          314159,
		math.Inf(-1):         -314159,
		math.Copysign(0, -1): 0,
	}
	for in, want := range cases {
		if got := hashFloat(in); got != want {
			t.Errorf("hashFloat(%v) = %d, want %d", in, got, want)
		}
	}
	if hull := hashFloat(2.5); hull != hashFloat(2.5) {
		t.Error("hashFloat not deterministic")
	}
	if hashFloat(math.NaN()) != hashFloat(math.NaN()) {
		t.Error("hashFloat(NaN) not deterministic")
	}
}

// TestByteArraySlicePreservesMemoryView checks that a same-length bytearray
// slice assignment writes in place so an existing memoryview observes it.
func TestByteArraySlicePreservesMemoryView(t *testing.T) {
	obj, err := ByteArrayNew(ByteArrayType, Tuple{Bytes("abcde")}, NewStringDict())
	if err != nil {
		t.Fatalf("ByteArrayNew: %v", err)
	}
	ba := obj.(*ByteArray)
	viewObj, err := memoryViewNew(MemoryViewType, Tuple{ba}, NewStringDict())
	if err != nil {
		t.Fatalf("memoryViewNew: %v", err)
	}
	view := viewObj.(*MemoryView)
	if _, err := ba.M__setitem__(NewSlice(Int(0), Int(3), None), Bytes("xyz")); err != nil {
		t.Fatalf("slice assign: %v", err)
	}
	bytesObj, err := view.M__bytes__()
	if err != nil || string(bytesObj.(Bytes)) != "xyzde" {
		t.Errorf("view after same-length slice = %v, %v", bytesObj, err)
	}
	// A length-changing assignment still works and resizes the array.
	if _, err := ba.M__setitem__(NewSlice(Int(1), Int(2), None), Bytes("1234")); err != nil {
		t.Fatalf("resize slice assign: %v", err)
	}
	if string(ba.SreBuffer()) != "x1234zde" {
		t.Errorf("bytearray after resize = %q", string(ba.SreBuffer()))
	}
}
