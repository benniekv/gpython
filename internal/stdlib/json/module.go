// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _json module table and the JSON string encoders.

package json

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// jsonModule is the _json ModuleImpl registered at package init.
var jsonModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_json"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "make_encoder", Value: encoderType},
		pytypes.DictItem{Key: "make_scanner", Value: scannerType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("encode_basestring", encodeBasestringMethod, 0,
			"Return a JSON representation of a Python string"),
		pytypes.MustNewMethod("encode_basestring_ascii", encodeBasestringAsciiMethod, 0,
			"Return an ASCII-only JSON representation of a Python string"),
		pytypes.MustNewMethod("scanstring", scanstringMethod, 0, "Scan the string s for a JSON string."),
	},
}

// init sets up the _json types and registers the module.
func init() {
	encoderType.New = encoderNew
	scannerType.New = scannerNew
	setupEncoderType()
	setupScannerType()
	for _, t := range []*pytypes.Type{encoderType, scannerType} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	pytypes.RegisterModule(jsonModule)
}

// encodeBasestring encodes a Go string as a JSON string, escaping the quote,
// backslash and control characters but leaving non-ASCII runes unchanged.
func encodeBasestring(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				const hex = "0123456789abcdef"
				b.WriteString(`\u00`)
				b.WriteByte(hex[r>>4])
				b.WriteByte(hex[r&0xf])
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// encodeBasestringASCII encodes a Go string as an ASCII-only JSON string,
// escaping every non-ASCII rune with \uXXXX escapes (or a surrogate pair).
func encodeBasestringASCII(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			switch {
			case r < 0x20:
				writeUnicodeEscape(&b, uint16(r))
			case r < 0x7f:
				b.WriteRune(r)
			case r <= 0xffff:
				writeUnicodeEscape(&b, uint16(r))
			default:
				r1, r2 := utf16.EncodeRune(r)
				writeUnicodeEscape(&b, uint16(r1))
				writeUnicodeEscape(&b, uint16(r2))
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// writeUnicodeEscape writes a lowercase \uXXXX escape.
func writeUnicodeEscape(b *strings.Builder, v uint16) {
	const hex = "0123456789abcdef"
	b.WriteString(`\u`)
	b.WriteByte(hex[(v>>12)&0xf])
	b.WriteByte(hex[(v>>8)&0xf])
	b.WriteByte(hex[(v>>4)&0xf])
	b.WriteByte(hex[v&0xf])
}

// stringMethodArg returns the single str argument of an encoder method.
func stringMethodArg(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (string, error) {
	if kwargs.Len() != 0 {
		return "", pytypes.ExceptionNewf(pytypes.TypeError,
			"_json.%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return "", pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly 1 positional argument (%d given)", name, len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return "", pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() argument must be str, not %s", name, args[0].Type().Name)
	}
	return string(s), nil
}

// encodeBasestringMethod implements _json.encode_basestring.
func encodeBasestringMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s, err := stringMethodArg("encode_basestring", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.String(encodeBasestring(s)), nil
}

// encodeBasestringAsciiMethod implements _json.encode_basestring_ascii.
func encodeBasestringAsciiMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s, err := stringMethodArg("encode_basestring_ascii", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.String(encodeBasestringASCII(s)), nil
}

// runesToString converts a rune slice to a Go string, keeping valid UTF-8.
func runesToString(runes []rune) string {
	var b strings.Builder
	b.Grow(len(runes))
	for _, r := range runes {
		if r > utf8.MaxRune {
			r = utf8.RuneError
		}
		b.WriteRune(r)
	}
	return b.String()
}
