# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 46 (soft keyword handling for match, case,
# type and lazy). The golden file internal/pytypes/tests/soft_keywords_golden.txt
# is generated from CPython 3.15.2 and verified byte-identical under CPython
# 3.15.3 and bin/gpython. The script exercises each soft keyword both as an
# ordinary identifier and as the keyword in its statement context, plus the
# measured SyntaxError text and four position attributes for the reserved
# positions. Only stable output is printed.

# --- type as the builtin before any rebinding -------------------------------

print("type_builtin", type(1).__name__)


def shadow_type():
    type = 42
    return type


print("type_shadow", shadow_type())
print("type_after_shadow", type(1).__name__)

# --- match, case, lazy and type as ordinary identifiers ---------------------

match = 1
print("id_match_assign", match)


def match():
    return 2


print("id_match_def", match())

case = 3
lazy = 4
print("id_case_lazy", case, lazy)


class type:
    attr = 5


print("id_class_type", type.__name__, type.attr)

type = 42
print("id_type_rebind", type)


class Holder:
    match = 10
    case = 20
    lazy = 30


h = Holder()
print("id_attr", h.match, h.case, h.lazy)


def params(case, lazy, match):
    return case + lazy + match


print("id_params", params(1, 2, 3))
print("id_kwargs", params(lazy=3, case=4, match=5))
print("id_comp", [match for match in range(3)],
      [case * 2 for case in range(3)], [lazy for lazy in range(2)])

# --- match and case as keywords at runtime ----------------------------------

def kind(v):
    match v:
        case 0:
            return "zero"
        case 1 if v:
            return "guard"
        case [a, b]:
            return ("seq", a, b)
        case {"k": n}:
            return ("map", n)
        case str() as s:
            return ("str", s)
        case match:
            return ("capture", match)


print("match_kw", kind(0), kind(1), kind([2, 3]), kind({"k": 4}),
      kind("s"), kind(9))


def wild(v):
    match v:
        case _:
            return "wild"


print("match_wildcard", wild(1))


def cap_case(v):
    match v:
        case case:
            return ("case_capture", case)


def cap_type(v):
    match v:
        case type:
            return ("type_capture", type)


def cap_lazy(v):
    match v:
        case lazy:
            return ("lazy_capture", lazy)


print("match_captures", cap_case(7), cap_type(8), cap_lazy(9))


def case_var_in_match(v):
    match v:
        case 1:
            case = 100
            return case


def match_var_in_body(v):
    match v:
        case 1:
            match = 200
            return match


print("match_body_names", case_var_in_match(1), match_var_in_body(1))


def shadow_then_stmt():
    match = [1, 2]
    match match:
        case [a, b]:
            return a + b


print("match_shadow_then_stmt", shadow_then_stmt())

# --- type as a statement at runtime -----------------------------------------

type Alias = int
print("type_alias", Alias.__name__)
type Generic[T] = list[T]
print("type_generic", Generic.__name__)


def type_in_func():
    type Inner = str
    return Inner


print("type_in_func", type_in_func().__name__)

# --- lazy as a statement at runtime -----------------------------------------

lazy = 5
print("before_lazy_import", lazy)
lazy import math
print("lazy_import", math.sqrt(16))
lazy from math import sqrt
print("lazy_from", sqrt(9))
lazy import math as m
print("lazy_as", m.sqrt(25))
print("after_lazy", lazy)

# --- compile outcomes and positions -----------------------------------------

def check(label, src):
    try:
        compile(src, "<soft_keywords>", "exec")
    except SyntaxError as e:
        print(label, "ERR", repr(e.args[0]), e.lineno, e.offset, e.end_lineno,
              e.end_offset)
    else:
        print(label, "OK")


