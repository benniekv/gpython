// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hexadecimal conversions: b2a_hex, a2b_hex, hexlify and unhexlify.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// a2bHexDoc is CPython 3.15's a2b_hex.__doc__.
const a2bHexDoc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).
This function is also available as "unhexlify()".`

// b2aHexDoc is CPython 3.15's b2a_hex.__doc__.
const b2aHexDoc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "hexlify()".`

// unhexlifyDoc is CPython 3.15's unhexlify.__doc__.
const unhexlifyDoc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).`

// hexlifyDoc is CPython 3.15's hexlify.__doc__.
const hexlifyDoc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "b2a_hex()".`

// hexValue decodes one ASCII hex digit.
func hexValue(c byte) (int, bool) {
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

// a2bHex implements binascii.a2b_hex(hexstr, /, *, ignorechars=b”).
func a2bHex(hexstr, ignorechars pytypes.Object) ([]byte, error) {
	data, err := bytesArg(hexstr, true)
	if err != nil {
		return nil, err
	}
	ign, err := ignoreSet(ignorechars)
	if err != nil {
		return nil, err
	}
	filtered := make([]byte, 0, len(data))
	for _, c := range data {
		if !ign[c] {
			filtered = append(filtered, c)
		}
	}
	if len(filtered)%2 != 0 {
		return nil, pytypes.ExceptionNewf(binasciiError, "Odd number of hexadecimal digits")
	}
	out := make([]byte, len(filtered)/2)
	for i := 0; i < len(filtered); i += 2 {
		hi, ok := hexValue(filtered[i])
		if !ok {
			return nil, pytypes.ExceptionNewf(binasciiError, "Non-hexadecimal digit found")
		}
		lo, ok := hexValue(filtered[i+1])
		if !ok {
			return nil, pytypes.ExceptionNewf(binasciiError, "Non-hexadecimal digit found")
		}
		out[i/2] = byte(hi<<4 | lo)
	}
	return out, nil
}

// a2bHexMethod implements binascii.a2b_hex and binascii.unhexlify.
func a2bHexMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_hex", args, kwargs, 1,
		[]string{"ignorechars"}, []pytypes.Object{pytypes.Bytes("")})
	if err != nil {
		return nil, err
	}
	if len(pos) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_hex() takes exactly 1 positional argument (0 given)")
	}
	out, err := a2bHex(pos[0], kw[0])
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}

// b2aHex implements binascii.b2a_hex/hexlify(data, sep?, bytes_per_sep=1).
func b2aHexMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_hex() takes 1 to 3 positional arguments (%d given)", len(args))
	}
	data, err := bytesArg(args[0], false)
	if err != nil {
		return nil, err
	}
	var sepObj pytypes.Object
	bpsObj := pytypes.Object(pytypes.Int(1))
	if len(args) > 1 {
		sepObj = args[1]
	}
	if len(args) > 2 {
		bpsObj = args[2]
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "sep":
			if sepObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"b2a_hex() got multiple values for argument 'sep'")
			}
			sepObj = item.Value
		case "bytes_per_sep":
			if len(args) > 2 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"b2a_hex() got multiple values for argument 'bytes_per_sep'")
			}
			bpsObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"b2a_hex() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	sepSet := sepObj != nil
	var sepVal byte
	if sepSet {
		switch s := sepObj.(type) {
		case pytypes.Bytes:
			if len(s) != 1 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError, "sep must be length 1.")
			}
			sepVal = s[0]
		case pytypes.String:
			runes := []rune(string(s))
			if len(runes) != 1 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError, "sep must be length 1.")
			}
			if runes[0] > 127 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError, "sep must be ASCII.")
			}
			sepVal = byte(runes[0])
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"object of type '%s' has no len()", sepObj.Type().Name)
		}
	}
	bps, err := intArg(bpsObj)
	if err != nil {
		return nil, err
	}
	const digits = "0123456789abcdef"
	n := len(data)
	out := make([]byte, 0, n*2+n)
	step := bps
	if step < 0 {
		step = -step
	}
	for i, c := range data {
		if i > 0 && sepSet && step != 0 {
			if bps > 0 {
				if (n-i)%step == 0 {
					out = append(out, sepVal)
				}
			} else if i%step == 0 {
				out = append(out, sepVal)
			}
		}
		out = append(out, digits[c>>4], digits[c&0x0f])
	}
	return pytypes.Bytes(out), nil
}
