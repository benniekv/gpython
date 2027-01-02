// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// type.__subclasscheck__ and type.__instancecheck__.
//
// CPython 3.15 exposes type.__subclasscheck__(cls, subclass) and
// type.__instancecheck__(cls, instance) as the default checks a metaclass can
// delegate to with super() or type.__subclasscheck__(cls, other).
// Lib/typing.py's _ProtocolMeta.__subclasscheck__ calls
// type.__subclasscheck__(cls, other) when cls is Protocol.

package pytypes

// typeDunderSubclasscheck implements type.__subclasscheck__(cls, subclass).
func typeDunderSubclasscheck(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest, err := typeReceiver("__subclasscheck__", self, args)
	if err != nil {
		return nil, err
	}
	if cls == TypeType && len(rest) == 2 {
		// Unbound form type.__subclasscheck__(cls, subclass) binds the
		// receiver to TypeType because type is a class object in gpython.
		if next, ok := rest[0].(*Type); ok {
			cls = next
			rest = rest[1:]
		}
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	if tuple, ok := rest[0].(Tuple); ok {
		for _, item := range tuple {
			ok, err := typeSubclassCheckOne(cls, item)
			if err != nil {
				return nil, err
			}
			if ok {
				return True, nil
			}
		}
		return False, nil
	}
	ok, err := typeSubclassCheckOne(cls, rest[0])
	if err != nil {
		return nil, err
	}
	return NewBool(ok), nil
}

// builtinIntCovers reports whether base is int and sub is one of gpython's
// separate Go representation types for Python int: bool and bigint. It is the
// SMOKE-FIX for isinstance(value, int) returning false for bigint/bool in
// Lib/_pydecimal.py, which broke Decimal(2**100) and Decimal(True).
func builtinIntCovers(base, sub *Type) bool {
	return base == IntType && (sub == BoolType || sub == BigIntType)
}

// typeSubclassCheckOne checks subclass against cls without metaclass hooks.
func typeSubclassCheckOne(cls *Type, subclass Object) (bool, error) {
	sub, ok := subclass.(*Type)
	if !ok || !sub.IsClass() {
		return false, ExceptionNewf(TypeError, "issubclass() arg 1 must be a class")
	}
	if builtinIntCovers(cls, sub) {
		return true, nil
	}
	return sub.IsSubtype(cls), nil
}

// typeDunderInstancecheck implements type.__instancecheck__(cls, instance).
func typeDunderInstancecheck(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest, err := typeReceiver("__instancecheck__", self, args)
	if err != nil {
		return nil, err
	}
	if cls == TypeType && len(rest) == 2 {
		if next, ok := rest[0].(*Type); ok {
			cls = next
			rest = rest[1:]
		}
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", len(rest))
	}
	instance := rest[0]
	if instance == nil || instance.Type() == nil {
		return False, nil
	}
	if builtinIntCovers(cls, instance.Type()) {
		return True, nil
	}
	return NewBool(instance.Type().IsSubtype(cls)), nil
}

// init installs type.__subclasscheck__ and type.__instancecheck__.
func init() {
	TypeType.Dict.Set("__subclasscheck__", MustNewMethod("__subclasscheck__", typeDunderSubclasscheck, 0,
		"Check if a class is a subclass of this class."))
	TypeType.Dict.Set("__instancecheck__", MustNewMethod("__instancecheck__", typeDunderInstancecheck, 0,
		"Check if an instance is an instance of this class."))
}
