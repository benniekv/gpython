# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 9 set and frozenset members (Gap 3). Every assertion uses CPython
# 3.15's answer; the file must produce identical output under python3.15 and
# gpython. Results are printed as sorted lists so the output does not depend on
# set iteration order (CPython's set repr order is not insertion order).

def check_error(exc_type, exc_message, fn):
    try:
        fn()
    except exc_type as e:
        assert str(e) == exc_message, str(e)
        return
    assert False

# --- set.clear

doc = "set.clear"
s = {1, 2, 3}
assert s.clear() is None
assert s == set()
s.clear()
assert s == set()
assert {1}.clear() is None
check_error(TypeError, "set.clear() takes no arguments (1 given)",
            lambda: {1}.clear(1))
check_error(TypeError, "set.clear() takes no keyword arguments",
            lambda: {1}.clear(x=1))

# --- set.copy

doc = "set.copy"
a = {1, 2}
b = a.copy()
assert b == {1, 2}
assert b is not a
b.add(3)
assert a == {1, 2}
assert set().copy() == set()
assert set.copy({1, 2}) == {1, 2}
check_error(TypeError, "set.copy() takes no arguments (1 given)",
            lambda: {1}.copy(1))
check_error(TypeError, "set.copy() takes no keyword arguments",
            lambda: {1}.copy(x=1))

# --- set.difference

doc = "set.difference"
assert {1, 2, 3}.difference([2]) == {1, 3}
assert {1, 2, 3}.difference((2, 3)) == {1}
assert {"a", "b"}.difference("ab") == set()
assert {"a", "b"}.difference({"b": 9}) == {"a"}
assert {1, 2}.difference(x for x in [1]) == {2}
assert {1, 2, 3, 4}.difference([1], [2]) == {3, 4}
d = {1, 2}.difference()
assert d == {1, 2}
assert d is not {1, 2}
assert type(d).__name__ == "set"
print("difference", sorted(list({1, 2, 3}.difference([2]))))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.difference(5))

# --- set.difference_update

doc = "set.difference_update"
s = {1, 2, 3}
assert s.difference_update([1]) is None
assert s == {2, 3}
s.difference_update((2,), [3])
assert s == set()
s = {1, 2}
assert s.difference_update() is None
assert s == {1, 2}
s = {1, 2}
assert s.difference_update({"a": 1, "b": 2}) is None
assert s == {1, 2}
s = {1, 2}
try:
    s.difference_update([1], 5)
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False
assert s == {2}
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.difference_update(5))
check_error(TypeError, "set.difference_update() takes no keyword arguments",
            lambda: {1}.difference_update(x=1))

# --- set.discard

doc = "set.discard"
s = {1, 2}
assert s.discard(1) is None
assert s == {2}
assert s.discard(9) is None
assert s == {2}
assert {1}.discard(5) is None
assert set().discard(1) is None
check_error(TypeError, "set.discard() takes exactly one argument (0 given)",
            lambda: {1}.discard())
check_error(TypeError, "set.discard() takes exactly one argument (2 given)",
            lambda: {1}.discard(1, 2))
check_error(TypeError, "set.discard() takes no keyword arguments",
            lambda: {1}.discard(x=1))

# --- set.intersection

doc = "set.intersection"
assert {1, 2, 3}.intersection([2, 3]) == {2, 3}
assert {1, 2, 3}.intersection((2,)) == {2}
assert {"a", "b"}.intersection("ab") == {"a", "b"}
assert {"a", "b"}.intersection({"b": 9}) == {"b"}
assert {1, 2}.intersection(x for x in [2, 3]) == {2}
assert {1, 2, 3}.intersection([1, 2], [2, 3]) == {2}
assert {1, 2}.intersection([]) == set()
i = {1, 2}.intersection()
assert i == {1, 2}
assert i is not {1, 2}
assert type(i).__name__ == "set"
print("intersection", sorted(list({1, 2, 3}.intersection([2, 3]))))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.intersection(5))

# --- set.intersection_update

