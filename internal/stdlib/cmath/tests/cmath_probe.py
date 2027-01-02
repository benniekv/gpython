# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for cmath (phase 61).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import cmath

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

def fz(z):
    return "(%.12g, %.12g)" % (z.real, z.imag)

print("dir public cmath", sorted(n for n in dir(cmath) if not n.startswith("__")))
print("doc", repr(cmath.__doc__))
print("docs", repr(cmath.sqrt.__doc__), repr(cmath.isclose.__doc__), repr(cmath.rect.__doc__))

# Constants, their types and exact floating values.
for name in ["e", "pi", "tau", "inf", "infj", "nan", "nanj"]:
    x = getattr(cmath, name)
    if isinstance(x, complex):
        print("const", name, type(x).__name__, repr(x.real), repr(x.imag))
    else:
        print("const", name, type(x).__name__, repr(x))

# Exact and special-value results.
for name, args in [
    ("sqrt", (0j,)), ("sqrt", (4+0j,)), ("sqrt", (-1+0j,)),
    ("sqrt", (3+4j,)), ("sqrt", (-3-4j,)),
    ("exp", (0j,)),
    ("log", (1+0j,)), ("log", (1j,)), ("log10", (100+0j,)),
    ("log", (8+0j, 2)),
    ("sin", (0j,)), ("cos", (0j,)), ("tan", (0j,)),
    ("sinh", (0j,)), ("cosh", (0j,)), ("tanh", (0j,)),
    ("asin", (0j,)), ("acos", (1+0j,)), ("atan", (0j,)),
    ("asinh", (0j,)), ("acosh", (1+0j,)), ("atanh", (0j,)),
    ("phase", (1+0j,)), ("phase", (-1+0j,)), ("phase", (1j,)),
    ("polar", (1+0j,)), ("polar", (0j,)), ("polar", (1j,)),
    ("rect", (1.0, 0.0)), ("rect", (0.0, 0.0)),
    ("exp", (complex(float("inf"), 0.0),)),
    ("log", (complex(float("inf"), 0.0),)),
    ("log", (0j,)),
    ("sqrt", (complex(float("nan"), 0.0),)),
    ("isfinite", (1+2j,)), ("isfinite", (complex(float("inf"), 0.0),)),
    ("isinf", (complex(float("inf"), 0.0),)), ("isinf", (1+2j,)),
    ("isnan", (complex(float("nan"), 0.0),)), ("isnan", (1+2j,)),
]:
    show("fn_%s_%r" % (name, args), lambda name=name, args=args: getattr(cmath, name)(*args))

# Transcendental values formatted to 12 significant digits, which avoids
# last-bit libm differences while still checking the formula.
for name in ["sqrt", "exp", "log", "log10", "sin", "cos", "tan", "sinh",
             "cosh", "tanh", "asin", "acos", "atan", "asinh", "acosh",
             "atanh"]:
    z = 1.5 + 0.75j
    print("val", name, fz(getattr(cmath, name)(z)))
for z in [2+3j, -1-1j, 0.5-0.25j]:
    print("val2", fz(cmath.sqrt(z)), fz(cmath.exp(z)), fz(cmath.log(z)),
          fz(cmath.sin(z)), fz(cmath.cos(z)), fz(cmath.tanh(z)),
          fz(cmath.asin(z)), fz(cmath.acos(z)), fz(cmath.atan(z)))
print("val3", fz(cmath.sinh(1+2j)), fz(cmath.cosh(1+2j)), fz(cmath.asinh(1+2j)),
      fz(cmath.acosh(1+2j)), fz(cmath.atanh(1+2j)), fz(cmath.log10(3+4j)))
print("val4", fz(cmath.exp(1j * cmath.pi)), fz(cmath.rect(2.0, cmath.pi / 2)))
print("phase", "%.12g" % cmath.phase(2+3j), "%.12g" % abs(cmath.rect(2.5, 0.5)))
print("polar", fz(complex(*cmath.polar(2+3j))), fz(complex(*cmath.polar(-1j))))
print("roundtrip", fz(cmath.rect(abs(2+3j), cmath.phase(2+3j))))

# isclose.
for args in [
    (1+1j, 1+1j), (1+1j, 1+2j),
    (1+1j, 1+1j + 1e-12), (1+1j, 1+2j, 0.0, 0.2),
    (1+2j, 1+2.1j, 1e-9, 0.2), (float("inf"), float("inf")),
    (1+1j, 1+1j, 0.0, 0.0),
]:
    show("isclose%r" % (args,), lambda args=args: cmath.isclose(*args))
for bad in [(1+1j, 1+1j, -1.0), (1+1j, 1+1j, 0.0, -1.0),
            (1+1j, 1+1j, "x"), (1+1j, 1+1j, 0.0, 0.0, 0.0)]:
    show("isclose_bad%r" % (bad,), lambda bad=bad: cmath.isclose(*bad))

# Error texts.
for name, args in [
    ("sqrt", ()), ("sqrt", (1, 2)), ("sqrt", ("x",)),
    ("acos", ()), ("acos", (1, 2)), ("atan", ("x",)),
    ("log", ()), ("log", (1, 2, 3)), ("phase", ()),
    ("rect", ()), ("rect", (1,)), ("rect", (1, 2, 3)),
    ("isclose", ()), ("isclose", (1,)), ("isclose", (1, 2)),
    ("sin", ("x",)), ("exp", ("x",)),
]:
    show("err_%s_%r" % (name, args), lambda name=name, args=args: getattr(cmath, name)(*args))
class BadComplex:
    def __complex__(self):
        return 1.5+2.5j
class BadComplexReturn:
    def __complex__(self):
        return "x"
class NoComplex:
    pass
print("conv", fz(cmath.sqrt(BadComplex())))
show("badcomplex", lambda: cmath.sqrt(BadComplexReturn()))
show("nocomplex", lambda: cmath.sqrt(NoComplex()))
print("bool_arg", fz(cmath.sqrt(True)))
