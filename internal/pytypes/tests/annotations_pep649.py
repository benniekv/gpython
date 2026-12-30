# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 30 (PEP 649 deferred annotations and
# __annotate__). The golden file internal/pytypes/tests/annotations_pep649_golden.txt is
# generated from CPython 3.15.2 and verified byte-identical under CPython
# 3.15.3 and bin/gpython.
#
# Recorded deviations avoided here:
#   - gpython's `type(function).__name__` returns the function __name__
#     property object (pre-existing class-dict lookup bug); the script uses
#     repr(type(f.__annotate__)) instead, which agrees.
#   - gpython's binary comparison error text differs from CPython 3.15
#     ("unsupported operand type(s) for >" vs "'>' not supported between
#     instances ..."); only the exception type is printed for bad format
#     values of a non-numeric type.
#   - gpython omits the function qualname prefix in call TypeError texts; the
#     positional-only format argument is checked by exception type only.
#   - gpython has no `type.__dict__`/module `__dict__` attribute and no
#     types.ModuleType() constructor; class internals and partial-module
#     caching are covered by Go tests instead of this script.
#   - `from __future__ import annotations` is a gpython no-op (annotations
#     still evaluate) and is not exercised here.
#   - function `__module__` is not exposed in gpython.

import sys


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, "|", str(e))


def show_type(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__)


# --- module-level annotations (PEP 649 module __annotate__) ---
mod_a: ModLater = 1
mod_b: str
if False:
    mod_cond: float

ModLater = int


def mod_ann_fn(x: ModLater) -> ModLater:
    pass


m = sys.modules[__name__]
show("module_annotations", lambda: m.__annotations__)
show("module_annotate_name", lambda: m.__annotate__.__name__)
show("module_annotate_qualname", lambda: m.__annotate__.__qualname__)
show("module_annotate_1", lambda: m.__annotate__(1))
show("module_annotate_2", lambda: m.__annotate__(2))
show("module_annotate_0", lambda: m.__annotate__(0))
show("module_annotate_neg", lambda: m.__annotate__(-1))
show_type("module_annotate_3", lambda: m.__annotate__(3))
show_type("module_annotate_4", lambda: m.__annotate__(4))
show_type("module_annotate_5", lambda: m.__annotate__(5))
show_type("module_annotate_str", lambda: m.__annotate__("x"))
show("module_annotate_true", lambda: m.__annotate__(True))
show_type("module_annotate_kw", lambda: m.__annotate__(format=1))
show("module_fn_annotations", lambda: mod_ann_fn.__annotations__)

# --- function annotations and laziness ---
calls = []


def ann_marker(tag):
    calls.append(tag)
    return int


def lazy(x: ann_marker("x")) -> ann_marker("r"):
    pass


show("lazy_before", lambda: list(calls))
show("lazy_ann", lambda: lazy.__annotations__)
show("lazy_after", lambda: list(calls))
show("lazy_ann_again", lambda: lazy.__annotations__)
show("lazy_after_again", lambda: list(calls))


def f(x: int, y: "str") -> bool:
    return True


show("f_type_repr", lambda: repr(type(f.__annotate__)))
show("f_annotate_name", lambda: f.__annotate__.__name__)
show("f_annotate_qualname", lambda: f.__annotate__.__qualname__)
show("f_fmt1", lambda: f.__annotate__(1))
show("f_fmt2", lambda: f.__annotate__(2))
show_type("f_fmt3", lambda: f.__annotate__(3))
show_type("f_fmt4", lambda: f.__annotate__(4))
show_type("f_fmt5", lambda: f.__annotate__(5))
show("f_fmt0", lambda: f.__annotate__(0))
show("f_fmtneg", lambda: f.__annotate__(-1))
show("f_fmttrue", lambda: f.__annotate__(True))
show_type("f_fmtstr", lambda: f.__annotate__("x"))
show_type("f_fmtnone", lambda: f.__annotate__(None))
show_type("f_kw", lambda: f.__annotate__(format=1))
show("f_annotations", lambda: f.__annotations__)
show("f_annotations_identity", lambda: f.__annotations__ is f.__annotations__)
show("f_dict_empty", lambda: f.__dict__ == {})

