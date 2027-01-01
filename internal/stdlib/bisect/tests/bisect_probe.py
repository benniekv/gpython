# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _bisect and bisect (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import _bisect
import bisect

print(sorted(n for n in dir(_bisect) if not n.startswith('__')))
print(sorted(n for n in dir(bisect) if not n.startswith('__')))
data = [1, 2, 2, 4, 8]
print(_bisect.bisect_left(data, 2), _bisect.bisect_right(data, 2))
print(_bisect.bisect_left(data, 3), _bisect.bisect_right(data, 3))
print(_bisect.bisect_left(data, 0), _bisect.bisect_right(data, 9))
print(_bisect.bisect_left(data, 2, 2), _bisect.bisect_right(data, 2, 0, 3))
print(_bisect.bisect_left([1, 2, 3], 2, key=lambda v: -v),
      _bisect.bisect_left([1, 2, 3], -2, key=lambda v: -v))
a = [1, 3, 5]
_bisect.insort_left(a, 3)
_bisect.insort_right(a, 3)
print(a)
b = [1, 3]
_bisect.insort_right(b, 2, key=lambda v: v)
print(b)

def show(label, fn):
    try:
        print(label, '->', repr(fn()))
    except Exception as exc:
        print(label, 'ERR', type(exc).__name__, repr(str(exc)))

show('lo negative', lambda: _bisect.bisect_left([1, 2], 1, -1))
show('hi negative', lambda: _bisect.bisect_right([1, 2], 1, 0, -1))
show('empty', lambda: _bisect.bisect_left([], 1))
print(bisect.bisect_left(data, 2), bisect.bisect_right(data, 2))
print(bisect.bisect is bisect.bisect_right, bisect.insort is bisect.insort_right)
b2 = [1, 2, 3]
bisect.insort(b2, 2)
print(b2)
