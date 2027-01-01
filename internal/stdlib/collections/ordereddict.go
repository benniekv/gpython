// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The OrderedDict type and its methods.
//
// The implementation keeps the entries in a slice in iteration order, so
// move_to_end can reorder without rebuilding a hash table. Keys are strings
// because gpython's dict keys are strings (Gap 2).

package collections

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// orderedDictDoc is CPython 3.15's OrderedDict.__doc__ first line.
const orderedDictDoc = `Dictionary that remembers insertion order`

// OrderedDict is an insertion-ordered dictionary with a move_to_end method.
type OrderedDict struct {
	items []pytypes.DictItem
}

// Type returns collections.OrderedDict.
func (d *OrderedDict) Type() *pytypes.Type { return orderedDictType }

// get returns the value for key and whether it is present.
func (d *OrderedDict) get(key string) (pytypes.Object, bool) {
	for _, item := range d.items {
		if item.Key == key {
			return item.Value, true
		}
	}
	return nil, false
}

// set inserts or updates key, keeping an existing key's position.
func (d *OrderedDict) set(key string, value pytypes.Object) {
	for i := range d.items {
		if d.items[i].Key == key {
			d.items[i].Value = value
			return
		}
	}
	d.items = append(d.items, pytypes.DictItem{Key: key, Value: value})
}

// delete removes key, reporting whether it was present.
func (d *OrderedDict) delete(key string) bool {
	for i := range d.items {
		if d.items[i].Key == key {
			d.items = append(d.items[:i], d.items[i+1:]...)
			return true
		}
	}
	return false
}

// orderedDictNew implements OrderedDict([items][, **kwargs]).
func orderedDictNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "OrderedDict expected at most 1 argument, got %d", len(args))
	}
	d := &OrderedDict{}
	if len(args) == 1 {
		if err := d.updateFrom(args[0]); err != nil {
			return nil, err
		}
	}
	for _, item := range kwargs.Items() {
		d.set(item.Key, item.Value)
	}
	return d, nil
}

// updateFrom fills d from a mapping or an iterable of key/value pairs.
func (d *OrderedDict) updateFrom(src pytypes.Object) error {
	switch v := src.(type) {
	case pytypes.StringDict:
		for _, item := range v.Items() {
			d.set(item.Key, item.Value)
		}
		return nil
	case *OrderedDict:
		for _, item := range v.items {
			d.set(item.Key, item.Value)
		}
		return nil
	case *DefaultDict:
		for _, item := range v.dict.Items() {
			d.set(item.Key, item.Value)
		}
		return nil
	}
	it, err := pytypes.Iter(src)
	if err != nil {
		return err
	}
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return nil
			}
			return err
		}
		pair, ok := item.(pytypes.Tuple)
		if !ok || len(pair) != 2 {
			return pytypes.ExceptionNewf(pytypes.ValueError, "dictionary update sequence element has length != 2")
		}
		key, ok := pair[0].(pytypes.String)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", pair[0].Type().Name)
		}
		d.set(string(key), pair[1])
	}
}

// odSelf resolves the receiver of an OrderedDict method.
func odSelf(self pytypes.Object, args pytypes.Tuple, name string) (*OrderedDict, pytypes.Tuple, error) {
	if d, ok := self.(*OrderedDict); ok {
		return d, args, nil
	}
	if len(args) == 0 {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "unbound method OrderedDict.%s() needs an argument", name)
	}
	if d, ok := args[0].(*OrderedDict); ok {
		return d, args[1:], nil
	}
	return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"descriptor '%s' for 'OrderedDict' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// M__len__ returns the number of entries.
func (d *OrderedDict) M__len__() (pytypes.Object, error) { return pytypes.Int(len(d.items)), nil }

// M__iter__ yields the keys in order.
func (d *OrderedDict) M__iter__() (pytypes.Object, error) {
	out := make(pytypes.Tuple, len(d.items))
	for i, item := range d.items {
		out[i] = pytypes.String(item.Key)
	}
	return pytypes.NewIterator(out), nil
}

// M__reversed__ yields the keys in reverse order.
func (d *OrderedDict) M__reversed__() (pytypes.Object, error) {
	out := make(pytypes.Tuple, len(d.items))
	for i, item := range d.items {
		out[len(d.items)-1-i] = pytypes.String(item.Key)
	}
	return pytypes.NewIterator(out), nil
}

// M__getitem__ returns the value for key.
func (d *OrderedDict) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	s, ok := key.(pytypes.String)
	if ok {
		if value, found := d.get(string(s)); found {
			return value, nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", key)
}

// M__setitem__ sets key to value.
func (d *OrderedDict) M__setitem__(key, value pytypes.Object) (pytypes.Object, error) {
	s, ok := key.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "FIXME can only have string keys!: %v", key)
	}
	d.set(string(s), value)
	return pytypes.None, nil
}

// M__delitem__ deletes key.
func (d *OrderedDict) M__delitem__(key pytypes.Object) (pytypes.Object, error) {
	if s, ok := key.(pytypes.String); ok && d.delete(string(s)) {
		return pytypes.None, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", key)
}

// M__contains__ reports whether key is present.
func (d *OrderedDict) M__contains__(key pytypes.Object) (pytypes.Object, error) {
	if s, ok := key.(pytypes.String); ok {
		_, found := d.get(string(s))
		return pytypes.NewBool(found), nil
	}
	return pytypes.False, nil
}

// M__repr__ returns OrderedDict({...}) matching CPython 3.15.
func (d *OrderedDict) M__repr__() (pytypes.Object, error) {
	parts := make([]string, len(d.items))
	for i, item := range d.items {
		k, err := pytypes.ReprAsString(pytypes.String(item.Key))
		if err != nil {
			return nil, err
		}
		v, err := pytypes.ReprAsString(item.Value)
		if err != nil {
			return nil, err
		}
		parts[i] = k + ": " + v
	}
	return pytypes.String("OrderedDict({" + strings.Join(parts, ", ") + "})"), nil
}

// M__eq__ compares mappings. Two OrderedDicts compare order-sensitively like
// CPython 3.15; an OrderedDict and a plain dict compare by contents.
func (d *OrderedDict) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	switch v := other.(type) {
	case *OrderedDict:
		if len(d.items) != len(v.items) {
			return pytypes.False, nil
		}
		for i := range d.items {
			if d.items[i].Key != v.items[i].Key {
				return pytypes.False, nil
			}
			eq, err := pytypes.Eq(d.items[i].Value, v.items[i].Value)
			if err != nil {
				return nil, err
			}
			if eq != pytypes.True {
				return pytypes.False, nil
			}
		}
		return pytypes.True, nil
	case pytypes.StringDict:
		if len(d.items) != v.Len() {
			return pytypes.False, nil
		}
		for _, item := range d.items {
			ov, found := v.Get(item.Key)
			if !found {
				return pytypes.False, nil
			}
			eq, err := pytypes.Eq(item.Value, ov)
			if err != nil {
				return nil, err
			}
			if eq != pytypes.True {
				return pytypes.False, nil
			}
		}
		return pytypes.True, nil
	}
	return pytypes.NotImplemented, nil
}

// M__ne__ is the negation of M__eq__.
func (d *OrderedDict) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	res, err := d.M__eq__(other)
	if err != nil || res == pytypes.NotImplemented {
		return res, err
	}
	return pytypes.NewBool(res != pytypes.True), nil
}
