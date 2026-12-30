# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""PEP 709 comprehension inlining (phase 23).

Expected values were measured with CPython 3.15.2 and 3.15.3: comprehensions
compile inline in the enclosing frame, locals() shows the enclosing locals and
the iteration variable, the iteration variable is saved and restored, the
outermost iterable is evaluated once, and a traceback from an error inside a
comprehension has no <listcomp> frame.
"""

doc = "list, set and dict comprehensions"

assert [x * 2 for x in [1, 2, 3]] == [2, 4, 6]
assert sorted({x for x in [3, 1, 2]}) == [1, 2, 3]
assert {str(x): x + 1 for x in [1, 2]} == {"1": 2, "2": 3}
assert [x for x in range(6) if x % 2 == 0] == [0, 2, 4]
assert [(x, y) for x in [1, 2] for y in [10, 20] if x + y > 11] == [
    (1, 20), (2, 10), (2, 20)
]
assert [k + v for k, v in [("a", "b"), ("c", "d")]] == ["ab", "cd"]

doc = "nested comprehensions"

assert [[c for c in row] for row in [[1, 2], [3]]] == [[1, 2], [3]]

def nested_restore():
    r = "R"
    c = "C"
    v = [[c for c in r] for r in [[1, 2], [3]]]
    return v, r, c

assert nested_restore() == ([[1, 2], [3]], "R", "C")

doc = "outer iterable evaluated once"

calls = []

def make_iter():
    calls.append(1)
    return iter([1, 2, 3])

assert [x for x in make_iter()] == [1, 2, 3]
assert len(calls) == 1

doc = "iteration variable restored and does not leak"

def restore_target():
    x = 99
    r = [x for x in [1, 2]]
    return r, x

assert restore_target() == ([1, 2], 99)

def no_leak():
    r = [x for x in [1]]
    return "x" in locals(), r

assert no_leak() == (False, [1])

doc = "locals inside a function comprehension"

def locals_probe(lst):
    y = 10
    return [locals().copy() for x in lst]

r = locals_probe([1])
assert len(r) == 1
assert r[0] == {"lst": [1], "y": 10, "x": 1}

doc = "closures over enclosing values"

def outer_closure():
    y = 10
    return [(lambda: y + x)() for x in [1, 2]]

assert outer_closure() == [11, 12]

def stored_closures():
    fs = [lambda: x for x in [1, 2]]
    return [f() for f in fs]

assert stored_closures() == [2, 2]

doc = "exception restores the enclosing local"

def exc_restore():
    x = "outer"
    try:
        [1 // y for y in [0]]
    except ZeroDivisionError:
        pass
    return x

assert exc_restore() == "outer"

def exception_discards_partial_result():
    x = 5
    try:
        r = [1 // y for y in [1, 0, 2]]
    except ZeroDivisionError:
        r = "caught"
    return x, r

assert exception_discards_partial_result() == (5, "caught")

doc = "class body comprehension visibility"

z = 30

class D:
    y = [x + z for x in [1, 2]]

assert D.y == [31, 32]

class_err = False
try:
    class E:
        q = 5
        y = [x + q for x in [1]]
except NameError:
    class_err = True
assert class_err

doc = "traceback frames have no listcomp frame"

def boom(x):
    raise ValueError(x)

def caller():
    return [boom(x) for x in [1]]

try:
    caller()
except ValueError as e:
    tb = e.__traceback__
    names = []
    while tb is not None:
        names.append(tb.tb_frame.f_code.co_name)
        tb = tb.tb_next
    assert names == ["<module>", "caller", "boom"], names
    assert "<listcomp>" not in names

try:
    [1 // x for x in [0]]
except ZeroDivisionError as e:
    tb = e.__traceback__
    names = []
    while tb is not None:
        names.append(tb.tb_frame.f_code.co_name)
        tb = tb.tb_next
    assert names == ["<module>"], names
    assert "<listcomp>" not in names

doc = "generator expressions stay nested functions"

def genexpr():
    x = 5
    g = (x + y for y in [1, 2])
    return list(g)

assert genexpr() == [6, 7]

doc = "walrus in an inlined comprehension"

data = [1, 2, 3]
squares = [sq := v * 2 for v in data]
assert squares == [2, 4, 6]
assert sq == 6

def walrus_worker(seq):
    picked = [q := v for v in seq if (seen := v) > 1]
    return picked, q, seen

assert walrus_worker(data) == ([2, 3], 3, 3)

doc = "finished"