# return-only, no annotations, lambda, ellipsis
def ret_only() -> int:
    pass


show("ret_only_annotations", lambda: ret_only.__annotations__)
show("ret_only_qualname", lambda: ret_only.__annotate__.__qualname__)


def no_ann(a, b=2):
    pass


show("no_ann_annotate", lambda: repr(no_ann.__annotate__))
show("no_ann_annotations", lambda: no_ann.__annotations__)
lam = lambda x: x
show("lambda_annotate", lambda: repr(lam.__annotate__))
show("lambda_annotations", lambda: lam.__annotations__)


def ell(x: ...) -> ...:
    pass


show("ellipsis_fmt1", lambda: ell.__annotate__(1))
show("ellipsis_fmt2", lambda: ell.__annotate__(2))
show("ellipsis_annotations", lambda: ell.__annotations__)

# globals at access time
G = str


def seen_global(x: LaterGlobal):
    pass


show_type("seen_global_before", lambda: seen_global.__annotate__(1))
LaterGlobal = float
show("seen_global_after", lambda: seen_global.__annotations__)


# nested closure
def outer():
    T = int

    def inner(x: T):
        pass

    return inner


inn = outer()
show("inner_annotations", lambda: inn.__annotations__)
show("inner_qualname", lambda: inn.__annotate__.__qualname__)

# --- function descriptor cache / set / delete / replace ---
cache = []


def cf(x: int):
    pass


cf_orig = cf.__annotate__


def cf_spy(fmt):
    cache.append(fmt)
    return cf_orig(fmt)


cf.__annotate__ = cf_spy
show("cf_ann1", lambda: cf.__annotations__)
show("cf_calls1", lambda: list(cache))
show("cf_ann2", lambda: cf.__annotations__)
show("cf_calls2", lambda: list(cache))
cf.__annotate__ = lambda fmt: {"new": 1}
show("cf_replace", lambda: cf.__annotations__)
cf.__annotate__ = None
show("cf_none_keeps_cache", lambda: cf.__annotations__)
show("cf_delete_annotate", lambda: delattr(cf, "__annotate__"))
del cf.__annotations__
show("cf_after_del", lambda: cf.__annotations__)
cf.__annotations__ = {"q": 2}
show("cf_set_annotations", lambda: cf.__annotations__)
show("cf_set_bad", lambda: setattr(cf, "__annotations__", "bad"))
show("cf_set_none", lambda: setattr(cf, "__annotations__", None))
show("cf_after_set_none", lambda: cf.__annotations__)
show("cf_set_ann_int", lambda: setattr(cf, "__annotate__", 5))
show("cf_set_ann_true", lambda: setattr(cf, "__annotate__", True))
show("cf_set_ann_class", lambda: setattr(cf, "__annotate__", int))
show("cf_set_ann_none", lambda: setattr(cf, "__annotate__", None))
show("cf_ann_after_none", lambda: cf.__annotations__)
show("cf_bad_return", lambda: (setattr(cf, "__annotate__", lambda fmt: 5), cf.__annotations__))
show("cf_del_annotate_again", lambda: delattr(cf, "__annotate__"))

# --- class annotations ---
class C:
    class_int = int
    a: class_int
    class_str = str
    b: class_str = "x"


show("C_annotations", lambda: C.__annotations__)
show("C_annotate_1", lambda: C.__annotate__(1))
show("C_annotate_2", lambda: C.__annotate__(2))
show("C_annotate_qualname", lambda: C.__annotate__.__qualname__)
show("C_annotations_identity", lambda: C.__annotations__ is C.__annotations__)

G2 = float


class C2:
    a: G2
    G2 = int


show("C2_class_shadow", lambda: C2.__annotations__)


class Empty:
    pass


