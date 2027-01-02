// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Stream attributes, context manager, iteration and capability predicates.

package stdio

import (
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// newlinesAttr returns CPython's .newlines value from the seen newline flags.
// CPython orders the tuple as \r, \n, \r\n.
func (s *Stream) newlinesAttr() pytypes.Object {
	if !s.newlineUniversal {
		return pytypes.None
	}
	var seen []string
	if s.seenCR {
		seen = append(seen, "\r")
	}
	if s.seenLF {
		seen = append(seen, "\n")
	}
	if s.seenCRLF {
		seen = append(seen, "\r\n")
	}
	switch len(seen) {
	case 0:
		return pytypes.None
	case 1:
		return pytypes.String(seen[0])
	default:
		t := make(pytypes.Tuple, len(seen))
		for i, v := range seen {
			t[i] = pytypes.String(v)
		}
		return t
	}
}

// delegateAttr looks name up on the wrapped raw stream or buffer. A missing
// attribute on the target is reported as missing on the outer stream.
func (s *Stream) delegateAttr(name string) (pytypes.Object, bool, error) {
	var target *Stream
	switch s.kind {
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		target = s.raw
	}
	if target == nil {
		return nil, false, nil
	}
	obj, err := pytypes.GetAttrString(target, name)
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return nil, false, nil
		}
		return nil, true, err
	}
	return obj, true, nil
}

// M__getattr__ exposes the read-only attributes of the stream classes
// (closed, name, mode, encoding, errors, newlines and the layer links).
func (s *Stream) M__getattr__(name string) (pytypes.Object, error) {
	if !s.extraAttrs.IsZero() {
		if v, ok := s.extraAttrs.Get(name); ok {
			return v, nil
		}
	}
	switch name {
	case "closed":
		if s.detached {
			return nil, errDetached()
		}
		return pytypes.Bool(s.closed), nil
	case "encoding":
		switch s.kind {
		case kindTextIOWrapper, kindLegacyText:
			return pytypes.String(s.encodingName()), nil
		case kindStringIO:
			return pytypes.None, nil
		}
	case "errors":
		switch s.kind {
		case kindTextIOWrapper, kindLegacyText:
			return pytypes.String(s.errorHandlerName()), nil
		case kindStringIO:
			return pytypes.None, nil
		}
	case "newlines":
		switch s.kind {
		case kindTextIOWrapper:
			return s.newlinesAttr(), nil
		case kindStringIO, kindLegacyText:
			return pytypes.None, nil
		}
	case "line_buffering":
		if s.kind == kindTextIOWrapper {
			return pytypes.Bool(s.lineBuffering), nil
		}
		if s.kind == kindStringIO {
			return pytypes.False, nil
		}
	case "write_through":
		if s.kind == kindTextIOWrapper {
			return pytypes.Bool(s.writeThrough), nil
		}
	case "name":
		if s.nameObj != nil {
			return s.nameObj, nil
		}
		if obj, ok, err := s.delegateAttr(name); ok || err != nil {
			return obj, err
		}
	case "mode":
		if s.modeStr != "" {
			return pytypes.String(s.modeStr), nil
		}
		if obj, ok, err := s.delegateAttr(name); ok || err != nil {
			return obj, err
		}
	case "raw":
		switch s.kind {
		case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
			if s.raw != nil {
				return s.raw, nil
			}
		}
	case "buffer":
		if s.kind == kindTextIOWrapper && s.buffer != nil {
			return s.buffer, nil
		}
	case "closefd":
		if s.kind == kindFileIO {
			return pytypes.Bool(s.closefd), nil
		}
	}
	return nil, attrError(s, name)
}

// M__enter__ implements the context manager protocol: the stream itself is
// returned.
func (s *Stream) M__enter__() (pytypes.Object, error) {
	return s, nil
}

// M__exit__ closes the stream and does not suppress exceptions.
func (s *Stream) M__exit__(excType, excValue, traceback pytypes.Object) (pytypes.Object, error) {
	if err := s.closeStream(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// M__iter__ makes a stream its own iterator, as CPython's IOBase does.
func (s *Stream) M__iter__() (pytypes.Object, error) {
	return s, nil
}

// M__next__ returns the next line and raises StopIteration at end of stream.
func (s *Stream) M__next__() (pytypes.Object, error) {
	line, err := s.readlineImpl(-1)
	if err != nil {
		return nil, err
	}
	if isEmptyResult(line) {
		return nil, pytypes.StopIteration
	}
	return line, nil
}

// isEmptyResult reports whether a readline result is the empty line that
// marks end of stream.
func isEmptyResult(obj pytypes.Object) bool {
	switch v := obj.(type) {
	case pytypes.String:
		return len(v) == 0
	case pytypes.Bytes:
		return len(v) == 0
	default:
		return false
	}
}

// charLen returns the number of Python characters in obj (runes for str,
// bytes for bytes).
func charLen(obj pytypes.Object) int {
	switch v := obj.(type) {
	case pytypes.String:
		return utf8.RuneCountInString(string(v))
	case pytypes.Bytes:
		return len(v)
	default:
		return 0
	}
}

// M__setattr__ stores arbitrary instance attributes on the stream, as
// CPython's _io classes do. This is needed by tokenize.open, which sets
// text.mode = 'r' on a TextIOWrapper (phase 63 linecache prerequisite).
func (s *Stream) M__setattr__(name string, value pytypes.Object) (pytypes.Object, error) {
	if s.extraAttrs.IsZero() {
		s.extraAttrs = pytypes.NewStringDict()
	}
	s.extraAttrs.Set(name, value)
	return pytypes.None, nil
}
