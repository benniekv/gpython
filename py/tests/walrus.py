# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""PEP 572 assignment expressions (the walrus operator)."""

from libtest import assertRaisesText

doc = "basic value and binding"

x = (y := 7)
assert x == 7
assert y == 7
assert (z := 2) + 3 == 5
assert z == 2
assert (same := []) is same

doc = "tests without parentheses"

if (n := 6) > 5:
    assert n == 6
if m := 8:
    assert m == 8
if False:
    assert False
elif e := 9:
    assert e == 9

count = 0
while (count := count + 2) < 5:
    pass
assert count == 6

while c := 0:
    assert False

doc = "displays, calls and subscripts"

assert [a := 1] == [1] and a == 1
assert {s := 2} == {2} and s == 2
assert {"a": (d := 3)} == {"a": 3} and d == 3
def take(v):
    return v
assert take(arg := 4) == 4 and arg == 4
assert take(v=(kw := 5)) == 5 and kw == 5
sub = {}
sub[k := "key"] = 1
assert k == "key" and sub == {"key": 1}
assert [1, 2][i := 1] == 2 and i == 1

doc = "comprehension binding"

data = [1, 2, 3]
squares = [sq := v * 2 for v in data]
assert squares == [2, 4, 6]
assert sq == 6

filtered = [v for v in data if (last := v) > 1]
assert filtered == [2, 3]
assert last == 3

def worker(seq):
    picked = [q := v for v in seq if (seen := v) > 1]
    return picked, q, seen

assert worker(data) == ([2, 3], 3, 3)

nested = [[inner := v for v in [1, 2]] for outer in [0]]
assert nested == [[1, 2]]
assert inner == 2

gen = (g := v for v in [7, 8])
assert list(gen) == [7, 8]
assert g == 8

doc = "defaults, lambdas and f-strings"

def with_default(v=(dv := 3)):
    return v

assert with_default() == 3
assert dv == 3

lam = lambda v=(lv := 2): v + 1
assert lam() == 3
assert lv == 2
assert (lambda: ((ax := 9), ax))() == (9, 9)

assert f"{(fx := 4)}" == "4"
assert fx == 4
fs = 5
assert f"{fs := 1}" == " 5"

doc = "illegal targets and positions"

assertRaisesText(SyntaxError, "cannot use assignment expressions with literal",
                 lambda: compile("(1 := 2)\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "cannot use assignment expressions with attribute",
                 lambda: compile("(a.b := 1)\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "cannot use assignment expressions with expression",
                 lambda: compile("(x + 1 := 2)\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "cannot assign to named expression here",
                 lambda: compile("(x := 1) = 2\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "cannot assign to named expression",
                 lambda: compile("[(x := 1)] = [2]\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "'named expression' is an illegal expression for augmented assignment",
                 lambda: compile("(x := 1) += 1\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "cannot delete named expression",
                 lambda: compile("del (x := 1)\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "invalid syntax",
                 lambda: compile("x := 1\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "invalid syntax",
                 lambda: compile("f(a=x := 1)\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "invalid syntax",
                 lambda: compile("lambda x := 1: x\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "assignment expression cannot be used in a comprehension iterable expression",
                 lambda: compile("x = [y for z in (w := a)]\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "assignment expression cannot rebind comprehension iteration variable 'y'",
                 lambda: compile("x = [y := z for y in a]\n", "<string>", "exec"))
assertRaisesText(SyntaxError, "assignment expression within a comprehension cannot be used in a class body",
                 lambda: compile("class C:\n    x = [y := 1 for _ in [0]]\n", "<string>", "exec"))

doc = "finished"
