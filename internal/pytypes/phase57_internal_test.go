// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the phase 57 pytypes helpers and regressions.

package pytypes

import (
	"strings"
	"testing"
)

// emptyKwargs returns a fresh empty keyword dictionary.
func emptyKwargs() StringDict { return NewStringDict() }

// kw builds a keyword dictionary from alternating string keys and values.
func kw(pairs ...interface{}) StringDict {
	d := NewStringDict()
	for i := 0; i+1 < len(pairs); i += 2 {
		d.Set(pairs[i].(string), pairs[i+1].(Object))
	}
	return d
}

// attrOf fetches an attribute from a Go object, failing the test on error.
func attrOf(t *testing.T, obj Object, name string) Object {
	t.Helper()
	attr, err := GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%s): %v", name, err)
	}
	return attr
}

// callAttr calls a bound attribute with args and returns its result.
func callAttr(t *testing.T, obj Object, name string, args Tuple) (Object, error) {
	t.Helper()
	return Call(attrOf(t, obj, name), args, NewStringDict())
}

// TestPhase57TupleAddDifferentLengths is the regression for the tuple
// concatenation destination offset: (int, str) + (bool,) filled (int, str, nil)
// and typing.Callable[[int, str], bool] crashed iterating the nil element.
func TestPhase57TupleAddDifferentLengths(t *testing.T) {
	got, err := Tuple{Int(1), Int(2)}.M__add__(Tuple{Int(3)})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	tup := got.(Tuple)
	if len(tup) != 3 || tup[0] != Int(1) || tup[1] != Int(2) || tup[2] != Int(3) {
		t.Errorf("(1,2)+(3,) = %v", tup)
	}
	got, err = Tuple{Int(1)}.M__add__(Tuple{Int(2), Int(3)})
	if err != nil {
		t.Fatalf("add long: %v", err)
	}
	tup = got.(Tuple)
	if len(tup) != 3 || tup[1] != Int(2) || tup[2] != Int(3) {
		t.Errorf("(1,)+(2,3) = %v", tup)
	}
	var out Object
	out, err = Tuple{Int(1)}.M__add__(Int(2))
	if err != nil || out != NotImplemented {
		t.Errorf("tuple + int = %v, %v, want NotImplemented", out, err)
	}
}

// TestPhase57ListExtend covers list.extend with any iterable and its errors.
func TestPhase57ListExtend(t *testing.T) {
	l := NewListFromItems([]Object{Int(1)})
	if _, err := listExtend(l, Tuple{Tuple{Int(2), Int(3)}}); err != nil {
		t.Fatalf("extend tuple: %v", err)
	}
	if _, err := listExtend(l, Tuple{String("ab")}); err != nil {
		t.Fatalf("extend str: %v", err)
	}
	if _, err := listExtend(l, Tuple{l}); err != nil {
		t.Fatalf("extend self: %v", err)
	}
	want := []Object{Int(1), Int(2), Int(3), String("a"), String("b"), Int(1), Int(2), Int(3), String("a"), String("b")}
	if len(l.Items) != len(want) {
		t.Fatalf("items = %v, want %v", l.Items, want)
	}
	for i := range want {
		if l.Items[i] != want[i] {
			t.Errorf("items[%d] = %v, want %v", i, l.Items[i], want[i])
		}
	}
	if _, err := listExtend(l, Tuple{Int(1)}); err == nil || !strings.Contains(err.Error(), "'int' object is not iterable") {
		t.Errorf("extend int err = %v", err)
	}
	if _, err := listExtend(l, Tuple{}); err == nil || !strings.Contains(err.Error(), "takes exactly one argument") {
		t.Errorf("extend zero args err = %v", err)
	}
	if _, err := listExtend(Int(1), Tuple{Tuple{}}); err == nil || !strings.Contains(err.Error(), "doesn't apply") {
		t.Errorf("extend non-list err = %v", err)
	}
}

