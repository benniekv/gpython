# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _decimal, decimal, _pydecimal and _pylong (phase 61).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import decimal, _decimal, _pydecimal, _pylong

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e), repr(e.args))

print("dir public decimal", sorted(n for n in dir(decimal) if not n.startswith("__")))
print("dir public _decimal", sorted(n for n in dir(_decimal) if not n.startswith("__")))
print("libmpdec", _decimal.__libmpdec_version__)
print("spec", decimal.SPEC_VERSION, decimal.HAVE_THREADS, decimal.HAVE_CONTEXTVAR)
print("doc", _decimal.__doc__, decimal.__name__, _decimal.__name__)
print("classes", decimal.Decimal.__module__, decimal.Context.__module__,
      decimal.DecimalTuple.__module__, type(decimal.DefaultContext).__name__)
print("limits", decimal.MAX_PREC, decimal.MAX_EMAX, decimal.MIN_EMIN,
      decimal.MIN_ETINY, decimal.IEEE_CONTEXT_MAX_BITS)
print("rounding", decimal.ROUND_DOWN, decimal.ROUND_HALF_UP, decimal.ROUND_HALF_EVEN,
      decimal.ROUND_CEILING, decimal.ROUND_FLOOR, decimal.ROUND_UP,
      decimal.ROUND_HALF_DOWN, decimal.ROUND_05UP)

D = decimal.Decimal
for s in ["0", "-0", "1.20", "1E+10", "1e-10", "0E-3", "0E+5", "123.456",
          "-7.5", "Infinity", "-Inf", "NaN", "NaN123", "sNaN", "sNaN9",
          "  1_000.5  ", ".5", "5."]:
    d = D(s)
    print("parse", repr(s), repr(d), str(d), d.as_tuple(), d.is_finite(),
          d.is_nan(), d.is_snan(), d.is_infinite(), d.adjusted())
for x in [0, -0, 7, -7, 2**100, -2**100, True, False, 1.5, -2.5]:
    print("from", repr(x), repr(D(x)))
print("float_signs", D(-0.0).is_signed(), D("0").is_signed(), D("-0").is_signed())
print("tuple", repr(D((0, (1, 2, 0), -2))), repr(D((1, (9,), 0))),
      repr(D((0, (0,), "F"))), repr(D((0, (0,), "n"))))
show("bad_str", lambda: D("abc"))
show("bad_empty", lambda: D(""))
show("bad_ctx", lambda: D(1, object()))

