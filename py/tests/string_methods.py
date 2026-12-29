# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 5 str methods (Gap 3). Every assertion uses CPython 3.15's answer;
# the file must produce identical output under python3.15 and gpython.

doc = "str.capitalize"
assert "hello world".capitalize() == "Hello world"
assert "HELLO".capitalize() == "Hello"
assert "".capitalize() == ""
assert "123abc".capitalize() == "123abc"

doc = "str.casefold"
assert "HeLLo".casefold() == "hello"
assert "Straße".casefold() == "strasse"
assert "ABC".casefold() == "abc"

doc = "str.center"
assert "abc".center(10) == "   abc    "
assert "abc".center(9, "*") == "***abc***"
assert "abc".center(8, "*") == "**abc***"
assert "abc".center(2) == "abc"
assert "abc".center(6, "-") == "-abc--"

doc = "str.encode"
assert "abc".encode() == b"abc"
assert "abc".encode("utf-8") == b"abc"
assert "abc".encode("ascii") == b"abc"
assert "h\u00e9".encode("utf-8") == b"h\xc3\xa9"
assert "h\u00e9".encode("latin-1") == b"h\xe9"
assert "h\u00e9".encode("iso-8859-1") == b"h\xe9"
assert "h\u00e9\u20ac".encode("ascii", "replace") == b"h??"
assert "h\u00e9\u20ac".encode("ascii", "ignore") == b"h"

doc = "str.expandtabs"
assert "a\tb\tc".expandtabs(4) == "a   b   c"
assert "a\tb\nc\td".expandtabs(4) == "a   b\nc   d"
assert "a\tb".expandtabs() == "a       b"
assert "a\tb".expandtabs(0) == "ab"
assert "\t".expandtabs(-1) == ""

doc = "str.format"
assert "{} {}".format("a", "b") == "a b"
assert "{1} {0}".format("a", "b") == "b a"
assert "{name}={value}".format(name="x", value=42) == "x=42"
assert "{{}}".format() == "{}"
assert "{!r}".format("hi") == "'hi'"
assert "{0[1]} {0[0]}".format(["first", "second"]) == "second first"
assert "{:>10}".format("hi") == "        hi"
assert "{:*^9}".format("hi") == "***hi****"
assert "{:08.2f}".format(3.14159) == "00003.14"
assert "{:+.2f}".format(-2.5) == "-2.50"
assert "{:+d}".format(42) == "+42"
assert "{: d}".format(42) == " 42"
assert "{:#x}".format(255) == "0xff"
assert "{:#X}".format(255) == "0XFF"
assert "{:#o}".format(255) == "0o377"
assert "{:#b}".format(255) == "0b11111111"
assert "{:,d}".format(1234567) == "1,234,567"
assert "{:_d}".format(1234567) == "1_234_567"
assert "{:08,d}".format(1234567) == "1,234,567"
assert "{:08,d}".format(42) == "0,000,042"
assert "{:b}".format(42) == "101010"
assert "{:o}".format(42) == "52"
assert "{:x}".format(42) == "2a"
assert "{:X}".format(42) == "2A"
assert "{:c}".format(65) == "A"
assert "{:n}".format(42) == "42"
assert "{:e}".format(42) == "4.200000e+01"
assert "{:E}".format(42) == "4.200000E+01"
assert "{:f}".format(42) == "42.000000"
assert "{:F}".format(42) == "42.000000"
assert "{:g}".format(3.14159) == "3.14159"
assert "{:G}".format(3.14159) == "3.14159"
assert "{:.3g}".format(3.14159) == "3.14"
assert "{:%}".format(0.5) == "50.000000%"
assert "{:.1%}".format(0.5) == "50.0%"
assert "{:z.1f}".format(-0.0) == "0.0"
assert "{:z.2f}".format(-0.001) == "0.00"
assert "{:z.2f}".format(-0.006) == "-0.01"
assert "{:.2s}".format("hello") == "he"
assert "{!s}".format("hi") == "hi"

doc = "str.format_map"
assert "{a}".format_map({"a": "mapped"}) == "mapped"
assert "{a}{b}".format_map({"a": "x", "b": "y"}) == "xy"

doc = "str.index"
assert "abc".index("b") == 1
assert "abcabc".index("b", 2) == 4
assert "abc".index("") == 0

doc = "str.isalnum"
assert "abc123".isalnum()
assert "abc".isalnum()
assert not "".isalnum()
assert not "a b".isalnum()
assert "\u00b2".isalnum()
assert "\u0663".isalnum()
assert "\u2160".isalnum()
assert "\u00bd".isalnum()

doc = "str.isalpha"
assert "abc".isalpha()
assert not "abc123".isalpha()
assert not "".isalpha()
assert "\u00b5".isalpha()
assert not "\u2160".isalpha()

doc = "str.isascii"
assert "abc123".isascii()
assert "".isascii()
assert not "\u00e9".isascii()

doc = "str.isdecimal"
assert "123".isdecimal()
assert "\u0663".isdecimal()
assert not "\u00b2".isdecimal()
assert not "\u2160".isdecimal()
assert not "\u00bd".isdecimal()
assert not "".isdecimal()

