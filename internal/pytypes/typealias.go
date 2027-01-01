// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TypeAliasType, the runtime object created by PEP 695 type statements and
// typing.TypeAliasType.

package pytypes

// TypeAliasType is the runtime object created by the PEP 695 `type`
// statement and typing.TypeAliasType. Its value expression runs lazily on the
// first access to __value__, is cached on success, and sees module globals
// at access time (CPython 3.15 measured behaviour).
type TypeAliasType struct {
	Name       string
	Qualname   string
	Module     Object // String or None
	TypeParams Tuple
	valueThunk Object
	valueDone  bool
	value      Object
	hashID     int64
}

// Type of this object
func (a *TypeAliasType) Type() *Type { return TypeAliasTypeType }

// M__getattribute__ serves the TypeAliasType instance attributes. They live on
// the Go type rather than in Type.Dict so that type(X).__name__ resolves
// through TypeType's __name__ property.
func (a *TypeAliasType) M__getattribute__(name string) (Object, error) {
	switch name {
	case "__name__":
		return String(a.Name), nil
	case "__qualname__":
		return String(a.Qualname), nil
	case "__module__":
		if a.Module == nil {
			return None, nil
		}
		return a.Module, nil
	case "__type_params__":
		if a.TypeParams == nil {
			return Tuple{}, nil
		}
		return a.TypeParams, nil
	case "__parameters__":
		if a.TypeParams == nil {
			return Tuple{}, nil
		}
		return a.TypeParams, nil
	case "__value__":
		return a.evaluateValue()
	case "__class__":
		return TypeAliasTypeType, nil
	case "__repr__":
		return newBoundMethod("__repr__", a.M__repr__)
	case "__str__":
		return newBoundMethod("__str__", a.M__str__)
	case "__eq__":
		return newBoundMethod("__eq__", a.M__eq__)
	case "__ne__":
		return newBoundMethod("__ne__", a.M__ne__)
	case "__hash__":
		return newBoundMethod("__hash__", a.M__hash__)
	case "__getitem__":
		return newBoundMethod("__getitem__", a.M__getitem__)
	}
	if res, ok, err := a.typeAliasExtraAttr(name); ok {
		return res, err
	}
	return nil, ExceptionNewf(AttributeError, "'typing.TypeAliasType' object has no attribute '%s'", name)
}

// M__repr__ returns the alias qualname, matching CPython 3.15's
// TypeAliasType repr (`X`, `outer.<locals>.A`, `K.Q`).
func (a *TypeAliasType) M__repr__() (Object, error) {
	return String(a.Qualname), nil
}

// M__str__ returns the same text as repr.
func (a *TypeAliasType) M__str__() (Object, error) {
	return String(a.Qualname), nil
}

// M__eq__ compares aliases by identity.
func (a *TypeAliasType) M__eq__(other Object) (Object, error) {
	if b, ok := other.(*TypeAliasType); ok && b == a {
		return True, nil
	}
	return False, nil
}

// M__ne__ is the negation of identity equality.
func (a *TypeAliasType) M__ne__(other Object) (Object, error) {
	if b, ok := other.(*TypeAliasType); ok && b == a {
		return False, nil
	}
	return True, nil
}

// M__hash__ returns an identity-based hash.
func (a *TypeAliasType) M__hash__() (Object, error) {
	return Int(a.hashID), nil
}

// evaluateValue evaluates the lazy alias value once. A value that raises is
// not cached; CPython 3.15 retries on the next __value__ access.
func (a *TypeAliasType) evaluateValue() (Object, error) {
	if a.valueDone {
		return a.value, nil
	}
	res, err := Call(a.valueThunk, nil, StringDict{})
	if err != nil {
		return nil, err
	}
	a.value = res
	a.valueDone = true
	return res, nil
}

// M__getitem__ implements subscription of a generic type alias. A non-generic
// alias raises CPython 3.15's "Only generic type aliases are subscriptable";
// a generic alias returns a types.GenericAlias with the alias as origin.
func (a *TypeAliasType) M__getitem__(key Object) (Object, error) {
	if len(a.TypeParams) == 0 {
		return nil, ExceptionNewf(TypeError, "Only generic type aliases are subscriptable")
	}
	return NewGenericAlias(a, key), nil
}

