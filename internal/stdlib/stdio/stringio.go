// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// StringIO: the in-memory text stream.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// StringIONew constructs a StringIO object. The newline argument is validated
// with CPython's quoted ValueError text.
func StringIONew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		initial pytypes.Object = pytypes.String("")
		newline pytypes.Object = pytypes.String("\n")
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "|OO:StringIO",
		[]string{"initial_value", "newline"}, &initial, &newline); err != nil {
		return nil, err
	}
	var text string
	switch v := initial.(type) {
	case pytypes.NoneType:
		text = ""
	case pytypes.String:
		text = string(v)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"initial_value must be str or None, not %s", initial.Type().Name)
	}
	_, universal, translate, split, err := parseStringIONewline(newline)
	if err != nil {
		return nil, err
	}
	return &Stream{
		kind:             kindStringIO,
		typ:              StringIOType,
		sbuf:             []rune(text),
		newlineUniversal: universal,
		newlineTranslate: translate,
		newlineSplit:     split,
	}, nil
}

// parseStringIONewline validates StringIO's newline argument.
func parseStringIONewline(obj pytypes.Object) (value string, universal, translate bool, split string, err error) {
	switch v := obj.(type) {
	case pytypes.NoneType:
		return "", true, true, "", nil
	case pytypes.String:
		s := string(v)
		switch s {
		case "":
			return s, true, false, "", nil
		case "\n", "\r", "\r\n":
			return s, false, false, s, nil
		default:
			return "", false, false, "", illegalNewline(s, true)
		}
	default:
		return "", false, false, "", pytypes.ExceptionNewf(pytypes.TypeError,
			"newline must be str or None, not %s", obj.Type().Name)
	}
}

// stringIOWrite implements StringIO.write with newline translation.
func (s *Stream) stringIOWrite(text string) (int, error) {
	if err := s.checkClosed("write"); err != nil {
		return 0, err
	}
	runes := []rune(text)
	if s.newlineTranslate && s.newlineUniversal {
		runes = translateUniversal(runes)
	} else if s.newlineSplit == "\r" || s.newlineSplit == "\r\n" {
		runes = translateTo(runes, s.newlineSplit)
	}
	if s.pos > len(s.sbuf) {
		s.sbuf = append(s.sbuf, make([]rune, s.pos-len(s.sbuf))...)
	}
	end := s.pos + len(runes)
	if end > len(s.sbuf) {
		s.sbuf = append(s.sbuf, make([]rune, end-len(s.sbuf))...)
	}
	copy(s.sbuf[s.pos:end], runes)
	s.pos = end
	return len([]rune(text)), nil
}

// stringIOSeek implements StringIO.seek.
func (s *Stream) stringIOSeek(offset int64, whence int) (int64, error) {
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
		base = int64(len(s.sbuf))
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

// stringIOTell returns the current character position.
func (s *Stream) stringIOTell() (int64, error) {
	if err := s.checkClosed("tell"); err != nil {
		return 0, err
	}
	return int64(s.pos), nil
}

// stringIOTruncate resizes the in-memory text buffer.
func (s *Stream) stringIOTruncate(size int64, hasSize bool) (int64, error) {
	if err := s.checkClosed("truncate"); err != nil {
		return 0, err
	}
	if !hasSize {
		size = int64(s.pos)
	}
	if size < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "negative size value %d", size)
	}
	if int(size) < len(s.sbuf) {
		s.sbuf = s.sbuf[:size]
	} else if int(size) > len(s.sbuf) {
		s.sbuf = append(s.sbuf, make([]rune, int(size)-len(s.sbuf))...)
	}
	return size, nil
}

// stringIOGetValue returns the whole text buffer regardless of position.
func (s *Stream) stringIOGetValue() (pytypes.Object, error) {
	if err := s.checkClosed("getvalue"); err != nil {
		return nil, err
	}
	return pytypes.String(string(s.sbuf)), nil
}

// translateUniversal converts \r\n and lone \r to \n.
func translateUniversal(in []rune) []rune {
	out := make([]rune, 0, len(in))
	for i := 0; i < len(in); i++ {
		if in[i] == '\r' {
			if i+1 < len(in) && in[i+1] == '\n' {
				i++
			}
			out = append(out, '\n')
			continue
		}
		out = append(out, in[i])
	}
	return out
}

// translateTo converts each \n to target (which is \r or \r\n).
func translateTo(in []rune, target string) []rune {
	out := make([]rune, 0, len(in))
	for _, r := range in {
		if r == '\n' {
			out = append(out, []rune(target)...)
			continue
		}
		out = append(out, r)
	}
	return out
}
