// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Operator dunder dispatch for Python-defined classes.
//
// A heap class instance is a *Type whose ObjectType is the class. Its special
// methods live in the class dictionary as Python functions, so the generated
// arithmetic helpers consult them when a or b is such an instance. The helper
// returns ok=false when the operand is not a heap instance or the class has
// no such attribute; a Python NotImplemented result is returned to the caller
// so it can try the reflected operand, matching CPython.

package pytypes

// callTypeBinary invokes a.ObjectType's dunder method with other as its second
// argument. It reports ok=false when a is not a heap instance or the class
// does not define the dunder.
func callTypeBinary(a Object, dunder string, b Object) (Object, bool, error) {
	t, ok := a.(*Type)
	if !ok || t.ObjectType == nil || t.ObjectType == TypeType {
		return nil, false, nil
	}
	if t.ObjectType.Lookup(dunder) == nil {
		return nil, false, nil
	}
	res, ok, err := TypeCall(t, dunder, Tuple{t, b}, StringDict{})
	if !ok {
		return nil, false, nil
	}
	return res, true, err
}

// callTypeUnary invokes a.ObjectType's unary dunder method.
func callTypeUnary(a Object, dunder string) (Object, bool, error) {
	t, ok := a.(*Type)
	if !ok || t.ObjectType == nil || t.ObjectType == TypeType {
		return nil, false, nil
	}
	if t.ObjectType.Lookup(dunder) == nil {
		return nil, false, nil
	}
	res, ok, err := TypeCall(t, dunder, Tuple{t}, StringDict{})
	if !ok {
		return nil, false, nil
	}
	return res, true, err
}

// callTypePow invokes a.__pow__(b, c) for a Python class instance.
func callTypePow(a Object, b, c Object) (Object, bool, error) {
	t, ok := a.(*Type)
	if !ok || t.ObjectType == nil || t.ObjectType == TypeType {
		return nil, false, nil
	}
	if t.ObjectType.Lookup("__pow__") == nil {
		return nil, false, nil
	}
	// SMOKE-FIX: a Python __pow__(self, other) with two parameters got a
	// third None argument from binary **; omit the omitted modulus just as
	// CPython's slot_nb_power does.
	args := Tuple{t, b, c}
	if c == None {
		args = Tuple{t, b}
	}
	res, ok, err := TypeCall(t, "__pow__", args, StringDict{})
	if !ok {
		return nil, false, nil
	}
	return res, true, err
}
