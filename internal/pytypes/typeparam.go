// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 695 type parameters and type aliases.
//
// CPython 3.15.2 and 3.15.3 expose the runtime objects created by PEP 695
// under the typing module:
//
//	type(T).__name__ == 'TypeVar'        type(T).__module__ == 'typing'
//	type(Ts).__name__ == 'TypeVarTuple'  type(Ts).__module__ == 'typing'
//	type(P).__name__ == 'ParamSpec'      type(P).__module__ == 'typing'
//	type(X).__name__ == 'TypeAliasType'  type(X).__module__ == 'typing'
//
// They implement the measured attribute surface: TypeVar/ParamSpec/
// TypeVarTuple have __name__, __bound__ (None for ParamSpec and
// TypeVarTuple), __default__ (typing.NoDefault when absent),
// __covariant__, __contravariant__, __infer_variance__ and has_default();
// TypeVar additionally has __constraints__; TypeAliasType has __name__,
// __qualname__, __module__, __type_params__, __parameters__ and the lazily
// evaluated __value__. The typing module in internal/stdlib/typing and the
// carried Lib/typing.py consume these objects.
//
// CPython 3.15 reports __module__ as the calling frame's __name__ for a
// type parameter created by typing.TypeVar/ParamSpec/TypeVarTuple, while a
// PEP 695 parameter created by the compiler reports "typing"; Module empty
// means the "typing" default used by PEP 695 and direct Go construction.
package pytypes

import (
	"sync/atomic"
)

// TypeAliasTypeType is typing.TypeAliasType.
var TypeAliasTypeType = NewTypeInModule("TypeAliasType", "typing",
	"Type alias.\n\nType alias objects are created by the type statement or by TypeAliasType(). Their value is evaluated lazily on first access to __value__.")

// TypeVarType is typing.TypeVar.
var TypeVarType = NewTypeInModule("TypeVar", "typing",
	"Type variable.")

// ParamSpecType is typing.ParamSpec.
var ParamSpecType = NewTypeInModule("ParamSpec", "typing",
	"Parameter specification variable.")

// TypeVarTupleType is typing.TypeVarTuple.
var TypeVarTupleType = NewTypeInModule("TypeVarTuple", "typing",
	"Type variable tuple.")

// NoDefaultType is the type of typing.NoDefault. CPython reports its
// __module__ as builtins and its __name__ as NoDefaultType.
var NoDefaultType = NewType("NoDefaultType", "NoDefaultType")

// noDefaultObject is the singleton typing.NoDefault sentinel.
type noDefaultObject struct{}

// NoDefault is typing.NoDefault, the sentinel __default__ reports when a
// type parameter has no default value.
var NoDefault Object = noDefaultObject{}

// Type of this object
func (noDefaultObject) Type() *Type { return NoDefaultType }

// M__repr__ returns CPython 3.15's repr "typing.NoDefault".
func (noDefaultObject) M__repr__() (Object, error) { return String("typing.NoDefault"), nil }

// M__str__ returns the same text as repr.
func (noDefaultObject) M__str__() (Object, error) { return String("typing.NoDefault"), nil }

// The type parameter kinds accepted by NewTypeParam, one for each PEP 695
// parameter syntax.
const (
	// TypeParamKindTypeVar is a plain type variable `T` (typing.TypeVar).
	TypeParamKindTypeVar = iota
	// TypeParamKindTypeVarTuple is a variadic `*Ts` (typing.TypeVarTuple).
	TypeParamKindTypeVarTuple
	// TypeParamKindParamSpec is a `**P` (typing.ParamSpec).
	TypeParamKindParamSpec
)

// typeParamCommon holds the state shared by TypeVar, ParamSpec and
// TypeVarTuple. BoundThunk and DefaultThunk are callables evaluated on first
// access to __bound__/__constraints__ and __default__; successful results are
// cached, errors are not, matching CPython 3.15.2's measured behaviour.
type typeParamCommon struct {
	Name          string
	typeName      string
	Module        string
	owner         Object
	BoundThunk    Object
	DefaultThunk  Object
	InferVariance bool
	Covariant     bool
	Contravariant bool
	boundDone     bool
	boundVal      Object
	constraints   Tuple
	hasDefault    bool
	defaultDone   bool
	defaultVal    Object
	hashID        int64
	supportsBound bool
}

// nextTypeObjectHashID numbers type parameter and type alias objects for
// their identity hash.
var nextTypeObjectHashID int64

// newTypeObjectHashID returns the next identity-hash id.
func newTypeObjectHashID() int64 {
	return atomic.AddInt64(&nextTypeObjectHashID, 1)
}

