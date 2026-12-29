# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""PEP 448 general unpacking tests."""

from libtest import assertRaisesText

doc = "calls"


def f(*args, **kwargs):
    return args, kwargs


class Mapping:
    def keys(self):
        return ['a', 'b']

    def __getitem__(self, key):
        return {'a': 1, 'b': 2}[key]


class NoKeys:
    pass


class BadKeys:
    def keys(self):
        return 3


def one(a):
    return a


assert f(1, 2) == ((1, 2), {})
assert f(1, *[2, 3], *[4]) == ((1, 2, 3, 4), {})
assert f(*[], **{}) == ((), {})
assert f(**{'a': 1}, **{'b': 2}) == ((), {'a': 1, 'b': 2})
assert f(1, *[2, 3], x=4, **{'y': 5}) == ((1, 2, 3), {'x': 4, 'y': 5})
assert f(x=1, *[2], y=3) == ((2,), {'x': 1, 'y': 3})
assert f(**Mapping()) == ((), {'a': 1, 'b': 2})
assert f(*'ab') == (('a', 'b'), {})
assert f(**{'a': 1}, b=2) == ((), {'a': 1, 'b': 2})
assert f(a=1, **{'b': 2}) == ((), {'a': 1, 'b': 2})

doc = "displays"
assert [*[1, 2], 3] == [1, 2, 3]
assert [0, *[1, 2], *[3, 4], 5] == [0, 1, 2, 3, 4, 5]
assert (*[1, 2], 3) == (1, 2, 3)
assert {*[1, 2], *[2, 3]} == {1, 2, 3}
assert {*'ab'} == {'a', 'b'}
assert {**{'a': 1}, 'b': 2, **{'a': 3}} == {'a': 3, 'b': 2}
assert {**Mapping()} == {'a': 1, 'b': 2}

doc = "assignment"
a = [*[1, 2], 3]
assert a == [1, 2, 3]
[*x, y] = [1, 2, 3]
assert x == [1, 2] and y == 3
(*p, q) = (4, 5)
assert p == [4] and q == 5
m, n, *rest = [1, 2, 3, 4]
assert rest == [3, 4]

doc = "class"


class Base:
    pass


class Child(*[Base], **{}):
    marker = 7


assert Child.marker == 7

doc = "subscript"


class Box:
    def __getitem__(self, key):
        return key

    def __setitem__(self, key, value):
        self.key = key
        self.value = value


b = Box()
assert b[*[1, 2]] == (1, 2)
assert b[1, *[2, 3]] == (1, 2, 3)
assert b[*[1], *[2]] == (1, 2)
assert b[*[]] == ()
b[*[1, 2]] = 5
assert b.key == (1, 2) and b.value == 5

doc = "errors"
assertRaisesText(TypeError, "Value after * must be an iterable, not int",
                 lambda: f(*1))
assertRaisesText(TypeError, "Value after * must be an iterable, not int",
                 lambda: [*1])
assertRaisesText(TypeError, "Value after * must be an iterable, not int",
                 lambda: (*1,))
assertRaisesText(TypeError, "'int' object is not iterable", lambda: {*1})
assertRaisesText(TypeError, "'int' object is not a mapping", lambda: {**1})
assertRaisesText(TypeError, "Value after ** must be a mapping, not str",
                 lambda: f(**'x'))
assertRaisesText(TypeError, "got multiple values for keyword argument 'a'",
                 lambda: f(**{'a': 1}, a=2))
assertRaisesText(TypeError, "got multiple values for keyword argument 'a'",
                 lambda: f(**{'a': 1}, **{'a': 2}))
assertRaisesText(TypeError, "Value after ** must be a mapping, not NoKeys",
                 lambda: f(**NoKeys()))
assertRaisesText(TypeError, "'NoKeys' object is not a mapping",
                 lambda: {**NoKeys()})
assertRaisesText(TypeError, "BadKeys.keys() must return an iterable, not int",
                 lambda: f(**BadKeys()))
assertRaisesText(TypeError, "one() takes 1 positional argument but 2 were given",
                 lambda: one(*[1, 2]))

doc = "finished"
