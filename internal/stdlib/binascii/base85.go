// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Base85 and Ascii85 encoding and decoding.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// base85Digits returns the 5 base-85 digits of value, most significant first.
func base85Digits(v uint64) [5]int {
	var d [5]int
	div := uint64(1)
	for i := 0; i < 4; i++ {
		div *= 85
	}
	for i := 0; i < 5; i++ {
		d[i] = int(v / div)
		v %= div
		if div > 1 {
			div /= 85
		}
	}
	return d
}

// base85Encode encodes data with alphabet using 4-byte groups.
func base85Encode(data, alphabet []byte, pad bool, wrapcol int) []byte {
	var raw []byte
	for i := 0; i < len(data); i += 4 {
		var block [4]byte
		n := len(data) - i
		if n > 4 {
			n = 4
		}
		copy(block[:], data[i:i+n])
		v := uint64(block[0])<<24 | uint64(block[1])<<16 | uint64(block[2])<<8 | uint64(block[3])
		digits := base85Digits(v)
		keep := 5
		if n < 4 && !pad {
			keep = n + 1
		}
		for k := 0; k < keep; k++ {
			raw = append(raw, alphabet[digits[k]])
		}
	}
	return wrapChunks(raw, 5, wrapcol)
}

// base85Decode decodes base85 data using alphabet.
func base85Decode(data, alphabet []byte, ign [256]bool, canonical bool) ([]byte, error) {
	var value [256]int
	for i := range value {
		value[i] = -1
	}
	for i, c := range alphabet {
		value[c] = i
	}
	chars := make([]byte, 0, len(data))
	for _, c := range data {
		if ign[c] {
			continue
		}
		if value[c] < 0 {
			return nil, pytypes.ExceptionNewf(binasciiError,
				"Non-base85 digit found: %c", rune(c))
		}
		chars = append(chars, c)
	}
	var out []byte
	for i := 0; i < len(chars); i += 5 {
		n := len(chars) - i
		if n > 5 {
			n = 5
		}
		if n == 1 {
			return nil, pytypes.ExceptionNewf(binasciiError, "Incomplete Base85 group")
		}
		var word uint64
		for j := 0; j < n; j++ {
			word = word*85 + uint64(value[chars[i+j]])
		}
		for j := n; j < 5; j++ {
			word = word*85 + 84
		}
		if word > 0xffffffff {
			return nil, pytypes.ExceptionNewf(binasciiError,
				"Base85 overflow in hunk starting at byte %d", len(out))
		}
		count := n - 1
		shift := uint(8 * (5 - n))
		shifted := word >> shift
		groupOut := make([]byte, count)
		for k := 0; k < count; k++ {
			groupOut[count-1-k] = byte(shifted >> (8 * uint(k)))
		}
		if canonical {
			re := base85Encode(groupOut, alphabet, false, 0)
			if len(re) != n {
				return nil, pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
			}
			for k := 0; k < n; k++ {
				if re[k] != chars[i+k] {
					return nil, pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
				}
			}
		}
		out = append(out, groupOut...)
	}
	return out, nil
}

// b2aBase85Method implements binascii.b2a_base85.
func b2aBase85Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_base85", args, kwargs, 1,
		[]string{"pad", "wrapcol", "alphabet"},
		[]pytypes.Object{pytypes.False, pytypes.Int(0), pytypes.Bytes(base85Alphabet)})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_base85() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], false)
	if err != nil {
		return nil, err
	}
	pad, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	wrapcol, err := wrapArg(kw[1])
	if err != nil {
		return nil, err
	}
	alphabet, err := alphabetArg(kw[2], 85)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(base85Encode(data, alphabet, pad, wrapcol)), nil
}

// a2bBase85Method implements binascii.a2b_base85.
func a2bBase85Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_base85", args, kwargs, 1,
		[]string{"alphabet", "ignorechars", "canonical"},
		[]pytypes.Object{pytypes.Bytes(base85Alphabet), pytypes.Bytes(""), pytypes.False})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_base85() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], true)
	if err != nil {
		return nil, err
	}
	alphabet, err := alphabetArg(kw[0], 85)
	if err != nil {
		return nil, err
	}
	ign, err := ignoreSet(kw[1])
	if err != nil {
		return nil, err
	}
	canonical, err := boolArg(kw[2])
	if err != nil {
		return nil, err
	}
	out, err := base85Decode(data, alphabet, ign, canonical)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}

