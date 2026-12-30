// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The UTF-16 stateless codecs.

package codecs

import (
	"unicode/utf16"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// encodeUTF16Text converts handler replacement text to UTF-16 bytes in the
// requested byte order without a BOM.
func encodeUTF16Text(text string, bigEndian bool) []byte {
	var out []byte
	for _, r := range text {
		units := utf16.Encode([]rune{r})
		for _, u := range units {
			if bigEndian {
				out = append(out, byte(u>>8), byte(u))
			} else {
				out = append(out, byte(u), byte(u>>8))
			}
		}
	}
	return out
}

// utf16EncodeData encodes s to UTF-16 in the given byte order, optionally
// prefixed with the byte order mark.
func utf16EncodeData(ctx pytypes.Context, s pytypes.String, errors string,
	bigEndian, bom bool) ([]byte, error) {
	codecName := "utf-16"
	if !bom {
		if bigEndian {
			codecName = "utf-16-be"
		} else {
			codecName = "utf-16-le"
		}
	}
	var out []byte
	if bom {
		if bigEndian {
			out = append(out, 0xFE, 0xFF)
		} else {
			out = append(out, 0xFF, 0xFE)
		}
	}
	runes := []rune(string(s))
	for i := 0; i < len(runes); {
		r := runes[i]
		if r < 0xD800 || r > 0xDFFF {
			for _, u := range utf16.Encode([]rune{r}) {
				if bigEndian {
					out = append(out, byte(u>>8), byte(u))
				} else {
					out = append(out, byte(u), byte(u>>8))
				}
			}
			i++
			continue
		}
		j := i + 1
		for j < len(runes) && runes[j] >= 0xD800 && runes[j] <= 0xDFFF {
			j++
		}
		switch errors {
		case "strict":
			return nil, pytypes.NewUnicodeEncodeError(codecName, s, i, j, "surrogates not allowed")
		case "replace":
			for k := i; k < j; k++ {
				if bigEndian {
					out = append(out, 0x00, '?')
				} else {
					out = append(out, '?', 0x00)
				}
			}
			i = j
			continue
		case "ignore":
			i = j
			continue
		}
		repl, pos, err := applyEncodeError(ctx, codecName, s, runes, i, j, "surrogates not allowed", errors,
			func(text string) []byte { return encodeUTF16Text(text, bigEndian) })
		if err != nil {
			return nil, err
		}
		out = append(out, repl...)
		i = pos
	}
	return out, nil
}

// readUTF16Unit reads one 16-bit code unit at off.
func readUTF16Unit(b []byte, off int, bigEndian bool) uint16 {
	if bigEndian {
		return uint16(b[off])<<8 | uint16(b[off+1])
	}
	return uint16(b[off+1])<<8 | uint16(b[off])
}

// utf16DecodeData decodes UTF-16 bytes with the given byte order and BOM
// handling. It returns the decoded text, the number of bytes consumed and the
// byte order CPython reports from utf_16_ex_decode.
func utf16DecodeData(ctx pytypes.Context, input []byte, errors string, byteorder int, final bool) (string, int, int, error) {
	bigEndian := false
	reported := byteorder
	start := 0
	switch {
	case byteorder == 0:
		if len(input) >= 2 && input[0] == 0xFF && input[1] == 0xFE {
			bigEndian = false
			reported = -1
			start = 2
		} else if len(input) >= 2 && input[0] == 0xFE && input[1] == 0xFF {
			bigEndian = true
			reported = 1
			start = 2
		} else {
			// Native order (little endian on the hosts gpython targets),
			// reported as undetermined (0) like CPython.
			bigEndian = false
			reported = 0
		}
	case byteorder < 0:
		bigEndian = false
	default:
		bigEndian = true
	}
	codecName := "utf-16-le"
	if bigEndian {
		codecName = "utf-16-be"
	}
	if byteorder == 0 && start == 0 && len(input) < 2 && final && len(input) > 0 {
		return "", 0, reported, pytypes.NewUnicodeDecodeError(codecName, pytypes.Bytes(input), 0, len(input), "truncated data")
	}

	var out []byte
	i := start
	for i < len(input) {
		if i+2 > len(input) {
			if !final {
				return string(out), i, reported, nil
			}
			repl, pos, err := applyDecodeError(ctx, codecName, input, i, len(input), "truncated data", errors)
			if err != nil {
				return "", 0, reported, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		u := readUTF16Unit(input, i, bigEndian)
		if u >= 0xD800 && u <= 0xDBFF {
			if i+4 > len(input) {
				if !final {
					return string(out), i, reported, nil
				}
				repl, pos, err := applyDecodeError(ctx, codecName, input, i, i+2, "unexpected end of data", errors)
				if err != nil {
					return "", 0, reported, err
				}
				out = append(out, repl...)
				i = pos
				continue
			}
			u2 := readUTF16Unit(input, i+2, bigEndian)
			if u2 >= 0xDC00 && u2 <= 0xDFFF {
				r := utf16.DecodeRune(rune(u), rune(u2))
				out = utf8.AppendRune(out, r)
				i += 4
				continue
			}
			repl, pos, err := applyDecodeError(ctx, codecName, input, i, i+2, "illegal UTF-16 surrogate", errors)
			if err != nil {
				return "", 0, reported, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		if u >= 0xDC00 && u <= 0xDFFF {
			repl, pos, err := applyDecodeError(ctx, codecName, input, i, i+2, "illegal encoding", errors)
			if err != nil {
				return "", 0, reported, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		out = utf8.AppendRune(out, rune(u))
		i += 2
	}
	return string(out), i, reported, nil
}

// parseUTF16DecodeArgs parses (data, errors, [byteorder], final).
func parseUTF16DecodeArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict,
	withByteorder bool) (pytypes.Bytes, string, int, bool, error) {
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, "", 0, false, err
	}
	errors, err := optionalStringArg(name, args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, "", 0, false, err
	}
	bo := 0
	idx := 2
	if withByteorder {
		if len(args) > 2 {
			n, convErr := pytypes.MakeGoInt(args[2])
			if convErr != nil {
				return nil, "", 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() argument 3 must be int, not %s", name, args[2].Type().Name)
			}
			bo = n
		} else if v, ok := kwargs.Get("byteorder"); ok {
			n, convErr := pytypes.MakeGoInt(v)
			if convErr != nil {
				return nil, "", 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() argument 'byteorder' must be int, not %s", name, v.Type().Name)
			}
			bo = n
		}
		idx = 3
	}
	final, err := optionalBoolArg(args, kwargs, idx, "final")
	if err != nil {
		return nil, "", 0, false, err
	}
	return b, errors, bo, final, nil
}

// utf16EncodeMethod implements _codecs.utf_16_encode(str, errors='strict').
func utf16EncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_16_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_16_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf16EncodeData(ctx, pytypes.String(s), errors, false, true)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf16DecodeMethod implements _codecs.utf_16_decode(data, errors='strict',
// final=False).
func utf16DecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF16DecodeArgs("utf_16_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf16DecodeData(ctx, []byte(b), errors, 0, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf16LEEncodeMethod implements _codecs.utf_16_le_encode(str,
// errors='strict').
func utf16LEEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_16_le_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_16_le_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf16EncodeData(ctx, pytypes.String(s), errors, false, false)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf16BEEncodeMethod implements _codecs.utf_16_be_encode(str,
// errors='strict').
func utf16BEEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_16_be_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_16_be_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf16EncodeData(ctx, pytypes.String(s), errors, true, false)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf16LEDecodeMethod implements _codecs.utf_16_le_decode.
func utf16LEDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF16DecodeArgs("utf_16_le_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf16DecodeData(ctx, []byte(b), errors, -1, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf16BEDecodeMethod implements _codecs.utf_16_be_decode.
func utf16BEDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF16DecodeArgs("utf_16_be_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf16DecodeData(ctx, []byte(b), errors, 1, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf16ExDecodeMethod implements _codecs.utf_16_ex_decode(data,
// errors='strict', byteorder=0, final=False).
func utf16ExDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, byteorder, final, err := parseUTF16DecodeArgs("utf_16_ex_decode", args, kwargs, true)
	if err != nil {
		return nil, err
	}
	out, consumed, reported, err := utf16DecodeData(ctx, []byte(b), errors, byteorder, final)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.String(out), pytypes.Int(consumed), pytypes.Int(reported)}, nil
}
