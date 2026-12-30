// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the UTF-7 codec.

package codecs

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

func TestUTF7(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"abc", "abc"},
		{"+", "+-"},
		{"é", "+AOk-"},
		{"😀", "+2D3eAA-"},
		{"a+b", "a+-b"},
		{"é-", "+AOk--"},
		{"é+", "+AOkAKw-"},
		{"éa", "+AOk-a"},
		{"\x00\x7f", "+AAAAfw-"},
	} {
		got, err := utf7Encode(nil, pytypes.String(c.in), "strict")
		if err != nil || string(got) != c.want {
			t.Errorf("utf7Encode(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, c := range []struct {
		in     []byte
		errors string
		final  bool
		want   string
		n      int
	}{
		{[]byte("+AOgA6Q-"), "strict", false, "èé", 8},
		{[]byte("+AGE-"), "strict", false, "a", 5},
		{[]byte("+-"), "strict", false, "+", 2},
		{[]byte("+--"), "strict", false, "+-", 3},
		{[]byte("abc+A"), "strict", false, "abc", 3},
		{[]byte("abc+"), "strict", false, "abc", 3},
		{[]byte("a\xffb"), "ignore", false, "ab", 3},
		{[]byte("+AGIA-"), "replace", false, "\ufffd", 6},
		{[]byte("+AGF-"), "backslashreplace", false, "\\x2b\\x41\\x47\\x46\\x2d", 5},
		{[]byte("+2D3c-"), "bogus", false, "", 0},
	} {
		got, n, err := utf7DecodeData(nil, c.in, c.errors, c.final)
		if c.errors == "bogus" {
			if err == nil {
				t.Errorf("utf7DecodeData(%q, bogus) succeeded", c.in)
			}
			continue
		}
		if err != nil || got != c.want || n != c.n {
			t.Errorf("utf7DecodeData(%q, %q, %v) = %q, %d, %v; want %q, %d",
				c.in, c.errors, c.final, got, n, err, c.want, c.n)
		}
	}
	if _, _, err := utf7DecodeData(nil, []byte("abc+"), "strict", true); err == nil {
		t.Error("utf7DecodeData unterminated succeeded")
	}
	if got, n, err := utf7DecodeData(nil, []byte("+3AA-"), "strict", false); err != nil || got != "\ufffd" || n != 5 {
		t.Errorf("utf7DecodeData lone surrogate = %q, %d, %v", got, n, err)
	}
	if _, err := utf7Encode(nil, "abc", "bogus"); err != nil {
		t.Errorf("utf7Encode clean bogus: %v", err)
	}
}
