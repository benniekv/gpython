// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package fcntl

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestFcntl covers fcntl(), ioctl(), flock() and lockf() success and errors.
func TestFcntl(t *testing.T) {
	if pytypes.GetModuleImpl("fcntl") == nil {
		t.Fatal("fcntl module not registered")
	}
	f, err := os.CreateTemp("", "p63-fcntl-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	fd := int(f.Fd())
	defer f.Close()
	if _, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["F_GETFD"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("F_GETFD = %v", err)
	}
	if got, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["F_SETFD"]), pytypes.Int(0)}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("F_SETFD = %v, %v", got, err)
	}
	if got, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["F_GETFD"])}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("F_GETFD after clear = %v, %v", got, err)
	}
	if _, err := fcntlFlock(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["LOCK_EX"] | fcntlConstants["LOCK_NB"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("flock(LOCK_EX|LOCK_NB) = %v", err)
	}
	if _, err := fcntlFlock(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["LOCK_UN"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("flock(LOCK_UN) = %v", err)
	}
	for _, cmd := range []int{fcntlConstants["LOCK_UN"], fcntlConstants["LOCK_SH"], fcntlConstants["LOCK_EX"]} {
		if _, err := fcntlLockf(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(cmd)}, pytypes.StringDict{}); err != nil {
			t.Errorf("lockf(%d) = %v", cmd, err)
		}
	}
	if _, err := fcntlLockf(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["LOCK_NB"])}, pytypes.StringDict{}); err == nil {
		t.Error("lockf(LOCK_NB) accepted")
	}
	if _, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(fcntlConstants["F_GETFD"]), pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Error("fcntl(None arg) accepted")
	}
	if _, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.String("x"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("fcntl(str fd) accepted")
	}
	if _, err := fcntlFcntl(nil, pytypes.Tuple{pytypes.Int(99999), pytypes.Int(fcntlConstants["F_GETFD"])}, pytypes.StringDict{}); err == nil {
		t.Error("fcntl(bad fd) accepted")
	}
	if _, err := fcntlFlock(nil, pytypes.Tuple{pytypes.Int(fd)}, pytypes.StringDict{}); err == nil {
		t.Error("flock(short) accepted")
	}
	if _, err := fcntlLockf(nil, pytypes.Tuple{pytypes.Int(fd)}, pytypes.StringDict{}); err == nil {
		t.Error("lockf(short) accepted")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if _, err := w.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	buf, err := fcntlIoctl(nil, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(0x541B), pytypes.Bytes([]byte{0, 0, 0, 0})}, pytypes.StringDict{})
	if err != nil {
		t.Errorf("ioctl(FIONREAD) = %v", err)
	} else if b, ok := buf.(pytypes.Bytes); !ok || len(b) != 4 {
		t.Errorf("ioctl buffer = %v", buf)
	}
	if _, err := fcntlIoctl(nil, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(0x541B), pytypes.Bytes([]byte{0, 0, 0, 0}), pytypes.False}, pytypes.StringDict{}); err != nil {
		t.Errorf("ioctl mutate=False = %v", err)
	}
	if _, err := fcntlIoctl(nil, pytypes.Tuple{pytypes.Int(99999), pytypes.Int(0x541B), pytypes.Bytes([]byte{0, 0, 0, 0})}, pytypes.StringDict{}); err == nil {
		t.Error("ioctl(bad fd) accepted")
	}
}
