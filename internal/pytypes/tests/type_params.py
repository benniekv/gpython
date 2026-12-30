# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 28 (PEP 695 type parameters and the `type`
# statement). The golden file internal/pytypes/tests/type_params_golden.txt is generated
# from CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and
# bin/gpython. The lines avoid gpython's recorded deviations: generic class
# subscription returns types.GenericAlias rather than typing._GenericAlias,
# annotations evaluate eagerly (phase 30 owns __annotate__), the typing shim
# is minimal (phase 57 owns the module), class reprs lack the module prefix
# and bool() is a pre-existing gpython gap.

import typing


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, "|", str(e))


# --- type alias basics and lazy evaluation ---
type X = int
show("X_repr", lambda: repr(X))
show("X_name", lambda: X.__name__)
show("X_qualname", lambda: X.__qualname__)
show("X_module", lambda: X.__module__)
show("X_value_is_int", lambda: X.__value__ is int)
show("X_type_params", lambda: X.__type_params__)
show("X_parameters", lambda: X.__parameters__)
show("X_type_name", lambda: type(X).__name__)
show("X_type_module", lambda: type(X).__module__)
show("X_eq", lambda: (X == X, X == int, X != int))

calls = []
def make_value():
    calls.append(1)
    return list[int]
type Y = make_value()
show("Y_calls_before", lambda: len(calls))
show("Y_value", lambda: Y.__value__)
show("Y_calls_one", lambda: len(calls))
show("Y_value_again", lambda: Y.__value__)
show("Y_calls_still_one", lambda: len(calls))

G = 10
type Z = G
G = 20
show("Z_lazy_global", lambda: Z.__value__)

def outer_local():
    z = 1
    type L = z
    z = 2
    return L
L = outer_local()
show("L_lazy_cell", lambda: L.__value__)
show("L_qualname", lambda: L.__qualname__)

class K:
    A = 1
    type KY = A
    A = 2
show("KY_qualname", lambda: K.KY.__qualname__)
show("KY_classdict_value", lambda: K.KY.__value__)
show("KY_module", lambda: K.KY.__module__)

class K4:
    B = int
    class KC[T: B]:
        pass
show("K4_bound", lambda: K4.KC.__type_params__[0].__bound__)

boom_calls = []
def boom():
    boom_calls.append(1)
    raise ValueError("boom")
type E = boom()
show("E_first", lambda: E.__value__)
show("E_second", lambda: E.__value__)
show("E_boom_calls", lambda: len(boom_calls))

# --- generic type alias subscription ---
type A[T] = list[T]
show("A_repr", lambda: repr(A))
show("A_type_params", lambda: A.__type_params__)
show("A_parameters_eq_type_params", lambda: A.__parameters__ == A.__type_params__)
T = A.__type_params__[0]
show("T_name", lambda: T.__name__)
show("T_repr", lambda: repr(T))
show("T_type_name", lambda: type(T).__name__)
show("T_type_module", lambda: type(T).__module__)
show("T_attrs", lambda: (T.__bound__, T.__constraints__, T.__covariant__,
                         T.__contravariant__, T.__infer_variance__))
show("T_default", lambda: repr(T.__default__))
show("T_module", lambda: T.__module__)
show("T_has_default", lambda: T.has_default())
show("A_value", lambda: A.__value__)
show("A_value_params", lambda: A.__value__.__parameters__)
show("A_int_repr", lambda: repr(A[int]))
show("A_int_type_name", lambda: type(A[int]).__name__)
show("A_int_type_module", lambda: type(A[int]).__module__)
show("A_int_origin_is_A", lambda: A[int].__origin__ is A)
show("A_int_args", lambda: A[int].__args__)
show("A_int_params", lambda: A[int].__parameters__)
show("A_int_str_args", lambda: A[int, str].__args__)
show("A_empty_args", lambda: A[()].__args__)
show("A_T_params", lambda: A[T].__parameters__)
show("A_T_int", lambda: (A[T][int].__args__, A[T][int].__parameters__))
show("X_subscript_error", lambda: X[int])

# --- TypeVar, ParamSpec, TypeVarTuple metadata and defaults ---
type D[T: int, *Ts, **P] = int
DT, DTs, DP = D.__type_params__
show("D_kinds", lambda: [(p.__name__, type(p).__name__) for p in (DT, DTs, DP)])
show("DT_bound", lambda: DT.__bound__)
show("DTs_bound", lambda: DTs.__bound__)
show("DP_bound", lambda: DP.__bound__)
show("D_reprs", lambda: (repr(DT), repr(DTs), repr(DP)))
show("D_infer", lambda: [p.__infer_variance__ for p in (DT, DTs, DP)])
type Con[T: (int, str)] = T
CT = Con.__type_params__[0]
show("Con_bound", lambda: CT.__bound__)
show("Con_constraints", lambda: CT.__constraints__)