doc = "set.intersection_update"
s = {1, 2, 3}
assert s.intersection_update([1, 2], [2]) is None
assert s == {2}
s = {1, 2}
assert s.intersection_update() is None
assert s == {1, 2}
s = {1, 2}
s.intersection_update([])
assert s == set()
s = {1, 2, 3}
try:
    s.intersection_update([1, 2], 5)
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False
assert s == {1, 2, 3}
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.intersection_update(5))
check_error(TypeError, "set.intersection_update() takes no keyword arguments",
            lambda: {1}.intersection_update(x=1))

# --- set.isdisjoint

doc = "set.isdisjoint"
assert {1, 2}.isdisjoint([3, 4]) is True
assert {1, 2}.isdisjoint([2, 3]) is False
assert {1, 2}.isdisjoint((3,)) is True
assert {"a"}.isdisjoint("bc") is True
assert {"a"}.isdisjoint("ab") is False
assert {"a"}.isdisjoint({"b": 1}) is True
assert {1, 2}.isdisjoint(x for x in [3]) is True
assert set().isdisjoint([1]) is True
assert {1}.isdisjoint({2}) is True
check_error(TypeError, "set.isdisjoint() takes exactly one argument (0 given)",
            lambda: {1}.isdisjoint())
check_error(TypeError, "set.isdisjoint() takes exactly one argument (2 given)",
            lambda: {1}.isdisjoint([1], [2]))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.isdisjoint(5))
check_error(TypeError, "set.isdisjoint() takes no keyword arguments",
            lambda: {1}.isdisjoint(x=1))

# --- set.issubset

doc = "set.issubset"
assert {1, 2}.issubset([1, 2, 3]) is True
assert {1, 2}.issubset([1]) is False
assert {1, 2}.issubset((1, 2)) is True
assert {"a"}.issubset("ab") is True
assert {"a", "c"}.issubset("ab") is False
assert {"a"}.issubset({"a": 1}) is True
assert {1, 2}.issubset(x for x in [1, 2]) is True
assert set().issubset([]) is True
assert {1, 2}.issubset({1, 2}) is True
check_error(TypeError, "set.issubset() takes exactly one argument (0 given)",
            lambda: {1}.issubset())
check_error(TypeError, "set.issubset() takes exactly one argument (2 given)",
            lambda: {1}.issubset([1], [2]))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.issubset(5))
check_error(TypeError, "set.issubset() takes no keyword arguments",
            lambda: {1}.issubset(x=1))

# --- set.issuperset

doc = "set.issuperset"
assert {1, 2, 3}.issuperset([1, 2]) is True
assert {1, 2}.issuperset([1, 3]) is False
assert {1, 2}.issuperset((1, 2)) is True
assert {"a", "b"}.issuperset("ab") is True
assert {"a"}.issuperset("ab") is False
assert {"a"}.issuperset({"a": 1}) is True
assert {1, 2}.issuperset(x for x in [1]) is True
assert set().issuperset([]) is True
assert {1, 2}.issuperset({1, 2}) is True
check_error(TypeError, "set.issuperset() takes exactly one argument (0 given)",
            lambda: {1}.issuperset())
check_error(TypeError, "set.issuperset() takes exactly one argument (2 given)",
            lambda: {1}.issuperset([1], [2]))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.issuperset(5))
check_error(TypeError, "set.issuperset() takes no keyword arguments",
            lambda: {1}.issuperset(x=1))

# --- set.pop

doc = "set.pop"
assert {7}.pop() == 7
s = {1, 2, 3}
v = s.pop()
assert v in {1, 2, 3}
assert len(s) == 2
assert v not in s
check_error(KeyError, "'pop from an empty set'", lambda: set().pop())
check_error(TypeError, "set.pop() takes no arguments (1 given)",
            lambda: {1}.pop(1))
check_error(TypeError, "set.pop() takes no keyword arguments",
            lambda: {1}.pop(x=1))

# --- set.remove

doc = "set.remove"
s = {1, 2}
assert s.remove(1) is None
assert s == {2}
assert {"a", "b"}.remove("b") is None
check_error(KeyError, "2", lambda: {1}.remove(2))
check_error(KeyError, "'b'", lambda: {"a"}.remove("b"))
check_error(TypeError, "set.remove() takes exactly one argument (0 given)",
            lambda: {1}.remove())
check_error(TypeError, "set.remove() takes exactly one argument (2 given)",
            lambda: {1}.remove(1, 2))
check_error(TypeError, "set.remove() takes no keyword arguments",
            lambda: {1}.remove(x=1))

