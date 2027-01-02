# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential checks for the phase 59 prerequisites: percent mapping keys,
# dict construction from pairs, repr validation, format(), object reduction
# state, bytearray.copy, tuple subclass ordering and loop exception
# propagation.

doc = "dict_pairs"
assert dict(zip([1, 2, 3], [4, 5, 6])) == {1: 4, 2: 5, 3: 6}
assert dict([(1, 2), (3, 4)]) == {1: 2, 3: 4}
assert dict([['a', 1]]) == {'a': 1}
try:
    dict([(1, 2, 3)])
except ValueError as e:
    assert "has length 3; 2 is required" in str(e), str(e)
else:
    assert False, "three-element pair accepted"

doc = "percent_mapping"
assert '%(a)s' % {'a': 1} == '1'
assert '%(a)s %(b)r' % {'a': 'x', 'b': 'y'} == "x 'y'"
assert '%(a)010.2f' % {'a': 3.14159} == '0000003.14'
assert '%s %(a)s' % {'a': 1} == "{'a': 1} 1"
assert 'abc' % {} == 'abc'
assert '%%(a)s' % {'a': 1} == '%(a)s'
try:
    '%(a)s %s' % {'a': 1}
except ValueError as e:
    assert "format requires a parenthesised mapping key at position 6" in str(e), str(e)
else:
    assert False, "mixed mapping and positional accepted"
try:
    '%(a)s' % (1,)
except TypeError as e:
    assert "format requires a mapping, not tuple" in str(e), str(e)
else:
    assert False, "tuple accepted for mapping key"
try:
    '%(missing)s' % {'a': 1}
except KeyError:
    pass
else:
    assert False, "missing mapping key accepted"
assert '%*.*f' % (8, 2, 3.14159) == '    3.14'
assert '%.*f' % (1, 3.14159) == '3.1'

doc = "repr_and_format"
class BadRepr:
    def __repr__(self):
        return 1
try:
    repr(BadRepr())
except TypeError as e:
    assert "BadRepr.__repr__() must return a str, not int" in str(e), str(e)
else:
    assert False, "repr returned a non-str"
assert format(42) == '42'
assert format(255, '#x') == '0xff'
assert format('hi', '>4') == '  hi'
assert format(3.5, '.1f') == '3.5'
try:
    format(1, 2)
except TypeError as e:
    assert "format() argument 2 must be str, not int" in str(e), str(e)
else:
    assert False, "format accepted non-str spec"
class Custom:
    def __format__(self, spec):
        return 'C[' + spec + ']'
assert format(Custom(), 'x') == 'C[x]'

doc = "reduce_and_getstate"
class C:
    def __init__(self, x=1):
        self.x = x
assert C(5).__getstate__() == {'x': 5}
class Empty:
    pass
assert Empty().__getstate__() is None
rv = C(5).__reduce_ex__(2)
assert len(rv) == 5 and callable(rv[0]) and rv[1] == (C,) and rv[2] == {'x': 5}
assert rv[3] is None and rv[4] is None
assert C(5).__reduce_ex__(0)[1] == (C, object, None)
fn0, args0, state0 = C(5).__reduce_ex__(0)
c0 = fn0(*args0)
c0.__dict__.update(state0)
assert c0.x == 5
import copy
c = C(5)
c2 = copy.copy(c)
assert type(c2) is C and c2.x == 5 and c2 is not c
c3 = copy.deepcopy(c)
assert type(c3) is C and c3.x == 5 and c3 is not c
class D:
    def __init__(self, x):
        self.x = x
d2 = copy.deepcopy(D(9))
assert type(d2) is D and d2.x == 9
try:
    copy.copy(__import__('copy'))
except TypeError as e:
    assert "cannot pickle 'module' object" in str(e), str(e)
else:
    assert False, "copy of a module succeeded"

doc = "bytearray_and_tuple"
ba = bytearray(b'abc')
ba2 = ba.copy()
assert ba2 == ba and ba2 is not ba
assert bytearray.copy(ba) == ba
class L(tuple):
    pass
l = L((1, 2))
assert l == (1, 2) and (1, 2) == l
assert l < L((2, 1)) and l <= (1, 2) and l > (0,) and l >= (1, 2)
assert not (l < (1, 2)) and l != (1, 3)
assert sorted([L((3,)), L((1,)), L((2,))]) == [(1,), (2,), (3,)]

doc = "loop_errors"
class Boom:
    def __iter__(self):
        return self
    def __next__(self):
        raise ValueError('boom')
try:
    for item in Boom():
        pass
except ValueError as e:
    assert str(e) == 'boom'
else:
    assert False, "for loop swallowed ValueError"
try:
    [item for item in Boom()]
except ValueError:
    pass
else:
    assert False, "list comprehension swallowed ValueError"
seen = []
for item in [1, 2, 3]:
    seen.append(item)
assert seen == [1, 2, 3]

doc = "finished"
