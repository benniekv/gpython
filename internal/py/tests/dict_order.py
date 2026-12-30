# dict insertion order: gpython follows CPython 3.7+ semantics, so keys(),
# values(), items(), repr, iteration, dict literals and **kwargs all follow
# insertion order and keys() always agrees with items().

# The 8-key probe from 05-code-gap-analysis.md Verification 4.
d = {}
for i in range(8):
    d[str(i)] = i
expected = ['0', '1', '2', '3', '4', '5', '6', '7']
assert list(d.keys()) == expected, list(d.keys())
assert list(d.items()) == [('0', 0), ('1', 1), ('2', 2), ('3', 3),
                           ('4', 4), ('5', 5), ('6', 6), ('7', 7)], list(d.items())
assert list(d.values()) == [0, 1, 2, 3, 4, 5, 6, 7], list(d.values())
assert list(d) == expected, list(d)
assert list(iter(d)) == expected, list(iter(d))
assert repr(d) == "{'0': 0, '1': 1, '2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7}", repr(d)

# keys() and items() must agree within one run.
for k, v in d.items():
    assert k == str(v), (k, v)
for i, k in enumerate(d.keys()):
    assert k == expected[i], (i, k)
    assert d[k] == i
    assert list(d.items())[i] == (k, i)

# Updating an existing key keeps its position.
d['4'] = 44
assert list(d.keys()) == expected, list(d.keys())
assert list(d.values()) == [0, 1, 2, 3, 44, 5, 6, 7], list(d.values())
assert list(d.items())[4] == ('4', 44)
assert repr(d).startswith("{'0': 0, '1': 1, '2': 2, '3': 3, '4': 44,"), repr(d)

# Deleting a key and re-inserting it moves it to the end.
del d['2']
assert list(d.keys()) == ['0', '1', '3', '4', '5', '6', '7'], list(d.keys())
d['2'] = 22
assert list(d.keys()) == ['0', '1', '3', '4', '5', '6', '7', '2'], list(d.keys())
assert list(d.items())[-1] == ('2', 22)
assert repr(d).endswith(", '2': 22}"), repr(d)

# A dict literal keeps its written order.
lit = {'c': 3, 'a': 1, 'b': 2}
assert list(lit.keys()) == ['c', 'a', 'b'], list(lit.keys())
assert list(lit.values()) == [3, 1, 2], list(lit.values())
assert repr(lit) == "{'c': 3, 'a': 1, 'b': 2}", repr(lit)

# dict(**kwargs) keeps the keyword order of the call.
kw = dict(z=1, a=2, m=3)
assert list(kw.keys()) == ['z', 'a', 'm'], list(kw.keys())
assert list(kw.items()) == [('z', 1), ('a', 2), ('m', 3)], list(kw.items())

# dict(mapping) copies the mapping in order.
copied = dict(lit)
assert list(copied.keys()) == ['c', 'a', 'b'], list(copied.keys())
copied['d'] = 4
assert list(copied.keys()) == ['c', 'a', 'b', 'd'], list(copied.keys())
assert list(lit.keys()) == ['c', 'a', 'b'], list(lit.keys())

# update() keeps existing positions and appends new keys in iteration order.
u = {'a': 1, 'b': 2}
u.update({'c': 3, 'a': 10})
assert list(u.keys()) == ['a', 'b', 'c'], list(u.keys())
assert list(u.values()) == [10, 2, 3], list(u.values())
u.update(d=4)
assert list(u.keys()) == ['a', 'b', 'c', 'd'], list(u.keys())

# A function's **kwargs follows the caller's keyword order.
def capture(**kwargs):
    return list(kwargs.keys()), list(kwargs.items())

captured_keys, captured_items = capture(first=1, second=2, third=3)
assert captured_keys == ['first', 'second', 'third'], captured_keys
assert captured_items == [('first', 1), ('second', 2), ('third', 3)], captured_items

def capture_call(*args, **kwargs):
    return args, list(kwargs.keys())

args, captured_keys = capture_call(10, beta=2, alpha=1)
assert args == (10,)
assert captured_keys == ['beta', 'alpha'], captured_keys

# Unpacking a dict into **kwargs keeps the source dict's order.
extra = {'x': 1, 'y': 2, 'z': 3}
args, captured_keys = capture_call(**extra)
assert args == ()
assert captured_keys == ['x', 'y', 'z'], captured_keys

def with_kwdefaults(a, b=2, **kwargs):
    return list(kwargs.keys())

assert with_kwdefaults(1, c=3, d=4) == ['c', 'd'], with_kwdefaults(1, c=3, d=4)

# Nested dict-of-dicts keeps each level's insertion order.
nested = {'outer2': {'two': 2, 'one': 1}, 'outer1': {'beta': 2, 'alpha': 1}}
assert list(nested.keys()) == ['outer2', 'outer1'], list(nested.keys())
assert list(nested['outer2'].keys()) == ['two', 'one'], list(nested['outer2'].keys())
assert list(nested['outer1'].keys()) == ['beta', 'alpha'], list(nested['outer1'].keys())
nested['outer2']['two'] = 20
nested['outer1']['gamma'] = 3
assert list(nested['outer2'].keys()) == ['two', 'one'], list(nested['outer2'].keys())
assert list(nested['outer1'].keys()) == ['beta', 'alpha', 'gamma'], list(nested['outer1'].keys())
assert repr(nested) == "{'outer2': {'two': 20, 'one': 1}, 'outer1': {'beta': 2, 'alpha': 1, 'gamma': 3}}", repr(nested)

# A dict comprehension follows the iteration order of its source.
squares = {k: v * v for k, v in lit.items()}
assert list(squares.keys()) == ['c', 'a', 'b'], list(squares.keys())
assert list(squares.values()) == [9, 1, 4], list(squares.values())

# Module globals follow definition order.
def defined_a():
    return 1

def defined_b():
    return 2

names = list(globals().keys())
index_a = -1
index_b = -1
for i, name in enumerate(names):
    if name == 'defined_a':
        index_a = i
    elif name == 'defined_b':
        index_b = i
assert index_a >= 0 and index_b >= 0 and index_a < index_b, names

doc = "finished"
