// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 34 frozendict runtime type (PEP 814): type metadata,
// construction from the measured CPython 3.15.2 and 3.15.3 forms, error texts,
// mapping protocol, views, equality/hash, union operators, immutability and
// the dict integration paths.

package pytypes

import (
	"testing"
)

// fdTestError returns the exception class name and the first message argument
// of err.
func fdTestError(t *testing.T, err error) (string, string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	exc, ok := err.(*Exception)
	if !ok {
		t.Fatalf("error is %T, want *Exception: %v", err, err)
	}
	text := ""
	if args, ok := exc.Args.(Tuple); ok && len(args) > 0 {
		if s, ok := args[0].(String); ok {
			text = string(s)
		}
	}
	return exc.Base.Name, text
}

// fdTestWantError fails the test unless err is the expected exception type and
// message.
func fdTestWantError(t *testing.T, err error, wantName, wantText string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s: %q, got nil", wantName, wantText)
	}
	name, text := fdTestError(t, err)
	if name != wantName || text != wantText {
		t.Errorf("error = %s: %q, want %s: %q", name, text, wantName, wantText)
	}
}

// fdTestNew builds a frozendict from the given ordered items through the
// Python call path.
func fdTestNew(t *testing.T, items ...DictItem) *FrozenDict {
	t.Helper()
	obj, err := Call(FrozenDictType, Tuple{NewStringDictFromItems(items...)}, NewStringDict())
	if err != nil {
		t.Fatalf("frozendict(%v) failed: %v", items, err)
	}
	fd, ok := obj.(*FrozenDict)
	if !ok {
		t.Fatalf("frozendict() returned %T, want *FrozenDict", obj)
	}
	return fd
}

// fdTestGet calls the named attribute of obj with args and returns the result.
func fdTestGet(t *testing.T, obj Object, name string, args Tuple, kwargs StringDict) (Object, error) {
	t.Helper()
	fn, err := GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%s) failed: %v", name, err)
	}
	return Call(fn, args, kwargs)
}

// fdTestKeys collects an iterable into a slice of Go strings and fails on a
// non-string element.
func fdTestKeys(t *testing.T, obj Object) []string {
	t.Helper()
	var out []string
	err := Iterate(obj, func(item Object) bool {
		s, ok := item.(String)
		if !ok {
			t.Fatalf("iterated item is %T, want String", item)
		}
		out = append(out, string(s))
		return false
	})
	if err != nil {
		t.Fatalf("Iterate(%v) failed: %v", obj, err)
	}
	return out
}

// TestFrozenDictTypeMetadata checks the type's name, module, doc, flags,
// method surface and __class_getitem__.
func TestFrozenDictTypeMetadata(t *testing.T) {
	if FrozenDictType.Name != "frozendict" {
		t.Errorf("FrozenDictType.Name = %q, want frozendict", FrozenDictType.Name)
	}
	if FrozenDictType.Doc != frozendictDoc {
		t.Errorf("FrozenDictType.Doc = %q, want the measured frozendict doc", FrozenDictType.Doc)
	}
	if FrozenDictType.Type() != TypeType {
		t.Errorf("FrozenDictType.Type() = %v, want type", FrozenDictType.Type())
	}
	if FrozenDictType.Flags&TPFLAGS_BASETYPE == 0 {
		t.Error("FrozenDictType lacks TPFLAGS_BASETYPE")
	}
	if len(FrozenDictType.Mro) != 2 || FrozenDictType.Mro[0] != FrozenDictType || FrozenDictType.Mro[1] != ObjectType {
		t.Errorf("FrozenDictType.Mro = %v, want [frozendict object]", FrozenDictType.Mro)
	}
	if FrozenDictType.New == nil {
		t.Fatal("FrozenDictType.New is nil")
	}
	for attr, want := range map[string]string{
		"__name__":     "frozendict",
		"__qualname__": "frozendict",
		"__module__":   "builtins",
	} {
		got, err := GetAttrString(FrozenDictType, attr)
		if err != nil {
			t.Fatalf("frozendict.%s failed: %v", attr, err)
		}
		if got != Object(String(want)) {
			t.Errorf("frozendict.%s = %v, want %q", attr, got, want)
		}
	}
	for _, name := range []string{"keys", "values", "items", "get", "copy", "fromkeys", "__class_getitem__"} {
		if _, ok := FrozenDictType.Dict.Get(name); !ok {
			t.Errorf("frozendict.%s is missing from FrozenDictType.Dict", name)
		}
	}
	for _, name := range []string{"update", "pop", "popitem", "clear", "setdefault"} {
		if _, ok := FrozenDictType.Dict.Get(name); ok {
			t.Errorf("frozendict.%s exists but CPython 3.15 has no such member", name)
		}
	}

	alias, err := GetItem(FrozenDictType, IntType)
	if err != nil {
		t.Fatalf("frozendict[int] failed: %v", err)
	}
	ga, ok := alias.(*GenericAlias)
	if !ok {
		t.Fatalf("frozendict[int] is %T, want *GenericAlias", alias)
	}
	if ga.Origin != FrozenDictType || len(ga.Args) != 1 || ga.Args[0] != IntType {
		t.Errorf("frozendict[int] = origin %v args %v, want frozendict[int]", ga.Origin, ga.Args)
	}
	obj, err := Call(ga, Tuple{NewStringDictFromItems(DictItem{"a", Int(1)})}, NewStringDict())
	if err != nil {
		t.Fatalf("frozendict[int]({'a': 1}) failed: %v", err)
	}
	if _, ok := obj.(*FrozenDict); !ok {
		t.Errorf("frozendict[int](...) returned %T, want *FrozenDict", obj)
	}
}

