// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the frozendict views, method surface, argument error texts,
// immutability, union operators and dict integration (phase 34, PEP 814).

package pytypes

import (
	"testing"
)

// TestFrozenDictViews checks the keys/items/values views: type names, length,
// iteration, membership and repr, including their error paths.
func TestFrozenDictViews(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})

	keysObj, err := fdTestGet(t, fd, "keys", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("fd.keys() failed: %v", err)
	}
	keys, ok := keysObj.(*dictKeysView)
	if !ok {
		t.Fatalf("fd.keys() is %T, want *dictKeysView", keysObj)
	}
	if keys.Type().Name != "dict_keys" {
		t.Errorf("keys view type = %q, want dict_keys", keys.Type().Name)
	}
	if mod, err := GetAttrString(keys.Type(), "__module__"); err != nil || mod != Object(String("builtins")) {
		t.Errorf("dict_keys.__module__ = %v, %v, want builtins", mod, err)
	}
	if n, err := Len(keys); err != nil || n != Int(2) {
		t.Errorf("len(fd.keys()) = %v, %v, want 2", n, err)
	}
	if got := fdTestKeys(t, keys); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("list(fd.keys()) = %v, want [a b]", got)
	}
	if in, err := keys.M__contains__(String("a")); err != nil || in != True {
		t.Errorf("'a' in fd.keys() = %v, %v, want True", in, err)
	}
	if in, err := keys.M__contains__(String("z")); err != nil || in != False {
		t.Errorf("'z' in fd.keys() = %v, %v, want False", in, err)
	}
	if repr, err := keys.M__repr__(); err != nil || repr != Object(String("dict_keys(['a', 'b'])")) {
		t.Errorf("repr(fd.keys()) = %v, %v", repr, err)
	}

	itemsObj, err := fdTestGet(t, fd, "items", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("fd.items() failed: %v", err)
	}
	items, ok := itemsObj.(*dictItemsView)
	if !ok {
		t.Fatalf("fd.items() is %T, want *dictItemsView", itemsObj)
	}
	if items.Type().Name != "dict_items" {
		t.Errorf("items view type = %q, want dict_items", items.Type().Name)
	}
	if n, err := Len(items); err != nil || n != Int(2) {
		t.Errorf("len(fd.items()) = %v, %v, want 2", n, err)
	}
	if repr, err := items.M__repr__(); err != nil || repr != Object(String("dict_items([('a', 1), ('b', 2)])")) {
		t.Errorf("repr(fd.items()) = %v, %v", repr, err)
	}
	for _, tc := range []struct {
		name string
		item Object
		want Object
	}{
		{"present", Tuple{String("a"), Int(1)}, True},
		{"wrong-value", Tuple{String("a"), Int(2)}, False},
		{"missing-key", Tuple{String("z"), Int(1)}, False},
		{"nonpair", String("a"), False},
		{"wrong-length", Tuple{String("a")}, False},
		{"nonstring-key", Tuple{Int(1), Int(2)}, False},
	} {
		got, err := items.M__contains__(tc.item)
		if err != nil {
			t.Errorf("items contains %s failed: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("items contains %s = %v, want %v", tc.name, got, tc.want)
		}
	}
	_, err = items.M__contains__(Tuple{NewListFromItems([]Object{Int(1)}), Int(2)})
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")
	badEqFd := fdTestNew(t, DictItem{"a", fdTestBadEq{}})
	badItemsView := newDictItemsView(badEqFd)
	if _, err := badItemsView.M__contains__(Tuple{String("a"), fdTestBadEq{}}); err == nil {
		t.Error("items contains with bad __eq__ returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "eqboom")
	}

	valuesObj, err := fdTestGet(t, fd, "values", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("fd.values() failed: %v", err)
	}
	values, ok := valuesObj.(*dictValuesView)
	if !ok {
		t.Fatalf("fd.values() is %T, want *dictValuesView", valuesObj)
	}
	if values.Type().Name != "dict_values" {
		t.Errorf("values view type = %q, want dict_values", values.Type().Name)
	}
	if n, err := Len(values); err != nil || n != Int(2) {
		t.Errorf("len(fd.values()) = %v, %v, want 2", n, err)
	}
	if repr, err := values.M__repr__(); err != nil || repr != Object(String("dict_values([1, 2])")) {
		t.Errorf("repr(fd.values()) = %v, %v", repr, err)
	}
	for _, tc := range []struct {
		name string
		item Object
		want Object
	}{
		{"present", Int(1), True},
		{"equal-number", Float(2.0), True},
		{"absent", Int(9), False},
	} {
		got, err := values.M__contains__(tc.item)
		if err != nil {
			t.Errorf("values contains %s failed: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("values contains %s = %v, want %v", tc.name, got, tc.want)
		}
	}
	if n := len(values.valueTuple()); n != 2 {
		t.Errorf("valueTuple len = %d, want 2", n)
	}
	if n := len(items.pairTuple()); n != 2 {
		t.Errorf("pairTuple len = %d, want 2", n)
	}
	badValuesView := newDictValuesView(fdTestNew(t, DictItem{"a", fdTestBadEq{}}))
	if _, err := badValuesView.M__contains__(fdTestBadEq{}); err == nil {
		t.Error("values contains with bad __eq__ returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "eqboom")
	}

	// Empty views render with empty lists.
	empty := &FrozenDict{}
	for _, tc := range []struct {
		name string
		obj  Object
		want string
	}{
		{"keys", newDictKeysView(empty), "dict_keys([])"},
		{"items", newDictItemsView(empty), "dict_items([])"},
		{"values", newDictValuesView(empty), "dict_values([])"},
	} {
		got, err := tc.obj.(I__repr__).M__repr__()
		if err != nil || got != Object(String(tc.want)) {
			t.Errorf("empty %s repr = %v, %v, want %s", tc.name, got, err, tc.want)
		}
	}
	// Repr errors from an unprintable value propagate for items and values.
	badRepr := fdTestNew(t, DictItem{"a", fdTestBadRepr{}})
	if _, err := newDictItemsView(badRepr).M__repr__(); err == nil {
		t.Error("items repr with bad value returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "reprboom")
	}
	if _, err := newDictValuesView(badRepr).M__repr__(); err == nil {
		t.Error("values repr with bad value returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "reprboom")
	}
}

// TestFrozenDictMethodSurface checks bound and unbound calls, argument count
// and keyword errors, and fromkeys.
func TestFrozenDictMethodSurface(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)})

	// Unbound method calls through frozendict.<name>(fd, ...).
	for _, name := range []string{"keys", "values", "items"} {
		fn, err := GetAttrString(FrozenDictType, name)
		if err != nil {
			t.Fatalf("frozendict.%s lookup failed: %v", name, err)
		}
		got, err := Call(fn, Tuple{fd}, StringDict{})
		if err != nil {
			t.Errorf("frozendict.%s(fd) failed: %v", name, err)
		} else if got.Type() == nil {
			t.Errorf("frozendict.%s(fd) returned a nil type", name)
		}
		if _, err := Call(fn, Tuple{}, StringDict{}); err == nil {
			t.Errorf("frozendict.%s() returned no error", name)
		} else {
			fdTestWantError(t, err, "TypeError", "unbound method frozendict."+name+"() needs an argument")
		}
		if _, err := Call(fn, Tuple{Int(1)}, StringDict{}); err == nil {
			t.Errorf("frozendict.%s(1) returned no error", name)
		} else {
			fdTestWantError(t, err, "TypeError", "descriptor '"+name+"' for 'frozendict' objects doesn't apply to a 'int' object")
		}
	}
	getFn, err := GetAttrString(FrozenDictType, "get")
	if err != nil {
		t.Fatalf("frozendict.get lookup failed: %v", err)
	}
	if got, err := Call(getFn, Tuple{fd, String("a")}, StringDict{}); err != nil || got != Int(1) {
		t.Errorf("frozendict.get(fd, 'a') = %v, %v, want 1", got, err)
	}
	if _, err := Call(getFn, Tuple{fd}, StringDict{}); err == nil {
		t.Error("frozendict.get(fd) returned no error")
	} else {
		fdTestWantError(t, err, "TypeError", "get expected at least 1 argument, got 0")
	}
	copyFn, err := GetAttrString(FrozenDictType, "copy")
	if err != nil {
		t.Fatalf("frozendict.copy lookup failed: %v", err)
	}
	if got, err := Call(copyFn, Tuple{fd}, StringDict{}); err != nil || got != Object(fd) {
		t.Errorf("frozendict.copy(fd) = %v, %v, want fd", got, err)
	}
	if _, err := Call(copyFn, Tuple{}, StringDict{}); err == nil {
		t.Error("frozendict.copy() returned no error")
	} else {
		fdTestWantError(t, err, "TypeError", "unbound method frozendict.copy() needs an argument")
	}

	// Argument count errors for the bound methods.
	for _, tc := range []struct {
		name string
		args Tuple
		want string
	}{
		{"keys", Tuple{Int(1)}, "frozendict.keys() takes no arguments (1 given)"},
		{"values", Tuple{Int(1)}, "frozendict.values() takes no arguments (1 given)"},
		{"items", Tuple{Int(1)}, "frozendict.items() takes no arguments (1 given)"},
		{"copy", Tuple{Int(1)}, "frozendict.copy() takes no arguments (1 given)"},
		{"get", Tuple{}, "get expected at least 1 argument, got 0"},
		{"get", Tuple{String("a"), Int(1), Int(2)}, "get expected at most 2 arguments, got 3"},
	} {
		_, err := fdTestGet(t, fd, tc.name, tc.args, StringDict{})
		fdTestWantError(t, err, "TypeError", tc.want)
	}

	// Keyword rejection for a registered method and for get.
	_, err = fdTestGet(t, fd, "keys", Tuple{}, NewStringDictFromItems(DictItem{"x", Int(1)}))
	fdTestWantError(t, err, "TypeError", "frozendict.keys() takes no keyword arguments")
	_, err = fdTestGet(t, fd, "get", Tuple{String("a")}, NewStringDictFromItems(DictItem{"default", Int(1)}))
	fdTestWantError(t, err, "TypeError", "frozendict.get() takes no keyword arguments")

	// fromkeys as a class and as an instance method.
	fromKeysFn, err := GetAttrString(FrozenDictType, "fromkeys")
	if err != nil {
		t.Fatalf("frozendict.fromkeys lookup failed: %v", err)
	}
	keysList := NewListFromItems([]Object{String("a"), String("b")})
	got, err := Call(fromKeysFn, Tuple{keysList}, StringDict{})
	if err != nil {
		t.Fatalf("frozendict.fromkeys failed: %v", err)
	}
	if repr, _ := ReprAsString(got); repr != "frozendict({'a': None, 'b': None})" {
		t.Errorf("frozendict.fromkeys = %s", repr)
	}
	got, err = Call(fromKeysFn, Tuple{keysList, Int(0)}, StringDict{})
	if err != nil {
		t.Fatalf("frozendict.fromkeys with value failed: %v", err)
	}
	if repr, _ := ReprAsString(got); repr != "frozendict({'a': 0, 'b': 0})" {
		t.Errorf("frozendict.fromkeys with value = %s", repr)
	}
	dup := NewListFromItems([]Object{String("a"), String("a")})
	got, err = Call(fromKeysFn, Tuple{dup, Int(1)}, StringDict{})
	if err != nil || len(got.(*FrozenDict).Items()) != 1 {
		t.Errorf("duplicate fromkeys = %v, %v, want one item", got, err)
	}
	if got, err := fdTestGet(t, fd, "fromkeys", Tuple{keysList, Int(2)}, StringDict{}); err != nil {
		t.Errorf("fd.fromkeys failed: %v", err)
	} else if repr, _ := ReprAsString(got); repr != "frozendict({'a': 2, 'b': 2})" {
		t.Errorf("fd.fromkeys = %s", repr)
	}
	_, err = Call(fromKeysFn, Tuple{}, StringDict{})
	fdTestWantError(t, err, "TypeError", "fromkeys expected at least 1 argument, got 0")
	_, err = Call(fromKeysFn, Tuple{keysList, Int(1), Int(2)}, StringDict{})
	fdTestWantError(t, err, "TypeError", "fromkeys expected at most 2 arguments, got 3")
	_, err = Call(fromKeysFn, Tuple{keysList}, NewStringDictFromItems(DictItem{"value", Int(0)}))
	fdTestWantError(t, err, "TypeError", "frozendict.fromkeys() takes no keyword arguments")
	_, err = Call(fromKeysFn, Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{})
	fdTestWantError(t, err, "TypeError", "cannot convert dictionary key of type 'int' to a string key")
	_, err = Call(fromKeysFn, Tuple{NewListFromItems([]Object{NewListFromItems([]Object{Int(1)})})}, StringDict{})
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")
	_, err = Call(fromKeysFn, Tuple{Int(5)}, StringDict{})
	fdTestWantError(t, err, "TypeError", "'int' object is not iterable")
	_, err = Call(fromKeysFn, Tuple{fdTestFailIter{}}, StringDict{})
	fdTestWantError(t, err, "RuntimeError", "iterboom")
}

// TestFrozenDictImmutability checks the item assignment/deletion errors and
// that the mutating dict methods are absent.
func TestFrozenDictImmutability(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)})
	_, err := SetItem(fd, String("a"), Int(2))
	fdTestWantError(t, err, "TypeError", "'frozendict' object does not support item assignment")
	_, err = DelItem(fd, String("a"))
	fdTestWantError(t, err, "TypeError", "'frozendict' object does not support item deletion")
	for _, name := range []string{"update", "pop", "popitem", "clear", "setdefault", "__ior__"} {
		_, err := GetAttrString(fd, name)
		if err == nil {
			t.Errorf("fd.%s exists, want AttributeError", name)
			continue
		}
		gotName, _ := fdTestError(t, err)
		if gotName != "AttributeError" {
			t.Errorf("fd.%s error = %s, want AttributeError", name, gotName)
		}
	}
	// A rebinding |= goes through __or__ because there is no __ior__.
	rebound, err := IOr(fd, NewStringDictFromItems(DictItem{"b", Int(2)}))
	if err != nil {
		t.Fatalf("fd |= dict failed: %v", err)
	}
	if _, ok := rebound.(*FrozenDict); !ok {
		t.Errorf("fd |= dict returned %T, want *FrozenDict", rebound)
	}
	if repr, _ := ReprAsString(rebound); repr != "frozendict({'a': 1, 'b': 2})" {
		t.Errorf("fd |= dict = %s", repr)
	}
}

