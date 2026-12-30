// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The UTF-7 stateless codec.

package codecs

import (
	"encoding/base64"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// utf7Direct marks the ASCII characters UTF-7 encodes directly. It is the
// measured direct set of CPython 3.15.2: tab, newline, carriage return, space
// through '~' except '+', '\\' and '~' (those are shifted).
var utf7Direct = func() [128]bool {
	var t [128]bool
	for _, r := range "\t\n\r !\"#$%&'()*,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_`abcdefghijklmnopqrstuvwxyz{|}" {
		t[r] = true
	}
	return t
}()

// base64Value returns the UTF-7 base64 digit value of c.
func base64Value(c byte) (uint32, bool) {
	switch {
	case c >= 'A' && c <= 'Z':
		return uint32(c - 'A'), true
	case c >= 'a' && c <= 'z':
		return uint32(c-'a') + 26, true
	case c >= '0' && c <= '9':
		return uint32(c-'0') + 52, true
	case c == '+':
		return 62, true
	case c == '/':
		return 63, true
	}
	return 0, false
}

// utf7Encode encodes s to UTF-7.
func utf7Encode(ctx pytypes.Context, s pytypes.String, errors string) ([]byte, error) {
	runes := []rune(string(s))
	var out []byte
	for i := 0; i < len(runes); {
		r := runes[i]
		if r == '+' {
			out = append(out, '+', '-')
			i++
			continue
		}
		if r < 128 && utf7Direct[r] {
			out = append(out, byte(r))
			i++
			continue
		}
		if r >= 0xD800 && r <= 0xDFFF {
			j := i + 1
			for j < len(runes) && runes[j] >= 0xD800 && runes[j] <= 0xDFFF {
				j++
			}
			switch errors {
			case "strict":
				return nil, pytypes.NewUnicodeEncodeError("utf7", s, i, j, "surrogates not allowed")
			case "replace":
				out = append(out, '?')
				i = j
				continue
			case "ignore":
				i = j
				continue
			}
			repl, pos, err := applyEncodeError(ctx, "utf7", s, runes, i, j, "surrogates not allowed", errors,
				func(text string) []byte {
					b, _ := utf7Encode(ctx, pytypes.String(text), "strict")
					return b
				})
			if err != nil {
				return nil, err
			}
			out = append(out, repl...)
			i = pos
			continue
		}
		j := i
		var units []uint16
		for j < len(runes) {
			rj := runes[j]
			if rj < 128 && utf7Direct[rj] {
				break
			}
			if rj >= 0xD800 && rj <= 0xDFFF {
				break
			}
			units = append(units, utf16.Encode([]rune{rj})...)
			j++
		}
		if j == i {
			// A surrogate was handled above; unreachable but guard the loop.
			j = i + 1
		}
		raw := make([]byte, 0, len(units)*2)
		for _, u := range units {
			raw = append(raw, byte(u>>8), byte(u))
		}
		out = append(out, '+')
		out = append(out, strings.TrimRight(base64.StdEncoding.EncodeToString(raw), "=")...)
		out = append(out, '-')
		i = j
	}
	return out, nil
}

// utf7DecodeData decodes UTF-7 bytes. It returns the text and bytes consumed;
// with final false an incomplete shift sequence at the end stays unconsumed.
func utf7DecodeData(ctx pytypes.Context, input []byte, errors string, final bool) (string, int, error) {
	var out strings.Builder
	i := 0
	for i < len(input) {
		b := input[i]
		if b != '+' {
			if b < 0x80 {
				out.WriteByte(b)
				i++
				continue
			}
			repl, pos, err := applyDecodeError(ctx, "utf7", input, i, i+1, "invalid character in sequence", errors)
			if err != nil {
				return "", 0, err
			}
			out.WriteString(repl)
			i = pos
			continue
		}
		if i+1 >= len(input) {
			if !final {
				return out.String(), i, nil
			}
			return "", 0, pytypes.NewUnicodeDecodeError("utf7", pytypes.Bytes(input), i, len(input), "unterminated shift sequence")
		}
		if input[i+1] == '-' {
			out.WriteByte('+')
			i += 2
			continue
		}
		j := i + 1
		var bits uint32
		nbits := 0
		var units []uint16
		terminated := false
		for j < len(input) {
			c := input[j]
			if c == '-' {
				terminated = true
				j++
				break
			}
			v, ok := base64Value(c)
			if !ok {
				break
			}
			bits = (bits << 6) | v
			nbits += 6
			for nbits >= 16 {
				nbits -= 16
				units = append(units, uint16((bits>>uint(nbits))&0xFFFF))
			}
			j++
		}
		if !terminated && j >= len(input) {
			if !final {
				return out.String(), i, nil
			}
			return "", 0, pytypes.NewUnicodeDecodeError("utf7", pytypes.Bytes(input), i, len(input), "unterminated shift sequence")
		}
		var reason string
		if nbits >= 8 {
			reason = "partial character in shift sequence"
		} else if nbits > 0 && bits&((1<<uint(nbits))-1) != 0 {
			reason = "non-zero padding bits in shift sequence"
		}
		if reason != "" {
			repl, pos, err := applyDecodeError(ctx, "utf7", input, i, j, reason, errors)
			if err != nil {
				return "", 0, err
			}
			out.WriteString(repl)
			i = pos
			continue
		}
		for k := 0; k < len(units); k++ {
			u := units[k]
			if u >= 0xD800 && u <= 0xDBFF && k+1 < len(units) {
				u2 := units[k+1]
				if u2 >= 0xDC00 && u2 <= 0xDFFF {
					out.WriteRune(utf16.DecodeRune(rune(u), rune(u2)))
					k++
					continue
				}
			}
			if u >= 0xD800 && u <= 0xDFFF {
				// gpython's str cannot carry a lone surrogate; use U+FFFD.
				out.WriteRune(utf8.RuneError)
				continue
			}
			out.WriteRune(rune(u))
		}
		i = j
	}
	return out.String(), i, nil
}

// utf7EncodeMethod implements _codecs.utf_7_encode(str, errors='strict').
func utf7EncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("utf_7_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_7_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	b, err := utf7Encode(ctx, pytypes.String(s), errors)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// utf7DecodeMethod implements _codecs.utf_7_decode(data, errors='strict',
// final=False).
func utf7DecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("utf_7_decode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	final, err := optionalBoolArg(args, kwargs, 2, "final")
	if err != nil {
		return nil, err
	}
	out, consumed, err := utf7DecodeData(ctx, []byte(b), errors, final)
	if err != nil {
		return nil, err
	}
	return strResult(out, consumed), nil
}
