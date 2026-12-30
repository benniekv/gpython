# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 31 (PEP 750 t-strings).
# The golden file internal/pytypes/tests/tstrings_golden.txt is generated from CPython
# 3.15.2 and verified byte-identical under CPython 3.15.3 and bin/gpython.
# Every value, error text and SyntaxError position is produced by CPython
# 3.15.2 itself and re-printed here without set or dict iteration order.
# Expectations that would expose gpython's documented deviations (plain
# type names in generic operator errors, missing __match_args__ text and the
# phase 59 module carry) are covered by Go unit tests instead.


# The script directory is internal/pytypes/tests, whose string.py shadows the stdlib string
# package under CPython; drop it so string.templatelib resolves to the stdlib.
import sys
if sys.path:
    del sys.path[0]


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, "|", str(e))


doc = "pep750 t-strings"

x = 42
y = 3
w = 5
p = 2
a = [1, 2, 3]

# --- t-string values and reprs ---
show("repr_plain", lambda: t"abc{x}def")
show("strings_plain", lambda: t"abc{x}def".strings)
show("values_plain", lambda: t"abc{x}def".values)
show("interps_plain", lambda: t"abc{x}def".interpolations)
show("repr_conv", lambda: t"{x!r:>10}")
show("repr_nested_spec", lambda: t"{x:>{w}}")
show("repr_debug", lambda: t"{x=}")
show("repr_debug_space", lambda: t"{ x = }")
show("repr_debug_spec", lambda: t"{x=:>10}")
show("repr_braces", lambda: t"a{{b}}c")
show("repr_adjacent", lambda: t"a" t"b")
show("repr_adjacent_mixed", lambda: t"a{x}b" t"c")
show("repr_raw", lambda: tr"a\n{x}")
show("repr_escaped", lambda: t"a\n{x}")
show("repr_empty", lambda: t"")
show("repr_two_interps", lambda: t"{x}{y}")
show("repr_multi_spec", lambda: t"{y:{w}.{p}f}")
show("repr_conv_s", lambda: t"{x!s}")
show("repr_conv_a", lambda: t"{x!a}")
show("repr_lambda", lambda: t"{(lambda v: v * 2)(3)}")
show("repr_slice", lambda: t"{a[1:2]}")
show("repr_tuple", lambda: t"{x, y}")
show("repr_binop", lambda: t"{y + 1}")
show("repr_spec_empty", lambda: t"{x:}")
show("repr_upper", lambda: T"a{x}b")
show("repr_multiline", lambda: t"""line1
{x}
line3""")
show("repr_debug_comment", lambda: t"""{x # c
=}""")
show("repr_interp_source", lambda: t"{ x + y }".interpolations[0].expression)
show("str_plain", lambda: str(t"abc{x}def"))
show("fstring_of_template", lambda: f"{t'ab{x}cd'}")

# --- iteration ---
items = list(iter(t"abc {x} yz"))
show("iter_types", lambda: [type(v).__name__ for v in items])
show("iter_strings_and_values", lambda: [items[0], items[1].value, items[1].expression,
                                         items[1].conversion, items[1].format_spec, items[2]])
show("iter_value_only", lambda: list(iter(t"{1}")))
it = iter(t"{1}")
first = type(next(it)).__name__


def next_name(iterator):
    try:
        next(iterator)
        return "OK"
    except Exception as e:
        return type(e).__name__


show("iter_exhausted", lambda: (first, next_name(it), next_name(it)))
show("iter_type_meta", lambda: (type(iter(t"")).__name__, type(iter(t"")).__module__))


def make_iter():
    return type(iter(t""))()


show("iter_ctor", make_iter)

# --- Template construction ---
from string.templatelib import Template, Interpolation, convert

