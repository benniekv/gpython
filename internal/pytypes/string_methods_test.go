// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// stringMethodMessage returns Python's str() of an exception returned by a
// str method, or the Go error string if it is not a Python exception.
func stringMethodMessage(err error) string {
	var exc *Exception
	switch e := err.(type) {
	case *Exception:
		exc = e
	case ExceptionInfo:
		if v, ok := e.Value.(*Exception); ok {
			exc = v
		}
	}
	if exc == nil {
		return err.Error()
	}
	if msg, err := StrAsString(exc); err == nil {
		return msg
	}
	return exc.Error()
}

// assertStringMethodError checks the exception class and message of a str
// method failure against CPython 3.15's type and text.
func assertStringMethodError(t *testing.T, err error, wantType *Type, wantMsg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s(%q)", wantType.Name, wantMsg)
	}
	if !IsException(wantType, err) {
		t.Fatalf("got exception %v, want %s", err, wantType.Name)
	}
	if got := stringMethodMessage(err); got != wantMsg {
		t.Errorf("exception message = %q, want %q", got, wantMsg)
	}
}

// TestStringMethodSurface checks that StringType exposes every public method
// CPython 3.15 has on str, the 12 existing ones and the 35 added by phase 5,
// so dir(str) minus gpython's str methods is empty.
func TestStringMethodSurface(t *testing.T) {
	want := []string{
		"capitalize", "casefold", "center", "count", "encode", "endswith",
		"expandtabs", "find", "format", "format_map", "index", "isalnum",
		"isalpha", "isascii", "isdecimal", "isdigit", "isidentifier",
		"islower", "isnumeric", "isprintable", "isspace", "istitle",
		"isupper", "join", "ljust", "lower", "lstrip", "maketrans",
		"partition", "removeprefix", "removesuffix", "replace", "rfind",
		"rindex", "rjust", "rpartition", "rsplit", "rstrip", "split",
		"splitlines", "startswith", "strip", "swapcase", "title",
		"translate", "upper", "zfill",
	}
	for _, name := range want {
		if _, ok := StringType.Dict.Get(name); !ok {
			t.Errorf("str.%s is missing from StringType.Dict", name)
		}
	}
}

