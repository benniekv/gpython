// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// mmap file-position, read/write and search methods.

package mmap

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// mmapClose implements mmap.close().
func mmapClose(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "close() takes no arguments")
	}
	m := self.(*mmapObject)
	if m.closed {
		return pytypes.None, nil
	}
	if len(m.data) > 0 {
		// Use SYS_MUNMAP directly: syscall.Munmap rejects a mapping shrunk by
		// mremap to a non-page length with EINVAL, whereas Linux munmap rounds
		// the length up and succeeds (CPython's mmap.close relies on it).
		_, _, errno := syscall.Syscall(syscall.SYS_MUNMAP,
			uintptr(unsafe.Pointer(&m.data[0])), uintptr(len(m.data)), 0)
		if errno != 0 {
			return nil, mmapError(errno)
		}
	}
	m.data = nil
	m.closed = true
	return pytypes.None, nil
}

// mmapSize implements mmap.size().
func mmapSize(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "size() takes no arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	return pytypes.Int(len(m.data)), nil
}

// mmapTell implements mmap.tell().
func mmapTell(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "tell() takes no arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	return pytypes.Int(m.pos), nil
}

// mmapSeek implements mmap.seek(pos[, whence]).
func mmapSeek(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "seek() takes 1 or 2 arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	pos, err := argInt("seek", args[0])
	if err != nil {
		return nil, err
	}
	whence := 0
	if len(args) == 2 {
		whence, err = argInt("seek", args[1])
		if err != nil {
			return nil, err
		}
	}
	var base int
	switch whence {
	case 0:
		base = 0
	case 1:
		base = m.pos
	case 2:
		base = len(m.data)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unknown whence value: %d", whence)
	}
	target := base + pos
	if target < 0 || target > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "seek out of range")
	}
	m.pos = target
	return pytypes.Int(target), nil
}

// mmapSeekable implements mmap.seekable().
func mmapSeekable(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return pytypes.True, nil
}

// mmapRead implements mmap.read([n]).
func mmapRead(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "read() takes at most 1 argument")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	n := len(m.data) - m.pos
	if len(args) == 1 {
		var err error
		n, err = argInt("read", args[0])
		if err != nil {
			return nil, err
		}
		if n < 0 || m.pos+n > len(m.data) {
			n = len(m.data) - m.pos
		}
	}
	out := append([]byte(nil), m.data[m.pos:m.pos+n]...)
	m.pos += n
	return pytypes.Bytes(out), nil
}

// mmapReadByte implements mmap.read_byte().
func mmapReadByte(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "read_byte() takes no arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	if m.pos >= len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "read byte out of range")
	}
	b := m.data[m.pos]
	m.pos++
	return pytypes.Int(b), nil
}

// mmapReadline implements mmap.readline().
func mmapReadline(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "readline() takes no arguments")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	start := m.pos
	end := start
	for end < len(m.data) && m.data[end] != '\n' {
		end++
	}
	if end < len(m.data) {
		end++
	}
	out := append([]byte(nil), m.data[start:end]...)
	m.pos = end
	return pytypes.Bytes(out), nil
}

// mmapWrite implements mmap.write(bytes).
func mmapWrite(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "write() takes exactly 1 argument")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	b, err := bytesValue(args[0])
	if err != nil {
		return nil, err
	}
	end := m.pos + len(b)
	if end > len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "data out of range")
	}
	copy(m.data[m.pos:end], b)
	m.pos = end
	return pytypes.None, nil
}

// mmapWriteByte implements mmap.write_byte(byte).
func mmapWriteByte(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "write_byte() takes exactly 1 argument")
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	var b byte
	switch v := args[0].(type) {
	case pytypes.Int:
		if v < 0 || v > 255 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"write_byte() argument must be a byte")
		}
		b = byte(v)
	default:
		raw, err := bytesValue(args[0])
		if err != nil {
			return nil, err
		}
		if len(raw) != 1 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"write_byte() argument must be a byte")
		}
		b = raw[0]
	}
	if m.pos >= len(m.data) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "write byte out of range")
	}
	m.data[m.pos] = b
	m.pos++
	return pytypes.None, nil
}

// mmapFind implements mmap.find(sub[, start[, end]]).
func mmapFind(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return mmapSearch(self, args, kwargs, false)
}

// mmapRfind implements mmap.rfind(sub[, start[, end]]).
func mmapRfind(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return mmapSearch(self, args, kwargs, true)
}

// mmapSearch implements find/rfind using CPython's bytes search bounds.
func mmapSearch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict, reverse bool) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 3 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"find() takes 1 to 3 arguments (%d given)", len(args))
	}
	m := self.(*mmapObject)
	if err := m.checkOpen(); err != nil {
		return nil, err
	}
	sub, err := bytesValue(args[0])
	if err != nil {
		return nil, err
	}
	start, stop := m.pos, len(m.data)
	if len(args) >= 2 {
		start, err = argInt("find", args[1])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 3 {
		stop, err = argInt("find", args[2])
		if err != nil {
			return nil, err
		}
	}
	if start < 0 {
		start += len(m.data)
	}
	if stop < 0 {
		stop += len(m.data)
	}
	if start < 0 {
		start = 0
	}
	if stop > len(m.data) {
		stop = len(m.data)
	}
	if start > stop || start > len(m.data) {
		return pytypes.Int(-1), nil
	}
	window := m.data[start:stop]
	if !reverse {
		for i := 0; i+len(sub) <= len(window); i++ {
			if equalBytes(window[i:i+len(sub)], sub) {
				return pytypes.Int(start + i), nil
			}
		}
		return pytypes.Int(-1), nil
	}
	for i := len(window) - len(sub); i >= 0; i-- {
		if equalBytes(window[i:i+len(sub)], sub) {
			return pytypes.Int(start + i), nil
		}
	}
	return pytypes.Int(-1), nil
}

// equalBytes reports byte-slice equality.
func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
