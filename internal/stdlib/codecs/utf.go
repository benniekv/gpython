// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The ASCII, latin-1 and UTF-8 stateless codecs and the shared error-handling
// helpers the other codec families use.

package codecs

import (
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// applyEncodeError resolves the error handler for the span runes[start:end]
// of s and returns the replacement bytes and the new rune position.
func applyEncodeError(ctx pytypes.Context, codec string, s pytypes.String,
	runes []rune, start, end int, reason, errors string,
	encodeText func(string) []byte) ([]byte, int, error) {
	handler, err := lookupErrorHandler(ctx, errors)
	if err != nil {
		return nil, 0, err
	}
	exc := pytypes.NewUnicodeEncodeError(codec, s, start, end, reason)
	reply, err := callErrorHandler(handler, exc, false, len(runes))
	if err != nil {
		return nil, 0, err
	}
	pos := reply.pos
	if pos <= start {
		pos = end
	}
	if reply.isBytes {
		return reply.raw, pos, nil
	}
	return encodeText(reply.text), pos, nil
}

// applyDecodeError resolves the error handler for the invalid span
// input[start:end] and returns the replacement string and the new byte
// position. Fast paths for strict, replace and ignore match CPython's C
// codecs, which handle those three handler names without a dict lookup.
func applyDecodeError(ctx pytypes.Context, codec string, input []byte,
	start, end int, reason, errors string) (string, int, error) {
	switch errors {
	case "strict":
		return "", 0, pytypes.NewUnicodeDecodeError(codec, pytypes.Bytes(input), start, end, reason)
	case "replace":
		return "\uFFFD", end, nil
	case "ignore":
		return "", end, nil
	}
	handler, err := lookupErrorHandler(ctx, errors)
	if err != nil {
		return "", 0, err
	}
	exc := pytypes.NewUnicodeDecodeError(codec, pytypes.Bytes(input), start, end, reason)
	reply, err := callErrorHandler(handler, exc, true, len(input))
	if err != nil {
		return "", 0, err
	}
	pos := reply.pos
	if pos <= start {
		pos = end
	}
	return reply.text, pos, nil
}

// encodeTextUTF8 converts a handler's replacement text to bytes as UTF-8.
func encodeTextUTF8(text string) []byte { return []byte(text) }

// asciiEncode encodes s to ASCII.
func asciiEncode(ctx pytypes.Context, s pytypes.String, errors string) ([]byte, error) {
	runes := []rune(string(s))
	var out []byte
	for i := 0; i < len(runes); {
		if runes[i] < 0x80 {
			out = append(out, byte(runes[i]))
			i++
			continue
		}
		j := i + 1
		for j < len(runes) && runes[j] >= 0x80 {
			j++
		}
		switch errors {
		case "strict":
			return nil, pytypes.NewUnicodeEncodeError("ascii", s, i, j, "ordinal not in range(128)")
		case "replace":
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
			i = j
			continue
		case "ignore":
			i = j
			continue
		}
		repl, pos, err := applyEncodeError(ctx, "ascii", s, runes, i, j, "ordinal not in range(128)", errors,
			func(text string) []byte {
				var b []byte
				for _, r := range text {
					if r < 0x80 {
						b = append(b, byte(r))
					} else {
						b = append(b, string(r)...)
					}
				}
				return b
			})
		if err != nil {
			return nil, err
		}
		out = append(out, repl...)
		i = pos
	}
	return out, nil
}

// latin1Encode encodes s to latin-1.
func latin1Encode(ctx pytypes.Context, s pytypes.String, errors string) ([]byte, error) {
	runes := []rune(string(s))
	var out []byte
	for i := 0; i < len(runes); {
		if runes[i] < 0x100 {
			out = append(out, byte(runes[i]))
			i++
			continue
		}
		j := i + 1
		for j < len(runes) && runes[j] >= 0x100 {
			j++
		}
		switch errors {
		case "strict":
			return nil, pytypes.NewUnicodeEncodeError("latin-1", s, i, j, "ordinal not in range(256)")
		case "replace":
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
			i = j
			continue
		case "ignore":
			i = j
			continue
		}
		repl, pos, err := applyEncodeError(ctx, "latin-1", s, runes, i, j, "ordinal not in range(256)", errors,
			func(text string) []byte {
				var b []byte
				for _, r := range text {
					if r < 0x100 {
						b = append(b, byte(r))
					} else {
						b = append(b, string(r)...)
					}
				}
				return b
			})
		if err != nil {
			return nil, err
		}
		out = append(out, repl...)
		i = pos
	}
	return out, nil
}

// utf8Encode encodes s to UTF-8. A Go string is always valid UTF-8; the
// surrogate check exists for completeness with CPython's error reason.
func utf8Encode(ctx pytypes.Context, s pytypes.String, errors string) ([]byte, error) {
	runes := []rune(string(s))
	var out []byte
	for i := 0; i < len(runes); {
		r := runes[i]
		if r < 0xD800 || r > 0xDFFF {
			out = utf8.AppendRune(out, r)
			i++
			continue
		}
		j := i + 1
		for j < len(runes) && runes[j] >= 0xD800 && runes[j] <= 0xDFFF {
			j++
		}
		switch errors {
		case "strict":
			return nil, pytypes.NewUnicodeEncodeError("utf-8", s, i, j, "surrogates not allowed")
		case "replace":
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
			i = j
			continue
		case "ignore":
			i = j
			continue
		}
		repl, pos, err := applyEncodeError(ctx, "utf-8", s, runes, i, j, "surrogates not allowed", errors, encodeTextUTF8)
		if err != nil {
			return nil, err
		}
		out = append(out, repl...)
		i = pos
	}
	return out, nil
}

// asciiDecode decodes ASCII bytes.
func asciiDecode(ctx pytypes.Context, input []byte, errors string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(input); {
		if input[i] < 0x80 {
			out.WriteByte(input[i])
			i++
			continue
		}
		repl, pos, err := applyDecodeError(ctx, "ascii", input, i, i+1, "ordinal not in range(128)", errors)
		if err != nil {
			return "", err
		}
		out.WriteString(repl)
		i = pos
	}
	return out.String(), nil
}

// latin1Decode decodes latin-1 bytes; every byte maps to the same code point.
func latin1Decode(input []byte) string {
	var out strings.Builder
	for _, b := range input {
		out.WriteRune(rune(b))
	}
	return out.String()
}

// utf8DecodeData decodes UTF-8 bytes, returning the decoded text and the
// number of input bytes consumed. With final false an incomplete trailing
// sequence stays unconsumed instead of raising an error.
func utf8DecodeData(ctx pytypes.Context, input []byte, errors string, final bool) (string, int, error) {
	var out strings.Builder
	i := 0
	for i < len(input) {
		c := input[i]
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
		}
		span := 1
		reason := "invalid start byte"
		if size > 0 {
			ok := true
			for j := 1; j < size; j++ {
				if i+j >= len(input) {
					if !final {
						return out.String(), i, nil
					}
					ok = false
					span = len(input) - i
					reason = "unexpected end of data"
					break
				}
				b := input[i+j]
				cont := b >= 0x80 && b <= 0xBF
				if cont && j == 1 {
					switch c {
					case 0xE0:
						cont = b >= 0xA0
					case 0xED:
						cont = b <= 0x9F
					case 0xF0:
						cont = b >= 0x90
					case 0xF4:
						cont = b <= 0x8F
					}
				}
				if !cont {
					ok = false
					span = j
					reason = "invalid continuation byte"
					break
				}
			}
			if ok {
				r, _ := utf8.DecodeRune(input[i : i+size])
				out.WriteRune(r)
				i += size
				continue
			}
		}
		repl, pos, err := applyDecodeError(ctx, "utf-8", input, i, i+span, reason, errors)
		if err != nil {
			return "", 0, err
		}
		out.WriteString(repl)
		if pos <= i {
			pos = i + span
		}
		i = pos
	}
	return out.String(), i, nil
}

