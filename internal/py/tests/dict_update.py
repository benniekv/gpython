# dict.update: mapping, keywords, iterable of pairs, and the error cases.
#
# Added with the frozen importlib bootstrap in phase 1; dict.update is a
# phase 8 item and this records the behaviour the bootstrap depends on.

d = {"a": 1}
d.update({"b": 2})
assert d == {"a": 1, "b": 2}, d

d.update(c=3)
assert d == {"a": 1, "b": 2, "c": 3}, d

d.update([("d", 4)], e=5)
assert d == {"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}, d

# An update that overwrites keeps the key present with the new value.
d.update(a=10)
assert d["a"] == 10, d

# update() with no argument is a no-op.
before = dict(d)
d.update()
assert d == before, d

try:
    d.update({"x": 1}, {"y": 2})
except TypeError:
    pass
else:
    assert False, "update accepted two positional arguments"

try:
    d.update([("x", 1, 2)])
except ValueError:
    pass
else:
    assert False, "update accepted a 3-tuple pair"

doc = "finished"
