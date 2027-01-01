// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 28's runtime objects in internal/python/typeparam.go: the TypeVar,
// ParamSpec, TypeVarTuple and TypeAliasType types with CPython 3.15's measured
// names/module, the type parameter attributes and lazy bound/default thunks,
// variance inference and reprs, identity equality and hashing, union
// composition, GenericAlias parameter collection and substitution with real
// TypeVars, the TypeAliasType lazy value/cache/error-retry and subscription,
// the direct constructors and the NoDefault sentinel.

package pytypes

import (
	"strings"
	"testing"
)

// tpTestThunk is a zero-argument callable Object used to count lazy bound and
// default evaluations and to return a fixed value or error.
type tpTestThunk struct {
	calls  int
	result Object
	err    error
}

// Type of this object
func (*tpTestThunk) Type() *Type { return ObjectType }

// M__call__ records the call and returns the configured result or error.
func (th *tpTestThunk) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	th.calls++
	if th.err != nil {
		return nil, th.err
	}
	return th.result, nil
}

// tpAttr returns obj.name through GetAttrString.
func tpAttr(t *testing.T, obj Object, name string) Object {
	t.Helper()
	res, err := GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%v, %q) failed: %v", obj, name, err)
	}
	return res
}

// tpRepr returns repr(obj) as a string.
func tpRepr(t *testing.T, obj Object) string {
	t.Helper()
	s, err := ReprAsString(obj)
	if err != nil {
		t.Fatalf("ReprAsString(%v) failed: %v", obj, err)
	}
	return s
}

// TestTypeParamMetadata checks the type objects' names, modules and docs and
// the NoDefault sentinel's type and repr.
func TestTypeParamMetadata(t *testing.T) {
	for _, tc := range []struct {
		typ  *Type
		name string
	}{
		{TypeVarType, "TypeVar"},
		{ParamSpecType, "ParamSpec"},
		{TypeVarTupleType, "TypeVarTuple"},
		{TypeAliasTypeType, "TypeAliasType"},
		{NoDefaultType, "NoDefaultType"},
	} {
		if tc.typ.Name != tc.name {
			t.Errorf("%s Name = %q", tc.name, tc.typ.Name)
		}
	}
	for _, typ := range []*Type{TypeVarType, ParamSpecType, TypeVarTupleType, TypeAliasTypeType} {
		if typ.Module != "typing" {
			t.Errorf("%s Module = %q, want typing", typ.Name, typ.Module)
		}
		if got := tpAttr(t, typ, "__module__"); got != String("typing") {
			t.Errorf("%s.__module__ = %v, want typing", typ.Name, got)
		}
	}
	if got := tpAttr(t, NoDefaultType, "__module__"); got != String("builtins") {
		t.Errorf("NoDefaultType.__module__ = %v, want builtins", got)
	}
	if got := tpRepr(t, NoDefault); got != "typing.NoDefault" {
		t.Errorf("repr(NoDefault) = %q", got)
	}
	if got, err := StrAsString(NoDefault); err != nil || got != "typing.NoDefault" {
		t.Errorf("str(NoDefault) = %q, %v", got, err)
	}
}

