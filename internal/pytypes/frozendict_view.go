// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Views returned by frozendict.keys(), values() and items().
//
// CPython 3.15 returns the shared dict_keys, dict_items and dict_values view
// objects from frozendict; their type names, reprs and iteration match here.
// The views implement len, iteration, membership and repr. Set operations and
// equality on dict_keys are not implemented in this phase (recorded deviation
// in frozendict.go).

package pytypes

import (
	"strings"
)

// dictKeysViewType is CPython's dict_keys type used by frozendict.keys().
var dictKeysViewType = NewType("dict_keys", "dict_keys view")

// dictItemsViewType is CPython's dict_items type used by frozendict.items().
var dictItemsViewType = NewType("dict_items", "dict_items view")

// dictValuesViewType is CPython's dict_values type used by
// frozendict.values().
var dictValuesViewType = NewType("dict_values", "dict_values view")

// dictKeysView is a live view over a dict's or frozendict's keys. useSdict
// selects the StringDict backing; otherwise dict points at the FrozenDict.
type dictKeysView struct {
	dict     *FrozenDict
	sdict    StringDict
	useSdict bool
}

// dictItemsView is a live view over a frozendict's (key, value) pairs.
type dictItemsView struct {
	dict *FrozenDict
}

// dictValuesView is a live view over a frozendict's values.
type dictValuesView struct {
	dict *FrozenDict
}

// newDictKeysView returns a view over d's keys.
func newDictKeysView(d *FrozenDict) *dictKeysView {
	return &dictKeysView{dict: d}
}

// newDictItemsView returns a view over d's items.
func newDictItemsView(d *FrozenDict) *dictItemsView {
	return &dictItemsView{dict: d}
}

// newDictValuesView returns a view over d's values.
func newDictValuesView(d *FrozenDict) *dictValuesView {
	return &dictValuesView{dict: d}
}

// Type of this dictKeysView object.
func (v *dictKeysView) Type() *Type {
	return dictKeysViewType
}

// Type of this dictItemsView object.
func (v *dictItemsView) Type() *Type {
	return dictItemsViewType
}

// Type of this dictValuesView object.
func (v *dictValuesView) Type() *Type {
	return dictValuesViewType
}

// keysSlice returns the view's keys in insertion order.
func (v *dictKeysView) keysSlice() []Object {
	if v.useSdict {
		items := v.sdict.ObjectItems()
		out := make([]Object, len(items))
		for i, item := range items {
			out[i] = item.Key
		}
		return out
	}
	keys := v.dict.keyTuple(false)
	out := make([]Object, len(keys))
	copy(out, keys)
	return out
}

// M__len__ returns the number of keys.
func (v *dictKeysView) M__len__() (Object, error) {
	return Int(len(v.keysSlice())), nil
}

// M__len__ returns the number of items.
func (v *dictItemsView) M__len__() (Object, error) {
	return Int(v.dict.dict.Len()), nil
}

// M__len__ returns the number of values.
func (v *dictValuesView) M__len__() (Object, error) {
	return Int(v.dict.dict.Len()), nil
}

// M__iter__ iterates the keys in insertion order.
func (v *dictKeysView) M__iter__() (Object, error) {
	return NewIterator(Tuple(v.keysSlice())), nil
}

// M__iter__ iterates the (key, value) pairs in insertion order.
func (v *dictItemsView) M__iter__() (Object, error) {
	return NewIterator(v.pairTuple()), nil
}

// M__iter__ iterates the values in insertion order.
func (v *dictValuesView) M__iter__() (Object, error) {
	return NewIterator(v.valueTuple()), nil
}

// pairTuple builds a tuple of (key, value) tuples in insertion order.
func (v *dictItemsView) pairTuple() Tuple {
	items := v.dict.dict.Items()
	tuple := make(Tuple, len(items))
	for i, item := range items {
		tuple[i] = Tuple{String(item.Key), item.Value}
	}
	return tuple
}

// valueTuple builds a tuple of the values in insertion order.
func (v *dictValuesView) valueTuple() Tuple {
	items := v.dict.dict.Items()
	tuple := make(Tuple, len(items))
	for i, item := range items {
		tuple[i] = item.Value
	}
	return tuple
}

// M__contains__ reports whether a key is present in the view, using the same
// rules as the mapping's __contains__.
func (v *dictKeysView) M__contains__(key Object) (Object, error) {
	if v.useSdict {
		if s, ok := key.(String); ok {
			if _, found := v.sdict.Get(string(s)); found {
				return True, nil
			}
			return False, nil
		}
		_, found, err := v.sdict.GetObject(key)
		if err != nil {
			return nil, err
		}
		return NewBool(found), nil
	}
	return v.dict.M__contains__(key)
}