// typeAliasTypeNew implements typing.TypeAliasType(name, value, *,
// type_params=(), qualname=None). The direct constructor's __module__ is
// set to the calling frame's __name__ by CallWithGlobals; a PEP 695 alias
// created by the type statement carries its defining module.
func typeAliasTypeNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) > 2 {
		return nil, ExceptionNewf(TypeError, "typealias() takes exactly 2 positional arguments (%d given)", len(args))
	}
	name, err := parseStringArg("typealias", args)
	if err != nil {
		return nil, err
	}
	valueObj, ok := kwargs.Get("value")
	if !ok {
		if len(args) < 2 {
			return nil, ExceptionNewf(TypeError, "typealias() missing required argument 'value' (pos 2)")
		}
		valueObj = args[1]
	}
	if err := rejectUnknownKwargs("typealias", kwargs, "value", "type_params", "qualname"); err != nil {
		return nil, err
	}
	params := Tuple{}
	if obj, ok := kwargs.Get("type_params"); ok {
		tup, ok := obj.(Tuple)
		if !ok {
			return nil, ExceptionNewf(TypeError, "type_params must be a tuple")
		}
		for _, item := range tup {
			if typeParamCommonOf(item) == nil {
				repr, err := ReprAsString(item)
				if err != nil {
					repr = "<unrepresentable>"
				}
				return nil, ExceptionNewf(TypeError, "Expected a type param, got %s", repr)
			}
		}
		params = tup
	}
	qualname := name
	if obj, ok := kwargs.Get("qualname"); ok {
		s, ok := obj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "qualname must be a str")
		}
		qualname = string(s)
	}
	return &TypeAliasType{
		Name:       name,
		Qualname:   qualname,
		Module:     None,
		TypeParams: params,
		valueThunk: constantThunk{value: valueObj},
		hashID:     newTypeObjectHashID(),
	}, nil
}

// constantThunk is a valueThunk that yields a fixed value, used by the direct
// TypeAliasType constructor where the value is already an object.
type constantThunk struct {
	value Object
}

// Type of this object
func (constantThunk) Type() *Type { return ObjectType }

// M__call__ returns the fixed value.
func (c constantThunk) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return c.value, nil
}

// NewTypeAliasType creates the TypeAliasType object for a PEP 695 `type`
// statement. name and qualname are the alias name and qualified name, module
// is the defining globals' __name__ (a String, or None when absent), params
// is the __type_params__ tuple and valueThunk is the zero-argument callable
// that evaluates the alias expression lazily.
func NewTypeAliasType(name, qualname string, module Object, params Tuple, valueThunk Object) *TypeAliasType {
	if params == nil {
		params = Tuple{}
	}
	if module == nil {
		module = None
	}
	return &TypeAliasType{
		Name:       name,
		Qualname:   qualname,
		Module:     module,
		TypeParams: params,
		valueThunk: valueThunk,
		hashID:     newTypeObjectHashID(),
	}
}

// NewUnpackedAlias wraps an alias expression in the unpacked GenericAlias
// CPython creates for a TypeVarTuple default such as `*tuple[int, ...]`.
// Its repr is prefixed with '*' and __unpacked__ is True. A value that is
// already a GenericAlias is cloned; any other value is returned unchanged.
func NewUnpackedAlias(obj Object) Object {
	if a, ok := obj.(*GenericAlias); ok {
		clone := *a
		clone.Unpacked = true
		return &clone
	}
	return obj
}

// Make sure the interfaces are satisfied.
var _ Object = (*TypeVar)(nil)
var _ Object = (*ParamSpec)(nil)
var _ Object = (*TypeVarTuple)(nil)
var _ Object = (*TypeAliasType)(nil)
var _ I__getattribute__ = (*TypeVar)(nil)
var _ I__getattribute__ = (*TypeAliasType)(nil)
var _ I__repr__ = (*TypeVar)(nil)
var _ I__str__ = (*TypeVar)(nil)
var _ I__eq__ = (*TypeVar)(nil)
var _ I__ne__ = (*TypeVar)(nil)
var _ I__hash__ = (*TypeVar)(nil)
var _ I__or__ = (*TypeVar)(nil)
var _ I__ror__ = (*TypeVar)(nil)
var _ I__or__ = (*ParamSpec)(nil)
var _ I__ror__ = (*ParamSpec)(nil)
var _ I__or__ = (*TypeVarTuple)(nil)
var _ I__ror__ = (*TypeVarTuple)(nil)
var _ I__repr__ = (*TypeAliasType)(nil)
var _ I__str__ = (*TypeAliasType)(nil)
var _ I__eq__ = (*TypeAliasType)(nil)
var _ I__ne__ = (*TypeAliasType)(nil)
var _ I__hash__ = (*TypeAliasType)(nil)
var _ I__getitem__ = (*TypeAliasType)(nil)