// TestFrozenDictConstruction checks the constructor forms, identity shortcut,
// ordering, repr/str, len and truthiness.
func TestFrozenDictConstruction(t *testing.T) {
	empty, err := Call(FrozenDictType, Tuple{}, NewStringDict())
	if err != nil {
		t.Fatalf("frozendict() failed: %v", err)
	}
	if _, ok := empty.(*FrozenDict); !ok {
		t.Errorf("frozendict() is %T, want *FrozenDict", empty)
	}
	if got := fdTestKeys(t, empty); len(got) != 0 {
		t.Errorf("keys of empty = %v, want none", got)
	}
	if repr, _ := ReprAsString(empty); repr != "frozendict()" {
		t.Errorf("repr(empty) = %q, want frozendict()", repr)
	}
	if str, _ := Str(empty); str != Object(String("frozendict()")) {
		t.Errorf("str(empty) = %q, want frozendict()", str)
	}
	if lenObj, err := Len(empty); err != nil || lenObj != Int(0) {
		t.Errorf("len(empty) = %v, %v, want 0", lenObj, err)
	}
	if truth, err := ObjectIsTrue(empty); err != nil || truth {
		t.Errorf("truth(empty) = %v, %v, want false", truth, err)
	}

	fd := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})
	if repr, _ := ReprAsString(fd); repr != "frozendict({'a': 1, 'b': 2})" {
		t.Errorf("repr(fd) = %q", repr)
	}
	if str, _ := Str(fd); str != Object(String("frozendict({'a': 1, 'b': 2})")) {
		t.Errorf("str(fd) = %q", str)
	}
	if truth, err := ObjectIsTrue(fd); err != nil || !truth {
		t.Errorf("truth(fd) = %v, %v, want true", truth, err)
	}
	items := fd.Items()
	if len(items) != 2 || items[0].Key != "a" || items[1].Key != "b" {
		t.Errorf("items = %v, want a then b", items)
	}

	// Keyword-only construction keeps keyword iteration order.
	kw, err := Call(FrozenDictType, Tuple{}, NewStringDictFromItems(DictItem{"b", Int(2)}, DictItem{"a", Int(1)}))
	if err != nil {
		t.Fatalf("frozendict(b=2, a=1) failed: %v", err)
	}
	if got, _ := ReprAsString(kw); got != "frozendict({'b': 2, 'a': 1})" {
		t.Errorf("frozendict(b=2, a=1) = %s", got)
	}

	// Pairs from a tuple list, a list pair and a two-character string.
	pairs := NewListFromItems([]Object{
		Tuple{String("a"), Int(1)},
		NewListFromItems([]Object{String("b"), Int(2)}),
		String("cd"),
	})
	built, err := Call(FrozenDictType, Tuple{pairs}, NewStringDict())
	if err != nil {
		t.Fatalf("frozendict(pairs) failed: %v", err)
	}
	if got, _ := ReprAsString(built); got != "frozendict({'a': 1, 'b': 2, 'c': 'd'})" {
		t.Errorf("frozendict(pairs) = %s", got)
	}
	// A non-sequence iterable of two elements is a valid pair too.
	iterPair := NewListFromItems([]Object{NewIterator(Tuple{String("x"), Int(9)})})
	if obj, err := Call(FrozenDictType, Tuple{iterPair}, NewStringDict()); err != nil {
		t.Fatalf("frozendict(iterator pair) failed: %v", err)
	} else if got, _ := ReprAsString(obj); got != "frozendict({'x': 9})" {
		t.Errorf("frozendict(iterator pair) = %s", got)
	}

	// Mapping plus keywords overrides in place, keeping the key's position.
	obj, err := Call(FrozenDictType, Tuple{NewStringDictFromItems(DictItem{"a", Int(1)})},
		NewStringDictFromItems(DictItem{"a", Int(2)}, DictItem{"b", Int(3)}))
	if err != nil {
		t.Fatalf("frozendict(mapping, kwargs) failed: %v", err)
	}
	if got, _ := ReprAsString(obj); got != "frozendict({'a': 2, 'b': 3})" {
		t.Errorf("frozendict(mapping, kwargs) = %s", got)
	}

	// frozendict(fd) is fd through the exact type; with keywords it copies.
	same, err := Call(FrozenDictType, Tuple{fd}, NewStringDict())
	if err != nil {
		t.Fatalf("frozendict(fd) failed: %v", err)
	}
	if same != Object(fd) {
		t.Error("frozendict(fd) did not return the same object")
	}
	copied, err := Call(FrozenDictType, Tuple{fd}, NewStringDictFromItems(DictItem{"c", Int(3)}))
	if err != nil {
		t.Fatalf("frozendict(fd, c=3) failed: %v", err)
	}
	if copied == Object(fd) {
		t.Error("frozendict(fd, c=3) returned fd itself")
	}
	if got, _ := ReprAsString(copied); got != "frozendict({'a': 1, 'b': 2, 'c': 3})" {
		t.Errorf("frozendict(fd, c=3) = %s", got)
	}
	// A different metatype does not take the identity shortcut.
	notSame, err := FrozenDictNew(ObjectType, Tuple{fd}, NewStringDict())
	if err != nil {
		t.Fatalf("FrozenDictNew(ObjectType, fd) failed: %v", err)
	}
	if notSame == Object(fd) {
		t.Error("FrozenDictNew with a non-frozendict metatype returned fd itself")
	}

	// NewFrozenDict stores an independent copy of the source dict.
	src := NewStringDictFromItems(DictItem{"a", Int(1)})
	fromSrc := NewFrozenDict(src)
	src.Set("a", Int(9))
	if got := fromSrc.Items()[0].Value; got != Int(1) {
		t.Errorf("NewFrozenDict did not copy its source: value = %v, want 1", got)
	}
	if got, _ := ReprAsString(fromSrc); got != "frozendict({'a': 1})" {
		t.Errorf("NewFrozenDict repr = %s", got)
	}
}

