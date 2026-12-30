// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Named mapping methods of the PEP 667 FrameLocalsProxy. CPython 3.15's proxy
// implements the Mapping methods keys, values, items, get, setdefault, update,
// pop and copy. keys/values/items return plain lists (measured on 3.15.2 and
// 3.15.3), clear and popitem are intentionally absent, and local variable
// symbols cannot be popped.

package pytypes

// init installs the named methods on FrameLocalsProxyType.
func init() {
	FrameLocalsProxyType.Dict.Set("keys", MustNewMethod("keys", proxyKeysMethod, 0,
		"Return a list of the mapping's keys."))
	FrameLocalsProxyType.Dict.Set("values", MustNewMethod("values", proxyValuesMethod, 0,
		"Return a list of the mapping's values."))
	FrameLocalsProxyType.Dict.Set("items", MustNewMethod("items", proxyItemsMethod, 0,
		"Return a list of the mapping's (key, value) pairs."))
	FrameLocalsProxyType.Dict.Set("get", MustNewMethod("get", proxyGetMethod, 0,
		"Return the value for key if present, else default."))
	FrameLocalsProxyType.Dict.Set("setdefault", MustNewMethod("setdefault", proxySetdefaultMethod, 0,
		"Insert key with default if absent, then return its value."))
	FrameLocalsProxyType.Dict.Set("pop", MustNewMethod("pop", proxyPopMethod, 0,
		"Remove an extra key and return its value."))
	FrameLocalsProxyType.Dict.Set("update", MustNewMethod("update", proxyUpdateMethod, 0,
		"Update the mapping from a dict or another FrameLocalsProxy."))
	FrameLocalsProxyType.Dict.Set("copy", MustNewMethod("copy", proxyCopyMethod, 0,
		"Return a shallow dict copy of the mapping."))
}

// proxyNoArgsMethod rejects positional and keyword arguments for a no-argument
// FrameLocalsProxy method with CPython 3.15's wording.
func proxyNoArgsMethod(name string, args Tuple, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "FrameLocalsProxy.%s() takes no keyword arguments", name)
	}
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "FrameLocalsProxy.%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// proxyKeysMethod implements FrameLocalsProxy.keys().
func proxyKeysMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := proxyNoArgsMethod("keys", args, kwargs); err != nil {
		return nil, err
	}
	entries := self.(*FrameLocalsProxy).frame.localEntries()
	keys := make([]Object, len(entries))
	for i, entry := range entries {
		keys[i] = entry.key
	}
	return NewListFromItems(keys), nil
}

// proxyValuesMethod implements FrameLocalsProxy.values().
func proxyValuesMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := proxyNoArgsMethod("values", args, kwargs); err != nil {
		return nil, err
	}
	entries := self.(*FrameLocalsProxy).frame.localEntries()
	values := make([]Object, len(entries))
	for i, entry := range entries {
		values[i] = entry.value
	}
	return NewListFromItems(values), nil
}

// proxyItemsMethod implements FrameLocalsProxy.items().
func proxyItemsMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := proxyNoArgsMethod("items", args, kwargs); err != nil {
		return nil, err
	}
	entries := self.(*FrameLocalsProxy).frame.localEntries()
	items := make([]Object, len(entries))
	for i, entry := range entries {
		items[i] = Tuple{entry.key, entry.value}
	}
	return NewListFromItems(items), nil
}

// proxyGetMethod implements FrameLocalsProxy.get(key[, default]). It returns
// default when the key is missing (caught from M__getitem__'s KeyError), but
// lets a TypeError such as an unhashable key propagate.
func proxyGetMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "get() takes no keyword arguments")
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "get expected 1 or 2 arguments")
	}
	defaultValue := Object(None)
	if len(args) == 2 {
		defaultValue = args[1]
	}
	value, err := self.(*FrameLocalsProxy).M__getitem__(args[0])
	if err == nil {
		return value, nil
	}
	if exc, ok := err.(*Exception); ok && exc.Base == KeyError {
		return defaultValue, nil
	}
	return nil, err
}

// proxySetdefaultMethod implements FrameLocalsProxy.setdefault(key[,
// default]). An unbound local is bound to default through its fast/cell slot;
// a name that is not a local variable is stored as an extra key.
func proxySetdefaultMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "setdefault() takes no keyword arguments")
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "setdefault expected 1 or 2 arguments")
	}
	key := args[0]
	defaultValue := Object(None)
	if len(args) == 2 {
		defaultValue = args[1]
	}
	p := self.(*FrameLocalsProxy)
	if str, ok := key.(String); ok {
		kind, index, found := p.frame.localSymbol(string(str))
		if found {
			if value, bound := p.frame.localSlot(kind, index); bound {
				return value, nil
			}
			p.frame.setLocalValue(kind, index, defaultValue)
			return defaultValue, nil
		}
	}
	index, err := p.frame.findExtra(key)
	if err != nil {
		return nil, err
	}
	if index >= 0 {
		return p.frame.extraLocals[index].value, nil
	}
	if err := p.frame.setExtra(key, defaultValue); err != nil {
		return nil, err
	}
	return defaultValue, nil
}

// proxyPopMethod implements FrameLocalsProxy.pop(key[, default]). A key that
// names a local variable symbol raises ValueError, even when a default is
// supplied, because local variables cannot be unbound through the proxy.
func proxyPopMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "pop() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "pop expected at least 1 argument, got 0")
	}
	if len(args) > 2 {
		return nil, ExceptionNewf(TypeError, "pop expected at most 2 arguments, got %d", len(args))
	}
	key := args[0]
	p := self.(*FrameLocalsProxy)
	if str, ok := key.(String); ok {
		if _, _, found := p.frame.localSymbol(string(str)); found {
			return nil, ExceptionNewf(ValueError, "cannot remove local variables from FrameLocalsProxy")
		}
	}
	index, err := p.frame.findExtra(key)
	if err != nil {
		return nil, err
	}
	if index >= 0 {
		value := p.frame.extraLocals[index].value
		p.frame.deleteExtra(index)
		return value, nil
	}
	if len(args) == 2 {
		return args[1], nil
	}
	return nil, exceptionNew(KeyError, Tuple{key})
}

// proxyUpdateMethod implements FrameLocalsProxy.update(mapping). CPython
// 3.15 accepts only a dict or another FrameLocalsProxy and rejects keyword
// arguments.
func proxyUpdateMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "FrameLocalsProxy.update() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "update expected at most 1 argument, got %d", len(args))
	}
	if len(args) == 1 {
		if err := self.(*FrameLocalsProxy).updateFromProxy(args[0]); err != nil {
			return nil, err
		}
	}
	return None, nil
}

// proxyCopyMethod implements FrameLocalsProxy.copy(), returning a plain dict
// snapshot rather than another proxy.
func proxyCopyMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := proxyNoArgsMethod("copy", args, kwargs); err != nil {
		return nil, err
	}
	return self.(*FrameLocalsProxy).Snapshot(), nil
}
