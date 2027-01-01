# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 55 prerequisites: Python-defined dict subclasses and super(), list and
# tuple rich ordering, % string formatting, bool(), memoryview, set hashable
# tuple elements, function __module__/__doc__ attributes and subtraction of
# tuple subclass instances.

doc = "ordering"
assert [1, 2] < [1, 3]
assert [1, 2] <= [1, 2]
assert [2] > [1, 9, 9]
assert (1, 2) < (1, 3)
assert () < (0,)
assert not ((1, 2) > (1, 3))

doc = "percent"
assert "%s" % ("hi",) == "hi"
assert "%r" % ("hi",) == "'hi'"
assert "%d %x %o" % (10, 255, 8) == "10 ff 10"
assert "%.2f" % (1.5,) == "1.50"
assert "%% %s" % ("x",) == "% x"

doc = "bool"
assert bool() is False
assert bool(1) is True
assert bool([]) is False
assert bool("x") is True

doc = "set_tuple"
s = {1, 2}
s.add((1, 2))
assert (1, 2) in s
assert len(s) == 3
fs = frozenset([(1, 2), (3, 4)])
assert (1, 2) in fs
assert list(fs.__contains__((1, 2)) for _ in [0]) == [True]

doc = "dict_subclass"
class D(dict):
    def __init__(self, *args, **kwargs):
        super().__init__(*args, **kwargs)
        self.extra = "x"

    def __missing__(self, key):
        return 0

    def bump(self, key):
        self[key] = self.get(key, 0) + 1

d = D({"a": 1})
d.bump("a")
assert d["a"] == 2
assert d["missing"] == 0
assert d.extra == "x"
assert len(d) == 1
assert list(d) == ["a"]
assert "a" in d and "z" not in d
d["b"] = 3
assert sorted(d.items()) == [("a", 2), ("b", 3)]
assert sorted(d.values()) == [2, 3]
assert dict(d) == {"a": 2, "b": 3}
assert d == {"a": 2, "b": 3}
del d["a"]
assert dict(d) == {"b": 3}
d.update({"c": 4})
assert d.get("c") == 4 and d.get("q", 9) == 9
assert bool(d) and not bool(D())

doc = "tuple_subclass"
class T(tuple):
    pass

t = T((1, 2, 3))
assert len(t) == 3
assert t[1] == 2
assert list(t) == [1, 2, 3]
assert t == (1, 2, 3)
assert t != (1, 2)
assert repr(T((3, 4))) == "(3, 4)"

doc = "memoryview"
m = memoryview(b"abc")
assert len(m) == 3
assert m[0] == 97 and m[-1] == 99
assert list(m) == [97, 98, 99]
assert bytes(m) == b"abc"
assert m.tobytes() == b"abc"
assert m.tolist() == [97, 98, 99]
assert m.hex() == "616263"
assert m.format == "B" and m.itemsize == 1 and m.ndim == 1 and m.nbytes == 3
assert m.readonly is True
assert bytes(m[1:3]) == b"bc"
assert m == memoryview(b"abc") and m != memoryview(b"abd")
m.release()
ba = bytearray(b"xyz")
mv = memoryview(ba)
assert mv[1] == 121
assert mv.readonly is False

doc = "function_attrs"
def f():
    "doc"
    pass
assert f.__module__ == "__main__"
assert f.__doc__ == "doc"
f.__doc__ = "changed"
assert f.__doc__ == "changed"
assert f.__type_params__ == ()
f.__type_params__ = ()
f.__wrapped__ = 3
assert f.__wrapped__ == 3

doc = "finished"
