# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _operator and operator (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import _operator, operator
print(sorted(n for n in dir(_operator) if not n.startswith('__')))
print(sorted(n for n in dir(operator) if not n.startswith('__')))
print(operator.add(1,2), operator.sub(5,2), operator.mul(3,4), operator.truediv(7,2), operator.floordiv(7,2), operator.mod(7,3), operator.pow(2,5), operator.neg(3), operator.pos(-3), operator.abs(-4), operator.invert(5))
print(operator.lshift(1,3), operator.rshift(8,2), operator.and_(6,3), operator.xor(6,3), operator.or_(6,3))
print(operator.lt(1,2), operator.le(2,2), operator.eq(2,2), operator.ne(2,3), operator.gt(3,2), operator.ge(3,3))
print(operator.not_(0), operator.truth([]), operator.truth([1]), operator.is_(None,None), operator.is_not(None,None), operator.is_none(None), operator.is_not_none(0))
print(operator.concat('ab','cd'), operator.concat([1],[2]), operator.contains([1,2],2), operator.getitem('abc',1))
a=[1,2,3]; operator.setitem(a,1,9); print(a); operator.delitem(a,0); print(a)
print(operator.countOf([1,2,1],1), operator.indexOf([1,2,1],2))
print(operator.index(7), operator.length_hint([1,2]), operator.length_hint(5,9))
print(operator.itemgetter(1)('abc'), operator.itemgetter(1,0)('abc'), operator.itemgetter('a')({'a':5}))
print(repr(operator.itemgetter(1,2)))
class A:
    def __init__(self): self.x=3
    def m(self, a, b=0): return (a,b)
print(operator.attrgetter('x')(A()), operator.attrgetter('x','__class__')(A())[0])
print(repr(operator.attrgetter('x.y')))
print(operator.methodcaller('replace','a','b')('banana'), operator.methodcaller('split', maxsplit=1)('a b c'))
print(repr(operator.methodcaller('f',1,x=2)))
print(operator.iadd(1,2))
x=[1]; y=operator.iconcat(x,[2]); print(y)
print(_operator._compare_digest('abc','abc'), _operator._compare_digest('abc','abd'))
class M:
    def __imatmul__(self, other): return ('imatmul', other)
print(operator.imatmul(M(), 2))