// TestStringFormatMiniLanguage checks the result of str.format for every
// presentation type and format flag against python3.15's answers. These
// cases complement internal/pytypes/tests/string_methods.py because they construct Go
// values directly and can include error corners and BigInt values.
func TestStringFormatMiniLanguage(t *testing.T) {
	cases := []struct {
		name  string
		value Object
		spec  string
		want  string
	}{
		{name: "int-empty", value: Int(42), spec: "", want: "42"},
		{name: "int-d", value: Int(42), spec: "d", want: "42"},
		{name: "int-width", value: Int(42), spec: "5d", want: "   42"},
		{name: "int-left", value: Int(42), spec: "<10d", want: "42        "},
		{name: "int-right", value: Int(42), spec: ">10d", want: "        42"},
		{name: "int-center", value: Int(42), spec: "^10d", want: "    42    "},
		{name: "int-equal", value: Int(42), spec: "=10d", want: "        42"},
		{name: "int-zero", value: Int(42), spec: "010d", want: "0000000042"},
		{name: "int-plus", value: Int(42), spec: "+d", want: "+42"},
		{name: "int-space", value: Int(42), spec: " d", want: " 42"},
		{name: "int-alt-hex", value: Int(255), spec: "#x", want: "0xff"},
		{name: "int-alt-hex-upper", value: Int(255), spec: "#X", want: "0XFF"},
		{name: "int-alt-oct", value: Int(255), spec: "#o", want: "0o377"},
		{name: "int-alt-bin", value: Int(255), spec: "#b", want: "0b11111111"},
		{name: "int-group-comma", value: Int(1234567), spec: ",d", want: "1,234,567"},
		{name: "int-group-underscore", value: Int(1234567), spec: "_d", want: "1_234_567"},
		{name: "int-zero-group-comma", value: Int(1234567), spec: "08,d", want: "1,234,567"},
		{name: "int-zero-group-comma-pad", value: Int(42), spec: "08,d", want: "0,000,042"},
		{name: "int-plus-zero", value: Int(42), spec: "+08d", want: "+0000042"},
		{name: "int-bin", value: Int(42), spec: "b", want: "101010"},
		{name: "int-oct", value: Int(42), spec: "o", want: "52"},
		{name: "int-hex", value: Int(42), spec: "x", want: "2a"},
		{name: "int-hex-upper", value: Int(42), spec: "X", want: "2A"},
		{name: "int-char", value: Int(65), spec: "c", want: "A"},
		{name: "int-char-zero-width", value: Int(65), spec: "05c", want: "0000A"},
		{name: "int-n", value: Int(42), spec: "n", want: "42"},
		{name: "int-float-e", value: Int(42), spec: "e", want: "4.200000e+01"},
		{name: "int-float-f", value: Int(42), spec: ".2f", want: "42.00"},
		{name: "int-float-g", value: Int(42), spec: "g", want: "42"},
		{name: "int-float-percent", value: Int(42), spec: "%", want: "4200.000000%"},
		{name: "int-neg-zero-pad", value: Int(-42), spec: "010d", want: "-000000042"},
		{name: "int-neg-equal", value: Int(-42), spec: "=10d", want: "-       42"},
		{name: "int-neg-alt-hex", value: Int(-42), spec: "#x", want: "-0x2a"},
		{name: "bigint-hex", value: (*BigInt)(big.NewInt(1 << 40)), spec: "#_x", want: "0x100_0000_0000"},
		{name: "bigint-bin", value: (*BigInt)(big.NewInt(255)), spec: "#b", want: "0b11111111"},
		{name: "float-general", value: Float(3.14159), spec: "g", want: "3.14159"},
		{name: "float-precision-g", value: Float(3.14159), spec: ".3g", want: "3.14"},
		{name: "float-exp", value: Float(3.14159), spec: "e", want: "3.141590e+00"},
		{name: "float-exp-upper", value: Float(3.14159), spec: "E", want: "3.141590E+00"},
		{name: "float-fixed", value: Float(3.14159), spec: ".2f", want: "3.14"},
		{name: "float-fixed-upper", value: Float(3.14159), spec: "F", want: "3.141590"},
		{name: "float-cap-g", value: Float(3.14159), spec: "G", want: "3.14159"},
		{name: "float-percent", value: Float(3.14159), spec: ".1%", want: "314.2%"},
		{name: "float-center-fill", value: Float(3.14159), spec: "*^10.2f", want: "***3.14***"},
		{name: "float-empty", value: Float(3.14159), spec: "", want: "3.14159"},
		{name: "float-neg-comma", value: Float(12345.0), spec: ",g", want: "12,345"},
		{name: "float-z-negative-zero", value: Float(math.Copysign(0, -1)), spec: "z.1f", want: "0.0"},
		{name: "float-z-rounded-zero", value: Float(-0.001), spec: "z.2f", want: "0.00"},
		{name: "float-z-nonzero", value: Float(-0.006), spec: "z.2f", want: "-0.01"},
		{name: "bool-default", value: True, spec: "", want: "True"},
		{name: "bool-int", value: True, spec: "d", want: "1"},
		{name: "str-default", value: String("hi"), spec: "", want: "hi"},
		{name: "str-s", value: String("hi"), spec: "s", want: "hi"},
		{name: "str-precision", value: String("hello"), spec: ".2s", want: "he"},
		{name: "str-right", value: String("hi"), spec: ">10s", want: "        hi"},
		{name: "str-center-fill", value: String("hi"), spec: "*^9", want: "***hi****"},
		{name: "str-zero-pad", value: String("abc"), spec: "010", want: "abc0000000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			format := String("{0:" + tc.spec + "}")
			got, err := format.Format(Tuple{tc.value}, StringDict{})
			if err != nil {
				t.Fatalf("Format(%q) failed: %v", tc.spec, err)
			}
			if string(got.(String)) != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.spec, got, tc.want)
			}
		})
	}
}

