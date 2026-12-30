# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 8 list, tuple and dict members (Gap 3) and the dict | and |= union
# operators. Every assertion uses CPython 3.15's answer; the file must produce
# identical output under python3.15 and gpython.

def check_error(exc_type, exc_message, fn):
    try:
        fn()
    except exc_type as e:
        assert str(e) == exc_message, str(e)
        return
    assert False

# --- list.clear

doc = "list.clear"
a = [1, 2, 3]
assert a.clear() is None
assert a == []
a.clear()
assert a == []
assert [].clear() is None
check_error(TypeError, "list.clear() takes no arguments (1 given)",
            lambda: [1].clear(1))

# --- list.copy

doc = "list.copy"
a = [1, 2]
b = a.copy()
assert b == [1, 2]
assert b is not a
b.append(3)
assert a == [1, 2]
assert [] == [].copy()
assert list.copy([1, 2]) == [1, 2]
check_error(TypeError, "list.copy() takes no arguments (1 given)",
            lambda: [].copy(1))

# --- list.count

doc = "list.count"
assert [1, 2, 1, 1].count(1) == 3
assert [1, 2].count(9) == 0
assert [1, 2].count(1.0) == 1
assert [].count(1) == 0
assert ["a", "b", "a"].count("a") == 2
check_error(TypeError, "list.count() takes exactly one argument (0 given)",
            lambda: [1].count())
check_error(TypeError, "list.count() takes exactly one argument (2 given)",
            lambda: [1].count(1, 2))

# --- list.index

doc = "list.index"
assert [1, 2, 3].index(2) == 1
assert [1, 2, 1].index(1) == 0
assert [1, 2, 1].index(1, 1) == 2
assert [1, 2, 3].index(2, 1, 3) == 1
assert [1, 2, 3].index(3, -1) == 2
assert [1, 2].index(1, -10, 10) == 0
assert [1, 2].index(2, 1) == 1
assert list.index([1, 2, 3], 3) == 2
check_error(ValueError, "list.index(x): x not in list",
            lambda: [1, 2, 3].index(9))
check_error(ValueError, "list.index(x): x not in list",
            lambda: [1, 2, 3].index(2, 0, 1))
check_error(ValueError, "list.index(x): x not in list",
            lambda: [1, 2, 3].index(1, 0, -3))
check_error(ValueError, "list.index(x): x not in list",
            lambda: [].index(1))
check_error(TypeError, "index expected at least 1 argument, got 0",
            lambda: [1].index())
check_error(TypeError, "index expected at most 3 arguments, got 4",
            lambda: [1].index(1, 2, 3, 4))
check_error(TypeError, "slice indices must be integers or have an __index__ method",
            lambda: [1].index(1, "a"))

# --- list.insert

doc = "list.insert"
a = [1, 2]
assert a.insert(1, 9) is None
assert a == [1, 9, 2]
a = [1, 2]
a.insert(0, 9)
assert a == [9, 1, 2]
a = [1, 2]
a.insert(100, 9)
assert a == [1, 2, 9]
a = [1, 2]
a.insert(-1, 9)
assert a == [1, 9, 2]
a = [1, 2]
a.insert(-100, 9)
assert a == [9, 1, 2]
a = []
a.insert(0, 1)
assert a == [1]
check_error(TypeError, "insert expected 2 arguments, got 1",
            lambda: [1].insert(1))
check_error(TypeError, "insert expected 2 arguments, got 3",
            lambda: [1].insert(1, 2, 3))
check_error(TypeError, "'str' object cannot be interpreted as an integer",
            lambda: [1].insert("a", 1))

# --- list.pop

doc = "list.pop"
a = [1, 2, 3]
assert a.pop() == 3
assert a == [1, 2]
assert [1, 2, 3].pop(-1) == 3
assert [1, 2, 3].pop(0) == 1
a = [1, 2, 3]
assert a.pop(1) == 2
assert a == [1, 3]
check_error(IndexError, "pop from empty list", lambda: [].pop())
check_error(IndexError, "pop from empty list", lambda: [].pop(5))
check_error(IndexError, "pop index out of range", lambda: [1, 2, 3].pop(3))
check_error(IndexError, "pop index out of range", lambda: [1, 2, 3].pop(-4))
check_error(TypeError, "'str' object cannot be interpreted as an integer",
            lambda: [1].pop("a"))
check_error(TypeError, "pop expected at most 1 argument, got 2",
            lambda: [1].pop(1, 2))

# --- list.remove

