// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Bytes decode fallback for Go callers without a codec registry.

package pytypes

import (
	"strings"
	"unicode/utf8"
)

// Decode decodes a into a str. CPython 3.15 delegates to the codec registry;
// this Go-only fallback (used when CodecDecodeHook is not installed) implements
// UTF-8 (default), ASCII and latin-1/iso-8859-1 directly and raises
// LookupError("unknown encoding: <name>") for everything else. The strict,
// replace and ignore handlers are honoured; the handler name is resolved
// lazily on the first invalid byte like CPython. Python code goes through
// BytesDecodeWithContext, which routes through the registry.
func (a Bytes) Decode(args Tuple, kwargs StringDict) (Object, error) {
	var encObj, errObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|OO:decode", []string{"encoding", "errors"}, &encObj, &errObj)
	if err != nil {
		return nil, err
	}
	encodingName := "utf-8"
	if encObj != nil {
		s, ok := encObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "decode() argument 'encoding' must be str, not %s", encObj.Type().Name)
		}
		encodingName = string(s)
	}
	errorsHandler := "strict"
	if errObj != nil {
		s, ok := errObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "decode() argument 'errors' must be str, not %s", errObj.Type().Name)
		}
		errorsHandler = string(s)
	}
	codec, err := ResolveEncodingName(encodingName)
	if err != nil {
		return nil, err
	}
	// handler is resolved on the first decoding error so that an unknown
	// handler name is ignored for input that decodes cleanly, as in CPython.
	handler := ""
	resolveHandler := func() (string, error) {
		if handler == "" {
			h, err := ResolveErrorHandlerName(errorsHandler)
			if err != nil {
				return "", err
			}
			handler = h
		}
		return handler, nil
	}
	switch codec {
	case "latin-1":
		runes := make([]rune, len(a))
		for i, b := range a {
			runes[i] = rune(b)
		}
		return String(string(runes)), nil
	case "ascii":
		var out strings.Builder
		for i := 0; i < len(a); i++ {
			b := a[i]
			if b < 0x80 {
				out.WriteByte(b)
				continue
			}
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'ascii' codec can't decode byte 0x%02x in position %d: ordinal not in range(128)", b, i)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
		}
		return String(out.String()), nil
	}
	// UTF-8: validate sequences by hand so the error reason matches CPython
	// (invalid start byte / invalid continuation byte / unexpected end of
	// data) and replace/ignore consume the maximal invalid subpart.
	var out strings.Builder
	for i := 0; i < len(a); {
		c := a[i]
		if c < 0x80 {
			out.WriteByte(c)
			i++
			continue
		}
		var size int
		switch {
		case c >= 0xC2 && c <= 0xDF:
			size = 2
		case c >= 0xE0 && c <= 0xEF:
			size = 3
		case c >= 0xF0 && c <= 0xF4:
			size = 4
		default:
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'utf-8' codec can't decode byte 0x%02x in position %d: invalid start byte", c, i)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
			i++
			continue
		}
		valid := true
		span := 0
		reason := "invalid continuation byte"
		for j := 1; j < size; j++ {
			if i+j >= len(a) {
				valid = false
				span = len(a) - i
				reason = "unexpected end of data"
				break
			}
			b := a[i+j]
			ok := b >= 0x80 && b <= 0xBF
			if ok && j == 1 {
				switch c {
				case 0xE0:
					ok = b >= 0xA0
				case 0xED:
					ok = b <= 0x9F
				case 0xF0:
					ok = b >= 0x90
				case 0xF4:
					ok = b <= 0x8F
				}
			}
			if !ok {
				valid = false
				span = j
				break
			}
		}
		if !valid {
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				if span == 1 {
					return nil, ExceptionNewf(UnicodeDecodeError,
						"'utf-8' codec can't decode byte 0x%02x in position %d: %s", c, i, reason)
				}
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'utf-8' codec can't decode bytes in position %d-%d: %s", i, i+span-1, reason)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
			i += span
			continue
		}
		r, _ := utf8.DecodeRune(a[i : i+size])
		out.WriteRune(r)
		i += size
	}
	return String(out.String()), nil
}
