# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the itertools accelerator (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import itertools
def eq(a,b): assert a==b, (a,b)
eq(list(itertools.islice(itertools.count(1,2),5)), [1,3,5,7,9])
eq(list(itertools.islice(itertools.cycle('ab'),5)), ['a','b','a','b','a'])
eq(list(itertools.cycle('')), [])
eq(list(itertools.repeat('x',3)), ['x','x','x'])
eq(itertools.repeat('x',3).__length_hint__(), 3)
eq(list(itertools.islice(itertools.repeat('x'),2)), ['x','x'])
eq(list(itertools.accumulate([1,2,3])), [1,3,6])
eq(list(itertools.accumulate([1,2,3], lambda a,b:a*b)), [1,2,6])
eq(list(itertools.accumulate([1,2,3], initial=10)), [10,11,13,16])
eq(list(itertools.batched('abcde',2)), [('a','b'),('c','d'),('e',)])
eq(list(itertools.chain('ab','cd')), ['a','b','c','d'])
eq(list(itertools.chain()), [])
eq(list(itertools.chain.from_iterable(['ab','cd'])), ['a','b','c','d'])
eq(list(itertools.combinations('abc',2)), [('a','b'),('a','c'),('b','c')])
eq(list(itertools.combinations('abc',0)), [()])
eq(list(itertools.combinations('abc',4)), [])
eq(list(itertools.combinations_with_replacement('ab',2)), [('a','a'),('a','b'),('b','b')])
eq(list(itertools.compress('abc',[1,0,1])), ['a','c'])
eq(list(itertools.dropwhile(lambda x:x<3,[1,2,3,1])), [3,1])
eq(list(itertools.filterfalse(lambda x:x<3,[1,2,3,1])), [3])
eq(list(itertools.filterfalse(None,[0,1,0])), [0,0])
eq([(k,list(g)) for k,g in itertools.groupby('aab')], [('a',['a','a']),('b',['b'])])
eq([(k,list(g)) for k,g in itertools.groupby([('a',1),('a',2),('b',3)], key=lambda t:t[0])], [('a',[('a',1),('a',2)]),('b',[('b',3)])])
eq(list(itertools.islice('abcdef',2,5)), ['c','d','e'])
eq(list(itertools.islice('abcdef',0,6,2)), ['a','c','e'])
eq(list(itertools.islice('abcdef',None,None)), list('abcdef'))
eq(list(itertools.islice('abcdef',5,2)), [])
eq(list(itertools.pairwise('abc')), [('a','b'),('b','c')])
eq(list(itertools.pairwise('a')), [])
eq(list(itertools.permutations('abc',2)), [('a','b'),('a','c'),('b','a'),('b','c'),('c','a'),('c','b')])
eq(list(itertools.permutations('ab')), [('a','b'),('b','a')])
eq(list(itertools.product('ab','xy')), [('a','x'),('a','y'),('b','x'),('b','y')])
eq(list(itertools.product('ab', repeat=2)), [('a','a'),('a','b'),('b','a'),('b','b')])
eq(list(itertools.product()), [()])
eq(list(itertools.starmap(pow, [(2,3),(3,2)])), [8,9])
eq(list(itertools.takewhile(lambda x:x<3,[1,2,3,1])), [1,2])
a,b = itertools.tee('abc',2)
eq(list(a), ['a','b','c']); eq(list(b), ['a','b','c'])
a,b = itertools.tee('abc')
eq([list(a), list(b)], [['a','b','c'],['a','b','c']])
eq(list(itertools.zip_longest('ab','xyz',fillvalue='-')), [('a','x'),('b','y'),('-','z')])
eq(list(itertools.zip_longest('ab','x')), [('a','x'),('b',None)])
print(sorted(n for n in dir(itertools) if not n.startswith('__')))
names = ['count','cycle','repeat','accumulate','batched','chain','combinations','combinations_with_replacement','compress','dropwhile','filterfalse','groupby','islice','pairwise','permutations','product','starmap','takewhile','zip_longest']
for n in names:
    o = getattr(itertools,n)
    print(n, type(o).__name__, getattr(o,'__module__',None))
print(type(itertools.tee('ab')).__name__, type(itertools.tee('ab')[0]).__name__, type(itertools.tee('ab')[0]).__module__)
print(repr(itertools.count(1,2)), repr(itertools.repeat('x',3)), repr(itertools.repeat('a')))
c=itertools.count(1,2); next(c); print(repr(c))
for fn in [lambda: itertools.count('a'), lambda: list(itertools.repeat(1,-1)), lambda: list(itertools.islice('abc',-1)), lambda: list(itertools.batched('abc',0)), lambda: list(itertools.permutations('abc',-1)), lambda: itertools.tee('ab',-1), lambda: list(itertools.product('ab',repeat=-1))]:
    try: print('res', fn())
    except Exception as e: print(type(e).__name__, str(e))
