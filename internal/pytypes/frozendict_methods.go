// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// frozendict methods and special methods

package pytypes

// frozenDictKeys implements frozendict.keys(): a view over the keys.
func frozenDictKeys(d *FrozenDict, rest Tuple) (Object, error) {
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "frozendict.keys() takes no arguments (%d given)", len(rest))
	}
	return newDictKeysView(d), nil
}

// frozenDictValues implements frozendict.values(): a view over the values.
func frozenDictValues(d *FrozenDict, rest Tuple) (Object, error) {
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "frozendict.values() takes no arguments (%d given)", len(rest))
	}
	return newDictValuesView(d), nil
}

// frozenDictItems implements frozendict.items(): a view over the (key, value)
// pairs.
func frozenDictItems(d *FrozenDict, rest Tuple) (Object, error) {
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "frozendict.items() takes no arguments (%d given)", len(rest))
	}
	return newDictItemsView(d), nil
}

// frozenDictGet implements frozendict.get(key[, default]): the value for key
// when present, otherwise default (None when not given). A hashable
// non-string key can never be present and returns the default; an unhashable
// key raises the recorded key TypeError.
func frozenDictGet(d *FrozenDict, rest Tuple) (Object, error) {
	if len(rest) < 1 {
		return nil, ExceptionNewf(TypeError, "get expected at least 1 argument, got 0")
	}
	if len(rest) > 2 {
		return nil, ExceptionNewf(TypeError, "get expected at most 2 arguments, got %d", len(rest))
	}
	if err := frozenDictKeyCheck(rest[0]); err != nil {
		return nil, err
	}
	if s, ok := rest[0].(String); ok {
		if value, found := d.dict.Get(string(s)); found {
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return None, nil
}

// frozenDictCopy implements frozendict.copy(): the receiver itself, because a
// frozendict is immutable (CPython 3.15 returns the same object).
func frozenDictCopy(d *FrozenDict, rest Tuple) (Object, error) {
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "frozendict.copy() takes no arguments (%d given)", len(rest))
	}
	return d, nil
}

// frozenDictFromKeys implements frozendict.fromkeys(iterable, value=None): a
// frozendict with every item of iterable as a key set to value. It ignores
// its receiver so both frozendict.fromkeys(...) and fd.fromkeys(...) work; the
// keys keep the iterable's order and a repeated key keeps its first position.
func frozenDictFromKeys(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "frozendict.fromkeys() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "fromkeys expected at least 1 argument, got 0")
	}
	if len(args) > 2 {
		return nil, ExceptionNewf(TypeError, "fromkeys expected at most 2 arguments, got %d", len(args))
	}
	value := Object(None)
	if len(args) == 2 {
		value = args[1]
	}
	out := NewStringDict()
	iterator, err := Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		item, err := Next(iterator)
		if err == StopIteration || IsException(StopIteration, err) {
			break
		}
		if err != nil {
			return nil, err
		}
		key, err := frozenDictKey(item)
		if err != nil {
			return nil, err
		}
		if _, found := out.Get(key); !found {
			out.Set(key, value)
		}
	}
	return &FrozenDict{dict: out}, nil
}

// M__repr__ returns CPython 3.15's representation: "frozendict()" when empty
// and "frozendict({...})" with the inner dict representation otherwise.
func (d *FrozenDict) M__repr__() (Object, error) {
	if d.dict.Len() == 0 {
		return String("frozendict()"), nil
	}
	inner, err := d.dict.M__repr__()
	if err != nil {
		return nil, err
	}
	return String("frozendict(" + string(inner.(String)) + ")"), nil
}

// M__str__ returns the same text as repr, as CPython's frozendict does.
func (d *FrozenDict) M__str__() (Object, error) {
	return d.M__repr__()
}

// M__len__ returns the number of items.
func (d *FrozenDict) M__len__() (Object, error) {
	return Int(d.dict.Len()), nil
}

// M__getitem__ returns the value stored for key. A missing string key raises
// KeyError(key); an unhashable key raises the recorded frozendict key
// TypeError and a hashable non-string key raises KeyError(key).
func (d *FrozenDict) M__getitem__(key Object) (Object, error) {
	if err := frozenDictKeyCheck(key); err != nil {
		return nil, err
	}
	if s, ok := key.(String); ok {
		if value, found := d.dict.Get(string(s)); found {
			return value, nil
		}
	}
	return nil, ExceptionNewf(KeyError, "%v", key)
}

// M__contains__ reports whether key is present. A hashable non-string key is
// absent and returns False; an unhashable key raises the recorded TypeError.
func (d *FrozenDict) M__contains__(key Object) (Object, error) {
	if err := frozenDictKeyCheck(key); err != nil {
		return nil, err
	}
	if s, ok := key.(String); ok {
		if _, found := d.dict.Get(string(s)); found {
			return True, nil
		}
	}
	return False, nil
}

// M__iter__ iterates the keys in insertion order.
func (d *FrozenDict) M__iter__() (Object, error) {
	return NewIterator(d.keyTuple(false)), nil
}

// M__reversed__ iterates the keys in reverse insertion order, as CPython's
// frozendict.__reversed__ does.
func (d *FrozenDict) M__reversed__() (Object, error) {
	return NewIterator(d.keyTuple(true)), nil
}

// keyTuple builds a tuple of the keys in insertion order, or reversed order
// when reverse is true.
func (d *FrozenDict) keyTuple(reverse bool) Tuple {
	keys := d.dict.Keys()
	tuple := make(Tuple, len(keys))
	for i := range keys {
		index := i
		if reverse {
			index = len(keys) - 1 - i
		}
		tuple[i] = String(keys[index])
	}
	return tuple
}

