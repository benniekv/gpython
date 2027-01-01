// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The defaultdict type and its methods.

package collections

import "github.com/go-python/gpython/internal/pytypes"

// defaultdictDoc is CPython 3.15's defaultdict.__doc__ first line.
const defaultdictDoc = `defaultdict(default_factory=None, /, [...]) --> dict with default factory`

// DefaultDict is a dict with a default factory for missing keys. The mapping
// is a StringDict because gpython's dict keys are strings (Gap 2).
type DefaultDict struct {
	dict    pytypes.StringDict
	factory pytypes.Object // nil or None means no default factory
}

// Type returns collections.defaultdict.
func (d *DefaultDict) Type() *pytypes.Type { return defaultdictType }

// defaultdictNew implements defaultdict(default_factory=None, *args, **kwargs).
func defaultdictNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d := &DefaultDict{dict: pytypes.NewStringDict(), factory: pytypes.None}
	rest := args
	if len(rest) > 0 {
		d.factory = rest[0]
		rest = rest[1:]
	}
	if d.factory != pytypes.None {
		if _, ok := d.factory.(pytypes.I__call__); !ok {
			if _, ok, _ := pytypes.TypeCall0(d.factory, "__call__"); !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "first argument must be callable or None")
			}
		}
	}
	if len(rest) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "defaultdict expected at most 2 arguments, got %d", len(args))
	}
	if len(rest) == 1 {
		if err := updateFromMapping(d, rest[0]); err != nil {
			return nil, err
		}
	}
	for _, item := range kwargs.Items() {
		d.dict.Set(item.Key, item.Value)
	}
	return d, nil
}

// updateFromMapping fills d from a mapping or iterable of pairs.
func updateFromMapping(d *DefaultDict, src pytypes.Object) error {
	if other, ok := src.(pytypes.StringDict); ok {
		for _, item := range other.Items() {
			d.dict.Set(item.Key, item.Value)
		}
		return nil
	}
	if other, ok := src.(*DefaultDict); ok {
		for _, item := range other.dict.Items() {
			d.dict.Set(item.Key, item.Value)
		}
		return nil
	}
	if other, ok := src.(*OrderedDict); ok {
		for _, item := range other.items {
			d.dict.Set(item.Key, item.Value)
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
		d.dict.Set(string(key), pair[1])
	}
}

// ddSelf resolves the receiver of a defaultdict method.
func ddSelf(self pytypes.Object, args pytypes.Tuple, name string) (*DefaultDict, pytypes.Tuple, error) {
	if d, ok := self.(*DefaultDict); ok {
		return d, args, nil
	}
	if len(args) == 0 {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "unbound method defaultdict.%s() needs an argument", name)
	}
	if d, ok := args[0].(*DefaultDict); ok {
		return d, args[1:], nil
	}
	return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"descriptor '%s' for 'defaultdict' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// M__getitem__ returns the value for key, calling the factory for a missing
// key and storing the result.
func (d *DefaultDict) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	s, ok := key.(pytypes.String)
	if ok {
		if value, found := d.dict.Get(string(s)); found {
			return value, nil
		}
		if d.factory == pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", key)
		}
		value, err := pytypes.Call(d.factory, pytypes.Tuple{}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
		d.dict.Set(string(s), value)
		return value, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", key.Type().Name)
}

// M__setitem__ sets key to value.
func (d *DefaultDict) M__setitem__(key, value pytypes.Object) (pytypes.Object, error) {
	s, ok := key.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "FIXME can only have string keys!: %v", key)
	}
	d.dict.Set(string(s), value)
	return pytypes.None, nil
}

