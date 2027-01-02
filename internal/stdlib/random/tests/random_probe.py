# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _random, random

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("_random dir", sorted(n for n in dir(_random) if not n.startswith("__")))
print("_random doc", repr(_random.__doc__))
print("Random doc", repr(_random.Random.__doc__))
print("Random id", _random.Random.__module__, _random.Random.__name__, _random.Random.__qualname__)
print("Random methods", sorted(n for n in dir(_random.Random) if not n.startswith("__")))
for name in ("random", "seed", "getstate", "setstate", "getrandbits"):
    print("method doc", name, repr(getattr(_random.Random, name).__doc__))
for seed in (0, 1, 42, -42, 2 ** 100 + 12345):
    r = _random.Random(seed)
    print("seed", seed, [r.random() for _ in range(3)])
    rs = _random.Random(seed)
    print("bits", seed, [rs.getrandbits(k) for k in (0, 1, 5, 32, 33, 64, 100)])
r = _random.Random(42)
print("state prefix", len(r.getstate()), r.getstate()[:2], r.getstate()[-1])
st = _random.Random(123).getstate()
r2 = _random.Random(5)
print("setstate", r2.setstate(st), r2.random(), r2.getrandbits(32))
print("seed float", (lambda q: (q.seed(1.5), q.random()))(_random.Random()))
print("seed int", (lambda q: (q.seed(7), q.random()))(_random.Random()))
print("seed bool", (lambda q: (q.seed(True), q.random()))(_random.Random()))
print("seed None shape", (lambda q: (q.seed(None), isinstance(q.random(), float)))(_random.Random()))
show("seed bytearray", lambda: (lambda q: (q.seed(bytearray(b"abc")), q.random()))(_random.Random()))
show("seed list", lambda: (lambda q: (q.seed([]), q.random()))(_random.Random()))
show("two args", lambda: _random.Random(1, 2))
show("kw", lambda: _random.Random(seed=42))
show("random arg", lambda: _random.Random(1).random(1))
show("random kw", lambda: _random.Random(1).random(x=1))
show("getrandbits none", lambda: _random.Random(1).getrandbits())
show("getrandbits neg", lambda: _random.Random(1).getrandbits(-1))
show("getrandbits str", lambda: _random.Random(1).getrandbits("3"))
show("getrandbits kw", lambda: _random.Random(1).getrandbits(k=3))
show("setstate list", lambda: _random.Random(1).setstate([]))
show("setstate size", lambda: _random.Random(1).setstate((1, 2)))
show("setstate index", lambda: (lambda q: q.setstate(q.getstate()[:624] + (625,)))(_random.Random(1)))
show("setstate neg index", lambda: (lambda q: q.setstate(q.getstate()[:624] + (-1,)))(_random.Random(1)))
show("setstate neg elem", lambda: (lambda q: q.setstate((-1,) + q.getstate()[1:]))(_random.Random(1)))
show("setstate big elem", lambda: (lambda q: q.setstate((2 ** 40,) + q.getstate()[1:]))(_random.Random(1)))
show("setstate float elem", lambda: (lambda q: q.setstate((1.5,) + q.getstate()[1:]))(_random.Random(1)))

class Sub(_random.Random):
    pass
print("Sub", Sub(42).random(), Sub(42).getrandbits(32), [c.__name__ for c in Sub.__mro__],
      len(Sub(42).getstate()))

print("random dir", sorted(n for n in dir(random) if not n.startswith("__") and n != "_randint_cli"))
for seed in (0, 42, 123, "abc", b"abc", 1.5):
    r = random.Random(seed)
    print("rseed", repr(seed), [r.random() for _ in range(2)], r.getrandbits(16))
r = random.Random(123)
print("methods", r.randint(1, 100), r.randrange(10), r.randrange(2, 20, 3),
      r.choice([1, 2, 3, 4, 5]))
x = [1, 2, 3, 4, 5]
r.shuffle(x)
print("shuffle", x)
print("sample", r.sample([1, 2, 3, 4, 5, 6], 3))
print("choices", r.choices([1, 2, 3], k=4))
print("dist", r.uniform(1.0, 5.0), r.triangular(1.0, 5.0, 2.0))
print("dist2", r.normalvariate(0.0, 1.0), r.gauss(0.0, 1.0), r.lognormvariate(0.0, 1.0))
print("dist3", r.expovariate(1.5), r.vonmisesvariate(1.0, 2.0), r.gammavariate(2.0, 3.0))
print("dist4", r.betavariate(2.0, 3.0), r.paretovariate(2.0), r.weibullvariate(1.5, 2.0))
print("dist5", r.binomialvariate(10, 0.5), r.randbytes(5).hex())
print("version1", (lambda q: (q.seed("abc", version=1), q.random()))(random.Random()))
print("state roundtrip", (lambda q: (lambda st: (q.setstate(st), q.random()))(q.getstate()))(random.Random(77)))
show("bad state version", lambda: (lambda q: q.setstate((4, q.getstate()[1], None)))(random.Random(1)))
show("randrange empty", lambda: random.Random(1).randrange(0))
show("randint empty", lambda: random.Random(1).randint(5, 1))
show("choice empty", lambda: random.Random(1).choice([]))
print("module seeded", (random.seed(99), random.random(), random.randint(1, 10)))
sr = random.SystemRandom()
print("SystemRandom", sr.seed(1), isinstance(sr.random(), float), len(sr.randbytes(4)),
      sr.getrandbits(8) >= 0, sr.getrandbits(0))
show("SystemRandom getstate", lambda: sr.getstate())
show("SystemRandom neg bits", lambda: sr.getrandbits(-1))
print("module doc first", random.__doc__.splitlines()[0])