// TestStringFormatFields checks the field selection syntax:
// automatic/positional/keyword names, attribute and index suffixes, !s/!r/!a
// conversions, brace escapes and format_map, all against python3.15 output.
func TestStringFormatFields(t *testing.T) {
	cases := []struct {
		name string
		fmt  string
		args Tuple
		kw   StringDict
		want string
	}{
		{name: "auto", fmt: "{} {}", args: Tuple{String("a"), String("b")}, want: "a b"},
		{name: "manual", fmt: "{1} {0}", args: Tuple{String("a"), String("b")}, want: "b a"},
		{name: "keyword", fmt: "{name}", kw: NewStringDictFromItems(DictItem{Key: "name", Value: String("x")}), want: "x"},
		{name: "index", fmt: "{0[1]} {0[0]}", args: Tuple{NewListFromStrings([]string{"first", "second"})}, want: "second first"},
		{name: "attr-on-dict", fmt: "{0.x}", args: Tuple{NewStringDictFromItems(DictItem{Key: "x", Value: Int(7)})}, want: "7"},
		{name: "conversion-r", fmt: "{!r}", args: Tuple{String("hi")}, want: "'hi'"},
		{name: "conversion-s", fmt: "{!s}", args: Tuple{String("hi")}, want: "hi"},
		{name: "conversion-a", fmt: "{!a}", args: Tuple{String("é")}, want: `'\xe9'`},
		{name: "escaped-braces", fmt: "{{}}", want: "{}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kw := tc.kw
			if kw.IsZero() {
				kw = StringDict{}
			}
			got, err := String(tc.fmt).Format(tc.args, kw)
			if err != nil {
				t.Fatalf("Format(%q) failed: %v", tc.fmt, err)
			}
			if string(got.(String)) != tc.want {
				t.Errorf("Format(%q) = %q, want %q", tc.fmt, got, tc.want)
			}
		})
	}

	mapping := NewStringDictFromItems(
		DictItem{Key: "a", Value: String("mapped")},
		DictItem{Key: "b", Value: Int(2)},
	)
	got, err := String("{a}-{b}").FormatMap(Tuple{mapping}, StringDict{})
	if err != nil {
		t.Fatalf("FormatMap failed: %v", err)
	}
	if string(got.(String)) != "mapped-2" {
		t.Errorf("FormatMap = %q, want %q", got, "mapped-2")
	}
}

