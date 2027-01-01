// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sentinel: CPython 3.15's sentinel builtin type (PEP 661).
//
// The runtime behaviour follows the measurements of CPython 3.15.2 and
// 3.15.3: sentinel(name, /, *, repr=None) creates a unique object whose repr
// and str are the repr argument or the name, whose __name__ is the name,
// whose __module__ is the creating module, and which has no instance
// dictionary. Equality and hashing are by identity, truthiness is true,
// __reduce__ returns the name (the pickle global lookup form), copying returns
// the same object, and the type is not subclassable and is immutable.
//
// Deviations from CPython 3.15:
//   - The name argument must be a plain str, not a str subclass: gpython's
//     str subclass instances are not string values, so the CPython test that
//     preserves a str-subclass name object cannot be represented.
//   - __module__ is captured from the caller's globals by CallWithGlobals,
//     which the VM call path uses. Indirect calls through a builtin callback
//     such as map(sentinel, names) use the frame-less Call path and therefore
//     report None instead of the caller module.
//   - Direct calls through type.__call__ and sentinel.__new__ report None as
//     __module__ for the same reason (Type.New has no caller frame).
//   - __text_signature__ and __flags__ are not exposed on gpython types (all
//     builtin types share this gap), so the type reports neither.
//   - __sizeof__ returns the measured CPython 3.15 value 40; the Go struct
//     has a different in-memory size.
//   - __import__-based pickling is not implemented in gpython (pickle and the
//     copy module are absent), so only the measured __reduce__/__reduce_ex__
//     and __getstate__/__copy__/__deepcopy__ methods are provided.

package pytypes

import "sync/atomic"

// sentinelDoc is the sentinel type and instance doc string measured on
// CPython 3.15.2 and 3.15.3.
const sentinelDoc = "Create a unique sentinel object with the given name."

// SentinelType is the sentinel builtin type (PEP 661). It is not
// subclassable: its TPFLAGS_BASETYPE flag is clear, so creating a subclass
// raises CPython 3.15's "type 'sentinel' is not an acceptable base type"
// TypeError.
var SentinelType = NewType("sentinel", sentinelDoc)

// Sentinel is one unique marker object created by sentinel(name, repr=None).
// Two sentinels with the same name are distinct objects with different
// identity hashes.
type Sentinel struct {
	// name is the name argument, always a String. It is returned by
	// __name__ and, unless repr was given, by __repr__ and __str__.
	name Object
	// repr is the explicit repr/str text, or nil when the name is used.
	repr Object
	// module is the __module__ value captured at construction (usually the
	// creating module's __name__, or None when absent), or nil after the
	// attribute was deleted.
	module Object
	// hashID is the identity hash returned by __hash__.
	hashID int64
}

// nextSentinelHashID numbers sentinel instances for their identity hash.
var nextSentinelHashID int64

// sentinelNewHashID returns the next identity hash id.
func sentinelNewHashID() int64 {
	return atomic.AddInt64(&nextSentinelHashID, 1)
}

// init installs the sentinel constructor. The type stays without
// TPFLAGS_BASETYPE so a class statement cannot subclass it.
func init() {
	SentinelType.New = SentinelNew
}

// Type of this Sentinel object.
func (s *Sentinel) Type() *Type {
	return SentinelType
}

// SentinelNew implements sentinel(name, /, *, repr=None). The frame-less form
// reports __module__ None; the VM calls CallWithGlobals so a sentinel created
// by Python code records its creating module like CPython 3.15.
func SentinelNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	return sentinelNewWithGlobals(metatype, args, kwargs, StringDict{})
}

// CallWithGlobals calls fn with args and kwargs, supplying globals as the
// caller's globals dictionary to callables that record it: the sentinel
// constructor reads globals's __name__ into the new object's __module__. The
// VM calls it from its call path; Call is the frame-less fallback. It is
// exported because internal/vm is a separate package from pytypes.
func CallWithGlobals(fn Object, args Tuple, kwargs StringDict, globals StringDict) (Object, error) {
	if t, ok := fn.(*Type); ok && t == SentinelType {
		return sentinelNewWithGlobals(t, args, kwargs, globals)
	}
	if t, ok := fn.(*Type); ok {
		switch t {
		case TypeAliasTypeType:
			return typeAliasTypeNewWithGlobals(t, args, kwargs, globals)
		case TypeVarType, ParamSpecType, TypeVarTupleType:
			return typeParamNewWithGlobals(t, args, kwargs, globals)
		}
	}
	return Call(fn, args, kwargs)
}

