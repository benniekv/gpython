// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The escape, unicode_escape and raw_unicode_escape codecs and
// readbuffer_encode.

package codecs

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// hexVal returns the value of an ASCII hex digit.
func hexVal(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	}
	return 0, false
}

// escapeEncodeBytes implements _codecs.escape_encode on bytes.
func escapeEncodeBytes(input []byte) []byte {
	out := make([]byte, 0, len(input))
	for _, b := range input {
		switch b {
		case '\t':
			out = append(out, `\t`...)
		case '\n':
			out = append(out, `\n`...)
		case '\r':
			out = append(out, `\r`...)
		case '\\':
			out = append(out, `\\`...)
		case '\'':
			out = append(out, `\'`...)
		default:
			if b < 0x20 || b >= 0x7f {
				out = append(out, fmt.Sprintf(`\x%02x`, b)...)
			} else {
				out = append(out, b)
			}
		}
	}
	return out
}

// escapeDecodeBytes implements _codecs.escape_decode.
func escapeDecodeBytes(input []byte) ([]byte, error) {
	out := make([]byte, 0, len(input))
	for i := 0; i < len(input); {
		b := input[i]
		if b != '\\' {
			out = append(out, b)
			i++
			continue
		}
		if i+1 >= len(input) {
			out = append(out, '\\')
			i++
			continue
		}
		c := input[i+1]
		switch c {
		case '\n':
			i += 2
		case 'n':
			out = append(out, '\n')
			i += 2
		case 't':
			out = append(out, '\t')
			i += 2
		case 'r':
			out = append(out, '\r')
			i += 2
		case 'a':
			out = append(out, '\a')
			i += 2
		case 'b':
			out = append(out, '\b')
			i += 2
		case 'f':
			out = append(out, '\f')
			i += 2
		case 'v':
			out = append(out, '\v')
			i += 2
		case '\\', '\'', '"':
			out = append(out, c)
			i += 2
		case 'x':
			if i+3 >= len(input) {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError, `invalid \x escape at position %d`, i)
			}
			h1, ok1 := hexVal(input[i+2])
			h2, ok2 := hexVal(input[i+3])
			if !ok1 || !ok2 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError, `invalid \x escape at position %d`, i)
			}
			out = append(out, byte(h1<<4|h2))
			i += 4
		default:
			if c >= '0' && c <= '7' {
				val := 0
				j := i + 1
				n := 0
				for j < len(input) && n < 3 && input[j] >= '0' && input[j] <= '7' {
					val = val*8 + int(input[j]-'0')
					j++
					n++
				}
				out = append(out, byte(val&0xff))
				i = j
				continue
			}
			out = append(out, '\\', c)
			i += 2
		}
	}
	return out, nil
}

// unicodeEscapeEncodeString implements unicode_escape_encode.
func unicodeEscapeEncodeString(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r == '\n':
			out = append(out, `\n`...)
		case r == '\r':
			out = append(out, `\r`...)
		case r == '\t':
			out = append(out, `\t`...)
		case r == '\\':
			out = append(out, `\\`...)
		case r >= 0x20 && r < 0x7f:
			out = append(out, byte(r))
		case r < 0x100:
			out = append(out, fmt.Sprintf(`\x%02x`, r)...)
		case r < 0x10000:
			out = append(out, fmt.Sprintf(`\u%04x`, r)...)
		default:
			out = append(out, fmt.Sprintf(`\U%08x`, r)...)
		}
	}
	return out
}

// rawUnicodeEscapeEncodeString implements raw_unicode_escape_encode.
func rawUnicodeEscapeEncodeString(s string) []byte {
	var out []byte
	for _, r := range s {
		switch {
		case r < 0x100:
			out = append(out, byte(r))
		case r < 0x10000:
			out = append(out, fmt.Sprintf(`\u%04x`, r)...)
		default:
			out = append(out, fmt.Sprintf(`\U%08x`, r)...)
		}
	}
	return out
}

