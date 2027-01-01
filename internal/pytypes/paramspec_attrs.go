// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Attribute surfaces of the type parameter and type alias objects plus
// ParamSpecArgs/ParamSpecKwargs comparison methods.

package pytypes

import "strings"

// typeParamExtraAttr serves the typing method surface shared by TypeVar,
// ParamSpec and TypeVarTuple.
func (c *typeParamCommon) typeParamExtraAttr(name string) (Object, bool, error) {
	switch name {
	case "__typing_subst__":
		switch c.typeName {
		case "TypeVar":
			obj, err := newBoundMethod("__typing_subst__", func(args Tuple) (Object, error) {
				if len(args) != 1 {
					return nil, ExceptionNewf(TypeError, "__typing_subst__() takes exactly one argument (%d given)", len(args))
				}
				return c.typeVarTypingSubst(c.owner, args[0])
			})
			return obj, true, err
		case "ParamSpec":
			obj, err := newBoundMethod("__typing_subst__", func(args Tuple) (Object, error) {
				if len(args) != 1 {
					return nil, ExceptionNewf(TypeError, "__typing_subst__() takes exactly one argument (%d given)", len(args))
				}
				return paramSpecTypingSubst(c.owner, args[0])
			})
			return obj, true, err
		case "TypeVarTuple":
			obj, err := newBoundMethod("__typing_subst__", func(args Tuple) (Object, error) {
				if len(args) != 1 {
					return nil, ExceptionNewf(TypeError, "__typing_subst__() takes exactly one argument (%d given)", len(args))
				}
				return typeVarTupleSubst(args[0])
			})
			return obj, true, err
		}
	case "__typing_prepare_subst__":
		obj, err := newBoundMethod("__typing_prepare_subst__", func(args Tuple) (Object, error) {
			if len(args) != 2 {
				return nil, ExceptionNewf(TypeError, "__typing_prepare_subst__() takes exactly two arguments (%d given)", len(args))
			}
			alias := args[0]
			switch c.typeName {
			case "TypeVar":
				return typeVarPrepareSubst(c.owner, alias, args[1])
			case "ParamSpec":
				if typingHooks.ParamSpecPrepareSubst != nil {
					return typingHooks.ParamSpecPrepareSubst(c.owner, alias, args[1])
				}
				substArgs, ok := args[1].(Tuple)
				if !ok {
					return nil, ExceptionNewf(TypeError, "arguments must be a tuple")
				}
				if p, ok := c.owner.(*ParamSpec); ok {
					return paramSpecPrepareSubst(p, alias, substArgs)
				}
			case "TypeVarTuple":
				if typingHooks.TypeVarTuplePrepareSubst != nil {
					return typingHooks.TypeVarTuplePrepareSubst(c.owner, alias, args[1])
				}
				substArgs, ok := args[1].(Tuple)
				if !ok {
					return nil, ExceptionNewf(TypeError, "arguments must be a tuple")
				}
				if tvt, ok := c.owner.(*TypeVarTuple); ok {
					return typeVarTuplePrepareSubst(tvt, alias, substArgs)
				}
			}
			if substArgs, ok := args[1].(Tuple); ok {
				return substArgs, nil
			}
			return args[1], nil
		})
		return obj, true, err
	case "__mro_entries__":
		obj, err := newBoundMethod("__mro_entries__", func(args Tuple) (Object, error) {
			return nil, ExceptionNewf(TypeError, "Cannot subclass an instance of %s", c.typeName)
		})
		return obj, true, err
	case "__iter__":
		if c.typeName != "TypeVarTuple" {
			break
		}
		obj, err := newBoundMethod("__iter__", func() (Object, error) {
			return unpackIter(c.owner)
		})
		return obj, true, err
	case "evaluate_bound":
		if c.typeName != "TypeVar" {
			break
		}
		if c.boundDone && (c.boundVal == nil || isNoneObject(c.boundVal)) {
			return None, true, nil
		}
		if len(c.constraints) > 0 || (!c.boundDone && c.BoundThunk == nil) {
			return None, true, nil
		}
		obj, err := constEvaluatorMethod("evaluate_bound", func() (Object, error) {
			return c.evaluateBound()
		})
		return obj, true, err
	case "evaluate_default":
		obj, err := constEvaluatorMethod("evaluate_default", func() (Object, error) {
			return c.evaluateDefault()
		})
		return obj, true, err
	case "evaluate_constraints":
		if c.typeName != "TypeVar" {
			break
		}
		if len(c.constraints) == 0 && (c.boundDone || c.BoundThunk == nil) {
			return None, true, nil
		}
		obj, err := constEvaluatorMethod("evaluate_constraints", func() (Object, error) {
			return c.constraintsTuple()
		})
		return obj, true, err
	case "args":
		if c.typeName == "ParamSpec" {
			if p, ok := c.owner.(*ParamSpec); ok {
				return NewParamSpecArgs(p), true, nil
			}
		}
	case "kwargs":
		if c.typeName == "ParamSpec" {
			if p, ok := c.owner.(*ParamSpec); ok {
				return NewParamSpecKwargs(p), true, nil
			}
		}
	}
	return nil, false, nil
}

