"""Differential probe for phase 56 types and _types against CPython 3.15.3.

Covers SimpleNamespace behaviour, new_class/resolve_bases/prepare_class/
get_original_bases, DynamicClassAttribute, coroutine, types.__all__ and the
_types type object names. Golden generated from python3.15 (CPython 3.15.3).
"""

import types

def show(label, fn):
    try:
        v = fn()
        print(label, repr(v))
    except Exception as e:
        print(label, type(e).__name__, str(e))

# SimpleNamespace
n = types.SimpleNamespace(a=1, b="x")
n2 = types.SimpleNamespace(a=1, b="x")
n3 = types.SimpleNamespace(a=1)
show("ns repr", lambda: repr(n))
show("ns str", lambda: str(n))
show("ns attrs", lambda: (n.a, n.b))
show("ns eq", lambda: (n == n2, n == n3, n == 3))
show("ns ne", lambda: (n != n2, n != n3))
def _ns_order():
    try:
        types.SimpleNamespace(a=1) < types.SimpleNamespace(a=2)
    except Exception as e:
        return type(e).__name__
    return "no-error"
show("ns order", _ns_order)
show("ns reduce", lambda: n.__reduce__())
show("ns replace", lambda: repr(n.__replace__(a=5)))
show("ns empty", lambda: repr(types.SimpleNamespace()))
def _ns_hash():
    try:
        return hash(n)
    except Exception as e:
        return (type(e).__name__, str(e))
show("ns hash", _ns_hash)
show("ns module", lambda: types.SimpleNamespace.__module__)
show("ns qualname", lambda: types.SimpleNamespace.__qualname__)
n.c = 3
show("ns setattr", lambda: (n.c, sorted(n.__dict__.keys())))
def _ns_missing():
    try:
        return n.zzz
    except Exception as e:
        return type(e).__name__
show("ns missing", _ns_missing)

# new_class / helpers
C = types.new_class("C", (), {}, lambda ns: ns.update({"x": 1}))
show("new_class", lambda: (C.__name__, C.x))
show("new_class meta", lambda: types.new_class("D", (C,)))
show("resolve_bases", lambda: types.resolve_bases((int, str)))
show("get_original_bases int", lambda: types.get_original_bases(int))
show("get_original_bases C", lambda: types.get_original_bases(C))
show("get_original_bases bad", lambda: types.get_original_bases(42))
meta, ns, kw = types.prepare_class("E", (C,), {"metaclass": type, "z": 1})
show("prepare", lambda: (meta.__name__, sorted(ns.keys()), kw))
class WithOrig(list[str]):
    pass
show("orig", lambda: types.get_original_bases(WithOrig))

# DynamicClassAttribute
class DCA:
    def __init__(self):
        self._x = 1
    @types.DynamicClassAttribute
    def x(self):
        return self._x
d = DCA()
show("dca inst", lambda: d.x)
show("dca class", lambda: DCA.x)
class DCA2:
    @types.DynamicClassAttribute
    def y(self):
        return 1
    @classmethod
    def __getattr__(cls, name):
        return "class-" + name
show("dca getattr", lambda: DCA2.y)

# coroutine
def gen():
    yield 1
show("coro callable", lambda: types.coroutine(gen) is gen)
show("coro bad", lambda: types.coroutine(42))
show("all sorted", lambda: sorted(types.__all__) if hasattr(types, "__all__") else "no-all")
show("generator type", lambda: type((x for x in [1])).__name__ == types.GeneratorType.__name__)
show("lambda is function", lambda: types.LambdaType is types.FunctionType)
