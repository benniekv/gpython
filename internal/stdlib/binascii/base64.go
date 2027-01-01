// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Base64 encoding and decoding with the CPython 3.15 keyword surface.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// base64Encode encodes data with alphabet, padding unless padded is false,
// wrapping at wrapcol characters when positive and appending newline when
// newline is true.
func base64Encode(data, alphabet []byte, padded bool, wrapcol int, newline bool) []byte {
	var raw []byte
	for i := 0; i < len(data); i += 3 {
		var b [3]byte
		n := len(data) - i
		if n > 3 {
			n = 3
		}
		copy(b[:], data[i:i+n])
		chars := [4]byte{
			alphabet[b[0]>>2],
			alphabet[(b[0]&0x03)<<4|b[1]>>4],
			alphabet[(b[1]&0x0f)<<2|b[2]>>6],
			alphabet[b[2]&0x3f],
		}
		switch n {
		case 3:
			raw = append(raw, chars[:]...)
		case 2:
			raw = append(raw, chars[:3]...)
			if padded {
				raw = append(raw, '=')
			}
		case 1:
			raw = append(raw, chars[:2]...)
			if padded {
				raw = append(raw, '=', '=')
			}
		}
	}
	out := wrapLines(raw, wrapcol, 0)
	if newline {
		out = append(out, '\n')
	}
	return out
}

// base64Decode decodes base64 data, returning CPython 3.15's errors.
func base64Decode(data, alphabet []byte, strictMode, padded, canonical bool, ign [256]bool) ([]byte, error) {
	var value [256]int
	for i := range value {
		value[i] = -1
	}
	for i, c := range alphabet {
		value[c] = i
	}
	var chars []byte
	padCount := 0
	paddingSeen := false
	for _, c := range data {
		if value[c] >= 0 {
			if paddingSeen {
				if strictMode {
					return nil, pytypes.ExceptionNewf(binasciiError, "Excess data after padding")
				}
				continue
			}
			chars = append(chars, c)
			continue
		}
		if c == '=' {
			paddingSeen = true
			padCount++
			continue
		}
		if strictMode {
			// ignorechars only ignores bytes that are not base64 alphabet
			// characters; CPython decodes '+' or '/' even when listed.
			if ign[c] {
				continue
			}
			return nil, pytypes.ExceptionNewf(binasciiError, "Only base64 data is allowed")
		}
		// Non-strict mode ignores every non-alphabet byte.
	}
	dataLen := len(chars)
	if padded {
		total := dataLen + padCount
		if total%4 != 0 {
			return nil, pytypes.ExceptionNewf(binasciiError, "Incorrect padding")
		}
		if dataLen == 0 {
			if padCount%4 != 0 {
				return nil, pytypes.ExceptionNewf(binasciiError, "Incorrect padding")
			}
		} else {
			expected := (4 - dataLen%4) % 4
			if expected == 3 || padCount != expected {
				return nil, pytypes.ExceptionNewf(binasciiError, "Incorrect padding")
			}
		}
	} else if dataLen%4 == 1 {
		return nil, pytypes.ExceptionNewf(binasciiError,
			"Invalid base64-encoded string: number of data characters (%d) cannot be 1 more than a multiple of 4", dataLen)
	}
	var out []byte
	for i := 0; i < dataLen; i += 4 {
		remain := dataLen - i
		take := remain
		if take > 4 {
			take = 4
		}
		var acc uint32
		for j := 0; j < take; j++ {
			acc = acc<<6 | uint32(value[chars[i+j]])
		}
		switch take {
		case 4:
			out = append(out, byte(acc>>16), byte(acc>>8), byte(acc))
		case 3:
			if canonical && acc&0x3 != 0 {
				return nil, pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
			}
			out = append(out, byte(acc>>10), byte(acc>>2))
		case 2:
			if canonical && acc&0xf != 0 {
				return nil, pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
			}
			out = append(out, byte(acc>>4))
		}
	}
	return out, nil
}

// b2aBase64Method implements binascii.b2a_base64.
func b2aBase64Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_base64", args, kwargs, 1,
		[]string{"padded", "wrapcol", "newline", "alphabet"},
		[]pytypes.Object{pytypes.True, pytypes.Int(0), pytypes.True, pytypes.Bytes(base64Alphabet)})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_base64() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], false)
	if err != nil {
		return nil, err
	}
	padded, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	wrapcol, err := wrapArg(kw[1])
	if err != nil {
		return nil, err
	}
	newline, err := boolArg(kw[2])
	if err != nil {
		return nil, err
	}
	alphabet, err := alphabetArg(kw[3], 64)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(base64Encode(data, alphabet, padded, wrapcol, newline)), nil
}

// a2bBase64Method implements binascii.a2b_base64.
func a2bBase64Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_base64", args, kwargs, 1,
		[]string{"strict_mode", "alphabet", "padded", "ignorechars", "canonical"},
		[]pytypes.Object{
			pytypes.False, pytypes.Bytes(base64Alphabet), pytypes.True,
			pytypes.Bytes(""), pytypes.False,
		})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_base64() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], true)
	if err != nil {
		return nil, err
	}
	strictMode, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	// CPython 3.15 defaults strict_mode to true when ignorechars is given,
	// and to false otherwise. In non-strict mode every non-alphabet byte is
	// ignored; in strict mode only ignorechars is ignored and any other
	// non-alphabet byte is an error.
	_, hasIgnore := kwargs.Get("ignorechars")
	_, hasStrict := kwargs.Get("strict_mode")
	if hasIgnore && !hasStrict {
		strictMode = true
	}
	alphabet, err := alphabetArg(kw[1], 64)
	if err != nil {
		return nil, err
	}
	padded, err := boolArg(kw[2])
	if err != nil {
		return nil, err
	}
	ign, err := ignoreSet(kw[3])
	if err != nil {
		return nil, err
	}
	canonical, err := boolArg(kw[4])
	if err != nil {
		return nil, err
	}
	out, err := base64Decode(data, alphabet, strictMode, padded, canonical, ign)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}
