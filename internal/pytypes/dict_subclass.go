// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Python dict subclasses and the dict protocol members used by them.
//
// A heap class instance in gpython is a *Type whose ObjectType is the class.
// A heap subclass of dict carries its mapping in Type.DictVal. The methods
// registered here expose dict.__new__, dict.__init__ and the dict dunder
// protocol on StringDictType so classes such as Lib/collections/__init__.py's
// Counter and OrderedDict can derive from dict and inherit its behaviour.
//
// Keys remain string-only because gpython's StringDict holds string keys
// (Gap 2, unsupported for dict subclasses too); recorded as FIXME phase 55.

package pytypes

// dictNewMethodObj is the shared dict.__new__ Method object. callTypeNew
// compares by identity so a subclass construction dispatches to dictNewImpl.
var dictNewMethodObj *Method

// dictPayload returns the StringDict payload of a dict or of a heap dict
// subclass instance.
func dictPayload(o Object) (StringDict, bool) {
	switch v := o.(type) {
	case StringDict:
		return v, true
	case *Type:
		if v.ObjectType != nil && v.ObjectType != TypeType && !v.DictVal.IsZero() {
			return v.DictVal, true
		}
	}
	return StringDict{}, false
}

// dictReceiverObj resolves the mapping receiver and remaining arguments of a
// dict protocol member for both the bound call (self is the dict or subclass
// instance) and the unbound call through the type (the receiver is args[0]).
func dictReceiverObj(name string, self Object, args Tuple) (StringDict, Object, Tuple, error) {
	if d, ok := dictPayload(self); ok {
		return d, self, args, nil
	}
	if len(args) == 0 {
		return StringDict{}, nil, nil, ExceptionNewf(TypeError, "unbound method dict.%s() needs an argument", name)
	}
	if d, ok := dictPayload(args[0]); ok {
		return d, args[0], args[1:], nil
	}
	return StringDict{}, nil, nil, ExceptionNewf(TypeError,
		"descriptor '%s' for 'dict' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// dictNewImpl implements dict.__new__(cls, *args, **kwargs) for a heap dict
// subclass: it allocates the instance and gives it an empty mapping. The
// arguments are handled by __init__, as CPython's dict.__new__ does.
func dictNewImpl(cls *Type, args Tuple, kwargs StringDict) (Object, error) {
	if !cls.IsSubtype(StringDictType) {
		return nil, ExceptionNewf(TypeError, "dict.__new__(%s): %s is not a subtype of dict", cls.Name, cls.Name)
	}
	inst := cls.Alloc()
	inst.DictVal = NewStringDict()
	return inst, nil
}

// dictNewMethod implements dict.__new__(cls, *args, **kwargs).
func dictNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "dict.__new__(): not enough arguments")
	}
	cls, ok := args[0].(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "dict.__new__(X): X is not a type object (%s)", args[0].Type().Name)
	}
	return dictNewImpl(cls, args[1:], kwargs)
}

// dictDunderInit implements dict.__init__(self, *args, **kwargs).
func dictDunderInit(self Object, args Tuple, kwargs StringDict) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__init__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) > 1 {
		return nil, ExceptionNewf(TypeError, "dict expected at most 1 argument, got %d", len(rest))
	}
	if len(rest) == 1 {
		if err := dictUpdateFrom(payload, rest[0]); err != nil {
			return nil, err
		}
	}
	for _, item := range kwargs.Items() {
		if err := payload.SetObject(String(item.Key), item.Value); err != nil {
			return nil, err
		}
	}
	return None, nil
}

// dictDunderGetitem implements dict.__getitem__(self, key), including the
// __missing__ hook for subclasses.
func dictDunderGetitem(self Object, args Tuple) (Object, error) {
	payload, recv, rest, err := dictReceiverObj("__getitem__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	if value, found, getErr := payload.GetObject(rest[0]); getErr != nil {
		return nil, getErr
	} else if found {
		return value, nil
	}
	if t, ok := recv.(*Type); ok && t.ObjectType != nil && t.ObjectType != TypeType {
		if missing, err := GetAttrString(recv, "__missing__"); err == nil {
			return Call(missing, Tuple{rest[0]}, StringDict{})
		} else if !IsException(AttributeError, err) {
			return nil, err
		}
	}
	return nil, ExceptionNewf(KeyError, "%v", rest[0])
}

