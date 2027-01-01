# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Tests the phase 58 pulled-forward pytypes prerequisites.
from libtest import assertRaises, assertRaisesText
from collections import defaultdict

doc = "bytearray.translate"
b = bytearray(b'abc')
assert b.translate(bytes(range(256))) == b'abc'
assert b.translate(None) == b'abc'
assert b.translate(None, delete=b'b') == b'ac'
assertRaises(ValueError, b.translate, b'x')

doc = "int bytes-like"
assert int(bytearray(b'101'), 2) == 5
assert int(b'101', 2) == 5

doc = "bytes.translate None"
assert b'abcdef'.translate(None, delete=b'ace') == b'bdf'

doc = "complex strings"
assert complex('1') == 1 + 0j
assert complex('1+2j') == 1 + 2j
assert complex('(3-4j)') == 3 - 4j
assertRaises(ValueError, complex, 'abc')

doc = "dict keys subtraction"
assert ({'a': 1, 'b': 2}.keys() - ['a']) == {'b'}
assert list({'a': 1}.keys()) == ['a']

doc = "BaseException init"
class X(ValueError):
    def __init__(self, msg):
        ValueError.__init__(self, msg)
e = X('boom')
assert e.args == ('boom',), e.args
assert str(e) == 'boom', str(e)

doc = "list over Python iterator"
class It:
    def __init__(self):
        self.i = 0
    def __iter__(self):
        return self
    def __next__(self):
        self.i += 1
        if self.i > 2:
            raise StopIteration
        return self.i
assert list(It()) == [1, 2]

doc = "defaultdict items"
d = defaultdict(int)
d['a'] = 1
assert list(d.items()) == [('a', 1)], list(d.items())

doc = "float spelling and hash"
assert repr(float('nan')) == 'nan'
assert repr(float('inf')) == 'inf'
assert repr(-0.0) == '-0.0'
assert hash(1.0) == hash(1)
assert {1: 'x'}[1.0] == 'x'

doc = "finished"
