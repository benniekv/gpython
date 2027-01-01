// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Default dunder methods on object, type, str and int.
//
// The carried Lib/enum.py inspects object.__str__, object.__repr__,
// object.__format__, object.__reduce_ex__, str.__str__, str.__format__ and
// int.__format__ while building ReprEnum, IntEnum and StrEnum. gpython's Go
// value types implement these protocols through interfaces, so the class
// dictionaries lacked the method entries Python code can retrieve.

package pytypes

import "fmt"

// dunderReceiver resolves the receiver of a Go method stored in a type
// dictionary for both the bound call (self is the receiver) and the unbound
// call through the type (args[0] is the receiver). A raw *Module nil pointer
// from Method.M__call__ counts as absent.
func dunderReceiver(name string, self Object, args Tuple) (Object, Tuple, error) {
	if mod, ok := self.(*Module); !ok || mod != nil {
		if self != nil {
			return self, args, nil
		}
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' needs an argument", name)
	}
	return args[0], args[1:], nil
}

// dunderNoArgs checks that rest is empty.
func dunderNoArgs(name string, rest Tuple) error {
	if len(rest) != 0 {
		return ExceptionNewf(TypeError, "%s() takes no arguments (%d given)", name, len(rest))
	}
	return nil
}

// objectDunderRepr implements object.__repr__(self).
func objectDunderRepr(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("object.__repr__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return String(fmt.Sprintf("<class '%s'>", t.DisplayName())), nil
	}
	return String(fmt.Sprintf("<%s object at %p>", recv.Type().DisplayName(), recv)), nil
}

// objectDunderStr implements object.__str__(self).
func objectDunderStr(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__str__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("object.__str__", rest); err != nil {
		return nil, err
	}
	return Repr(recv)
}

// objectDunderFormat implements object.__format__(self, format_spec).
func objectDunderFormat(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__format__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "object.__format__() takes exactly one argument (%d given)", len(rest))
	}
	spec, ok := rest[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__format__() argument must be str, not %s", rest[0].Type().Name)
	}
	if string(spec) == "" {
		res, err := Str(recv)
		if err != nil {
			return nil, err
		}
		if _, ok := res.(String); !ok {
			return nil, ExceptionNewf(TypeError, "%s.__str__() must return a str, not %s", recv.Type().Name, res.Type().Name)
		}
		return res, nil
	}
	return nil, ExceptionNewf(TypeError, "unsupported format string passed to %s.__format__", recv.Type().Name)
}

// objectDunderInit implements object.__init__(self, *args, **kwargs). gpython
// keeps its historic lenient behaviour of accepting and ignoring arguments
// for a class without its own __init__, which Lib/enum.py's _proto_member
// relies on when it calls member.__init__(*args).
func objectDunderInit(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if _, _, err := dunderReceiver("__init__", self, args); err != nil {
		return nil, err
	}
	return None, nil
}

// objectDunderReduceEx implements object.__reduce_ex__(self, protocol). The
// result is the minimal (class, ()) pair; full pickling belongs to phase 66.
// FIXME phase 66: object.__reduce_ex__ does not implement pickle's copyreg
// reduction protocol.
func objectDunderReduceEx(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__reduce_ex__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "object.__reduce_ex__() takes exactly one argument (%d given)", len(rest))
	}
	return Tuple{recv.Type(), Tuple{}}, nil
}

// typeDunderRepr implements type.__repr__(cls) as <class 'module.Name'>.
func typeDunderRepr(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("type.__repr__", rest); err != nil {
		return nil, err
	}
	t, ok := recv.(*Type)
	if !ok {
		return objectDunderRepr(recv, nil)
	}
	return String(fmt.Sprintf("<class '%s'>", t.DisplayName())), nil
}

// dunderReprValue implements __repr__ through the value type's own Repr
// implementation (String, Int, Float and the other Go value types).
func dunderReprValue(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("__repr__", rest); err != nil {
		return nil, err
	}
	return Repr(recv)
}

// stringDunderStr implements str.__str__(self).
func stringDunderStr(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__str__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("str.__str__", rest); err != nil {
		return nil, err
	}
	return recv, nil
}

// dunderFormatValue implements a builtin type's __format__ through
// FormatStrValue for String, Bool, Int, BigInt and Float receivers.
func dunderFormatValue(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__format__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "builtins.__format__() takes exactly one argument (%d given)", len(rest))
	}
	spec, ok := rest[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__format__() argument must be str, not %s", rest[0].Type().Name)
	}
	out, err := FormatStrValue(recv, string(spec))
	if err != nil {
		return nil, err
	}
	return String(out), nil
}

// objectDunderHash implements object.__hash__(self). Go-backed value types
// that hash by content (int, str, tuple, frozenset, bytes) override it in
// their own type dictionary; for every other object this returns the identity
// hash, matching CPython's object.__hash__.
func objectDunderHash(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__hash__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("__hash__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.ObjectType != nil && t.ObjectType != TypeType && !t.IsClass() {
		return pointerHash(recv)
	}
	h, err := hashObject(recv)
	if err != nil {
		return nil, err
	}
	return Int(h), nil
}

