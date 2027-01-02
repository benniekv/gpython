// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Minimal int and str subclass support.
//
// Phase 56 adds int.__new__, str.__new__, and the scalar payload access that
// Lib/enum.py's IntEnum and StrEnum members need. An instance of a heap
// subclass of int or str is a *Type with ObjectType set to the subclass and
// its value in IntVal or StrVal. The value protocol functions unwrap it so
// str(), format(), equality and hashing see the underlying scalar.

package pytypes

// scalarValue unwraps a heap subclass instance of int or str to its scalar
// payload. It returns the object itself for every other object.
func scalarValue(o Object) Object {
	t, ok := o.(*Type)
	if !ok || t.ObjectType == nil || t.ObjectType == TypeType {
		return o
	}
	if t.ObjectType.IsSubtype(IntType) && t.IntVal != nil {
		return t.IntVal
	}
	// SMOKE-FIX: an empty str subclass was not unwrapped by scalarValue, so
	// ObjectIsTrue recursed through scalarDunderBool until a stack overflow
	// during the decimal import.
	if t.ObjectType.IsSubtype(StringType) {
		return t.StrVal
	}
	return o
}

// scalarIntPayload returns the integer payload of o, unwrapping an int
// subclass instance.
func scalarIntPayload(o Object) (Object, bool) {
	if v := scalarValue(o); v != o {
		if _, ok := v.(Int); ok {
			return v, true
		}
		if _, ok := v.(*BigInt); ok {
			return v, true
		}
	}
	if _, ok := o.(Int); ok {
		return o, true
	}
	if _, ok := o.(*BigInt); ok {
		return o, true
	}
	return nil, false
}

// intSubclassReceiver resolves the receiver of an int dunder method and
// unwraps an int subclass payload.
func intSubclassReceiver(name string, self Object, args Tuple) (Object, Tuple, error) {
	recv, rest, err := dunderReceiver(name, self, args)
	if err != nil {
		return nil, nil, err
	}
	if v, ok := scalarIntPayload(recv); ok {
		return v, rest, nil
	}
	return recv, rest, nil
}

// strSubclassReceiver resolves the receiver of a str dunder method and
// unwraps a str subclass payload.
func strSubclassReceiver(name string, self Object, args Tuple) (Object, Tuple, error) {
	recv, rest, err := dunderReceiver(name, self, args)
	if err != nil {
		return nil, nil, err
	}
	if t, ok := recv.(*Type); ok && t.ObjectType != nil && t.ObjectType != TypeType && t.ObjectType.IsSubtype(StringType) {
		return t.StrVal, rest, nil
	}
	return recv, rest, nil
}

// intNewMethod implements int.__new__(cls, x=0). For int itself it returns
// the int value; for a subclass it allocates an instance carrying IntVal.
func intNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "int.__new__(): not enough arguments")
	}
	cls, ok := args[0].(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "int.__new__(X): X is not a type object (%s)", args[0].Type().Name)
	}
	val, err := IntNew(IntType, args[1:], kwargs)
	if err != nil {
		return nil, err
	}
	if cls == IntType || cls == BoolType {
		return val, nil
	}
	if !cls.IsSubtype(IntType) {
		return nil, ExceptionNewf(TypeError, "int.__new__(%s): %s is not a subtype of int", cls.Name, cls.Name)
	}
	inst := cls.Alloc()
	inst.IntVal = val
	return inst, nil
}

// strNewMethod implements str.__new__(cls, object=”, encoding=..., errors=...).
// For str itself it returns the String value; for a subclass it allocates an
// instance carrying StrVal.
func strNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest := StringType, args
	if len(args) > 0 {
		if t, ok := args[0].(*Type); ok {
			cls = t
			rest = args[1:]
		}
	}
	val, err := StrNew(StringType, rest, kwargs)
	if err != nil {
		return nil, err
	}
	if cls == StringType {
		return val, nil
	}
	if !cls.IsSubtype(StringType) {
		return nil, ExceptionNewf(TypeError, "str.__new__(%s): %s is not a subtype of str", cls.Name, cls.Name)
	}
	s, ok := val.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "str.__new__ did not return a str")
	}
	inst := cls.Alloc()
	inst.StrVal = s
	return inst, nil
}