// sentinelNewWithGlobals implements the constructor and records the caller
// module from globals. It reproduces CPython 3.15's argument checking order:
// the total argument count limit first, then the positional count, then
// keyword names, then the name type, then the repr type.
func sentinelNewWithGlobals(metatype *Type, args Tuple, kwargs StringDict, globals StringDict) (Object, error) {
	if metatype != nil && metatype != SentinelType {
		return nil, ExceptionNewf(TypeError, "sentinel.__new__(%s): %s is not a subtype of sentinel", metatype.Name, metatype.Name)
	}
	total := len(args) + kwargs.Len()
	if total > 2 {
		return nil, ExceptionNewf(TypeError, "sentinel() takes at most 2 arguments (%d given)", total)
	}
	if len(args) == 0 {
		return nil, ExceptionNewf(TypeError, "sentinel() takes exactly 1 positional argument (0 given)")
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "sentinel() takes exactly 1 positional argument (%d given)", len(args))
	}
	reprObj := Object(None)
	for _, item := range kwargs.Items() {
		if item.Key != "repr" {
			return nil, ExceptionNewf(TypeError, "sentinel() got an unexpected keyword argument '%s'", item.Key)
		}
		reprObj = item.Value
	}
	nameObj, ok := args[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "sentinel() argument 1 must be str, not %s", sentinelArgTypeName(args[0]))
	}
	var reprText Object
	if !isNoneObject(reprObj) {
		text, ok := reprObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "sentinel() argument 'repr' must be str or None, not %s", sentinelArgTypeName(reprObj))
		}
		reprText = text
	}
	module := Object(None)
	if name, ok := globals.Get("__name__"); ok {
		module = name
	}
	return &Sentinel{
		name:   nameObj,
		repr:   reprText,
		module: module,
		hashID: sentinelNewHashID(),
	}, nil
}

// sentinelArgTypeName reports obj's type name the way CPython 3.15 formats
// sentinel() argument errors, where None prints "None" rather than gpython's
// "NoneType".
func sentinelArgTypeName(obj Object) string {
	if isNoneObject(obj) {
		return "None"
	}
	return obj.Type().Name
}

// reprValue returns the object's repr/str text: the explicit repr when one
// was given, otherwise the name.
func (s *Sentinel) reprValue() (Object, error) {
	if s.repr != nil {
		return s.repr, nil
	}
	return s.name, nil
}

// M__repr__ returns the sentinel's name or custom repr text.
func (s *Sentinel) M__repr__() (Object, error) {
	return s.reprValue()
}

// M__str__ returns the same text as repr.
func (s *Sentinel) M__str__() (Object, error) {
	return s.reprValue()
}

// M__hash__ returns the sentinel's identity hash. Two sentinels are equal
// only by identity, so their hashes are distinct.
func (s *Sentinel) M__hash__() (Object, error) {
	return Int(s.hashID), nil
}

// M__eq__ returns True for the same sentinel and NotImplemented for every
// other operand, matching CPython 3.15's object.__eq__.
func (s *Sentinel) M__eq__(other Object) (Object, error) {
	if b, ok := other.(*Sentinel); ok && b == s {
		return True, nil
	}
	return NotImplemented, nil
}

// M__ne__ returns False for the same sentinel and NotImplemented for every
// other operand, matching CPython 3.15's object.__ne__.
func (s *Sentinel) M__ne__(other Object) (Object, error) {
	if b, ok := other.(*Sentinel); ok && b == s {
		return False, nil
	}
	return NotImplemented, nil
}

// sentinelIdentityCompare supplies the identity comparison CPython's == and
// != fall back to when both operands' __eq__/__ne__ return NotImplemented. It
// reports ok=false unless both operands are sentinels.
func sentinelIdentityCompare(a, b Object, negate bool) (Object, bool) {
	as, aok := a.(*Sentinel)
	bs, bok := b.(*Sentinel)
	if !aok || !bok {
		return nil, false
	}
	equal := as == bs
	if negate {
		equal = !equal
	}
	return NewBool(equal), true
}

// sentinelUnionable reports whether other is an operand CPython 3.15's
// sentinel.__or__/__ror__ accept in a typing.Union: another sentinel, a type,
// None, a GenericAlias, a UnionType or a TypeAliasType. Type variables return
// NotImplemented and their own __ror__/__or__ builds the union instead.
func sentinelUnionable(other Object) bool {
	switch other.(type) {
	case *Sentinel, *Type, NoneType, *GenericAlias, *UnionType, *TypeAliasType:
		return true
	}
	return false
}

// M__or__ implements sentinel | other as a typing.Union when other is a
// unionable operand; otherwise it returns NotImplemented so Python's
// reflected operand or TypeError applies.
func (s *Sentinel) M__or__(other Object) (Object, error) {
	if !sentinelUnionable(other) {
		return NotImplemented, nil
	}
	return buildUnionChecked(s, other)
}

// M__ror__ implements other | sentinel as a typing.Union, putting other
// first, when other is a unionable operand.
func (s *Sentinel) M__ror__(other Object) (Object, error) {
	if !sentinelUnionable(other) {
		return NotImplemented, nil
	}
	return buildUnionChecked(other, s)
}

// Make sure the interfaces are satisfied.
var (
	_ Object       = (*Sentinel)(nil)
	_ I__repr__    = (*Sentinel)(nil)
	_ I__str__     = (*Sentinel)(nil)
	_ I__hash__    = (*Sentinel)(nil)
	_ I__eq__      = (*Sentinel)(nil)
	_ I__ne__      = (*Sentinel)(nil)
	_ I__or__      = (*Sentinel)(nil)
	_ I__ror__     = (*Sentinel)(nil)
	_ I__format__  = (*Sentinel)(nil)
	_ I__setattr__ = (*Sentinel)(nil)
	_ I__delattr__ = (*Sentinel)(nil)
)