// TestTypeVarConstructorAndAttributes checks typing.TypeVar construction and
// the measured attribute surface for the direct constructor.
func TestTypeVarConstructorAndAttributes(t *testing.T) {
	call := func(args Tuple, kwargs StringDict) Object {
		t.Helper()
		obj, err := Call(TypeVarType, args, kwargs)
		if err != nil {
			t.Fatalf("TypeVar(%v, %v) failed: %v", args, kwargs, err)
		}
		return obj
	}
	empty := func() StringDict { return NewStringDict() }

	v := call(Tuple{String("V")}, empty())
	if v.Type() != TypeVarType {
		t.Errorf("TypeVar().Type() = %v", v.Type())
	}
	if got := tpRepr(t, v); got != "~V" {
		t.Errorf("repr = %q, want ~V", got)
	}
	if got := tpAttr(t, v, "__name__"); got != String("V") {
		t.Errorf("__name__ = %v", got)
	}
	if got := tpAttr(t, v, "__module__"); got != String("typing") {
		t.Errorf("__module__ = %v", got)
	}
	if got := tpAttr(t, v, "__bound__"); got != None {
		t.Errorf("__bound__ = %v, want None", got)
	}
	if got := tpAttr(t, v, "__constraints__"); !tupleEqual(got, Tuple{}) {
		t.Errorf("__constraints__ = %v", got)
	}
	if got := tpAttr(t, v, "__default__"); got != NoDefault {
		t.Errorf("__default__ = %v, want NoDefault", got)
	}
	if got := tpAttr(t, v, "__covariant__"); got != False {
		t.Errorf("__covariant__ = %v", got)
	}
	if got := tpAttr(t, v, "__contravariant__"); got != False {
		t.Errorf("__contravariant__ = %v", got)
	}
	if got := tpAttr(t, v, "__infer_variance__"); got != False {
		t.Errorf("__infer_variance__ = %v", got)
	}
	// has_default() method through Type.Dict.
	hasDefault, err := Call(tpAttr(t, v, "has_default"), nil, empty())
	if err != nil || hasDefault != False {
		t.Errorf("has_default() = %v, %v", hasDefault, err)
	}

	variant := call(Tuple{String("V")}, NewStringDictFromItems(DictItem{Key: "covariant", Value: True}))
	if tpRepr(t, variant) != "+V" || tpAttr(t, variant, "__covariant__") != True {
		t.Errorf("covariant repr/attr = %q/%v", tpRepr(t, variant), tpAttr(t, variant, "__covariant__"))
	}
	contra := call(Tuple{String("V")}, NewStringDictFromItems(DictItem{Key: "contravariant", Value: True}))
	if tpRepr(t, contra) != "-V" || tpAttr(t, contra, "__contravariant__") != True {
		t.Errorf("contravariant repr/attr = %q/%v", tpRepr(t, contra), tpAttr(t, contra, "__contravariant__"))
	}
	infer := call(Tuple{String("V")}, NewStringDictFromItems(DictItem{Key: "infer_variance", Value: True}))
	if tpRepr(t, infer) != "V" || tpAttr(t, infer, "__infer_variance__") != True {
		t.Errorf("infer_variance repr/attr = %q/%v", tpRepr(t, infer), tpAttr(t, infer, "__infer_variance__"))
	}

	constrained := call(Tuple{String("V"), IntType, StringType}, empty())
	if got := tpRepr(t, constrained); got != "~V" {
		t.Errorf("constrained repr = %q", got)
	}
	if got := tpAttr(t, constrained, "__bound__"); got != None {
		t.Errorf("constrained __bound__ = %v, want None", got)
	}
	if got := tpAttr(t, constrained, "__constraints__"); !tupleEqual(got, Tuple{IntType, StringType}) {
		t.Errorf("constrained __constraints__ = %v", got)
	}
	bound := call(Tuple{String("V")}, NewStringDictFromItems(DictItem{Key: "bound", Value: IntType}))
	if got := tpAttr(t, bound, "__bound__"); got != IntType {
		t.Errorf("bound __bound__ = %v, want int", got)
	}
	defaulted := call(Tuple{String("V")}, NewStringDictFromItems(
		DictItem{Key: "default", Value: IntType}, DictItem{Key: "infer_variance", Value: True}))
	if got := tpRepr(t, defaulted); got != "V" {
		t.Errorf("defaulted repr = %q, want V", got)
	}
	if got := tpAttr(t, defaulted, "__default__"); got != IntType {
		t.Errorf("__default__ = %v, want int", got)
	}
	hd, err := Call(tpAttr(t, defaulted, "has_default"), nil, empty())
	if err != nil || hd != True {
		t.Errorf("defaulted has_default() = %v, %v", hd, err)
	}

	// Constructor errors.
	if _, err := Call(TypeVarType, Tuple{String("V"), IntType, StringType},
		NewStringDictFromItems(DictItem{Key: "bound", Value: StringType})); err == nil {
		t.Error("TypeVar with constraints and bound succeeded, want TypeError")
	} else if !IsException(TypeError, err) || !strings.Contains(err.Error(), "Constraints cannot be combined with bound=...") {
		t.Errorf("constraints+bound error = %v", err)
	}
	if _, err := Call(TypeVarType, Tuple{String("V")},
		NewStringDictFromItems(DictItem{Key: "covariant", Value: True}, DictItem{Key: "contravariant", Value: True})); err == nil {
		t.Error("both covariant and contravariant succeeded")
	}
	if _, err := Call(TypeVarType, Tuple{Int(1)}, empty()); !IsException(TypeError, err) {
		t.Errorf("non-str name error = %v, want TypeError", err)
	}
	if _, err := Call(TypeVarType, Tuple{String("V"), IntType}, empty()); !IsException(TypeError, err) ||
		!strings.Contains(err.Error(), "A single constraint is not allowed") {
		t.Errorf("single constraint error = %v, want 'A single constraint is not allowed'", err)
	}
}

// tupleEqual reports whether obj is a Tuple with the given elements by
// identity/equality.
func tupleEqual(obj Object, want Tuple) bool {
	tup, ok := obj.(Tuple)
	if !ok || len(tup) != len(want) {
		return false
	}
	for i := range want {
		if tup[i] != want[i] {
			return false
		}
	}
	return true
}