// M__hash__ returns the cached hash of the contents. The hash combines the
// key and value hashes commutatively so equal frozendicts hash equal
// regardless of insertion order, and an unhashable value raises CPython's
// "unhashable type: '<type>'" TypeError.
func (d *FrozenDict) M__hash__() (Object, error) {
	if d.hashed {
		return Int(d.hash), nil
	}
	var h int64
	for _, item := range d.dict.Items() {
		keyHash, err := hashObject(String(item.Key))
		if err != nil {
			return nil, err
		}
		valueHash, err := hashObject(item.Value)
		if err != nil {
			return nil, err
		}
		h += (keyHash * 1000003) ^ valueHash
	}
	d.hash = h
	d.hashed = true
	return Int(h), nil
}

// M__eq__ compares equal contents with another frozendict or with a dict,
// comparing values with Python equality. Any other operand returns
// NotImplemented so the reflected comparison or Python's fallback applies.
func (d *FrozenDict) M__eq__(other Object) (Object, error) {
	switch o := other.(type) {
	case *FrozenDict:
		return frozenDictEqual(d.dict, o.dict)
	case StringDict:
		return frozenDictEqual(d.dict, o)
	}
	return NotImplemented, nil
}

// M__ne__ is the negation of M__eq__ for frozendict and dict operands, and
// NotImplemented for anything else.
func (d *FrozenDict) M__ne__(other Object) (Object, error) {
	switch other.(type) {
	case *FrozenDict, StringDict:
	default:
		return NotImplemented, nil
	}
	eq, err := d.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if eq == True {
		return False, nil
	}
	return True, nil
}

// frozenDictEqual compares two StringDicts item by item using Python equality
// on the values, ignoring insertion order.
func frozenDictEqual(a, b StringDict) (Object, error) {
	if a.Len() != b.Len() {
		return False, nil
	}
	for _, item := range a.Items() {
		other, found := b.Get(item.Key)
		if !found {
			return False, nil
		}
		eq, err := Eq(item.Value, other)
		if err != nil {
			return nil, err
		}
		if eq == False {
			return False, nil
		}
	}
	return True, nil
}

// M__or__ implements frozendict | other for a dict or frozendict operand,
// returning a new frozendict with the receiver's key order followed by any
// new keys from other. Any other operand returns NotImplemented so Python
// reports CPython 3.15's unsupported-operand TypeError.
func (d *FrozenDict) M__or__(other Object) (Object, error) {
	switch o := other.(type) {
	case *FrozenDict:
		return frozenDictMerge(d.dict, o.dict), nil
	case StringDict:
		return frozenDictMerge(d.dict, o), nil
	}
	return NotImplemented, nil
}

// M__ror__ implements the reflected union. With a plain dict operand it
// returns a plain dict (CPython 3.15's dict | frozendict result type) with
// the dict's key order; with a frozendict operand it returns a frozendict.
// Any other operand returns NotImplemented.
func (d *FrozenDict) M__ror__(other Object) (Object, error) {
	switch o := other.(type) {
	case *FrozenDict:
		return frozenDictMerge(o.dict, d.dict), nil
	case StringDict:
		out := o.Copy()
		for _, item := range d.dict.Items() {
			out.Set(item.Key, item.Value)
		}
		return out, nil
	}
	return NotImplemented, nil
}

// frozenDictMerge returns a new frozendict with a's items followed by b's
// items, where a key present in both keeps its position and takes b's value.
func frozenDictMerge(a, b StringDict) *FrozenDict {
	out := a.Copy()
	for _, item := range b.Items() {
		out.Set(item.Key, item.Value)
	}
	return &FrozenDict{dict: out}
}

// M__getnewargs__ returns the single-element tuple CPython uses to reconstruct
// the frozendict, holding a fresh dict copy of its items.
func (d *FrozenDict) M__getnewargs__() (Object, error) {
	return Tuple{d.dict.Copy()}, nil
}

// M__getstate__ returns None, as CPython 3.15's frozendict does.
func (d *FrozenDict) M__getstate__() (Object, error) {
	return None, nil
}

// M__sizeof__ returns a positive size estimate. CPython 3.15's value depends
// on its internal hash-table allocation (56 bytes empty); gpython reports 56
// plus 8 bytes per item, which is an approximate size rather than a bit
// identical one.
func (d *FrozenDict) M__sizeof__() (Object, error) {
	return Int(56 + 8*d.dict.Len()), nil
}

// M__reduce__ raises CPython 3.15's TypeError because frozendict cannot be
// pickled. __reduce_ex__ is deferred until gpython has pickle/copyreg support.
func (d *FrozenDict) M__reduce__() (Object, error) {
	return nil, ExceptionNewf(TypeError, "cannot pickle 'frozendict' object")
}

// Make sure the interfaces are satisfied.
var _ Object = (*FrozenDict)(nil)
var _ I__len__ = (*FrozenDict)(nil)
var _ I__iter__ = (*FrozenDict)(nil)
var _ I__repr__ = (*FrozenDict)(nil)
var _ I__str__ = (*FrozenDict)(nil)
var _ I__getitem__ = (*FrozenDict)(nil)
var _ I__contains__ = (*FrozenDict)(nil)
var _ I__eq__ = (*FrozenDict)(nil)
var _ I__ne__ = (*FrozenDict)(nil)
var _ I__hash__ = (*FrozenDict)(nil)
var _ I__or__ = (*FrozenDict)(nil)
var _ I__ror__ = (*FrozenDict)(nil)
var _ I__reversed__ = (*FrozenDict)(nil)
