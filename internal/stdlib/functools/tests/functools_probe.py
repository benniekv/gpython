# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _functools and functools (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import _functools, functools
print(sorted(n for n in dir(_functools) if not n.startswith('__')))
print(sorted(n for n in dir(functools) if not n.startswith('__')))
def add(a,b): return a+b
p=functools.partial(add, 1)
print(p(2), p.args, p.keywords, type(p).__name__, type(p).__module__)
p2=functools.partial(add, _functools.Placeholder, 10)
print(p2(5), type(_functools.Placeholder).__name__, repr(_functools.Placeholder))
p3=functools.partial(p2, 7)
print(p3())
print(functools.reduce(add,[1,2,3]), functools.reduce(add,[1,2,3],10))
@functools.lru_cache(maxsize=2)
def sq(x):
    print('compute', x)
    return x*x
print(sq(2), sq(2), sq(3), sq(4), sq(2))
print(sq.cache_info())
sq.cache_clear(); print(sq.cache_info())
@functools.cache
def inc(x): return x+1
print(inc(1), inc(1), inc.cache_info())
print(functools.cmp_to_key(lambda a,b:a-b)(2) < functools.cmp_to_key(lambda a,b:a-b)(3))
print(sorted([3,1,2], key=functools.cmp_to_key(lambda a,b:a-b)))
def f(a,b=2): return a+b
print(functools.wraps(f)(lambda x: x)(1), functools.update_wrapper(lambda:1, f).__name__)
@functools.total_ordering
class C:
    def __init__(self,v): self.v=v
    def __eq__(self,o): return self.v==o.v
    def __lt__(self,o): return self.v<o.v
print(C(1) < C(2), C(2) < C(1))
print(functools.cached_property)
