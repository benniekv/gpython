# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import copy

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('all', sorted(copy.__all__))
show('error', lambda: (copy.Error is copy.error, issubclass(copy.Error, Exception)))
for v in [1, 1.5, 'abc', b'abc', (1, 2), frozenset([1]), None, True, range(3), object()]:
    show('copy_atomic_%s' % type(v).__name__, lambda v=v: copy.copy(v) is v)
show('copy_list', lambda: (lambda a: (copy.copy(a), copy.copy(a) is a, copy.copy(a)[0] is a[0]))([1, 2]))
show('copy_dict', lambda: (lambda a: (copy.copy(a), copy.copy(a) is a))({'a': 1, 'b': 2}))
show('copy_set', lambda: (lambda a: (sorted(copy.copy(a)), copy.copy(a) is a))({1, 2}))
show('copy_bytearray', lambda: (lambda a: (copy.copy(a), copy.copy(a) is a))(bytearray(b'abc')))
show('deep_list', lambda: copy.deepcopy([[1, 2], [3]]))
a = [1, 2]
a.append(a)
show('deep_recursive', lambda: (lambda r: (r[0], r[2] is r))(copy.deepcopy(a)))
d = {'x': [1, 2], 'y': {'z': 3}}
show('deep_dict', lambda: copy.deepcopy(d))
show('deep_tuple', lambda: copy.deepcopy(([1, 2], {'a': 3})))
class C:
    def __init__(self, x=1):
        self.x = x
    def __eq__(self, o):
        return type(o) is type(self) and o.x == self.x
    def __repr__(self):
        return 'C(%r)' % self.x
show('copy_class', lambda: copy.copy(C(5)))
show('deep_class', lambda: copy.deepcopy(C(5)))
class CC:
    def __init__(self, x):
        self.x = x
    def __copy__(self):
        return CC(self.x + 10)
    def __deepcopy__(self, memo):
        return CC(self.x + 100)
    def __repr__(self):
        return 'CC(%r)' % self.x
show('copy_custom', lambda: copy.copy(CC(1)))
show('deepcopy_custom', lambda: copy.deepcopy(CC(1)))
show('copy_getstate', lambda: C(7).__getstate__())
show('copy_empty_getstate', lambda: C().__getstate__())
class R:
    def __init__(self, a, b):
        self.a = a
        self.b = b
    def __replace__(self, **kw):
        return R(kw.get('a', self.a), kw.get('b', self.b))
    def __repr__(self):
        return 'R(%r, %r)' % (self.a, self.b)
show('replace', lambda: copy.replace(R(1, 2), b=9))
show('replace_bad', lambda: copy.replace(1, a=2))
show('copy_module', lambda: (lambda m: copy.copy(m) is m)(__import__('copy')))
show('copytree', lambda: copy.deepcopy([{'k': [1, 2]}, {'j': (3, 4)}]))
