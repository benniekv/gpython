# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for math and _math_integer (phase 61).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import math, _math_integer

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

def f(x):
    return "%.12g" % x

print("dir public math", sorted(n for n in dir(math) if not n.startswith("__")))
print("dir public _math_integer", sorted(n for n in dir(_math_integer) if not n.startswith("__")))
print("ids", math.integer is _math_integer, math.integer.__name__, _math_integer.__name__)
print("doc", repr(math.__doc__), repr(_math_integer.__doc__))
print("docs", repr(math.acos.__doc__), repr(math.sumprod.__doc__), repr(_math_integer.factorial.__doc__))
print("consts", repr(math.pi), repr(math.e), repr(math.tau), repr(math.inf), repr(math.nan))
print("consts2", math.isinf(math.inf), math.isnan(math.nan), math.inf > 1e308)

# Exact and special-value results.
for name, args in [
    ("fabs", (-3.5,)), ("copysign", (2.5, -0.0)), ("fmod", (7.5, 2.0)),
    ("remainder", (7.5, 2.0)), ("remainder", (6.5, 2.0)),
    ("frexp", (12.0,)), ("ldexp", (0.5, 4)), ("modf", (3.5,)),
    ("nextafter", (1.0, 2.0)), ("ulp", (0.0,)), ("ulp", (1.0,)),
    ("isclose", (1.0, 1.0 + 1e-12)), ("isclose", (1.0, 1.1)),
    ("isclose", (1.0, 1.1, 0.0, 0.2)),
    ("isfinite", (1.0,)), ("isinf", (math.inf,)), ("isnan", (math.nan,)),
    ("isnormal", (1.0,)), ("isnormal", (0.0,)), ("issubnormal", (5e-324,)),
    ("signbit", (-0.0,)), ("signbit", (1.0,)),
    ("floor", (1.7,)), ("floor", (-1.7,)), ("ceil", (1.2,)), ("ceil", (-1.2,)),
    ("trunc", (1.9,)), ("trunc", (-1.9,)),
    ("gcd", (12, 18)), ("gcd", ()), ("lcm", (4, 6)), ("lcm", ()),
    ("isqrt", (15,)), ("isqrt", (0,)), ("factorial", (10,)),
    ("comb", (5, 2)), ("comb", (5, 7)), ("perm", (5, 2)), ("perm", (5,)),
    ("sumprod", ([1, 2, 3], [4, 5, 6])), ("sumprod", ([1, 2], [3.5, 4.5])),
    ("prod", ([2, 3, 4],)), ("prod", ([],)), ("prod", ([2, 3], 7)),
    ("dist", (0.0, 0.0, 3.0, 4.0)), ("dist", ([0, 0], [3, 4])),
    ("hypot", ()), ("hypot", (3.0, 4.0)), ("hypot", (5.0, 12.0, 0.0)),
    ("fma", (2.0, 3.0, 4.0)), ("fma", (2.0, 3.0, -6.0)),
    ("fmax", (1.0, 2.0)), ("fmax", (math.nan, 2.0)),
    ("fmin", (1.0, 2.0)), ("fmin", (math.nan, 2.0)),
    ("fsum", ([0.1] * 10,)), ("fsum", ([1e100, 1.0, -1e100, 1.0],)),
    ("degrees", (math.pi,)), ("radians", (180.0,)),
    ("sqrt", (9.0,)), ("sqrt", (-0.0,)), ("cbrt", (-8.0,)),
    ("exp2", (10.0,)), ("expm1", (0.0,)), ("log2", (8.0,)), ("log10", (1000.0,)),
    ("log", (math.e,)), ("log", (8.0, 2.0)), ("log1p", (0.0,)),
    ("pow", (2.0, 10.0)), ("pow", (9.0, 0.5)),
    ("atan2", (0.0, -1.0)), ("atan2", (1.0, 1.0)),
]:
    show("fn_" + name + repr(args), lambda name=name, args=args: getattr(math, name)(*args))

for name in ["acos", "acosh", "asin", "asinh", "atan", "atanh", "cos", "cosh",
             "erf", "erfc", "exp", "gamma", "lgamma", "log", "log10", "log1p",
             "log2", "sin", "sinh", "sqrt", "tan", "tanh"]:
    arg = 1.5 if name in ("acosh",) else 0.5
    v = getattr(math, name)(arg)
    print("val", name, f(v))
print("val cbrt", f(math.cbrt(27.0)), f(math.cbrt(2.0)), f(math.cbrt(-9.0)))

# Error texts.
for name, args in [
    ("sqrt", (-1,)), ("sqrt", ("x",)), ("log", (0,)), ("log", (0.0,)),
    ("log", (-1.0,)), ("log1p", (-1.0,)), ("log2", (0,)), ("asin", (2.0,)),
    ("acos", (2.0,)), ("atanh", (1.0,)), ("acosh", (0.0,)), ("gamma", (0,)),
    ("gamma", (-1.0,)), ("lgamma", (0,)), ("exp", (1000.0,)), ("sin", (math.inf,)),
    ("tan", (math.inf,)), ("fmod", (1.0, 0.0)), ("pow", (0.0, -1.0)),
    ("floor", (math.inf,)), ("floor", (math.nan,)), ("ceil", (math.inf,)),
    ("trunc", ("x",)), ("trunc", (1<<100,)),
    ("factorial", (-1,)), ("factorial", (1.5,)), ("isqrt", (-1,)),
    ("comb", (5, -1)), ("perm", (5, -1)), ("sumprod", ([1], [1, 2])),
    ("dist", ([1], [1, 2])), ("dist", ([1, 2], [1])),
    ("fma", (math.inf, 1.0, 2.0)), ("fma", (math.nan, 1.0, 2.0)),
    ("isclose", (1.0, 1.0, -1.0)), ("log", (8.0, 1.0)),
    ("nextafter", (1.0, 2.0, 3.0)), ("gcd", ("x",)), ("lcm", ("x",)),
    ("isqrt", ("x",)), ("factorial", ("x",)),
]:
    show("err_" + name + repr(args), lambda name=name, args=args: getattr(math, name)(*args))

for name in ["acos", "sqrt", "sumprod", "nextafter", "isclose", "fma"]:
    show("call_" + name, lambda name=name: getattr(math, name)())
show("call_sqrt2", lambda: math.sqrt(1, 2))
show("sqrt_badfloat", lambda: math.sqrt(__import__("decimal").Decimal("1")))
class BadFloat:
    def __float__(self):
        return "not a float"
show("badfloat", lambda: math.sqrt(BadFloat()))
class NoFloat:
    pass
show("nofloat", lambda: math.sqrt(NoFloat()))
show("isclose_kw", lambda: math.isclose(1.0, 1.0 + 1e-10, rel_tol=1e-9, abs_tol=1e-12))
show("nextafter_kw", lambda: math.nextafter(1.0, 2.0))
show("sumprod_kw", lambda: math.sumprod([1, 2], [3, 4]))
show("prod_start_kw", lambda: math.prod([2, 3], start=5))
show("dist_kw", lambda: math.dist([0, 0], [3, 4]))
show("nan_eq", lambda: (math.nan == math.nan, math.isnan(math.nan)))

doc = "finished"