# --- set.symmetric_difference

doc = "set.symmetric_difference"
assert {1, 2}.symmetric_difference([2, 3]) == {1, 3}
assert {1, 2}.symmetric_difference((2,)) == {1}
assert {1, 2}.symmetric_difference([2, 2, 3]) == {1, 3}
assert {"a", "b"}.symmetric_difference("bc") == {"a", "c"}
assert {"a"}.symmetric_difference({"a": 1, "b": 2}) == {"b"}
assert {1, 2}.symmetric_difference(x for x in [2, 3]) == {1, 3}
r = {1, 2}.symmetric_difference([2, 3])
assert type(r).__name__ == "set"
print("symmetric_difference", sorted(list(r)))
check_error(TypeError,
            "set.symmetric_difference() takes exactly one argument (0 given)",
            lambda: {1}.symmetric_difference())
check_error(TypeError,
            "set.symmetric_difference() takes exactly one argument (2 given)",
            lambda: {1}.symmetric_difference([1], [2]))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.symmetric_difference(5))
check_error(TypeError, "set.symmetric_difference() takes no keyword arguments",
            lambda: {1}.symmetric_difference(x=1))

# --- set.symmetric_difference_update

doc = "set.symmetric_difference_update"
s = {1, 2}
assert s.symmetric_difference_update([2, 3]) is None
assert s == {1, 3}
s.symmetric_difference_update([3, 3])
assert s == {1}
s = {1, 2}
s.symmetric_difference_update((1,))
assert s == {2}
s = {"a"}
s.symmetric_difference_update("bc")
assert s == {"a", "b", "c"}
s = {1, 2}
try:
    s.symmetric_difference_update(5)
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False
assert s == {1, 2}
check_error(TypeError,
            "set.symmetric_difference_update() takes exactly one argument (0 given)",
            lambda: {1}.symmetric_difference_update())
check_error(TypeError,
            "set.symmetric_difference_update() takes exactly one argument (2 given)",
            lambda: {1}.symmetric_difference_update([1], [2]))
check_error(TypeError,
            "set.symmetric_difference_update() takes no keyword arguments",
            lambda: {1}.symmetric_difference_update(x=1))

# --- set.union

doc = "set.union"
assert {1, 2}.union([3]) == {1, 2, 3}
assert {1, 2}.union((3,)) == {1, 2, 3}
assert {"a"}.union("bc") == {"a", "b", "c"}
assert {"a"}.union({"b": 9}) == {"a", "b"}
assert {1}.union(x for x in [2, 3]) == {1, 2, 3}
assert {1}.union([2], [3]) == {1, 2, 3}
assert {1}.union([1], [1]) == {1}
u = {1, 2}.union()
assert u == {1, 2}
assert u is not {1, 2}
assert type(u).__name__ == "set"
print("union", sorted(list({1}.union([2], [3]))))
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.union(5))

# --- set.update

doc = "set.update"
s = {1}
assert s.update([2], [3]) is None
assert s == {1, 2, 3}
s = {"a"}
assert s.update("bc") is None
assert s == {"a", "b", "c"}
s = {"a"}
assert s.update({"b": 1}) is None
assert s == {"a", "b"}
s = {1}
assert s.update(x for x in [2]) is None
assert s == {1, 2}
s = {1, 2}
assert s.update() is None
assert s == {1, 2}
s = {1}
try:
    s.update([2], 5)
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False
assert s == {1, 2}
check_error(TypeError, "'int' object is not iterable",
            lambda: {1}.update(5))
check_error(TypeError, "set.update() takes no keyword arguments",
            lambda: {1}.update(x=1))

# --- unbound (type) calls

doc = "set.unbound"
assert set.copy({1, 2}) == {1, 2}
assert set.union({1}, [2]) == {1, 2}
assert set.add({1}, 2) is None
check_error(TypeError, "unbound method set.copy() needs an argument",
            lambda: set.copy())
check_error(TypeError,
            "descriptor 'copy' for 'set' objects doesn't apply to a 'list' object",
            lambda: set.copy([1]))

# --- frozenset

doc = "frozenset.basics"
f = frozenset([1, 2])
assert type(f).__name__ == "frozenset"
assert len(f) == 2
assert 1 in f
assert sorted(list(frozenset())) == []
assert sorted(list(frozenset("ab"))) == ["a", "b"]
assert f == frozenset([2, 1])

