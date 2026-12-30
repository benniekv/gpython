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
// evaluated __value__. The typing module itself is phase 57; a minimal shim
// in internal/stdlib/frozenimportlib/frozenimportlib.go exposes these constructors and NoDefault until
// then.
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
		return String("typing"), nil
	case "__bound__":
		if !c.supportsBound {
			return None, nil
		}
		return c.evaluateBound()
	case "__constraints__":
		if !c.supportsBound {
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
	return nil, ExceptionNewf(AttributeError, "'typing.%s' object has no attribute '%s'", c.typeName, name)
}

// init installs the constructors and attributes of the type parameter types
// and the type alias type.
func init() {
	TypeVarType.New = typeVarNew
	ParamSpecType.New = paramSpecNew
	TypeVarTupleType.New = typeVarTupleNew
	TypeAliasTypeType.New = typeAliasTypeNew
}

// parseStringArg extracts the name string from the first positional
// argument of a type parameter or type alias constructor.
func parseStringArg(name string, args Tuple) (string, error) {
	if len(args) == 0 {
		return "", ExceptionNewf(TypeError, "%s() missing required argument 'name' (pos 1)", name)
	}
	s, ok := args[0].(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "%s() argument 1 must be str, not %s", name, args[0].Type().Name)
	}
	return string(s), nil
}

// kwBool reads a boolean keyword argument from kwargs.
func kwBool(kwargs StringDict, name string) (bool, error) {
	obj, ok := kwargs.Get(name)
	if !ok {
		return false, nil
	}
	b, err := MakeBool(obj)
	if err != nil {
		return false, err
	}
	return b == True, nil
}

// rejectUnknownKwargs reports the first keyword not in allowed.
func rejectUnknownKwargs(funcName string, kwargs StringDict, allowed ...string) error {
	for _, item := range kwargs.Items() {
		found := false
		for _, a := range allowed {
			if item.Key == a {
				found = true
				break
			}
		}
		if !found {
			return ExceptionNewf(TypeError, "%s() got an unexpected keyword argument '%s'", funcName, item.Key)
		}
	}
	return nil
}

// typeVarNew implements typing.TypeVar(name, *constraints, bound=None,
// covariant=False, contravariant=False, infer_variance=False,
// default=NoDefault).
func typeVarNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	name, err := parseStringArg("TypeVar", args)
	if err != nil {
		return nil, err
	}
	if err := rejectUnknownKwargs("TypeVar", kwargs, "bound", "covariant", "contravariant", "infer_variance", "default"); err != nil {
		return nil, err
	}
	covariant, err := kwBool(kwargs, "covariant")
	if err != nil {
		return nil, err
	}
	contravariant, err := kwBool(kwargs, "contravariant")
	if err != nil {
		return nil, err
	}
	if covariant && contravariant {
		return nil, ExceptionNewf(TypeError, "TypeVar cannot be both covariant and contravariant")
	}
	infer, err := kwBool(kwargs, "infer_variance")
	if err != nil {
		return nil, err
	}
	var constraints Tuple
	if len(args) > 1 {
		constraints = append(Tuple{}, args[1:]...)
	}
	if len(constraints) == 1 {
		return nil, ExceptionNewf(TypeError, "A single constraint is not allowed")
	}
	var bound Object = None
	hasBound := false
	if obj, ok := kwargs.Get("bound"); ok && obj != None {
		if len(constraints) > 0 {
			return nil, ExceptionNewf(TypeError, "Constraints cannot be combined with bound=...")
		}
		bound = obj
		hasBound = true
	}
	v := &TypeVar{typeParamCommon: typeParamCommon{
		Name:          name,
		typeName:      "TypeVar",
		InferVariance: infer,
		Covariant:     covariant,
		Contravariant: contravariant,
		boundDone:     true,
		boundVal:      bound,
		constraints:   constraints,
		hashID:        newTypeObjectHashID(),
		supportsBound: true,
	}}
	_ = hasBound
	if obj, ok := kwargs.Get("default"); ok && obj != NoDefault {
		v.hasDefault = true
		v.defaultDone = true
		v.defaultVal = obj
	}
	return v, nil
}