type Def[T = int, **P = ..., *Ts = *tuple[int, ...]] = int
defT, defP, defTs = Def.__type_params__
show("Def_T_default", lambda: (defT.__default__, defT.has_default()))
show("Def_P_default", lambda: defP.__default__)
show("Def_Ts_default_repr", lambda: repr(defTs.__default__))
show("Def_Ts_unpacked", lambda: defTs.__default__.__unpacked__)
show("Def_Ts_type_name", lambda: type(defTs.__default__).__name__)

bound_calls = []
def bad_bound():
    bound_calls.append(1)
    raise ValueError("bound boom")
type BE[T: bad_bound()] = int
bt = BE.__type_params__[0]
show("BE_first", lambda: bt.__bound__)
show("BE_second", lambda: bt.__bound__)
show("BE_calls", lambda: len(bound_calls))
default_calls = []
def lazy_default():
    default_calls.append(1)
    return str
type LD[T = lazy_default()] = int
ldt = LD.__type_params__[0]
show("LD_default", lambda: ldt.__default__ is str)
show("LD_default_again", lambda: ldt.__default__ is str)
show("LD_calls", lambda: len(default_calls))

def outer_bound():
    B = int
    class C[T: B]:
        pass
    B = str
    return C
CB = outer_bound()
show("CB_lazy_bound", lambda: CB.__type_params__[0].__bound__)

# --- generic functions ---
def gf[T](x: T) -> T:
    return x
show("gf_name", lambda: gf.__name__)
show("gf_qualname", lambda: gf.__qualname__)
show("gf_type_params", lambda: gf.__type_params__)
show("gf_annotation_keys", lambda: list(gf.__annotations__.keys()))
show("gf_annotation_same_tv", lambda: gf.__annotations__["x"] is gf.__type_params__[0])
show("gf_call", lambda: gf(1))

GDEF = "outer"
def gd[T](x=GDEF, *, z=3):
    return (x, z)
show("gd_defaults", lambda: gd.__defaults__)
show("gd_call", lambda: gd())
show("gd_call2", lambda: gd(1, z=4))

def gouter():
    y = 5
    def inner[T]() -> T:
        return (T, y)
    return inner
inner = gouter()
show("inner_qualname", lambda: inner.__qualname__)
show("inner_call", lambda: inner() == (inner.__type_params__[0], 5))

def deco(fn):
    fn.tag = 1
    return fn
@deco
def decorated[T](x: T) -> T:
    return x
show("decorated", lambda: (decorated.tag, decorated.__type_params__[0].__name__, decorated(2)))

def shadow[T](T):
    return T
show("shadow", lambda: (shadow(4), shadow.__type_params__[0].__name__))

async def af[T](x: T) -> T:
    return x
show("af_type_params", lambda: af.__type_params__)
c = af(7)
try:
    c.send(None)
except StopIteration as e:
    show("af_result", lambda: e.value)

# --- generic classes ---
class C[T]:
    pass
show("C_type_params", lambda: C.__type_params__)
show("C_parameters", lambda: C.__parameters__)
show("C_origin_is_C", lambda: C[int].__origin__ is C)
show("C_args", lambda: C[int].__args__)
show("C_params", lambda: C[int].__parameters__)
show("C_repr_int", lambda: repr(C[int]))
show("C_class_getitem", lambda: C.__class_getitem__(int) == C[int])
show("C_call", lambda: C[int]() is not None)

class CBody[T]:
    attr = T
    def m(self):
        return T
show("CBody_attr", lambda: CBody.attr is CBody.__type_params__[0])
show("CBody_method", lambda: CBody().m() is CBody.__type_params__[0])

class Base[T]:
    pass
class Sub[T](Base[T]):
    pass
show("Sub_type_params", lambda: Sub.__type_params__[0].__name__)
show("Sub_int", lambda: (repr(Sub[int]), Sub[int].__args__))

def deco_cls(cls):
    cls.tag = 2
    return cls
@deco_cls
class DecClass[T]:
    x = T
show("DecClass", lambda: (DecClass.tag, DecClass.x is DecClass.__type_params__[0]))

class ListSub(list[int]):
    pass
show("ListSub_bases", lambda: issubclass(ListSub, list))

class KF:
    A = int
    def f[T](self, x: A) -> A:
        pass
show("KF_annotations", lambda: KF.f.__annotations__)
show("KF_type_params", lambda: KF.f.__type_params__)

# --- TypeVar unions and aliases ---
type LA[T] = list[T]
LT = LA.__type_params__[0]
show("list_LT_repr", lambda: repr(list[LT]))
show("list_LT_params", lambda: list[LT].__parameters__)
show("list_LT_int", lambda: list[LT][int].__args__)
u = LT | None
show("u_type", lambda: (type(u).__name__, type(u).__module__))
show("u_args", lambda: u.__args__)
show("u_params", lambda: u.__parameters__)
show("u_repr", lambda: repr(u))
show("none_u_repr", lambda: repr(None | LT))
show("int_u_repr", lambda: repr(int | LT))
show("u_self", lambda: (LT | LT) is LT)

