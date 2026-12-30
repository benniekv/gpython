# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 6 bytes methods (Gap 3). Every assertion uses CPython 3.15's answer;
# the file must produce identical output under python3.15 and gpython.

doc = "bytes.capitalize"
assert b"hello world".capitalize() == b"Hello world"
assert b"HELLO".capitalize() == b"Hello"
assert b"".capitalize() == b""
assert b"\xc3ABC".capitalize() == b"\xc3abc"

doc = "bytes.center"
assert b"abc".center(10) == b"   abc    "
assert b"abc".center(9, b"*") == b"***abc***"
assert b"abc".center(8, b"*") == b"**abc***"
assert b"abc".center(6, b"-") == b"-abc--"
assert b"abc".center(2) == b"abc"

doc = "bytes.count"
assert b"abcabc".count(b"b") == 2
assert b"abcabc".count(b"b", 0, 4) == 1
assert b"abc".count(b"") == 4
assert b"abc".count(b"", 2, 5) == 2
assert b"abc".count(b"", 5) == 0
assert b"abc".count(98) == 1

doc = "bytes.decode"
assert b"abc".decode() == "abc"
assert b"h\xc3\xa9".decode("utf-8") == "h\u00e9"
assert b"h\xe9".decode("latin-1") == "h\u00e9"
assert b"h\xe9".decode("iso-8859-1") == "h\u00e9"
assert b"h\xff".decode("ascii", "replace") == "h\ufffd"
assert b"h\xff".decode("ascii", "ignore") == "h"
assert b"abc".decode(encoding="utf-8", errors="strict") == "abc"
assert b"\xff".decode("latin-1") == "\u00ff"

doc = "bytes.endswith"
assert b"abc".endswith(b"c")
assert b"abc".endswith((b"x", b"c"))
assert b"abc".endswith(b"c", 0, 3)
assert b"abc".endswith(b"a", 0, 1)
assert not b"abc".endswith(b"", 5)
assert b"abc".endswith(b"a", None) == False

doc = "bytes.expandtabs"
assert b"a\tb\tc".expandtabs(4) == b"a   b   c"
assert b"a\tb\nc\td".expandtabs(4) == b"a   b\nc   d"
assert b"a\tb".expandtabs() == b"a       b"
assert b"a\tb".expandtabs(0) == b"ab"
assert b"\t".expandtabs(-1) == b""
assert b"ab\r\tc".expandtabs(4) == b"ab\r    c"

doc = "bytes.find"
assert b"abcabc".find(b"b") == 1
assert b"abcabc".find(b"b", 2) == 4
assert b"abcabc".find(b"b", 0, 4) == 1
assert b"abc".find(b"") == 0
assert b"abc".find(b"", 5) == -1
assert b"abc".find(b"", 2, 1) == -1
assert b"abc".find(b"x") == -1
assert b"abc".find(98) == 1
assert b"abcabc".find(b"b", -3) == 4

doc = "bytes.fromhex"
assert bytes.fromhex("616263") == b"abc"
assert bytes.fromhex("61 62 63") == b"abc"
assert bytes.fromhex(" 61\n62\t") == b"ab"
assert bytes.fromhex(b"616263") == b"abc"
assert bytes.fromhex("") == b""
assert bytes.fromhex("AB") == b"\xab"

doc = "bytes.hex"
assert b"abc".hex() == "616263"
assert b"abc".hex(":") == "61:62:63"
assert b"abc".hex(":", 1) == "61:62:63"
assert b"abc".hex(":", -1) == "61:62:63"
assert b"abcde".hex("-", 2) == "61-6263-6465"
assert b"abcde".hex("-", -2) == "6162-6364-65"
assert b"abcdefg".hex("-", 3) == "61-626364-656667"
assert b"abcdefg".hex("-", -3) == "616263-646566-67"
assert b"abc".hex(" ", 0) == "616263"
assert b"abc".hex(sep=":", bytes_per_sep=2) == "61:6263"
assert b"".hex() == ""

doc = "bytes.index"
assert b"abcabc".index(b"b") == 1
assert b"abcabc".index(b"b", 2) == 4
assert b"abc".index(b"", 3) == 3
try:
    b"abc".index(b"x")
    assert False
except ValueError as e:
    assert str(e) == "subsection not found"

doc = "bytes.isalnum"
assert b"abc123".isalnum()
assert b"abc".isalnum()
assert not b"".isalnum()
assert not b"a b".isalnum()
assert not b"\xc3\xa9".isalnum()

doc = "bytes.isalpha"
assert b"abc".isalpha()
assert not b"abc123".isalpha()
assert not b"".isalpha()
assert not b"\xc3\xa9".isalpha()

doc = "bytes.isascii"
assert b"abc123".isascii()
assert b"".isascii()
assert not b"\xc3\xa9".isascii()
assert not b"\x80".isascii()

doc = "bytes.isdigit"
assert b"123".isdigit()
assert not b"12a".isdigit()
assert not b"".isdigit()
assert not b"\xb2".isdigit()

