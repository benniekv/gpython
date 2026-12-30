# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Basic PEP 498 f-string tests."""

from libtest import assertRaisesText

doc = "plain"

x = "hi"
y = 3

assert f"{x}" == "hi"
assert f"a{x}b" == "ahib"
assert f"" == ""
assert f"hello" == "hello"
assert f"{{}}" == "{}"
assert f"{{x}}" == "{x}"
assert f"{x}{y}" == "hi3"
assert f"a{x}" "b" == "ahib"
assert f"{x}" f"{y}" == "hi3"

doc = "conversions"

assert f"{x!s}" == "hi"
assert f"{x!r}" == "'hi'"
assert f"{x!a}" == "'hi'"
assert f"{'é'!a}" == "'\\xe9'"
assert f"{y!r}" == "3"
assert f"{(1, 2)!r}" == "(1, 2)"

doc = "format specs"

assert f"{x:>10}" == "        hi"
assert f"{x!r:>10}" == "      'hi'"
assert f"{y:05d}" == "00003"
assert f"{y:.2f}" == "3.00"
assert f"{y:>6}" == "     3"
assert f"{x:}" == "hi"
w = 5
p = 2
assert f"{y:{w}.{p}f}" == " 3.00"
assert f"{x:{y}}" == "hi "
assert f"{y!s:>5}" == "    3"

doc = "escapes and quotes"

assert f"a\nb{x}" == "a\nbhi"
assert f"\t{x}\t" == "\thi\t"
assert f"{'a'}" == "a"
assert f'{"a"}' == "a"
assert rf"\n{x}" == "\\nhi"
assert fr"\n{x}" == "\\nhi"
assert f"""a
{x}""" == "a\nhi"
assert f'''{x}''' == "hi"
assert f"{{{{x}}}}" == "{{x}}"

doc = "expressions"

assert f"{x + '!'}" == "hi!"
assert f"{[1, 2, 3][1]}" == "2"


def double(v):
    return v * 2


assert f"{double(y)}" == "6"
d = {'k': 'v'}
assert f"{d['k']}" == "v"
assert f"{(lambda v: v * 2)(3)}" == "6"

doc = "debug"

assert f"{x=}" == "x='hi'"
assert f"{x = }" == "x = 'hi'"
assert f"{x=!s}" == "x=hi"
assert f"{x=:>10}" == "x=        hi"
assert f"{y+1=}" == "y+1=4"

doc = "methods"


class C:
    def __format__(self, spec):
        return "C(" + spec + ")"


class D:
    def __str__(self):
        return "Dstr"


assert f"{C()}" == "C()"
assert f"{C():>5}" == "C(>5)"
assert f"{D()}" == "Dstr"

doc = "errors"

assertRaisesText(ValueError, "Unknown format code 'z' for object of type 'int'",
                 lambda: f"{y:zz}")
assertRaisesText(ValueError, "Invalid format specifier 'hi' for object of type 'int'",
                 lambda: f"{y:{x}}")
assertRaisesText(TypeError, "unsupported format string passed to NoneType.__format__",
                 lambda: f"{None:>10}")
assertRaisesText(TypeError, "unsupported format string passed to list.__format__",
                 lambda: f"{[1]:>10}")


class BadStr:
    def __str__(self):
        return 5


class BadFmt:
    def __format__(self, spec):
        return 5


assertRaisesText(TypeError, "BadStr.__str__() must return a str, not int",
                 lambda: f"{BadStr()}")
assertRaisesText(TypeError, "BadFmt.__format__() must return a str, not int",
                 lambda: f"{BadFmt()}")

doc = "finished"
