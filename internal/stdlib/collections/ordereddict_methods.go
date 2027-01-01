// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The OrderedDict method wrappers and type setup.

package collections

import "github.com/go-python/gpython/internal/pytypes"

// odMoveToEndMethod implements OrderedDict.move_to_end(key, last=True).
func odMoveToEndMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "move_to_end")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "move_to_end expected 1 or 2 arguments, got %d", len(rest))
	}
	last := true
	if len(rest) == 2 {
		last, err = pytypes.ObjectIsTrue(rest[1])
		if err != nil {
			return nil, err
		}
	}
	if v, ok := kwargs.Get("last"); ok {
		last, err = pytypes.ObjectIsTrue(v)
		if err != nil {
			return nil, err
		}
	}
	key, ok := rest[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", rest[0])
	}
	for i := range d.items {
		if d.items[i].Key == string(key) {
			item := d.items[i]
			d.items = append(d.items[:i], d.items[i+1:]...)
			if last {
				d.items = append(d.items, item)
			} else {
				d.items = append([]pytypes.DictItem{item}, d.items...)
			}
			return pytypes.None, nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", rest[0])
}

// odPopitemMethod implements OrderedDict.popitem(last=True).
func odPopitemMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "popitem")
	if err != nil {
		return nil, err
	}
	if len(rest) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "popitem expected at most 1 argument, got %d", len(rest))
	}
	// SMOKE-FIX: OrderedDict.popitem(last=False) ignored the keyword and
	// popped the last item instead of the first.
	last := true
	if len(rest) == 1 {
		last, err = pytypes.ObjectIsTrue(rest[0])
		if err != nil {
			return nil, err
		}
	}
	for _, key := range kwargs.Keys() {
		if key != "last" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "popitem() got an unexpected keyword argument '%s'", key)
		}
	}
	if v, ok := kwargs.Get("last"); ok {
		last, err = pytypes.ObjectIsTrue(v)
		if err != nil {
			return nil, err
		}
	}
	if len(d.items) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", "dictionary is empty")
	}
	var item pytypes.DictItem
	if last {
		item = d.items[len(d.items)-1]
		d.items = d.items[:len(d.items)-1]
	} else {
		item = d.items[0]
		d.items = d.items[1:]
	}
	return pytypes.Tuple{pytypes.String(item.Key), item.Value}, nil
}

// odPopMethod implements OrderedDict.pop(key[, default]).
func odPopMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "pop")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pop expected 1 or 2 arguments, got %d", len(rest))
	}
	if s, ok := rest[0].(pytypes.String); ok {
		if value, found := d.get(string(s)); found {
			d.delete(string(s))
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", rest[0])
}

// odSetdefaultMethod implements OrderedDict.setdefault(key, default=None).
func odSetdefaultMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "setdefault")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setdefault expected 1 or 2 arguments, got %d", len(rest))
	}
	key, ok := rest[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", rest[0].Type().Name)
	}
	if value, found := d.get(string(key)); found {
		return value, nil
	}
	value := pytypes.Object(pytypes.None)
	if len(rest) == 2 {
		value = rest[1]
	}
	d.set(string(key), value)
	return value, nil
}

// odClearMethod implements OrderedDict.clear().
func odClearMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := odSelf(self, args, "clear")
	if err != nil {
		return nil, err
	}
	d.items = nil
	return pytypes.None, nil
}

// odCopyMethod implements OrderedDict.copy().
func odCopyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := odSelf(self, args, "copy")
	if err != nil {
		return nil, err
	}
	out := &OrderedDict{}
	out.items = append(out.items, d.items...)
	return out, nil
}

// odUpdateMethod implements OrderedDict.update(other=(), **kwargs).
func odUpdateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "update")
	if err != nil {
		return nil, err
	}
	if len(rest) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "update expected at most 1 argument, got %d", len(rest))
	}
	if len(rest) == 1 {
		if err := d.updateFrom(rest[0]); err != nil {
			return nil, err
		}
	}
	for _, item := range kwargs.Items() {
		d.set(item.Key, item.Value)
	}
	return pytypes.None, nil
}