// TestPhase57ParamSpecArgsEquality covers ParamSpecArgs/Kwargs equality,
// inequality, unhashability and attribute surface.
func TestPhase57ParamSpecArgsEquality(t *testing.T) {
	pObj, err := NewTypeParam(TypeParamKindParamSpec, "P", nil, nil)
	if err != nil {
		t.Fatalf("NewTypeParam: %v", err)
	}
	p := pObj.(*ParamSpec)
	args := NewParamSpecArgs(p)
	sameArgs := NewParamSpecArgs(p)
	kw := NewParamSpecKwargs(p)
	if eq, err := args.M__eq__(sameArgs); err != nil || eq != True {
		t.Errorf("args == args = %v, %v", eq, err)
	}
	if eq, err := args.M__eq__(kw); err != nil || eq != NotImplemented {
		t.Errorf("args == kwargs = %v, %v, want NotImplemented", eq, err)
	}
	if ne, err := args.M__ne__(kw); err != nil || ne != NotImplemented {
		t.Errorf("args != kwargs = %v, %v", ne, err)
	}
	if eq, err := args.M__eq__(Int(1)); err != nil || eq != NotImplemented {
		t.Errorf("args == int = %v, %v", eq, err)
	}
	if _, err := args.M__hash__(); err == nil || !strings.Contains(err.Error(), "typing.ParamSpecArgs") {
		t.Errorf("hash args err = %v", err)
	}
	if _, err := kw.M__hash__(); err == nil || !strings.Contains(err.Error(), "typing.ParamSpecKwargs") {
		t.Errorf("hash kwargs err = %v", err)
	}
	if got, err := args.M__getattribute__("__origin__"); err != nil || got != Object(p) {
		t.Errorf("args.__origin__ = %v, %v", got, err)
	}
}

// TestPhase57TypeParamCallerModule covers the caller-module binding of the
// direct typing constructors and the PEP 695 "typing" default.
func TestPhase57TypeParamCallerModule(t *testing.T) {
	globals := kw("__name__", String("mymodule"))
	cases := []struct {
		name string
		typ  *Type
		args Tuple
		kind int
	}{
		{"typevar", TypeVarType, Tuple{String("T")}, TypeParamKindTypeVar},
		{"paramspec", ParamSpecType, Tuple{String("P")}, TypeParamKindParamSpec},
		{"typevartuple", TypeVarTupleType, Tuple{String("Ts")}, TypeParamKindTypeVarTuple},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			obj, err := CallWithGlobals(tc.typ, tc.args, emptyKwargs(), globals)
			if err != nil {
				t.Fatalf("constructor: %v", err)
			}
			got, err := GetAttrString(obj, "__module__")
			if err != nil || got != Object(String("mymodule")) {
				t.Errorf("__module__ = %v, %v, want mymodule", got, err)
			}
			pep, err := NewTypeParam(tc.kind, "X", nil, nil)
			if err != nil {
				t.Fatalf("NewTypeParam: %v", err)
			}
			got, err = GetAttrString(pep, "__module__")
			if err != nil || got != Object(String("typing")) {
				t.Errorf("PEP 695 __module__ = %v, %v, want typing", got, err)
			}
		})
	}
}