// TestFrozenDictConstructionErrors pins the measured CPython 3.15 error texts
// for bad constructor arguments.
func TestFrozenDictConstructionErrors(t *testing.T) {
	listKey := NewListFromItems([]Object{Int(1)})
	badKeyPair := Tuple{listKey, Int(2)}
	intKeyPair := Tuple{Int(1), Int(2)}
	for _, tc := range []struct {
		name     string
		args     Tuple
		wantName string
		wantText string
	}{
		{"two-args", Tuple{NewStringDict(), NewStringDict()}, "TypeError", "frozendict expected at most 1 argument, got 2"},
		{"string", Tuple{String("nope")}, "ValueError", "dictionary update sequence element #0 has length 1; 2 is required"},
		{"int", Tuple{Int(5)}, "TypeError", "'int' object is not iterable"},
		{"none", Tuple{None}, "TypeError", "'NoneType' object is not iterable"},
		{"bool", Tuple{Bool(true)}, "TypeError", "'bool' object is not iterable"},
		{"int-item", Tuple{NewListFromItems([]Object{Int(1)})}, "TypeError", "object is not iterable"},
		{"short-pair", Tuple{NewListFromItems([]Object{Tuple{String("a")}})}, "ValueError", "dictionary update sequence element #0 has length 1; 2 is required"},
		{"long-pair", Tuple{NewListFromItems([]Object{Tuple{String("a"), Int(1), Int(2)}})}, "ValueError", "dictionary update sequence element #0 has length 3; 2 is required"},
		{"empty-pair", Tuple{NewListFromItems([]Object{Tuple{}})}, "ValueError", "dictionary update sequence element #0 has length 0; 2 is required"},
		{"long-string", Tuple{NewListFromItems([]Object{String("abc")})}, "ValueError", "dictionary update sequence element #0 has length 3; 2 is required"},
		{"second-element", Tuple{NewListFromItems([]Object{Tuple{String("a"), Int(1)}, Tuple{String("b")}})}, "ValueError", "dictionary update sequence element #1 has length 1; 2 is required"},
		{"unhashable-key", Tuple{NewListFromItems([]Object{badKeyPair})}, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')"},
		{"int-key", Tuple{NewListFromItems([]Object{intKeyPair})}, "TypeError", "cannot convert dictionary key of type 'int' to a string key"},
		{"outer-iterator-error", Tuple{fdTestFailIter{}}, "RuntimeError", "iterboom"},
		{"outer-getattr-error", Tuple{fdTestBadGetAttr{}}, "RuntimeError", "getattrboom"},
		{"pair-iterator-error", Tuple{NewListFromItems([]Object{fdTestFailIter{}})}, "RuntimeError", "iterboom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Call(FrozenDictType, tc.args, NewStringDict())
			fdTestWantError(t, err, tc.wantName, tc.wantText)
		})
	}
}

