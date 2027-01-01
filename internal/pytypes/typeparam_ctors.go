// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Constructors of the PEP 695 type parameter objects and the compiler
// helper that builds a type parameter from a PEP 695 type parameter node.

package pytypes

// parseStringArg extracts the name string from the first positional
// argument of a type parameter or type alias constructor.
func parseStringArg(name string, args Tuple) (string, error) {
	if len(args) == 0 {
		return "", ExceptionNewf(TypeError, "%s() missing required argument 'name' (pos 1)", name)
	}
	s, ok := args[0].(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "%s() argument 'name' must be str, not %s", name, args[0].Type().Name)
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
	name, err := parseStringArg("typevar", args)
	if err != nil {
		return nil, err
	}
	if err := rejectUnknownKwargs("typevar", kwargs, "bound", "covariant", "contravariant", "infer_variance", "default"); err != nil {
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
		return nil, ExceptionNewf(ValueError, "Bivariant types are not supported.")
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
	v.owner = v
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
	name, err := parseStringArg("paramspec", args)
	if err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "paramspec() takes exactly 1 positional argument (%d given)", len(args))
	}
	if err := rejectUnknownKwargs("paramspec", kwargs, "bound", "covariant", "contravariant", "infer_variance", "default"); err != nil {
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
		return nil, ExceptionNewf(ValueError, "Bivariant types are not supported.")
	}
	infer, err := kwBool(kwargs, "infer_variance")
	if err != nil {
		return nil, err
	}
	var bound Object = None
	if obj, ok := kwargs.Get("bound"); ok && obj != None {
		bound = obj
	}
	v := &ParamSpec{typeParamCommon: typeParamCommon{
		Name:          name,
		typeName:      "ParamSpec",
		InferVariance: infer,
		Covariant:     covariant,
		Contravariant: contravariant,
		boundDone:     true,
		boundVal:      bound,
		hashID:        newTypeObjectHashID(),
		supportsBound: false,
	}}
	if obj, ok := kwargs.Get("default"); ok && obj != NoDefault {
		v.hasDefault = true
		v.defaultDone = true
		v.defaultVal = obj
	}
	v.owner = v
	return v, nil
}

// typeVarTupleNew implements typing.TypeVarTuple(name, *,
// covariant=False, contravariant=False, infer_variance=False,
// default=NoDefault).
func typeVarTupleNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	name, err := parseStringArg("typevartuple", args)
	if err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "typevartuple() takes exactly 1 positional argument (%d given)", len(args))
	}
	if err := rejectUnknownKwargs("typevartuple", kwargs, "covariant", "contravariant", "infer_variance", "default"); err != nil {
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
		return nil, ExceptionNewf(ValueError, "Bivariant types are not supported.")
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
	v.owner = v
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
		v := &TypeVar{typeParamCommon: c}
		v.owner = v
		return v, nil
	case TypeParamKindTypeVarTuple:
		c.typeName = "TypeVarTuple"
		v := &TypeVarTuple{typeParamCommon: c}
		v.owner = v
		return v, nil
	case TypeParamKindParamSpec:
		c.typeName = "ParamSpec"
		v := &ParamSpec{typeParamCommon: c}
		v.owner = v
		return v, nil
	default:
		return nil, ExceptionNewf(SystemError, "bad type parameter kind %d", kind)
	}
}