// parseHexDigits parses n hex digits starting at off. It reports how many
// digits were consumed and whether all were valid hex digits.
func parseHexDigits(input []byte, off, n int) (int, int, error) {
	if off+n > len(input) {
		return 0, 0, errTruncated
	}
	val := 0
	for i := 0; i < n; i++ {
		v, ok := hexVal(input[off+i])
		if !ok {
			return 0, 0, errTruncated
		}
		val = val<<4 | v
	}
	return val, n, nil
}

// errTruncated is the sentinel for an incomplete or invalid hex escape.
var errTruncated = &dawgError{"truncated"}

// unicodeEscapeDecodeBytes implements unicode_escape_decode over input bytes.
func unicodeEscapeDecodeBytes(input []byte) (string, error) {
	var out strings.Builder
	for i := 0; i < len(input); {
		b := input[i]
		if b != '\\' {
			out.WriteRune(rune(b))
			i++
			continue
		}
		start := i
		if i+1 >= len(input) {
			out.WriteByte('\\')
			i++
			continue
		}
		c := input[i+1]
		want := 0
		base := 0
		switch c {
		case 'x':
			want, base = 2, i+2
		case 'u':
			want, base = 4, i+2
		case 'U':
			want, base = 8, i+2
		}
		if want > 0 {
			val, _, err := parseHexDigits(input, base, want)
			if err != nil {
				end := start + 2 + want
				if end > len(input) {
					end = len(input)
				}
				label := strings.Repeat("X", want)
				reason := fmt.Sprintf("truncated \\%c%s escape", c, label)
				return "", pytypes.NewUnicodeDecodeError("unicodeescape", pytypes.Bytes(input), start, end, reason)
			}
			if c == 'U' && val > 0x10FFFF {
				return "", pytypes.NewUnicodeDecodeError("unicodeescape", pytypes.Bytes(input),
					start, start+10, "illegal Unicode character")
			}
			out.WriteRune(rune(val))
			i = base + want
			continue
		}
		switch c {
		case 'n':
			out.WriteByte('\n')
			i += 2
		case 't':
			out.WriteByte('\t')
			i += 2
		case 'r':
			out.WriteByte('\r')
			i += 2
		case 'a':
			out.WriteByte('\a')
			i += 2
		case 'b':
			out.WriteByte('\b')
			i += 2
		case 'f':
			out.WriteByte('\f')
			i += 2
		case 'v':
			out.WriteByte('\v')
			i += 2
		case '\\', '\'', '"':
			out.WriteByte(c)
			i += 2
		case '\n':
			i += 2
		case 'N':
			if i+2 < len(input) && input[i+2] == '{' {
				closeIdx := -1
				for j := i + 3; j < len(input); j++ {
					if input[j] == '}' {
						closeIdx = j
						break
					}
				}
				if closeIdx < 0 {
					return "", pytypes.NewUnicodeDecodeError("unicodeescape", pytypes.Bytes(input),
						start, len(input), `malformed \N character escape`)
				}
				name := string(input[i+3 : closeIdx])
				text, ok := nameToText(name)
				if !ok {
					return "", pytypes.NewUnicodeDecodeError("unicodeescape", pytypes.Bytes(input),
						start, closeIdx+1, "unknown Unicode character name")
				}
				out.WriteString(text)
				i = closeIdx + 1
				continue
			}
			out.WriteByte('\\')
			out.WriteByte(c)
			i += 2
		default:
			if c >= '0' && c <= '7' {
				val := 0
				j := i + 1
				n := 0
				for j < len(input) && n < 3 && input[j] >= '0' && input[j] <= '7' {
					val = val*8 + int(input[j]-'0')
					j++
					n++
				}
				out.WriteRune(rune(val))
				i = j
				continue
			}
			out.WriteByte('\\')
			out.WriteByte(c)
			i += 2
		}
	}
	return out.String(), nil
}