// TestStringEncode checks the UTF-8, ASCII and latin-1 paths, the replace and
// ignore error handlers, and the LookupError deviations recorded for the
// codec registry that does not exist until phase 53.
func TestStringEncode(t *testing.T) {
	cases := []struct {
		name string
		in   string
		enc  string
		errs string
		want string
	}{
		{name: "utf8-default", in: "abc", want: "abc"},
		{name: "utf8-nonascii", in: "hé", enc: "utf-8", want: "h\xc3\xa9"},
		{name: "utf8-alias", in: "hé", enc: "UTF8", want: "h\xc3\xa9"},
		{name: "ascii", in: "abc", enc: "ascii", want: "abc"},
		{name: "latin1", in: "hé", enc: "latin-1", want: "h\xe9"},
		{name: "iso8859", in: "hé", enc: "iso-8859-1", want: "h\xe9"},
		{name: "ascii-replace", in: "hé€", enc: "ascii", errs: "replace", want: "h??"},
		{name: "ascii-ignore", in: "hé€", enc: "ascii", errs: "ignore", want: "h"},
		{name: "latin1-replace", in: "hé€", enc: "latin-1", errs: "replace", want: "h\xe9?"},
		{name: "latin1-ignore", in: "hé€", enc: "latin-1", errs: "ignore", want: "h\xe9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := Tuple{}
			if tc.enc != "" {
				args = append(args, String(tc.enc))
			}
			if tc.errs != "" {
				if len(args) == 0 {
					args = append(args, String("utf-8"))
				}
				args = append(args, String(tc.errs))
			}
			got, err := String(tc.in).Encode(args, StringDict{})
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}
			if string(got.(Bytes)) != tc.want {
				t.Errorf("Encode(%q, %v) = %q, want %q", tc.in, args, got, tc.want)
			}
		})
	}

	_, err := String("abc").Encode(Tuple{String("bogus")}, StringDict{})
	assertStringMethodError(t, err, LookupError, "unknown encoding: bogus")

	_, err = String("abc").Encode(Tuple{String("ascii"), String("bogus")}, StringDict{})
	assertStringMethodError(t, err, LookupError, "unknown error handler name 'bogus'")

	_, err = String("é").Encode(Tuple{String("ascii")}, StringDict{})
	assertStringMethodError(t, err, UnicodeEncodeError,
		"'ascii' codec can't encode character '\\xe9' in position 0: ordinal not in range(128)")

	_, err = String("hé€").Encode(Tuple{String("ascii")}, StringDict{})
	assertStringMethodError(t, err, UnicodeEncodeError,
		"'ascii' codec can't encode characters in position 1-2: ordinal not in range(128)")

	_, err = String("hé€").Encode(Tuple{String("latin-1")}, StringDict{})
	assertStringMethodError(t, err, UnicodeEncodeError,
		"'latin-1' codec can't encode character '\\u20ac' in position 2: ordinal not in range(256)")
}