// M__delitem__ deletes key.
func (d *DefaultDict) M__delitem__(key pytypes.Object) (pytypes.Object, error) {
	if s, ok := key.(pytypes.String); ok && d.dict.Delete(string(s)) {
		return pytypes.None, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", key)
}

// M__len__ returns the number of entries.
func (d *DefaultDict) M__len__() (pytypes.Object, error) { return pytypes.Int(d.dict.Len()), nil }

// M__iter__ yields the keys.
func (d *DefaultDict) M__iter__() (pytypes.Object, error) {
	keys := d.dict.Keys()
	out := make(pytypes.Tuple, len(keys))
	for i, k := range keys {
		out[i] = pytypes.String(k)
	}
	return pytypes.NewIterator(out), nil
}

// M__contains__ reports whether key is present.
func (d *DefaultDict) M__contains__(key pytypes.Object) (pytypes.Object, error) {
	if s, ok := key.(pytypes.String); ok {
		_, found := d.dict.Get(string(s))
		return pytypes.NewBool(found), nil
	}
	return pytypes.False, nil
}

// M__repr__ returns defaultdict(factory, {items}).
func (d *DefaultDict) M__repr__() (pytypes.Object, error) {
	f, err := pytypes.ReprAsString(d.factory)
	if err != nil {
		return nil, err
	}
	m, err := d.dict.M__repr__()
	if err != nil {
		return nil, err
	}
	return pytypes.String("defaultdict(" + f + ", " + string(m.(pytypes.String)) + ")"), nil
}

// M__eq__ compares defaultdicts and dicts by contents.
func (d *DefaultDict) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	var payload pytypes.StringDict
	switch v := other.(type) {
	case pytypes.StringDict:
		payload = v
	case *DefaultDict:
		payload = v.dict
	default:
		return pytypes.NotImplemented, nil
	}
	return d.dict.M__eq__(payload)
}

// M__ne__ is the negation of M__eq__.
func (d *DefaultDict) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	res, err := d.M__eq__(other)
	if err != nil || res == pytypes.NotImplemented {
		return res, err
	}
	return pytypes.NewBool(res != pytypes.True), nil
}

// ddGet implements defaultdict.get(key, default=None).
func ddGetMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := ddSelf(self, args, "get")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get expected 1 or 2 arguments, got %d", len(rest))
	}
	if s, ok := rest[0].(pytypes.String); ok {
		if value, found := d.dict.Get(string(s)); found {
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return pytypes.None, nil
}

// ddKeysMethod implements defaultdict.keys().
func ddKeysMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "keys")
	if err != nil {
		return nil, err
	}
	keys := d.dict.Keys()
	out := make(pytypes.Tuple, len(keys))
	for i, k := range keys {
		out[i] = pytypes.String(k)
	}
	return pytypes.NewIterator(out), nil
}

// ddValuesMethod implements defaultdict.values().
func ddValuesMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "values")
	if err != nil {
		return nil, err
	}
	items := d.dict.Items()
	out := make(pytypes.Tuple, len(items))
	for i, item := range items {
		out[i] = item.Value
	}
	return pytypes.NewIterator(out), nil
}

// ddItemsMethod implements defaultdict.items().
// SMOKE-FIX: csv.Sniffer()._guess_delimiter failed with ValueError "need more
// than 1 value(s) to unpack" on `for char, counts in
// char_frequency.items()` because defaultdict.items returned the keys only
// (d.dict.M__iter__()) instead of (key, value) pairs.
func ddItemsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "items")
	if err != nil {
		return nil, err
	}
	items := d.dict.Items()
	out := make(pytypes.Tuple, len(items))
	for i, item := range items {
		out[i] = pytypes.Tuple{pytypes.String(item.Key), item.Value}
	}
	return pytypes.NewIterator(out), nil
}

// ddClearMethod implements defaultdict.clear().
func ddClearMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "clear")
	if err != nil {
		return nil, err
	}
	d.dict = pytypes.NewStringDict()
	return pytypes.None, nil
}

// ddCopyMethod implements defaultdict.copy().
func ddCopyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "copy")
	if err != nil {
		return nil, err
	}
	return &DefaultDict{dict: d.dict.Copy(), factory: d.factory}, nil
}

// ddPopMethod implements defaultdict.pop(key[, default]).
func ddPopMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := ddSelf(self, args, "pop")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pop expected 1 or 2 arguments, got %d", len(rest))
	}
	if s, ok := rest[0].(pytypes.String); ok {
		if value, found := d.dict.Get(string(s)); found {
			d.dict.Delete(string(s))
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", rest[0])
}

// ddPopitemMethod implements defaultdict.popitem().
func ddPopitemMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, _, err := ddSelf(self, args, "popitem")
	if err != nil {
		return nil, err
	}
	items := d.dict.Items()
	if len(items) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%v", "popitem(): dictionary is empty")
	}
	last := items[len(items)-1]
	d.dict.Delete(last.Key)
	return pytypes.Tuple{pytypes.String(last.Key), last.Value}, nil
}

