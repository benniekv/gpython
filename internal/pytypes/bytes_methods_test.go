// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"testing"
)

// TestBytesMethodSurface checks that BytesType exposes every public method
// CPython 3.15 has on bytes: the 42 names from dir(bytes), so dir(bytes)
// minus gpython's bytes methods is empty. The list is a hard-coded oracle
// from CPython 3.15.3 because gpython has no dir() builtin yet.
func TestBytesMethodSurface(t *testing.T) {
	want := []string{
		"capitalize", "center", "count", "decode", "endswith", "expandtabs",
		"find", "fromhex", "hex", "index", "isalnum", "isalpha", "isascii",
		"isdigit", "islower", "isspace", "istitle", "isupper", "join",
		"ljust", "lower", "lstrip", "maketrans", "partition", "removeprefix",
		"removesuffix", "replace", "rfind", "rindex", "rjust", "rpartition",
		"rsplit", "rstrip", "split", "splitlines", "startswith", "strip",
		"swapcase", "title", "translate", "upper", "zfill",
	}
	if len(want) != 42 {
		t.Fatalf("oracle list has %d names, want 42", len(want))
	}
	for _, name := range want {
		if _, ok := BytesType.Dict.Get(name); !ok {
			t.Errorf("bytes.%s is missing from BytesType.Dict", name)
		}
	}
}