// TestStringMethodErrors checks the TypeError, ValueError, KeyError, IndexError
// and NotImplementedError messages of the phase 5 str methods against
// CPython 3.15's wording, including the documented format corners.
func TestStringMethodErrors(t *testing.T) {
	cases := []struct {
		name string
		run  func() (Object, error)
		typ  *Type
		msg  string
	}{
		{
			name: "center-fill-two-chars",
			run:  func() (Object, error) { return String("abc").Center(Tuple{Int(5), String("ab")}, StringDict{}) },
			typ:  TypeError,
			msg:  "The fill character must be exactly one character long",
		},
		{
			name: "ljust-fill-empty",
			run:  func() (Object, error) { return String("abc").Ljust(Tuple{Int(5), String("")}, StringDict{}) },
			typ:  TypeError,
			msg:  "The fill character must be exactly one character long",
		},
		{
			name: "rjust-fill-not-str",
			run:  func() (Object, error) { return String("abc").Rjust(Tuple{Int(5), Int(1)}, StringDict{}) },
			typ:  TypeError,
			msg:  "The fill character must be a unicode character, not int",
		},
		{
			name: "center-width-not-int",
			run:  func() (Object, error) { return String("abc").Center(Tuple{String("x")}, StringDict{}) },
			typ:  TypeError,
			msg:  "'str' object cannot be interpreted as an integer",
		},
		{
			name: "center-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "width", Value: Int(5)})
				return String("abc").Center(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "str.center() takes no keyword arguments",
		},
		{
			name: "ljust-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "width", Value: Int(5)})
				return String("abc").Ljust(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "str.ljust() takes no keyword arguments",
		},
		{
			name: "rjust-keyword-rejected",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "width", Value: Int(5)})
				return String("abc").Rjust(Tuple{}, kw)
			},
			typ: TypeError,
			msg: "str.rjust() takes no keyword arguments",
		},
		{
			name: "partition-empty-sep",
			run:  func() (Object, error) { return String("abc").Partition(Tuple{String("")}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "rpartition-empty-sep",
			run:  func() (Object, error) { return String("abc").Rpartition(Tuple{String("")}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "rsplit-empty-sep",
			run:  func() (Object, error) { return String("abc").Rsplit(Tuple{String("")}, StringDict{}) },
			typ:  ValueError,
			msg:  "empty separator",
		},
		{
			name: "index-not-found",
			run:  func() (Object, error) { return String("abc").Index(Tuple{String("x")}) },
			typ:  ValueError,
			msg:  "substring not found",
		},
		{
			name: "rindex-not-found",
			run:  func() (Object, error) { return String("abc").Rindex(Tuple{String("x")}) },
			typ:  ValueError,
			msg:  "substring not found",
		},
		{
			name: "format-map-missing-key",
			run: func() (Object, error) {
				return String("{a}").FormatMap(Tuple{NewStringDict()}, StringDict{})
			},
			typ: KeyError,
			msg: "'a'",
		},
		{
			name: "format-map-positional",
			run: func() (Object, error) {
				mapping := NewStringDictFromItems(DictItem{Key: "0", Value: String("x")})
				return String("{0}").FormatMap(Tuple{mapping}, StringDict{})
			},
			typ: ValueError,
			msg: "Format string contains positional fields",
		},
		{
			name: "format-unknown-code-int",
			run:  func() (Object, error) { return String("{0:s}").Format(Tuple{Int(1)}, StringDict{}) },
			typ:  ValueError,
			msg:  "Unknown format code 's' for object of type 'int'",
		},
		{
			name: "format-unknown-code-float",
			run:  func() (Object, error) { return String("{0:d}").Format(Tuple{Float(1.5)}, StringDict{}) },
			typ:  ValueError,
			msg:  "Unknown format code 'd' for object of type 'float'",
		},
		{
			name: "format-unknown-code-str",
			run:  func() (Object, error) { return String("{0:d}").Format(Tuple{String("hi")}, StringDict{}) },
			typ:  ValueError,
			msg:  "Unknown format code 'd' for object of type 'str'",
		},
		{
			name: "format-int-precision",
			run:  func() (Object, error) { return String("{0:.3}").Format(Tuple{Int(42)}, StringDict{}) },
			typ:  ValueError,
			msg:  "Precision not allowed in integer format specifier",
		},
		{
			name: "format-int-z",
			run:  func() (Object, error) { return String("{0:z}").Format(Tuple{Int(42)}, StringDict{}) },
			typ:  ValueError,
			msg:  "Negative zero coercion (z) not allowed in integer format specifier",
		},
		{
			name: "format-int-char-overflow",
			run:  func() (Object, error) { return String("{0:c}").Format(Tuple{Int(-42)}, StringDict{}) },
			typ:  OverflowError,
			msg:  "%c arg not in range(0x110000)",
		},
		{
			name: "format-str-sign",
			run:  func() (Object, error) { return String("{0:+s}").Format(Tuple{String("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "Sign not allowed in string format specifier",
		},
		{
			name: "format-str-alt",
			run:  func() (Object, error) { return String("{0:#s}").Format(Tuple{String("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "Alternate form (#) not allowed in string format specifier",
		},
		{
			name: "format-str-align",
			run:  func() (Object, error) { return String("{0:=10s}").Format(Tuple{String("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "'=' alignment not allowed in string format specifier",
		},
		{
			name: "format-str-grouping",
			run:  func() (Object, error) { return String("{0:,s}").Format(Tuple{String("x")}, StringDict{}) },
			typ:  ValueError,
			msg:  "Cannot specify ',' with 's'.",
		},
		{
			name: "format-index-out-of-range",
			run:  func() (Object, error) { return String("{1}").Format(Tuple{Int(1)}, StringDict{}) },
			typ:  IndexError,
			msg:  "Replacement index 1 out of range for positional args tuple",
		},
		{
			name: "format-mixed-numbering",
			run:  func() (Object, error) { return String("{}{0}").Format(Tuple{Int(1), Int(2)}, StringDict{}) },
			typ:  ValueError,
			msg:  "cannot switch from automatic field numbering to manual field specification",
		},
		{
			name: "format-nested-spec-not-implemented",
			run: func() (Object, error) {
				kw := NewStringDictFromItems(DictItem{Key: "w", Value: Int(5)})
				return String("{0:{w}}").Format(Tuple{String("x")}, kw)
			},
			typ: NotImplementedError,
			msg: "nested format specifications are not implemented",
		},
		{
			name: "format-custom-not-implemented",
			run:  func() (Object, error) { return String("{0:d}").Format(Tuple{None}, StringDict{}) },
			typ:  NotImplementedError,
			msg:  "custom __format__ is not implemented for type 'NoneType'",
		},
		{
			name: "maketrans-no-args",
			run:  func() (Object, error) { return strMaketrans(Tuple{}) },
			typ:  TypeError,
			msg:  "maketrans expected at least 1 argument, got 0",
		},
		{
			name: "maketrans-one-arg-not-dict",
			run:  func() (Object, error) { return strMaketrans(Tuple{String("a")}) },
			typ:  TypeError,
			msg:  "if you give only one argument to maketrans it must be a dict",
		},
		{
			name: "maketrans-unequal-lengths",
			run: func() (Object, error) {
				return strMaketrans(Tuple{String("ab"), String("c")})
			},
			typ: ValueError,
			msg: "the first two maketrans arguments must have equal length",
		},
		{
			name: "maketrans-key-not-one-char",
			run: func() (Object, error) {
				mapping := NewStringDictFromItems(DictItem{Key: "ab", Value: String("c")})
				return strMaketrans(Tuple{mapping})
			},
			typ: ValueError,
			msg: "string keys in translatetable must be of length 1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run()
			assertStringMethodError(t, err, tc.typ, tc.msg)
		})
	}
}

// TestStringMaketransAndTranslate checks the translation table contract:
// tables from maketrans drive translate for 1, 2 and 3 arguments, a
// 256-character string table works, and a plain string-key dict is ignored
// like CPython (helpful because gpython dicts currently have string keys).
func TestStringMaketransAndTranslate(t *testing.T) {
	table2, err := strMaketrans(Tuple{String("abc"), String("xyz")})
	if err != nil {
		t.Fatalf("maketrans 2 args failed: %v", err)
	}
	got, err := String("abc").Translate(Tuple{table2})
	if err != nil {
		t.Fatalf("translate failed: %v", err)
	}
	if string(got.(String)) != "xyz" {
		t.Errorf("translate = %q, want %q", got, "xyz")
	}

	table3, err := strMaketrans(Tuple{String("abc"), String("xyz"), String("b")})
	if err != nil {
		t.Fatalf("maketrans 3 args failed: %v", err)
	}
	got, err = String("abc").Translate(Tuple{table3})
	if err != nil {
		t.Fatalf("translate with deletion failed: %v", err)
	}
	if string(got.(String)) != "xz" {
		t.Errorf("translate with deletion = %q, want %q", got, "xz")
	}

	mapping := NewStringDictFromItems(DictItem{Key: "a", Value: String("bc")})
	table1, err := strMaketrans(Tuple{mapping})
	if err != nil {
		t.Fatalf("maketrans 1 arg failed: %v", err)
	}
	got, err = String("a").Translate(Tuple{table1})
	if err != nil {
		t.Fatalf("translate with mapping table failed: %v", err)
	}
	if string(got.(String)) != "bc" {
		t.Errorf("translate with mapping table = %q, want %q", got, "bc")
	}

	got, err = String("abc").Translate(Tuple{String(strings.Repeat("x", 256))})
	if err != nil {
		t.Fatalf("translate with 256-char table failed: %v", err)
	}
	if string(got.(String)) != "xxx" {
		t.Errorf("translate with 256-char table = %q, want %q", got, "xxx")
	}

	// A StringDict maps string keys, so an integer code point lookup misses;
	// CPython also leaves the string unchanged for {'a': 'b'}.
	got, err = String("abc").Translate(Tuple{mapping})
	if err != nil {
		t.Fatalf("translate with string-key dict failed: %v", err)
	}
	if string(got.(String)) != "abc" {
		t.Errorf("translate with string-key dict = %q, want %q", got, "abc")
	}
}