doc = "bytes.islower"
assert b"abc".islower()
assert b"abc1".islower()
assert b"abc\xc3\xa9".islower()
assert not b"Abc".islower()
assert not b"123".islower()
assert not b"".islower()
assert not b"\xc3\xa9".islower()

doc = "bytes.isspace"
assert b" \t\n".isspace()
assert not b"abc".isspace()
assert not b"".isspace()
assert not b"\x1c".isspace()
assert not b"\xa0".isspace()

doc = "bytes.istitle"
assert b"Hello World".istitle()
assert b"A1".istitle()
assert not b"HELLO".istitle()
assert not b"hello".istitle()
assert not b"".istitle()

doc = "bytes.isupper"
assert b"ABC".isupper()
assert b"ABC1".isupper()
assert b"ABC\xc3\xa9".isupper()
assert not b"Abc".isupper()
assert not b"123".isupper()
assert not b"".isupper()
assert not b"\xc3\xa9".isupper()

doc = "bytes.join"
assert b",".join([b"a", b"b"]) == b"a,b"
assert b"".join([b"a", b"b"]) == b"ab"
assert b",".join((b"a", b"b")) == b"a,b"
assert b",".join([]) == b""
try:
    b",".join([b"a", "b"])
    assert False
except TypeError as e:
    assert str(e) == "sequence item 1: expected a bytes-like object, str found"

doc = "bytes.ljust"
assert b"abc".ljust(5) == b"abc  "
assert b"abc".ljust(6, b"-") == b"abc---"
assert b"abc".ljust(2) == b"abc"

doc = "bytes.lower"
assert b"AbC".lower() == b"abc"
assert b"AbC\xc3\x89".lower() == b"abc\xc3\x89"

doc = "bytes.lstrip"
assert b" \tabc ".lstrip() == b"abc "
assert b"aaab".lstrip(b"a") == b"b"
assert b" a ".lstrip(None) == b"a "
assert b"abc".lstrip(b"") == b"abc"

doc = "bytes.maketrans"
assert b"abc".translate(bytes.maketrans(b"ab", b"xy")) == b"xyc"
assert b"hello".translate(bytes.maketrans(b"el", b"ip")) == b"hippo"
assert b"abc".translate(bytes.maketrans(b"", b"")) == b"abc"
try:
    bytes.maketrans(b"a", b"bc")
    assert False
except ValueError as e:
    assert str(e) == "maketrans arguments must have same length"

doc = "bytes.partition"
assert b"a-b-c".partition(b"-") == (b"a", b"-", b"b-c")
assert b"abc".partition(b"-") == (b"abc", b"", b"")
try:
    b"abc".partition(b"")
    assert False
except ValueError as e:
    assert str(e) == "empty separator"

doc = "bytes.removeprefix"
assert b"abc".removeprefix(b"ab") == b"c"
assert b"abc".removeprefix(b"x") == b"abc"
assert b"abc".removeprefix(b"") == b"abc"

doc = "bytes.removesuffix"
assert b"abc".removesuffix(b"bc") == b"a"
assert b"abc".removesuffix(b"x") == b"abc"
assert b"abc".removesuffix(b"") == b"abc"

doc = "bytes.rfind"
assert b"abcabc".rfind(b"b") == 4
assert b"abcabc".rfind(b"b", 0, 4) == 1
assert b"abc".rfind(b"x") == -1
assert b"abc".rfind(b"") == 3
assert b"abc".rfind(b"", 5) == -1

doc = "bytes.rindex"
assert b"abcabc".rindex(b"b") == 4
assert b"abcabc".rindex(b"b", 0, 4) == 1
assert b"abc".rindex(b"", 3) == 3
try:
    b"abc".rindex(b"x")
    assert False
except ValueError as e:
    assert str(e) == "subsection not found"

doc = "bytes.rjust"
assert b"abc".rjust(5) == b"  abc"
assert b"abc".rjust(6, b"-") == b"---abc"
assert b"abc".rjust(2) == b"abc"

doc = "bytes.rpartition"
assert b"a-b-c".rpartition(b"-") == (b"a-b", b"-", b"c")
assert b"abc".rpartition(b"-") == (b"", b"", b"abc")
try:
    b"abc".rpartition(b"")
    assert False
except ValueError as e:
    assert str(e) == "empty separator"

doc = "bytes.rsplit"
assert b"a b  c".rsplit() == [b"a", b"b", b"c"]
assert b"  a b  ".rsplit(None, 1) == [b"  a", b"b"]
assert b"  a b  ".rsplit(None, 0) == [b"  a b"]
assert b"a b c".rsplit(b" ", 1) == [b"a b", b"c"]
assert b"a b c".rsplit(b" ", 0) == [b"a b c"]
assert b" a b ".rsplit(b" ", 2) == [b" a", b"b", b""]
assert b"   ".rsplit() == []
try:
    b"abc".rsplit(b"")
    assert False
except ValueError as e:
    assert str(e) == "empty separator"

