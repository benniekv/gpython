// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// ParamSpecArgs and ParamSpecKwargs plus the typing method surface of the
// PEP 695 type parameter objects.
//
// CPython 3.15's _typing C module exposes ParamSpecArgs and ParamSpecKwargs
// (P.args and P.kwargs) and the __typing_subst__, __typing_prepare_subst__,
// __mro_entries__ and __iter__ methods that the carried Lib/typing.py calls
// during generic alias subscription and parameter collection. This file adds
// those pieces around the types declared in typeparam.go.

package pytypes

// ParamSpecArgsType is typing.ParamSpecArgs, the type of P.args.
var ParamSpecArgsType = NewTypeInModule("ParamSpecArgs", "typing",
	"The args for a ParamSpec object.\n\nGiven a ParamSpec object P, P.args is an instance of ParamSpecArgs.\n\nParamSpecArgs objects have a reference back to their ParamSpec::\n\n    >>> P = ParamSpec(\"P\")\n    >>> P.args.__origin__ is P\n    True\n\nThis type is meant for runtime introspection and has no special meaning\nto static type checkers.")

// ParamSpecKwargsType is typing.ParamSpecKwargs, the type of P.kwargs.
var ParamSpecKwargsType = NewTypeInModule("ParamSpecKwargs", "typing",
	"The kwargs for a ParamSpec object.\n\nGiven a ParamSpec object P, P.kwargs is an instance of ParamSpecKwargs.\n\nParamSpecKwargs objects have a reference back to their ParamSpec::\n\n    >>> P = ParamSpec(\"P\")\n    >>> P.kwargs.__origin__ is P\n    True\n\nThis type is meant for runtime introspection and has no special meaning\nto static type checkers.")

// paramSpecArgsBase holds the origin shared by ParamSpecArgs and
// ParamSpecKwargs. The two objects compare equal when their type and origin
// are the same and are unhashable, matching CPython 3.15.
type paramSpecArgsBase struct {
	origin Object
}

// M__getattribute__ serves the ParamSpecArgs/ParamSpecKwargs attribute surface:
// __origin__ returns the ParamSpec, and __repr__/__str__/__eq__/__ne__ are
// bound methods.
func (a *paramSpecArgsBase) extraAttr(typeName string, suffix string, name string) (Object, bool, error) {
	switch name {
	case "__origin__":
		return a.origin, true, nil
	case "__repr__":
		obj, err := newBoundMethod("__repr__", func() (Object, error) {
			originName, err := specArgsOriginName(a.origin)
			if err != nil {
				return nil, err
			}
			return String(originName + "." + suffix), nil
		})
		return obj, true, err
	case "__str__":
		obj, err := newBoundMethod("__str__", func() (Object, error) {
			originName, err := specArgsOriginName(a.origin)
			if err != nil {
				return nil, err
			}
			return String(originName + "." + suffix), nil
		})
		return obj, true, err
	case "__eq__":
		obj, err := newBoundMethod("__eq__", func(other Object) (Object, error) {
			if other == nil || other.Type() == nil {
				return NotImplemented, nil
			}
			var otherBase *paramSpecArgsBase
			switch o := other.(type) {
			case *ParamSpecArgs:
				otherBase = &o.paramSpecArgsBase
			case *ParamSpecKwargs:
				otherBase = &o.paramSpecArgsBase
			default:
				return NotImplemented, nil
			}
			if other.Type().Name != typeName {
				return NotImplemented, nil
			}
			return NewBool(IsIdentical(a.origin, otherBase.origin)), nil
		})
		return obj, true, err
	case "__ne__":
		obj, err := newBoundMethod("__ne__", func(other Object) (Object, error) {
			eq, err := specArgsEqual(a, typeName, other)
			if err != nil {
				return nil, err
			}
			if eq == NotImplemented {
				return NotImplemented, nil
			}
			return NewBool(eq == False), nil
		})
		return obj, true, err
	case "__mro_entries__":
		obj, err := newBoundMethod("__mro_entries__", func(args Tuple) (Object, error) {
			return nil, ExceptionNewf(TypeError, "Cannot subclass an instance of %s", typeName)
		})
		return obj, true, err
	case "__hash__":
		obj, err := newBoundMethod("__hash__", func() (Object, error) {
			return nil, ExceptionNewf(TypeError, "unhashable type: 'typing.%s'", typeName)
		})
		return obj, true, err
	}
	return nil, false, nil
}