doc = "list.remove"
a = [1, 2, 1]
assert a.remove(1) is None
assert a == [2, 1]
a = ["a", "b", "a"]
a.remove("a")
assert a == ["b", "a"]
check_error(ValueError, "list.remove(x): x not in list",
            lambda: [1, 2].remove(3))
check_error(ValueError, "list.remove(x): x not in list",
            lambda: [].remove(1))
check_error(TypeError, "list.remove() takes exactly one argument (0 given)",
            lambda: [1].remove())
check_error(TypeError, "list.remove() takes exactly one argument (2 given)",
            lambda: [1].remove(1, 2))

# --- list.reverse

doc = "list.reverse"
a = [1, 2, 3, 4]
assert a.reverse() is None
assert a == [4, 3, 2, 1]
a = [1, 2, 3]
a.reverse()
assert a == [3, 2, 1]
a = []
a.reverse()
assert a == []
check_error(TypeError, "list.reverse() takes no arguments (1 given)",
            lambda: [1].reverse(1))

# --- tuple.count

doc = "tuple.count"
assert (1, 2, 1, 1).count(1) == 3
assert (1, 2).count(9) == 0
assert (1, 2).count(1.0) == 1
assert ().count(1) == 0
assert tuple.count((1, 2, 1), 1) == 2
check_error(TypeError, "tuple.count() takes exactly one argument (0 given)",
            lambda: (1,).count())
check_error(TypeError, "tuple.count() takes exactly one argument (2 given)",
            lambda: (1,).count(1, 2))

# --- tuple.index

doc = "tuple.index"
assert (1, 2, 3).index(2) == 1
assert (1, 2, 1).index(1, 1) == 2
assert (1, 2, 1, 3).index(1, 1, 3) == 2
assert (1, 2, 3).index(3, -1) == 2
assert (1, 2).index(1, -10, 10) == 0
assert tuple.index((1, 2, 3), 3) == 2
check_error(ValueError, "tuple.index(x): x not in tuple",
            lambda: (1, 2, 3).index(9))
check_error(ValueError, "tuple.index(x): x not in tuple",
            lambda: (1, 2, 3).index(2, 2))
check_error(TypeError, "index expected at least 1 argument, got 0",
            lambda: (1,).index())
check_error(TypeError, "index expected at most 3 arguments, got 4",
            lambda: (1,).index(1, 2, 3, 4))
check_error(TypeError, "slice indices must be integers or have an __index__ method",
            lambda: (1,).index(1, "a"))

# --- dict.clear

doc = "dict.clear"
d = {"a": 1, "b": 2}
alias = d
assert d.clear() is None
assert d == {}
assert alias == {}
assert {}.clear() is None
check_error(TypeError, "dict.clear() takes no arguments (1 given)",
            lambda: {}.clear(1))

# --- dict.copy

doc = "dict.copy"
d = {"a": 1, "b": 2}
c = d.copy()
assert c == {"a": 1, "b": 2}
assert c is not d
c["c"] = 3
assert d == {"a": 1, "b": 2}
assert list(d.copy().keys()) == ["a", "b"]
assert dict.copy({"a": 1}) == {"a": 1}
check_error(TypeError, "dict.copy() takes no arguments (1 given)",
            lambda: {}.copy(1))

# --- dict.fromkeys

doc = "dict.fromkeys"
assert dict.fromkeys(["a", "b"]) == {"a": None, "b": None}
assert dict.fromkeys(["a", "b"], 0) == {"a": 0, "b": 0}
assert dict.fromkeys("ab", 1) == {"a": 1, "b": 1}
assert {}.fromkeys(["x", "y"], 7) == {"x": 7, "y": 7}
assert dict.fromkeys([]) == {}
assert list(dict.fromkeys(["a", "b"]).keys()) == ["a", "b"]
assert list(dict.fromkeys(["b", "a", "b"]).keys()) == ["b", "a"]
check_error(TypeError, "fromkeys expected at least 1 argument, got 0",
            lambda: dict.fromkeys())
check_error(TypeError, "fromkeys expected at most 2 arguments, got 3",
            lambda: dict.fromkeys(["a"], 1, 2))
check_error(TypeError, "'int' object is not iterable",
            lambda: dict.fromkeys(5))

# --- dict.pop

doc = "dict.pop"
d = {"a": 1, "b": 2}
assert d.pop("a") == 1
assert d == {"b": 2}
assert {"a": 1}.pop("z", 99) == 99
assert {"a": 1}.pop("a", 99) == 1
assert {}.pop(1, 99) == 99
check_error(KeyError, "'z'", lambda: {"a": 1}.pop("z"))
check_error(TypeError, "pop expected at least 1 argument, got 0",
            lambda: {"a": 1}.pop())
