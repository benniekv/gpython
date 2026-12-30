// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Compatibility constructors and Go methods for internal/pyio.

package stdio

import (
	"errors"
	"io"
	"os"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
)

// OpenLegacyTextFile implements the historic pyio.OpenTextFile contract on
// top of the _io stack: binary modes ignore encoding and errors, text modes
// validate the encoding after opening the file, and newline translation is
// left off (newline="\n").
func OpenLegacyTextFile(filename, mode string, buffering int, encoding, errorsStr string) (pytypes.Object, error) {
	info, err := parseOpenMode(mode)
	if err != nil {
		return nil, err
	}
	fileObj := pytypes.String(filename)
	var (
		encObj pytypes.Object = pytypes.String(encoding)
		errObj pytypes.Object = pytypes.String(errorsStr)
		nlObj  pytypes.Object = pytypes.String("\n")
	)
	if info.binary {
		encObj = pytypes.None
		errObj = pytypes.None
		nlObj = pytypes.None
	}
	return openTextOrBinary(fileObj, info, buffering, encObj, errObj, nlObj, true, false)
}

// OpenLegacyFile is the old OpenFile helper: the runtime default text
// encoding and the strict error handler.
func OpenLegacyFile(filename, mode string, buffering int) (pytypes.Object, error) {
	return OpenLegacyTextFile(filename, mode, buffering,
		pycodec.DefaultTextEncoding(), "strict")
}

// NewLegacyTextFile retains the old NewTextFile signature for internal/pyio;
// see NewLegacyTextFile in stream.go for the constructor itself.

// Write writes a Python object through the stream using the historic pyio
// error texts (the Python-level write() method uses the CPython texts).
func (s *Stream) Write(value pytypes.Object) (pytypes.Object, error) {
	if s.closed || s.detached {
		return nil, errClosedPeriod()
	}
	switch s.kind {
	case kindLegacyText:
		if s.fileFlags&FileWrite == 0 {
			return nil, errUnsupported("write")
		}
		text, ok := value.(pytypes.String)
		if !ok {
			if _, isBytes := value.(pytypes.Bytes); isBytes {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"write() argument must be str, not bytes")
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected a string or other character buffer object")
		}
		return s.legacyWrite(string(text))
	case kindTextIOWrapper:
		text, ok := value.(pytypes.String)
		if !ok {
			if _, isBytes := value.(pytypes.Bytes); isBytes {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"write() argument must be str, not bytes")
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected a string or other character buffer object")
		}
		n, err := s.textWrite(string(text))
		if err != nil {
			return nil, err
		}
		return pytypes.Int(n), nil
	case kindStringIO:
		text, ok := value.(pytypes.String)
		if !ok {
			if _, isBytes := value.(pytypes.Bytes); isBytes {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"write() argument must be str, not bytes")
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected a string or other character buffer object")
		}
		n, err := s.stringIOWrite(string(text))
		if err != nil {
			return nil, err
		}
		return pytypes.Int(n), nil
	default:
		b, ok := value.(pytypes.Bytes)
		if !ok {
			if _, isString := value.(pytypes.String); isString {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"a bytes-like object is required, not 'str'")
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected a string or other character buffer object")
		}
		n, err := s.writeImplBytes([]byte(b))
		if err != nil {
			return nil, err
		}
		return pytypes.Int(n), nil
	}
}

// Read is the Go entry point used by the pyio tests; it accepts the historic
// (args, kwargs) signature and returns the decoded text or bytes.
func (s *Stream) Read(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var arg pytypes.Object = pytypes.None
	if err := pytypes.UnpackTuple(args, kwargs, "read", 0, 1, &arg); err != nil {
		return nil, err
	}
	n, err := sizeFromObject(arg)
	if err != nil {
		return nil, err
	}
	return s.readImpl(n)
}

// ReadLine is the Go entry point used by the pyio tests.
func (s *Stream) ReadLine(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var arg pytypes.Object = pytypes.None
	if err := pytypes.UnpackTuple(args, kwargs, "readline", 0, 1, &arg); err != nil {
		return nil, err
	}
	n, err := sizeFromObject(arg)
	if err != nil {
		return nil, err
	}
	return s.readlineImpl(n)
}

// Close closes the stream and returns None, matching the historic File.Close.
func (s *Stream) Close() (pytypes.Object, error) {
	if err := s.closeStream(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// Flush flushes the stream and returns None.
func (s *Stream) Flush() (pytypes.Object, error) {
	if err := s.flushStream(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// sizeFromObject parses a read size argument: None or absent means -1.
func sizeFromObject(obj pytypes.Object) (int64, error) {
	if obj == nil || obj == pytypes.None {
		return -1, nil
	}
	n, ok := obj.(pytypes.Int)
	if !ok {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"integer argument expected, got '%s'", obj.Type().Name)
	}
	return int64(n), nil
}

// legacyRead implements the historic File.read: text decode over the OS file.
func (s *Stream) legacyRead(n int64) (pytypes.Object, error) {
	if err := s.checkClosed("read"); err != nil {
		return nil, err
	}
	if s.file == nil {
		return nil, errClosedPeriod()
	}
	if n == 0 {
		return pytypes.String(""), nil
	}
	var (
		data []byte
		err  error
	)
	if n < 0 {
		data, err = readAllFile(s.file)
	} else {
		data = make([]byte, n)
		var got int
		got, err = s.file.Read(data)
		data = data[:got]
		if errors.Is(err, io.EOF) {
			err = nil
		}
	}
	if err != nil {
		return nil, osError(err, s.nameOrPath())
	}
	if len(data) == 0 {
		return pytypes.String(""), nil
	}
	return decodeText(data, s.encodingName(), s.errorHandlerName())
}

// legacyReadLine reads bytes until a newline byte or the size limit.
func (s *Stream) legacyReadLine(size int64) (pytypes.Object, error) {
	if err := s.checkClosed("readline"); err != nil {
		return nil, err
	}
	if s.file == nil {
		return nil, errClosedPeriod()
	}
	if size == 0 {
		return pytypes.String(""), nil
	}
	var buf []byte
	one := make([]byte, 1)
	for size < 0 || int64(len(buf)) < size {
		n, err := s.file.Read(one)
		if n > 0 {
			buf = append(buf, one[0])
			if one[0] == '\n' {
				break
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, osError(err, s.nameOrPath())
		}
	}
	if len(buf) == 0 {
		return pytypes.String(""), nil
	}
	return decodeText(buf, s.encodingName(), s.errorHandlerName())
}

// legacyWrite encodes and writes text directly to the OS file.
func (s *Stream) legacyWrite(text string) (pytypes.Object, error) {
	if s.file == nil {
		return nil, errClosedPeriod()
	}
	b, err := encodeText(pytypes.String(text), s.encodingName(), s.errorHandlerName())
	if err != nil {
		return nil, err
	}
	if _, err := s.file.Write(b); err != nil {
		if errors.Is(err, os.ErrClosed) {
			return nil, errClosedPeriod()
		}
		return nil, osError(err, s.nameOrPath())
	}
	return pytypes.Int(utf8.RuneCountInString(text)), nil
}