// M__contains__ reports whether a (key, value) pair is in the view. A
// non-tuple or a tuple whose length is not 2 is simply absent, as CPython
// 3.15 reports.
func (v *dictItemsView) M__contains__(item Object) (Object, error) {
	pair, ok := item.(Tuple)
	if !ok || len(pair) != 2 {
		return False, nil
	}
	if err := frozenDictKeyCheck(pair[0]); err != nil {
		return nil, err
	}
	key, ok := pair[0].(String)
	if !ok {
		return False, nil
	}
	value, found := v.dict.dict.Get(string(key))
	if !found {
		return False, nil
	}
	return Eq(value, pair[1])
}

// M__contains__ reports whether a value equal to item is present.
func (v *dictValuesView) M__contains__(item Object) (Object, error) {
	for _, value := range v.valueTuple() {
		eq, err := Eq(value, item)
		if err != nil {
			return nil, err
		}
		if eq == True {
			return True, nil
		}
	}
	return False, nil
}

// M__repr__ returns CPython's dict_keys([...]) repr.
func (v *dictKeysView) M__repr__() (Object, error) {
	items := v.keysSlice()
	parts := make([]string, len(items))
	for i, key := range items {
		text, err := ReprAsString(key)
		if err != nil {
			return nil, err
		}
		parts[i] = text
	}
	return String("dict_keys([" + strings.Join(parts, ", ") + "])"), nil
}

// M__sub__ implements dict_keys - iterable, returning a set of the keys not
// in the right-hand iterable. Pulled forward for Lib/csv.py's DictWriter
// (rowdict.keys() - self.fieldnames); the other set operations and equality
// remain for the later dict-views phase.
// SMOKE-FIX: csv.DictWriter(...).writeheader() failed with TypeError
// "unsupported operand type(s) for -: 'iterator' and 'list'" because
// dict.keys() returned a plain iterator with no __sub__.
func (v *dictKeysView) M__sub__(other Object) (Object, error) {
	var otherItems []Object
	err := Iterate(other, func(item Object) bool {
		otherItems = append(otherItems, item)
		return false
	})
	if err != nil {
		return nil, ExceptionNewf(TypeError,
			"unsupported operand type(s) for -: 'dict_keys' and '%s'", other.Type().Name)
	}
	var result []Object
	for _, key := range v.keysSlice() {
		excluded := false
		for _, item := range otherItems {
			eq, err := Eq(key, item)
			if err != nil {
				return nil, err
			}
			if eq == True {
				excluded = true
				break
			}
		}
		if !excluded {
			result = append(result, key)
		}
	}
	return NewSetFromItems(result), nil
}

// M__repr__ returns CPython's dict_items([...]) repr.
func (v *dictItemsView) M__repr__() (Object, error) {
	pairs := v.pairTuple()
	parts := make([]string, len(pairs))
	for i, pair := range pairs {
		text, err := ReprAsString(pair)
		if err != nil {
			return nil, err
		}
		parts[i] = text
	}
	return String("dict_items([" + strings.Join(parts, ", ") + "])"), nil
}

// M__repr__ returns CPython's dict_values([...]) repr.
func (v *dictValuesView) M__repr__() (Object, error) {
	values := v.valueTuple()
	parts := make([]string, len(values))
	for i, value := range values {
		text, err := ReprAsString(value)
		if err != nil {
			return nil, err
		}
		parts[i] = text
	}
	return String("dict_values([" + strings.Join(parts, ", ") + "])"), nil
}

// Make sure the interfaces are satisfied.
var _ Object = (*dictKeysView)(nil)
var _ Object = (*dictItemsView)(nil)
var _ Object = (*dictValuesView)(nil)
var _ I__len__ = (*dictKeysView)(nil)
var _ I__iter__ = (*dictKeysView)(nil)
var _ I__contains__ = (*dictKeysView)(nil)
var _ I__repr__ = (*dictKeysView)(nil)
var _ I__sub__ = (*dictKeysView)(nil)
var _ I__len__ = (*dictItemsView)(nil)
var _ I__iter__ = (*dictItemsView)(nil)
var _ I__contains__ = (*dictItemsView)(nil)
var _ I__repr__ = (*dictItemsView)(nil)
var _ I__len__ = (*dictValuesView)(nil)
var _ I__iter__ = (*dictValuesView)(nil)
var _ I__contains__ = (*dictValuesView)(nil)
var _ I__repr__ = (*dictValuesView)(nil)