// TestPhase57TypeParamConstructorErrors covers the CPython 3.15 function
// names and messages of the direct constructors.
func TestPhase57TypeParamConstructorErrors(t *testing.T) {
	tests := []struct {
		name string
		typ  *Type
		args Tuple
		kw   StringDict
		want string
	}{
		{"tv-missing", TypeVarType, nil, emptyKwargs(), "typevar() missing required argument 'name' (pos 1)"},
		{"tv-name", TypeVarType, Tuple{Int(1)}, emptyKwargs(), "typevar() argument 'name' must be str, not int"},
		{"tv-kw", TypeVarType, Tuple{String("T")}, kw("bogus", Int(1)), "typevar() got an unexpected keyword argument 'bogus'"},
		{"tv-biv", TypeVarType, Tuple{String("T")}, kw("covariant", True, "contravariant", True), "Bivariant types are not supported."},
		{"ps-pos", ParamSpecType, Tuple{String("P"), Int(1)}, emptyKwargs(), "paramspec() takes exactly 1 positional argument (2 given)"},
		{"ps-kw", ParamSpecType, Tuple{String("P")}, kw("bogus", Int(1)), "paramspec() got an unexpected keyword argument 'bogus'"},
		{"tvt-pos", TypeVarTupleType, Tuple{String("Ts"), Int(1)}, emptyKwargs(), "typevartuple() takes exactly 1 positional argument (2 given)"},
		{"tvt-kw", TypeVarTupleType, Tuple{String("Ts")}, kw("bogus", Int(1)), "typevartuple() got an unexpected keyword argument 'bogus'"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Call(tc.typ, tc.args, tc.kw)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// TestPhase57TypeAliasConstructor covers the direct TypeAliasType
// constructor: caller module, type_params validation and positional errors.
func TestPhase57TypeAliasConstructor(t *testing.T) {
	globals := kw("__name__", String("aliasmod"))
	obj, err := CallWithGlobals(TypeAliasTypeType, Tuple{String("X"), IntType}, emptyKwargs(), globals)
	if err != nil {
		t.Fatalf("TypeAliasType: %v", err)
	}
	alias := obj.(*TypeAliasType)
	if alias.Module != Object(String("aliasmod")) {
		t.Errorf("Module = %v, want aliasmod", alias.Module)
	}
	if got, err := callAttr(t, alias, "evaluate_value", Tuple{Int(4)}); err != nil || got != Object(String("int")) {
		t.Errorf("evaluate_value(4) = %v, %v, want 'int'", got, err)
	}
	if got, err := callAttr(t, alias, "evaluate_value", Tuple{Int(1)}); err != nil || got != Object(IntType) {
		t.Errorf("evaluate_value(1) = %v, %v, want int", got, err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("X"), Int(1), Int(2)}, emptyKwargs()); err == nil || !strings.Contains(err.Error(), "typealias() takes exactly 2 positional arguments (3 given)") {
		t.Errorf("extra positional err = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("X")}, emptyKwargs()); err == nil || !strings.Contains(err.Error(), "typealias() missing required argument 'value' (pos 2)") {
		t.Errorf("missing value err = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("X"), Int(1)}, kw("type_params", Tuple{IntType})); err == nil || !strings.Contains(err.Error(), "Expected a type param, got <class 'int'>") {
		t.Errorf("bad type_params err = %v", err)
	}
	if _, err := Call(TypeAliasTypeType, Tuple{String("X"), Int(1)}, kw("bogus", Int(1))); err == nil || !strings.Contains(err.Error(), "typealias() got an unexpected keyword argument 'bogus'") {
		t.Errorf("bad kw err = %v", err)
	}
}

// TestPhase57TypeParamMethods covers the evaluate_bound, evaluate_constraints
// and evaluate_default attribute surface with the format argument.
func TestPhase57TypeParamMethods(t *testing.T) {
	tv, err := Call(TypeVarType, Tuple{String("T"), IntType, StringType}, emptyKwargs())
	if err != nil {
		t.Fatalf("TypeVar: %v", err)
	}
	if got, err := GetAttrString(tv, "evaluate_bound"); err != nil || got != Object(None) {
		t.Errorf("evaluate_bound without bound = %v, %v, want None", got, err)
	}
	cons := attrOf(t, tv, "evaluate_constraints")
	got, err := Call(cons, Tuple{Int(1)}, emptyKwargs())
	if err != nil {
		t.Fatalf("evaluate_constraints(1): %v", err)
	}
	if tup, ok := got.(Tuple); !ok || len(tup) != 2 {
		t.Errorf("constraints = %v, want 2-tuple", got)
	}
	got, err = Call(cons, Tuple{Int(4)}, emptyKwargs())
	if err != nil || got != Object(String("(int, str)")) {
		t.Errorf("evaluate_constraints(4) = %v, %v", got, err)
	}
	if _, err := Call(cons, nil, emptyKwargs()); err == nil || !strings.Contains(err.Error(), "constevaluator.__call__() takes exactly 1 argument (0 given)") {
		t.Errorf("call without format err = %v", err)
	}
	def := attrOf(t, tv, "evaluate_default")
	got, err = Call(def, Tuple{Int(1)}, emptyKwargs())
	if err != nil || got != Object(NoDefault) {
		t.Errorf("evaluate_default(1) = %v, %v, want NoDefault", got, err)
	}
	got, err = Call(def, Tuple{Int(4)}, emptyKwargs())
	if err != nil || got != Object(String("typing.NoDefault")) {
		t.Errorf("evaluate_default(4) = %v, %v", got, err)
	}
	bound, err := Call(TypeVarType, Tuple{String("B")}, kw("bound", FloatType))
	if err != nil {
		t.Fatalf("TypeVar bound: %v", err)
	}
	eb := attrOf(t, bound, "evaluate_bound")
	if got, err := Call(eb, Tuple{Int(1)}, emptyKwargs()); err != nil || got != Object(FloatType) {
		t.Errorf("evaluate_bound(1) = %v, %v", got, err)
	}
	if got, err := Call(eb, Tuple{Int(4)}, emptyKwargs()); err != nil || got != Object(String("float")) {
		t.Errorf("evaluate_bound(4) = %v, %v", got, err)
	}
	ps, err := Call(ParamSpecType, Tuple{String("P")}, kw("bound", IntType))
	if err != nil {
		t.Fatalf("ParamSpec bound: %v", err)
	}
	if got, err := GetAttrString(ps, "__bound__"); err != nil || got != Object(IntType) {
		t.Errorf("ParamSpec __bound__ = %v, %v", got, err)
	}
	if _, err := GetAttrString(ps, "evaluate_bound"); err == nil || !strings.Contains(err.Error(), "no attribute 'evaluate_bound'") {
		t.Errorf("ParamSpec evaluate_bound err = %v", err)
	}
}

// TestPhase57TypeVarPrepareSubst covers TypeVar.__typing_prepare_subst__
// validation of alias.__parameters__ and the installed hooks fallback.
func TestPhase57TypeVarPrepareSubst(t *testing.T) {
	tv, err := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	if err != nil {
		t.Fatalf("NewTypeParam: %v", err)
	}
	prep := attrOf(t, tv, "__typing_prepare_subst__")
	call := func(alias Object) (Object, error) {
		return Call(prep, Tuple{alias, Tuple{IntType}}, emptyKwargs())
	}
	fakeType := func(name string, dict StringDict) *Type {
		return &Type{Name: name, ObjectType: TypeType, Dict: dict, Bases: Tuple{Object(ObjectType)}}
	}
	if _, err := call(fakeType("NoParams", NewStringDict())); err == nil || !strings.Contains(err.Error(), "has no attribute '__parameters__'") {
		t.Errorf("alias without params err = %v", err)
	}
	bad := fakeType("bad", NewStringDictFromItems(DictItem{Key: "__parameters__", Value: Int(5)}))
	if _, err := call(bad); err == nil || !strings.Contains(err.Error(), "is not iterable") {
		t.Errorf("non-iterable params err = %v", err)
	}
	other, _ := NewTypeParam(TypeParamKindTypeVar, "U", nil, nil)
	noSelf := fakeType("noSelf", NewStringDictFromItems(DictItem{Key: "__parameters__", Value: Tuple{other}}))
	if _, err := call(noSelf); err == nil || !strings.Contains(err.Error(), "sequence.index(x): x not in sequence") {
		t.Errorf("self absent err = %v", err)
	}
	withSelf := fakeType("withSelf", NewStringDictFromItems(DictItem{Key: "__parameters__", Value: Tuple{tv}}))
	got2, err := call(withSelf)
	if err != nil {
		t.Fatalf("valid alias: %v", err)
	}
	if tup, ok := got2.(Tuple); !ok || len(tup) != 1 || tup[0] != IntType {
		t.Errorf("prepared args = %v", got2)
	}
}

// TestPhase57SetComparisons covers set/frozenset subset/superset comparisons
// and frozenset repr.
func TestPhase57SetComparisons(t *testing.T) {
	a := NewSetFromItems([]Object{Int(1)})
	b := NewSetFromItems([]Object{Int(1), Int(2)})
	if got, err := a.M__le__(b); err != nil || got != True {
		t.Errorf("a <= b = %v, %v", got, err)
	}
	if got, err := a.M__lt__(b); err != nil || got != True {
		t.Errorf("a < b = %v, %v", got, err)
	}
	if got, err := b.M__ge__(a); err != nil || got != True {
		t.Errorf("b >= a = %v, %v", got, err)
	}
	if got, err := b.M__gt__(a); err != nil || got != True {
		t.Errorf("b > a = %v, %v", got, err)
	}
	if got, err := a.M__le__(a); err != nil || got != True {
		t.Errorf("a <= a = %v, %v", got, err)
	}
	if got, err := a.M__lt__(a); err != nil || got != False {
		t.Errorf("a < a = %v, %v", got, err)
	}
	if got, err := a.M__le__(Int(1)); err != nil || got != NotImplemented {
		t.Errorf("a <= 1 = %v, %v, want NotImplemented", got, err)
	}
	empty := NewFrozenSet()
	if got, err := empty.M__repr__(); err != nil || got != Object(String("frozenset()")) {
		t.Errorf("empty frozenset repr = %v, %v", got, err)
	}
	fset := NewFrozenSet()
	fset.Set = *NewSetFromItems([]Object{Int(1)})
	if got, err := fset.M__repr__(); err != nil || got != Object(String("frozenset({1})")) {
		t.Errorf("frozenset repr = %v, %v", got, err)
	}
}

// TestPhase57CellAndHashes covers cell_contents, object identity hashes and
// bytes repetition.
func TestPhase57CellAndHashes(t *testing.T) {
	cell := &Cell{}
	if _, err := GetAttrString(cell, "cell_contents"); err == nil || !strings.Contains(err.Error(), "Cell is empty") {
		t.Errorf("empty cell err = %v", err)
	}
	cell.Set(Int(4))
	if got, err := GetAttrString(cell, "cell_contents"); err != nil || got != Object(Int(4)) {
		t.Errorf("cell_contents = %v, %v", got, err)
	}
	if _, err := SetAttrString(cell, "cell_contents", Int(5)); err != nil {
		t.Fatalf("set cell_contents: %v", err)
	}
	if cell.Get() != Object(Int(5)) {
		t.Errorf("cell after set = %v", cell.Get())
	}

	f := &Function{Name: "f"}
	fh, err := f.M__hash__()
	if err != nil {
		t.Fatalf("Function hash: %v", err)
	}
	if fh != Object(pointerHashMust(t, f)) {
		t.Errorf("function hash = %v, want identity", fh)
	}
	m := MustNewMethod("m", func(self Object, args Tuple, kwargs StringDict) (Object, error) { return None, nil }, 0, "")
	bm := NewBoundMethod(Int(1), m)
	if _, err := m.M__hash__(); err != nil {
		t.Errorf("Method hash: %v", err)
	}
	if _, err := bm.M__hash__(); err != nil {
		t.Errorf("BoundMethod hash: %v", err)
	}

	if got, err := Bytes("ab").M__mul__(Int(3)); err != nil || string(got.(Bytes)) != "ababab" {
		t.Errorf("bytes repeat = %v, %v", got, err)
	}
	if got, err := Bytes("ab").M__rmul__(Int(-1)); err != nil || len(got.(Bytes)) != 0 {
		t.Errorf("bytes negative repeat = %v, %v", got, err)
	}
	if _, err := Bytes("ab").M__mul__(String("x")); err == nil || !strings.Contains(err.Error(), "can't multiply sequence by non-int") {
		t.Errorf("bytes bad repeat err = %v", err)
	}
}

// pointerHashMust returns the identity hash of obj or fails the test.
func pointerHashMust(t *testing.T, obj Object) Object {
	t.Helper()
	h, err := pointerHash(obj)
	if err != nil {
		t.Fatalf("pointerHash: %v", err)
	}
	return h
}

// TestPhase57InitSubclassDefault covers object.__init_subclass__'s default
// class keyword rejection.
func TestPhase57InitSubclassDefault(t *testing.T) {
	if got, err := objectDunderInitSubclass(IntType, nil, emptyKwargs()); err != nil || got != Object(None) {
		t.Errorf("default init_subclass = %v, %v", got, err)
	}
	if _, err := objectDunderInitSubclass(IntType, nil, kw("kw", Int(1))); err == nil || !strings.Contains(err.Error(), "int.__init_subclass__() takes no keyword arguments") {
		t.Errorf("keyword err = %v", err)
	}
	if _, err := objectDunderInitSubclass(nil, Tuple{}, emptyKwargs()); err == nil || !strings.Contains(err.Error(), "needs an argument") {
		t.Errorf("no receiver err = %v", err)
	}
	if _, err := objectDunderInitSubclass(IntType, Tuple{Int(1)}, emptyKwargs()); err == nil || !strings.Contains(err.Error(), "takes no positional arguments") {
		t.Errorf("positional err = %v", err)
	}
}