doc = "frozenset.copy"
c = f.copy()
assert c is f
assert type(c).__name__ == "frozenset"
assert frozenset.copy(f) is f
check_error(TypeError, "frozenset.copy() takes no arguments (1 given)",
            lambda: f.copy(1))
check_error(TypeError, "frozenset.copy() takes no keyword arguments",
            lambda: f.copy(x=1))

doc = "frozenset.difference"
r = f.difference([2])
assert r == frozenset([1])
assert type(r).__name__ == "frozenset"
assert f.difference((2,)) == frozenset([1])
assert frozenset(["a"]).difference("ab") == frozenset()
assert frozenset(["a", "b"]).difference({"b": 9}) == frozenset(["a"])
assert frozenset([1, 2]).difference(x for x in [1]) == frozenset([2])
assert frozenset([1, 2, 3]).difference([1], [2]) == frozenset([3])
assert f.difference() == f
assert type(f.difference()).__name__ == "frozenset"
print("frozenset.difference", sorted(list(r)))
check_error(TypeError, "'int' object is not iterable",
            lambda: f.difference(5))

doc = "frozenset.intersection"
r = f.intersection([2, 3])
assert r == frozenset([2])
assert type(r).__name__ == "frozenset"
assert f.intersection((2,)) == frozenset([2])
assert frozenset(["a", "b"]).intersection("ab") == frozenset(["a", "b"])
assert frozenset(["a"]).intersection({"a": 1}) == frozenset(["a"])
assert frozenset([1, 2]).intersection(x for x in [2]) == frozenset([2])
assert frozenset([1, 2, 3]).intersection([1, 2], [2]) == frozenset([2])
assert f.intersection() == f
assert type(f.intersection()).__name__ == "frozenset"
print("frozenset.intersection", sorted(list(r)))
check_error(TypeError, "'int' object is not iterable",
            lambda: f.intersection(5))

doc = "frozenset.isdisjoint"
assert f.isdisjoint([3]) is True
assert f.isdisjoint([2]) is False
assert f.isdisjoint((3,)) is True
assert frozenset(["a"]).isdisjoint("bc") is True
assert frozenset(["a"]).isdisjoint("ab") is False
assert frozenset(["a"]).isdisjoint({"b": 1}) is True
assert frozenset([1]).isdisjoint(x for x in [2]) is True
assert frozenset().isdisjoint([1]) is True
check_error(TypeError,
            "frozenset.isdisjoint() takes exactly one argument (0 given)",
            lambda: f.isdisjoint())
check_error(TypeError, "'int' object is not iterable",
            lambda: f.isdisjoint(5))
check_error(TypeError, "frozenset.isdisjoint() takes no keyword arguments",
            lambda: f.isdisjoint(x=1))

doc = "frozenset.issubset"
assert f.issubset([1, 2, 3]) is True
assert f.issubset([1]) is False
assert f.issubset((1, 2)) is True
assert frozenset(["a"]).issubset("ab") is True
assert frozenset(["a"]).issubset({"a": 1}) is True
assert frozenset([1]).issubset(x for x in [1, 2]) is True
assert frozenset().issubset([]) is True
assert f.issubset(frozenset([1, 2])) is True
check_error(TypeError, "frozenset.issubset() takes exactly one argument (0 given)",
            lambda: f.issubset())
check_error(TypeError, "'int' object is not iterable",
            lambda: f.issubset(5))
check_error(TypeError, "frozenset.issubset() takes no keyword arguments",
            lambda: f.issubset(x=1))

doc = "frozenset.issuperset"
assert f.issuperset([1]) is True
assert f.issuperset([1, 3]) is False
assert f.issuperset((1, 2)) is True
assert frozenset(["a", "b"]).issuperset("ab") is True
assert frozenset(["a"]).issuperset({"a": 1}) is True
assert frozenset([1, 2]).issuperset(x for x in [1]) is True
assert frozenset().issuperset([]) is True
assert f.issuperset(frozenset([1])) is True
check_error(TypeError, "frozenset.issuperset() takes exactly one argument (0 given)",
            lambda: f.issuperset())
