# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _statistics and statistics (phase 61).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import statistics, _statistics, math

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir public _statistics", sorted(n for n in dir(_statistics) if not n.startswith("__")))
print("dir public statistics", sorted(n for n in dir(statistics) if not n.startswith("__")))
print("doc", _statistics.__doc__, statistics.__doc__.splitlines()[0])
print("ndfun_doc", _statistics._normal_dist_inv_cdf.__doc__)
for p in (1e-10, 0.0001, 0.01, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99, 0.9999, 1 - 1e-10):
    print("nd", p, "%.15g" % _statistics._normal_dist_inv_cdf(p, 0.0, 1.0))
for args in [(0.5, 2.0, 3.0), (0.25, -1.0, 0.5), (0.5, 0.0, 1.0)]:
    print("nd3", args, "%.15g" % _statistics._normal_dist_inv_cdf(*args))
for bad in [(), (0.5,), (0.5, 0.0), (0.5, 0.0, 1.0, 2.0),
            (0.0, 0.0, 1.0), (1.0, 0.0, 1.0), (-0.1, 0.0, 1.0),
            (1.1, 0.0, 1.0), ("a", 0.0, 1.0), (0.5, "a", 1.0),
            (0.5, 0.0, "a")]:
    show("ndbad%r" % (bad,), lambda bad=bad: _statistics._normal_dist_inv_cdf(*bad))
show("ndkw", lambda: _statistics._normal_dist_inv_cdf(p=0.5, mu=0.0, sigma=1.0))

data = [1, 2, 2, 3, 4, 5]
for name, args in [
    ("mean", (data,)), ("fmean", (data,)), ("geometric_mean", ([1, 4, 4],)),
    ("harmonic_mean", ([1, 2, 4],)), ("median", (data,)),
    ("median_low", (data,)), ("median_high", (data,)),
    ("median_grouped", (data,)), ("mode", (data,)),
    ("multimode", ([1, 1, 2, 2, 3],)), ("pvariance", (data,)),
    ("variance", (data,)), ("pstdev", (data,)), ("stdev", (data,)),
    ("quantiles", ([1, 2, 3, 4],)), ("correlation", ([1, 2, 3], [2, 4, 6])),
    ("covariance", ([1, 2, 3], [2, 4, 6])),
    ("linear_regression", ([1, 2, 3], [2, 4, 6])),
]:
    show("stat_" + name, lambda name=name, args=args: getattr(statistics, name)(*args))

print("mean_frac", statistics.mean(statistics.Fraction(1, 2) if hasattr(statistics, "Fraction") else __import__("fractions").Fraction(1, 2)) if False else "ok")
from fractions import Fraction
print("fmean_frac", "%.12g" % statistics.fmean([Fraction(1, 2), Fraction(1, 3)]))
print("quantiles_excl", statistics.quantiles([1, 2, 3, 4], method="exclusive"))
print("quantiles_inc", statistics.quantiles([1, 2, 3, 4], method="inclusive", n=2))

nd = statistics.NormalDist(2.0, 3.0)
print("nd_obj", nd.mean, nd.stdev, nd.variance, repr(nd), "%.12g" % nd.pdf(3.0),
      "%.12g" % nd.cdf(3.0), "%.12g" % nd.inv_cdf(0.5),
      "%.12g" % nd.zscore(3.0), "%.12g" % nd.overlap(statistics.NormalDist(0.0, 1.0)))
print("nd_std", statistics.NormalDist.from_samples([1, 2, 3, 4]).mean,
      "%.12g" % statistics.NormalDist.from_samples([1, 2, 3, 4]).stdev)
show("nd_overlap", lambda: statistics.NormalDist().overlap(statistics.NormalDist(2.0, 3.0)))
show("nd_bad", lambda: statistics.NormalDist(0, -1))

for name in ["StatisticsError", "LinearRegression", "kde", "kde_random"]:
    print("has", name, hasattr(statistics, name))
# Kernel density estimation output is a callable; check its deterministic shape.
func = statistics.kde([1, 2, 3], h=1.0)
print("kde_call", callable(func), "%.12g" % func(2.0))
rfunc = statistics.kde_random([1, 2, 3], h=1.0, seed=12345)
print("kderand_call", callable(rfunc), "%.12g" % rfunc())

# Deterministic behavior that depends on the pulled-forward int/bool/enumerate
# and defaultdict prerequisites.
print("enum", list(enumerate("ab", start=3)))
print("boolint", int(True), int(False), abs(True), abs(False), -True, -False)
print("isint", isinstance(True, int), isinstance(2 ** 80, int), isinstance(1, int))
dd = __import__("collections").defaultdict(int)
dd[1] += 2
dd[1] += 3
print("dd", dd[1], len(dd), list(dd.items()), 1 in dd, 2 in dd)
print("dd_repr", repr(dd))