// TestBytesDecode checks the UTF-8, ASCII and latin-1 decode paths, the
// replace and ignore handlers, and the phase 53 codec-registry deviations
// recorded on Bytes.Decode.
func TestBytesDecode(t *testing.T) {
	cases := []struct {
		name string
		in   Bytes
		args Tuple
		want string
	}{
		{name: "default-utf8", in: Bytes("abc"), want: "abc"},
		{name: "utf8-nonascii", in: Bytes("h\xc3\xa9"), want: "hé"},
		{name: "utf8-alias", in: Bytes("h\xc3\xa9"), args: Tuple{String("UTF-8")}, want: "hé"},
		{name: "utf8-underscore-alias", in: Bytes("abc"), args: Tuple{String("utf_8")}, want: "abc"},
		{name: "ascii", in: Bytes("abc"), args: Tuple{String("ascii")}, want: "abc"},
		{name: "ascii-alias", in: Bytes("abc"), args: Tuple{String("US-ASCII")}, want: "abc"},
		{name: "latin1", in: Bytes("h\xe9"), args: Tuple{String("latin-1")}, want: "hé"},
		{name: "iso8859", in: Bytes("h\xe9"), args: Tuple{String("iso-8859-1")}, want: "hé"},
		{name: "latin1-alias", in: Bytes("h\xe9"), args: Tuple{String("latin1")}, want: "hé"},
		{name: "latin1-all-bytes", in: Bytes("\xff"), args: Tuple{String("latin-1")}, want: "ÿ"},
		{name: "ascii-replace", in: Bytes("h\xff"), args: Tuple{String("ascii"), String("replace")}, want: "h\uFFFD"},
		{name: "ascii-ignore", in: Bytes("h\xff"), args: Tuple{String("ascii"), String("ignore")}, want: "h"},
		{name: "utf8-replace", in: Bytes("a\xffb"), args: Tuple{String("utf-8"), String("replace")}, want: "a\uFFFDb"},
		{name: "utf8-replace-subpart", in: Bytes("\xc3\x28"), args: Tuple{String("utf-8"), String("replace")}, want: "\uFFFD("},
		{name: "utf8-ignore", in: Bytes("a\xffb"), args: Tuple{String("utf-8"), String("ignore")}, want: "ab"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Decode(tc.args, StringDict{})
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}
			if string(got.(String)) != tc.want {
				t.Errorf("Decode(%v) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}

	// The error handler is resolved lazily on the first invalid byte, like
	// CPython; an unknown handler is ignored for input that decodes cleanly.
	if got, err := Bytes("abc").Decode(Tuple{String("utf-8"), String("bogus")}, StringDict{}); err != nil {
		t.Fatalf("Decode with unused bogus handler failed: %v", err)
	} else if string(got.(String)) != "abc" {
		t.Errorf("Decode with unused bogus handler = %q, want %q", got, "abc")
	}
	_, err := Bytes("\xff").Decode(Tuple{String("utf-8"), String("bogus")}, StringDict{})
	assertStringMethodError(t, err, LookupError, "unknown error handler name 'bogus'")

	// Keyword arguments encoding and errors work as in CPython.
	kw := NewStringDictFromItems(
		DictItem{Key: "encoding", Value: String("ascii")},
		DictItem{Key: "errors", Value: String("ignore")},
	)
	if got, err := Bytes("a\xff").Decode(Tuple{}, kw); err != nil {
		t.Fatalf("Decode with keywords failed: %v", err)
	} else if string(got.(String)) != "a" {
		t.Errorf("Decode with keywords = %q, want %q", got, "a")
	}
}

// TestBytesMethodErrors checks the TypeError, ValueError, LookupError and
// UnicodeDecodeError classes and exact messages of the phase 6 bytes methods
// against CPython 3.15.3's wording.
func TestBytesMethodErrors(t *testing.T) {
	kwCenter := func() StringDict {
		return NewStringDictFromItems(DictItem{Key: "fillchar", Value: Bytes("*")})
	}
	cases := []struct {
		name string
		run  func() (Object, error)
		typ  *Type
		msg  string
	}{
		// Fill character validation for center/ljust/rjust.
		{
			name: "center-fill-two-bytes",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), Bytes("ab")}, StringDict{}) },
			typ:  TypeError,
			msg:  "center(): argument 2 must be a byte string of length 1, not a bytes object of length 2",
		},
		{
			name: "center-fill-empty-bytes",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), Bytes("")}, StringDict{}) },
			typ:  TypeError,
			msg:  "center(): argument 2 must be a byte string of length 1, not a bytes object of length 0",
		},
		{
			name: "center-fill-str",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "center() argument 2 must be a byte string of length 1, not str",
		},
		{
			name: "center-fill-int",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), Int(1)}, StringDict{}) },
			typ:  TypeError,
			msg:  "center() argument 2 must be a byte string of length 1, not int",
		},
		{
			name: "center-fill-none",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), None}, StringDict{}) },
			typ:  TypeError,
			msg:  "center() argument 2 must be a byte string of length 1, not None",
		},
		{
			name: "ljust-fill-two-bytes",
			run:  func() (Object, error) { return Bytes("a").Ljust(Tuple{Int(3), Bytes("ab")}, StringDict{}) },
			typ:  TypeError,
			msg:  "ljust(): argument 2 must be a byte string of length 1, not a bytes object of length 2",
		},
		{
			name: "rjust-fill-str",
			run:  func() (Object, error) { return Bytes("a").Rjust(Tuple{Int(3), String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "rjust() argument 2 must be a byte string of length 1, not str",
		},
		{
			name: "center-width-str",
			run:  func() (Object, error) { return Bytes("abc").Center(Tuple{String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "'str' object cannot be interpreted as an integer",
		},
		// Keyword rejection and argument counts.
		{
			name: "center-keyword-rejected",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3)}, kwCenter()) },
			typ:  TypeError,
			msg:  "bytes.center() takes no keyword arguments",
		},
		{
			name: "ljust-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "width", Value: Int(3)})
				return Bytes("a").Ljust(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "bytes.ljust() takes no keyword arguments",
		},
		{
			name: "rjust-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "width", Value: Int(3)})
				return Bytes("a").Rjust(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "bytes.rjust() takes no keyword arguments",
		},
		{
			name: "strip-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "chars", Value: Bytes("a")})
				return Bytes("a").Strip(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "bytes.strip() takes no keyword arguments",
		},
		{
			name: "startswith-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "prefix", Value: Bytes("a")})
				return Bytes("abc").Startswith(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "bytes.startswith() takes no keyword arguments",
		},
		{
			name: "capitalize-bad-count",
			run: func() (Object, error) {
				m, _ := BytesType.Dict.Get("capitalize")
				return m.(*Method).CallWithKeywords(Bytes("a"), Tuple{Bytes("b")}, StringDict{})
			},
			typ: TypeError,
			msg: "bytes.capitalize() takes no arguments (1 given)",
		},
		{
			name: "center-too-many-args",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{Int(3), Bytes("*"), Bytes("*")}, StringDict{}) },
			typ:  TypeError,
			msg:  "center expected at most 2 arguments, got 3",
		},
		{
			name: "center-no-args",
			run:  func() (Object, error) { return Bytes("a").Center(Tuple{}, StringDict{}) },
			typ:  TypeError,
			msg:  "center expected at least 1 argument, got 0",
		},
		{
			name: "strip-too-many-args",
			run:  func() (Object, error) { return Bytes("a").Strip(Tuple{Bytes("a"), Bytes("b")}, StringDict{}) },
			typ:  TypeError,
			msg:  "strip expected at most 1 argument, got 2",
		},
		{
			name: "zfill-no-args",
			run:  func() (Object, error) { return Bytes("a").Zfill(Tuple{}, StringDict{}) },
			typ:  TypeError,
			msg:  "bytes.zfill() takes exactly one argument (0 given)",
		},
		{
			name: "startswith-too-many-args",
			run: func() (Object, error) {
				return Bytes("abc").Startswith(Tuple{Bytes("a"), Int(0), Int(3), Int(4)}, StringDict{})
			},
			typ: TypeError,
			msg: "startswith expected at most 3 arguments, got 4",
		},
		// Separators.
		{
			name: "partition-empty-sep",
			run:  func() (Object, error) { return Bytes("abc").Partition(Tuple{Bytes("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "rpartition-empty-sep",
			run:  func() (Object, error) { return Bytes("abc").Rpartition(Tuple{Bytes("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "split-empty-sep",
			run:  func() (Object, error) { return Bytes("abc").Split(Tuple{Bytes("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "rsplit-empty-sep",
			run:  func() (Object, error) { return Bytes("abc").Rsplit(Tuple{Bytes("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "split-sep-str",
			run:  func() (Object, error) { return Bytes("a,b").Split(Tuple{String(",")}, StringDict{}) },
			typ:  TypeError,
			msg:  "a bytes-like object is required, not 'str'",
		},
		{
			name: "strip-chars-str",
			run:  func() (Object, error) { return Bytes("abc").Strip(Tuple{String(" ")}, StringDict{}) },
			typ:  TypeError,
			msg:  "a bytes-like object is required, not 'str'",
		},
		{
			name: "removeprefix-str",
			run:  func() (Object, error) { return Bytes("abc").Removeprefix(Tuple{String("a")}, StringDict{}) },
			typ:  TypeError,
			msg:  "a bytes-like object is required, not 'str'",
		},
		// Searching.
		{
			name: "index-not-found",
			run:  func() (Object, error) { return Bytes("abc").Index(Tuple{Bytes("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "subsection not found",
		},
		{
			name: "rindex-not-found",
			run:  func() (Object, error) { return Bytes("abc").Rindex(Tuple{Bytes("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "subsection not found",
		},
		{
			name: "index-int-out-of-range",
			run:  func() (Object, error) { return Bytes("abc").Index(Tuple{Int(300)}, StringDict{}) },
			typ:  ValueError,
			msg:  "byte must be in range(0, 256)",
		},
		{
			name: "find-int-negative",
			run:  func() (Object, error) { return Bytes("abc").Find(Tuple{Int(-1)}, StringDict{}) },
			typ:  ValueError,
			msg:  "byte must be in range(0, 256)",
		},
		{
			name: "find-str-arg",
			run:  func() (Object, error) { return Bytes("abc").Find(Tuple{String("b")}, StringDict{}) },
			typ:  TypeError,
			msg:  "argument should be integer or bytes-like object, not 'str'",
		},
		{
			name: "count-str-arg",
			run:  func() (Object, error) { return Bytes("abc").Count(Tuple{String("b")}, StringDict{}) },
			typ:  TypeError,
			msg:  "argument should be integer or bytes-like object, not 'str'",
		},
		{
			name: "find-start-str",
			run:  func() (Object, error) { return Bytes("abc").Find(Tuple{Bytes("b"), String("0")}, StringDict{}) },
			typ:  TypeError,
			msg:  "slice indices must be integers or have an __index__ method",
		},
		{
			name: "find-too-many-args",
			run: func() (Object, error) {
				return Bytes("abc").Find(Tuple{Bytes("a"), Int(0), Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError,
			msg: "find expected at most 3 arguments, got 4",
		},
		// startswith / endswith.
		{
			name: "startswith-first-arg-str",
			run:  func() (Object, error) { return Bytes("abc").Startswith(Tuple{String("a")}, StringDict{}) },
			typ:  TypeError,
			msg:  "startswith first arg must be bytes or a tuple of bytes, not str",
		},
		{
			name: "endswith-first-arg-int",
			run:  func() (Object, error) { return Bytes("abc").Endswith(Tuple{Int(97)}, StringDict{}) },
			typ:  TypeError,
			msg:  "endswith first arg must be bytes or a tuple of bytes, not int",
		},
		{
			name: "startswith-tuple-str-item",
			run: func() (Object, error) {
				return Bytes("abc").Startswith(Tuple{Tuple{Bytes("x"), String("a")}}, StringDict{})
			},
			typ: TypeError,
			msg: "a bytes-like object is required, not 'str'",
		},
		{
			name: "startswith-start-str",
			run:  func() (Object, error) { return Bytes("abc").Startswith(Tuple{Bytes("a"), String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "slice indices must be integers or have an __index__ method",
		},
		// join.
		{
			name: "join-str-item",
			run: func() (Object, error) {
				return Bytes(",").Join(Tuple{NewListFromStrings([]string{"a"})}, StringDict{})
			},
			typ: TypeError,
			msg: "sequence item 0: expected a bytes-like object, str found",
		},
		{
			name: "join-int-item",
			run: func() (Object, error) {
				return Bytes(",").Join(Tuple{&List{Items: []Object{Int(1)}}}, StringDict{})
			},
			typ: TypeError,
			msg: "sequence item 0: expected a bytes-like object, int found",
		},
		{
			name: "join-no-args",
			run:  func() (Object, error) { return Bytes(",").Join(Tuple{}, StringDict{}) },
			typ:  TypeError,
			msg:  "bytes.join() takes exactly one argument (0 given)",
		},
		{
			name: "join-non-iterable",
			run:  func() (Object, error) { return Bytes(",").Join(Tuple{None}, StringDict{}) },
			typ:  TypeError,
			msg:  "can only join an iterable",
		},
		// translate / maketrans.
		{
			name: "translate-table-short",
			run:  func() (Object, error) { return Bytes("abc").Translate(Tuple{Bytes("abc")}, StringDict{}) },
			typ:  ValueError,
			msg:  "translation table must be 256 characters long",
		},
		{
			name: "translate-table-str",
			run:  func() (Object, error) { return Bytes("abc").Translate(Tuple{String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "a bytes-like object is required, not 'str'",
		},
		{
			name: "translate-delete-str",
			run: func() (Object, error) {
				table, _ := bytesMaketrans(Tuple{Bytes("ab"), Bytes("xy")}, StringDict{})
				return Bytes("abc").Translate(Tuple{table.(Bytes), String("c")}, StringDict{})
			},
			typ: TypeError,
			msg: "a bytes-like object is required, not 'str'",
		},
		{
			name: "translate-no-args",
			run:  func() (Object, error) { return Bytes("abc").Translate(Tuple{}, StringDict{}) },
			typ:  TypeError,
			msg:  "translate() takes at least 1 positional argument (0 given)",
		},
		{
			name: "translate-unexpected-kw",
			run: func() (Object, error) {
				table, _ := bytesMaketrans(Tuple{Bytes("ab"), Bytes("xy")}, StringDict{})
				kw := NewStringDictFromItems(DictItem{Key: "foo", Value: Int(1)})
				return Bytes("abc").Translate(Tuple{table.(Bytes)}, kw)
			},
			typ: TypeError,
			msg: "translate() got an unexpected keyword argument 'foo'",
		},
		{
			name: "maketrans-count",
			run:  func() (Object, error) { return bytesMaketrans(Tuple{Bytes("a")}, StringDict{}) },
			typ:  TypeError,
			msg:  "maketrans expected 2 arguments, got 1",
		},
		{
			name: "maketrans-unequal-lengths",
			run: func() (Object, error) {
				return bytesMaketrans(Tuple{Bytes("a"), Bytes("bc")}, StringDict{})
			},
			typ: ValueError,
			msg: "maketrans arguments must have same length",
		},
		{
			name: "maketrans-str-arg",
			run: func() (Object, error) {
				return bytesMaketrans(Tuple{String("a"), String("b")}, StringDict{})
			},
			typ: TypeError,
			msg: "a bytes-like object is required, not 'str'",
		},
		{
			name: "maketrans-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "x", Value: Bytes("a")})
				return bytesMaketrans(Tuple{Bytes("a"), Bytes("b")}, kw)
			},
			typ: TypeError,
			msg: "bytes.maketrans() takes no keyword arguments",
		},
		// hex / fromhex.
		{
			name: "hex-empty-sep",
			run:  func() (Object, error) { return Bytes("abc").Hex(Tuple{String("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "sep must be length 1.",
		},
		{
			name: "hex-two-char-sep",
			run:  func() (Object, error) { return Bytes("abc").Hex(Tuple{String("::")}, StringDict{}) },
			typ:  ValueError,
			msg:  "sep must be length 1.",
		},
		{
			name: "hex-nonascii-sep",
			run:  func() (Object, error) { return Bytes("abc").Hex(Tuple{String("é")}, StringDict{}) },
			typ:  ValueError,
			msg:  "sep must be ASCII.",
		},
		{
			name: "hex-nonascii-bytes-sep",
			run:  func() (Object, error) { return Bytes("abc").Hex(Tuple{Bytes("\xff")}, StringDict{}) },
			typ:  ValueError,
			msg:  "sep must be ASCII.",
		},
		{
			name: "hex-bps-str",
			run: func() (Object, error) {
				return Bytes("abc").Hex(Tuple{String(":"), String("1")}, StringDict{})
			},
			typ: TypeError,
			msg: "'str' object cannot be interpreted as an integer",
		},
		{
			name: "fromhex-odd",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("a")}, StringDict{}) },
			typ:  ValueError,
			msg:  "fromhex() arg must contain an even number of hexadecimal digits",
		},
		{
			name: "fromhex-odd-leading-ws",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("  a")}, StringDict{}) },
			typ:  ValueError,
			msg:  "fromhex() arg must contain an even number of hexadecimal digits",
		},
		{
			name: "fromhex-nonhex",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("zz")}, StringDict{}) },
			typ:  ValueError,
			msg:  "non-hexadecimal number found in fromhex() arg at position 0",
		},
		{
			name: "fromhex-space-between-nibbles",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("a b")}, StringDict{}) },
			typ:  ValueError,
			msg:  "non-hexadecimal number found in fromhex() arg at position 1",
		},
		{
			name: "fromhex-gap-with-odd-total",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("6 12")}, StringDict{}) },
			typ:  ValueError,
			msg:  "non-hexadecimal number found in fromhex() arg at position 1",
		},
		{
			name: "fromhex-nonhex-position",
			run:  func() (Object, error) { return bytesFromhex(Tuple{String("61 zz")}, StringDict{}) },
			typ:  ValueError,
			msg:  "non-hexadecimal number found in fromhex() arg at position 3",
		},
		{
			name: "fromhex-bad-type",
			run:  func() (Object, error) { return bytesFromhex(Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError,
			msg:  "fromhex() argument must be str or bytes-like, not int",
		},
		{
			name: "fromhex-count",
			run:  func() (Object, error) { return bytesFromhex(Tuple{}, StringDict{}) },
			typ:  TypeError,
			msg:  "bytes.fromhex() takes exactly one argument (0 given)",
		},
		{
			name: "fromhex-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "string", Value: String("61")})
				return bytesFromhex(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "bytes.fromhex() takes no keyword arguments",
		},
		// decode.
		{
			name: "decode-unknown-encoding",
			run: func() (Object, error) {
				return Bytes("abc").Decode(Tuple{String("bogus")}, StringDict{})
			},
			typ: LookupError,
			msg: "unknown encoding: bogus",
		},
		{
			name: "decode-encoding-type",
			run:  func() (Object, error) { return Bytes("abc").Decode(Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError,
			msg:  "decode() argument 'encoding' must be str, not int",
		},
		{
			name: "decode-errors-type",
			run: func() (Object, error) {
				return Bytes("abc").Decode(Tuple{String("utf-8"), Int(1)}, StringDict{})
			},
			typ: TypeError,
			msg: "decode() argument 'errors' must be str, not int",
		},
		{
			name: "decode-ascii-strict",
			run: func() (Object, error) {
				return Bytes("a\xff\xff").Decode(Tuple{String("ascii")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'ascii' codec can't decode byte 0xff in position 1: ordinal not in range(128)",
		},
		{
			name: "decode-utf8-invalid-start",
			run: func() (Object, error) {
				return Bytes("\xff").Decode(Tuple{String("utf-8")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'utf-8' codec can't decode byte 0xff in position 0: invalid start byte",
		},
		{
			name: "decode-utf8-invalid-cont",
			run: func() (Object, error) {
				return Bytes("\xc3\x28").Decode(Tuple{String("utf-8")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'utf-8' codec can't decode byte 0xc3 in position 0: invalid continuation byte",
		},
		{
			name: "decode-utf8-truncated",
			run: func() (Object, error) {
				return Bytes("\xc3").Decode(Tuple{String("utf-8")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'utf-8' codec can't decode byte 0xc3 in position 0: unexpected end of data",
		},
		{
			name: "decode-utf8-invalid-cont-span",
			run: func() (Object, error) {
				return Bytes("\xe2\x82\x28").Decode(Tuple{String("utf-8")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'utf-8' codec can't decode bytes in position 0-1: invalid continuation byte",
		},
		{
			name: "decode-utf8-truncated-span",
			run: func() (Object, error) {
				return Bytes("\xe2\x82").Decode(Tuple{String("utf-8")}, StringDict{})
			},
			typ: UnicodeDecodeError,
			msg: "'utf-8' codec can't decode bytes in position 0-1: unexpected end of data",
		},
		// expandtabs / zfill type errors.
		{
			name: "expandtabs-str-arg",
			run:  func() (Object, error) { return Bytes("a\tb").Expandtabs(Tuple{String("4")}, StringDict{}) },
			typ:  TypeError,
			msg:  "'str' object cannot be interpreted as an integer",
		},
		{
			name: "zfill-str-arg",
			run:  func() (Object, error) { return Bytes("a").Zfill(Tuple{String("4")}, StringDict{}) },
			typ:  TypeError,
			msg:  "'str' object cannot be interpreted as an integer",
		},
	}
	for _, tc := range cases {
		if tc.typ == nil {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run()
			assertStringMethodError(t, err, tc.typ, tc.msg)
		})
	}
}