CASES = [
    # Identifiers in every position CPython allows.
    ("id_match_assign", "match = 1"),
    ("id_match_print", "print(match)"),
    ("id_match_def", "def match():\n    return 1"),
    ("id_class_type", "class type:\n    pass"),
    ("id_type_assign", "type = 42"),
    ("id_attr", "x.match"),
    ("id_kwarg", "f(match=1)"),
    ("id_params", "def f(case, lazy):\n    return case, lazy"),
    ("id_case_in_match", "match 1:\n    case 1:\n        case = 2"),
    ("id_lazy_before_import", "lazy = 1\nlazy import os"),
    ("id_module_type", "import type"),
    ("id_from_module_type", "from type import x"),
    ("id_module_lazy", "import lazy"),
    ("id_from_module_lazy", "from lazy import x"),
    ("id_comp_match", "[match for match in range(3)]"),
    ("id_comp_case", "[case for case in range(3)]"),
    ("id_comp_type", "[type for type in range(3)]"),
    ("id_comp_lazy", "[lazy for lazy in range(3)]"),
    ("id_match_var_after", "match = [1, 2]\nmatch match:\n    case [a, b]:\n        pass"),
    ("id_case_assign", "case = 1"),
    ("id_lazy_assign", "lazy = 1"),
    ("id_lambda", "lambda match, case, type, lazy: (match, case, type, lazy)"),
    ("id_global", "def f():\n    global match\n    match = 1"),
    ("id_nonlocal", "def f():\n    match = 1\n    def g():\n        nonlocal match\n        match = 2"),
    ("id_operator", "match == 1"),
    ("id_in", "match in [1]"),
    ("id_tuple_assign", "match, case = 1, 2"),
    ("id_walrus", "(match := 1)"),
    ("id_fstring", "f'{match}'"),
    ("id_tstring", "t'{match}'"),
    # Soft keywords in their statement contexts.
    ("kw_match_case", "match x:\n    case 1:\n        pass"),
    ("kw_match_guard", "match x:\n    case 1 if y:\n        pass"),
    ("kw_match_wild", "match x:\n    case _:\n        pass"),
    ("kw_case_match", "match x:\n    case match:\n        pass"),
    ("kw_case_case", "match x:\n    case case:\n        pass"),
    ("kw_case_type", "match x:\n    case type:\n        pass"),
    ("kw_case_lazy", "match x:\n    case lazy:\n        pass"),
    ("kw_type_alias", "type X = int"),
    ("kw_type_generic", "type X[T] = list[T]"),
    ("kw_type_bound", "type X[T: int] = list[T]"),
    ("kw_type_default", "type X[T = int] = list[T]"),
    ("kw_type_star", "type X[*Ts] = tuple[*Ts]"),
    ("kw_type_union", "type X = int | str"),
    ("kw_type_keyword_name", "type type = int"),
    ("kw_lazy_import", "lazy import os"),
    ("kw_lazy_from", "lazy from os import path"),
    ("kw_lazy_import_as", "lazy import os as o"),
    ("kw_lazy_from_as", "lazy from os import path as p"),
    ("kw_match_in_if", "if 1:\n    match x:\n        case 1:\n            pass"),
    ("kw_type_in_if", "if 1:\n    type X = int"),
    ("kw_lazy_in_if", "if 1:\n    lazy import os"),
    ("kw_match_in_async", "async def f():\n    match x:\n        case 1:\n            pass"),
    ("kw_type_in_async", "async def f():\n    type X = int"),
    ("kw_match_backslash", "match \\\n    x:\n    case 1:\n        pass"),
    ("kw_match_multiline", "match (x,\n       y):\n    case (1, 2):\n        pass"),
    ("kw_match_semicolon", "match x:\n    case 1: a = 1; b = 2"),
    ("kw_match_tab", "match x:\n\tcase 1:\n\t\tpass"),
    # Reserved-position errors.
    ("err_case_assign_in_match", "match x:\n    case = 1"),
    ("err_match_no_colon", "match x\n    case 1:\n        pass"),
    ("err_case_top", "case 1:\n    pass"),
    ("err_case_in_if", "if 1:\n    case 1:\n        pass"),
    ("err_case_in_def", "def f():\n    case 1:\n        pass"),
    ("err_case_in_class", "class C:\n    case 1:\n        pass"),
    ("err_case_nested", "match x:\n    case 1:\n        case 2:\n            pass"),
    ("err_case_dedent", "match x:\n    case 1:\n        pass\ncase 2:\n    pass"),
    ("err_case_no_colon", "match x:\n    case 1"),
    ("err_case_no_body", "match x:\n    case 1:\n"),
    ("err_case_empty", "match x:\n    case:\n        pass"),
    ("err_case_guard_empty", "match x:\n    case 1 if:\n        pass"),
    ("err_match_no_case", "match x:\n    pass"),
    ("err_match_expr", "match x:\n    1"),
    ("err_match_no_indent", "match x:\ncase 1:\n    pass"),
    ("err_match_assign", "match x = 1"),
    ("err_type_no_equals", "type X int"),
    ("err_type_no_name", "type = "),
    ("err_type_end_of_line", "type X\n"),
    ("err_lazy_in_function", "def f():\n    lazy import os"),
    ("err_lazy_in_async", "async def f():\n    lazy import os"),
    ("err_lazy_in_class", "class C:\n    lazy import os"),
    ("err_lazy_in_try", "try:\n    lazy import os\nexcept ImportError:\n    pass"),
    ("err_lazy_from_function", "def f():\n    lazy from os import path"),
    ("err_lazy_star", "lazy from os import *"),
    ("err_lazy_import_keyword", "lazy import def"),
    ("err_lazy_lazy", "lazy lazy import os"),
    # The soft keywords are legal type parameter names in CPython 3.15.2.
    ("ok_typeparam_type", "def f[type]():\n    pass"),
    ("ok_typeparam_match", "def f[match]():\n    pass"),
    ("ok_typeparam_case", "def f[case]():\n    pass"),
    ("ok_typeparam_lazy", "def f[lazy]():\n    pass"),
    ("ok_typeparam_class", "class C[type]:\n    pass"),
    # Other positions where the grammar keeps a soft keyword as a name.
    ("ok_case_pattern_capture", "match x:\n    case case:\n        pass"),
    ("ok_match_pattern_class", "match x:\n    case match(type):\n        pass"),
    ("ok_match_guard_name", "match x:\n    case 1 if match:\n        pass"),
    ("ok_type_in_function", "def f():\n    type X = int"),
    ("ok_type_in_class", "class C:\n    type X = int"),
    ("ok_type_annotation", "def f(x: type) -> type:\n    pass"),
    ("ok_lazy_dotted_name", "lazy import lazy"),
    ("ok_lazy_as_lazy", "lazy import os as lazy"),
    ("ok_lazy_from_lazy", "lazy from lazy import lazy"),
    ("ok_underscore_assign", "_ = 1"),
    ("ok_underscore_param", "def f(_):\n    return _"),
    ("ok_underscore_attr", "x._"),
    ("ok_underscore_wild", "match x:\n    case _:\n        pass"),
]

for label, src in CASES:
    check(label, src)

doc = "finished"