// TestParamSpecAndTypeVarTuple checks the other two constructor surfaces:
// names/module, repr, __bound__ None, missing __constraints__ and defaults.
func TestParamSpecAndTypeVarTuple(t *testing.T) {
	for _, tc := range []struct {
		typ  *Type
		name string
		repr string
	}{
		{ParamSpecType, "ParamSpec", "~P"},
		{TypeVarTupleType, "TypeVarTuple", "~T"},
	} {
		obj, err := Call(tc.typ, Tuple{String(tc.name[0:1])}, NewStringDict())
		if err != nil {
			t.Fatalf("%s() failed: %v", tc.name, err)
		}
		if obj.Type() != tc.typ {
			t.Errorf("%s Type() = %v", tc.name, obj.Type())
		}
		if got := tpRepr(t, obj); got != "~"+string(tc.name[0]) {
			t.Errorf("%s repr = %q, want ~%s", tc.name, got, string(tc.name[0]))
		}
		if got := tpAttr(t, obj, "__bound__"); got != None {
			t.Errorf("%s __bound__ = %v, want None", tc.name, got)
		}
		if _, err := GetAttrString(obj, "__constraints__"); !IsException(AttributeError, err) {
			t.Errorf("%s __constraints__ error = %v, want AttributeError", tc.name, err)
		}
		def, err := Call(tc.typ, Tuple{String("X")}, NewStringDictFromItems(DictItem{Key: "default", Value: IntType}))
		if err != nil {
			t.Fatalf("%s(default=int) failed: %v", tc.name, err)
		}
		if got := tpAttr(t, def, "__default__"); got != IntType {
			t.Errorf("%s __default__ = %v, want int", tc.name, got)
		}
	}
}

