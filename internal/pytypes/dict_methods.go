// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Dict methods and update helpers

package pytypes

func init() {
	StringDictType.Dict.Set("items", MustNewMethod("items", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "items", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap, _, rest, err := dictReceiverObj("items", self, args)
		if err != nil {
			return nil, err
		}
		args = rest
		items := sMap.ObjectItems()
		o := make(Tuple, 0, len(items))
		for _, item := range items {
			o = append(o, Tuple{item.Key, item.Value})
		}
		return NewIterator(o), nil
	}, 0, "items() -> list of D's (key, value) pairs, as 2-tuples"))

	StringDictType.Dict.Set("keys", MustNewMethod("keys", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "keys", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap, _, rest, err := dictReceiverObj("keys", self, args)
		if err != nil {
			return nil, err
		}
		args = rest
		// SMOKE-FIX: DictWriter's rowdict.keys() - fieldnames needed a
		// dict_keys view with __sub__; see dictKeysView.M__sub__.
		return &dictKeysView{sdict: sMap, useSdict: true}, nil
	}, 0, "Return a set-like object providing a view on the dict's keys."))

	StringDictType.Dict.Set("values", MustNewMethod("values", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "values", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap, _, rest, err := dictReceiverObj("items", self, args)
		if err != nil {
			return nil, err
		}
		args = rest
		items := sMap.ObjectItems()
		o := make(Tuple, 0, len(items))
		for _, item := range items {
			o = append(o, item.Value)
		}
		return NewIterator(o), nil
	}, 0, "values() -> list of D's values, as a list"))

	StringDictType.Dict.Set("get", MustNewMethod("get", func(self Object, args Tuple) (Object, error) {
		sMap, _, rest, err := dictReceiverObj("get", self, args)
		if err != nil {
			return nil, err
		}
		args = rest
		var length = len(args)
		switch {
		case length == 0:
			return nil, ExceptionNewf(TypeError, "%s expected at least 1 arguments, got %d", "items()", length)
		case length > 2:
			return nil, ExceptionNewf(TypeError, "%s expected at most 2 arguments, got %d", "items()", length)
		}
		if value, found, err := sMap.GetObject(args[0]); err != nil {
			return nil, err
		} else if found {
			return value, nil
		}
		switch length {
		case 2:
			return args[1], nil
		default:
			return None, nil
		}
	}, 0, "gets(key, default) -> If there is a val corresponding to key, return val, otherwise default"))

	// The dict surface added in phase 8. CPython 3.15's dir(dict) has 7
	// members gpython lacked: clear, copy, fromkeys, pop, popitem,
	// setdefault, plus the | and |= and reflected | operators below. get,
	// items, keys, update and values already existed.
	//
	// Like listReceiver, dictReceiver accepts both the bound call
	// ({'a': 1}.copy()) and the unbound call through the type
	// (dict.copy({'a': 1})).
	//
	// Deviation from CPython 3.15: gpython's StringDict keys are strings only
	// (the M__setitem__ limitation), so a key that is not a str cannot be
	// inserted by fromkeys or setdefault and raises TypeError, where CPython
	// accepts any hashable key. A keyword argument is rejected with the
	// shared Method wording "<name>() takes no keyword arguments" instead of
	// "dict.<name>() takes no keyword arguments".
	StringDictType.Dict.Set("clear", MustNewMethod("clear", dictClear, 0,
		"Remove all items from the dict."))

	StringDictType.Dict.Set("copy", MustNewMethod("copy", dictCopy, 0,
		"Return a shallow copy of the dict."))

	// dict.fromkeys is a classmethod in CPython 3.15. It is registered as a
	// Method that ignores its receiver, like int.from_bytes, so both
	// dict.fromkeys(...) and d.fromkeys(...) work; the difference is that
	// type(dict.fromkeys) is gpython's Method rather than
	// builtin_function_or_method (recorded deviation). CPython returns an
	// instance of the subclass when called on one; gpython has no builtin
	// subclasses, so the result is always a plain dict.
	StringDictType.Dict.Set("fromkeys", MustNewMethod("fromkeys", dictFromKeys, 0,
		"Create a new dictionary with keys from iterable and values set to value."))

	StringDictType.Dict.Set("pop", MustNewMethod("pop", dictPop, 0,
		"D.pop(k[,d]) -> v, remove specified key and return the corresponding value.\n\nIf the key is not found, return the default if given; otherwise,\nraise a KeyError."))

	// CPython 3.7 and later pop the most recently inserted pair (LIFO), which
	// is the last key of the insertion-ordered StringDict.
	StringDictType.Dict.Set("popitem", MustNewMethod("popitem", dictPopitem, 0,
		"Remove and return a (key, value) pair as a 2-tuple.\n\nPairs are returned in LIFO (last-in, first-out) order.\nRaises KeyError if the dict is empty."))

	StringDictType.Dict.Set("setdefault", MustNewMethod("setdefault", dictSetdefault, 0,
		"Insert key with a value of default if key is not in the dictionary.\n\nReturn the value for key if key is in the dictionary, else default."))

	// update takes a mapping, an iterable of key/value pairs, or keywords.
	//
	// Added in phase 1 because the frozen importlib bootstrap calls
	// dict.update from _wrap() while the module body executes, so
	// `import importlib` failed with "AttributeError: 'dict' has no
	// attribute 'update'". Phase 8 shares the positional-argument handling
	// with the |= operator through dictUpdateFrom.
	StringDictType.Dict.Set("update", MustNewMethod("update", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if len(args) > 1 {
			return nil, ExceptionNewf(TypeError, "update expected at most 1 argument, got %d", len(args))
		}
		sMap, _, rest, err := dictReceiverObj("update", self, args)
		if err != nil {
			return nil, err
		}
		args = rest
		if len(args) != 0 && len(args) != 1 {
			return nil, ExceptionNewf(TypeError, "update expected at most 1 argument, got %d", len(args))
		}
		if len(args) == 1 {
			if err := dictUpdateFrom(sMap, args[0]); err != nil {
				return nil, err
			}
		}
		for _, item := range kwargs.Items() {
			sMap.Set(item.Key, item.Value)
		}
		return None, nil
	}, 0, "D.update([E, ]**F) -> None.  Update D from dict/iterable E and F."))
}

