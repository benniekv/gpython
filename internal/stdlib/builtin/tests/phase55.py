# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 55 builtins and sys helpers: reversed(), callable(), max()/min() with
# a non-Function key and default, super(), sys.intern, sys._getframe and
# sys.maxsize.

doc = "reversed"
assert list(reversed([1, 2])) == [2, 1]
assert list(reversed((1, 2))) == [2, 1]
assert list(reversed("ab")) == ["b", "a"]
assert list(reversed(b"ab")) == [98, 97]
assert list(reversed(range(3))) == [2, 1, 0]
assert list(reversed({"a": 1})) == ["a"]
assert type(reversed([1])).__name__ == "list_reverseiterator"
assert type(reversed("ab")).__name__ == "reversed"
assert type(reversed(range(2))).__name__ == "range_iterator"

class R:
    def __reversed__(self):
        return iter([9, 8])

class L:
    def __len__(self):
        return 2
    def __getitem__(self, i):
        if i >= 2:
            raise IndexError
        return i * 10

assert list(reversed(R())) == [9, 8]
assert list(reversed(L())) == [10, 0]
for bad in (reversed, ):
    try:
        bad()
    except TypeError as e:
        assert str(e) == "reversed expected 1 argument, got 0", str(e)
try:
    reversed(1)
except TypeError as e:
    assert str(e) == "'int' object is not reversible", str(e)

doc = "callable"
assert callable(len) and callable(callable)
assert not callable(1) and not callable([])
class C:
    def __call__(self):
        return 5
assert callable(C) and callable(C()) and C()() == 5

doc = "minmax"
assert max(["a", "bbb", "cc"], key=len) == "bbb"
assert min([3, 1, 2]) == 1
assert max([], default=7) == 7
assert min([], default=8) == 8
assert max([("a", 1), ("b", 2)], key=lambda x: x[1]) == ("b", 2)

doc = "super_dict"
class Base(dict):
    def __init__(self, *args):
        super().__init__(*args)
    def tag(self):
        return "base"
class Child(Base):
    def tag(self):
        return "child:" + super().tag()
c = Child({"a": 1})
assert c["a"] == 1 and c.tag() == "child:base"
assert super(Child, c).tag() == "base"

doc = "sys"
import sys
assert sys.intern("abc") == "abc"
assert sys.maxsize == 9223372036854775807
f = sys._getframe()
assert hasattr(f, "f_locals") and hasattr(f, "f_globals")
assert sys._getframe().f_globals.get("__name__") == "__main__"

doc = "round"
assert round(0.0) == 0 and isinstance(round(0.0), int)
assert round(2.5) == 2 and round(3.5) == 4
assert round(3.14159, 2) == 3.14

doc = "finished"
