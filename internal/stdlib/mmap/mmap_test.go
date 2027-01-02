// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mmap

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestMmap covers anonymous and file mappings, assignment, transfer methods
// and error paths.
func TestMmap(t *testing.T) {
	if pytypes.GetModuleImpl("mmap") == nil {
		t.Fatal("mmap module not registered")
	}
	aObj, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(-1), pytypes.Int(16),
		pytypes.Int(mmapConstants["MAP_SHARED"]),
		pytypes.Int(mmapConstants["PROT_READ"] | mmapConstants["PROT_WRITE"]),
		pytypes.Int(mmapConstants["ACCESS_WRITE"])}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("mmap anonymous: %v", err)
	}
	a := aObj.(*mmapObject)
	if n, _ := a.M__len__(); n != pytypes.Object(pytypes.Int(16)) {
		t.Errorf("len = %v", n)
	}
	if _, err := mmapWrite(a, pytypes.Tuple{pytypes.Bytes("hello")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := mmapWriteByte(a, pytypes.Tuple{pytypes.Int('!')}, pytypes.StringDict{}); err != nil {
		t.Fatalf("write_byte: %v", err)
	}
	if got, _ := a.M__getitem__(pytypes.Int(0)); got != pytypes.Object(pytypes.Int('h')) {
		t.Errorf("a[0] = %v; want 104", got)
	}
	if _, err := a.M__setitem__(pytypes.Int(0), pytypes.Int('H')); err != nil {
		t.Errorf("a[0] = H: %v", err)
	}
	sl := &pytypes.Slice{Step: pytypes.Int(1), Start: pytypes.Int(1), Stop: pytypes.Int(3)}
	if _, err := a.M__setitem__(sl, pytypes.Bytes("EY")); err != nil {
		t.Errorf("slice assignment: %v", err)
	}
	if got, _ := a.M__getitem__(&pytypes.Slice{Step: pytypes.Int(1), Start: pytypes.Int(0), Stop: pytypes.Int(3)}); !bytesEq(got, "HEY") {
		t.Errorf("a[0:3] = %v", got)
	}
	if _, err := a.M__setitem__(pytypes.Int(0), pytypes.Int(999)); err == nil {
		t.Error("out-of-range byte accepted")
	}
	if _, err := a.M__setitem__(pytypes.Int(0), pytypes.Bytes("xy")); err == nil {
		t.Error("two-byte assignment accepted")
	}
	if _, err := a.M__setitem__(sl, pytypes.Bytes("x")); err == nil {
		t.Error("wrong-size slice assignment accepted")
	}
	if _, err := a.M__setitem__(sl, pytypes.String("x")); err == nil {
		t.Error("string slice assignment accepted")
	}
	if _, err := mmapSeek(a, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("seek: %v", err)
	}
	if _, err := mmapSeek(a, pytypes.Tuple{pytypes.Int(-1)}, pytypes.StringDict{}); err == nil {
		t.Error("seek(-1) accepted")
	}
	if _, err := mmapSeek(a, pytypes.Tuple{pytypes.Int(2), pytypes.Int(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("seek cur: %v", err)
	}
	if got, _ := mmapTell(a, nil, pytypes.StringDict{}); got != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("tell = %v", got)
	}
	if got, err := mmapRead(a, pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil || !bytesEq(got, "Yl") {
		t.Errorf("read = %v, %v", got, err)
	}
	if got, err := mmapReadByte(a, nil, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int('o')) {
		t.Errorf("read_byte = %v, %v", got, err)
	}
	if got, err := mmapFind(a, pytypes.Tuple{pytypes.Bytes("EY")}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int(-1)) {
		t.Errorf("find from pos = %v, %v", got, err)
	}
	if _, err := mmapSeek(a, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Fatal(err)
	}
	if got, err := mmapFind(a, pytypes.Tuple{pytypes.Bytes("EY")}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("find from pos 0 = %v, %v", got, err)
	}
	if got, err := mmapRfind(a, pytypes.Tuple{pytypes.Bytes("E")}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("rfind = %v, %v", got, err)
	}
	if _, err := mmapMove(a, pytypes.Tuple{pytypes.Int(4), pytypes.Int(0), pytypes.Int(3)}, pytypes.StringDict{}); err != nil {
		t.Errorf("move: %v", err)
	}
	if got, _ := a.M__getitem__(&pytypes.Slice{Step: pytypes.Int(1), Start: pytypes.Int(4), Stop: pytypes.Int(7)}); !bytesEq(got, "HEY") {
		t.Errorf("after move = %v", got)
	}
	if _, err := mmapMove(a, pytypes.Tuple{pytypes.Int(15), pytypes.Int(0), pytypes.Int(3)}, pytypes.StringDict{}); err == nil {
		t.Error("overlapping out-of-range move accepted")
	}
	if _, err := mmapMadvise(a, pytypes.Tuple{pytypes.Int(mmapConstants["MADV_NORMAL"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("madvise: %v", err)
	}
	if _, err := mmapSetName(a, pytypes.Tuple{pytypes.Bytes("p63")}, pytypes.StringDict{}); err == nil {
		t.Error("set_name(bytes) accepted")
	}
	if _, err := mmapSetName(a, pytypes.Tuple{pytypes.String("p63")}, pytypes.StringDict{}); err != nil {
		t.Errorf("set_name: %v", err)
	}
	if a.name != "p63" {
		t.Errorf("name = %q", a.name)
	}
	if _, err := a.M__getattr__("missing"); err == nil {
		t.Error("missing attribute accepted")
	}
	if _, err := mmapResize(a, pytypes.Tuple{pytypes.Int(32)}, pytypes.StringDict{}); err == nil {
		t.Error("shared anonymous expand accepted")
	}
	if _, err := mmapResize(a, pytypes.Tuple{pytypes.Int(8)}, pytypes.StringDict{}); err != nil {
		t.Errorf("shared anonymous shrink: %v", err)
	}
	if _, err := mmapSeekable(a, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("seekable: %v", err)
	}
	if _, err := mmapClose(a, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("close: %v", err)
	}
	if _, err := mmapRead(a, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("read after close accepted")
	}
	if m, err := a.M__getattr__("closed"); err != nil || m != pytypes.True {
		t.Errorf("closed = %v", m)
	}
	// A private copy mapping cannot resize (CPython's copy-on-write rule).
	cObj, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(-1), pytypes.Int(8),
		pytypes.Int(mmapConstants["MAP_SHARED"]),
		pytypes.Int(mmapConstants["PROT_READ"] | mmapConstants["PROT_WRITE"]),
		pytypes.Int(mmapConstants["ACCESS_COPY"])}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("mmap ACCESS_COPY: %v", err)
	}
	c := cObj.(*mmapObject)
	if _, err := mmapResize(c, pytypes.Tuple{pytypes.Int(16)}, pytypes.StringDict{}); err == nil {
		t.Error("ACCESS_COPY resize accepted")
	}
	_, _ = mmapClose(c, nil, pytypes.StringDict{})
	// File-backed mapping, flush and empty-file error.
	f, err := os.CreateTemp("", "p63-mmap-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	if _, err := f.Write([]byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	mObj, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(int(f.Fd())), pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("mmap file: %v", err)
	}
	m := mObj.(*mmapObject)
	if got, _ := m.M__getitem__(&pytypes.Slice{Step: pytypes.Int(1), Start: pytypes.Int(0), Stop: pytypes.Int(4)}); !bytesEq(got, "0123") {
		t.Errorf("file mapping[0:4] = %v", got)
	}
	if _, err := mmapFlush(m, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("flush: %v", err)
	}
	_, _ = mmapClose(m, nil, pytypes.StringDict{})
	_ = f.Close()
	if _, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(-1), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("zero-length anonymous mapping accepted")
	}
	if _, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(-1), pytypes.Int(-1)}, pytypes.StringDict{}); err == nil {
		t.Error("negative length accepted")
	}
	if _, err := mmapNew(mmapType, pytypes.Tuple{pytypes.Int(-1), pytypes.Int(5), pytypes.Int(1), pytypes.Int(1), pytypes.Int(99)}, pytypes.StringDict{}); err == nil {
		t.Error("bad access accepted")
	}
	if _, err := bytesValue(pytypes.Int(1)); err == nil {
		t.Error("bytesValue(int) accepted")
	}
}

// bytesEq reports whether obj is a pytypes.Bytes equal to want.
func bytesEq(obj pytypes.Object, want string) bool {
	b, ok := obj.(pytypes.Bytes)
	return ok && string(b) == want
}