// TestNewTypeParamLazy checks the compiler-facing NewTypeParam constructor:
// inference of variance, lazy bound/default thunks with caching, constraint
// detection from a tuple bound, absent bound/default and error retry.
func TestNewTypeParamLazy(t *testing.T) {
	for _, tc := range []struct {
		kind int
		name string
		typ  *Type
	}{
		{TypeParamKindTypeVar, "T", TypeVarType},
		{TypeParamKindTypeVarTuple, "Ts", TypeVarTupleType},
		{TypeParamKindParamSpec, "P", ParamSpecType},
	} {
		obj, err := NewTypeParam(tc.kind, tc.name, nil, nil)
		if err != nil {
			t.Fatalf("NewTypeParam(%d) failed: %v", tc.kind, err)
		}
		if obj.Type() != tc.typ {
			t.Errorf("kind %d Type() = %v", tc.kind, obj.Type())
		}
		if got := tpRepr(t, obj); got != tc.name {
			t.Errorf("repr = %q, want %q (PEP 695 infer_variance omits ~)", got, tc.name)
		}
		if got := tpAttr(t, obj, "__infer_variance__"); got != True {
			t.Errorf("__infer_variance__ = %v, want True", got)
		}
		if got := tpAttr(t, obj, "__bound__"); got != None {
			t.Errorf("__bound__ = %v, want None", got)
		}
		if got := tpAttr(t, obj, "__default__"); got != NoDefault {
			t.Errorf("__default__ = %v, want NoDefault", got)
		}
		hd, err := Call(tpAttr(t, obj, "has_default"), nil, NewStringDict())
		if err != nil || hd != False {
			t.Errorf("has_default() = %v, %v", hd, err)
		}
	}

	// Lazy bound thunk returning a tuple becomes constraints, cached after one
	// evaluation.
	boundThunk := &tpTestThunk{result: Tuple{IntType, StringType}}
	obj, err := NewTypeParam(TypeParamKindTypeVar, "T", boundThunk, nil)
	if err != nil {
		t.Fatalf("NewTypeParam bound failed: %v", err)
	}
	if got := tpAttr(t, obj, "__bound__"); got != None {
		t.Errorf("constraints __bound__ = %v, want None", got)
	}
	if got := tpAttr(t, obj, "__constraints__"); !tupleEqual(got, Tuple{IntType, StringType}) {
		t.Errorf("__constraints__ = %v", got)
	}
	_ = tpAttr(t, obj, "__constraints__")
	if boundThunk.calls != 1 {
		t.Errorf("bound thunk calls = %d, want 1 (cached)", boundThunk.calls)
	}

	// Lazy bound returning a non-tuple is __bound__ and evaluates once.
	boundThunk = &tpTestThunk{result: IntType}
	obj, _ = NewTypeParam(TypeParamKindTypeVar, "T", boundThunk, nil)
	if got := tpAttr(t, obj, "__bound__"); got != IntType {
		t.Errorf("lazy __bound__ = %v, want int", got)
	}
	_ = tpAttr(t, obj, "__bound__")
	if boundThunk.calls != 1 {
		t.Errorf("lazy bound thunk calls = %d, want 1", boundThunk.calls)
	}

	// Errors are not cached, matching CPython 3.15's measured retry.
	badThunk := &tpTestThunk{err: ExceptionNewf(ValueError, "boom")}
	obj, _ = NewTypeParam(TypeParamKindTypeVar, "T", badThunk, nil)
	for i := 0; i < 2; i++ {
		if _, err := GetAttrString(obj, "__bound__"); !IsException(ValueError, err) {
			t.Errorf("bound access %d error = %v, want ValueError", i, err)
		}
	}
	if badThunk.calls != 2 {
		t.Errorf("error bound thunk calls = %d, want 2 (not cached)", badThunk.calls)
	}

	// Lazy default thunk cached on success; absent default stays NoDefault.
	defThunk := &tpTestThunk{result: IntType}
	obj, _ = NewTypeParam(TypeParamKindTypeVar, "T", nil, defThunk)
	if got := tpAttr(t, obj, "__default__"); got != IntType {
		t.Errorf("__default__ = %v, want int", got)
	}
	_ = tpAttr(t, obj, "__default__")
	if defThunk.calls != 1 {
		t.Errorf("default thunk calls = %d, want 1", defThunk.calls)
	}
	hd, err := Call(tpAttr(t, obj, "has_default"), nil, NewStringDict())
	if err != nil || hd != True {
		t.Errorf("has_default() = %v, %v", hd, err)
	}
	badDef := &tpTestThunk{err: ExceptionNewf(ValueError, "boom")}
	obj, _ = NewTypeParam(TypeParamKindTypeVar, "T", nil, badDef)
	for i := 0; i < 2; i++ {
		if _, err := GetAttrString(obj, "__default__"); !IsException(ValueError, err) {
			t.Errorf("default access %d error = %v, want ValueError", i, err)
		}
	}
	if badDef.calls != 2 {
		t.Errorf("error default thunk calls = %d, want 2", badDef.calls)
	}

	// ParamSpec/TypeVarTuple never evaluate a bound thunk.
	bth := &tpTestThunk{result: IntType}
	obj, _ = NewTypeParam(TypeParamKindParamSpec, "P", bth, nil)
	if got := tpAttr(t, obj, "__bound__"); got != None {
		t.Errorf("ParamSpec __bound__ = %v, want None", got)
	}
	if bth.calls != 0 {
		t.Errorf("ParamSpec bound thunk calls = %d, want 0", bth.calls)
	}

	if _, err := NewTypeParam(99, "X", nil, nil); !IsException(SystemError, err) {
		t.Errorf("bad kind error = %v, want SystemError", err)
	}
}

// TestTypeParamIdentityAndUnion checks identity equality/hashing, equality
// with non-type-parameters, and | composition yielding a UnionType whose
// Parameters and repr include the type parameter.
func TestTypeParamIdentityAndUnion(t *testing.T) {
	t1, _ := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	t2, _ := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	if eq, err := Eq(t1, t1); err != nil || eq != True {
		t.Errorf("T == T = %v, %v", eq, err)
	}
	if eq, err := Eq(t1, t2); err != nil || eq != False {
		t.Errorf("T == U = %v, %v", eq, err)
	}
	if ne, err := Ne(t1, t2); err != nil || ne != True {
		t.Errorf("T != U = %v, %v", ne, err)
	}
	if eq, err := Eq(t1, Int(1)); err != nil || eq != False {
		t.Errorf("T == 1 = %v, %v", eq, err)
	}
	h1, err := Hash(t1)
	if err != nil {
		t.Fatalf("Hash(T) failed: %v", err)
	}
	h1b, _ := Hash(t1)
	h2, _ := Hash(t2)
	if h1 != h1b {
		t.Errorf("Hash(T) not stable: %v vs %v", h1, h1b)
	}
	if h1 == h2 {
		t.Errorf("Hash(T) == Hash(U) = %v, want distinct identities", h1)
	}

	u, err := Or(t1, None)
	if err != nil {
		t.Fatalf("T | None failed: %v", err)
	}
	ut, ok := u.(*UnionType)
	if !ok {
		t.Fatalf("T | None = %T, want *UnionType", u)
	}
	if ut.Type() != UnionTypeType {
		t.Errorf("union type = %v, want UnionTypeType", ut.Type())
	}
	if !tupleEqual(ut.Args, Tuple{t1, NoneTypeType}) || len(ut.Parameters) != 1 || ut.Parameters[0] != t1 {
		t.Errorf("T | None args/params = %v/%v", ut.Args, ut.Parameters)
	}
	if got := tpRepr(t, ut); got != "T | None" {
		t.Errorf("repr(T | None) = %q", got)
	}
	if got, err := Or(None, t1); err != nil || tpRepr(t, got) != "None | T" {
		t.Errorf("None | T = %v, %v", got, err)
	}
	if got, err := Or(IntType, t1); err != nil || tpRepr(t, got) != "int | T" {
		t.Errorf("int | T = %v, %v", got, err)
	}
	if got, err := Or(t1, t1); err != nil || got != t1 {
		t.Errorf("T | T = %v, %v, want T", got, err)
	}
}