// pairLength reports the length of a key/value pair for the dict.update error
// message. It is 2 for a pair and the tuple length otherwise, and 0 for a
// non-sequence.
func pairLength(item Object) int {
	if pair, ok := item.(Tuple); ok {
		return len(pair)
	}
	return 0
}

// dictReceiver resolves the receiver of a dict member and returns it with the
// remaining arguments. A member read from an instance receives the StringDict
// as self; a member read from the type, as in dict.copy({'a': 1}), arrives as
// a Method whose self is the module object and whose first positional
// argument is the dict, and reports CPython 3.15's "unbound method" TypeError
// when no argument is given.
func dictReceiver(name string, self Object, args Tuple) (StringDict, Tuple, error) {
	d, _, rest, err := dictReceiverObj(name, self, args)
	if err != nil {
		return StringDict{}, nil, err
	}
	return d, rest, nil
}

// dictStringKey converts a dict key argument to a Go string. A StringDict
// holds string keys only (see StringDict), so CPython's acceptance of any
// hashable key cannot be reproduced; a non-string key raises TypeError with
// this message instead. Recorded deviation from CPython 3.15.
func dictStringKey(key Object) (string, error) {
	s, ok := key.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "cannot convert dictionary key of type '%s' to a string key", key.Type().Name)
	}
	return string(s), nil
}