// typeAliasExtraAttr serves the TypeAliasType attributes that CPython 3.15's
// C _typing object provides beyond the phase 28 surface.
func (a *TypeAliasType) typeAliasExtraAttr(name string) (Object, bool, error) {
	switch name {
	case "evaluate_value":
		obj, err := newBoundMethod("evaluate_value", func(args Tuple) (Object, error) {
			format, err := constEvaluatorFormat(args)
			if err != nil {
				return nil, err
			}
			value, err := a.evaluateValue()
			if err != nil {
				return nil, err
			}
			if _, isConst := a.valueThunk.(constantThunk); isConst {
				return constEvaluatorResult(format, value), nil
			}
			if format >= 3 {
				return nil, ExceptionNewf(NotImplementedError, "")
			}
			return value, nil
		})
		return obj, true, err
	case "__iter__":
		obj, err := newBoundMethod("__iter__", func() (Object, error) {
			return unpackIter(a)
		})
		return obj, true, err
	case "__or__":
		obj, err := newBoundMethod("__or__", func(other Object) (Object, error) {
			return unionTypeOr(a, other)
		})
		return obj, true, err
	case "__ror__":
		obj, err := newBoundMethod("__ror__", func(other Object) (Object, error) {
			return unionTypeRor(a, other)
		})
		return obj, true, err
	case "__reduce__":
		obj, err := newBoundMethod("__reduce__", func(args Tuple) (Object, error) {
			return nil, ExceptionNewf(TypeError, "cannot pickle 'typing.TypeAliasType' object")
		})
		return obj, true, err
	}
	return nil, false, nil
}

// typeParamTypeMember returns a method stored in Type.Dict so dir() of a
// type parameter object and its type exposes the CPython 3.15 evaluator and
// accessor names. Instance access is served by M__getattribute__; this method
// delegates a direct unbound call to the instance attribute.
func typeParamTypeMember(name string) *Method {
	return MustNewMethod(name, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if self == nil || isNoneObject(self) {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' needs an argument", name)
		}
		attr, err := GetAttrString(self, name)
		if err != nil {
			return nil, err
		}
		return Call(attr, args, kwargs)
	}, 0, "")
}

// constEvaluatorFormat extracts the annotation format argument of a
// constevaluator call, matching CPython 3.15's message when the argument is
// missing.
func constEvaluatorFormat(args Tuple) (int, error) {
	if len(args) != 1 {
		return 0, ExceptionNewf(TypeError, "constevaluator.__call__() takes exactly 1 argument (%d given)", len(args))
	}
	format, err := MakeGoInt(args[0])
	if err != nil {
		return 0, err
	}
	return format, nil
}

// constEvaluatorResult returns value for annotation formats 0-3 and the
// type_repr string of value for the STRING format (4), like CPython 3.15's
// constevaluator objects.
func constEvaluatorResult(format int, value Object) Object {
	if format == 4 {
		return String(constEvaluatorString(value))
	}
	return value
}

