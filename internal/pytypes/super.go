// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The super builtin type.
//
// Phase 55 needs super() for Lib/collections/__init__.py's Counter.__init__,
// Counter.update and Counter.__delitem__, which call super().__init__(),
// super().update(iterable) and super().__delitem__(elem) to reach dict.
// gpython has no zero-argument super compiler support yet, so the builtin
// super is an internal method dispatched with the calling frame: with no
// arguments it takes self from the frame's first local and its type as the
// class to search after. Two-argument super(cls, instance) also works.
//
// FIXME phase 56: the proxy does not implement super().__init_subclass__ or
// the Python-level super attributes (__self__, __self_class__, __thisclass__).

package pytypes

import "reflect"

// SuperType is the builtin super type.
var SuperType = NewType("super", "super() -> same as super(__class__, <first argument>)")

// Super is the object returned by super(): it resolves attribute lookups
// against the base classes of Class after Class itself, binding methods to
// Self.
type Super struct {
	// Class is the class whose MRO is searched after skipping Class.
	Class *Type
	// Self is the instance the found attribute is bound to.
	Self Object
}

// Type returns the super type.
func (s *Super) Type() *Type { return SuperType }

// NewSuper builds a super proxy for class cls and instance self.
func NewSuper(cls *Type, self Object) *Super {
	return &Super{Class: cls, Self: self}
}

// M__getattribute__ routes every attribute lookup except __class__ through
// M__getattr__. Without it the normal Go type lookup found object.__new__ on
// the super type's MRO before __getattr__, so super().__new__ in a metaclass
// returned object.__new__ instead of type.__new__.
func (s *Super) M__getattribute__(name string) (Object, error) {
	if name == "__class__" {
		return SuperType, nil
	}
	return s.M__getattr__(name)
}

// M__getattr__ resolves name in the MRO after Class and binds it to Self.
func (s *Super) M__getattr__(name string) (Object, error) {
	if s.Class == nil {
		return nil, ExceptionNewf(AttributeError, "'super' object has no attribute '%s'", name)
	}
	after := false
	for _, baseObj := range s.Class.Mro {
		base := baseObj.(*Type)
		if base == s.Class {
			after = true
			continue
		}
		if !after {
			continue
		}
		res, ok := base.Dict.Get(name)
		if !ok {
			continue
		}
		// __new__ is an implicit staticmethod: super().__new__(cls, ...)
		// must receive cls as its first explicit argument, not a bound self.
		if name == "__new__" {
			if fn, ok := res.(*Function); ok {
				return fn, nil
			}
		}
		if getter, ok := res.(I__get__); ok {
			return getter.M__get__(s.Self, s.Class)
		}
		return res, nil
	}
	return nil, ExceptionNewf(AttributeError, "'super' object has no attribute '%s'", name)
}

// M__repr__ returns CPython's super repr.
func (s *Super) M__repr__() (Object, error) {
	return String("<super object>"), nil
}

// IsIdentical reports whether a and b are the same Python object for the
// is / is not operators. It never panics on Go values with uncomparable
// dynamic types such as Tuple slices (found in types.new_class's
// "resolved_bases is not bases" in phase 56).
func IsIdentical(a, b Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	va := reflect.ValueOf(a)
	vb := reflect.ValueOf(b)
	if va.Type() != vb.Type() {
		return false
	}
	switch va.Kind() {
	case reflect.Func, reflect.Map, reflect.Ptr, reflect.UnsafePointer, reflect.Chan:
		return va.Pointer() == vb.Pointer()
	case reflect.Slice:
		return va.Pointer() == vb.Pointer() && va.Len() == vb.Len()
	default:
		return a == b
	}
}

// isMetaProtocolAttr reports whether name is a class-object attribute that
// CPython resolves through the metaclass rather than through the class's own
// MRO.
func isMetaProtocolAttr(name string) bool {
	switch name {
	case "__class__", "__name__", "__qualname__", "__bases__", "__base__",
		"__mro__", "__subclasses__", "__module__", "__dict__":
		return true
	}
	return false
}

// Interface checks for Super.
var (
	_ I__getattribute__ = (*Super)(nil)
	_ I__getattr__      = (*Super)(nil)
	_ I__repr__         = (*Super)(nil)
)
