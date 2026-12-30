// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Operation dispatch shared by the _io stream classes.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// readImpl dispatches a read of n items (bytes or characters; n < 0 means all).
func (s *Stream) readImpl(n int64) (pytypes.Object, error) {
	switch s.kind {
	case kindFileIO:
		return s.fileIORead(n)
	case kindBytesIO:
		return s.bytesIORead(n)
	case kindStringIO:
		return s.stringIORead(n)
	case kindBufferedReader:
		return s.bufferedReaderRead(n)
	case kindBufferedWriter:
		if err := s.checkClosed("read"); err != nil {
			return nil, err
		}
		return nil, errUnsupported("read")
	case kindBufferedRandom:
		return s.bufferedReaderRead(n)
	case kindBufferedRWPair:
		if err := s.checkClosed("read"); err != nil {
			return nil, err
		}
		if s.reader == nil {
			return nil, errUnsupported("read")
		}
		return s.reader.readImpl(n)
	case kindTextIOWrapper:
		return s.textRead(n)
	case kindLegacyText:
		return s.legacyRead(n)
	}
	return nil, errUnsupported("read")
}

// writeImplBytes writes raw bytes through a byte-oriented stream.
func (s *Stream) writeImplBytes(b []byte) (int, error) {
	switch s.kind {
	case kindFileIO:
		return s.fileIOWrite(b)
	case kindBytesIO:
		return s.bytesIOWrite(b)
	case kindBufferedReader:
		if err := s.checkClosed("write"); err != nil {
			return 0, err
		}
		return 0, errUnsupported("write")
	case kindBufferedWriter, kindBufferedRandom:
		if err := s.checkWritable("write"); err != nil {
			return 0, err
		}
		if s.raw == nil {
			return 0, errUnsupported("write")
		}
		return s.raw.writeImplBytes(b)
	case kindBufferedRWPair:
		if err := s.checkClosed("write"); err != nil {
			return 0, err
		}
		if s.writer == nil {
			return 0, errUnsupported("write")
		}
		return s.writer.writeImplBytes(b)
	}
	return 0, errUnsupported("write")
}

// seekImpl dispatches seek(offset, whence).
func (s *Stream) seekImpl(offset int64, whence int) (int64, error) {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.fileIOSeek(offset, whence)
	case kindBytesIO:
		return s.bytesIOSeek(offset, whence)
	case kindStringIO:
		return s.stringIOSeek(offset, whence)
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("seek"); err != nil {
			return 0, err
		}
		if whence != 0 && whence != 1 && whence != 2 {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError,
				"invalid whence (%d, should be 0, 1 or 2)", whence)
		}
		switch s.kind {
		case kindBufferedReader:
			// A peeked read-ahead moved the raw position; seeking discards it.
			s.peekBuf = nil
		case kindBufferedWriter, kindBufferedRandom:
			if s.raw != nil {
				if err := s.raw.flushStream(); err != nil {
					return 0, err
				}
			}
		}
		if s.raw == nil {
			return 0, errUnsupported("seek")
		}
		return s.raw.seekImpl(offset, whence)
	case kindBufferedRWPair:
		if err := s.checkClosed("seek"); err != nil {
			return 0, err
		}
		return 0, errUnsupported("seek")
	case kindTextIOWrapper:
		return s.textSeek(offset, whence)
	}
	return 0, errUnsupported("seek")
}

// tellImpl dispatches tell().
func (s *Stream) tellImpl() (int64, error) {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.fileIOTell()
	case kindBytesIO:
		return s.bytesIOTell()
	case kindStringIO:
		return s.stringIOTell()
	case kindBufferedReader:
		if err := s.checkClosed("tell"); err != nil {
			return 0, err
		}
		if s.raw == nil {
			return 0, errUnsupported("tell")
		}
		pos, err := s.raw.tellImpl()
		if err != nil {
			return 0, err
		}
		return pos - int64(len(s.peekBuf)), nil
	case kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("tell"); err != nil {
			return 0, err
		}
		if s.raw == nil {
			return 0, errUnsupported("tell")
		}
		return s.raw.tellImpl()
	case kindBufferedRWPair:
		if err := s.checkClosed("tell"); err != nil {
			return 0, err
		}
		return 0, errUnsupported("tell")
	case kindTextIOWrapper:
		return s.textTell()
	}
	return 0, errUnsupported("tell")
}

