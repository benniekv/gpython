// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The UTF-32 stateless codecs.

package codecs

import (
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// encodeUTF32Text converts handler replacement text to UTF-32 bytes in the
// requested byte order without a BOM.
func encodeUTF32Text(text string, bigEndian bool) []byte {
	var out []byte
	for _, r := range text {
		out = append(out, encodeUTF32Rune(r, bigEndian)...)
	}
	return out
}

// encodeUTF32Rune appends r as one 32-bit code unit in the given byte order.
func encodeUTF32Rune(r rune, bigEndian bool) []byte {
	u := uint32(r)
	if bigEndian {
		return []byte{byte(u >> 24), byte(u >> 16), byte(u >> 8), byte(u)}
	}
	return []byte{byte(u), byte(u >> 8), byte(u >> 16), byte(u >> 24)}
}

// utf32EncodeData encodes s to UTF-32 in the given byte order, optionally
// prefixed with the byte order mark.
func utf32EncodeData(ctx pytypes.Context, s pytypes.String, errors string,
	bigEndian, bom bool) ([]byte, error) {
	codecName := "utf-32"
	if !bom {
		if bigEndian {
			codecName = "utf-32-be"
		} else {
			codecName = "utf-32-le"
		}
	}
	var out []byte
	if bom {
		if bigEndian {
			out = append(out, 0x00, 0x00, 0xFE, 0xFF)
		} else {
			out = append(out, 0xFF, 0xFE, 0x00, 0x00)
		}
	}
	runes := []rune(string(s))
	for i := 0; i < len(runes); {
		r := runes[i]
		if r < 0xD800 || r > 0xDFFF {
			out = append(out, encodeUTF32Rune(r, bigEndian)...)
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
				out = append(out, encodeUTF32Rune('?', bigEndian)...)
			}
			i = j
			continue
		case "ignore":
			i = j
			continue
		}
		repl, pos, err := applyEncodeError(ctx, codecName, s, runes, i, j, "surrogates not allowed", errors,
			func(text string) []byte { return encodeUTF32Text(text, bigEndian) })
		if err != nil {
			return nil, err
		}
		out = append(out, repl...)
		i = pos
	}
	return out, nil
}

// readUTF32Unit reads one 32-bit code unit at off.
func readUTF32Unit(b []byte, off int, bigEndian bool) uint32 {
	if bigEndian {
		return uint32(b[off])<<24 | uint32(b[off+1])<<16 | uint32(b[off+2])<<8 | uint32(b[off+3])
	}
	return uint32(b[off+3])<<24 | uint32(b[off+2])<<16 | uint32(b[off+1])<<8 | uint32(b[off])
}

// utf32DecodeData decodes UTF-32 bytes with the given byte order and BOM
// handling, returning the text, the bytes consumed and the reported byte
// order.
func utf32DecodeData(ctx pytypes.Context, input []byte, errors string, byteorder int, final bool) (string, int, int, error) {
	bigEndian := false
	reported := byteorder
	start := 0
	switch {
	case byteorder == 0:
		if len(input) >= 4 && input[0] == 0xFF && input[1] == 0xFE && input[2] == 0x00 && input[3] == 0x00 {
			bigEndian = false
			reported = -1
			start = 4
		} else if len(input) >= 4 && input[0] == 0x00 && input[1] == 0x00 && input[2] == 0xFE && input[3] == 0xFF {
			bigEndian = true
			reported = 1
			start = 4
		} else {
			bigEndian = false
			reported = 0
		}
	case byteorder < 0:
		bigEndian = false
	default:
		bigEndian = true
	}
	codecName := "utf-32-le"
	if bigEndian {
		codecName = "utf-32-be"
	}
	if byteorder == 0 && start == 0 && len(input) < 4 && final && len(input) > 0 {
		return "", 0, reported, pytypes.NewUnicodeDecodeError(codecName, pytypes.Bytes(input), 0, len(input), "truncated data")
	}

	var out []byte
	i := start
	for i < len(input) {
		if i+4 > len(input) {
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
		u := readUTF32Unit(input, i, bigEndian)
		if u > 0x10FFFF {
			repl, pos, err := applyDecodeError(ctx, codecName, input, i, i+4,
				"code point not in range(0x110000)", errors)
			if err != nil {
				return "", 0, reported, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		if u >= 0xD800 && u <= 0xDFFF {
			repl, pos, err := applyDecodeError(ctx, codecName, input, i, i+4,
				"code point in surrogate code point range(0xd800, 0xe000)", errors)
			if err != nil {
				return "", 0, reported, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		out = utf8.AppendRune(out, rune(u))
		i += 4
	}
	return string(out), i, reported, nil
}

// parseUTF32DecodeArgs parses (data, errors, [byteorder], final).
func parseUTF32DecodeArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict,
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

// utf32EncodeMethod implements _codecs.utf_32_encode(str, errors='strict').
func utf32EncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_32_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_32_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf32EncodeData(ctx, pytypes.String(s), errors, false, true)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf32DecodeMethod implements _codecs.utf_32_decode(data, errors='strict',
// final=False).
func utf32DecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF32DecodeArgs("utf_32_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf32DecodeData(ctx, []byte(b), errors, 0, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf32LEEncodeMethod implements _codecs.utf_32_le_encode.
func utf32LEEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_32_le_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_32_le_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf32EncodeData(ctx, pytypes.String(s), errors, false, false)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf32BEEncodeMethod implements _codecs.utf_32_be_encode.
func utf32BEEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_32_be_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_32_be_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf32EncodeData(ctx, pytypes.String(s), errors, true, false)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf32LEDecodeMethod implements _codecs.utf_32_le_decode.
func utf32LEDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF32DecodeArgs("utf_32_le_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf32DecodeData(ctx, []byte(b), errors, -1, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf32BEDecodeMethod implements _codecs.utf_32_be_decode.
func utf32BEDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, _, final, err := parseUTF32DecodeArgs("utf_32_be_decode", args, kwargs, false)
	if err != nil {
		return nil, err
	}
	out, consumed, _, err := utf32DecodeData(ctx, []byte(b), errors, 1, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}

// utf32ExDecodeMethod implements _codecs.utf_32_ex_decode(data,
// errors='strict', byteorder=0, final=False).
func utf32ExDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, errors, byteorder, final, err := parseUTF32DecodeArgs("utf_32_ex_decode", args, kwargs, true)
	if err != nil {
		return nil, err
	}
	out, consumed, reported, err := utf32DecodeData(ctx, []byte(b), errors, byteorder, final)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.String(out), pytypes.Int(consumed), pytypes.Int(reported)}, nil
}