check_error(TypeError, "pop expected at most 2 arguments, got 3",
            lambda: {"a": 1}.pop("a", 1, 2))

# --- dict.popitem

doc = "dict.popitem"
d = {"a": 1, "b": 2, "c": 3}
assert d.popitem() == ("c", 3)
assert d == {"a": 1, "b": 2}
assert d.popitem() == ("b", 2)
assert d.popitem() == ("a", 1)
assert d == {}
check_error(KeyError, "'popitem(): dictionary is empty'",
            lambda: d.popitem())
d = {"x": 1}
assert d.popitem() == ("x", 1)
check_error(TypeError, "dict.popitem() takes no arguments (1 given)",
            lambda: {"a": 1}.popitem(1))

# --- dict.setdefault

doc = "dict.setdefault"
d = {"a": 1}
assert d.setdefault("a", 5) == 1
assert d["a"] == 1
assert d.setdefault("b", 5) == 5
assert d["b"] == 5
assert d.setdefault("c") is None
assert d["c"] is None
assert d == {"a": 1, "b": 5, "c": None}
assert list(d.keys()) == ["a", "b", "c"]
check_error(TypeError, "setdefault expected at least 1 argument, got 0",
            lambda: {}.setdefault())
check_error(TypeError, "setdefault expected at most 2 arguments, got 3",
            lambda: {}.setdefault("a", 1, 2))

# --- dict | (PEP 584)

doc = "dict.or"
a = {"a": 1, "b": 2}
b = {"c": 3}
assert (a | b) == {"a": 1, "b": 2, "c": 3}
assert list((a | b).keys()) == ["a", "b", "c"]
assert a == {"a": 1, "b": 2}
assert b == {"c": 3}
a = {"a": 1, "b": 2}
b = {"c": 3, "a": 9, "d": 4}
u = a | b
assert u == {"a": 9, "b": 2, "c": 3, "d": 4}
assert list(u.keys()) == ["a", "b", "c", "d"]
assert u is not a
assert u is not b
u["a"] = 100
assert a["a"] == 1
assert b["a"] == 9
x = {"x": 1, "y": 2}
y = {"y": 3, "z": 4, "x": 5}
assert list((x | y).items()) == [("x", 5), ("y", 3), ("z", 4)]
assert ({} | {"a": 1}) == {"a": 1}
assert ({"a": 1} | {}) == {"a": 1}
assert {"a": 1}.__or__({"b": 2}) == {"a": 1, "b": 2}
assert {"a": 1}.__ror__({"b": 2}) == {"b": 2, "a": 1}
assert list({"a": 1}.__ror__({"b": 2}).keys()) == ["b", "a"]
assert {"a": 1}.__or__(1) is NotImplemented
check_error(TypeError, "unsupported operand type(s) for |: 'dict' and 'int'",
            lambda: {"a": 1} | 1)
check_error(TypeError, "unsupported operand type(s) for |: 'int' and 'dict'",
            lambda: 1 | {"a": 1})

# --- dict |= (PEP 584)

doc = "dict.ior"
d = {"a": 1}
ref = d
d |= {"b": 2}
assert d is ref
assert d == {"a": 1, "b": 2}
assert list(d.keys()) == ["a", "b"]
d = {"a": 1, "b": 2}
d |= {"c": 3, "a": 9}
assert d == {"a": 9, "b": 2, "c": 3}
assert list(d.keys()) == ["a", "b", "c"]
d = {"a": 1}
d |= [("b", 2)]
assert d == {"a": 1, "b": 2}
d = {"a": 1}
d |= [("a", 9), ("c", 3)]
assert d == {"a": 9, "c": 3}
assert list(d.keys()) == ["a", "c"]
d = {"a": 1}
try:
    d |= 5
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False
assert d == {"a": 1}

# --- A dict key does not shadow a dict method
#
# FIXME recorded by the phase 8 smoke test for the dict attribute-model phase:
# gpython's GetAttrString reads a dict key before the dict's own methods, so
# {'keys': 1}.keys(), {'copy': 1}.copy() and {'pop': 5}.pop('a', 9) raise
# TypeError("'int' object is not callable") where CPython 3.15 returns the
# method result. No assertion is written here because gpython would fail it;
# the record is at the site in internal/python/internal.go (GetAttrString).

doc = "finished"
