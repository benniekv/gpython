// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Caller-module binding for the direct typing constructors.
//
// CPython 3.15 sets the __module__ of typing.TypeAliasType, TypeVar,
// ParamSpec and TypeVarTuple constructed through typing to the calling
// frame's __name__. The Go leaf types have no frame access, so the VM's
// CallWithGlobals path (already used for sentinel) passes the caller globals
// to these constructor helpers.

package pytypes

// callerModule returns the __name__ string of globals, or the empty string
// when it is missing or not a string.
func callerModule(globals StringDict) string {
	if moduleName, ok := globals.Get("__name__"); ok {
		if name, ok := moduleName.(String); ok {
			return string(name)
		}
	}
	return ""
}

// typeAliasTypeNewWithGlobals implements typing.TypeAliasType(name, value,
// *, type_params=(), qualname=None) with the caller's globals so __module__
// records the defining module like CPython 3.15. A missing or non-string
// __name__ leaves the module None, matching a dynamically created namespace.
func typeAliasTypeNewWithGlobals(metatype *Type, args Tuple, kwargs StringDict, globals StringDict) (Object, error) {
	obj, err := typeAliasTypeNew(metatype, args, kwargs)
	if err != nil {
		return nil, err
	}
	if moduleName, ok := globals.Get("__name__"); ok {
		if name, ok := moduleName.(String); ok {
			obj.(*TypeAliasType).Module = name
		}
	}
	return obj, nil
}

// typeParamNewWithGlobals implements one of typing.TypeVar, ParamSpec or
// TypeVarTuple with the caller's globals so __module__ is the calling
// module's __name__ like CPython 3.15. The PEP 695 compiler path calls
// NewTypeParam instead and keeps the "typing" default.
func typeParamNewWithGlobals(metatype *Type, args Tuple, kwargs StringDict, globals StringDict) (Object, error) {
	var obj Object
	var err error
	switch metatype {
	case TypeVarType:
		obj, err = typeVarNew(metatype, args, kwargs)
	case ParamSpecType:
		obj, err = paramSpecNew(metatype, args, kwargs)
	case TypeVarTupleType:
		obj, err = typeVarTupleNew(metatype, args, kwargs)
	default:
		return nil, ExceptionNewf(SystemError, "unexpected type parameter metatype %s", metatype.Name)
	}
	if err != nil {
		return nil, err
	}
	if module := callerModule(globals); module != "" {
		typeParamCommonOf(obj).Module = module
	}
	return obj, nil
}