check_error(TypeError, "'int' object is not iterable",
            lambda: f.issuperset(5))
check_error(TypeError, "frozenset.issuperset() takes no keyword arguments",
            lambda: f.issuperset(x=1))

doc = "frozenset.symmetric_difference"
r = f.symmetric_difference([2, 3])
assert r == frozenset([1, 3])
assert type(r).__name__ == "frozenset"
assert f.symmetric_difference((2,)) == frozenset([1])
assert f.symmetric_difference([2, 2, 3]) == frozenset([1, 3])
assert frozenset(["a"]).symmetric_difference("ab") == frozenset(["b"])
assert frozenset(["a"]).symmetric_difference({"a": 1, "b": 2}) == frozenset(["b"])
assert frozenset([1]).symmetric_difference(x for x in [2]) == frozenset([1, 2])
print("frozenset.symmetric_difference", sorted(list(r)))
check_error(TypeError,
            "frozenset.symmetric_difference() takes exactly one argument (0 given)",
            lambda: f.symmetric_difference())
check_error(TypeError,
            "frozenset.symmetric_difference() takes exactly one argument (2 given)",
            lambda: f.symmetric_difference([1], [2]))
check_error(TypeError, "'int' object is not iterable",
            lambda: f.symmetric_difference(5))
check_error(TypeError, "frozenset.symmetric_difference() takes no keyword arguments",
            lambda: f.symmetric_difference(x=1))

doc = "frozenset.union"
r = f.union([3])
assert r == frozenset([1, 2, 3])
assert type(r).__name__ == "frozenset"
assert f.union((3,)) == frozenset([1, 2, 3])
assert frozenset(["a"]).union("bc") == frozenset(["a", "b", "c"])
assert frozenset(["a"]).union({"b": 9}) == frozenset(["a", "b"])
assert frozenset([1]).union(x for x in [2]) == frozenset([1, 2])
assert frozenset([1]).union([2], [3]) == frozenset([1, 2, 3])
assert f.union() == f
assert type(f.union()).__name__ == "frozenset"
print("frozenset.union", sorted(list(r)))
check_error(TypeError, "'int' object is not iterable",
            lambda: f.union(5))

doc = "frozenset.unbound"
assert frozenset.union(f, [3]) == frozenset([1, 2, 3])
assert frozenset.copy(f) is f
check_error(TypeError, "unbound method frozenset.copy() needs an argument",
            lambda: frozenset.copy())
check_error(TypeError,
            "descriptor 'copy' for 'frozenset' objects doesn't apply to a 'set' object",
            lambda: frozenset.copy({1}))

# --- The mutating set methods are absent from frozenset

doc = "frozenset.mutators-absent"
for name in ["add", "clear", "difference_update", "discard", "intersection_update",
             "pop", "remove", "symmetric_difference_update", "update"]:
    assert not hasattr(f, name), name

# --- mixed set/frozenset equality and operators

doc = "mixed-operands"
assert {1, 2} == frozenset([1, 2])
assert frozenset([1, 2]) == {1, 2}
assert {1, 2} != frozenset([1, 3])
assert sorted(list({1} | frozenset([2]))) == [1, 2]
assert sorted(list(frozenset([1]) | {2})) == [1, 2]
assert type({1} | frozenset([2])).__name__ == "set"
assert type(frozenset([1]) | {2}).__name__ == "frozenset"
assert sorted(list({1, 2} & frozenset([2]))) == [2]
assert sorted(list({1, 2} - frozenset([2]))) == [1]
assert sorted(list({1} ^ frozenset([2]))) == [1, 2]
assert type(frozenset([1, 2]) & {2}).__name__ == "frozenset"
check_error(TypeError, "unsupported operand type(s) for |: 'set' and 'list'",
            lambda: {1} | [2])
check_error(TypeError, "unsupported operand type(s) for &: 'set' and 'list'",
            lambda: {1} & [2])
check_error(TypeError, "unsupported operand type(s) for -: 'set' and 'list'",
            lambda: {1} - [2])
check_error(TypeError, "unsupported operand type(s) for ^: 'set' and 'list'",
            lambda: {1} ^ [2])
check_error(TypeError, "unsupported operand type(s) for |: 'frozenset' and 'list'",
            lambda: frozenset([1]) | [2])

doc = "finished"