// ddSetdefaultMethod implements defaultdict.setdefault(key, default=None).
func ddSetdefaultMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := ddSelf(self, args, "setdefault")
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setdefault expected 1 or 2 arguments, got %d", len(rest))
	}
	s, ok := rest[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", rest[0].Type().Name)
	}
	if value, found := d.dict.Get(string(s)); found {
		return value, nil
	}
	value := pytypes.Object(pytypes.None)
	if len(rest) == 2 {
		value = rest[1]
	}
	d.dict.Set(string(s), value)
	return value, nil
}

// ddUpdateMethod implements defaultdict.update(other=(), **kwargs).
func ddUpdateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := ddSelf(self, args, "update")
	if err != nil {
		return nil, err
	}
	if len(rest) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "update expected at most 1 argument, got %d", len(rest))
	}
	if len(rest) == 1 {
		if err := updateFromMapping(d, rest[0]); err != nil {
			return nil, err
		}
	}
	for _, item := range kwargs.Items() {
		d.dict.Set(item.Key, item.Value)
	}
	return pytypes.None, nil
}

// ddFromkeysMethod implements defaultdict.fromkeys(iterable, value=None).
func ddFromkeysMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fromkeys expected 1 or 2 arguments, got %d", len(args))
	}
	value := pytypes.Object(pytypes.None)
	if len(args) == 2 {
		value = args[1]
	}
	factory := pytypes.Object(pytypes.None)
	if d, ok := self.(*DefaultDict); ok {
		factory = d.factory
	} else if t, ok := self.(*pytypes.Type); ok && t == defaultdictType {
		factory = pytypes.None
	}
	out := &DefaultDict{dict: pytypes.NewStringDict(), factory: factory}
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
		s, ok := item.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", item.Type().Name)
		}
		if _, found := out.dict.Get(string(s)); !found {
			out.dict.Set(string(s), value)
		}
	}
}

// setupDefaultDict installs the defaultdict constructor, methods and
// properties.
func setupDefaultDict() {
	defaultdictType.New = defaultdictNew
	set := func(name string, fn func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error), doc string) {
		defaultdictType.Dict.Set(name, pytypes.MustNewMethod(name, fn, 0, doc))
	}
	set("get", ddGetMethod, "D.get(k[,d]) -> D[k] if k in D, else d.  d defaults to None.")
	set("keys", ddKeysMethod, "D.keys() -> a set-like object providing a view on D's keys")
	set("values", ddValuesMethod, "D.values() -> an object providing a view on D's values")
	set("items", ddItemsMethod, "D.items() -> a set-like object providing a view on D's items")
	set("clear", ddClearMethod, "Remove all items from the dict.")
	set("copy", ddCopyMethod, "Return a shallow copy of the dict.")
	set("pop", ddPopMethod, "D.pop(k[,d]) -> v, remove specified key and return the corresponding value.")
	set("popitem", ddPopitemMethod, "Remove and return a (key, value) pair as a 2-tuple.")
	set("setdefault", ddSetdefaultMethod, "Insert key with a value of default if key is not in the dictionary.")
	set("update", ddUpdateMethod, "D.update([E, ]**F) -> None.  Update D from dict/iterable E and F.")
	set("fromkeys", ddFromkeysMethod, "Create a new dictionary with keys from iterable and values set to value.")
	defaultdictType.Dict.Set("default_factory", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*DefaultDict).factory, nil },
		Fset: func(self pytypes.Object, value pytypes.Object) error {
			self.(*DefaultDict).factory = value
			return nil
		},
	})
}

// Interface checks for DefaultDict.
var (
	_ pytypes.I__len__      = (*DefaultDict)(nil)
	_ pytypes.I__iter__     = (*DefaultDict)(nil)
	_ pytypes.I__getitem__  = (*DefaultDict)(nil)
	_ pytypes.I__setitem__  = (*DefaultDict)(nil)
	_ pytypes.I__delitem__  = (*DefaultDict)(nil)
	_ pytypes.I__contains__ = (*DefaultDict)(nil)
	_ pytypes.I__repr__     = (*DefaultDict)(nil)
	_ pytypes.I__eq__       = (*DefaultDict)(nil)
	_ pytypes.I__ne__       = (*DefaultDict)(nil)
)