// truncateImpl dispatches truncate(size).
func (s *Stream) truncateImpl(size int64, hasSize bool) (int64, error) {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.fileIOTruncate(size, hasSize)
	case kindBytesIO:
		return s.bytesIOTruncate(size, hasSize)
	case kindStringIO:
		return s.stringIOTruncate(size, hasSize)
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("truncate"); err != nil {
			return 0, err
		}
		if s.raw == nil {
			return 0, errUnsupported("truncate")
		}
		return s.raw.truncateImpl(size, hasSize)
	case kindBufferedRWPair:
		if err := s.checkClosed("truncate"); err != nil {
			return 0, err
		}
		return 0, errUnsupported("truncate")
	case kindTextIOWrapper:
		return s.textTruncate(size, hasSize)
	}
	return 0, errUnsupported("truncate")
}

// readBytes reads exactly up to n bytes and returns the byte slice.
func (s *Stream) readBytes(n int64) ([]byte, error) {
	obj, err := s.readImpl(n)
	if err != nil {
		return nil, err
	}
	b, ok := obj.(pytypes.Bytes)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not '%s'", obj.Type().Name)
	}
	return []byte(b), nil
}

// readAllBytes reads all remaining bytes from a byte stream.
func (s *Stream) readAllBytes() ([]byte, error) {
	return s.readBytes(-1)
}

// bufferedReaderRead implements BufferedReader.read and BufferedRandom.read.
func (s *Stream) bufferedReaderRead(n int64) (pytypes.Object, error) {
	if err := s.checkClosed("read"); err != nil {
		return nil, err
	}
	if s.raw == nil {
		return nil, errUnsupported("read")
	}
	if n == 0 {
		return pytypes.Bytes{}, nil
	}
	var out []byte
	if len(s.peekBuf) > 0 {
		if n < 0 || int64(len(s.peekBuf)) <= n {
			out = append(out, s.peekBuf...)
			if n >= 0 {
				n -= int64(len(s.peekBuf))
			}
			s.peekBuf = nil
		} else {
			out = append(out, s.peekBuf[:n]...)
			s.peekBuf = s.peekBuf[n:]
			return pytypes.Bytes(out), nil
		}
	}
	if n < 0 {
		rest, err := s.raw.readAllBytes()
		if err != nil {
			return nil, err
		}
		out = append(out, rest...)
		return pytypes.Bytes(out), nil
	}
	if n > 0 {
		rest, err := s.raw.readBytes(n)
		if err != nil {
			return nil, err
		}
		out = append(out, rest...)
	}
	return pytypes.Bytes(out), nil
}

// peekImpl implements BufferedReader.peek and BufferedRandom.peek.
func (s *Stream) peekImpl(n int) (pytypes.Object, error) {
	if err := s.checkClosed("peek"); err != nil {
		return nil, err
	}
	if s.raw == nil {
		return nil, errUnsupported("peek")
	}
	if n <= 0 {
		if len(s.peekBuf) == 0 {
			n = s.bufferSize
			if n <= 0 {
				n = defaultBufferSize
			}
		} else {
			return pytypes.Bytes(append([]byte(nil), s.peekBuf...)), nil
		}
	}
	if len(s.peekBuf) < n {
		need := int64(n - len(s.peekBuf))
		more, err := s.raw.readBytes(need)
		if err != nil {
			return nil, err
		}
		s.peekBuf = append(s.peekBuf, more...)
	}
	return pytypes.Bytes(append([]byte(nil), s.peekBuf...)), nil
}

// readlineBytes reads one binary line up to size bytes (size < 0 unbounded).
func (s *Stream) readlineBytes(size int64) (pytypes.Object, error) {
	if err := s.checkClosed("readline"); err != nil {
		return nil, err
	}
	if size == 0 {
		return pytypes.Bytes{}, nil
	}
	var out []byte
	for size < 0 || int64(len(out)) < size {
		chunk, err := s.readBytes(1)
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		out = append(out, chunk...)
		if chunk[0] == '\n' {
			break
		}
	}
	return pytypes.Bytes(out), nil
}
