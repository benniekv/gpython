// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Bool objects

package pytypes

type Bool bool

var (
	BoolType = NewType("bool", "bool(x) -> bool\n\nReturns True when the argument x is true, False otherwise.\nThe builtins True and False are the only two instances of the class bool.\nThe class bool is a subclass of the class int, and cannot be subclassed.")
	// Some well known bools
	False = Bool(false)
	True  = Bool(true)
)

// Type of this object
func (s Bool) Type() *Type {
	return BoolType
}

// Make a new bool - returns the canonical True and False values
func NewBool(t bool) Bool {
	if t {
		return True
	}
	return False
}

func (a Bool) M__bool__() (Object, error) {
	return a, nil
}

func (a Bool) M__index__() (Int, error) {
	if a {
		return Int(1), nil
	}
	return Int(0), nil
}

// M__int__ implements int(True) and int(False), the int() conversion of a
// bool. CPython's bool inherits __int__ from int; gpython's BoolType does not
// inherit from IntType, so Bool carries the conversion itself.
//
// SMOKE-FIX: importing Lib/_pydecimal.py raised TypeError "unsupported
// operand type(s) for int: 'bool'" at int(s in traps); MakeInt found no
// __int__ on Bool (covered by phase61_prereqs_test.go TestIntOfBool).
func (a Bool) M__int__() (Object, error) {
	if a {
		return Int(1), nil
	}
	return Int(0), nil
}

// M__abs__ returns 1 for True and 0 for False, as abs(bool) does in CPython
// where bool inherits int.__abs__.
//
// SMOKE-FIX: Decimal(True) raised TypeError "unsupported operand type(s) for
// abs: 'bool'" because Lib/_pydecimal.py calls abs(value) on an int.
func (a Bool) M__abs__() (Object, error) {
	return a.M__int__()
}

// M__pos__ returns the int value of a bool.
func (a Bool) M__pos__() (Object, error) {
	return a.M__int__()
}

// M__neg__ returns -1 for True and 0 for False.
func (a Bool) M__neg__() (Object, error) {
	if a {
		return Int(-1), nil
	}
	return Int(0), nil
}

func (a Bool) M__str__() (Object, error) {
	return a.M__repr__()
}

func (a Bool) M__repr__() (Object, error) {
	if a {
		return String("True"), nil
	}
	return String("False"), nil
}

// Convert an Object to an Bool
//
// Returns ok as to whether the conversion worked or not
func convertToBool(other Object) (Bool, bool) {
	switch b := other.(type) {
	case Bool:
		return b, true
	case Int:
		switch b {
		case 0:
			return False, true
		case 1:
			return True, true
		default:
			return False, false
		}
	case Float:
		switch b {
		case 0:
			return False, true
		case 1:
			return True, true
		default:
			return False, false
		}
	}
	return False, false
}

func (a Bool) M__eq__(other Object) (Object, error) {
	if b, ok := convertToBool(other); ok {
		return NewBool(a == b), nil
	}
	return False, nil
}

func (a Bool) M__ne__(other Object) (Object, error) {
	if b, ok := convertToBool(other); ok {
		return NewBool(a != b), nil
	}
	return True, nil
}

func notEq(eq Object, err error) (Object, error) {
	if err != nil {
		return nil, err
	}
	if eq == NotImplemented {
		return eq, nil
	}
	return Not(eq)
}

// Check interface is satisfied
var _ I__bool__ = Bool(false)
var _ I__index__ = Bool(false)
var _ I__str__ = Bool(false)
var _ I__repr__ = Bool(false)
var _ I__eq__ = Bool(false)
var _ I__ne__ = Bool(false)

// boolNew implements bool([x]): True when x is true, False otherwise.
func boolNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "bool() takes no keyword arguments")
	}
	if len(args) == 0 {
		return False, nil
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "bool expected at most 1 argument, got %d", len(args))
	}
	truth, err := ObjectIsTrue(args[0])
	if err != nil {
		return nil, err
	}
	return NewBool(truth), nil
}

// init installs the bool constructor.
func init() {
	BoolType.New = boolNew
}
