// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Text-mode transcoding for the stdio stream classes (PEP 686).
//
// The codec layer in gpython's py package implements UTF-8, ASCII and latin-1
// directly; the error handler name is resolved lazily on the first
// unencodable character or invalid byte, matching CPython's open() (where
// open(..., errors="bogus") succeeds until an error actually occurs). The
// strict, replace, ignore and backslashreplace handlers work for both
// directions, and xmlcharrefreplace works for encoding. surrogateescape and
// namereplace are recognised by resolveTextErrorHandler but raise LookupError
// when an error occurs because gpython's Go-backed str cannot represent lone
// surrogates or Unicode names; recorded deviation for phase 53 (_codecs).
// FIXME phase 53 (codecs and encodings): replace with the codec registry.
// Moved from internal/pyio/file_encoding.go so the _io stack can use it
// without importing the legacy pyio facade.

package stdio

import (
	"fmt"
	"github.com/go-python/gpython/internal/pytypes"
	"strings"
	"unicode/utf8"
)

// resolveTextErrorHandler maps an open() errors= handler name to its lower
// case form, accepting the handler names CPython 3.15 recognises. Unknown
// names raise CPython's LookupError("unknown error handler name '<name>'").
func resolveTextErrorHandler(name string) (string, error) {
	lower := strings.ToLower(name)
	switch lower {
	case "strict", "replace", "ignore", "backslashreplace",
		"xmlcharrefreplace", "surrogateescape", "namereplace":
		return lower, nil
	default:
		return "", pytypes.ExceptionNewf(pytypes.LookupError, "unknown error handler name '%s'", name)
	}
}

// textEncodeError builds CPython's UnicodeEncodeError for the run of
// unencodable runes runes[start:end] in the codec with the given limit.
func textEncodeError(codecName string, runes []rune, start, end, limit int) error {
	reason := fmt.Sprintf("ordinal not in range(%d)", limit)
	if end-start == 1 {
		return pytypes.ExceptionNewf(pytypes.UnicodeEncodeError,
			"'%s' codec can't encode character '%s' in position %d: %s",
			codecName, pytypes.EscapeEncodeRune(runes[start]), start, reason)
	}
	return pytypes.ExceptionNewf(pytypes.UnicodeEncodeError,
		"'%s' codec can't encode characters in position %d-%d: %s",
		codecName, start, end-1, reason)
}

// encodeText encodes s for a text-mode file using encodingName and
// errorsName. The error handler is looked up only when a rune cannot be
// represented, like CPython's TextIOWrapper.
func encodeText(s pytypes.String, encodingName, errorsName string) ([]byte, error) {
	codec, err := pytypes.ResolveEncodingName(encodingName)
	if err != nil {
		return nil, err
	}
	if codec == "utf-8" {
		// Valid Go strings are already UTF-8; lone surrogates cannot exist
		// in them, matching the FIXME in String.Encode.
		return []byte(s), nil
	}
	limit := 128
	if codec == "latin-1" {
		limit = 256
	}
	runes := []rune(string(s))
	out := make([]byte, 0, len(runes))
	handler := ""
	resolveHandler := func() (string, error) {
		if handler != "" {
			return handler, nil
		}
		h, err := resolveTextErrorHandler(errorsName)
		if err != nil {
			return "", err
		}
		handler = h
		return handler, nil
	}
	for i := 0; i < len(runes); {
		r := runes[i]
		if int(r) < limit {
			out = append(out, byte(r))
			i++
			continue
		}
		// CPython groups consecutive unencodable characters into one error
		// span for the strict message.
		j := i + 1
		for j < len(runes) && int(runes[j]) >= limit {
			j++
		}
		h, err := resolveHandler()
		if err != nil {
			return nil, err
		}
		switch h {
		case "strict":
			return nil, textEncodeError(codec, runes, i, j, limit)
		case "replace":
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
		case "ignore":
			// Drop the unencodable runes.
		case "backslashreplace":
			for k := i; k < j; k++ {
				out = append(out, pytypes.EscapeEncodeRune(runes[k])...)
			}
		case "xmlcharrefreplace":
			for k := i; k < j; k++ {
				out = append(out, fmt.Sprintf("&#%d;", runes[k])...)
			}
		default:
			// surrogateescape and namereplace need lone-surrogate and
			// Unicode-name support gpython's str does not have yet.
			return nil, pytypes.ExceptionNewf(pytypes.LookupError,
				"unknown error handler name '%s'", errorsName)
		}
		i = j
	}
	return out, nil
}