# --- typing shim surface ---
show("typing_TypeVar", lambda: (typing.TypeVar.__name__, typing.TypeVar.__module__))
show("NoDefault", lambda: (repr(typing.NoDefault), type(typing.NoDefault).__name__,
                           type(typing.NoDefault).__module__))
v = typing.TypeVar("V")
show("v", lambda: (repr(v), v.__name__, v.__bound__, v.__constraints__,
                   v.__covariant__, v.__contravariant__, v.__infer_variance__,
                   repr(v.__default__), v.has_default()))
show("v_covariant", lambda: repr(typing.TypeVar("V", covariant=True)))
show("v_contravariant", lambda: repr(typing.TypeVar("V", contravariant=True)))
show("v_infer", lambda: (repr(typing.TypeVar("V", infer_variance=True)),
                         typing.TypeVar("V", infer_variance=True).__infer_variance__))
vc = typing.TypeVar("V", int, str)
show("v_constraints", lambda: (vc.__bound__, vc.__constraints__))
vb = typing.TypeVar("V", bound=int)
show("v_bound", lambda: vb.__bound__)
vd = typing.TypeVar("V", default=int)
show("v_default", lambda: (vd.__default__, vd.has_default()))
try:
    typing.TypeVar("V", int, bound=float)
except Exception as e:
    show("v_both_error_msg", lambda: type(e).__name__ + ": " + str(e))
p = typing.ParamSpec("P")
show("p", lambda: (repr(p), p.__name__, p.__bound__, p.has_default()))
ts = typing.TypeVarTuple("Ts")
show("ts", lambda: (repr(ts), ts.__name__, ts.__bound__, ts.has_default()))
show("ps_infer", lambda: repr(typing.ParamSpec("P", infer_variance=True)))
show("tst_infer", lambda: repr(typing.TypeVarTuple("Ts", infer_variance=True)))
show("ps_default", lambda: typing.ParamSpec("P", default=int).__default__)
zt = typing.TypeAliasType("Z", int, type_params=(v,))
show("zt", lambda: (repr(zt), zt.__name__, zt.__qualname__, zt.__value__,
                    zt.__type_params__, zt.__parameters__,
                    zt[int].__args__, zt[int].__origin__ is zt))

# --- soft keyword `type` ---
type = 42
type Shadow = int
show("soft_type", lambda: (type, Shadow.__value__ is int))
del type
show("builtin_type", lambda: type(1) is int)
def type_use(type):
    return type
show("type_param_name", lambda: type_use(3))

# --- compile-time SyntaxErrors ---
def error_of(label, src):
    try:
        compile(src, "<x>", "exec")
    except SyntaxError as e:
        msg = getattr(e, "msg", None)
        if msg is None:
            try:
                msg = e.args[0]
            except Exception:
                msg = str(e)
        print(label, "ERR", msg, e.lineno, e.offset)
    except Exception as e:
        print(label, "EXC", type(e).__name__, str(e))
    else:
        print(label, "OK")

error_of("err_dup_type", "type X[T, T] = int")
error_of("err_dup_def", "def f[T, T](): pass")
error_of("err_dup_class", "class C[T, T]: pass")
error_of("err_default_order_type", "type X[T=int, U] = int")
error_of("err_default_order_def", "def f[T=int, U](): pass")
error_of("err_default_order_class", "class C[T=int, U]: pass")
error_of("err_nonlocal", "def f[T]():\n    def g():\n        nonlocal T")
error_of("err_ts_bound", "type X[*Ts: int] = int")
error_of("err_ts_constraints", "type X[*Ts: (int, str)] = int")
error_of("err_ps_bound", "type X[**P: int] = int")
error_of("err_ps_constraints", "type X[**P: (int, str)] = int")
error_of("err_empty_params_def", "def f[](): pass")
error_of("err_empty_params_type", "type X[] = int")
error_of("err_empty_params_class", "class C[]: pass")
error_of("err_type_missing_eq", "type X")
error_of("err_type_colon", "type X[T]: int = int")
error_of("err_soft_type_ok", "type = 42\ntype X = type")
error_of("err_defaults_ok", "type X[T=int, *Ts = *tuple[int, ...], **P = ...] = int")
error_of("err_kinds_ok", "type X[**P, *Ts] = int")

# --- exec without __name__ ---
ns = {}
exec("type Q = int\n", ns)
show("Q_no_module", lambda: (repr(ns["Q"]), ns["Q"].__qualname__, ns["Q"].__module__))

doc = "finished"
