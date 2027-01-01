// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Quoted-printable encoding and decoding.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// a2bQpDoc is CPython 3.15's a2b_qp.__doc__.
const a2bQpDoc = `Decode a string of qp-encoded data.`

// b2aQpDoc is CPython 3.15's b2a_qp.__doc__.
const b2aQpDoc = `Encode a string using quoted-printable encoding.

On encoding, when istext is set, newlines are not encoded, and white
space at end of lines is.  When istext is not set, \r and \n (CR/LF)
are both encoded.  When quotetabs is set, space and tabs are encoded.`

// qpHex is the uppercase hexadecimal digit alphabet for QP escapes.
const qpHex = "0123456789ABCDEF"

// isQpHexDigit reports whether c is a hexadecimal digit.
func isQpHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// qpHexVal returns the value of one hexadecimal digit.
func qpHexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

// b2aQp encodes data as quoted-printable.
func b2aQp(data []byte, quotetabs, istext, header bool) []byte {
	var out []byte
	lineLen := 0
	emitToken := func(tok []byte, moreOnLine bool) {
		if lineLen+len(tok) > 76 || (moreOnLine && lineLen+len(tok) > 75) {
			out = append(out, '=', '\n')
			lineLen = 0
		}
		out = append(out, tok...)
		lineLen += len(tok)
	}
	for i, c := range data {
		moreOnLine := i+1 < len(data) && data[i+1] != '\n' && data[i+1] != '\r'
		atEndOfLine := i+1 >= len(data) || data[i+1] == '\n' || data[i+1] == '\r'
		switch {
		case c == '\n':
			if istext {
				out = append(out, c)
				lineLen = 0
			} else {
				emitToken([]byte{'=', qpHex[c>>4], qpHex[c&0xf]}, moreOnLine)
			}
			continue
		case c == '\r':
			if istext {
				out = append(out, c)
				lineLen = 0
			} else {
				emitToken([]byte{'=', qpHex[c>>4], qpHex[c&0xf]}, moreOnLine)
			}
			continue
		}
		if header {
			if c == ' ' {
				emitToken([]byte{'_'}, moreOnLine)
				continue
			}
			if c == '_' {
				emitToken([]byte{'=', '5', 'F'}, moreOnLine)
				continue
			}
		} else if c == ' ' && !quotetabs && !atEndOfLine {
			emitToken([]byte{' '}, moreOnLine)
			continue
		} else if c == '\t' && !quotetabs && !atEndOfLine {
			emitToken([]byte{'\t'}, moreOnLine)
			continue
		}
		if c == '\t' || c == ' ' {
			if !quotetabs && atEndOfLine {
				emitToken([]byte{'=', qpHex[c>>4], qpHex[c&0xf]}, moreOnLine)
			} else if quotetabs {
				emitToken([]byte{'=', qpHex[c>>4], qpHex[c&0xf]}, moreOnLine)
			} else {
				emitToken([]byte{c}, moreOnLine)
			}
			continue
		}
		if c == '=' || c < 33 || c > 126 || (c == '.' && atEndOfLine) {
			emitToken([]byte{'=', qpHex[c>>4], qpHex[c&0xf]}, moreOnLine)
			continue
		}
		emitToken([]byte{c}, moreOnLine)
	}
	return out
}

// a2bQp decodes quoted-printable data.
func a2bQp(data []byte, header bool) []byte {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); {
		c := data[i]
		if header && c == '_' {
			out = append(out, ' ')
			i++
			continue
		}
		if c != '=' {
			out = append(out, c)
			i++
			continue
		}
		if i+1 >= len(data) {
			// A trailing '=' is dropped.
			break
		}
		n1 := data[i+1]
		if n1 == '\n' {
			i += 2
			continue
		}
		if n1 == '\r' {
			if i+2 < len(data) && data[i+2] == '\n' {
				i += 3
				continue
			}
			// A lone CR after '=' ends the input, matching CPython.
			break
		}
		if i+2 < len(data) && isQpHexDigit(n1) && isQpHexDigit(data[i+2]) {
			out = append(out, qpHexVal(n1)<<4|qpHexVal(data[i+2]))
			i += 3
			continue
		}
		out = append(out, '=')
		i++
	}
	return out
}

// a2bQpMethod implements binascii.a2b_qp.
func a2bQpMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("a2b_qp", args, kwargs, 2,
		[]string{"header"}, []pytypes.Object{pytypes.False})
	if err != nil {
		return nil, err
	}
	var dataObj, headerObj pytypes.Object
	if len(pos) > 0 {
		dataObj = pos[0]
	}
	if len(pos) > 1 {
		headerObj = pos[1]
	}
	if headerObj == nil {
		headerObj = kw[0]
	}
	if dataObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a2b_qp() takes at least 1 positional argument (0 given)")
	}
	data, err := bytesArg(dataObj, false)
	if err != nil {
		return nil, err
	}
	header, err := boolArg(headerObj)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(a2bQp(data, header)), nil
}

// b2aQpMethod implements binascii.b2a_qp.
func b2aQpMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	pos, kw, err := parseArgs("b2a_qp", args, kwargs, 4,
		[]string{"quotetabs", "istext", "header"},
		[]pytypes.Object{pytypes.False, pytypes.True, pytypes.False})
	if err != nil {
		return nil, err
	}
	if len(pos) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"b2a_qp() takes at least 1 positional argument (0 given)")
	}
	data, err := bytesArg(pos[0], false)
	if err != nil {
		return nil, err
	}
	opts := make([]pytypes.Object, 3)
	for i := range opts {
		opts[i] = kw[i]
	}
	for i := 1; i < len(pos) && i-1 < len(opts); i++ {
		opts[i-1] = pos[i]
	}
	quotetabs, err := boolArg(opts[0])
	if err != nil {
		return nil, err
	}
	istext, err := boolArg(opts[1])
	if err != nil {
		return nil, err
	}
	header, err := boolArg(opts[2])
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(b2aQp(data, quotetabs, istext, header)), nil
}