// dictDunderSetitem implements dict.__setitem__(self, key, value).
func dictDunderSetitem(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__setitem__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 2 {
		return nil, ExceptionNewf(TypeError, "expected 2 arguments, got %d", len(rest))
	}
	if err := payload.SetObject(rest[0], rest[1]); err != nil {
		return nil, err
	}
	return None, nil
}

// dictDunderDelitem implements dict.__delitem__(self, key).
func dictDunderDelitem(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__delitem__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	if found, err := payload.DeleteObject(rest[0]); err != nil {
		return nil, err
	} else if found {
		return None, nil
	}
	return nil, ExceptionNewf(KeyError, "%v", rest[0])
}

// dictDunderLen implements dict.__len__(self).
func dictDunderLen(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__len__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	return Int(payload.Len()), nil
}

// dictDunderIter implements dict.__iter__(self), yielding the keys.
func dictDunderIter(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__iter__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	items := payload.ObjectItems()
	out := make(Tuple, len(items))
	for i, entry := range items {
		out[i] = entry.Key
	}
	return NewIterator(out), nil
}

// dictDunderContains implements dict.__contains__(self, key).
func dictDunderContains(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__contains__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	found, err := payload.ContainsObject(rest[0])
	if err != nil {
		return nil, err
	}
	return NewBool(found), nil
}

// dictDunderEq implements dict.__eq__(self, other) for a dict or a dict
// subclass.
func dictDunderEq(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__eq__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	other, ok := dictPayload(rest[0])
	if !ok {
		return NotImplemented, nil
	}
	return payload.M__eq__(other)
}

// dictDunderNe implements dict.__ne__(self, other).
func dictDunderNe(self Object, args Tuple) (Object, error) {
	res, err := dictDunderEq(self, args)
	if err != nil || res == NotImplemented {
		return res, err
	}
	return NewBool(res != True), nil
}

// dictDunderRepr implements dict.__repr__(self).
func dictDunderRepr(self Object, args Tuple) (Object, error) {
	payload, _, rest, err := dictReceiverObj("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	return payload.M__repr__()
}

// initDictSubclass registers the dict protocol members and marks dict as an
// acceptable base type.
func initDictSubclass() {
	StringDictType.Flags |= TPFLAGS_BASETYPE
	dictNewMethodObj = MustNewMethod("__new__", dictNewMethod, 0,
		"Create and return a new object.  See help(type) for accurate signature.")
	StringDictType.Dict.Set("__new__", dictNewMethodObj)
	StringDictType.Dict.Set("__init__", MustNewMethod("__init__", dictDunderInit, 0,
		"Initialize self.  See help(type(self)) for accurate signature."))
	StringDictType.Dict.Set("__getitem__", MustNewMethod("__getitem__", dictDunderGetitem, 0, "Return self[key]."))
	StringDictType.Dict.Set("__setitem__", MustNewMethod("__setitem__", dictDunderSetitem, 0, "Set self[key] to value."))
	StringDictType.Dict.Set("__delitem__", MustNewMethod("__delitem__", dictDunderDelitem, 0, "Delete self[key]."))
	StringDictType.Dict.Set("__len__", MustNewMethod("__len__", dictDunderLen, 0, "Return len(self)."))
	StringDictType.Dict.Set("__iter__", MustNewMethod("__iter__", dictDunderIter, 0, "Implement iter(self)."))
	StringDictType.Dict.Set("__contains__", MustNewMethod("__contains__", dictDunderContains, 0, "Return key in self."))
	StringDictType.Dict.Set("__eq__", MustNewMethod("__eq__", dictDunderEq, 0, "Return self==value."))
	StringDictType.Dict.Set("__ne__", MustNewMethod("__ne__", dictDunderNe, 0, "Return self!=value."))
	StringDictType.Dict.Set("__repr__", MustNewMethod("__repr__", dictDunderRepr, 0, "Return repr(self)."))
}

// init hook: the dict subclass wiring is installed once pytypes' types are
// ready. dict_subclass.go is compiled into pytypes alongside dict.go.
func init() {
	initDictSubclass()
}
