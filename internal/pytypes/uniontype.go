// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Union types (PEP 604) - types.UnionType, CPython 3.15's typing.Union.
//
// CPython 3.15.2 and 3.15.3 renamed the runtime type behind `int | str` from
// types.UnionType to typing.Union (PEP 749's typing unification): measured
//
//	type(int | str).__name__ == 'Union'
//	type(int | str).__module__ == 'typing'
//	repr(type(int | str)) == "<class 'typing.Union'>"
//	types.UnionType is type(int | str)
//
// while the attribute types.UnionType still exists and is the same type
// object. This file therefore names the Go type "Union" in module "typing"
// and registers it as types.UnionType, matching the oracle rather than the
// older PEP 604 name types.UnionType.
//
// Unions flatten nested unions, deduplicate preserving first-occurrence order,
// compare equal regardless of order, and hash equal regardless of order:
//
//	int | str == str | int, hash(int | str) == hash(str | int)
//	(int | str | int).__args__ == (int, str)
//	(int | int) is int
//	repr(int | None) == 'int | None'
package pytypes

// UnionTypeType is types.UnionType (whose CPython 3.15 __name__ is "Union"
// and __module__ is "typing"). Its instances are PEP 604 unions such as
// int | str.
var UnionTypeType = NewTypeInModule("Union", "typing",
	"Represent a union type\n\nE.g. for int | str")

// UnionType is the runtime value of int | str and similar PEP 604 unions. It
// holds a deduplicated, flattened argument tuple in source order.
type UnionType struct {
	// Args are the union members in first-seen order, with None stored as
	// NoneType and nested unions flattened.
	Args Tuple
	// Parameters holds the type variables appearing in Args, including the
	// PEP 695 TypeVar/ParamSpec/TypeVarTuple objects created by phase 28.
	Parameters Tuple
}

// init installs UnionTypeType's constructor, __class_getitem__ and the
// read-only attributes. __name__/__qualname__/__module__ are served by
// M__getattribute__ on union instances instead of Type.Dict properties so
// that types.UnionType.__name__ still resolves through TypeType's property.
func init() {
	UnionTypeType.New = unionTypeNew
	UnionTypeType.Dict.Set("__class_getitem__",
		MustNewMethod("__class_getitem__", unionTypeClassGetItem, METH_CLASS,
			"Create a union containing the given types"))
}

// unionTypeNew implements calling types.UnionType(...). CPython 3.15
// disallows instantiation with "cannot create 'typing.Union' instances".
func unionTypeNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	return nil, ExceptionNewf(TypeError, "cannot create 'typing.Union' instances")
}