// fdTestValueMap is a minimal mapping object for exercising
// frozenDictUpdateFromMapping directly.
type fdTestValueMap struct {
	values map[string]Object
	err    error
}

// Type of this test mapping object.
func (fdTestValueMap) Type() *Type {
	return ObjectType
}

// M__getitem__ returns the stored value, or err when set.
func (m fdTestValueMap) M__getitem__(key Object) (Object, error) {
	if m.err != nil {
		return nil, m.err
	}
	s, ok := key.(String)
	if !ok {
		return nil, ExceptionNewf(KeyError, "%v", key)
	}
	if value, ok := m.values[string(s)]; ok {
		return value, nil
	}
	return nil, ExceptionNewf(KeyError, "%v", key)
}

// fdTestFailKeysMethod returns a *Method named keys that returns result or
// returns callErr.
func fdTestFailKeysMethod(t *testing.T, result Object, callErr error) *Method {
	t.Helper()
	m, err := NewMethod("keys", func(self Object, args Tuple) (Object, error) {
		if callErr != nil {
			return nil, callErr
		}
		return result, nil
	}, 0, "")
	if err != nil {
		t.Fatalf("NewMethod failed: %v", err)
	}
	return m
}

// TestFrozenDictUpdateFromMapping checks the generic mapping protocol branch
// of the constructor and its error propagation.
func TestFrozenDictUpdateFromMapping(t *testing.T) {
	out := NewStringDict()
	mapping := fdTestValueMap{values: map[string]Object{"a": Int(7)}}
	keysFn := fdTestFailKeysMethod(t, Tuple{String("a")}, nil)
	if err := frozenDictUpdateFromMapping(out, mapping, keysFn); err != nil {
		t.Fatalf("frozenDictUpdateFromMapping failed: %v", err)
	}
	if got, ok := out.Get("a"); !ok || got != Int(7) {
		t.Errorf("mapping result = %v, %v, want a: 7", got, ok)
	}

	// keys() returning a non-iterable reports CPython's mapping message.
	out = NewStringDict()
	keysFn = fdTestFailKeysMethod(t, Int(5), nil)
	err := frozenDictUpdateFromMapping(out, mapping, keysFn)
	fdTestWantError(t, err, "TypeError", "object.keys() must return an iterable, not int")

	// keys() itself raising propagates its error.
	keysErr := ExceptionNewf(RuntimeError, "keysboom")
	keysFn = fdTestFailKeysMethod(t, Tuple{}, keysErr)
	err = frozenDictUpdateFromMapping(out, mapping, keysFn)
	fdTestWantError(t, err, "RuntimeError", "keysboom")

	// A keys object whose __iter__ raises a non-TypeError propagates.
	keysFn = fdTestFailKeysMethod(t, fdTestIterErr{}, nil)
	err = frozenDictUpdateFromMapping(out, mapping, keysFn)
	fdTestWantError(t, err, "RuntimeError", "baditer")

	// A key that is not a string uses the recorded conversion error.
	keysFn = fdTestFailKeysMethod(t, Tuple{Int(1)}, nil)
	err = frozenDictUpdateFromMapping(out, mapping, keysFn)
	fdTestWantError(t, err, "TypeError", "cannot convert dictionary key of type 'int' to a string key")

	// An unhashable key reports the frozendict key error.
	keysFn = fdTestFailKeysMethod(t, Tuple{NewListFromItems([]Object{Int(1)})}, nil)
	err = frozenDictUpdateFromMapping(out, mapping, keysFn)
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")

	// __getitem__ errors propagate.
	getErr := ExceptionNewf(KeyError, "missing")
	keysFn = fdTestFailKeysMethod(t, Tuple{String("missing")}, nil)
	err = frozenDictUpdateFromMapping(out, fdTestValueMap{err: getErr}, keysFn)
	fdTestWantError(t, err, "KeyError", "missing")
}