// specArgsEqual compares a ParamSpecArgs/ParamSpecKwargs receiver with other.
func specArgsEqual(a *paramSpecArgsBase, typeName string, other Object) (Object, error) {
	var otherBase *paramSpecArgsBase
	switch o := other.(type) {
	case *ParamSpecArgs:
		otherBase = &o.paramSpecArgsBase
	case *ParamSpecKwargs:
		otherBase = &o.paramSpecArgsBase
	default:
		return NotImplemented, nil
	}
	if other.Type().Name != typeName {
		return NotImplemented, nil
	}
	return NewBool(IsIdentical(a.origin, otherBase.origin)), nil
}

// specArgsOriginName returns the ParamSpec name used in "P.args"/"P.kwargs".
func specArgsOriginName(origin Object) (string, error) {
	c := typeParamCommonOf(origin)
	if c != nil {
		return c.Name, nil
	}
	nameObj, err := GetAttrString(origin, "__name__")
	if err != nil {
		return "", err
	}
	name, ok := nameObj.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "ParamSpec args origin has no string name")
	}
	return string(name), nil
}

// ParamSpecArgs is typing.ParamSpecArgs. Its origin is the ParamSpec object
// P whose P.args it is.
type ParamSpecArgs struct {
	paramSpecArgsBase
}

// Type of this object
func (a *ParamSpecArgs) Type() *Type { return ParamSpecArgsType }

// M__getattribute__ dispatches to the shared ParamSpecArgs attribute surface.
func (a *ParamSpecArgs) M__getattribute__(name string) (Object, error) {
	if name == "__class__" {
		return ParamSpecArgsType, nil
	}
	if res, ok, err := a.extraAttr("ParamSpecArgs", "args", name); ok {
		return res, err
	}
	return nil, ExceptionNewf(AttributeError, "'typing.ParamSpecArgs' object has no attribute '%s'", name)
}

// M__repr__ returns "P.args".
func (a *ParamSpecArgs) M__repr__() (Object, error) {
	name, err := specArgsOriginName(a.origin)
	if err != nil {
		return nil, err
	}
	return String(name + ".args"), nil
}

// ParamSpecKwargs is typing.ParamSpecKwargs. Its origin is the ParamSpec
// object P whose P.kwargs it is.
type ParamSpecKwargs struct {
	paramSpecArgsBase
}

// Type of this object
func (a *ParamSpecKwargs) Type() *Type { return ParamSpecKwargsType }

// M__getattribute__ dispatches to the shared ParamSpecKwargs attribute surface.
func (a *ParamSpecKwargs) M__getattribute__(name string) (Object, error) {
	if name == "__class__" {
		return ParamSpecKwargsType, nil
	}
	if res, ok, err := a.extraAttr("ParamSpecKwargs", "kwargs", name); ok {
		return res, err
	}
	return nil, ExceptionNewf(AttributeError, "'typing.ParamSpecKwargs' object has no attribute '%s'", name)
}

// M__repr__ returns "P.kwargs".
func (a *ParamSpecKwargs) M__repr__() (Object, error) {
	name, err := specArgsOriginName(a.origin)
	if err != nil {
		return nil, err
	}
	return String(name + ".kwargs"), nil
}

// NewParamSpecArgs returns the P.args object for p.
func NewParamSpecArgs(p *ParamSpec) *ParamSpecArgs {
	return &ParamSpecArgs{paramSpecArgsBase: paramSpecArgsBase{origin: p}}
}

// NewParamSpecKwargs returns the P.kwargs object for p.
func NewParamSpecKwargs(p *ParamSpec) *ParamSpecKwargs {
	return &ParamSpecKwargs{paramSpecArgsBase: paramSpecArgsBase{origin: p}}
}

// Make sure the interfaces are satisfied.
var _ Object = (*ParamSpecArgs)(nil)
var _ Object = (*ParamSpecKwargs)(nil)
var _ I__eq__ = (*ParamSpecArgs)(nil)
var _ I__ne__ = (*ParamSpecArgs)(nil)
var _ I__hash__ = (*ParamSpecArgs)(nil)
var _ I__eq__ = (*ParamSpecKwargs)(nil)
var _ I__ne__ = (*ParamSpecKwargs)(nil)
var _ I__hash__ = (*ParamSpecKwargs)(nil)
var _ I__getattribute__ = (*ParamSpecArgs)(nil)
var _ I__getattribute__ = (*ParamSpecKwargs)(nil)
var _ I__repr__ = (*ParamSpecArgs)(nil)
var _ I__repr__ = (*ParamSpecKwargs)(nil)
var _ I__iter__ = (*TypeVarTuple)(nil)
var _ I__iter__ = (*TypeAliasType)(nil)
