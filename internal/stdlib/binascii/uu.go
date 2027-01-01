// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// uuencoding and uudecoding.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// b2aUu encodes one uuencode line with CPython 3.15's backtick option.
func b2aUu(data []byte, backtick bool) ([]byte, error) {
	if len(data) > 45 {
		return nil, pytypes.ExceptionNewf(binasciiError, "At most 45 bytes at once")
	}
	out := make([]byte, 0, 2+((len(data)+2)/3)*4)
	if backtick && len(data) == 0 {
		out = append(out, '`')
	} else {
		out = append(out, byte(len(data)+32))
	}
	enc := func(v byte) byte {
		if v == 0 && backtick {
			return '`'
		}
		return v + 32
	}
	for i := 0; i < len(data); i += 3 {
		var b [3]byte
		n := len(data) - i
		if n > 3 {
			n = 3
		}
		copy(b[:], data[i:i+n])
		out = append(out,
			enc(b[0]>>2),
			enc((b[0]&0x03)<<4|b[1]>>4),
			enc((b[1]&0x0f)<<2|b[2]>>6),
			enc(b[2]&0x3f))
	}
	out = append(out, '\n')
	return out, nil
}

// a2bUu decodes one uuencoded line.
func a2bUu(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, pytypes.ExceptionNewf(binasciiError, "Missing length byte")
	}
	// CPython takes the length byte modulo 64 after subtracting 32, so a
	// single length byte decodes to that many zero bytes.
	length := (int(data[0]) - 32) & 0x3f
	rem := data[1:]
	groups := (length + 2) / 3
	need := groups * 4
	// A partial final 3-byte group only needs enough characters to carry the
	// remaining bytes; the remaining padding characters are whitespace.
	if length%3 == 1 {
		need = (length/3)*4 + 2
	} else if length%3 == 2 {
		need = (length/3)*4 + 3
	}
	if len(rem) > need {
		for _, c := range rem[need:] {
			// CPython accepts backticks as zero filler after the encoded
			// characters, like spaces and line endings.
			if c != ' ' && c != '`' && c != '\n' && c != '\r' && c != '	' {
				return nil, pytypes.ExceptionNewf(binasciiError, "Trailing garbage")
			}
		}
		rem = rem[:need]
	}
	// Pad a short line with zero digits, matching CPython's decoder.
	vals := make([]byte, need)
	for i := 0; i < len(rem); i++ {
		c := rem[i]
		if c == ' ' || c == '`' {
			vals[i] = 0
			continue
		}
		v := int(c) - 32
		if v < 0 || v > 63 {
			return nil, pytypes.ExceptionNewf(binasciiError, "Illegal char")
		}
		vals[i] = byte(v)
	}
	out := make([]byte, 0, length)
	var acc uint32
	bits := uint(0)
	for _, v := range vals {
		acc = acc<<6 | uint32(v)
		bits += 6
		for bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>bits))
		}
	}
	if len(out) > length {
		out = out[:length]
	}
	for len(out) < length {
		out = append(out, 0)
	}
	return out, nil
}

// b2aUuMethod implements binascii.b2a_uu.
func b2aUuMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_uu", args, kwargs, 1,
		[]string{"backtick"}, []pytypes.Object{pytypes.False})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_uu() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], false)
	if err != nil {
		return nil, err
	}
	backtick, err := boolArg(kw[0])
	if err != nil {
		return nil, err
	}
	out, err := b2aUu(data, backtick)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}

// a2bUuMethod implements binascii.a2b_uu.
func a2bUuMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, _, err := parseArgs("a2b_uu", args, kwargs, 1, nil, nil)
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_uu() takes exactly 1 positional argument (%d given)", len(pos))
	}
	data, err := bytesArg(pos[0], true)
	if err != nil {
		return nil, err
	}
	out, err := a2bUu(data)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}
