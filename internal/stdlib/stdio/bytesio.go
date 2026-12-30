// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// BytesIO: the in-memory binary stream.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// BytesIONew constructs a BytesIO object.
func BytesIONew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var initial pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "|O:BytesIO",
		[]string{"initial_bytes"}, &initial); err != nil {
		return nil, err
	}
	var data []byte
	// CPython 3.15.2 accepts BytesIO(None) as an empty buffer.
	if initial != nil && initial != pytypes.None {
		b, err := bytesArg(initial)
		if err != nil {
			return nil, err
		}
		data = append([]byte(nil), []byte(b)...)
	}
	return newBytesIO(data), nil
}

// newBytesIO creates a BytesIO stream over a copy of data.
func newBytesIO(data []byte) *Stream {
	return &Stream{
		kind: kindBytesIO,
		typ:  BytesIOType,
		buf:  data,
	}
}

// bytesIORead implements BytesIO.read.
func (s *Stream) bytesIORead(n int64) (pytypes.Object, error) {
	if err := s.checkClosed("read"); err != nil {
		return nil, err
	}
	if s.pos >= len(s.buf) {
		return pytypes.Bytes{}, nil
	}
	end := len(s.buf)
	if n >= 0 && int64(end-s.pos) > n {
		end = s.pos + int(n)
	}
	out := append([]byte(nil), s.buf[s.pos:end]...)
	s.pos = end
	return pytypes.Bytes(out), nil
}

// bytesIOWrite writes b at the current position, overwriting and extending
// the buffer with NUL bytes when writing past the end.
func (s *Stream) bytesIOWrite(b []byte) (int, error) {
	if err := s.checkClosed("write"); err != nil {
		return 0, err
	}
	if s.pos > len(s.buf) {
		s.buf = append(s.buf, make([]byte, s.pos-len(s.buf))...)
	}
	end := s.pos + len(b)
	if end > len(s.buf) {
		s.buf = append(s.buf, make([]byte, end-len(s.buf))...)
	}
	copy(s.buf[s.pos:end], b)
	s.pos = end
	return len(b), nil
}

// bytesIOSeek implements BytesIO.seek with CPython's negative-offset rules.
func (s *Stream) bytesIOSeek(offset int64, whence int) (int64, error) {
	if err := s.checkClosed("seek"); err != nil {
		return 0, err
	}
	var base int64
	switch whence {
	case 0:
		base = 0
	case 1:
		base = int64(s.pos)
	case 2:
		base = int64(len(s.buf))
	default:
		return 0, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid whence (%d, should be 0, 1 or 2)", whence)
	}
	pos := base + offset
	if pos < 0 {
		if whence == 2 {
			pos = 0
		} else {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError, "negative seek value %d", offset)
		}
	}
	s.pos = int(pos)
	return pos, nil
}

// bytesIOTell returns the current position.
func (s *Stream) bytesIOTell() (int64, error) {
	if err := s.checkClosed("tell"); err != nil {
		return 0, err
	}
	return int64(s.pos), nil
}

// bytesIOTruncate resizes the buffer and returns the new size.
func (s *Stream) bytesIOTruncate(size int64, hasSize bool) (int64, error) {
	if err := s.checkClosed("truncate"); err != nil {
		return 0, err
	}
	if !hasSize {
		size = int64(s.pos)
	}
	if size < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "negative size value %d", size)
	}
	if int(size) < len(s.buf) {
		s.buf = s.buf[:size]
	} else if int(size) > len(s.buf) {
		s.buf = append(s.buf, make([]byte, int(size)-len(s.buf))...)
	}
	return size, nil
}

// bytesIOGetValue returns a copy of the whole buffer regardless of position.
func (s *Stream) bytesIOGetValue() (pytypes.Object, error) {
	if err := s.checkClosed("getvalue"); err != nil {
		return nil, err
	}
	return pytypes.Bytes(append([]byte(nil), s.buf...)), nil
}