// fdTestFailIter is an iterable whose __next__ raises an error, for the
// iterator error paths of the mapping and pair readers.
type fdTestFailIter struct{}

// Type of this test iterator.
func (fdTestFailIter) Type() *Type { return IteratorType }

// M__iter__ returns the iterator itself.
func (fdTestFailIter) M__iter__() (Object, error) { return fdTestFailIter{}, nil }

// M__next__ raises the fixed error.
func (fdTestFailIter) M__next__() (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "iterboom")
}

// TestFrozenDictUpdateFromMappingIteratorError checks that an error raised by
// the keys iterator propagates.
func TestFrozenDictUpdateFromMappingIteratorError(t *testing.T) {
	keysFn := fdTestFailKeysMethod(t, fdTestFailIter{}, nil)
	err := frozenDictUpdateFromMapping(NewStringDict(), fdTestValueMap{}, keysFn)
	fdTestWantError(t, err, "RuntimeError", "iterboom")
}

// fdTestBadEq is an object whose __eq__ raises, for equality error paths.
type fdTestBadEq struct{}

// Type of this test object.
func (fdTestBadEq) Type() *Type { return ObjectType }

// M__eq__ raises the fixed error.
func (fdTestBadEq) M__eq__(other Object) (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "eqboom")
}

// fdTestBadRepr is an object whose repr raises, for repr error paths.
type fdTestBadRepr struct{}

// Type of this test object.
func (fdTestBadRepr) Type() *Type { return ObjectType }

// M__repr__ raises the fixed error.
func (fdTestBadRepr) M__repr__() (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "reprboom")
}

// fdTestIterErr is an object whose __iter__ raises, for iterator error paths.
type fdTestIterErr struct{}

// Type of this test object.
func (fdTestIterErr) Type() *Type { return ObjectType }

// M__iter__ raises the fixed error.
func (fdTestIterErr) M__iter__() (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "baditer")
}

// fdTestBadGetAttr is an object whose __getattribute__ raises a non-
// AttributeError, for attribute error propagation in the constructor.
type fdTestBadGetAttr struct{}

// Type of this test object.
func (fdTestBadGetAttr) Type() *Type { return ObjectType }

// M__getattribute__ raises the fixed error.
func (fdTestBadGetAttr) M__getattribute__(key string) (Object, error) {
	return nil, ExceptionNewf(RuntimeError, "getattrboom")
}
