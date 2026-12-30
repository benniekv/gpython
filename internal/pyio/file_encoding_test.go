// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pyio

import (
	"bytes"
	"github.com/go-python/gpython/internal/pytypes"
	"testing"
)

// TestEncodeTextHandlers checks encodeText for UTF-8, ASCII and latin-1 with
// every error handler gpython implements plus the error texts CPython 3.15
// reports for unknown encodings, unknown handlers and unencodable characters.
func TestEncodeTextHandlers(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		encoding string
		errors   string
		want     []byte
		wantErr  string
	}{
		{"utf8", "caf\u00e9 \u20ac", "utf-8", "strict", []byte("caf\u00e9 \u20ac"), ""},
		{"utf8-unknown-handler-clean", "abc", "utf-8", "bogus", []byte("abc"), ""},
		{"ascii", "abc", "ascii", "strict", []byte("abc"), ""},
		{"ascii-strict", "caf\u00e9 \u20ac", "ascii", "strict", nil, "'ascii' codec can't encode character '\\xe9' in position 3: ordinal not in range(128)"},
		{"ascii-strict-run", "\u20ac\u20ac", "ascii", "strict", nil, "'ascii' codec can't encode characters in position 0-1: ordinal not in range(128)"},
		{"ascii-replace", "caf\u00e9 \u20ac", "ascii", "replace", []byte("caf? ?"), ""},
		{"ascii-ignore", "caf\u00e9 \u20ac", "ascii", "ignore", []byte("caf "), ""},
		{"ascii-backslash", "caf\u00e9 \u20ac", "ascii", "backslashreplace", []byte(`caf\xe9 \u20ac`), ""},
		{"ascii-xmlcharref", "caf\u00e9 \u20ac", "ascii", "xmlcharrefreplace", []byte("caf&#233; &#8364;"), ""},
		{"latin1", "caf\u00e9", "iso-8859-1", "strict", []byte{'c', 'a', 'f', 0xe9}, ""},
		{"latin1-strict", "\u20ac", "latin-1", "strict", nil, "'latin-1' codec can't encode character '\\u20ac' in position 0: ordinal not in range(256)"},
		{"latin1-replace", "a\u20ac", "latin-1", "replace", []byte("a?"), ""},
		{"ansi-alias-strict", "\u00e9", "ANSI_X3.4-1968", "strict", nil, "'ascii' codec can't encode character '\\xe9' in position 0: ordinal not in range(128)"},
		{"unknown-encoding", "abc", "nope", "strict", nil, "unknown encoding: nope"},
		{"unknown-handler-lazy", "abc", "ascii", "bogus", []byte("abc"), ""},
		{"unknown-handler-on-error", "caf\u00e9", "ascii", "bogus", nil, "unknown error handler name 'bogus'"},
		{"surrogateescape-unsupported", "caf\u00e9", "ascii", "surrogateescape", nil, "unknown error handler name 'surrogateescape'"},
		{"namereplace-unsupported", "caf\u00e9", "ascii", "namereplace", nil, "unknown error handler name 'namereplace'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := encodeText(pytypes.String(tc.input), tc.encoding, tc.errors)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("encodeText(%q, %q, %q) = %q, nil; want error %q", tc.input, tc.encoding, tc.errors, got, tc.wantErr)
				}
				if msg := exceptionText(t, err); msg != tc.wantErr {
					t.Errorf("encodeText error = %q, want %q", msg, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("encodeText(%q, %q, %q) failed: %v", tc.input, tc.encoding, tc.errors, err)
			}
			// Latin-1 and ASCII output is compared as raw bytes so the "latin1"
			// case (which is not valid UTF-8) round-trips exactly.
			if !bytes.Equal(got, tc.want) {
				t.Errorf("encodeText(%q, %q, %q) = %v, want %v", tc.input, tc.encoding, tc.errors, got, tc.want)
			}
		})
	}
}

