// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 28 on the gpython VM: PEP 695 type parameters and
// the `type` statement across compile/VM. The program asserts the alias
// metadata/lazy evaluation/subscription, the TypeVar/ParamSpec/TypeVarTuple
// attribute surface and variance, generic functions/classes/async functions,
// class namespace and enclosing function lazy scopes, PEP 696 defaults,
// unions and generic aliases over TypeVars, the typing shim, the soft keyword
// and the compile-time SyntaxError texts and positions measured from CPython
// 3.15.2/3.15.3.

package vm_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// typeParamModuleCounter gives each runTypeParamProgram module a unique name.
var typeParamModuleCounter int

// runTypeParamProgram compiles and executes src in a fresh module context and
// returns the error from RunCode.
func runTypeParamProgram(t *testing.T, src string) error {
	t.Helper()
	code, err := compile.Compile(src, "<type_params>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	typeParamModuleCounter++
	name := fmt.Sprintf("type_params_vm_mod_%d", typeParamModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<type_params>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return err
}

// TestTypeParamsRuntimeProgram runs the phase 28 Python runtime assertions.
func TestTypeParamsRuntimeProgram(t *testing.T) {
	err := runTypeParamProgram(t, `
import typing

# --- type alias basics and lazy evaluation ---
type X = int
assert repr(X) == "X"
assert X.__name__ == "X"
assert X.__qualname__ == "X"
assert X.__module__ == "__main__" or X.__module__.startswith("type_params_vm_mod")
assert X.__value__ is int
assert X.__type_params__ == ()
assert X.__parameters__ == ()
assert type(X).__name__ == "TypeAliasType"
assert type(X).__module__ == "typing"
assert X == X
assert X != int

calls = []
def make_value():
    calls.append(1)
    return list[int]
type Y = make_value()
assert calls == []
assert Y.__value__ == list[int]
assert len(calls) == 1
assert Y.__value__ == list[int]
assert len(calls) == 1

# globals at access time
G = 10
type Z = G
G = 20
assert Z.__value__ == 20

# lazy value inside a function sees the mutated cell
def outer_local():
    z = 1
    type L = z
    z = 2
    return L
L = outer_local()
assert L.__value__ == 2
assert L.__qualname__ == "outer_local.<locals>.L"

# alias in a class sees the class namespace, including later assignments
class K:
    A = 1
    type Y = A
    A = 2
assert K.Y.__qualname__ == "K.Y"
assert K.Y.__value__ == 2
class K4:
    B = int
    class C[T: B]:
        pass
assert K4.C.__type_params__[0].__bound__ is int

# an alias that raises retries on the next access
boom_calls = []
def boom():
    boom_calls.append(1)
    raise ValueError("boom")
type E = boom()
for i in range(2):
    try:
        E.__value__
        assert False, "expected ValueError"
    except ValueError as exc:
        assert str(exc) == "boom"
assert len(boom_calls) == 2

# --- generic type alias subscription ---
type A[T] = list[T]
assert repr(A) == "A"
assert len(A.__type_params__) == 1
assert A.__parameters__ == A.__type_params__
T = A.__type_params__[0]
assert T.__name__ == "T"
assert repr(T) == "T"
assert type(T).__name__ == "TypeVar"
assert type(T).__module__ == "typing"
assert T.__bound__ is None
assert T.__constraints__ == ()
assert T.__covariant__ is False
assert T.__contravariant__ is False
assert T.__infer_variance__ is True
assert repr(T.__default__) == "typing.NoDefault"
assert T.__module__ == "typing"
assert T.has_default() is False
assert A.__value__ == list[T]
assert A.__value__.__parameters__ == (T,)
assert repr(A[int]) == "__main__.A[int]" or repr(A[int]).endswith(".A[int]")
assert type(A[int]).__name__ == "GenericAlias"
assert type(A[int]).__module__ == "types"
assert A[int].__origin__ is A
assert A[int].__args__ == (int,)
assert A[int].__parameters__ == ()
assert A[int, str].__args__ == (int, str)
assert A[()].__args__ == ()
assert A[T].__parameters__ == (T,)
assert A[T][int].__args__ == (int,)
assert A[T][int].__parameters__ == ()
try:
    X[int]
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "Only generic type aliases are subscriptable"

# --- TypeVar attributes, bounds, constraints, defaults and laziness ---
type D[T: int, *Ts, **P] = int
DT, DTs, DP = D.__type_params__
assert (DT.__name__, type(DT).__name__) == ("T", "TypeVar")
assert (DTs.__name__, type(DTs).__name__) == ("Ts", "TypeVarTuple")
assert (DP.__name__, type(DP).__name__) == ("P", "ParamSpec")
assert DT.__bound__ is int
assert DTs.__bound__ is None
assert DP.__bound__ is None
assert repr(DTs) == "Ts" and repr(DP) == "P"
assert DTs.__infer_variance__ is True and DP.__infer_variance__ is True
type Con[T: (int, str)] = T
CT = Con.__type_params__[0]
assert CT.__bound__ is None
assert CT.__constraints__ == (int, str)

type Def[T = int, **P = ..., *Ts = *tuple[int, ...]] = int
defT, defP, defTs = Def.__type_params__
assert defT.__default__ is int and defT.has_default() is True
assert defP.__default__ is Ellipsis
assert repr(defTs.__default__) == "*tuple[int, ...]"
assert defTs.__default__.__unpacked__ is True
assert type(defTs.__default__).__name__ == "GenericAlias"

# lazy bound and default are evaluated once and errors are not cached
bound_calls = []
def bad_bound():
    bound_calls.append(1)
    raise ValueError("bound boom")
type BE[T: bad_bound()] = int
bt = BE.__type_params__[0]
for i in range(2):
    try:
        bt.__bound__
        assert False, "expected ValueError"
    except ValueError:
        pass
assert len(bound_calls) == 2
default_calls = []
def lazy_default():
    default_calls.append(1)
    return str
type LD[T = lazy_default()] = int
dt = LD.__type_params__[0]
assert dt.__default__ is str
assert dt.__default__ is str
assert len(default_calls) == 1

# bound/default see enclosing locals lazily
def outer_bound():
    B = int
    class C[T: B]:
        pass
    B = str
    return C
CB = outer_bound()
assert CB.__type_params__[0].__bound__ is str

# --- generic functions ---
def gf[T](x: T) -> T:
    "doc"
    return x
assert gf.__name__ == "gf"
assert len(gf.__type_params__) == 1
assert gf.__type_params__[0].__name__ == "T"
assert list(gf.__annotations__.keys()) == ["x", "return"]
assert gf.__annotations__["x"] is gf.__type_params__[0]
assert gf(1) == 1
assert gf.__qualname__ == "gf"

# defaults evaluate in the enclosing scope, annotations in the type param scope
GDEF = "outer"
def gd[T](x=GDEF, *, z=3):
    return (x, z)
assert gd.__defaults__ == ("outer",)
assert gd() == ("outer", 3)
assert gd(1, z=4) == (1, 4)

def gouter():
    y = 5
    def inner[T]() -> T:
        return (T, y)
    return inner
inner = gouter()
assert inner.__type_params__[0].__name__ == "T"
assert inner()[1] == 5
assert inner()[0] is inner.__type_params__[0]
assert inner.__qualname__ == "gouter.<locals>.inner"

def deco(fn):
    fn.tag = 1
    return fn
@deco
def decorated[T](x: T) -> T:
    return x
assert decorated.tag == 1
assert decorated.__type_params__[0].__name__ == "T"

def shadow[T](T):
    return T
assert shadow(4) == 4 and shadow.__type_params__[0].__name__ == "T"

async def af[T](x: T) -> T:
    return x
assert af.__type_params__[0].__name__ == "T"
c = af(7)
try:
    c.send(None)
    assert False, "expected StopIteration"
except StopIteration as exc:
    assert exc.value == 7

# --- generic classes ---
class C[T]:
    pass
assert len(C.__type_params__) == 1
assert C.__parameters__ == C.__type_params__
assert C[int].__origin__ is C
assert C[int].__args__ == (int,)
assert C[int].__parameters__ == ()
assert C.__type_params__[0].__name__ == "T"
assert C.__type_params__[0].__infer_variance__ is True
assert C.__class_getitem__(int) == C[int]
assert C[int]() is not None

class CBody[T]:
    attr = T
    def m(self):
        return T
assert CBody.attr is CBody.__type_params__[0]
assert CBody().m() is CBody.__type_params__[0]

class Base[T]:
    pass
class Sub[T](Base[T]):
    pass
assert Sub.__type_params__[0].__name__ == "T"
assert Sub[int].__origin__ is Sub

class DecClass[T]:
    pass
def deco_cls(cls):
    cls.tag = 2
    return cls
DecClass = deco_cls(DecClass)
assert DecClass.tag == 2 and DecClass.__type_params__[0].__name__ == "T"

@deco_cls
class DecClass2[T]:
    x = T
assert DecClass2.tag == 2 and DecClass2.x is DecClass2.__type_params__[0]

# PEP 560 __mro_entries__: class C(list[int]) and Base[T] bases resolve
class ListSub(list[int]):
    pass
assert issubclass(ListSub, list)

class KF:
    A = int
    def f[T](self, x: A) -> A:
        pass
assert KF.f.__annotations__ == {"x": int, "return": int}
assert KF.f.__type_params__[0].__name__ == "T"

# --- TypeVar unions, generic aliases over TypeVars ---
type LA[T] = list[T]
LT = LA.__type_params__[0]
assert repr(list[LT]) == "list[T]"
assert list[LT].__parameters__ == (LT,)
assert list[LT][int].__args__ == (int,)
u = LT | None
assert type(u).__name__ == "Union"
assert type(u).__module__ == "typing"
assert u.__args__ == (LT, type(None))
assert u.__parameters__ == (LT,)
assert repr(u) == "T | None"
assert repr(None | LT) == "None | T"
assert repr(int | LT) == "int | T"
assert (LT | LT) is LT

# --- typing shim constructors ---
assert typing.TypeVar.__name__ == "TypeVar"
assert typing.TypeVar.__module__ == "typing"
assert repr(typing.NoDefault) == "typing.NoDefault"
assert type(typing.NoDefault).__name__ == "NoDefaultType"
assert type(typing.NoDefault).__module__ == "builtins"
v = typing.TypeVar("V")
assert repr(v) == "~V"
assert v.__name__ == "V" and v.__module__ == __name__  # CPython 3.15: the caller module
assert v.__bound__ is None and v.__constraints__ == ()
assert v.__default__ is typing.NoDefault and v.has_default() is False
assert repr(typing.TypeVar("V", covariant=True)) == "+V"
assert repr(typing.TypeVar("V", contravariant=True)) == "-V"
assert repr(typing.TypeVar("V", infer_variance=True)) == "V"
assert typing.TypeVar("V", infer_variance=True).__infer_variance__ is True
vc = typing.TypeVar("V", int, str)
assert vc.__bound__ is None and vc.__constraints__ == (int, str)
vb = typing.TypeVar("V", bound=int)
assert vb.__bound__ is int
vd = typing.TypeVar("V", default=int)
assert vd.__default__ is int and vd.has_default() is True
try:
    typing.TypeVar("V", int, bound=float)
    assert False, "expected TypeError"
except TypeError:
    pass
try:
    typing.TypeVar("V", covariant=True, contravariant=True)
    assert False, "expected ValueError"
except ValueError as exc:
    assert str(exc) == "Bivariant types are not supported."
p = typing.ParamSpec("P")
assert repr(p) == "~P" and p.__bound__ is None and p.__module__ == __name__
ts = typing.TypeVarTuple("Ts")
assert repr(ts) == "~Ts" and ts.__bound__ is None and ts.__module__ == __name__
assert repr(typing.ParamSpec("P", infer_variance=True)) == "P"
assert repr(typing.TypeVarTuple("Ts", infer_variance=True)) == "Ts"

# --- type statement soft keyword and name binding ---
type = 42
type Shadow = int
assert type == 42 and Shadow.__value__ is int
del type
assert type(1) is int
def type_use(type):
    return type
assert type_use(3) == 3

# --- compile-time SyntaxErrors ---
def syntax_error(src):
    try:
        compile(src, "<x>", "exec")
    except SyntaxError as exc:
        return (exc.args[0], exc.lineno, exc.offset)
    return None

assert syntax_error("type X[T, T] = int") == ("duplicate type parameter 'T'", 1, 11)
assert syntax_error("def f[T, T](): pass") == ("duplicate type parameter 'T'", 1, 10)
assert syntax_error("class C[T, T]: pass") == ("duplicate type parameter 'T'", 1, 12)
assert syntax_error("type X[T=int, U] = int") == ("non-default type parameter 'U' follows default type parameter", 1, 15)
assert syntax_error("def f[T=int, U](): pass") == ("non-default type parameter 'U' follows default type parameter", 1, 14)
assert syntax_error("def f[T]():\n    def g():\n        nonlocal T") == ("nonlocal binding not allowed for type parameter 'T'", 3, 9)
assert syntax_error("type X[*Ts: int] = int")[0] == "cannot use bound with TypeVarTuple"
assert syntax_error("type X[*Ts: (int, str)] = int")[0] == "cannot use constraints with TypeVarTuple"
assert syntax_error("type X[**P: int] = int")[0] == "cannot use bound with ParamSpec"
assert syntax_error("type X[**P: (int, str)] = int")[0] == "cannot use constraints with ParamSpec"
assert syntax_error("def f[](): pass")[0] == "Type parameter list cannot be empty"
assert syntax_error("type X") == ("invalid syntax", 1, 7)
assert syntax_error("type X[T]: int = int") == ("invalid syntax", 1, 10)
# Accepted despite looking restrictive.
assert syntax_error("type X[T=int, *Ts = *tuple[int, ...], **P = ...] = int") is None
assert syntax_error("type X[**P, *Ts] = int") is None
assert syntax_error("def f[T, *Ts, **P, U](): pass") is None

# --- exec with globals lacking __name__ gives a module-less alias ---
ns = {}
exec("type Q = int\n", ns)
assert repr(ns["Q"]) == "Q"
assert ns["Q"].__qualname__ == "Q"
assert ns["Q"].__module__ is None
`)
	if err != nil {
		t.Fatalf("runtime program failed: %v", err)
	}
}
