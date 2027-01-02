// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// p63Opener is the Python-callable opener passed to open() in the tests.
type p63Opener struct {
	calls int
	path  string
}

// Type returns a ready placeholder type.
func (o *p63Opener) Type() *pytypes.Type { return pytypes.ListType }

// M__call__ opens the requested path and returns its integer file descriptor.
func (o *p63Opener) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	o.calls++
	flags, _ := pytypes.MakeGoInt(args[1])
	f, err := os.OpenFile(o.path, flags|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(int(f.Fd())), nil
}

// TestPhase63OpenerMemoryviewAndFD covers the open() opener hook,
// memoryview writes and the integer-fd path used by os.fdopen.
func TestPhase63OpenerMemoryviewAndFD(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "opened.txt")
	op := &p63Opener{path: path}
	obj, err := Open(pytypes.Tuple{pytypes.String(path), pytypes.String("w")},
		newKwargs(pytypes.DictItem{Key: "opener", Value: op}))
	if err != nil {
		t.Fatalf("Open(opener): %v", err)
	}
	s := obj.(*Stream)
	if op.calls != 1 {
		t.Errorf("opener calls = %d; want 1", op.calls)
	}
	if _, err := mWrite(s, pytypes.Tuple{pytypes.String("hello")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("write text: %v", err)
	}
	if err := s.closeStream(); err != nil {
		t.Fatalf("close text: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "hello" {
		t.Errorf("opened file = %q, %v", data, err)
	}
	// Non-callable opener fails in the call itself.
	if _, err := Open(pytypes.Tuple{pytypes.String(path), pytypes.String("r")},
		newKwargs(pytypes.DictItem{Key: "opener", Value: pytypes.String("x")})); err == nil {
		t.Error("Open(opener=str) accepted")
	}
	// memoryview passed to write() is accepted as bytes-like.
	binPath := filepath.Join(dir, "bin.dat")
	obj, err = Open(pytypes.Tuple{pytypes.String(binPath), pytypes.String("wb")}, pytypes.StringDict{})
	if err != nil {
		t.Fatal(err)
	}
	bs := obj.(*Stream)
	mv, err := pytypes.MemoryViewType.New(nil, pytypes.Tuple{pytypes.Bytes("view")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("memoryViewNew: %v", err)
	}
	if _, err := mWrite(bs, pytypes.Tuple{mv}, pytypes.StringDict{}); err != nil {
		t.Errorf("write memoryview: %v", err)
	}
	if err := bs.closeStream(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(binPath); err != nil || string(data) != "view" {
		t.Errorf("memoryview file = %q, %v", data, err)
	}
	// io.open accepts an integer fd (os.fdopen path) and closes it.
	fdPath := filepath.Join(dir, "fd.dat")
	f, err := os.OpenFile(fdPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	fd := int(f.Fd())
	obj, err = Open(pytypes.Tuple{pytypes.Int(fd), pytypes.String("w")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("Open(fd): %v", err)
	}
	fs := obj.(*Stream)
	if _, err := mWrite(fs, pytypes.Tuple{pytypes.String("via fd")}, pytypes.StringDict{}); err != nil {
		t.Errorf("write fd stream: %v", err)
	}
	if err := fs.closeStream(); err != nil {
		t.Errorf("close fd stream: %v", err)
	}
	if data, err := os.ReadFile(fdPath); err != nil || string(data) != "via fd" {
		t.Errorf("fd file = %q, %v", data, err)
	}
	if _, err := Open(pytypes.Tuple{pytypes.Int(-1), pytypes.String("r")}, pytypes.StringDict{}); err == nil {
		t.Error("Open(-1) accepted")
	}
	// closefd=False duplicates the fd so closing the stream leaves it open.
	f2, err := os.OpenFile(fdPath, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f2.Close()
	obj, err = Open(pytypes.Tuple{pytypes.Int(int(f2.Fd())), pytypes.String("r")},
		newKwargs(pytypes.DictItem{Key: "closefd", Value: pytypes.False}))
	if err != nil {
		t.Fatalf("Open(fd, closefd=False): %v", err)
	}
	if err := obj.(*Stream).closeStream(); err != nil {
		t.Errorf("close duplicated fd stream: %v", err)
	}
	if _, err := f2.Stat(); err != nil {
		t.Errorf("original fd closed by closefd=False stream: %v", err)
	}
}