// typeParamCommonOf returns the shared state behind a type parameter object,
// or nil when obj is not a TypeVar, ParamSpec or TypeVarTuple.
func typeParamCommonOf(obj Object) *typeParamCommon {
	switch v := obj.(type) {
	case *TypeVar:
		return &v.typeParamCommon
	case *ParamSpec:
		return &v.typeParamCommon
	case *TypeVarTuple:
		return &v.typeParamCommon
	}
	return nil
}

// repr returns the type parameter's repr: Var, ~Var, +Var or -Var.
func (c *typeParamCommon) repr() string {
	prefix := ""
	switch {
	case c.Covariant:
		prefix = "+"
	case c.Contravariant:
		prefix = "-"
	case !c.InferVariance:
		prefix = "~"
	}
	return prefix + c.Name
}

// M__repr__ implements repr(T) for the type parameter objects.
func (c *typeParamCommon) M__repr__() (Object, error) {
	return String(c.repr()), nil
}

// M__str__ returns the same text as repr.
func (c *typeParamCommon) M__str__() (Object, error) {
	return String(c.repr()), nil
}

// M__eq__ compares type parameters by identity, as CPython does.
func (c *typeParamCommon) M__eq__(other Object) (Object, error) {
	o := typeParamCommonOf(other)
	if o != nil && o == c {
		return True, nil
	}
	return False, nil
}

// M__ne__ is the negation of identity equality.
func (c *typeParamCommon) M__ne__(other Object) (Object, error) {
	o := typeParamCommonOf(other)
	if o != nil && o == c {
		return False, nil
	}
	return True, nil
}

// M__hash__ returns an identity-based hash.
func (c *typeParamCommon) M__hash__() (Object, error) {
	return Int(c.hashID), nil
}

// M__reduce__ returns the parameter name, matching CPython 3.15.
func (c *typeParamCommon) M__reduce__() (Object, error) {
	return String(c.Name), nil
}

// evaluateBound resolves the lazy bound or constraints expression once and
// returns the __bound__ value (None for constraints or no bound).
func (c *typeParamCommon) evaluateBound() (Object, error) {
	if !c.boundDone {
		res, err := Call(c.BoundThunk, nil, StringDict{})
		if err != nil {
			return nil, err
		}
		c.boundDone = true
		if tup, ok := res.(Tuple); ok {
			c.constraints = tup
			c.boundVal = None
		} else {
			c.boundVal = res
		}
	}
	if c.boundVal == nil {
		return None, nil
	}
	return c.boundVal, nil
}

// constraintsTuple returns the __constraints__ tuple after evaluating any
// lazy bound expression.
func (c *typeParamCommon) constraintsTuple() (Tuple, error) {
	if !c.boundDone {
		if _, err := c.evaluateBound(); err != nil {
			return nil, err
		}
	}
	if c.constraints == nil {
		return Tuple{}, nil
	}
	return c.constraints, nil
}

// evaluateDefault resolves the lazy default expression once and returns the
// __default__ value; NoDefault when the parameter has no default.
func (c *typeParamCommon) evaluateDefault() (Object, error) {
	if !c.hasDefault {
		return NoDefault, nil
	}
	if !c.defaultDone {
		res, err := Call(c.DefaultThunk, nil, StringDict{})
		if err != nil {
			return nil, err
		}
		c.defaultVal = res
		c.defaultDone = true
	}
	if c.defaultVal == nil {
		return NoDefault, nil
	}
	return c.defaultVal, nil
}

// TypeVar is a PEP 695 type variable (typing.TypeVar).
type TypeVar struct {
	typeParamCommon
}

// Type of this object
func (v *TypeVar) Type() *Type { return TypeVarType }

// M__or__ implements T | other using the unchecked union builder.
func (v *TypeVar) M__or__(other Object) (Object, error) { return unionTypeOr(v, other) }

// M__ror__ implements other | T.
func (v *TypeVar) M__ror__(other Object) (Object, error) { return unionTypeRor(v, other) }

// ParamSpec is a PEP 695 parameter specification variable (typing.ParamSpec).
type ParamSpec struct {
	typeParamCommon
}

// Type of this object
func (v *ParamSpec) Type() *Type { return ParamSpecType }

// M__or__ implements P | other using the unchecked union builder.
func (v *ParamSpec) M__or__(other Object) (Object, error) { return unionTypeOr(v, other) }

// M__ror__ implements other | P.
func (v *ParamSpec) M__ror__(other Object) (Object, error) { return unionTypeRor(v, other) }