// TestTypeVarGenericAliasParameters checks that real TypeVar objects are
// collected into GenericAlias.Parameters and substituted on subscription.
func TestTypeVarGenericAliasParameters(t *testing.T) {
	tv, _ := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	alias := NewGenericAlias(ListType, tv)
	if len(alias.Parameters) != 1 || alias.Parameters[0] != tv {
		t.Errorf("list[T].Parameters = %v, want (T,)", alias.Parameters)
	}
	if got := tpRepr(t, alias); got != "list[T]" {
		t.Errorf("repr(list[T]) = %q", got)
	}
	sub, err := alias.M__getitem__(IntType)
	if err != nil {
		t.Fatalf("list[T][int] failed: %v", err)
	}
	subAlias, ok := sub.(*GenericAlias)
	if !ok || !tupleEqual(subAlias.Args, Tuple{IntType}) || len(subAlias.Parameters) != 0 {
		t.Errorf("list[T][int] = %#v", sub)
	}
	if got := tpRepr(t, sub); got != "list[int]" {
		t.Errorf("repr(list[T][int]) = %q", got)
	}
}

// TestTypeAliasTypeRuntime checks TypeAliasType attribute access, lazy value
// evaluation and caching, error retry, module formatting, repr and
// subscription.
func TestTypeAliasTypeRuntime(t *testing.T) {
	thunk := &tpTestThunk{result: ListType}
	alias := NewTypeAliasType("X", "outer.<locals>.X", String("mymod"), Tuple{}, thunk)
	if alias.Type() != TypeAliasTypeType {
		t.Errorf("Type() = %v", alias.Type())
	}
	if got := tpRepr(t, alias); got != "outer.<locals>.X" {
		t.Errorf("repr = %q, want qualname", got)
	}
	if got, err := StrAsString(alias); err != nil || got != "outer.<locals>.X" {
		t.Errorf("str = %q, %v", got, err)
	}
	if got := tpAttr(t, alias, "__name__"); got != String("X") {
		t.Errorf("__name__ = %v", got)
	}
	if got := tpAttr(t, alias, "__qualname__"); got != String("outer.<locals>.X") {
		t.Errorf("__qualname__ = %v", got)
	}
	if got := tpAttr(t, alias, "__module__"); got != String("mymod") {
		t.Errorf("__module__ = %v", got)
	}
	if got := tpAttr(t, alias, "__type_params__"); !tupleEqual(got, Tuple{}) {
		t.Errorf("__type_params__ = %v", got)
	}
	if got := tpAttr(t, alias, "__parameters__"); !tupleEqual(got, Tuple{}) {
		t.Errorf("__parameters__ = %v", got)
	}
	if thunk.calls != 0 {
		t.Errorf("value thunk called %d times before __value__ access", thunk.calls)
	}
	if got := tpAttr(t, alias, "__value__"); got != ListType {
		t.Errorf("__value__ = %v, want list", got)
	}
	_ = tpAttr(t, alias, "__value__")
	if thunk.calls != 1 {
		t.Errorf("value thunk calls = %d, want 1 (cached)", thunk.calls)
	}

	// A failing value is not cached.
	bad := &tpTestThunk{err: ExceptionNewf(ValueError, "boom")}
	failing := NewTypeAliasType("E", "E", None, Tuple{}, bad)
	for i := 0; i < 2; i++ {
		if _, err := GetAttrString(failing, "__value__"); !IsException(ValueError, err) {
			t.Errorf("failing __value__ access %d error = %v", i, err)
		}
	}
	if bad.calls != 2 {
		t.Errorf("failing value thunk calls = %d, want 2 (not cached)", bad.calls)
	}
	if got := tpAttr(t, failing, "__module__"); got != None {
		t.Errorf("__module__ with nil module = %v, want None", got)
	}

	// Non-generic subscription is refused; generic subscription returns a
	// GenericAlias with the alias as origin.
	if _, err := alias.M__getitem__(IntType); !IsException(TypeError, err) ||
		!strings.Contains(err.Error(), "Only generic type aliases are subscriptable") {
		t.Errorf("non-generic subscription error = %v", err)
	}
	tv, _ := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	generic := NewTypeAliasType("A", "A", String("__main__"), Tuple{tv}, &tpTestThunk{result: IntType})
	if got := tpAttr(t, generic, "__parameters__"); !tupleEqual(got, Tuple{tv}) {
		t.Errorf("generic __parameters__ = %v, want (T,)", got)
	}
	sub, err := generic.M__getitem__(IntType)
	if err != nil {
		t.Fatalf("A[int] failed: %v", err)
	}
	ga, ok := sub.(*GenericAlias)
	if !ok {
		t.Fatalf("A[int] = %T, want *GenericAlias", sub)
	}
	if ga.Origin != generic || !tupleEqual(ga.Args, Tuple{IntType}) || len(ga.Parameters) != 0 {
		t.Errorf("A[int] origin/args/params = %v/%v/%v", ga.Origin, ga.Args, ga.Parameters)
	}
	if got := tpRepr(t, ga); got != "__main__.A[int]" {
		t.Errorf("repr(A[int]) = %q, want __main__.A[int]", got)
	}
	subTV, err := generic.M__getitem__(tv)
	if err != nil {
		t.Fatalf("A[T] failed: %v", err)
	}
	if got := subTV.(*GenericAlias); len(got.Parameters) != 1 || got.Parameters[0] != tv {
		t.Errorf("A[T].Parameters = %v, want (T,)", got.Parameters)
	}
	// A module-less alias origin has no qualifying prefix in GenericAlias repr.
	noMod := NewTypeAliasType("S", "S", None, Tuple{tv}, &tpTestThunk{result: IntType})
	subNoMod, _ := noMod.M__getitem__(IntType)
	if got := tpRepr(t, subNoMod); got != "S[int]" {
		t.Errorf("repr(S[int]) = %q, want S[int]", got)
	}

	// Direct TypeAliasType constructor.
	direct, err := Call(TypeAliasTypeType, Tuple{String("Z"), IntType}, NewStringDict())
	if err != nil {
		t.Fatalf("TypeAliasType() failed: %v", err)
	}
	if got := tpRepr(t, direct); got != "Z" {
		t.Errorf("direct repr = %q", got)
	}
	if got := tpAttr(t, direct, "__value__"); got != IntType {
		t.Errorf("direct __value__ = %v, want int", got)
	}
	if got := tpAttr(t, direct, "__module__"); got != None {
		t.Errorf("direct __module__ = %v, want None (deviation)", got)
	}
	withParams, err := Call(TypeAliasTypeType, Tuple{String("Z"), ListType},
		NewStringDictFromItems(DictItem{Key: "type_params", Value: Tuple{tv}}, DictItem{Key: "qualname", Value: String("Q")}))
	if err != nil {
		t.Fatalf("TypeAliasType with params failed: %v", err)
	}
	if got := tpRepr(t, withParams); got != "Q" {
		t.Errorf("qualname repr = %q, want Q", got)
	}
	if got := tpAttr(t, withParams, "__parameters__"); !tupleEqual(got, Tuple{tv}) {
		t.Errorf("direct __parameters__ = %v", got)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("Z"), IntType},
		NewStringDictFromItems(DictItem{Key: "type_params", Value: IntType})); !IsException(TypeError, err) {
		t.Errorf("bad type_params error = %v, want TypeError", err)
	}
}