// paramSpecNew implements typing.ParamSpec(name, *, bound=None,
// covariant=False, contravariant=False, infer_variance=False,
// default=NoDefault).
func paramSpecNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	name, err := parseStringArg("ParamSpec", args)
	if err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "ParamSpec() takes at most 1 positional argument (%d given)", len(args))
	}
	if err := rejectUnknownKwargs("ParamSpec", kwargs, "bound", "covariant", "contravariant", "infer_variance", "default"); err != nil {
		return nil, err
	}
	covariant, err := kwBool(kwargs, "covariant")
	if err != nil {
		return nil, err
	}
	contravariant, err := kwBool(kwargs, "contravariant")
	if err != nil {
		return nil, err
	}
	if covariant && contravariant {
		return nil, ExceptionNewf(TypeError, "ParamSpec cannot be both covariant and contravariant")
	}
	infer, err := kwBool(kwargs, "infer_variance")
	if err != nil {
		return nil, err
	}
	v := &ParamSpec{typeParamCommon: typeParamCommon{
		Name:          name,
		typeName:      "ParamSpec",
		InferVariance: infer,
		Covariant:     covariant,
		Contravariant: contravariant,
		boundDone:     true,
		hashID:        newTypeObjectHashID(),
		supportsBound: false,
	}}
	if obj, ok := kwargs.Get("default"); ok && obj != NoDefault {
		v.hasDefault = true
		v.defaultDone = true
		v.defaultVal = obj
	}
	return v, nil
}

// typeVarTupleNew implements typing.TypeVarTuple(name, *,
// covariant=False, contravariant=False, infer_variance=False,
// default=NoDefault).
func typeVarTupleNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	name, err := parseStringArg("TypeVarTuple", args)
	if err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "TypeVarTuple() takes at most 1 positional argument (%d given)", len(args))
	}
	if err := rejectUnknownKwargs("TypeVarTuple", kwargs, "covariant", "contravariant", "infer_variance", "default"); err != nil {
		return nil, err
	}
	covariant, err := kwBool(kwargs, "covariant")
	if err != nil {
		return nil, err
	}
	contravariant, err := kwBool(kwargs, "contravariant")
	if err != nil {
		return nil, err
	}
	if covariant && contravariant {
		return nil, ExceptionNewf(TypeError, "TypeVarTuple cannot be both covariant and contravariant")
	}
	infer, err := kwBool(kwargs, "infer_variance")
	if err != nil {
		return nil, err
	}
	v := &TypeVarTuple{typeParamCommon: typeParamCommon{
		Name:          name,
		typeName:      "TypeVarTuple",
		InferVariance: infer,
		Covariant:     covariant,
		Contravariant: contravariant,
		boundDone:     true,
		hashID:        newTypeObjectHashID(),
		supportsBound: false,
	}}
	if obj, ok := kwargs.Get("default"); ok && obj != NoDefault {
		v.hasDefault = true
		v.defaultDone = true
		v.defaultVal = obj
	}
	return v, nil
}

// NewTypeParam creates a PEP 695 type parameter for the compiler's
// BUILD_TYPE_PARAM opcode. kind is one of TypeParamKindTypeVar,
// TypeParamKindTypeVarTuple or TypeParamKindParamSpec. bound and def are the
// optional lazy thunks (callables with no arguments) for __bound__ and
// __default__; nil means absent. The created parameter has inference of
// variance (__infer_variance__ True), as CPython 3.15 reports for PEP 695
// parameters.
func NewTypeParam(kind int, name string, bound, def Object) (Object, error) {
	c := typeParamCommon{
		Name:          name,
		BoundThunk:    bound,
		DefaultThunk:  def,
		InferVariance: true,
		boundDone:     bound == nil,
		hashID:        newTypeObjectHashID(),
		hasDefault:    def != nil,
		supportsBound: kind == TypeParamKindTypeVar,
	}
	switch kind {
	case TypeParamKindTypeVar:
		c.typeName = "TypeVar"
		return &TypeVar{typeParamCommon: c}, nil
	case TypeParamKindTypeVarTuple:
		c.typeName = "TypeVarTuple"
		return &TypeVarTuple{typeParamCommon: c}, nil
	case TypeParamKindParamSpec:
		c.typeName = "ParamSpec"
		return &ParamSpec{typeParamCommon: c}, nil
	default:
		return nil, ExceptionNewf(SystemError, "bad type parameter kind %d", kind)
	}
}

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
// type_params=(), qualname=None). Deviation: the direct constructor reports
// __module__ None because gpython's Type.New has no caller-frame access;
// PEP 695 aliases created by the type statement carry their defining module.
func typeAliasTypeNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	name, err := parseStringArg("TypeAliasType", args)
	if err != nil {
		return nil, err
	}
	valueObj, ok := kwargs.Get("value")
	if !ok {
		if len(args) < 2 {
			return nil, ExceptionNewf(TypeError, "TypeAliasType() missing required argument 'value' (pos 2)")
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