// intDunderStr implements int.__str__ for int and int subclass receivers.
func intDunderStr(self Object, args Tuple) (Object, error) {
	recv, rest, err := intSubclassReceiver("__str__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("int.__str__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return typeDunderRepr(recv, nil)
	}
	return Str(recv)
}

// intDunderRepr implements int.__repr__.
func intDunderRepr(self Object, args Tuple) (Object, error) {
	recv, rest, err := intSubclassReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("int.__repr__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return typeDunderRepr(recv, nil)
	}
	return Repr(recv)
}

// intDunderFormat implements int.__format__ for int and int subclass
// receivers.
func intDunderFormat(self Object, args Tuple) (Object, error) {
	recv, rest, err := intSubclassReceiver("__format__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "int.__format__() takes exactly one argument (%d given)", len(rest))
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

// strDunderStr implements str.__str__ for str and str subclass receivers.
func strDunderStr(self Object, args Tuple) (Object, error) {
	recv, rest, err := strSubclassReceiver("__str__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("str.__str__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return typeDunderRepr(recv, nil)
	}
	if _, ok := recv.(String); !ok {
		return nil, ExceptionNewf(TypeError, "descriptor '__str__' requires a 'str' object but received a '%s'", recv.Type().Name)
	}
	return recv, nil
}

// strDunderRepr implements str.__repr__ for str and str subclass receivers.
func strDunderRepr(self Object, args Tuple) (Object, error) {
	recv, rest, err := strSubclassReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("str.__repr__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return typeDunderRepr(recv, nil)
	}
	return Repr(recv)
}

// strDunderFormat implements str.__format__ for str and str subclass
// receivers.
func strDunderFormat(self Object, args Tuple) (Object, error) {
	recv, rest, err := strSubclassReceiver("__format__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "str.__format__() takes exactly one argument (%d given)", len(rest))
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

// scalarDunderEq implements int.__eq__ and str.__eq__, comparing the scalar
// payload with another value of the same kind.
func scalarDunderEq(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__eq__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "__eq__() takes exactly one argument (%d given)", len(rest))
	}
	a, b := scalarValue(recv), scalarValue(rest[0])
	return Eq(a, b)
}

// scalarDunderNe implements int.__ne__ and str.__ne__.
func scalarDunderNe(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__ne__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "__ne__() takes exactly one argument (%d given)", len(rest))
	}
	a, b := scalarValue(recv), scalarValue(rest[0])
	return Ne(a, b)
}

// init installs int.__new__, str.__new__ and the scalar dunder methods.
func init() {
	IntType.Dict.Set("__new__", MustNewMethod("__new__", intNewMethod, 0,
		"Create and return a new int object."))
	IntType.Dict.Set("__str__", MustNewMethod("__str__", intDunderStr, 0,
		"Return str(self)."))
	IntType.Dict.Set("__repr__", MustNewMethod("__repr__", intDunderRepr, 0,
		"Return repr(self)."))
	IntType.Dict.Set("__format__", MustNewMethod("__format__", intDunderFormat, 0,
		"Return a formatted version of the integer."))
	StringType.Dict.Set("__new__", MustNewMethod("__new__", strNewMethod, 0,
		"Create and return a new string object."))
	StringType.Dict.Set("__str__", MustNewMethod("__str__", strDunderStr, 0,
		"Return str(self)."))
	StringType.Dict.Set("__repr__", MustNewMethod("__repr__", strDunderRepr, 0,
		"Return repr(self)."))
	StringType.Dict.Set("__format__", MustNewMethod("__format__", strDunderFormat, 0,
		"Return a formatted version of the string."))
	StringType.Dict.Set("__eq__", MustNewMethod("__eq__", scalarDunderEq, 0,
		"Return self==value."))
	StringType.Dict.Set("__ne__", MustNewMethod("__ne__", scalarDunderNe, 0,
		"Return self!=value."))
	IntType.Dict.Set("__eq__", MustNewMethod("__eq__", scalarDunderEq, 0,
		"Return self==value."))
	IntType.Dict.Set("__ne__", MustNewMethod("__ne__", scalarDunderNe, 0,
		"Return self!=value."))
}

// scalarString returns the string payload of self, unwrapping a str
// subclass instance. A non-string receiver keeps the type assertion panic
// the string methods had before subclass support.
func scalarString(self Object) String {
	if s, ok := scalarValue(self).(String); ok {
		return s
	}
	return self.(String)
}
