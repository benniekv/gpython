// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TextIOWrapper and the shared text-stream reading/writing logic.

package stdio

import (
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
)

// TextIOWrapperNew constructs a TextIOWrapper.
func TextIOWrapperNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		bufferObj    pytypes.Object
		encodingObj  pytypes.Object = pytypes.None
		errorsObj    pytypes.Object = pytypes.None
		newlineObj   pytypes.Object = pytypes.None
		lineBufObj   pytypes.Object = pytypes.Bool(false)
		writeThruObj pytypes.Object = pytypes.Bool(false)
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs,
		"O|zzzpp:TextIOWrapper",
		[]string{"buffer", "encoding", "errors", "newline", "line_buffering", "write_through"},
		&bufferObj, &encodingObj, &errorsObj, &newlineObj, &lineBufObj, &writeThruObj); err != nil {
		return nil, err
	}
	buf, ok := bufferObj.(*Stream)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"argument 1 must be an IOBase object, not %s", bufferObj.Type().Name)
	}
	s, err := newTextIOWrapper(buf, encodingObj, errorsObj, newlineObj,
		lineBufObj == pytypes.Bool(true), writeThruObj == pytypes.Bool(true))
	if err != nil {
		return nil, err
	}
	return s, nil
}

// newTextIOWrapper builds a TextIOWrapper from already parsed arguments. It
// validates the encoding first, then the newline, matching open()'s measured
// error order after the OS file has been opened.
func newTextIOWrapper(buf *Stream, encodingObj, errorsObj, newlineObj pytypes.Object,
	lineBuffering, writeThrough bool) (*Stream, error) {
	encodingStr := pycodec.DefaultTextEncoding()
	if encodingObj != pytypes.None {
		v, ok := encodingObj.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"encoding must be str or None, not %s", encodingObj.Type().Name)
		}
		encodingStr = string(v)
	}
	// SMOKE-FIX: phase 63's carried Lib/fileinput.py defaults the encoding
	// to the special "locale" name; open() passed it to the codec lookup
	// and raised LookupError "unknown encoding: locale". CPython's
	// TextIOWrapper resolves "locale" to the locale text encoding, which is
	// pycodec.DefaultTextEncoding() here.
	if encodingStr == "locale" {
		encodingStr = pycodec.DefaultTextEncoding()
	}
	if _, err := pytypes.ResolveEncodingName(encodingStr); err != nil {
		return nil, err
	}
	errorsStr := "strict"
	errorsSet := false
	if errorsObj != pytypes.None {
		v, ok := errorsObj.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"errors must be str or None, not %s", errorsObj.Type().Name)
		}
		errorsStr = string(v)
		errorsSet = true
	}
	universal, translate, split, err := parseTextNewline(newlineObj)
	if err != nil {
		return nil, err
	}
	return &Stream{
		kind:             kindTextIOWrapper,
		typ:              TextIOWrapperType,
		buffer:           buf,
		encoding:         encodingStr,
		errors:           errorsStr,
		errorsSet:        errorsSet,
		newlineUniversal: universal,
		newlineTranslate: translate,
		newlineSplit:     split,
		lineBuffering:    lineBuffering,
		writeThrough:     writeThrough,
	}, nil
}

// parseTextNewline validates a TextIOWrapper newline argument and returns the
// universal-newline, translation and explicit-split settings.
func parseTextNewline(obj pytypes.Object) (universal, translate bool, split string, err error) {
	switch v := obj.(type) {
	case pytypes.NoneType:
		return true, true, "", nil
	case pytypes.String:
		s := string(v)
		switch s {
		case "":
			return true, false, "", nil
		case "\n", "\r", "\r\n":
			return false, false, s, nil
		default:
			return false, false, "", illegalNewline(s, false)
		}
	default:
		return false, false, "", pytypes.ExceptionNewf(pytypes.TypeError,
			"newline must be str or None, not %s", obj.Type().Name)
	}
}

// loadText decodes all remaining bytes from the underlying stream into memory
// and records the newline kinds seen in universal newline mode.
func (s *Stream) loadText() error {
	if s.textLoaded {
		return nil
	}
	if s.buffer == nil {
		s.textLoaded = true
		return nil
	}
	if pos, err := s.buffer.tellImpl(); err == nil {
		s.textStart = pos
	}
	raw, err := s.buffer.readBytes(-1)
	if err != nil {
		return err
	}
	decoded, err := decodeText(raw, s.encodingName(), s.errorHandlerName())
	if err != nil {
		return err
	}
	s.textRunes = []rune(string(decoded))
	s.textPos = 0
	s.textLoaded = true
	if s.newlineUniversal {
		for i := 0; i < len(s.textRunes); i++ {
			switch s.textRunes[i] {
			case '\r':
				if i+1 < len(s.textRunes) && s.textRunes[i+1] == '\n' {
					s.seenCRLF = true
					i++
				} else {
					s.seenCR = true
				}
			case '\n':
				s.seenLF = true
			}
		}
	}
	return nil
}