// rawUnicodeEscapeDecodeBytes implements raw_unicode_escape_decode over input
// bytes: only \uXXXX and \UXXXXXXXX (plus \N{...}? no) are decoded; every
// other backslash is kept literally.
func rawUnicodeEscapeDecodeBytes(input []byte) (string, error) {
	var out strings.Builder
	for i := 0; i < len(input); {
		b := input[i]
		if b != '\\' {
			out.WriteRune(rune(b))
			i++
			continue
		}
		start := i
		if i+1 < len(input) && (input[i+1] == 'u' || input[i+1] == 'U') {
			c := input[i+1]
			want := 4
			if c == 'U' {
				want = 8
			}
			val, _, err := parseHexDigits(input, i+2, want)
			if err != nil {
				end := start + 2 + want
				if end > len(input) {
					end = len(input)
				}
				label := strings.Repeat("X", want)
				reason := fmt.Sprintf("truncated \\%c%s escape", c, label)
				return "", pytypes.NewUnicodeDecodeError("rawunicodeescape", pytypes.Bytes(input), start, end, reason)
			}
			if c == 'U' && val > 0x10FFFF {
				return "", pytypes.NewUnicodeDecodeError("rawunicodeescape", pytypes.Bytes(input),
					start, start+10, "illegal Unicode character")
			}
			out.WriteRune(rune(val))
			i += 2 + want
			continue
		}
		out.WriteByte('\\')
		i++
	}
	return out.String(), nil
}

// escapeEncodeMethod implements _codecs.escape_encode(bytes, errors='strict').
func escapeEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "escape_encode expected at least 1 argument, got 0")
	}
	b, ok := args[0].(pytypes.Bytes)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"escape_encode() argument 1 must be bytes, not %s", args[0].Type().Name)
	}
	if _, err := optionalStringArg("escape_encode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out := escapeEncodeBytes([]byte(b))
	return bytesResult(out, len(b)), nil
}

// escapeDecodeMethod implements _codecs.escape_decode(data, errors='strict').
func escapeDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "escape_decode expected at most 2 arguments, got %d", len(args))
	}
	input, _, err := decodeData(args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("escape_decode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out, err := escapeDecodeBytes(input)
	if err != nil {
		return nil, err
	}
	return bytesResult(out, len(input)), nil
}

// unicodeEscapeEncodeMethod implements _codecs.unicode_escape_encode(str,
// errors='strict').
func unicodeEscapeEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	s, err := wantString("unicode_escape_encode", args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("unicode_escape_encode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out := unicodeEscapeEncodeString(s)
	return bytesResult(out, len([]rune(s))), nil
}

// rawUnicodeEscapeEncodeMethod implements
// _codecs.raw_unicode_escape_encode(str, errors='strict').
func rawUnicodeEscapeEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	s, err := wantString("raw_unicode_escape_encode", args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("raw_unicode_escape_encode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out := rawUnicodeEscapeEncodeString(s)
	return bytesResult(out, len([]rune(s))), nil
}

// unicodeEscapeDecodeMethod implements _codecs.unicode_escape_decode(data,
// errors='strict').
func unicodeEscapeDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	input, _, err := decodeData(args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("unicode_escape_decode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out, err := unicodeEscapeDecodeBytes(input)
	if err != nil {
		return nil, err
	}
	return strResult(out, len(input)), nil
}

// rawUnicodeEscapeDecodeMethod implements
// _codecs.raw_unicode_escape_decode(data, errors='strict').
func rawUnicodeEscapeDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	input, _, err := decodeData(args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("raw_unicode_escape_decode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	out, err := rawUnicodeEscapeDecodeBytes(input)
	if err != nil {
		return nil, err
	}
	return strResult(out, len(input)), nil
}

// readbufferEncodeMethod implements _codecs.readbuffer_encode(obj).
func readbufferEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "readbuffer_encode expected at least 1 argument, got 0")
	}
	switch v := args[0].(type) {
	case pytypes.Bytes:
		return bytesResult([]byte(v), len(v)), nil
	case pytypes.String:
		b, err := utf8Encode(ctx, v, "strict")
		if err != nil {
			return nil, err
		}
		return bytesResult(b, len(b)), nil
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not '%s'", args[0].Type().Name)
	}
}