// unionTypeClassGetItem implements types.UnionType[...]. A tuple key
// contributes its elements; any other key is a single member. One unique
// member collapses to that member itself, an empty union raises TypeError
// "Cannot take a Union of no types.".
func unionTypeClassGetItem(self Object, args Tuple) (Object, error) {
	if _, ok := self.(*Type); !ok {
		return nil, ExceptionNewf(TypeError, "descriptor '__class_getitem__' requires a 'type' object but received a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "__class_getitem__() takes exactly one argument (%d given)", len(args))
	}
	if tuple, ok := args[0].(Tuple); ok {
		members := make([]Object, len(tuple))
		copy(members, tuple)
		return buildUnionChecked(members...)
	}
	return buildUnionChecked(args[0])
}

// Type of this object
func (u *UnionType) Type() *Type {
	return UnionTypeType
}

// M__repr__ returns CPython 3.15's "int | str" form using the typing type
// repr for each member (so NoneType prints "None" and aliases print list[int]).
func (u *UnionType) M__repr__() (Object, error) {
	text := ""
	for i, arg := range u.Args {
		if i > 0 {
			text += " | "
		}
		part, err := typingTypeRepr(arg)
		if err != nil {
			return nil, err
		}
		text += part
	}
	return String(text), nil
}

// M__str__ returns the same text as repr.
func (u *UnionType) M__str__() (Object, error) {
	return u.M__repr__()
}

// M__eq__ compares two unions as unordered sets of members, using Python ==
// for each member so a user class's __eq__ (and its errors) propagate as in
// CPython 3.15's unions_equal.
func (u *UnionType) M__eq__(other Object) (Object, error) {
	v, ok := other.(*UnionType)
	if !ok {
		return NotImplemented, nil
	}
	equal, err := unionsEqual(u, v)
	if err != nil {
		return nil, err
	}
	return NewBool(equal), nil
}

// M__ne__ is the negation of M__eq__ for two unions.
func (u *UnionType) M__ne__(other Object) (Object, error) {
	eq, err := u.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if eq == NotImplemented {
		return NotImplemented, nil
	}
	if eq == True {
		return False, nil
	}
	return True, nil
}

// unionsEqual reports whether a and b contain the same members ignoring
// order. Both are already deduplicated, so equal lengths plus every member of
// a found in b is enough.
func unionsEqual(a, b *UnionType) (bool, error) {
	if len(a.Args) != len(b.Args) {
		return false, nil
	}
	for _, x := range a.Args {
		found := false
		for _, y := range b.Args {
			eq, err := pyEqual(x, y)
			if err != nil {
				return false, err
			}
			if eq {
				found = true
				break
			}
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}

// M__hash__ hashes the union's members commutatively so equal unions in any
// order hash equal; CPython hashes the equivalent frozenset of members.
func (u *UnionType) M__hash__() (Object, error) {
	h, err := hashObject(u)
	if err != nil {
		return nil, err
	}
	return Int(h), nil
}

// M__call__ raises CPython 3.15's TypeError for calling a union instance.
func (u *UnionType) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return nil, ExceptionNewf(TypeError, "'typing.Union' object is not callable")
}

// M__getattribute__ serves the union instance's own attributes and reports
// CPython 3.15's "'typing.Union' object has no attribute ..." error. The
// class-level names stay off UnionTypeType.Dict so that
// types.UnionType.__name__ resolves through TypeType's __name__ property.
func (u *UnionType) M__getattribute__(name string) (Object, error) {
	switch name {
	case "__name__", "__qualname__":
		return String("Union"), nil
	case "__module__":
		return String("typing"), nil
	case "__origin__":
		return UnionTypeType, nil
	case "__args__":
		return u.Args, nil
	case "__parameters__":
		return u.Parameters, nil
	case "__class__":
		return UnionTypeType, nil
	case "__or__":
		return newBoundMethod("__or__", u.M__or__)
	case "__ror__":
		return newBoundMethod("__ror__", u.M__ror__)
	case "__getitem__":
		return newBoundMethod("__getitem__", u.M__getitem__)
	case "__mro_entries__":
		return newBoundMethod("__mro_entries__", func(bases Object) (Object, error) {
			text, err := ReprAsString(u)
			if err != nil {
				return nil, err
			}
			return nil, ExceptionNewf(TypeError, "Cannot subclass %s", text)
		})
	}
	return nil, ExceptionNewf(AttributeError, "'typing.Union' object has no attribute '%s'", name)
}

// M__getitem__ refuses subscription when the union has no type parameters and
// otherwise substitutes them into a new union. Measured CPython 3.15:
// (int | str)[int] raises TypeError "int | str is not a generic class".
func (u *UnionType) M__getitem__(key Object) (Object, error) {
	if len(u.Parameters) == 0 {
		text, err := ReprAsString(u)
		if err != nil {
			return nil, err
		}
		return nil, ExceptionNewf(TypeError, "%s is not a generic class", text)
	}
	newargs, err := substituteParameters(u, u.Args, u.Parameters, key)
	if err != nil {
		return nil, err
	}
	return buildUnionChecked(newargs...)
}

// M__or__ implements union | other. CPython's union_nb_or is the checked
// builder (typing._type_check runs for unknown members); gpython accepts
// arbitrary non-string members and None and flattens unions.
func (u *UnionType) M__or__(other Object) (Object, error) {
	return buildUnionChecked(u, other)
}

// M__ror__ implements other | union, putting other first.
func (u *UnionType) M__ror__(other Object) (Object, error) {
	return buildUnionChecked(other, u)
}

// M__or__ implements PEP 604's | for type objects. It mirrors CPython's
// unchecked _Py_union_type_or: a type unions with None, another type, a
// GenericAlias or a UnionType, and returns NotImplemented for anything else
// (so int | 'x' raises the standard TypeError for |).
func (ty *Type) M__or__(other Object) (Object, error) {
	// Only a class object participates in PEP 604 unions. An instance of a
	// Python class is also a *Type; an enum member's class __or__ (Flag)
	// must handle | instead of producing a typing.Union.
	if !ty.IsClass() {
		return NotImplemented, nil
	}
	return unionTypeOr(ty, other)
}

// M__ror__ implements the reflected | for type objects. The reflected type
// is placed first, so None | int and type.__ror__(int, None) both give
// "None | int".
func (ty *Type) M__ror__(other Object) (Object, error) {
	if !ty.IsClass() {
		return NotImplemented, nil
	}
	return unionTypeRor(ty, other)
}

// unionTypeOr is CPython's unchecked _Py_union_type_or for a left operand.
func unionTypeOr(a, b Object) (Object, error) {
	if !isUnionable(a) || !isUnionable(b) {
		return NotImplemented, nil
	}
	return buildUnionUnchecked(a, b)
}

// unionTypeRor is the reflected unchecked |: the right operand becomes first.
func unionTypeRor(a, b Object) (Object, error) {
	if !isUnionable(a) || !isUnionable(b) {
		return NotImplemented, nil
	}
	return buildUnionUnchecked(b, a)
}

// isUnionable reports whether obj can be a member of a PEP 604 union through
// |: None, a type, a GenericAlias, a UnionType or a sentinel (PEP 661).
func isUnionable(obj Object) bool {
	switch obj.(type) {
	case NoneType, *Type, *GenericAlias, *UnionType, *Sentinel, *TypeAliasType:
		return true
	}
	return typeParamCommonOf(obj) != nil
}

// buildUnionUnchecked builds a union without type-checking non-unionable
// members; used by type.__or__ and GenericAlias.__or__.
func buildUnionUnchecked(args ...Object) (Object, error) {
	return buildUnion(false, args...)
}

// buildUnionChecked builds a union like CPython's union_nb_or /
// types.UnionType[...]: None becomes NoneType, nested unions flatten,
// duplicates are dropped and arbitrary non-string objects are accepted (as
// typing._type_check does). Strings would become typing.ForwardRef in CPython
// 3.15; typing is phase 57, so a string member raises a documented TypeError
// instead.
func buildUnionChecked(args ...Object) (Object, error) {
	return buildUnion(true, args...)
}

// buildUnion flattens nested unions, converts None to NoneType and
// deduplicates using Python equality, preserving first-seen order. A single
// remaining member is returned itself, and an empty result raises CPython's
// "Cannot take a Union of no types.".
func buildUnion(checked bool, args ...Object) (Object, error) {
	flat := make([]Object, 0, len(args))
	var add func(Object) error
	add = func(obj Object) error {
		if _, ok := obj.(NoneType); ok {
			obj = NoneTypeType
		}
		if nested, ok := obj.(*UnionType); ok {
			for _, member := range nested.Args {
				if err := add(member); err != nil {
					return err
				}
			}
			return nil
		}
		if checked && !isUnionable(obj) {
			if s, isString := obj.(String); isString {
				if ForwardRefFactory == nil {
					return ExceptionNewf(TypeError, "Forward references in unions need the annotationlib module (phase 75 owns the full module)")
				}
				ref, err := ForwardRefFactory(string(s))
				if err != nil {
					return err
				}
				obj = ref
			}
		}
		for _, existing := range flat {
			eq, err := pyEqual(existing, obj)
			if err != nil {
				return err
			}
			if eq {
				return nil
			}
		}
		flat = append(flat, obj)
		return nil
	}
	for _, arg := range args {
		if err := add(arg); err != nil {
			return nil, err
		}
	}
	if len(flat) == 0 {
		return nil, ExceptionNewf(TypeError, "Cannot take a Union of no types.")
	}
	if len(flat) == 1 {
		return flat[0], nil
	}
	params, err := makeTypeParameters(Tuple(flat))
	if err != nil {
		return nil, err
	}
	return &UnionType{Args: Tuple(flat), Parameters: params}, nil
}

// Make sure the interfaces are satisfied.
var _ Object = (*UnionType)(nil)
var _ I__call__ = (*UnionType)(nil)
var _ I__getitem__ = (*UnionType)(nil)
var _ I__getattribute__ = (*UnionType)(nil)
var _ I__repr__ = (*UnionType)(nil)
var _ I__str__ = (*UnionType)(nil)
var _ I__eq__ = (*UnionType)(nil)
var _ I__ne__ = (*UnionType)(nil)
var _ I__hash__ = (*UnionType)(nil)
var _ I__or__ = (*UnionType)(nil)
var _ I__ror__ = (*UnionType)(nil)
var _ I__or__ = (*Type)(nil)
var _ I__ror__ = (*Type)(nil)