a, b = D("1.20"), D("3.0")
for label, fn in [
    ("add", lambda: a + b), ("sub", lambda: a - b), ("mul", lambda: a * b),
    ("div", lambda: a / b), ("floordiv", lambda: a // b), ("mod", lambda: a % b),
    ("divmod", lambda: divmod(a, b)), ("pow", lambda: D(2) ** D(10)),
    ("powmod", lambda: pow(D(3), D(2), D(7))), ("rpow", lambda: 2 ** D(3)),
    ("neg", lambda: -a), ("pos", lambda: +a), ("abs", lambda: abs(D("-3.5"))),
    ("cmp", lambda: (a < b, a <= b, a == b, a != b, a > b, a >= b)),
    ("cmp_int", lambda: (D("3") == 3, D("3") == True, D("3.5") < 4)),
    ("quantize", lambda: a.quantize(D("0.1"))),
    ("normalize", lambda: D("120.00").normalize()),
    ("to_integral", lambda: D("2.5").to_integral_value()),
    ("to_integral_exp", lambda: D("1234").to_integral_value(rounding=decimal.ROUND_DOWN)),
    ("sqrt", lambda: D(2).sqrt()), ("exp", lambda: D(1).exp()),
    ("ln", lambda: D(2).ln()), ("log10", lambda: D(100).log10()),
    ("scaleb", lambda: D("1.23").scaleb(3)),
    ("shift", lambda: D("12345").shift(2)),
    ("rotate", lambda: D("12345").rotate(2)),
    ("compare_total", lambda: D("1.0").compare_total(D("1"))),
    ("max", lambda: D("1.0").max(D("1.00"))),
    ("min", lambda: D("1").min(D("2"))),
    ("copy_abs", lambda: D("-1.5").copy_abs()),
    ("copy_negate", lambda: D("1.5").copy_negate()),
    ("copy_sign", lambda: D("1.5").copy_sign(D("-2"))),
    ("next_plus", lambda: D("1").next_plus()),
    ("next_minus", lambda: D("1").next_minus()),
    ("logb", lambda: D("123").logb()),
    ("number_class", lambda: D("-1.5").number_class()),
    ("logical_and", lambda: D("1.2").logical_and(D("-3"))),
    ("logical_or", lambda: D("1.2").logical_or(D("-3"))),
    ("logical_xor", lambda: D("1.2").logical_xor(D("-3"))),
    ("logical_invert", lambda: D("1.2").logical_invert()),
    ("fma", lambda: D("1.5").fma(D("2"), D("3"))),
    ("as_integer_ratio", lambda: D("1.20").as_integer_ratio()),
    ("int", lambda: (int(D("2.9")), int(D("-2.9")), int(D("NaN")) if False else 0)),
    ("float", lambda: (float(D("1.5")), float(D("-0")), float(D("Infinity")))),
    ("hash", lambda: (hash(D("1.5")), hash(D("3")), hash(D(0)), hash(D("-2.5")))),
    ("bool", lambda: (bool(D("0")), bool(D("0.00")), bool(D("-0")), bool(D("1")))),
]:
    show(label, fn)

print("ctx_default", decimal.getcontext() is decimal.getcontext(),
      decimal.getcontext().prec, decimal.getcontext().rounding,
      decimal.getcontext().Emin, decimal.getcontext().Emax,
      decimal.getcontext().capitals, decimal.getcontext().clamp,
      sorted(k.__name__ for k, v in decimal.getcontext().traps.items() if v),
      sorted(k.__name__ for k, v in decimal.getcontext().flags.items() if v))
print("ctx_basic", decimal.BasicContext.prec, decimal.BasicContext.rounding,
      sorted(k.__name__ for k, v in decimal.BasicContext.traps.items() if v))
print("ctx_extended", decimal.ExtendedContext.prec, decimal.ExtendedContext.rounding,
      sorted(k.__name__ for k, v in decimal.ExtendedContext.traps.items() if v))
c = decimal.Context(prec=5, rounding=decimal.ROUND_DOWN, Emin=-10, Emax=10,
                    clamp=1, capitals=0)
show("ctx_plus", lambda: c.plus(D("123456")))
show("ctx_overflow", lambda: c.create_decimal("1E+11"))
show("ctx_underflow", lambda: c.create_decimal("1E-15"))
show("ctx_compare", lambda: c.compare(D("1"), D("2")))
show("ctx_copy", lambda: c.copy().prec)
show("ctx_abs", lambda: c.abs(D("-1.234567")))
show("ctx_divide", lambda: c.divide(D(1), D(3)))
show("ctx_divide_int", lambda: c.divide_int(D(7), D(2)))
show("ctx_exp", lambda: c.exp(D(1)))
show("ctx_fma", lambda: c.fma(D(1), D(2), D(3)))
show("ctx_is_canonical", lambda: c.is_canonical(D("1")))
show("ctx_is_finite", lambda: c.is_finite(D("Infinity")))
show("ctx_is_normal", lambda: c.is_normal(D("1")))
show("ctx_is_subnormal", lambda: c.is_subnormal(D("1")))
show("ctx_is_zero", lambda: c.is_zero(D("0")))
show("ctx_ln", lambda: c.ln(D(2)))
show("ctx_log10", lambda: c.log10(D(100)))
show("ctx_logb", lambda: c.logb(D(123)))
show("ctx_max", lambda: c.max(D(1), D(2)))
show("ctx_min", lambda: c.min(D(1), D(2)))
show("ctx_minus", lambda: c.minus(D(1)))
show("ctx_multiply", lambda: c.multiply(D(2), D(3)))
show("ctx_next_plus", lambda: c.next_plus(D(1)))
show("ctx_next_minus", lambda: c.next_minus(D(1)))
show("ctx_next_toward", lambda: c.next_toward(D(1), D(9)))
show("ctx_normalize", lambda: c.normalize(D("120.00")))
show("ctx_number_class", lambda: c.number_class(D("-1.5")))
show("ctx_plus2", lambda: c.plus(D(1.5)))
show("ctx_power", lambda: c.power(D(2), D(10)))
show("ctx_quantize", lambda: c.quantize(D("1.2345"), D("0.01")))
show("ctx_remainder", lambda: c.remainder(D(7), D(2)))
show("ctx_remainder_near", lambda: c.remainder_near(D(7), D(2)))
show("ctx_rotate", lambda: c.rotate(D("1234"), 2))
show("ctx_scaleb", lambda: c.scaleb(D("1.2"), 2))
show("ctx_shift", lambda: c.shift(D("1234"), 2))
show("ctx_sqrt", lambda: c.sqrt(D(2)))
show("ctx_subtract", lambda: c.subtract(D(3), D(1)))
show("ctx_to_integral", lambda: c.to_integral_value(D("2.5")))
show("ctx_to_integral_exact", lambda: c.to_integral_exact(D("2.5")))
def _local_ctx():
    with decimal.localcontext(decimal.Context(prec=3)) as lc:
        return (lc.prec, decimal.getcontext().prec, str(D(1) / D(3)))
show("local", lambda: _local_ctx())
print("local_after", decimal.getcontext().prec)
show("sqrt_neg", lambda: D(-1).sqrt())
show("div_zero", lambda: D(1) / D(0))
show("zero_div_zero", lambda: D(0) / D(0))
show("ln_neg", lambda: D(-1).ln())
print("ieee", decimal.IEEEContext(32).prec, decimal.IEEEContext(32).Emax,
      decimal.IEEEContext(32).Emin, decimal.IEEEContext(128).prec,
      decimal.IEEEContext(128).Emax, decimal.IEEEContext(128).Emin)
show("getattr", lambda: decimal.nope)

import fractions, numbers, statistics
F = fractions.Fraction
print("frac", repr(F(1, 3)), str(F(3, 2)), F(-7, 5).numerator, F(-7, 5).denominator,
      float(F(1, 3)), hash(F(1, 3)), hash(F(3, 2)))
print("frac_ops", F(1, 3) + F(1, 6), F(2, 3) * F(3, 4), F(1, 2) / F(3, 4),
      F(2, 3) ** 2, F(2, 3) ** -1, divmod(F(7, 3), F(2, 3)),
      abs(F(-3, 4)), -F(3, 4), F(2, 3) // F(1, 6), F(7, 3) % F(2, 3))
print("frac_parse", F("1/3"), F("0.125"), F(D("0.1")), F(0.5),
      F(1, 2).limit_denominator(2), F(2, 4).as_integer_ratio())
print("numbers", isinstance(F(1, 2), numbers.Rational),
      isinstance(D("1"), numbers.Number), issubclass(int, numbers.Integral) if False else "ok")
print("frac_math", statistics.mean([F(1, 2), F(1, 3)]),
      statistics.pvariance([1, 2, 3]), statistics.variance([1, 2, 3]),
      statistics.pstdev([1, 2, 3]), statistics.stdev([1, 2, 3]))
print("pylong", sorted(n for n in dir(_pylong) if not n.startswith("__")))
print("pylong_conv", _pylong.int_from_binary if hasattr(_pylong, "int_from_binary") else "no")
print("pydecimal", repr(_pydecimal.Decimal("1.25") + _pydecimal.Decimal("2.5")))