// TestDecodeTextHandlers checks decodeText for valid input, the measured
// error reasons, every implemented handler and the Lua/Go deviation handlers.
func TestDecodeTextHandlers(t *testing.T) {
	type decodeCase struct {
		name     string
		input    []byte
		encoding string
		errors   string
		want     string
		wantErr  string
		errType  *pytypes.Type
	}
	cases := []decodeCase{
		{name: "utf8", input: []byte("caf\u00e9"), encoding: "utf-8", errors: "strict", want: "caf\u00e9"},
		{name: "utf8-unknown-handler-clean", input: []byte("abc"), encoding: "utf-8", errors: "bogus", want: "abc"},
		{name: "ascii", input: []byte("abc"), encoding: "ascii", errors: "strict", want: "abc"},
		{name: "ascii-strict", input: []byte("caf\xe9"), encoding: "ascii", errors: "strict", wantErr: "'ascii' codec can't decode byte 0xe9 in position 3: ordinal not in range(128)"},
		{name: "ascii-replace", input: []byte("caf\xe9"), encoding: "ascii", errors: "replace", want: "caf\ufffd"},
		{name: "ascii-ignore", input: []byte("caf\xe9"), encoding: "ascii", errors: "ignore", want: "caf"},
		{name: "ascii-backslash", input: []byte("caf\xe9"), encoding: "ascii", errors: "backslashreplace", want: `caf\xe9`},
		{name: "ascii-xmlcharref", input: []byte("caf\xe9"), encoding: "ascii", errors: "xmlcharrefreplace", wantErr: "don't know how to handle UnicodeDecodeError in error callback", errType: pytypes.TypeError},
		{name: "ascii-namereplace", input: []byte("caf\xe9"), encoding: "ascii", errors: "namereplace", wantErr: "don't know how to handle UnicodeDecodeError in error callback", errType: pytypes.TypeError},
		{name: "ascii-bogus", input: []byte("caf\xe9"), encoding: "ascii", errors: "bogus", wantErr: "unknown error handler name 'bogus'"},
		{name: "latin1", input: []byte("caf\xe9"), encoding: "latin-1", errors: "strict", want: "caf\u00e9"},
		{name: "unknown-encoding", input: []byte("abc"), encoding: "nope", errors: "strict", wantErr: "unknown encoding: nope"},
		{name: "utf8-invalid-start", input: []byte{0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0x80 in position 0: invalid start byte"},
		{name: "utf8-invalid-start-f5", input: []byte{0xf5}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xf5 in position 0: invalid start byte"},
		{name: "utf8-invalid-continuation", input: []byte{0xc3, 'x'}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xc3 in position 0: invalid continuation byte"},
		{name: "utf8-unexpected-end", input: []byte("caf\xe9"), encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xe9 in position 3: unexpected end of data"},
		{name: "utf8-multibyte-span", input: []byte{0xf0, 0x90, 0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode bytes in position 0-2: unexpected end of data"},
		{name: "utf8-e0-overlong", input: []byte{0xe0, 0x80, 0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xe0 in position 0: invalid continuation byte"},
		{name: "utf8-ed-surrogate", input: []byte{0xed, 0xa0, 0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xed in position 0: invalid continuation byte"},
		{name: "utf8-f0-overlong", input: []byte{0xf0, 0x80, 0x80, 0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xf0 in position 0: invalid continuation byte"},
		{name: "utf8-f4-overlong", input: []byte{0xf4, 0x90, 0x80, 0x80}, encoding: "utf-8", errors: "strict", wantErr: "'utf-8' codec can't decode byte 0xf4 in position 0: invalid continuation byte"},
		{name: "utf8-replace", input: []byte("caf\xe9"), encoding: "utf-8", errors: "replace", want: "caf\ufffd"},
		{name: "utf8-ignore", input: []byte("caf\xe9"), encoding: "utf-8", errors: "ignore", want: "caf"},
		{name: "utf8-backslash", input: []byte("caf\xe9"), encoding: "utf-8", errors: "backslashreplace", want: `caf\xe9`},
		{name: "utf8-surrogateescape-unsupported", input: []byte("caf\xe9"), encoding: "utf-8", errors: "surrogateescape", wantErr: "unknown error handler name 'surrogateescape'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeText(tc.input, tc.encoding, tc.errors)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("decodeText(%q, %q, %q) = %q, nil; want error %q", tc.input, tc.encoding, tc.errors, got, tc.wantErr)
				}
				if tc.errType != nil {
					if !pytypes.IsException(tc.errType, err) {
						t.Errorf("decodeText error type = %v, want %s", err, tc.errType.Name)
					}
				}
				if msg := exceptionText(t, err); msg != tc.wantErr {
					t.Errorf("decodeText error = %q, want %q", msg, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("decodeText(%q, %q, %q) failed: %v", tc.input, tc.encoding, tc.errors, err)
			}
			if string(got) != tc.want {
				t.Errorf("decodeText(%q, %q, %q) = %q, want %q", tc.input, tc.encoding, tc.errors, got, tc.want)
			}
		})
	}
}

// TestEncodeTextLatin1Bytes checks latin-1 encodes a code point through 0xff
// as one byte rather than the UTF-8 sequence of the Go string.
func TestEncodeTextLatin1Bytes(t *testing.T) {
	got, err := encodeText(pytypes.String("caf\u00e9"), "latin-1", "strict")
	if err != nil {
		t.Fatalf("encodeText failed: %v", err)
	}
	if !bytes.Equal(got, []byte{'c', 'a', 'f', 0xe9}) {
		t.Errorf("encodeText(latin-1) = %v, want %v", got, []byte{'c', 'a', 'f', 0xe9})
	}
}

// exceptionText returns str() of a Python exception carried as a Go error.
func exceptionText(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *pytypes.Exception", err, err)
	}
	obj, strErr := pytypes.Str(exc)
	if strErr != nil {
		t.Fatalf("Str(exception) failed: %v", strErr)
	}
	s, ok := obj.(pytypes.String)
	if !ok {
		t.Fatalf("str(exception) is %T, want String", obj)
	}
	return string(s)
}
