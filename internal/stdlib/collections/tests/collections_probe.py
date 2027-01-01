# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _collections and collections (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import collections, _collections
print(sorted(n for n in dir(_collections) if not n.startswith('__')))
d = collections.deque([1,2], maxlen=3)
d.appendleft(0); d.append(9)
print(list(d), d.maxlen, len(d), d[0], d[-1], repr(d))
print(type(d).__name__, type(d).__module__, type(iter(d)).__name__, type(reversed(d)).__name__)
print(d.popleft(), d.pop(), list(d))
d.extend([4,5]); d.extendleft([6,7]); print(list(d))
d.rotate(1); print(list(d)); d.reverse(); print(list(d))
dd = collections.defaultdict(list)
print(type(dd).__name__, dd.default_factory, dd['a'])
dd['a'].append(1); print(dd, dd['a'], len(dd), 'a' in dd, 'z' in dd, dd['z'])
print(repr(dd))
odd = collections.OrderedDict([('a',1),('b',2)])
odd.move_to_end('a'); print(odd, list(odd), list(odd.keys()), list(odd.items()), list(odd.values()), list(reversed(odd)))
print(type(odd).__name__, odd.popitem(last=False), list(odd))
c = collections.Counter('aabbbc')
print(c, c['a'], c['z'], len(c), sorted(c), sorted(c.elements()))
c['a'] += 10; print(c['a'])
del c['b']; print(c)
print(c.most_common(1), c.total())
c2 = collections.Counter({'a': 1, 'c': 2})
print(c2, c2 + collections.Counter({'a': 2}))
print(c - collections.Counter({'a':100}))
print(collections.Counter('ab') == collections.Counter('ba'))
cm = collections.ChainMap({'a':1}, {'b':2})
print(cm['a'], cm['b'], len(cm), len(cm.maps), list(cm))
ud = collections.UserDict({'x':1}); ud['y']=2; print(ud, ud['x'], len(ud), list(ud))
ul = collections.UserList([1,2]); ul.append(3); print(ul, ul[0], len(ul), list(ul))
us = collections.UserString('ab'); print(us, us.upper(), len(us), us[0])
Point = collections.namedtuple('Point', 'x y')
p = Point(1, 2)
print(Point, p, p.x, p.y, p[0], len(p), p._asdict(), p._replace(x=5), p == (1,2))
print(collections.namedtuple('P', 'x', defaults=(7,))(5), collections.namedtuple('P2','x')().x if False else 'ok')
print(Point._fields, Point._field_defaults, Point.__module__)
