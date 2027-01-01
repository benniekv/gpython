// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Base32 encoding and decoding with custom alphabets and padding rules.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// base32Encode encodes data using a 32-byte alphabet.
func base32Encode(data, alphabet []byte, padded bool, wrapcol int) []byte {
	var raw []byte
	for i := 0; i < len(data); i += 5 {
		var block [5]byte
		n := len(data) - i
		if n > 5 {
			n = 5
		}
		copy(block[:], data[i:i+n])
		raw = append(raw,
			alphabet[block[0]>>3],
			alphabet[(block[0]&0x07)<<2|block[1]>>6],
			alphabet[(block[1]&0x3f)>>1],
			alphabet[(block[1]&0x01)<<4|block[2]>>4],
			alphabet[(block[2]&0x0f)<<1|block[3]>>7],
			alphabet[(block[3]&0x7f)>>2],
			alphabet[(block[3]&0x03)<<3|block[4]>>5],
			alphabet[block[4]&0x1f])
		if n < 5 {
			chars := (n*8 + 4) / 5
			if n == 0 {
				chars = 0
			}
			raw = raw[:len(raw)-(8-chars)]
			if padded {
				for k := chars; k < 8; k++ {
					raw = append(raw, '=')
				}
			}
		}
	}
	return wrapChunks(raw, 8, wrapcol)
}

// base32Decode decodes base32 data with CPython 3.15's error texts.
func base32Decode(data, alphabet []byte, padded, canonical bool, ign [256]bool) ([]byte, error) {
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
		if ign[c] {
			continue
		}
		if c == '=' {
			paddingSeen = true
			padCount++
			continue
		}
		if value[c] < 0 {
			return nil, pytypes.ExceptionNewf(binasciiError,
				"Invalid base32-encoded string: bad character %q in input", string(c))
		}
		if paddingSeen {
			return nil, pytypes.ExceptionNewf(binasciiError,
				"Invalid base32-encoded string: data after padding")
		}
		chars = append(chars, c)
	}
	if padCount > 0 && !padded {
		return nil, pytypes.ExceptionNewf(binasciiError, "Padding not allowed")
	}
	dataLen := len(chars)
	if dataLen%8 != 0 && dataLen%8 != 2 && dataLen%8 != 4 && dataLen%8 != 5 && dataLen%8 != 7 {
		return nil, pytypes.ExceptionNewf(binasciiError,
			"Invalid base32-encoded string: number of data characters (%d) cannot be 1, 3, or 6 more than a multiple of 8", dataLen)
	}
	if padded {
		total := dataLen + padCount
		if total%8 != 0 {
			return nil, pytypes.ExceptionNewf(binasciiError, "Incorrect padding")
		}
		expected := (8 - dataLen%8) % 8
		if padCount != expected {
			return nil, pytypes.ExceptionNewf(binasciiError, "Incorrect padding")
		}
	}
	var out []byte
	for i := 0; i < dataLen; i += 8 {
		remain := dataLen - i
		take := remain
		if take > 8 {
			take = 8
		}
		acc := uint64(0)
		for j := 0; j < take; j++ {
			acc = acc<<5 | uint64(value[chars[i+j]])
		}
		bits := take * 5
		bytesOut := bits / 8
		extraBits := uint(bits % 8)
		if canonical && extraBits > 0 && acc&((uint64(1)<<extraBits)-1) != 0 {
			return nil, pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
		}
		value := acc >> extraBits
		for k := bytesOut - 1; k >= 0; k-- {
			out = append(out, byte(value>>(8*uint(k))))
		}
	}
	return out, nil
}

// b2aBase32Method implements binascii.b2a_base32.
func b2aBase32Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_base32", args, kwargs, 1,
		[]string{"padded", "wrapcol", "alphabet"},
		[]pytypes.Object{pytypes.True, pytypes.Int(0), pytypes.Bytes(base32Alphabet)})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_base32() takes exactly 1 positional argument (%d given)", len(pos))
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
	alphabet, err := alphabetArg(kw[2], 32)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(base32Encode(data, alphabet, padded, wrapcol)), nil
}

// a2bBase32Method implements binascii.a2b_base32.
func a2bBase32Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_base32", args, kwargs, 1,
		[]string{"padded", "alphabet", "ignorechars", "canonical"},
		[]pytypes.Object{
			pytypes.True, pytypes.Bytes(base32Alphabet), pytypes.Bytes(""), pytypes.False,
		})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_base32() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], true)
	if err != nil {
		return nil, err
	}
	padded, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	alphabet, err := alphabetArg(kw[1], 32)
	if err != nil {
		return nil, err
	}
	ign, err := ignoreSet(kw[2])
	if err != nil {
		return nil, err
	}
	canonical, err := boolArg(kw[3])
	if err != nil {
		return nil, err
	}
	out, err := base32Decode(data, alphabet, padded, canonical, ign)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}