// objectDunderSetAttr implements object.__setattr__(self, name, value) for
// code such as Lib/typing.py's _BaseGenericAlias.__setattr__ calling
// super().__setattr__(attr, val). It writes through descriptors and the
// instance dictionary without re-entering __setattr__ dispatch.
func objectDunderSetAttr(self Object, args Tuple, kwargs StringDict) (Object, error) {
	recv, rest, err := dunderReceiver("__setattr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 2 {
		return nil, ExceptionNewf(TypeError, "expected 2 arguments, got %d", len(rest))
	}
	keyObj, ok := rest[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "attribute name must be string, not '%s'", rest[0].Type().Name)
	}
	key := string(keyObj)
	value := rest[1]
	setter := recv.Type().NativeGetAttrOrNil(key)
	if setter != nil {
		if I, ok := setter.(I__set__); ok {
			return I.M__set__(recv, value)
		}
		if out, isDescriptor, err := pythonDescriptor(setter, "__set__", Tuple{recv, value}); isDescriptor {
			return out, err
		}
	}
	if I, ok := recv.(IGetDict); ok {
		if err := immutableTypeAttrError(recv, key); err != nil {
			return nil, err
		}
		dict := I.GetDict()
		if dict.data == nil {
			return nil, ExceptionNewf(SystemError, "nil Dict in %s", recv.Type().Name)
		}
		dict.Set(key, value)
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", recv.Type().Name, key)
}

// objectDunderDelAttr implements object.__delattr__(self, name).
func objectDunderDelAttr(self Object, args Tuple, kwargs StringDict) (Object, error) {
	recv, rest, err := dunderReceiver("__delattr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	keyObj, ok := rest[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "attribute name must be string, not '%s'", rest[0].Type().Name)
	}
	key := string(keyObj)
	deleter := recv.Type().NativeGetAttrOrNil(key)
	if deleter != nil {
		if I, ok := deleter.(I__delete__); ok {
			_, err := I.M__delete__(recv)
			return None, err
		}
		if _, isDescriptor, err := pythonDescriptor(deleter, "__delete__", Tuple{recv}); isDescriptor {
			return None, err
		}
	}
	if I, ok := recv.(IGetDict); ok {
		if err := immutableTypeAttrError(recv, key); err != nil {
			return nil, err
		}
		dict := I.GetDict()
		if !dict.Delete(key) {
			return nil, ExceptionNewf(AttributeError, "%s", key)
		}
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", recv.Type().Name, key)
}

// init installs the default dunder entries on object, type, str and int.
func init() {
	ObjectType.Dict.Set("__hash__", MustNewMethod("__hash__", objectDunderHash, 0,
		"Return hash(self)."))
	ObjectType.Dict.Set("__setattr__", MustNewMethod("__setattr__", objectDunderSetAttr, 0,
		"Implement setattr(self, name, value)."))
	ObjectType.Dict.Set("__delattr__", MustNewMethod("__delattr__", objectDunderDelAttr, 0,
		"Implement delattr(self, name)."))
	ObjectType.Dict.Set("__init__", MustNewMethod("__init__", objectDunderInit, 0,
		"Initialize self.  See help(type(self)) for accurate signature."))
	// The mutable builtin containers are unhashable in CPython and report
	// __hash__ = None, which dataclasses reads as the mutable-default marker.
	for _, t := range []*Type{ListType, StringDictType, DictType, SetType, ByteArrayType} {
		t.Dict.Set("__hash__", None)
	}
	ObjectType.Dict.Set("__repr__", MustNewMethod("__repr__", objectDunderRepr, 0,
		"Return repr(self)."))
	ObjectType.Dict.Set("__str__", MustNewMethod("__str__", objectDunderStr, 0,
		"Return str(self)."))
	ObjectType.Dict.Set("__format__", MustNewMethod("__format__", objectDunderFormat, 0,
		"Default object formatter."))
	ObjectType.Dict.Set("__reduce_ex__", MustNewMethod("__reduce_ex__", objectDunderReduceEx, 0,
		"Helper for pickle."))
	TypeType.Dict.Set("__repr__", MustNewMethod("__repr__", typeDunderRepr, 0,
		"Return repr(self)."))
	TypeType.Dict.Set("__str__", MustNewMethod("__str__", typeDunderStr, 0,
		"Return str(self)."))
	StringType.Dict.Set("__str__", MustNewMethod("__str__", stringDunderStr, 0,
		"Return str(self)."))
	StringType.Dict.Set("__repr__", MustNewMethod("__repr__", dunderReprValue, 0,
		"Return repr(self)."))
	StringType.Dict.Set("__format__", MustNewMethod("__format__", dunderFormatValue, 0,
		"Return a formatted version of the string."))
	IntType.Dict.Set("__str__", MustNewMethod("__str__", objectDunderStr, 0,
		"Return str(self)."))
	IntType.Dict.Set("__repr__", MustNewMethod("__repr__", dunderReprValue, 0,
		"Return repr(self)."))
	IntType.Dict.Set("__format__", MustNewMethod("__format__", dunderFormatValue, 0,
		"Return a formatted version of the integer."))
}
