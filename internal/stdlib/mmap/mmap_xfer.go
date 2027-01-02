// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// mmap flush, madvise, move, resize and set_name methods.

package mmap

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// mmapFlush implements mmap.flush([offset[, size]]).
func mmapFlush(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "flush() takes at most 2 arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	offset, size := 0, len(m.data)
	if len(args) >= 1 {
		var err error
		offset, err = argInt("flush", args[0])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 2 {
		var err error
		size, err = argInt("flush", args[1])
		if err != nil {
			return nil, err
		}
	}
	if offset < 0 || size < 0 || offset+size > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"flush region out of range")
	}
	if size > 0 {
		_, _, errno := syscall.Syscall(syscall.SYS_MSYNC,
			uintptr(unsafe.Pointer(&m.data[offset])), uintptr(size), uintptr(mmapConstants["MS_SYNC"]))
		if errno != 0 {
			return nil, mmapError(errno)
		}
	}
	return pytypes.None, nil
}

// mmapMadvise implements mmap.madvise(option[, start[, length]]).
func mmapMadvise(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 3 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "madvise() takes 1 to 3 arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	option, err := argInt("madvise", args[0])
	if err != nil {
		return nil, err
	}
	start, length := 0, len(m.data)
	if len(args) >= 2 {
		start, err = argInt("madvise", args[1])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 3 {
		length, err = argInt("madvise", args[2])
		if err != nil {
			return nil, err
		}
	}
	if start < 0 || length < 0 || start+length > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "madvise region out of range")
	}
	if length > 0 {
		_, _, errno := syscall.Syscall6(28, // SYS_MADVISE on linux/amd64
			uintptr(unsafe.Pointer(&m.data[start])), uintptr(length), uintptr(option), 0, 0, 0)
		if errno != 0 {
			return nil, mmapError(errno)
		}
	}
	return pytypes.None, nil
}

// mmapMove implements mmap.move(dst, src, count).
func mmapMove(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 3 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "move() takes exactly 3 arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	dst, err := argInt("move", args[0])
	if err != nil {
		return nil, err
	}
	src, err := argInt("move", args[1])
	if err != nil {
		return nil, err
	}
	count, err := argInt("move", args[2])
	if err != nil {
		return nil, err
	}
	if dst < 0 || src < 0 || count < 0 ||
		dst+count > len(m.data) || src+count > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"mmap move ranges out of range")
	}
	copy(m.data[dst:dst+count], m.data[src:src+count])
	return pytypes.None, nil
}

// mmapResize implements mmap.resize(newsize). It maps a fresh region with
// the original fd/protection/flags, copies the overlapping bytes and unmaps
// the old region, which avoids an unsafe uintptr-to-pointer conversion for
// mremap and passes go vet.
func mmapResize(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "resize() takes exactly 1 argument")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	size, err := argInt("resize", args[0])
	if err != nil {
		return nil, err
	}
	if size <= 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "mmap length must be positive")
	}
	if m.access == mmapConstants["ACCESS_READ"] || m.access == mmapConstants["ACCESS_COPY"] {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mmap can't resize a readonly or copy-on-write memory map.")
	}
	if m.anon && size > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"mmap: can't expand a shared anonymous mapping")
	}
	if len(m.data) == 0 {
		return nil, errClosed()
	}
	if size == len(m.data) {
		return pytypes.None, nil
	}
	fd := m.fd
	offset := m.offset
	if fd >= 0 {
		if err := syscall.Ftruncate(fd, offset+int64(size)); err != nil {
			return nil, mmapError(err)
		}
	}
	newData, err := syscall.Mmap(fd, offset, size, m.prot, m.flags)
	if err != nil {
		return nil, mmapError(err)
	}
	copy(newData, m.data)
	_, _, errno := syscall.Syscall(syscall.SYS_MUNMAP,
		uintptr(unsafe.Pointer(&m.data[0])), uintptr(len(m.data)), 0)
	if errno != 0 {
		_ = syscall.Munmap(newData)
		return nil, mmapError(errno)
	}
	m.data = newData
	return pytypes.None, nil
}

// mmapSetName implements mmap.set_name(name) or set_name(name, external).
func mmapSetName(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "set_name() takes 1 or 2 arguments")
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "set_name() argument must be str")
	}
	self.(*mmapObject).name = string(s)
	return pytypes.None, nil
}
