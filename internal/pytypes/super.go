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

// Interface checks for Super.
var (
	_ I__getattr__ = (*Super)(nil)
	_ I__repr__    = (*Super)(nil)
)
