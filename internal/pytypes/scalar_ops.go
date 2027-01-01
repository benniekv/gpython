// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// int and str dunder arithmetic and comparison methods.
//
// Lib/enum.py writes IntEnum members and re/_casefix.py integer keys; their
// expressions call int.__add__, int.__lt__ and friends through the class
// dictionary once a method belongs to a Python subclass. The functions here
// unwrap a scalar subclass payload and reuse the arithmetic package, so the
// result is the plain int or str CPython returns.

package pytypes

// scalarBinaryMethod adapts a binary arithmetic function to a dunder method.
func scalarBinaryMethod(name string, unwrapInt bool, f func(Object, Object) (Object, error)) func(Object, Tuple) (Object, error) {
	return func(self Object, args Tuple) (Object, error) {
		recv, rest, err := dunderReceiver(name, self, args)
		if err != nil {
			return nil, err
		}
		if len(rest) != 1 {
			return nil, ExceptionNewf(TypeError, "__%s__() takes exactly one argument (%d given)", name, len(rest))
		}
		a := recv
		if unwrapInt {
			if v, ok := scalarIntPayload(recv); ok {
				a = v
			}
		} else {
			a = scalarValue(recv)
		}
		return f(a, scalarValue(rest[0]))
	}
}

// scalarUnaryMethod adapts a unary arithmetic function to a dunder method.
func scalarUnaryMethod(name string, unwrapInt bool, f func(Object) (Object, error)) func(Object, Tuple) (Object, error) {
	return func(self Object, args Tuple) (Object, error) {
		recv, rest, err := dunderReceiver(name, self, args)
		if err != nil {
			return nil, err
		}
		if len(rest) != 0 {
			return nil, ExceptionNewf(TypeError, "__%s__() takes no arguments (%d given)", name, len(rest))
		}
		if unwrapInt {
			if v, ok := scalarIntPayload(recv); ok {
				recv = v
			}
		} else {
			recv = scalarValue(recv)
		}
		return f(recv)
	}
}

// scalarDunderInt implements int.__int__ for int and int subclasses.
func scalarDunderInt(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__int__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "__int__() takes no arguments (%d given)", len(rest))
	}
	if v, ok := scalarIntPayload(recv); ok {
		return v, nil
	}
	return recv, nil
}

// scalarDunderIndex implements int.__index__ for int and int subclasses.
func scalarDunderIndex(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__index__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "__index__() takes no arguments (%d given)", len(rest))
	}
	if v, ok := scalarIntPayload(recv); ok {
		return v, nil
	}
	return recv, nil
}

// scalarDunderHash implements __hash__ for scalar subclasses.
func scalarDunderHash(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__hash__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "__hash__() takes no arguments (%d given)", len(rest))
	}
	return Hash(scalarValue(recv))
}

// scalarDunderBool implements __bool__ for scalar subclasses.
func scalarDunderBool(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__bool__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "__bool__() takes no arguments (%d given)", len(rest))
	}
	truth, err := ObjectIsTrue(scalarValue(recv))
	if err != nil {
		return nil, err
	}
	return NewBool(truth), nil
}

// init registers the int and str scalar operation methods.
func init() {
	intUnary := map[string]func(Object) (Object, error){
		"neg": Neg, "pos": Pos, "abs": Abs, "invert": Invert,
	}
	for name, fn := range intUnary {
		IntType.Dict.Set("__"+name+"__", MustNewMethod("__"+name+"__", scalarUnaryMethod(name, true, fn), 0,
			"Return the unary result."))
	}
	binaries := []struct {
		name string
		fn   func(Object, Object) (Object, error)
	}{
		{"add", Add}, {"sub", Sub}, {"mul", Mul}, {"truediv", TrueDiv},
		{"floordiv", FloorDiv}, {"mod", Mod}, {"lshift", Lshift}, {"rshift", Rshift},
		{"and", And}, {"or", Or}, {"xor", Xor},
		{"lt", func(a, b Object) (Object, error) { return Lt(a, b) }},
		{"le", func(a, b Object) (Object, error) { return Le(a, b) }},
		{"gt", func(a, b Object) (Object, error) { return Gt(a, b) }},
		{"ge", func(a, b Object) (Object, error) { return Ge(a, b) }},
	}
	for _, op := range binaries {
		IntType.Dict.Set("__"+op.name+"__", MustNewMethod("__"+op.name+"__", scalarBinaryMethod(op.name, true, op.fn), 0,
			"Return the binary result."))
	}
	// Reflected forms reuse the same unwrapping for int operands.
	for _, op := range []struct {
		name string
		fn   func(Object, Object) (Object, error)
	}{
		{"radd", Add}, {"rsub", Sub}, {"rmul", Mul}, {"rtruediv", TrueDiv},
		{"rfloordiv", FloorDiv}, {"rmod", Mod}, {"rlshift", Lshift}, {"rrshift", Rshift},
		{"rand", And}, {"ror", Or}, {"rxor", Xor},
	} {
		fn := op.fn
		// Reflected arithmetic places the scalar receiver on the right.
		reflected := func(a, b Object) (Object, error) { return fn(b, a) }
		IntType.Dict.Set("__"+op.name+"__", MustNewMethod("__"+op.name+"__", scalarBinaryMethod(op.name, true, reflected), 0,
			"Return the reflected binary result."))
	}
	IntType.Dict.Set("__int__", MustNewMethod("__int__", scalarDunderInt, 0, "Return self as an int."))
	IntType.Dict.Set("__index__", MustNewMethod("__index__", scalarDunderIndex, 0, "Return self as an index."))
	IntType.Dict.Set("__hash__", MustNewMethod("__hash__", scalarDunderHash, 0, "Return hash(self)."))
	IntType.Dict.Set("__bool__", MustNewMethod("__bool__", scalarDunderBool, 0, "Return bool(self)."))
	StringType.Dict.Set("__hash__", MustNewMethod("__hash__", scalarDunderHash, 0, "Return hash(self)."))
	StringType.Dict.Set("__bool__", MustNewMethod("__bool__", scalarDunderBool, 0, "Return bool(self)."))
	StringType.Dict.Set("__len__", MustNewMethod("__len__", strDunderLen, 0, "Return len(self)."))
	StringType.Dict.Set("__add__", MustNewMethod("__add__", scalarBinaryMethod("add", false, Add), 0, "Return self+value."))
	StringType.Dict.Set("__mul__", MustNewMethod("__mul__", scalarBinaryMethod("mul", false, Mul), 0, "Return self*value."))
	StringType.Dict.Set("__rmul__", MustNewMethod("__rmul__", scalarBinaryMethod("rmul", false, func(a, b Object) (Object, error) { return Mul(b, a) }), 0, "Return value*self."))
}

// strDunderLen implements str.__len__.
func strDunderLen(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__len__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "__len__() takes no arguments (%d given)", len(rest))
	}
	s, ok := scalarValue(recv).(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor '__len__' requires a 'str' object")
	}
	return Int(len(s)), nil
}
