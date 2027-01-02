// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The single Stream object representation shared by every _io class.

package stdio

import (
	"errors"
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
	"os"
)

// kind selects which Python class a Stream reports and how its operations
// dispatch.
type kind int

const (
	kindFileIO kind = iota
	kindBytesIO
	kindStringIO
	kindBufferedReader
	kindBufferedWriter
	kindBufferedRandom
	kindBufferedRWPair
	kindTextIOWrapper
	kindLegacyText
	kindIncrementalNewlineDecoder
)

// Stream is the Go representation of every _io object. The kind field and the
// typ field select its Python class; unused fields stay at their zero value.
type Stream struct {
	kind kind
	typ  *pytypes.Type

	closed   bool
	detached bool

	// File-backed streams (FileIO and the legacy file type).
	file      *os.File
	closefd   bool
	fileFlags FileMode
	nameObj   pytypes.Object
	modeStr   string

	// Legacy text streams from internal/pyio (NewTextFile).
	legacyEncoding  string
	legacyErrors    string
	legacyErrorsSet bool

	// BytesIO storage and BufferedReader peek lookahead.
	buf     []byte
	pos     int
	peekBuf []byte

	// StringIO storage, in code points.
	sbuf []rune

	// Buffered layers.
	raw        *Stream
	reader     *Stream
	writer     *Stream
	bufferSize int

	// Text layer.
	buffer           *Stream
	encoding         string
	errors           string
	errorsSet        bool
	newlineUniversal bool
	newlineTranslate bool
	newlineSplit     string
	lineBuffering    bool
	writeThrough     bool

	textLoaded bool
	textRunes  []rune
	textPos    int
	textStart  int64

	seenCR   bool
	seenLF   bool
	seenCRLF bool

	// IncrementalNewlineDecoder state.
	decTranslate bool
	decSeenCR    bool
	decSeenLF    bool
	decSeenCRLF  bool

	// extraAttrs holds arbitrary instance attributes, matching CPython's
	// _io types which accept assignments (tokenize.open sets text.mode).
	extraAttrs pytypes.StringDict
}

// Type returns the Python type of the stream.
func (s *Stream) Type() *pytypes.Type {
	return s.typ
}

// closedError returns the kind-specific ValueError for an operation on a
// closed stream, matching the measured CPython 3.15.2 texts.
func (s *Stream) closedError(op string) error {
	switch s.kind {
	case kindStringIO:
		return errClosedNoPeriod()
	case kindFileIO:
		if op == "flush" {
			return errClosedPeriod()
		}
		return errClosedNoPeriod()
	case kindBufferedReader:
		switch op {
		case "read", "read1", "readinto", "readinto1":
			return errClosedOp(op)
		case "seek":
			return errClosedOp("seek")
		case "peek":
			return errClosedOp("peek")
		default:
			return errClosedPeriod()
		}
	case kindBufferedWriter:
		switch op {
		case "write":
			return pytypes.ExceptionNewf(pytypes.ValueError, "write to closed file")
		case "flush":
			return errClosedOp("flush")
		case "seek":
			return errClosedOp("seek")
		default:
			return errClosedPeriod()
		}
	case kindBufferedRandom:
		switch op {
		case "read", "read1", "readinto", "readinto1":
			return errClosedOp(op)
		case "write":
			return pytypes.ExceptionNewf(pytypes.ValueError, "write to closed file")
		case "flush":
			return errClosedOp("flush")
		case "seek":
			return errClosedOp("seek")
		default:
			return errClosedPeriod()
		}
	default:
		return errClosedPeriod()
	}
}

// checkClosed returns the closed error for op when the stream is closed.
func (s *Stream) checkClosed(op string) error {
	if s.closed {
		return s.closedError(op)
	}
	if s.detached {
		return errDetached()
	}
	return nil
}

// encodingName returns the text encoding name the stream uses. Legacy
// standard streams with an empty legacyEncoding follow the runtime filesystem
// encoding so a later UTF-8 mode change is reflected.
func (s *Stream) encodingName() string {
	if s.kind == kindLegacyText {
		if s.legacyEncoding == "" {
			return pycodec.FilesystemEncoding()
		}
		return s.legacyEncoding
	}
	if s.encoding == "" {
		return pycodec.DefaultTextEncoding()
	}
	return s.encoding
}

// errorHandlerName returns the errors handler name reported by .errors.
func (s *Stream) errorHandlerName() string {
	if s.kind == kindLegacyText {
		if s.legacyErrors == "" && !s.legacyErrorsSet {
			return "strict"
		}
		return s.legacyErrors
	}
	if s.errors == "" && !s.errorsSet {
		return "strict"
	}
	return s.errors
}

// readableImpl reports whether the stream supports reading.
func (s *Stream) readableImpl() bool {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.fileFlags&FileRead != 0
	case kindBytesIO, kindStringIO:
		return true
	case kindBufferedReader:
		return s.raw != nil && s.raw.readableImpl()
	case kindBufferedWriter:
		return false
	case kindBufferedRandom:
		return s.raw != nil && s.raw.readableImpl()
	case kindBufferedRWPair:
		return s.reader != nil && s.reader.readableImpl()
	case kindTextIOWrapper:
		return s.buffer != nil && s.buffer.readableImpl()
	}
	return false
}

