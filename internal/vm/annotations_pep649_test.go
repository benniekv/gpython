// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 30 (PEP 649 deferred annotations and __annotate__)
// across compile and VM. Measured against CPython 3.15.2/3.15.3; the Python
// differential script internal/pytypes/tests/annotations_pep649.py covers the shared
// surface, and this file checks the Go-visible module/class/function
// descriptor semantics, the class/type dictionary keys, partial module
// execution and the exact error texts.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestPEP649RuntimeProgram runs the phase 30 Python runtime assertions.
func TestPEP649RuntimeProgram(t *testing.T) {
	err := runTypeParamProgram(t, `
import sys

# module annotations
mx: Money = 1
my: str
Money = int
m = sys.modules[__name__]
assert m.__annotations__ == {"mx": int, "my": str}
assert list(m.__annotations__.keys()) == ["mx", "my"]
assert m.__annotate__.__name__ == "__annotate__"
assert m.__annotate__.__qualname__ == "__annotate__"
assert m.__annotate__(1) == {"mx": int, "my": str}
assert m.__annotate__(2) == {"mx": int, "my": str}

# function annotations are lazy and cached
events = []
def marker(tag):
    events.append(tag)
    return int
def lazy(x: marker("x")) -> marker("r"):
    pass
assert events == []
assert lazy.__annotations__ == {"x": int, "return": int}
assert events == ["x", "r"]
assert lazy.__annotations__ is lazy.__annotations__
assert events == ["x", "r"]

def f(a: int, b: str = "z") -> bool:
    return True
assert f.__annotations__ == {"a": int, "b": str, "return": bool}
assert list(f.__annotations__.keys()) == ["a", "b", "return"]
assert f.__annotate__.__name__ == "__annotate__"
assert f.__annotate__.__qualname__ == "f.__annotate__"
assert f.__annotate__(1) == {"a": int, "b": str, "return": bool}

# format validation
for bad in (3, 4, 5):
    try:
        f.__annotate__(bad)
        assert False, "expected NotImplementedError"
    except NotImplementedError:
        pass
assert f.__annotate__(0) == f.__annotations__
assert f.__annotate__(-1) == f.__annotations__
assert f.__annotate__(True) == f.__annotations__
try:
    f.__annotate__("x")
    assert False, "expected TypeError"
except TypeError:
    pass
try:
    f.__annotate__(format=1)
    assert False, "expected TypeError"
except TypeError as exc:
    assert "positional-only arguments passed as keyword arguments: 'format'" in str(exc)

# function descriptor cache/replace/delete/set
calls = []
def cf(x: int):
    pass
orig = cf.__annotate__
def spy(fmt):
    calls.append(fmt)
    return orig(fmt)
cf.__annotate__ = spy
assert cf.__annotations__ == {"x": int}
assert calls == [1]
assert cf.__annotations__ == {"x": int}
assert calls == [1]
cf.__annotate__ = lambda fmt: {"new": 1}
assert cf.__annotations__ == {"new": 1}
cf.__annotate__ = None
assert cf.__annotations__ == {"new": 1}
try:
    del cf.__annotate__
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "__annotate__ cannot be deleted"
del cf.__annotations__
assert cf.__annotations__ == {}
cf.__annotations__ = {"q": 2}
assert cf.__annotations__ == {"q": 2}
assert cf.__annotate__ is None
try:
    cf.__annotations__ = "bad"
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "__annotations__ must be set to a dict object"
cf.__annotations__ = None
assert cf.__annotations__ == {}
try:
    cf.__annotate__ = 5
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "__annotate__ must be callable or None"
try:
    cf.__annotate__ = True
    assert False, "expected TypeError"
except TypeError:
    pass

# class annotations, classdict namespace at access time, conditional and methods
class C:
    A = int
    a: A
    B = str
    b: B = "x"
assert C.__annotations__ == {"a": int, "b": str}
assert C.__annotate__.__qualname__ == "C.__annotate__"
assert C.__annotate__(2) == {"a": int, "b": str}
assert C.__annotations__ is C.__annotations__

G = float
class Shadow:
    a: G
    G = int
assert Shadow.__annotations__ == {"a": int}

def outer():
    T = int
    class Inner:
        a: T
    def fn(x: T):
        pass
    return Inner, fn
Inner, nested_fn = outer()
assert Inner.__annotations__ == {"a": int}
assert Inner.__annotate__.__qualname__ == "outer.<locals>.Inner.__annotate__"
assert nested_fn.__annotations__ == {"x": int}
assert nested_fn.__annotate__.__qualname__ == "outer.<locals>.fn.__annotate__"

class MethodClass:
    T = int
    def method(self, x: T) -> str:
        pass
assert MethodClass.method.__annotations__ == {"x": int, "return": str}
assert MethodClass.method.__annotate__.__qualname__ == "MethodClass.method.__annotate__"
assert MethodClass.__annotate__ is None

class Cond:
    if False:
        hidden: int
    shown: float
assert Cond.__annotations__ == {"shown": float}
assert Cond.__annotate__(1) == {"shown": float}

class CondBoth:
    if True:
        x: int
    else:
        x: str
    z: float
assert CondBoth.__annotations__ == {"x": int, "z": float}

# generic annotations
def gf[T](x: T) -> T:
    return x
assert gf.__annotations__ == {"x": gf.__type_params__[0], "return": gf.__type_params__[0]}
assert gf.__annotate__.__qualname__ == "__annotate__"
class GC[T]:
    a: T
    def m(self, x: T) -> T:
        pass
assert GC.__annotations__ == {"a": GC.__type_params__[0]}
assert GC.m.__annotations__ == {"x": GC.__type_params__[0], "return": GC.__type_params__[0]}

# ellipsis, return only, no annotations, lambda
def ell(x: ...) -> ...:
    pass
assert ell.__annotations__ == {"x": ..., "return": ...}
def ret() -> int:
    pass
assert ret.__annotations__ == {"return": int}
def none(x):
    pass
assert none.__annotate__ is None
assert none.__annotations__ == {}
lam = lambda x: x
assert lam.__annotate__ is None
assert lam.__annotations__ == {}

# class descriptor operations
class Empty:
    pass
assert Empty.__annotate__ is None
assert Empty.__annotations__ == {}
Empty.__annotations__ = 5
assert Empty.__annotations__ == 5
try:
    Empty.__annotate__ = 5
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "__annotate__ must be callable or None"
try:
    del Empty.__annotate__
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "cannot delete __annotate__ attribute"

class BadRet:
    a: int
BadRet.__annotate__ = lambda fmt: 5
try:
    BadRet.__annotations__
    assert False, "expected TypeError"
except TypeError as exc:
    assert str(exc) == "__annotate__() must return a dict, not int"

ok = True
`)
	if err != nil {
		typeName, text := annotationErrorParts(t, err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
}

// TestPEP649ModulePartialExecution checks PEP 749's partial-module rule: a
// module that raises after one annotation has __annotate__ and
// __conditional_annotations__ but no __annotations__ global, and accessing
// __annotations__ evaluates only the annotation statement that executed and
// caches that partial dict on the module attribute access.
func TestPEP649ModulePartialExecution(t *testing.T) {
	run := runAnnotationSource(t, "a: int\nraise ValueError('boom')\nb: str\n")
	if run.err == nil {
		t.Fatal("module expected to raise ValueError, got nil")
	}
	if _, ok := run.mod.Globals.Get("__annotate__"); !ok {
		t.Error("partially executed module lacks __annotate__")
	}
	if _, ok := run.mod.Globals.Get("__conditional_annotations__"); !ok {
		t.Error("partially executed module lacks __conditional_annotations__")
	}
	if _, ok := run.mod.Globals.Get("__annotations__"); ok {
		t.Error("partially executed module has __annotations__ before attribute access")
	}
	ann := annotationDict(t, run.mod)
	if len(ann.Keys()) != 1 || ann.Keys()[0] != "a" {
		t.Errorf("partial module annotations = %v, want [a]", ann.Keys())
	}
	if v, ok := ann.Get("a"); !ok || v != pytypes.IntType {
		t.Errorf("partial module a = %#v (present %v), want int", v, ok)
	}
	// The attribute read caches the partial dict in the module globals.
	if _, ok := run.mod.Globals.Get("__annotations__"); !ok {
		t.Error("partial module __annotations__ was not cached in globals after access")
	}
}

// TestPEP649ClassInternals checks the CPython 3.15 class dictionary keys:
// __annotate_func__ (function or None) and __annotations_cache__ stored in
// the type dictionary, never __annotations__ itself; the empty-class lazily
// inserted None and cache; and class deletion removing both keys.
func TestPEP649ClassInternals(t *testing.T) {
	run := runAnnotationSource(t, "class C:\n    a: int\nclass D:\n    pass\nclass Cond:\n    if False:\n        a: int\n    z: float\n")
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	cObj, _ := run.mod.Globals.Get("C")
	c := cObj.(*pytypes.Type)
	if _, ok := c.Dict.Get("__annotate_func__"); !ok {
		t.Error("class C lacks __annotate_func__ in its dictionary")
	} else if _, ok := c.Dict.Get("__annotations_cache__"); ok {
		t.Error("class C has __annotations_cache__ before __annotations__ access")
	}
	if _, ok := c.Dict.Get("__annotations__"); ok {
		t.Error("class C stores __annotations__ in its dictionary, want the descriptor")
	}
	if _, err := pytypes.GetAttrString(c, "__annotations__"); err != nil {
		t.Fatalf("C.__annotations__ failed: %v", err)
	}
	if _, ok := c.Dict.Get("__annotations_cache__"); !ok {
		t.Error("class C __annotations__ access did not cache __annotations_cache__")
	}
	if err := pytypes.DeleteAttrString(c, "__annotations__"); err != nil {
		t.Fatalf("del C.__annotations__ failed: %v", err)
	}
	if _, ok := c.Dict.Get("__annotations_cache__"); ok {
		t.Error("del C.__annotations__ left __annotations_cache__")
	}
	if _, ok := c.Dict.Get("__annotate_func__"); ok {
		t.Error("del C.__annotations__ left __annotate_func__")
	}
	if err := pytypes.DeleteAttrString(c, "__annotations__"); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("second del C.__annotations__ error = %v, want AttributeError", err)
	}
	if _, err := pytypes.GetAttrString(c, "__annotations__"); err != nil {
		t.Fatalf("C.__annotations__ after delete failed: %v", err)
	}
	if _, ok := c.Dict.Get("__annotate_func__"); !ok {
		t.Error("C.__annotations__ after delete did not re-add __annotate_func__ None")
	}
	if v, ok := c.Dict.Get("__annotate_func__"); !ok || !isNone(v) {
		t.Errorf("C.__annotate_func__ after delete = %#v, want None", v)
	}

	dObj, _ := run.mod.Globals.Get("D")
	d := dObj.(*pytypes.Type)
	if _, ok := d.Dict.Get("__annotate_func__"); ok {
		t.Error("empty class D has __annotate_func__ before __annotate__/__annotations__ access")
	}
	if v, err := pytypes.GetAttrString(d, "__annotate__"); err != nil {
		t.Fatalf("D.__annotate__ failed: %v", err)
	} else if !isNone(v) {
		t.Errorf("D.__annotate__ = %#v, want None", v)
	}
	if _, ok := d.Dict.Get("__annotate_func__"); !ok {
		t.Error("D.__annotate__ getter did not insert __annotate_func__ None")
	}
	if ann := annotationDict(t, d); len(ann.Keys()) != 0 {
		t.Errorf("D.__annotations__ = %v, want empty", ann.Keys())
	}
	if _, ok := d.Dict.Get("__annotations_cache__"); !ok {
		t.Error("D.__annotations__ access did not insert __annotations_cache__")
	}

	condObj, _ := run.mod.Globals.Get("Cond")
	cond := condObj.(*pytypes.Type)
	if ann := annotationDict(t, cond); len(ann.Keys()) != 1 || ann.Keys()[0] != "z" {
		t.Errorf("Cond.__annotations__ = %v, want [z]", ann.Keys())
	}
}

// isNone reports whether v is pytypes.None (a helper so the test does not import
// the unexported predicate from py).
func isNone(v pytypes.Object) bool {
	return v == pytypes.None
}

// annotationPEP649ErrorText returns the str() text of an exception error.
func annotationPEP649ErrorText(t *testing.T, err error) (string, bool) {
	t.Helper()
	if err == nil {
		return "", false
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		if ei, isInfo := err.(pytypes.ExceptionInfo); isInfo {
			exc, ok = ei.Value.(*pytypes.Exception)
		}
	}
	if !ok {
		return "", false
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		return "", false
	}
	return text, true
}

// pep649BadCallable is a Python-callable Go object whose call returns int 5.
type pep649BadCallable struct{}

// Type reports the test callable's type.
func (pep649BadCallable) Type() *pytypes.Type { return pytypes.ObjectType }

// M__call__ returns int 5, an invalid __annotate__ result.
func (pep649BadCallable) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return pytypes.Int(5), nil
}