show("Empty_annotate", lambda: repr(Empty.__annotate__))
show("Empty_annotations", lambda: Empty.__annotations__)
show("Empty_annotations_identity", lambda: Empty.__annotations__ is Empty.__annotations__)
show("Empty_set_5", lambda: (setattr(Empty, "__annotations__", 5), Empty.__annotations__))
show("Empty_annotate_none", lambda: repr(Empty.__annotate__))


class CDel:
    pass


show("CDel_del_missing", lambda: delattr(CDel, "__annotations__"))
show("CDel_set_annotate_none", lambda: setattr(CDel, "__annotate__", None))
show("CDel_annotate_none", lambda: repr(CDel.__annotate__))
show("CDel_delete_annotate", lambda: delattr(CDel, "__annotate__"))


class CReplace:
    a: int


show("CReplace_annotations", lambda: CReplace.__annotations__)
CReplace.__annotate__ = lambda fmt: {"b": str}
show("CReplace_annotations2", lambda: CReplace.__annotations__)
CReplace.__annotate__ = None
show("CReplace_none_keeps_cache", lambda: CReplace.__annotations__)
CReplace.__annotations__ = {"c": float}
show("CReplace_set_annotations", lambda: CReplace.__annotations__)
show("CReplace_annotate_after_set", lambda: repr(CReplace.__annotate__))
show("CReplace_delete_annotations", lambda: delattr(CReplace, "__annotations__"))
show("CReplace_annotations_after_del", lambda: CReplace.__annotations__)


class CBad:
    a: int


CBad.__annotate__ = lambda fmt: 5
show("CBad_bad_return", lambda: CBad.__annotations__)
show("CBad_set_bad", lambda: setattr(CBad, "__annotate__", 5))
show_type("CBad_fmt_str", lambda: CBad.__annotate__("x"))

# class method annotations see the class namespace
class K:
    T = int

    def method(self, x: T) -> T:
        pass


show("K_method_annotations", lambda: K.method.__annotations__)
show("K_method_qualname", lambda: K.method.__annotate__.__qualname__)
show("K_class_annotate", lambda: repr(K.__annotate__))


class K2:
    class_val = int
    a: class_val
    class_str = str
    b: class_str


show("K2_later_namespace", lambda: K2.__annotations__)

# class annotation closure over an outer function variable
def outer_class():
    T = int

    class Inner:
        a: T

    return Inner


Inner = outer_class()
show("inner_class_annotations", lambda: Inner.__annotations__)
show("inner_class_qualname", lambda: Inner.__annotate__.__qualname__)

# --- conditional class annotations ---
class Cond:
    if False:
        a: int
    z: float


show("Cond_annotations", lambda: Cond.__annotations__)
show("Cond_annotate1", lambda: Cond.__annotate__(1))


class Cond2:
    if True:
        x: int
    else:
        x: str
    z: float


show("Cond2_annotations", lambda: Cond2.__annotations__)

# --- PEP 695 type parameters ---
def gf[T](x: T) -> T:
    pass


show("gf_annotations", lambda: (gf.__annotations__, gf.__type_params__))
show("gf_annotate2", lambda: gf.__annotate__(2))
show("gf_annotate_qualname", lambda: gf.__annotate__.__qualname__)


class GC[T]:
    x: T

    def method(self, y: T) -> T:
        pass


show("GC_annotations", lambda: (GC.__annotations__, GC.__type_params__))
show("GC_method_annotations", lambda: GC.method.__annotations__)
show("GC_annotate2", lambda: GC.__annotate__(2))

# --- module descriptor set/delete at the end ---
show("module_set_annotate_none", lambda: (setattr(m, "__annotate__", None), m.__annotations__, m.__annotate__))
show("module_set_annotate_bad", lambda: setattr(m, "__annotate__", 1))
show("module_delete_annotate", lambda: delattr(m, "__annotate__"))
show("module_set_annotations", lambda: (setattr(m, "__annotations__", 5), m.__annotations__))
show("module_delete_annotations", lambda: delattr(m, "__annotations__"))
show("module_annotations_recreated", lambda: m.__annotations__)
show("module_delete_annotations_again", lambda: delattr(m, "__annotations__"))
show("module_recreated2", lambda: m.__annotations__)

doc = "finished"
