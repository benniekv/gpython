// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _struct format parser and size computation (Modules/_struct.c).

package pystruct

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// byteOrder is the byte order of a parsed format: one of the format prefix
// characters '<', '>', '!', '=' or '@' (the default native mode).
type byteOrder byte

// structField is one element of a parsed format.
type structField struct {
	code   byte
	count  int
	offset int
}

// parsedFormat is a parsed format string with its byte order, fields and
// total size in bytes.
type parsedFormat struct {
	order  byteOrder
	fields []structField
	size   int
}

// native is whether the order is the native '@' mode with C alignment.
func (p *parsedFormat) native() bool { return p.order == '@' }

// little is whether values are stored least significant byte first.
func (p *parsedFormat) little() bool {
	return p.order == '<' || (p.order == '@' && nativeLittleEndian)
}

// nativeLittleEndian is true on the little-endian targets gpython runs on.
// The struct module's native mode matches the host C ABI; linux/amd64 and
// linux/386 are both little-endian, and the tests are written for them.
const nativeLittleEndian = true

// sizeAlign returns the byte size and native alignment of a format code.
// ok is false for an unknown format character.
func sizeAlign(code byte, native bool) (size, align int, ok bool) {
	switch code {
	case 'x', 'c', 'b', 'B', '?', 's', 'p':
		return 1, 1, true
	case 'h', 'H', 'e':
		return 2, 2, true
	case 'i', 'I', 'f':
		return 4, 4, true
	case 'l':
		if native {
			return 8, 8, true
		}
		return 4, 1, true
	case 'L':
		if native {
			return 8, 8, true
		}
		return 4, 1, true
	case 'q', 'Q':
		return 8, 8, true
	case 'd':
		return 8, 8, true
	case 'n', 'N', 'P':
		if native {
			return 8, 8, true
		}
		return 0, 0, false
	}
	return 0, 0, false
}

// parseFormat parses a struct format string, reproducing CPython 3.15's
// parser and its error messages.
func parseFormat(format string) (*parsedFormat, error) {
	p := &parsedFormat{order: '@'}
	i := 0
	if len(format) > 0 && (format[0] == '@' || format[0] == '=' || format[0] == '<' || format[0] == '>' || format[0] == '!') {
		p.order = byteOrder(format[0])
		i++
	}
	for i < len(format) {
		// Parse an optional repeat count.
		count := 0
		hadCount := false
		for i < len(format) && format[i] >= '0' && format[i] <= '9' {
			hadCount = true
			count = count*10 + int(format[i]-'0')
			i++
		}
		if i >= len(format) {
			if hadCount {
				return nil, pytypes.ExceptionNewf(structError,
					"repeat count given without format specifier")
			}
			break
		}
		code := format[i]
		if code == '@' || code == '=' || code == '<' || code == '>' || code == '!' {
			return nil, pytypes.ExceptionNewf(structError, "bad char in struct format")
		}
		if !hadCount {
			count = 1
		}
		i++
		unitSize, unitAlign, ok := sizeAlign(code, p.native())
		if !ok {
			return nil, pytypes.ExceptionNewf(structError, "bad char in struct format")
		}
		switch code {
		case 's', 'p', 'x':
			// Repeat count is the byte length of this single field.
			if p.native() {
				p.align(unitAlign)
			}
			p.fields = append(p.fields, structField{code: code, count: count, offset: p.size})
			p.size += count * unitSize
		default:
			for n := 0; n < count; n++ {
				if p.native() {
					p.align(unitAlign)
				}
				p.fields = append(p.fields, structField{code: code, count: 1, offset: p.size})
				p.size += unitSize
			}
		}
	}
	return p, nil
}

// align advances the current size to a multiple of alignment in native mode.
func (p *parsedFormat) align(alignment int) {
	if alignment <= 1 {
		return
	}
	if rem := p.size % alignment; rem != 0 {
		p.size += alignment - rem
	}
}

// formatSize parses format and returns its size in bytes.
func formatSize(format string) (int, error) {
	p, err := parseFormat(format)
	if err != nil {
		return 0, err
	}
	return p.size, nil
}