// TestUnpackedAlias checks the starred GenericAlias used by a TypeVarTuple
// default: repr prefix, __unpacked__ True, parameters preserved and non-alias
// inputs returned unchanged.
func TestUnpackedAlias(t *testing.T) {
	inner := NewGenericAlias(TupleType, Tuple{IntType, Ellipsis})
	wrapped := NewUnpackedAlias(inner).(*GenericAlias)
	if !wrapped.Unpacked {
		t.Error("wrapped.Unpacked = false")
	}
	if got := tpRepr(t, wrapped); got != "*tuple[int, ...]" {
		t.Errorf("unpacked repr = %q, want *tuple[int, ...]", got)
	}
	if got := tpAttr(t, wrapped, "__unpacked__"); got != True {
		t.Errorf("__unpacked__ = %v, want True", got)
	}
	if inner.Unpacked {
		t.Error("NewUnpackedAlias mutated the original alias")
	}
	if again := NewUnpackedAlias(IntType); again != IntType {
		t.Errorf("NewUnpackedAlias(int) = %v, want int unchanged", again)
	}
}

// TestTypeParamAttributeCoverage exercises the remaining attribute, method and
// constructor branches of the PEP 695 runtime objects.
func TestTypeParamAttributeCoverage(t *testing.T) {
	objects := []Object{}
	tv, _ := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	ps, _ := NewTypeParam(TypeParamKindParamSpec, "P", nil, nil)
	ts, _ := NewTypeParam(TypeParamKindTypeVarTuple, "Ts", nil, nil)
	objects = append(objects, tv, ps, ts)
	for _, obj := range objects {
		if got, err := StrAsString(obj); err != nil || got != tpRepr(t, obj) {
			t.Errorf("str(%v) = %q, %v", obj, got, err)
		}
		for _, attr := range []string{"__repr__", "__str__", "__eq__", "__ne__", "__hash__", "__reduce__", "__class__", "__module__", "__name__", "__bound__", "__default__"} {
			if _, err := GetAttrString(obj, attr); err != nil {
				t.Errorf("GetAttrString(%v, %q) failed: %v", obj, attr, err)
			}
		}
		if _, err := GetAttrString(obj, "nope"); !IsException(AttributeError, err) ||
			!strings.Contains(err.Error(), "typing.") {
			t.Errorf("unknown attribute error = %v, want typing-qualified AttributeError", err)
		}
	}
	// __constraints__ error names typing.ParamSpec/typing.TypeVarTuple.
	for _, obj := range []Object{ps, ts} {
		_, err := GetAttrString(obj, "__constraints__")
		if !IsException(AttributeError, err) || !strings.Contains(err.Error(), "typing.") {
			t.Errorf("__constraints__ error = %v", err)
		}
	}
	// __reduce__ returns the name; __str__ bound method works.
	if got, err := Call(tpAttr(t, tv, "__reduce__"), nil, NewStringDict()); err != nil || got != String("T") {
		t.Errorf("__reduce__() = %v, %v", got, err)
	}
	if got, err := Call(tpAttr(t, tv, "__str__"), nil, NewStringDict()); err != nil || got != String("T") {
		t.Errorf("__str__() = %v, %v", got, err)
	}
	// ParamSpec/TypeVarTuple union paths through __or__/__ror__.
	if got, err := Or(ps, None); err != nil || tpRepr(t, got) != "P | None" {
		t.Errorf("P | None = %v, %v", got, err)
	}
	if got, err := Or(None, ps); err != nil || tpRepr(t, got) != "None | P" {
		t.Errorf("None | P = %v, %v", got, err)
	}
	if got, err := Or(ts, None); err != nil || tpRepr(t, got) != "Ts | None" {
		t.Errorf("Ts | None = %v, %v", got, err)
	}
	if got, err := Or(None, ts); err != nil || tpRepr(t, got) != "None | Ts" {
		t.Errorf("None | Ts = %v, %v", got, err)
	}
	// Type alias attributes and equality/hash methods.
	alias := NewTypeAliasType("A", "A", None, nil, &tpTestThunk{result: IntType})
	if got := tpAttr(t, alias, "__type_params__"); !tupleEqual(got, Tuple{}) {
		t.Errorf("nil params __type_params__ = %v, want ()", got)
	}
	if got := tpAttr(t, alias, "__module__"); got != None {
		t.Errorf("nil module __module__ = %v, want None", got)
	}
	for _, attr := range []string{"__repr__", "__str__", "__eq__", "__ne__", "__hash__", "__getitem__", "__class__"} {
		if _, err := GetAttrString(alias, attr); err != nil {
			t.Errorf("GetAttrString(alias, %q) failed: %v", attr, err)
		}
	}
	if _, err := GetAttrString(alias, "nope"); !IsException(AttributeError, err) {
		t.Errorf("alias unknown attr = %v, want AttributeError", err)
	}
	if eq, err := Eq(alias, alias); err != nil || eq != True {
		t.Errorf("alias == alias = %v, %v", eq, err)
	}
	if eq, err := Eq(alias, tv); err != nil || eq != False {
		t.Errorf("alias == T = %v, %v", eq, err)
	}
	if ne, err := Ne(alias, alias); err != nil || ne != False {
		t.Errorf("alias != alias = %v, %v", ne, err)
	}
	if ne, err := Ne(alias, tv); err != nil || ne != True {
		t.Errorf("alias != T = %v, %v", ne, err)
	}
	if h, err := Hash(alias); err != nil {
		t.Errorf("Hash(alias) failed: %v", err)
	} else if h2, _ := Hash(alias); h != h2 {
		t.Errorf("alias hash unstable: %v vs %v", h, h2)
	}
	if _, err := Call(tpAttr(t, alias, "__hash__"), nil, NewStringDict()); err != nil {
		t.Errorf("alias __hash__() failed: %v", err)
	}
	if _, err := Call(tpAttr(t, alias, "__repr__"), nil, NewStringDict()); err != nil {
		t.Errorf("alias __repr__() failed: %v", err)
	}
	if got, err := Call(tpAttr(t, alias, "__eq__"), Tuple{alias}, NewStringDict()); err != nil || got != True {
		t.Errorf("alias __eq__ = %v, %v", got, err)
	}
	if got, err := Call(tpAttr(t, alias, "__ne__"), Tuple{alias}, NewStringDict()); err != nil || got != False {
		t.Errorf("alias __ne__ = %v, %v", got, err)
	}
	if got, err := Call(tpAttr(t, alias, "__getitem__"), Tuple{IntType}, NewStringDict()); err == nil || got != nil {
		t.Errorf("alias __getitem__ = %v, %v, want TypeError", got, err)
	}
	if aliasType := (constantThunk{}).Type(); aliasType != ObjectType {
		t.Errorf("constantThunk.Type() = %v, want ObjectType", aliasType)
	}

	// Constructor error branches for ParamSpec, TypeVarTuple and
	// TypeAliasType.
	for _, typ := range []*Type{ParamSpecType, TypeVarTupleType} {
		name := typ.Name
		if _, err := Call(typ, Tuple{}, NewStringDict()); !IsException(TypeError, err) {
			t.Errorf("%s missing name = %v", name, err)
		}
		if _, err := Call(typ, Tuple{String("X"), String("Y")}, NewStringDict()); !IsException(TypeError, err) {
			t.Errorf("%s extra positional = %v", name, err)
		}
		if _, err := Call(typ, Tuple{String("X")}, NewStringDictFromItems(DictItem{Key: "bogus", Value: True})); !IsException(TypeError, err) {
			t.Errorf("%s unknown keyword = %v", name, err)
		}
		// CPython 3.15 raises ValueError with this text for a bivariant type
		// parameter; phase 57 aligned the constructor with the oracle.
		if _, err := Call(typ, Tuple{String("X")}, NewStringDictFromItems(
			DictItem{Key: "covariant", Value: True}, DictItem{Key: "contravariant", Value: True})); !IsException(ValueError, err) ||
			!strings.Contains(err.Error(), "Bivariant types are not supported.") {
			t.Errorf("%s covariant+contravariant = %v, want ValueError Bivariant types are not supported.", name, err)
		}
		cov, err := Call(typ, Tuple{String("X")}, NewStringDictFromItems(DictItem{Key: "covariant", Value: True}))
		if err != nil || tpRepr(t, cov) != "+X" {
			t.Errorf("%s covariant = %v, %v", name, cov, err)
		}
		contra, err := Call(typ, Tuple{String("X")}, NewStringDictFromItems(DictItem{Key: "contravariant", Value: True}))
		if err != nil || tpRepr(t, contra) != "-X" {
			t.Errorf("%s contravariant = %v, %v", name, contra, err)
		}
	}
	if _, err := Call(TypeAliasTypeType, Tuple{}, NewStringDict()); !IsException(TypeError, err) {
		t.Errorf("TypeAliasType missing name = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{Int(1), IntType}, NewStringDict()); !IsException(TypeError, err) {
		t.Errorf("TypeAliasType bad name = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("Z")}, NewStringDict()); !IsException(TypeError, err) {
		t.Errorf("TypeAliasType missing value = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("Z"), IntType},
		NewStringDictFromItems(DictItem{Key: "qualname", Value: IntType})); !IsException(TypeError, err) {
		t.Errorf("TypeAliasType bad qualname = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("Z"), IntType},
		NewStringDictFromItems(DictItem{Key: "bogus", Value: True})); !IsException(TypeError, err) {
		t.Errorf("TypeAliasType unknown kw = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("Z")},
		NewStringDictFromItems(DictItem{Key: "value", Value: IntType})); err != nil {
		t.Errorf("TypeAliasType value keyword = %v", err)
	}
	// TypeVar default=NoDefault is treated as no default.
	noDef, err := Call(TypeVarType, Tuple{String("V")},
		NewStringDictFromItems(DictItem{Key: "default", Value: NoDefault}))
	if err != nil {
		t.Fatalf("TypeVar default=NoDefault failed: %v", err)
	}
	if got := tpAttr(t, noDef, "__default__"); got != NoDefault {
		t.Errorf("__default__ with NoDefault = %v", got)
	}
	hd, _ := Call(tpAttr(t, noDef, "has_default"), nil, NewStringDict())
	if hd != False {
		t.Errorf("has_default with NoDefault = %v, want False", hd)
	}
}