// writableImpl reports whether the stream supports writing.
func (s *Stream) writableImpl() bool {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.fileFlags&FileWrite != 0
	case kindBytesIO, kindStringIO:
		return true
	case kindBufferedReader:
		return false
	case kindBufferedWriter:
		return s.raw != nil && s.raw.writableImpl()
	case kindBufferedRandom:
		return s.raw != nil && s.raw.writableImpl()
	case kindBufferedRWPair:
		return s.writer != nil && s.writer.writableImpl()
	case kindTextIOWrapper:
		return s.buffer != nil && s.buffer.writableImpl()
	}
	return false
}

// seekableImpl reports whether the stream supports seeking.
func (s *Stream) seekableImpl() bool {
	switch s.kind {
	case kindFileIO, kindLegacyText:
		return s.file != nil
	case kindBytesIO, kindStringIO:
		return true
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		return s.raw != nil && s.raw.seekableImpl()
	case kindBufferedRWPair:
		return false
	case kindTextIOWrapper:
		return s.buffer != nil && s.buffer.seekableImpl()
	}
	return false
}

// closeStream closes the stream and its underlying layers. Closing a closed
// stream is a no-op, matching CPython.
func (s *Stream) closeStream() error {
	if s.closed {
		return nil
	}
	switch s.kind {
	case kindTextIOWrapper:
		if s.buffer != nil && !s.buffer.closed {
			if err := s.flushStream(); err != nil {
				s.closed = true
				return err
			}
			if err := s.buffer.closeStream(); err != nil {
				s.closed = true
				return err
			}
		}
	case kindBufferedWriter, kindBufferedRandom:
		if err := s.flushStream(); err != nil {
			s.closed = true
			return err
		}
		if s.raw != nil {
			if err := s.raw.closeStream(); err != nil {
				s.closed = true
				return err
			}
		}
	case kindBufferedReader:
		if s.raw != nil {
			if err := s.raw.closeStream(); err != nil {
				s.closed = true
				return err
			}
		}
	case kindBufferedRWPair:
		if s.reader != nil {
			if err := s.reader.closeStream(); err != nil {
				s.closed = true
				return err
			}
		}
		if s.writer != nil {
			if err := s.writer.closeStream(); err != nil {
				s.closed = true
				return err
			}
		}
	case kindFileIO, kindLegacyText:
		if s.file != nil && s.closefd {
			if err := s.file.Close(); err != nil {
				s.closed = true
				return osError(err, s.nameOrPath())
			}
		}
	}
	s.closed = true
	return nil
}

// nameOrPath returns nameObj, or None when the stream has no name.
func (s *Stream) nameOrPath() pytypes.Object {
	if s.nameObj != nil {
		return s.nameObj
	}
	return pytypes.None
}

// flushStream flushes the stream's buffered data.
func (s *Stream) flushStream() error {
	switch s.kind {
	case kindFileIO:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
	case kindStringIO:
		// CPython StringIO.flush on a closed stream is a no-op.
	case kindBytesIO:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
	case kindBufferedReader:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
	case kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
		if s.raw != nil {
			return s.raw.flushStream()
		}
	case kindBufferedRWPair:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
		if s.writer != nil {
			return s.writer.flushStream()
		}
	case kindTextIOWrapper:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
		if s.buffer != nil {
			return s.buffer.flushStream()
		}
	case kindLegacyText:
		if err := s.checkClosed("flush"); err != nil {
			return err
		}
		if s.file != nil {
			// The historic File.Flush called Sync and ignored non-closed
			// errors (Sync on a pipe returns EINVAL); keep that contract.
			if err := s.file.Sync(); err != nil && errors.Is(err, os.ErrClosed) {
				return errClosedPeriod()
			}
		}
	}
	return nil
}

// checkReadable verifies that the stream is open and readable.
func (s *Stream) checkReadable(op string) error {
	if err := s.checkClosed(op); err != nil {
		return err
	}
	if !s.readableImpl() {
		if s.kind == kindFileIO {
			return errUnsupported("File not open for reading")
		}
		return errUnsupported(op)
	}
	return nil
}

// checkWritable verifies that the stream is open and writable.
func (s *Stream) checkWritable(op string) error {
	if err := s.checkClosed(op); err != nil {
		return err
	}
	if !s.writableImpl() {
		if s.kind == kindFileIO {
			return errUnsupported("File not open for writing")
		}
		return errUnsupported(op)
	}
	return nil
}

// NewLegacyTextFile wraps an already-open OS file as the historic "file" type
// used by internal/pyio for the standard streams. An empty errors string means
// strict; encoding follows the runtime filesystem encoding.
func NewLegacyTextFile(f *os.File, mode FileMode, errors string) *Stream {
	return &Stream{
		kind:         kindLegacyText,
		typ:          LegacyFileType,
		file:         f,
		closefd:      true,
		fileFlags:    mode,
		legacyErrors: errors,
	}
}