// odFromkeysMethod implements OrderedDict.fromkeys(iterable, value=None).
func odFromkeysMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fromkeys expected 1 or 2 arguments, got %d", len(args))
	}
	value := pytypes.Object(pytypes.None)
	if len(args) == 2 {
		value = args[1]
	}
	out := &OrderedDict{}
	it, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return out, nil
			}
			return nil, err
		}
		key, ok := item.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", item.Type().Name)
		}
		if _, found := out.get(string(key)); !found {
			out.set(string(key), value)
		}
	}
}

// odGetMethod implements OrderedDict.get(key, default=None).
func odGetMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := odSelf(self, args, "get")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get expected 1 or 2 arguments, got %d", len(rest))
	}
	if s, ok := rest[0].(pytypes.String); ok {
		if value, found := d.get(string(s)); found {
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return pytypes.None, nil
}

// odKeysMethod implements OrderedDict.keys().
func odKeysMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := odSelf(self, args, "keys")
	if err != nil {
		return nil, err
	}
	out := make(pytypes.Tuple, len(d.items))
	for i, item := range d.items {
		out[i] = pytypes.String(item.Key)
	}
	return pytypes.NewIterator(out), nil
}

// odValuesMethod implements OrderedDict.values().
func odValuesMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := odSelf(self, args, "values")
	if err != nil {
		return nil, err
	}
	out := make(pytypes.Tuple, len(d.items))
	for i, item := range d.items {
		out[i] = item.Value
	}
	return pytypes.NewIterator(out), nil
}

// odItemsMethod implements OrderedDict.items().
func odItemsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := odSelf(self, args, "items")
	if err != nil {
		return nil, err
	}
	out := make(pytypes.Tuple, len(d.items))
	for i, item := range d.items {
		out[i] = pytypes.Tuple{pytypes.String(item.Key), item.Value}
	}
	return pytypes.NewIterator(out), nil
}

// setupOrderedDict installs the OrderedDict constructor and methods.
func setupOrderedDict() {
	orderedDictType.New = orderedDictNew
	set := func(name string, fn func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error), doc string) {
		orderedDictType.Dict.Set(name, pytypes.MustNewMethod(name, fn, 0, doc))
	}
	set("move_to_end", odMoveToEndMethod, "Move an existing element to the end (or beginning if last is false).")
	set("popitem", odPopitemMethod, "Remove and return a (key, value) pair from the dictionary.")
	set("pop", odPopMethod, "D.pop(k[,d]) -> v, remove specified key and return the corresponding value.")
	set("setdefault", odSetdefaultMethod, "Insert key with a value of default if key is not in the dictionary.")
	set("clear", odClearMethod, "Remove all items from the OrderedDict.")
	set("copy", odCopyMethod, "Return a shallow copy of the OrderedDict.")
	set("update", odUpdateMethod, "D.update([E, ]**F) -> None.  Update D from dict/iterable E and F.")
	set("fromkeys", odFromkeysMethod, "Create a new OrderedDict with keys from iterable and values set to value.")
	set("get", odGetMethod, "D.get(k[,d]) -> D[k] if k in D, else d.  d defaults to None.")
	set("keys", odKeysMethod, "D.keys() -> a set-like object providing a view on D's keys")
	set("values", odValuesMethod, "D.values() -> an object providing a view on D's values")
	set("items", odItemsMethod, "D.items() -> a set-like object providing a view on D's items")
}

// Interface checks for OrderedDict.
var (
	_ pytypes.I__len__      = (*OrderedDict)(nil)
	_ pytypes.I__iter__     = (*OrderedDict)(nil)
	_ pytypes.I__getitem__  = (*OrderedDict)(nil)
	_ pytypes.I__setitem__  = (*OrderedDict)(nil)
	_ pytypes.I__delitem__  = (*OrderedDict)(nil)
	_ pytypes.I__contains__ = (*OrderedDict)(nil)
	_ pytypes.I__repr__     = (*OrderedDict)(nil)
	_ pytypes.I__eq__       = (*OrderedDict)(nil)
	_ pytypes.I__ne__       = (*OrderedDict)(nil)
)