// textRead implements TextIOWrapper.read.
func (s *Stream) textRead(n int64) (pytypes.Object, error) {
	if err := s.checkClosed("read"); err != nil {
		return nil, err
	}
	if n == 0 {
		return pytypes.String(""), nil
	}
	if err := s.loadText(); err != nil {
		return nil, err
	}
	out := consumeText(s.textRunes, &s.textPos, s.newlineTranslate, n)
	return pytypes.String(string(out)), nil
}

// textReadline implements TextIOWrapper.readline.
func (s *Stream) textReadline(size int64) (pytypes.Object, error) {
	if err := s.checkClosed("readline"); err != nil {
		return nil, err
	}
	if size == 0 {
		return pytypes.String(""), nil
	}
	if err := s.loadText(); err != nil {
		return nil, err
	}
	out := consumeLine(s.textRunes, &s.textPos, s.newlineUniversal,
		s.newlineTranslate, s.newlineSplit, size)
	return pytypes.String(string(out)), nil
}

// textWrite implements TextIOWrapper.write and returns the number of
// characters written.
func (s *Stream) textWrite(text string) (int, error) {
	if err := s.checkClosed("write"); err != nil {
		return 0, err
	}
	if err := s.checkWritable("write"); err != nil {
		return 0, err
	}
	runes := []rune(text)
	if !s.newlineTranslate && (s.newlineSplit == "\r" || s.newlineSplit == "\r\n") {
		runes = translateTo(runes, s.newlineSplit)
	}
	// newline=None writes os.linesep; on this platform os.linesep is "\n",
	// so the translated text is unchanged.
	b, err := encodeText(pytypes.String(string(runes)), s.encodingName(), s.errorHandlerName())
	if err != nil {
		return 0, err
	}
	if s.buffer != nil {
		if _, err := s.buffer.writeImplBytes(b); err != nil {
			return 0, err
		}
		if s.writeThrough || (s.lineBuffering && strings.ContainsRune(string(runes), '\n')) {
			if err := s.buffer.flushStream(); err != nil {
				return 0, err
			}
		}
	}
	return len([]rune(text)), nil
}

// textTell returns the opaque position cookie (the raw byte offset for the
// encodings gpython implements).
func (s *Stream) textTell() (int64, error) {
	if err := s.checkClosed("tell"); err != nil {
		return 0, err
	}
	if !s.textLoaded {
		if s.buffer != nil {
			return s.buffer.tellImpl()
		}
		return 0, nil
	}
	// Measured on CPython 3.15.2 and 3.15.3: calling tell() after a read
	// clears the newline decoder's seen flags, so .newlines reports None
	// from then on. Match the oracle.
	s.seenCR, s.seenLF, s.seenCRLF = false, false, false
	enc, err := pytypes.ResolveEncodingName(s.encodingName())
	if err != nil {
		return 0, err
	}
	return s.textStart + encodedRunesLen(s.textRunes[:s.textPos], enc), nil
}

// encodedRunesLen returns the encoded byte length of runes in codec.
func encodedRunesLen(runes []rune, codec string) int64 {
	if codec == "utf-8" {
		var n int64
		for _, r := range runes {
			n += int64(utf8.RuneLen(r))
		}
		return n
	}
	return int64(len(runes))
}