show("tpl_empty", lambda: Template())
show("tpl_single", lambda: Template("a"))
show("tpl_two_strings", lambda: Template("a", "b"))
show("tpl_interp_only", lambda: Template(Interpolation("Maria", "name", None, "")))
show("tpl_interp_string", lambda: Template(Interpolation("Maria", "name", None, ""), " is my name"))
show("tpl_string_interp", lambda: Template("Hello, ", Interpolation("Maria", "name", None, "")))
show("tpl_interp_string_interp", lambda: Template("Hello", ", ", Interpolation("Maria", "name", None, ""), "!"))
show("tpl_two_interps", lambda: Template(Interpolation("Maria", "name", None, ""), Interpolation("Python", "language", None, "")))
show("tpl_interp_strings", lambda: Template("a", Interpolation(1, "x"), "b", Interpolation(2, "y"), "c").strings)
show("tpl_interp_values", lambda: Template("a", Interpolation(1, "x"), "b", Interpolation(2, "y"), "c").values)
show("tpl_arg_int", lambda: Template(1))
show("tpl_arg_none", lambda: Template(None))
show("tpl_arg_bool", lambda: Template(True))
show("tpl_arg_str_ok", lambda: Template("a", 2))
show("tpl_kw", lambda: Template(x="a"))

# --- Interpolation construction ---
i = Interpolation("42", "y", "r", ">8")
show("interp_repr", lambda: i)
show("interp_attrs", lambda: (i.value, i.expression, i.conversion, i.format_spec))
show("interp_default", lambda: Interpolation(5))
show("interp_two", lambda: Interpolation("Maria", "name"))
show("interp_three", lambda: Interpolation("Maria", "name", "a"))
show("interp_kw", lambda: Interpolation(value=1, expression="x", conversion="s", format_spec=""))
show("interp_expr_kw", lambda: Interpolation(1, expression="x"))
show("interp_conv_none", lambda: Interpolation(1, conversion=None))
show("interp_convs", lambda: [Interpolation(1, "x", c, "").conversion for c in ("s", "a", "r", None)])
show("interp_missing", lambda: Interpolation())
show("interp_too_many", lambda: Interpolation(1, "x", "r", "f", "z"))
show("interp_unknown_kw", lambda: Interpolation(1, foo=2))
show("interp_duplicate", lambda: Interpolation(1, value=2))
show("interp_expr_int", lambda: Interpolation(1, 2))
show("interp_expr_none", lambda: Interpolation(1, None))
show("interp_conv_int", lambda: Interpolation(1, "x", 123, ""))
show("interp_conv_z", lambda: Interpolation(1, "x", "z", ""))
show("interp_conv_empty", lambda: Interpolation(1, "x", "", ""))
show("interp_conv_R", lambda: Interpolation(1, "x", "R", ""))
show("interp_spec_none", lambda: Interpolation(1, "x", "r", None))

# --- read-only attributes and dir ---
t = t"a{x!r:>8}b"
j = t.interpolations[0]


def setter(obj, name, value):
    try:
        setattr(obj, name, value)
        return "OK"
    except Exception as e:
        return type(e).__name__ + "|" + str(e)


def deleter(obj, name):
    try:
        delattr(obj, name)
        return "OK"
    except Exception as e:
        return type(e).__name__ + "|" + str(e)


show("set_strings", lambda: setter(t, "strings", 1))
show("set_interpolations", lambda: setter(t, "interpolations", 1))
show("del_strings", lambda: deleter(t, "strings"))
show("set_values", lambda: setter(t, "values", 1))
show("del_values", lambda: deleter(t, "values"))
show("set_value", lambda: setter(j, "value", 1))
show("set_expression", lambda: setter(j, "expression", 1))
show("set_conversion", lambda: setter(j, "conversion", 1))
show("set_format_spec", lambda: setter(j, "format_spec", 1))
show("del_value", lambda: deleter(j, "value"))
show("dir_template", lambda: sorted([n for n in dir(t) if not n.startswith("__")]))
show("dir_interp", lambda: sorted([n for n in dir(j) if not n.startswith("__")]))