// TestFrozenDictUnionOperators checks | and reflected | result types and
// operand handling.
func TestFrozenDictUnionOperators(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})
	dict := NewStringDictFromItems(DictItem{"a", Int(0)}, DictItem{"c", Int(3)})
	other := fdTestNew(t, DictItem{"a", Int(9)}, DictItem{"c", Int(3)})

	got, err := Or(fd, dict)
	if err != nil {
		t.Fatalf("fd | dict failed: %v", err)
	}
	if _, ok := got.(*FrozenDict); !ok {
		t.Errorf("fd | dict returned %T, want *FrozenDict", got)
	}
	if repr, _ := ReprAsString(got); repr != "frozendict({'a': 0, 'b': 2, 'c': 3})" {
		t.Errorf("fd | dict = %s", repr)
	}
	got, err = Or(fd, other)
	if err != nil {
		t.Fatalf("fd | frozendict failed: %v", err)
	}
	if _, ok := got.(*FrozenDict); !ok {
		t.Errorf("fd | frozendict returned %T, want *FrozenDict", got)
	}
	if repr, _ := ReprAsString(got); repr != "frozendict({'a': 9, 'b': 2, 'c': 3})" {
		t.Errorf("fd | frozendict = %s", repr)
	}
	got, err = Or(NewStringDictFromItems(DictItem{"z", Int(0)}), fd)
	if err != nil {
		t.Fatalf("dict | fd failed: %v", err)
	}
	if _, ok := got.(StringDict); !ok {
		t.Errorf("dict | fd returned %T, want StringDict", got)
	}
	if repr, _ := ReprAsString(got); repr != "{'z': 0, 'a': 1, 'b': 2}" {
		t.Errorf("dict | fd = %s", repr)
	}

	if res, err := fd.M__or__(Int(3)); err != nil || res != NotImplemented {
		t.Errorf("fd.__or__(3) = %v, %v, want NotImplemented", res, err)
	}
	if res, err := fd.M__ror__(Int(3)); err != nil || res != NotImplemented {
		t.Errorf("fd.__ror__(3) = %v, %v, want NotImplemented", res, err)
	}
	if got, err := fd.M__ror__(other); err != nil {
		t.Fatalf("fd.__ror__(frozendict) failed: %v", err)
	} else if repr, _ := ReprAsString(got); repr != "frozendict({'a': 1, 'c': 3, 'b': 2})" {
		t.Errorf("fd.__ror__(frozendict) = %s", repr)
	}
	if got, err := fd.M__ror__(NewStringDictFromItems(DictItem{"b", Int(0)}, DictItem{"z", Int(9)})); err != nil {
		t.Fatalf("fd.__ror__(dict) failed: %v", err)
	} else if repr, _ := ReprAsString(got); repr != "{'b': 2, 'z': 9, 'a': 1}" {
		t.Errorf("fd.__ror__(dict) = %s", repr)
	}

	_, err = Or(fd, Int(3))
	fdTestWantError(t, err, "TypeError", "unsupported operand type(s) for |: 'frozendict' and 'int'")
	_, err = Or(Int(3), fd)
	fdTestWantError(t, err, "TypeError", "unsupported operand type(s) for |: 'int' and 'frozendict'")

	// A mutable dict | frozendict and |= frozendict both update through the
	// merged dict paths.
	mergeA := NewStringDictFromItems(DictItem{"z", Int(0)})
	if res, err := mergeA.M__ior__(fd); err != nil {
		t.Fatalf("dict |= frozendict failed: %v", err)
	} else if repr, _ := ReprAsString(res); repr != "{'z': 0, 'a': 1, 'b': 2}" {
		t.Errorf("dict |= frozendict = %s", repr)
	}
	if res, err := IOr(mergeA, other); err != nil {
		t.Fatalf("dict |= frozendict via IOr failed: %v", err)
	} else if repr, _ := ReprAsString(res); repr != "{'z': 0, 'a': 9, 'b': 2, 'c': 3}" {
		t.Errorf("dict |= frozendict via IOr = %s", repr)
	}
}