// decodeText decodes b for a text-mode file using encodingName and
// errorsName, reporting CPython's UnicodeDecodeError text for invalid input
// and resolving the error handler lazily on the first invalid byte.
func decodeText(b []byte, encodingName, errorsName string) (pytypes.String, error) {
	codec, err := pytypes.ResolveEncodingName(encodingName)
	if err != nil {
		return "", err
	}
	handler := ""
	resolveHandler := func() (string, error) {
		if handler != "" {
			return handler, nil
		}
		h, err := resolveTextErrorHandler(errorsName)
		if err != nil {
			return "", err
		}
		handler = h
		return handler, nil
	}
	switch codec {
	case "latin-1":
		runes := make([]rune, len(b))
		for i, c := range b {
			runes[i] = rune(c)
		}
		return pytypes.String(string(runes)), nil
	case "ascii":
		var out strings.Builder
		for i := 0; i < len(b); i++ {
			c := b[i]
			if c < 0x80 {
				out.WriteByte(c)
				continue
			}
			h, err := resolveHandler()
			if err != nil {
				return "", err
			}
			if err := decodeErrorAction(h, &out, b[i:i+1], "ascii", i, 0x80); err != nil {
				return "", err
			}
		}
		return pytypes.String(out.String()), nil
	}
	// UTF-8: validate sequences by hand so the error reason matches CPython
	// (invalid start byte / invalid continuation byte / unexpected end of
	// data) and replace/ignore consume the maximal invalid subpart.
	var out strings.Builder
	for i := 0; i < len(b); {
		c := b[i]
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
				return "", err
			}
			if err := decodeUTF8ErrorAction(h, &out, b[i:i+1], "utf-8", i, "invalid start byte"); err != nil {
				return "", err
			}
			i++
			continue
		}
		valid := true
		span := 0
		reason := "invalid continuation byte"
		for j := 1; j < size; j++ {
			if i+j >= len(b) {
				valid = false
				span = len(b) - i
				reason = "unexpected end of data"
				break
			}
			cj := b[i+j]
			ok := cj >= 0x80 && cj <= 0xBF
			if ok && j == 1 {
				switch c {
				case 0xE0:
					ok = cj >= 0xA0
				case 0xED:
					ok = cj <= 0x9F
				case 0xF0:
					ok = cj >= 0x90
				case 0xF4:
					ok = cj <= 0x8F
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
				return "", err
			}
			if err := decodeUTF8ErrorAction(h, &out, b[i:i+span], "utf-8", i, reason); err != nil {
				return "", err
			}
			i += span
			continue
		}
		r, _ := utf8.DecodeRune(b[i : i+size])
		out.WriteRune(r)
		i += size
	}
	return pytypes.String(out.String()), nil
}

// decodeErrorAction applies one decoding error handler to the invalid span
// bad (at byte position pos) for the non-UTF-8 single-byte codec codecName
// with the given limit.
func decodeErrorAction(h string, out *strings.Builder, bad []byte, codecName string, pos, limit int) error {
	switch h {
	case "strict":
		return pytypes.ExceptionNewf(pytypes.UnicodeDecodeError,
			"'%s' codec can't decode byte 0x%02x in position %d: ordinal not in range(%d)",
			codecName, bad[0], pos, limit)
	case "replace":
		out.WriteString("\uFFFD")
	case "ignore":
		// Drop the invalid byte.
	case "backslashreplace":
		for _, c := range bad {
			fmt.Fprintf(out, `\x%02x`, c)
		}
	case "xmlcharrefreplace", "namereplace":
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"don't know how to handle UnicodeDecodeError in error callback")
	default:
		return pytypes.ExceptionNewf(pytypes.LookupError,
			"unknown error handler name '%s'", h)
	}
	return nil
}

// decodeUTF8ErrorAction applies one decoding error handler to the invalid
// UTF-8 span bad at byte position pos with the given CPython error reason.
func decodeUTF8ErrorAction(h string, out *strings.Builder, bad []byte, codecName string, pos int, reason string) error {
	switch h {
	case "strict":
		if len(bad) == 1 {
			return pytypes.ExceptionNewf(pytypes.UnicodeDecodeError,
				"'%s' codec can't decode byte 0x%02x in position %d: %s",
				codecName, bad[0], pos, reason)
		}
		return pytypes.ExceptionNewf(pytypes.UnicodeDecodeError,
			"'%s' codec can't decode bytes in position %d-%d: %s",
			codecName, pos, pos+len(bad)-1, reason)
	case "replace":
		out.WriteString("\uFFFD")
	case "ignore":
		// Drop the invalid span.
	case "backslashreplace":
		for _, c := range bad {
			fmt.Fprintf(out, `\x%02x`, c)
		}
	case "xmlcharrefreplace", "namereplace":
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"don't know how to handle UnicodeDecodeError in error callback")
	default:
		return pytypes.ExceptionNewf(pytypes.LookupError,
			"unknown error handler name '%s'", h)
	}
	return nil
}