// asciiEncodeMethod implements _codecs.ascii_encode(str, errors='strict').
func asciiEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("ascii_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("ascii_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := asciiEncode(ctx, pytypes.String(s), errors)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// asciiDecodeMethod implements _codecs.ascii_decode(data, errors='strict').
func asciiDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("ascii_decode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	out, err := asciiDecode(ctx, []byte(b), errors)
	if err != nil {
		return nil, err
	}
	return strResult(out, len(b)), nil
}

// latin1EncodeMethod implements _codecs.latin_1_encode(str, errors='strict').
func latin1EncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("latin_1_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("latin_1_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := latin1Encode(ctx, pytypes.String(s), errors)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// latin1DecodeMethod implements _codecs.latin_1_decode(data, errors='strict').
func latin1DecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, err
	}
	if _, err := optionalStringArg("latin_1_decode", args, kwargs, 1, "errors", "strict"); err != nil {
		return nil, err
	}
	return strResult(latin1Decode([]byte(b)), len(b)), nil
}

// utf8EncodeMethod implements _codecs.utf_8_encode(str, errors='strict').
func utf8EncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_8_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_8_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf8Encode(ctx, pytypes.String(s), errors)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf8DecodeMethod implements _codecs.utf_8_decode(data, errors='strict',
// final=False).
func utf8DecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_8_decode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	final, err := optionalBoolArg(args, kwargs, 2, "final")
	if err != nil {
		return nil, err
	}
	out, consumed, err := utf8DecodeData(ctx, []byte(b), errors, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}
