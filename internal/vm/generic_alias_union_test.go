// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 27 on the gpython VM: PEP 585 GenericAlias and PEP
// 604 UnionType across the compile/VM path. The program exercises builtin
// subscriptions, type[int], direct construction, alias calls and attribute
// forwarding, union operators and type.__or__, isinstance/issubclass with
// unions and aliases, the types module, annotations evaluated eagerly, and
// the measured CPython 3.15.2/3.15.3 error texts.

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

// genericAliasModuleCounter gives each runGenericAliasSource module a unique
// name.
var genericAliasModuleCounter int

// runGenericAliasSource compiles and executes src in a fresh module.
func runGenericAliasSource(t *testing.T, src string) error {
	t.Helper()
	code, err := compile.Compile(src, "<generic_alias_union>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	genericAliasModuleCounter++
	name := fmt.Sprintf("generic_alias_union_vm_mod_%d", genericAliasModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<generic_alias_union>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return err
}

// TestGenericAliasUnionRuntimeProgram runs one Python program asserting the
// phase 27 runtime behaviour measured from CPython 3.15.2 and 3.15.3.
func TestGenericAliasUnionRuntimeProgram(t *testing.T) {
	err := runGenericAliasSource(t, `
import types

# --- GenericAlias metadata and subscription ---
assert types.GenericAlias.__name__ == "GenericAlias"
assert types.GenericAlias.__module__ == "types"
assert types.GenericAlias.__qualname__ == "GenericAlias"
assert type(list[int]) is types.GenericAlias
assert type(list[int]).__name__ == "GenericAlias"
assert type(list[int]).__module__ == "types"
assert repr(type(list[int])) == "<class 'types.GenericAlias'>"
assert types.GenericAlias.__doc__.splitlines()[0] == "Represent a PEP 585 generic type"

a = list[int]
assert repr(a) == "list[int]"
assert str(a) == "list[int]"
assert a.__origin__ is list
assert a.__args__ == (int,)
assert a.__parameters__ == ()
assert repr(dict[str, int]) == "dict[str, int]"
assert dict[str, int].__args__ == (str, int)
assert repr(list[dict[str, int]]) == "list[dict[str, int]]"
assert list[dict[str, int]].__args__[0].__origin__ is dict
assert repr(tuple[int, ...]) == "tuple[int, ...]"
assert tuple[int, ...].__args__ == (int, Ellipsis)
assert repr(tuple[()]) == "tuple[()]"
assert tuple[()].__args__ == ()
assert repr(list[(int,)]) == "list[int]"
assert list[(int,)].__args__ == (int,)
assert repr(set[int]) == "set[int]"
assert repr(frozenset[int]) == "frozenset[int]"
assert repr(type[int]) == "type[int]"
assert type[int].__args__ == (int,)
assert repr(list[()]) == "list[()]"
assert list[()].__args__ == ()
assert list.__class_getitem__(int) == list[int]
assert not hasattr(type, "__class_getitem__")
assert not hasattr(int, "__class_getitem__")
assert hasattr(list, "__class_getitem__")

class C:
    value = 42

C.__module__ = "demo"
assert repr(types.GenericAlias(C, int)) == "demo.C[int]"
assert types.GenericAlias(C, int).__origin__ is C
assert types.GenericAlias(C, int).__args__ == (int,)
try:
    C[int]
    assert False, "plain user class should not be subscriptable"
except TypeError as e:
    assert str(e) == "type 'C' is not subscriptable", str(e)
try:
    int[int]
    assert False, "int should not be subscriptable"
except TypeError as e:
    assert str(e) == "type 'int' is not subscriptable", str(e)

# --- GenericAlias equality, hash, call and attribute forwarding ---
assert list[int] == list[int]
assert not (list[int] == list[str])
assert not (list[int] == int)
assert hash(list[int]) == hash(list[int])
assert hash(list[int]) != hash(list[str])
assert types.GenericAlias(list, int) == list[int]
assert types.GenericAlias(list, int) is not list[int]
assert hash(types.GenericAlias(list, int)) == hash(list[int])
assert list[int]([1]) == [1]
assert dict[str, int](a=1) == {"a": 1}
assert list(dict[str, int](a=1).keys()) == ["a"]
assert tuple[int]((1, 2)) == (1, 2)
assert set[int]([1]) == {1}
assert list[int].append is not None
assert list[int].__doc__ == list.__doc__
assert list[int].__name__ == "list"
assert list[int].__qualname__ == "list"
assert list[int].__module__ == "builtins"
assert list[int].__class__ is types.GenericAlias
assert types.GenericAlias(C, int).value == 42
try:
    list[int].nope
    assert False, "missing attribute should raise"
except AttributeError as e:
    assert str(e) == "type object 'list' has no attribute 'nope'", str(e)
try:
    types.GenericAlias(C, int).nope
    assert False, "missing attribute on user class alias should raise"
except AttributeError as e:
    assert str(e) == "type object 'C' has no attribute 'nope'", str(e)
try:
    list[int][str]
    assert False, "list[int][str] should raise"
except TypeError as e:
    assert str(e) == "list[int] is not a generic class", str(e)
try:
    type(list[int])[int]
    assert False, "GenericAlias type should not be subscriptable"
except TypeError as e:
    assert str(e) == "type 'types.GenericAlias' is not subscriptable", str(e)
assert repr(types.GenericAlias(1, int)) == "1[int]"
assert repr(types.GenericAlias(list[int], str)) == "list[int][str]"
assert repr(types.GenericAlias(None, int)) == "None[int]"
assert repr(types.GenericAlias(list, (int, str))) == "list[int, str]"
assert repr(types.GenericAlias(tuple, ())) == "tuple[()]"

# Calling an alias of a heap class sets __orig_class__ on the instance.
c_alias = types.GenericAlias(C, int)
c_inst = c_alias()
assert c_inst.__orig_class__ is c_alias
assert c_inst.value == 42

# --- UnionType metadata and behaviour ---
assert types.UnionType is type(int | str)
assert types.UnionType.__name__ == "Union"
assert types.UnionType.__module__ == "typing"
assert types.UnionType.__qualname__ == "Union"
assert repr(types.UnionType) == "<class 'typing.Union'>"
assert types.UnionType.__doc__ == "Represent a union type\n\nE.g. for int | str"
u = int | str
assert repr(u) == "int | str"
assert str(u) == "int | str"
assert u.__args__ == (int, str)
assert u.__origin__ is types.UnionType
assert u.__parameters__ == ()
assert u.__name__ == "Union"
assert u.__qualname__ == "Union"
assert u.__module__ == "typing"
assert isinstance(u, types.UnionType)
assert (int | int) is int
assert type(int | int) is type
assert (int | str | float).__args__ == (int, str, float)
assert repr((int | str) | list) == "int | str | list"
assert repr(int | (str | list)) == "int | str | list"
assert (int | str | int).__args__ == (int, str)
assert (int | str | int) == (int | str)
assert (int | str) == (str | int)
assert hash(int | str) == hash(str | int)
assert repr(str | int) == "str | int"
assert (int | str | float) != (int | str)
assert not ((int | str) == int)
assert repr(int | None) == "int | None"
assert (int | None).__args__ == (int, type(None))
assert repr(int | type(None)) == "int | None"
assert repr(int | None | None) == "int | None"
assert repr(None | int) == "None | int"
assert repr((int | str) | list) == "int | str | list"
assert repr((int | str) | (list | float)) == "int | str | list | float"
assert repr(list | (int | str)) == "list | int | str"
assert repr((int | str) | None) == "int | str | None"
assert repr(int | list[str]) == "int | list[str]"
assert repr(list[str] | int) == "list[str] | int"
assert repr(list[int] | list[str]) == "list[int] | list[str]"
assert repr((int | str) | list[int]) == "int | str | list[int]"
assert repr((int | str) | 1) == "int | str | 1"
assert repr(int | list[int] | dict[str, int]) == "int | list[int] | dict[str, int]"
assert repr(types.UnionType | int) == "<class 'typing.Union'> | int"
assert types.UnionType[int] is int
assert types.UnionType[int, int] is int
assert types.UnionType[int, str] == (int | str)
assert types.UnionType[str, int] == (str | int)
assert types.UnionType[(int, str)] == (int | str)
assert types.UnionType[int, str, float] == (int | str | float)
assert types.UnionType[int, str, int] == (int | str)
assert types.UnionType[int, None] == (int | None)
assert types.UnionType[list[int], int] == (list[int] | int)
assert types.UnionType[list[int]] == list[int]

try:
    int | "x"
    assert False, "int | 'x' should raise"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'type' and 'str'", str(e)
try:
    "x" | int
    assert False, "'x' | int should raise"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'str' and 'type'", str(e)
try:
    list[int] | "x"
    assert False, "list[int] | 'x' should raise"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'types.GenericAlias' and 'str'", str(e)
try:
    int | 1
    assert False, "int | 1 should raise"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'type' and 'int'", str(e)
try:
    None | None
    assert False, "None | None should raise"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'NoneType' and 'NoneType'", str(e)
try:
    types.UnionType[()]
    assert False, "empty union should raise"
except TypeError as e:
    assert str(e) == "Cannot take a Union of no types.", str(e)
try:
    (int | str)()
    assert False, "union instance should not be callable"
except TypeError as e:
    assert str(e) == "'typing.Union' object is not callable", str(e)
try:
    types.UnionType()
    assert False, "types.UnionType should disallow instantiation"
except TypeError as e:
    assert str(e) == "cannot create 'typing.Union' instances", str(e)
try:
    (int | str).nope
    assert False, "union attribute access should raise"
except AttributeError as e:
    assert str(e) == "'typing.Union' object has no attribute 'nope'", str(e)
try:
    (int | str)[int]
    assert False, "union subscription should raise"
except TypeError as e:
    assert str(e) == "int | str is not a generic class", str(e)

# type.__or__/type.__ror__ unbound and NotImplemented results
assert type.__or__(int, str) == (int | str)
assert type.__ror__(str, int) == (int | str)
assert type.__or__(int, None) == (int | None)
assert type.__ror__(int, None) == (None | int)
assert type.__or__(int, "x") is NotImplemented
assert type.__ror__(str, "x") is NotImplemented
assert list[int].__or__(1) is NotImplemented
assert list[int].__ror__(1) is NotImplemented
assert (int | str).__or__(list) == (int | str | list)
assert (int | str).__ror__(list) == (list | int | str)
try:
    type.__or__(int | str, float)
    assert False, "type.__or__ with a union receiver should raise"
except TypeError as e:
    assert str(e) == "descriptor '__or__' requires a 'type' object but received a 'typing.Union'", str(e)

# --- isinstance and issubclass with unions and aliases ---
assert isinstance(1, int | str)
assert not isinstance(1.0, int | str)
assert isinstance(None, int | None)
assert isinstance(None, None | int)
assert isinstance(1, None | int)
assert isinstance(int, type | str)
assert isinstance(1, int | str | float)
assert isinstance(int | str, types.UnionType)
assert not isinstance(int | str, type)
assert issubclass(int, int | str)
assert not issubclass(float, int | str)
assert issubclass(type(None), int | None)
assert issubclass(int, object | str)
assert not issubclass(types.UnionType, int | str)
for bad in (lambda: isinstance([1], list[int]),
            lambda: isinstance({}, dict[str, int]),
            lambda: isinstance([1], list[int] | int),
            lambda: issubclass(list, list[int])):
    try:
        bad()
        assert False, "subscripted alias in isinstance/issubclass should raise"
    except TypeError as e:
        assert str(e).endswith("argument 2 cannot be a parameterized generic"), str(e)
try:
    isinstance(1, "x")
    assert False, "isinstance arg 2 str should raise"
except TypeError as e:
    assert str(e) == "isinstance() arg 2 must be a type, a tuple of types, or a union", str(e)
try:
    issubclass(1, int)
    assert False, "issubclass arg 1 non-class should raise"
except TypeError as e:
    assert str(e) == "issubclass() arg 1 must be a class", str(e)
try:
    issubclass(int, "x")
    assert False, "issubclass arg 2 str should raise"
except TypeError as e:
    assert str(e) == "issubclass() arg 2 must be a class, a tuple of classes, or a union", str(e)
try:
    isinstance(1, int | "x")
    assert False, "union with str should raise while building"
except TypeError as e:
    assert str(e) == "unsupported operand type(s) for |: 'type' and 'str'", str(e)

# --- annotations evaluated eagerly at class, function and module scope ---
class D:
    x: list[int]
assert D.__annotations__["x"] == list[int]
def annotated(x: int | str) -> list[int]:
    return [1]
assert annotated.__annotations__["x"] == (int | str)
assert annotated.__annotations__["return"] == list[int]
module_value: int | str = 7
module_list: dict[str, list[int]] = {}
assert module_value == 7
assert module_list == {}
`)
	if err != nil {
		t.Fatalf("program failed: %v", err)
	}
}