// dictUpdateFrom applies update()'s single positional argument to a: a dict
// or frozendict copies its items in order, and any other object is taken as an
// iterable of key/value pairs. It backs both dict.update and the |= operator
// so the two accept the same argument forms and report the same errors.
func dictUpdateFrom(a StringDict, arg Object) error {
	if other, ok := dictPayload(arg); ok {
		for _, item := range other.Items() {
			a.Set(item.Key, item.Value)
		}
		return nil
	}
	if frozen, ok := arg.(*FrozenDict); ok {
		for _, item := range frozen.Items() {
			a.Set(item.Key, item.Value)
		}
		return nil
	}
	// A mapping object (a mappingproxy, or a Python object with keys())
	// contributes its key/value pairs. CPython checks for keys() before
	// treating the argument as an iterable of pairs.
	if proxy, ok := arg.(*MappingProxy); ok {
		for _, item := range proxy.Mapping().ObjectItems() {
			if err := a.SetObject(item.Key, item.Value); err != nil {
				return err
			}
		}
		return nil
	}
	if keysFn, err := GetAttrString(arg, "keys"); err == nil {
		keysObj, err := Call(keysFn, Tuple{}, StringDict{})
		if err != nil {
			return err
		}
		iter, err := Iter(keysObj)
		if err != nil {
			return err
		}
		for {
			keyObj, err := Next(iter)
			if err != nil {
				if IsException(StopIteration, err) {
					break
				}
				return err
			}
			value, err := GetItem(arg, keyObj)
			if err != nil {
				return err
			}
			if err := a.SetObject(keyObj, value); err != nil {
				return err
			}
		}
		return nil
	}
	seq, err := SequenceList(arg)
	if err != nil {
		return err
	}
	for i, item := range seq.Items {
		pair, ok := item.(Tuple)
		if !ok || len(pair) != 2 {
			return ExceptionNewf(ValueError, "dictionary update sequence element #%d has length %d; 2 is required", i, pairLength(item))
		}
		if err := a.SetObject(pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

// dictClear implements dict.clear(): removes every item from the dict in
// place and returns None. The backing storage is reset so every StringDict
// value sharing it sees the empty dict, as Python code expects of one dict
// object.
func dictClear(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("clear", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.clear", rest); err != nil {
		return nil, err
	}
	if d.data != nil {
		*d.data = stringDictData{values: make(map[string]Object)}
	}
	return None, nil
}

// dictCopy implements dict.copy(): a shallow copy in a new dict that keeps
// the insertion order and shares the values, so setting or deleting a key on
// one dict does not change the other.
func dictCopy(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("copy", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.copy", rest); err != nil {
		return nil, err
	}
	return d.Copy(), nil
}

// dictFromKeys implements dict.fromkeys(iterable, value=None): a new dict
// with every item of the iterable as a key set to value. It ignores its
// receiver so it works both as the classmethod call dict.fromkeys(...) and as
// d.fromkeys(...). The keys keep the iterable's order, and a repeated key
// keeps its first position.
//
// Deviation from CPython 3.15: keys must be strings because StringDict is
// string-keyed, and the result is always a plain dict because gpython has no
// builtin subclasses.
func dictFromKeys(self Object, args Tuple) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "fromkeys expected at least 1 argument, got %d", len(args))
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
		if err == StopIteration {
			break
		}
		if err != nil {
			return nil, err
		}
		found, err := out.ContainsObject(item)
		if err != nil {
			return nil, err
		}
		if !found {
			if err := out.SetObject(item, value); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// dictPop implements dict.pop(key[, default]): removes key and returns its
// value, returns default when the key is absent and a default was given, and
// otherwise raises KeyError with the key as its argument (str() reprs the key
// as CPython does). A non-string key can never be in a StringDict and is
// treated as absent. The argument-count TypeErrors match CPython 3.15.
func dictPop(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("pop", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 {
		return nil, ExceptionNewf(TypeError, "pop expected at least 1 argument, got 0")
	}
	if len(rest) > 2 {
		return nil, ExceptionNewf(TypeError, "pop expected at most 2 arguments, got %d", len(rest))
	}
	if value, found, err := d.GetObject(rest[0]); err != nil {
		return nil, err
	} else if found {
		if _, err := d.DeleteObject(rest[0]); err != nil {
			return nil, err
		}
		return value, nil
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return nil, ExceptionNewf(KeyError, "%v", rest[0])
}

// dictPopitem implements dict.popitem(): removes and returns the most
// recently inserted (key, value) pair as a 2-tuple, which is the LIFO order
// CPython 3.7 and later guarantee. An empty dict raises KeyError
// "popitem(): dictionary is empty".
func dictPopitem(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("popitem", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.popitem", rest); err != nil {
		return nil, err
	}
	items := d.ObjectItems()
	if len(items) == 0 {
		return nil, ExceptionNewf(KeyError, "%v", "popitem(): dictionary is empty")
	}
	last := items[len(items)-1]
	if _, err := d.DeleteObject(last.Key); err != nil {
		return nil, err
	}
	return Tuple{last.Key, last.Value}, nil
}

// dictSetdefault implements dict.setdefault(key[, default]): returns the value
// for key when present, otherwise inserts key with default (None when not
// given) and returns default.
//
// Deviation from CPython 3.15: a non-string key raises TypeError because
// StringDict is string-keyed, where CPython accepts any hashable key.
func dictSetdefault(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("setdefault", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 {
		return nil, ExceptionNewf(TypeError, "setdefault expected at least 1 argument, got 0")
	}
	if len(rest) > 2 {
		return nil, ExceptionNewf(TypeError, "setdefault expected at most 2 arguments, got %d", len(rest))
	}
	if value, found, err := d.GetObject(rest[0]); err != nil {
		return nil, err
	} else if found {
		return value, nil
	}
	value := Object(None)
	if len(rest) == 2 {
		value = rest[1]
	}
	if err := d.SetObject(rest[0], value); err != nil {
		return nil, err
	}
	return value, nil
}