# --- type metadata ---
show("type_meta_t", lambda: (Template.__module__, Template.__name__, Template.__qualname__, Template.__doc__))
show("type_meta_i", lambda: (Interpolation.__module__, Interpolation.__name__, Interpolation.__qualname__, Interpolation.__doc__))
show("match_args", lambda: Interpolation.__match_args__)
show("generic_alias", lambda: (repr(Template[int]), repr(Interpolation[int])))
show("module_name", lambda: __import__("string.templatelib").__name__)


def subclass(base):
    try:
        class Sub(base):
            pass
        return "accepted"
    except TypeError:
        return "rejected"


show("subclass_template", lambda: subclass(Template))
show("subclass_interp", lambda: subclass(Interpolation))
show("subclass_iter", lambda: subclass(type(iter(t""))))

# --- concatenation, equality and hashing ---
show("add_right", lambda: t + Template("c"))
show("add_left", lambda: Template("c") + t)
show("add_empty_right", lambda: Template("a") + Template())
show("add_empty_left", lambda: Template() + Template("a"))
show("add_str_error", lambda: t + "x")
show("eq_self", lambda: t == t)
show("eq_new", lambda: t == Template("a", Interpolation(42, "x", "r", ">8"), "b"))
show("ne_new", lambda: t != Template("a", Interpolation(42, "x", "r", ">8"), "b"))
show("eq_int", lambda: t == 1)
show("hash_is_int", lambda: isinstance(hash(t), int))
show("interp_eq_self", lambda: j == j)
show("interp_eq_new", lambda: j == Interpolation(42, "x", "r", ">8"))
show("interp_ne_new", lambda: j != Interpolation(42, "x", "r", ">8"))
show("interp_hash_is_int", lambda: isinstance(hash(j), int))
show("str_repr_same", lambda: str(t) == repr(t))

# --- convert ---
show("conv_none", lambda: convert("Café", None))
show("conv_s", lambda: convert("Café", "s"))
show("conv_r", lambda: convert("Café", "r"))
show("conv_a", lambda: convert("Café", "a"))
show("conv_kw", lambda: convert(1, conversion="s"))
show("conv_z", lambda: convert(1, "z"))
show("conv_int", lambda: convert(1, 1))
show("conv_missing0", lambda: convert())
show("conv_missing1", lambda: convert(1))
show("conv_missing_obj", lambda: convert(conversion="s"))
show("conv_too_many", lambda: convert(1, "s", 3))
show("conv_obj_kw", lambda: convert(obj=1, conversion="s"))
show("conv_bad_kw", lambda: convert(1, foo="s"))
show("conv_multiple", lambda: convert(1, "s", conversion="r"))

# --- error texts and positions ---
ERRORS = [
    't"abc',
    't"""abc',
    't"}"',
    't"{}"',
    't"{x"',
    't"{"',
    't"{{{"',
    't"{x!z}"',
    't"{x!}"',
    't"{x! r}"',
    't"{x!rs}"',
    't"{x!1}"',
    't"{!r}"',
    't"{:}"',
    't"{=}"',
    't"{x!r!s}"',
    't"{lambda x: x}"',
    't"{1 +}"',
    't"{-=}"',
    't"{x:{w}"',
    't"{x:{{}}"',
    't"{x:{w"',
    't"{x\'}"',
    't"{x:>\n}"',
    't"{x:\n}"',
    't"{x)]}"',
    't"{x(}"',
    't"{x[}"',
    't"a{',
    't"{x # comment}"',
    't"{x:{w:{p:{q}}}}"',
    't"a" "b"',
    't"a" f"b"',
    'f"a" t"b"',
    't"a" b"b"',
    't"a" t"b" "c"',
    'T"{x"',
    'T"}"',
    'TR"{x"',
    'rt"{x"',
]


def syntax_report(src):
    try:
        compile(src, "<tstring>", "eval")
    except SyntaxError as e:
        return (e.args[0], e.lineno, e.offset, e.end_lineno, e.end_offset)
    return ("OK",)


for index, src in enumerate(ERRORS):
    show("error_%02d_%s" % (index, src), lambda src=src: syntax_report(src))

doc = "finished"