// TypeVarTuple is a PEP 695 variadic type parameter (typing.TypeVarTuple).
type TypeVarTuple struct {
	typeParamCommon
}

// Type of this object
func (v *TypeVarTuple) Type() *Type { return TypeVarTupleType }

// M__or__ implements Ts | other using the unchecked union builder.
func (v *TypeVarTuple) M__or__(other Object) (Object, error) { return unionTypeOr(v, other) }

// M__ror__ implements other | Ts.
func (v *TypeVarTuple) M__ror__(other Object) (Object, error) { return unionTypeRor(v, other) }

// M__getattribute__ serves the type parameter instance attributes. The
// attributes live on the Go type rather than in Type.Dict so that
// type(T).__name__ still resolves through TypeType's __name__ property (the
// same reason GenericAlias uses M__getattribute__).
func (c *typeParamCommon) M__getattribute__(name string) (Object, error) {
	switch name {
	case "__name__":
		return String(c.Name), nil
	case "__module__":
		if c.Module != "" {
			return String(c.Module), nil
		}
		return String("typing"), nil
	case "__bound__":
		if c.typeName == "TypeVarTuple" {
			return None, nil
		}
		if c.typeName == "ParamSpec" {
			// A direct ParamSpec(bound=...) stores the bound in boundVal.
			// PEP 695 cannot spell a ParamSpec bound; an ignored bound thunk
			// still reports None, matching the phase 28 contract.
			if c.boundVal == nil || isNoneObject(c.boundVal) {
				return None, nil
			}
			return c.boundVal, nil
		}
		return c.evaluateBound()
	case "__constraints__":
		if c.typeName != "TypeVar" {
			return nil, ExceptionNewf(AttributeError, "'typing.%s' object has no attribute '__constraints__'", c.typeName)
		}
		tup, err := c.constraintsTuple()
		if err != nil {
			return nil, err
		}
		return tup, nil
	case "__default__":
		return c.evaluateDefault()
	case "__covariant__":
		return NewBool(c.Covariant), nil
	case "__contravariant__":
		return NewBool(c.Contravariant), nil
	case "__infer_variance__":
		return NewBool(c.InferVariance), nil
	case "__class__":
		switch c.typeName {
		case "TypeVar":
			return TypeVarType, nil
		case "ParamSpec":
			return ParamSpecType, nil
		case "TypeVarTuple":
			return TypeVarTupleType, nil
		}
	case "__repr__":
		return newBoundMethod("__repr__", c.M__repr__)
	case "__str__":
		return newBoundMethod("__str__", c.M__str__)
	case "__eq__":
		return newBoundMethod("__eq__", c.M__eq__)
	case "__ne__":
		return newBoundMethod("__ne__", c.M__ne__)
	case "__hash__":
		return newBoundMethod("__hash__", c.M__hash__)
	case "__reduce__":
		return newBoundMethod("__reduce__", c.M__reduce__)
	case "has_default":
		return newBoundMethod("has_default", func(args Tuple) (Object, error) {
			if len(args) != 0 {
				return nil, ExceptionNewf(TypeError, "has_default() takes no arguments")
			}
			return NewBool(c.hasDefault), nil
		})
	}
	if res, ok, err := c.typeParamExtraAttr(name); ok {
		return res, err
	}
	return nil, ExceptionNewf(AttributeError, "'typing.%s' object has no attribute '%s'", c.typeName, name)
}

// init installs the constructors and attributes of the type parameter types
// and the type alias type.
func init() {
	TypeVarType.New = typeVarNew
	ParamSpecType.New = paramSpecNew
	TypeVarTupleType.New = typeVarTupleNew
	TypeAliasTypeType.New = typeAliasTypeNew
	// CPython 3.15 exposes the evaluator and accessor names in dir() of the
	// type parameter objects and classes; the actual values are computed by
	// M__getattribute__ / M__getattr__ so they are not stored in Type.Dict.
	for _, name := range []string{"evaluate_bound", "evaluate_constraints", "evaluate_default", "has_default"} {
		TypeVarType.Dict.Set(name, typeParamTypeMember(name))
	}
	for _, name := range []string{"args", "kwargs", "evaluate_default", "has_default"} {
		ParamSpecType.Dict.Set(name, typeParamTypeMember(name))
	}
	for _, name := range []string{"evaluate_default", "has_default"} {
		TypeVarTupleType.Dict.Set(name, typeParamTypeMember(name))
	}
	TypeAliasTypeType.Dict.Set("evaluate_value", typeParamTypeMember("evaluate_value"))
}