doc = "bytes.rstrip"
assert b" \tabc ".rstrip() == b" \tabc"
assert b"abaaa".rstrip(b"a") == b"ab"
assert b" a ".rstrip(None) == b" a"
assert b"abc".rstrip(b"") == b"abc"

doc = "bytes.split"
assert b"a b  c".split() == [b"a", b"b", b"c"]
assert b"a b  c".split(None, 1) == [b"a", b"b  c"]
assert b"  a b  ".split() == [b"a", b"b"]
assert b"  a b  ".split(None, 1) == [b"a", b"b  "]
assert b"  a b  ".split(None, 0) == [b"a b  "]
assert b"a b c".split(b" ", 0) == [b"a b c"]
assert b" a b ".split(b" ", 1) == [b"", b"a b "]
assert b"a,b,c".split(sep=b",", maxsplit=1) == [b"a", b"b,c"]
assert b"   ".split() == []
try:
    b"abc".split(b"")
    assert False
except ValueError as e:
    assert str(e) == "empty separator"

doc = "bytes.splitlines"
assert b"a\nb\r\nc\rd\x0be\x0cf".splitlines() == [b"a", b"b", b"c", b"d\x0be\x0cf"]
assert b"a\nb\r\nc\rd".splitlines(True) == [b"a\n", b"b\r\n", b"c\r", b"d"]
assert b"a\nb".splitlines(keepends=True) == [b"a\n", b"b"]
assert b"a\n".splitlines() == [b"a"]
assert b"".splitlines() == []

doc = "bytes.startswith"
assert b"abc".startswith(b"a")
assert b"abc".startswith((b"x", b"a"))
assert not b"abc".startswith(b"a", 1)
assert b"abc".startswith(b"b", 1, 2)
assert not b"abc".startswith(b"", 5)
assert not b"abc".startswith(b"", 1, 0)
assert b"abc".startswith(b"c", -1)
assert b"abc".startswith(b"a", None)
assert not b"abc".startswith(())

doc = "bytes.strip"
assert b" \t\nabc \r\n".strip() == b"abc"
assert b"a cab a".strip(b" a") == b"cab"
assert b"abc".strip(None) == b"abc"
assert b"abc".strip(b"") == b"abc"

doc = "bytes.swapcase"
assert b"Hello".swapcase() == b"hELLO"
assert b"abc123".swapcase() == b"ABC123"
assert b"Hello\xc3\xa9".swapcase() == b"hELLO\xc3\xa9"

doc = "bytes.title"
assert b"hello world".title() == b"Hello World"
assert b"they're bill's".title() == b"They'Re Bill'S"
assert b"a1b2".title() == b"A1B2"
assert b"\xc3\xa9abc def".title() == b"\xc3\xa9Abc Def"
assert b"".title() == b""

doc = "bytes.translate"
assert b"abcabc".translate(bytes.maketrans(b"ab", b"xy"), b"c") == b"xyxy"
assert b"abc".translate(bytes.maketrans(b"ab", b"xy"), delete=b"c") == b"xy"
assert b"abc".translate(bytes.maketrans(b"", b"")) == b"abc"
try:
    b"abc".translate(b"abc")
    assert False
except ValueError as e:
    assert str(e) == "translation table must be 256 characters long"

doc = "bytes.upper"
assert b"AbC".upper() == b"ABC"
assert b"AbC\xc3\xa9".upper() == b"ABC\xc3\xa9"

doc = "bytes.zfill"
assert b"abc".zfill(5) == b"00abc"
assert b"-42".zfill(5) == b"-0042"
assert b"+42".zfill(5) == b"+0042"
assert b"".zfill(3) == b"000"
assert b"abc".zfill(2) == b"abc"
assert b"-".zfill(3) == b"-00"

# Exception-message checks for the methods added in phase 6.
try:
    b"a".center(3, b"ab")
    assert False
except TypeError as e:
    assert str(e) == "center(): argument 2 must be a byte string of length 1, not a bytes object of length 2"
try:
    b"a".center(3, "x")
    assert False
except TypeError as e:
    assert str(e) == "center() argument 2 must be a byte string of length 1, not str"
try:
    bytes.fromhex("a")
    assert False
except ValueError as e:
    assert str(e) == "fromhex() arg must contain an even number of hexadecimal digits"
try:
    bytes.fromhex("zz")
    assert False
except ValueError as e:
    assert str(e) == "non-hexadecimal number found in fromhex() arg at position 0"
try:
    b"abc".decode("bogus")
    assert False
except LookupError as e:
    assert str(e) == "unknown encoding: bogus"
try:
    b"abc".hex("")
    assert False
except ValueError as e:
    assert str(e) == "sep must be length 1."
try:
    b"abc".find("b")
    assert False
except TypeError as e:
    assert str(e) == "argument should be integer or bytes-like object, not 'str'"
try:
    b"abc".startswith("a")
    assert False
except TypeError as e:
    assert str(e) == "startswith first arg must be bytes or a tuple of bytes, not str"
try:
    b"abc".strip(" ")
    assert False
except TypeError as e:
    assert str(e) == "a bytes-like object is required, not 'str'"

doc = "finished"