// constEvaluatorString stringifies a constevaluator result the way
// annotationlib.type_repr does for the STRING format.
func constEvaluatorString(value Object) string {
	switch v := value.(type) {
	case *Type:
		return v.DisplayName()
	case Tuple:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = constEvaluatorString(item)
		}
		if len(parts) == 1 {
			return "(" + parts[0] + ",)"
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case EllipsisType:
		return "..."
	default:
		if value == NoDefault {
			return "typing.NoDefault"
		}
		repr, err := ReprAsString(value)
		if err != nil {
			return "<unrepresentable>"
		}
		return repr
	}
}

// constEvaluatorMethod builds a zero-argument Python bound method with the
// CPython 3.15 constevaluator signature: it takes one format argument and
// returns the value for formats 0-3 or its type_repr string for format 4.
func constEvaluatorMethod(name string, eval func() (Object, error)) (Object, error) {
	return newBoundMethod(name, func(args Tuple) (Object, error) {
		format, err := constEvaluatorFormat(args)
		if err != nil {
			return nil, err
		}
		value, err := eval()
		if err != nil {
			return nil, err
		}
		return constEvaluatorResult(format, value), nil
	})
}

// unpackIter returns an iterator yielding typing.Unpack[obj] through the
// installed _typing hook; before typing is imported the iterator is empty.
func unpackIter(obj Object) (Object, error) {
	if typingHooks.Unpack == nil {
		return NewIterator(Tuple{}), nil
	}
	item, err := typingHooks.Unpack(obj)
	if err != nil {
		return nil, err
	}
	return NewIterator(Tuple{item}), nil
}

// M__iter__ implements TypeVarTuple.__iter__ (iterating yields Unpack[self]).
func (v *TypeVarTuple) M__iter__() (Object, error) {
	return unpackIter(v.owner)
}

// M__iter__ implements TypeAliasType.__iter__ (iterating yields Unpack[self]).
func (a *TypeAliasType) M__iter__() (Object, error) {
	return unpackIter(a)
}

// M__eq__ implements ParamSpecArgs/ParamSpecKwargs identity equality by type
// and origin, matching CPython 3.15. Special-method dispatch uses this Go
// method; the Python-visible __eq__ attribute delegates to it.
func (a *ParamSpecArgs) M__eq__(other Object) (Object, error) {
	return specArgsEqual(&a.paramSpecArgsBase, "ParamSpecArgs", other)
}

// M__ne__ is the negation of M__eq__.
func (a *ParamSpecArgs) M__ne__(other Object) (Object, error) {
	return specArgsNotEqual(&a.paramSpecArgsBase, "ParamSpecArgs", other)
}

// M__hash__ reports typing.ParamSpecArgs objects as unhashable with CPython
// 3.15's "unhashable type: 'typing.ParamSpecArgs'" text.
func (a *ParamSpecArgs) M__hash__() (Object, error) {
	return nil, ExceptionNewf(TypeError, "unhashable type: 'typing.ParamSpecArgs'")
}

// M__eq__ implements ParamSpecKwargs identity equality by type and origin.
func (a *ParamSpecKwargs) M__eq__(other Object) (Object, error) {
	return specArgsEqual(&a.paramSpecArgsBase, "ParamSpecKwargs", other)
}

// M__ne__ is the negation of M__eq__.
func (a *ParamSpecKwargs) M__ne__(other Object) (Object, error) {
	return specArgsNotEqual(&a.paramSpecArgsBase, "ParamSpecKwargs", other)
}

// M__hash__ reports typing.ParamSpecKwargs objects as unhashable.
func (a *ParamSpecKwargs) M__hash__() (Object, error) {
	return nil, ExceptionNewf(TypeError, "unhashable type: 'typing.ParamSpecKwargs'")
}

// specArgsNotEqual implements the != comparison for ParamSpecArgs/Kwargs.
func specArgsNotEqual(a *paramSpecArgsBase, typeName string, other Object) (Object, error) {
	eq, err := specArgsEqual(a, typeName, other)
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
