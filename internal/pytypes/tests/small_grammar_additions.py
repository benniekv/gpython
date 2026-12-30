# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 37 (small grammar additions): parenthesised
# context managers (Python 3.10), bracketless except and except* (PEP 758) and
# unpacking in comprehensions (PEP 798).
# The golden file internal/pytypes/tests/small_grammar_additions_golden.txt is
# generated from CPython 3.15.2 and verified byte-identical under CPython
# 3.15.3 and bin/gpython. It covers runtime results, evaluation order, target
# restoration, syntax errors with their message and range, and the measured
# runtime error texts. Lines that hit recorded gpython gaps are avoided:
# with () raising a non-context-manager error wording and function/set reprs.


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, str(e))


def syn(label, src):
    try:
        compile(src, "<x>", "exec")
        print(label, "=> accepted")
    except SyntaxError as e:
        print(
            label,
            "=> SyntaxError",
            repr(e.args[0]),
            getattr(e, "lineno", None),
            getattr(e, "offset", None),
            getattr(e, "end_lineno", None),
            getattr(e, "end_offset", None),
        )


# --- parenthesised context managers
class CM:
    def __init__(self, log, name):
        self.log = log
        self.name = name

    def __enter__(self):
        self.log.append("enter " + self.name)
        return self.name

    def __exit__(self, *args):
        self.log.append("exit " + self.name)
        return False


log1 = []
with (CM(log1, "a"), CM(log1, "b")):
    log1.append("body")
print("with_multi =>", repr(log1))

log2 = []
with (CM(log2, "a") as x, CM(log2, "b") as y,):
    log2.append(x + y)
print("with_as_trailing =>", repr(log2), repr((x, y)))

log3 = []
with (
    CM(log3, "a") as x,
    CM(log3, "b") as y,
):
    log3.append(x + y)
print("with_multiline =>", repr(log3))

log4 = []
with (CM(log4, "single")):
    log4.append("body")
print("with_single =>", repr(log4))

syn("with_err_colon", "with (a, b:):\n    pass\n")
syn("with_err_as", "with (a, b) as:\n    pass\n")


# --- bracketless except and except* (PEP 758)
def caught_758():
    try:
        raise KeyError("k")
    except ValueError, KeyError:
        return "caught"
    return "missed"


def caught_758_trailing():
    try:
        raise KeyError("k")
    except ValueError, KeyError,:
        return "caught"
    return "missed"


def caught_star_758():
    out = []
    try:
        raise ExceptionGroup("g", [ValueError("v"), KeyError("k"), TypeError("t")])
    except* ValueError, KeyError:
        out.append("vk")
    except* TypeError:
        out.append("t")
    return out


show("except_758", caught_758)
show("except_758_trailing", caught_758_trailing)
show("except_star_758", caught_star_758)

syn("except_as_err", "try:\n    pass\nexcept A, B as e:\n    pass\n")
syn("except_star_as_err", "try:\n    pass\nexcept* A, B as e:\n    pass\n")
syn("except_trailing_err", "try:\n    pass\nexcept A,\n    pass\n")


# --- unpacking in comprehensions (PEP 798)
vals = [[1, 2], [3], [], [4, 5, 6]]
dicts = [{"a": 1}, {"b": 2, "c": 3}, {}]

show("list_star", lambda: [*L for L in vals])
show("list_star_if", lambda: [*L for L in vals if L])
show("set_star", lambda: sorted({*L for L in vals}))
show("gen_star", lambda: list((*L for L in vals)))
show("dict_star", lambda: {**d for d in dicts})
show("dict_star_if", lambda: {**d for d in dicts if d})
show("nested_star", lambda: [*L for L in vals for x in L])
show("gen_nested", lambda: list((*a for a in [[1, 2], [], [3]] for x in a)))
show("dict_override", lambda: {**x for x in [{"a": 1, "b": 2}, {"a": 3}]})
show("list_empty", lambda: [*x for x in []])
show("dict_empty", lambda: {**x for x in []})


class Map:
    def keys(self):
        return ["a", "b"]

    def __getitem__(self, key):
        return key.upper()


show("dict_custom", lambda: {**m for m in [Map()]})


def restore():
    x = 9
    r = [*x for x in [[1], [2]]]
    g = list((*x for x in [[1], [2]]))
    return r, g, x


show("restore", restore)


def closure():
    y = 10
    a = [*(lambda: [y + x])() for x in [1, 2]]
    b = list((*(lambda: [y + x])() for x in [1, 2]))
    return a, b


show("closure", closure)


def walrus_798():
    return [*y for x in [[1]] if (y := x)]


show("walrus", walrus_798)


show("list_noniter", lambda: [*x for x in [1]])
show("set_noniter", lambda: {*x for x in [1]})
show("gen_noniter", lambda: list((*x for x in [1])))
show("dict_noniter", lambda: {**x for x in [1]})

syn("dict_key_err", "x = {**d: 1 for d in dicts}\n")
syn("dict_value_err", "x = {1: **d for d in dicts}\n")
syn("list_mixing_err", "x = [*L, 1 for L in lists]\n")
syn("dict_mixing_err", "x = {**d, 1: 2 for d in dicts}\n")
syn("list_dictunpack_err", "x = [**d for d in dicts]\n")
syn("gen_dictunpack_err", "x = (**d for d in dicts)\n")

syn("async_list_star", "async def f(ait):\n    return [*x async for x in ait]\n")
syn("async_gen_star", "async def f(ait):\n    return (*x async for x in ait)\n")

doc = "finished"
