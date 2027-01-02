# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import reprlib

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

show('repr_str', lambda: reprlib.repr('x' * 100))
show('repr_list', lambda: reprlib.repr(list(range(50))))
show('repr_dict', lambda: reprlib.repr({i: i for i in range(20)}))
show('repr_tuple', lambda: reprlib.repr(tuple(range(20))))
show('repr_bytes', lambda: reprlib.repr(bytes(range(100))))
r = reprlib.Repr()
print('attrs', (r.maxlevel, r.maxtuple, r.maxlist, r.maxarray, r.maxdict, r.maxset, r.maxfrozenset, r.maxdeque, r.maxstring, r.maxlong, r.maxother, r.fillvalue, r.indent))
print('repr1', repr(r.repr1({'a': list(range(10)), 'b': 'y' * 80}, 1)))
show('repr_str_custom', lambda: r.repr1('abcdefghij', 1))
show('repr_other', lambda: reprlib.Repr().repr1(type('C', (), {'__repr__': lambda self: 'x' * 100})(), 1))
class R(reprlib.Repr):
    def repr_C(self, x, level):
        return 'C!'
print('subclass', R().repr(1))
a = []
a.append(a)
print('selflist', reprlib.repr(a))
@reprlib.recursive_repr()
def f(x):
    if x:
        return f(x - 1)
    return 'done'
print('recursive_repr', f(2))
show('maxother', lambda: reprlib.repr({1, 2, 3, 4, 5, 6, 7, 8}))
res = reprlib.repr(type('C', (), {'__repr__': lambda self: 1})())
print('saferepr_prefix', res.startswith('<C instance at 0x'), res.endswith('>'))