// TestFrozenDictDictIntegration checks dict(frozendict) and dict.update with a
// frozendict source.
func TestFrozenDictDictIntegration(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})
	got, err := Call(StringDictType, Tuple{fd}, StringDict{})
	if err != nil {
		t.Fatalf("dict(fd) failed: %v", err)
	}
	if repr, _ := ReprAsString(got); repr != "{'a': 1, 'b': 2}" {
		t.Errorf("dict(fd) = %s", repr)
	}
	got, err = Call(StringDictType, Tuple{fd}, NewStringDictFromItems(DictItem{"c", Int(3)}))
	if err != nil {
		t.Fatalf("dict(fd, c=3) failed: %v", err)
	}
	if repr, _ := ReprAsString(got); repr != "{'a': 1, 'b': 2, 'c': 3}" {
		t.Errorf("dict(fd, c=3) = %s", repr)
	}
	out := NewStringDictFromItems(DictItem{"z", Int(0)})
	if err := dictUpdateFrom(out, fd); err != nil {
		t.Fatalf("dictUpdateFrom(fd) failed: %v", err)
	}
	if repr, _ := ReprAsString(out); repr != "{'z': 0, 'a': 1, 'b': 2}" {
		t.Errorf("dict.update(fd) = %s", repr)
	}
}