// textSeek implements the start-relative seek TextIOWrapper supports here.
func (s *Stream) textSeek(offset int64, whence int) (int64, error) {
	if err := s.checkClosed("seek"); err != nil {
		return 0, err
	}
	if whence != 0 {
		return 0, errUnsupported("seek")
	}
	if offset == 0 {
		if s.buffer != nil {
			if _, err := s.buffer.seekImpl(0, 0); err != nil {
				return 0, err
			}
		}
		s.textLoaded = false
		s.textRunes = nil
		s.textPos = 0
		return 0, nil
	}
	if err := s.loadText(); err != nil {
		return 0, err
	}
	enc, err := pytypes.ResolveEncodingName(s.encodingName())
	if err != nil {
		return 0, err
	}
	target := offset - s.textStart
	var acc int64
	for i := 0; i <= len(s.textRunes); i++ {
		if acc == target {
			s.textPos = i
			return offset, nil
		}
		if i < len(s.textRunes) {
			acc += encodedRunesLen(s.textRunes[i:i+1], enc)
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.OSError, "invalid value")
}

// textTruncate truncates the underlying buffer.
func (s *Stream) textTruncate(size int64, hasSize bool) (int64, error) {
	if err := s.checkClosed("truncate"); err != nil {
		return 0, err
	}
	if s.buffer == nil {
		return 0, errUnsupported("truncate")
	}
	return s.buffer.truncateImpl(size, hasSize)
}

// stringIORead implements StringIO.read.
func (s *Stream) stringIORead(n int64) (pytypes.Object, error) {
	if err := s.checkClosed("read"); err != nil {
		return nil, err
	}
	if n == 0 {
		return pytypes.String(""), nil
	}
	out := consumeText(s.sbuf, &s.pos, s.newlineTranslate, n)
	return pytypes.String(string(out)), nil
}

// stringIOReadline implements StringIO.readline.
func (s *Stream) stringIOReadline(size int64) (pytypes.Object, error) {
	if err := s.checkClosed("readline"); err != nil {
		return nil, err
	}
	if size == 0 {
		return pytypes.String(""), nil
	}
	out := consumeLine(s.sbuf, &s.pos, s.newlineUniversal,
		s.newlineTranslate, s.newlineSplit, size)
	return pytypes.String(string(out)), nil
}

// consumeText consumes up to n output runes from runes at *pos, translating
// universal newlines when translate is set.
func consumeText(runes []rune, pos *int, translate bool, n int64) []rune {
	start := *pos
	if n < 0 {
		*pos = len(runes)
		rest := runes[start:]
		if translate {
			return translateUniversal(rest)
		}
		return append([]rune(nil), rest...)
	}
	out := make([]rune, 0, n)
	for int64(len(out)) < n && *pos < len(runes) {
		r := runes[*pos]
		if translate && r == '\r' {
			if *pos+1 < len(runes) && runes[*pos+1] == '\n' {
				*pos += 2
			} else {
				*pos++
			}
			out = append(out, '\n')
			continue
		}
		out = append(out, r)
		*pos++
	}
	return out
}

// consumeLine consumes one line from runes at *pos according to the newline
// settings, returning the line including its terminator (translated when
// translate is set).
func consumeLine(runes []rune, pos *int, universal, translate bool, split string, size int64) []rune {
	var out []rune
	for *pos < len(runes) && (size < 0 || int64(len(out)) < size) {
		r := runes[*pos]
		if universal {
			if r == '\r' {
				nextLF := *pos+1 < len(runes) && runes[*pos+1] == '\n'
				if translate {
					if nextLF {
						*pos += 2
					} else {
						*pos++
					}
					if size < 0 || int64(len(out)) < size {
						out = append(out, '\n')
					}
					return out
				}
				if nextLF {
					*pos += 2
					out = appendLimited(out, '\r', '\n', size)
				} else {
					*pos++
					out = appendLimitedOne(out, '\r', size)
				}
				return out
			}
			if r == '\n' {
				*pos++
				out = appendLimitedOne(out, '\n', size)
				return out
			}
			out = appendLimitedOne(out, r, size)
			*pos++
			continue
		}
		switch split {
		case "\r\n":
			if r == '\r' && *pos+1 < len(runes) && runes[*pos+1] == '\n' {
				*pos += 2
				out = appendLimited(out, '\r', '\n', size)
				return out
			}
			out = appendLimitedOne(out, r, size)
			*pos++
		case "\r":
			*pos++
			out = appendLimitedOne(out, r, size)
			if r == '\r' {
				return out
			}
		default: // "\n" or the StringIO default
			*pos++
			out = appendLimitedOne(out, r, size)
			if r == '\n' {
				return out
			}
		}
	}
	return out
}

// appendLimited appends runes up to the size limit.
func appendLimited(out []rune, r1, r2 rune, size int64) []rune {
	if size < 0 || int64(len(out)) < size {
		out = append(out, r1)
	}
	if size < 0 || int64(len(out)) < size {
		out = append(out, r2)
	}
	return out
}

// appendLimitedOne appends one rune if within size.
func appendLimitedOne(out []rune, r rune, size int64) []rune {
	if size < 0 || int64(len(out)) < size {
		return append(out, r)
	}
	return out
}