// ascii85Encode encodes data as Ascii85 with the 3.15 options.
func ascii85Encode(data []byte, foldspaces, adobe, pad bool, wrapcol int) []byte {
	var content []byte
	for i := 0; i < len(data); i += 4 {
		var block [4]byte
		n := len(data) - i
		if n > 4 {
			n = 4
		}
		copy(block[:], data[i:i+n])
		v := uint32(block[0])<<24 | uint32(block[1])<<16 | uint32(block[2])<<8 | uint32(block[3])
		if n == 4 {
			if v == 0 {
				content = append(content, 'z')
				continue
			}
			if foldspaces && v == 0x20202020 {
				content = append(content, 'y')
				continue
			}
		}
		digits := base85Digits(uint64(v))
		keep := 5
		if n < 4 && !pad {
			keep = n + 1
		}
		for k := 0; k < keep; k++ {
			content = append(content, byte(digits[k]+33))
		}
	}
	if !adobe {
		return wrapLines(content, wrapcol, 0)
	}
	var out []byte
	lineLen := 0
	emit := func(c byte) {
		if wrapcol > 0 && lineLen >= wrapcol {
			out = append(out, '\n')
			lineLen = 0
		}
		out = append(out, c)
		lineLen++
	}
	emit('<')
	emit('~')
	for _, c := range content {
		emit(c)
	}
	emit('~')
	emit('>')
	return out
}

// ascii85Decode decodes Ascii85 data with the 3.15 options.
func ascii85Decode(data []byte, foldspaces, adobe, canonical bool, ign [256]bool) ([]byte, error) {
	if adobe {
		// Strip ignored characters from the ends before checking markers.
		filtered := make([]byte, 0, len(data))
		for _, c := range data {
			if !ign[c] {
				filtered = append(filtered, c)
			}
		}
		if len(filtered) < 2 || filtered[len(filtered)-2] != '~' || filtered[len(filtered)-1] != '>' {
			return nil, pytypes.ExceptionNewf(binasciiError,
				"Ascii85 encoded byte sequences must end with b'~>'")
		}
		filtered = filtered[:len(filtered)-2]
		if len(filtered) >= 2 && filtered[0] == '<' && filtered[1] == '~' {
			filtered = filtered[2:]
		}
		data = filtered
		ign = [256]bool{}
	}
	var out []byte
	var group [5]int
	groupLen := 0
	flush := func(n int) error {
		if n == 1 {
			return pytypes.ExceptionNewf(binasciiError, "Non-Ascii85 digit found")
		}
		var word uint64
		for j := 0; j < n; j++ {
			word = word*85 + uint64(group[j])
		}
		for j := n; j < 5; j++ {
			word = word*85 + 84
		}
		if word > 0xffffffff {
			return pytypes.ExceptionNewf(binasciiError, "Ascii85 overflow")
		}
		count := n - 1
		shift := uint(8 * (5 - n))
		shifted := word >> shift
		groupOut := make([]byte, count)
		for k := 0; k < count; k++ {
			groupOut[count-1-k] = byte(shifted >> (8 * uint(k)))
		}
		if canonical {
			re := ascii85Encode(groupOut, false, false, false, 0)
			if len(re) != n {
				return pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
			}
			for k := 0; k < n; k++ {
				if re[k] != byte(group[k]+33) {
					return pytypes.ExceptionNewf(binasciiError, "Non-zero padding bits")
				}
			}
		}
		out = append(out, groupOut...)
		groupLen = 0
		return nil
	}
	for _, c := range data {
		if ign[c] {
			continue
		}
		if c == 'z' {
			if groupLen != 0 {
				return nil, pytypes.ExceptionNewf(binasciiError, "Non-Ascii85 digit found: %c", rune(c))
			}
			out = append(out, 0, 0, 0, 0)
			continue
		}
		if c == 'y' && foldspaces {
			if groupLen != 0 {
				return nil, pytypes.ExceptionNewf(binasciiError, "Non-Ascii85 digit found: %c", rune(c))
			}
			out = append(out, ' ', ' ', ' ', ' ')
			continue
		}
		if c < '!' || c > 'u' {
			return nil, pytypes.ExceptionNewf(binasciiError, "Non-Ascii85 digit found: %c", rune(c))
		}
		group[groupLen] = int(c - '!')
		groupLen++
		if groupLen == 5 {
			if err := flush(5); err != nil {
				return nil, err
			}
		}
	}
	if groupLen > 0 {
		if err := flush(groupLen); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// b2aAscii85Method implements binascii.b2a_ascii85.
func b2aAscii85Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_ascii85", args, kwargs, 1,
		[]string{"foldspaces", "wrapcol", "pad", "adobe"},
		[]pytypes.Object{pytypes.False, pytypes.Int(0), pytypes.False, pytypes.False})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_ascii85() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], false)
	if err != nil {
		return nil, err
	}
	foldspaces, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	wrapcol, err := wrapArg(kw[1])
	if err != nil {
		return nil, err
	}
	pad, err := boolArg(kw[2])
	if err != nil {
		return nil, err
	}
	adobe, err := boolArg(kw[3])
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(ascii85Encode(data, foldspaces, adobe, pad, wrapcol)), nil
}

// a2bAscii85Method implements binascii.a2b_ascii85.
func a2bAscii85Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_ascii85", args, kwargs, 1,
		[]string{"foldspaces", "adobe", "ignorechars", "canonical"},
		[]pytypes.Object{pytypes.False, pytypes.False, pytypes.Bytes(""), pytypes.False})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_ascii85() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], true)
	if err != nil {
		return nil, err
	}
	foldspaces, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	adobe, err := boolArg(kw[1])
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
	out, err := ascii85Decode(data, foldspaces, adobe, canonical, ign)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}
