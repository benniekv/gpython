# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""PEP 526 variable annotations and PEP 570 positional-only parameters."""

import sys

from libtest import assertRaisesText

doc = "module annotations"

x: int = 1
y: str
m = sys.modules[__name__]
assert isinstance(m.__annotations__, dict)
assert m.__annotations__ == {"x": int, "y": str}
assert list(m.__annotations__.keys()) == ["x", "y"]
assert "y" not in globals()
assert x == 1

doc = "class annotations"


class C:
    a: int = 2
    b: str


assert C.__annotations__ == {"a": int, "b": str}
assert list(C.__annotations__.keys()) == ["a", "b"]
assert C.a == 2
assert not hasattr(C, "b")
assert m.__annotations__ == {"x": int, "y": str}


class D:
    pass


assert D.__annotations__ == {}
D.__annotations__["z"] = str
assert D.__annotations__ == {"z": str}

doc = "function annotations"


def f(a: int, b: str = "z") -> bool:
    local: float = 3.0
    return True


assert isinstance(f.__annotations__, dict)
assert f.__annotations__ == {"a": int, "b": str, "return": bool}
assert list(f.__annotations__.keys()) == ["a", "b", "return"]
assert "local" not in f.__annotations__


def h():
    pass


assert h.__annotations__ == {}
h.__annotations__["k"] = int
assert h.__annotations__ == {"k": int}

doc = "non-simple targets"


class O:
    pass


o = O()
o.attr: int = 5
assert o.attr == 5
assert m.__annotations__ == {"x": int, "y": str}
(px): int = 7
assert px == 7
assert "px" not in m.__annotations__
assert "attr" not in m.__annotations__

doc = "function-local annotation is not evaluated"


events = []


def ann_marker(name):
    events.append(name)
    return int


def val_marker(name, value):
    events.append(name)
    return value


def local_worker():
    q: ann_marker("ann") = val_marker("val", 1)
    return q


assert local_worker() == 1
assert events == ["val"]

doc = "positional-only parameters"


def pos(a, b=2, /, c=3, *, d=4):
    return (a, b, c, d)


assert pos(1) == (1, 2, 3, 4)
assert pos(1, 5) == (1, 5, 3, 4)
assert pos(1, 5, 6) == (1, 5, 6, 4)
assert pos(1, 5, c=9, d=8) == (1, 5, 9, 8)
assert pos(1, c=9, d=8) == (1, 2, 9, 8)
assertRaisesText(TypeError,
                 "pos() got some positional-only arguments passed as keyword arguments: 'b'",
                 lambda: pos(1, b=5))


def p(a, b, /):
    return a + b


assert p(1, 2) == 3
assertRaisesText(TypeError,
                 "p() got some positional-only arguments passed as keyword arguments: 'a, b'",
                 lambda: p(b=2, a=1))
assertRaisesText(TypeError,
                 "p() takes 2 positional arguments but 3 were given",
                 lambda: p(1, 2, 3))
assertRaisesText(TypeError,
                 "p() missing 1 required positional argument: 'b'",
                 lambda: p(1))


def absorbed(a, /, **kw):
    return (a, kw)


assert absorbed(1, a=2) == (1, {"a": 2})
assert absorbed(1) == (1, {})

lam = lambda a, /, b: a + b
assert lam(1, 2) == 3
assertRaisesText(TypeError,
                 "<lambda>() got some positional-only arguments passed as keyword arguments: 'a'",
                 lambda: lam(a=1, b=2))

doc = "annotated signatures"


def sig(a: int, /, b: str = "z", *args: float, c: bool = False, **kw: object) -> bool:
    return True


assert sig.__annotations__ == {
    "a": int,
    "b": str,
    "args": float,
    "c": bool,
    "kw": object,
    "return": bool,
}
assert list(sig.__annotations__.keys()) == ["a", "b", "args", "c", "kw", "return"]
assert sig(1)

doc = "keyword-only default gaps"


def kwgap(*, c=1, d):
    return (c, d)


assert kwgap(d=5) == (1, 5)
assert kwgap(c=2, d=5) == (2, 5)
assertRaisesText(TypeError,
                 "kwgap() missing 1 required keyword-only argument: 'd'",
                 lambda: kwgap())

doc = "syntax errors"

assertRaisesText(SyntaxError, "illegal target for annotation",
                 lambda: compile('1: int\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "illegal target for annotation",
                 lambda: compile('f(): int = 1\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "only single target (not tuple) can be annotated",
                 lambda: compile('x, y: int\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "only single target (not list) can be annotated",
                 lambda: compile('[x, y]: int\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "invalid syntax",
                 lambda: compile('x: int = 1, y: int\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "at least one parameter must precede /",
                 lambda: compile('def f(/, a): pass\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "/ may appear only once",
                 lambda: compile('def f(a, /, b, /): pass\n', "<string>", "exec"))
assertRaisesText(SyntaxError, "/ must be ahead of *",
                 lambda: compile('def f(*, /): pass\n', "<string>", "exec"))
assertRaisesText(SyntaxError,
                 "parameter without a default follows parameter with a default",
                 lambda: compile('def f(a=1, b): pass\n', "<string>", "exec"))

doc = "finished"