doc = "str.isdigit"
assert "123".isdigit()
assert "\u00b2".isdigit()
assert "\u0663".isdigit()
assert not "\u2160".isdigit()
assert not "\u00bd".isdigit()
assert not "".isdigit()

doc = "str.isidentifier"
assert "abc_1".isidentifier()
assert "_".isidentifier()
assert not "1abc".isidentifier()
assert not "a-b".isidentifier()
assert not "".isidentifier()
assert "\u2160".isidentifier()

doc = "str.islower"
assert "abc".islower()
assert "abc1".islower()
assert not "Abc".islower()
assert not "123".islower()
assert not "".islower()

doc = "str.isnumeric"
assert "\u00b2".isnumeric()
assert "\u0663".isnumeric()
assert "\u2160".isnumeric()
assert "\u00bd".isnumeric()
assert not "abc".isnumeric()
assert not "".isnumeric()

doc = "str.isprintable"
assert "abc".isprintable()
assert "".isprintable()
assert not "a\tb".isprintable()
assert not "\u2028".isprintable()

doc = "str.isspace"
assert " \t\n".isspace()
assert "\x1c".isspace()
assert "\u00a0".isspace()
assert not "abc".isspace()
assert not "".isspace()

doc = "str.istitle"
assert "Hello World".istitle()
assert "A1".istitle()
assert not "HELLO".istitle()
assert not "hello".istitle()
assert not "".istitle()

doc = "str.isupper"
assert "ABC".isupper()
assert "ABC1".isupper()
assert not "Abc".isupper()
assert not "123".isupper()
assert not "".isupper()

doc = "str.ljust"
assert "abc".ljust(5) == "abc  "
assert "abc".ljust(6, "-") == "abc---"
assert "abc".ljust(2) == "abc"

doc = "str.maketrans"
assert "hello".translate(str.maketrans("el", "ip")) == "hippo"
assert "abc".translate(str.maketrans("abc", "xyz")) == "xyz"
assert "abc".translate(str.maketrans("abc", "xyz", "b")) == "xz"
assert "a".translate(str.maketrans({"a": "bc"})) == "bc"
assert "a".translate(str.maketrans({"a": None})) == ""

doc = "str.partition"
assert "a-b-c".partition("-") == ("a", "-", "b-c")
assert "abc".partition("-") == ("abc", "", "")

doc = "str.removeprefix"
assert "abc".removeprefix("ab") == "c"
assert "abc".removeprefix("x") == "abc"
assert "abc".removeprefix("") == "abc"

doc = "str.removesuffix"
assert "abc".removesuffix("bc") == "a"
assert "abc".removesuffix("x") == "abc"
assert "abc".removesuffix("") == "abc"

doc = "str.rfind"
assert "abcabc".rfind("b") == 4
assert "abcabc".rfind("b", 0, 4) == 1
assert "abc".rfind("x") == -1
assert "abc".rfind("") == 3

doc = "str.rindex"
assert "abcabc".rindex("b") == 4
assert "abcabc".rindex("b", 0, 4) == 1

doc = "str.rjust"
assert "abc".rjust(5) == "  abc"
assert "abc".rjust(6, "-") == "---abc"
assert "abc".rjust(2) == "abc"

doc = "str.rpartition"
assert "a-b-c".rpartition("-") == ("a-b", "-", "c")
assert "abc".rpartition("-") == ("", "", "abc")

doc = "str.rsplit"
assert "a b  c".rsplit() == ["a", "b", "c"]
assert "a b  c".rsplit(None, 1) == ["a b", "c"]
assert "a b c".rsplit(" ", 1) == ["a b", "c"]
assert "a b c".rsplit(" ", 0) == ["a b c"]
assert "  a b  ".rsplit(None, 1) == ["  a", "b"]
assert "   ".rsplit() == []
assert "".rsplit(" ") == [""]

doc = "str.splitlines"
assert "a\nb\r\nc\rd".splitlines() == ["a", "b", "c", "d"]
assert "a\nb\r\nc".splitlines(True) == ["a\n", "b\r\n", "c"]
assert "a\vb\fc\x1cd\x1de\x1ef\x85g\u2028h\u2029i".splitlines() == [
    "a", "b", "c", "d", "e", "f", "g", "h", "i"
]
assert "".splitlines() == []
assert "a\n".splitlines() == ["a"]

doc = "str.swapcase"
assert "Hello".swapcase() == "hELLO"
assert "abc123".swapcase() == "ABC123"
assert "\u00df".swapcase() == "SS"

doc = "str.title"
assert "hello world".title() == "Hello World"
assert "they're bill's".title() == "They'Re Bill'S"
assert "a1b2".title() == "A1B2"
assert "".title() == ""

doc = "str.translate"
assert "abc".translate("x" * 256) == "xxx"
assert "abc".translate({"a": "b"}) == "abc"

doc = "str.zfill"
assert "abc".zfill(5) == "00abc"
assert "-42".zfill(5) == "-0042"
assert "+42".zfill(5) == "+0042"
assert "".zfill(3) == "000"
assert "abc".zfill(2) == "abc"

doc = "finished"
