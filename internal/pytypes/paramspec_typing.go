// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Substitution and subscription preparation for the PEP 695 type
// parameters: __typing_subst__ and __typing_prepare_subst__ delegates.

package pytypes

// typeCheckSubstArg implements the _type_check step of typing substitution:
// None becomes NoneType, strings become ForwardRef through the annotationlib
// factory, and a tuple raises the substitution TypeError.
func typeCheckSubstArg(arg Object, msg string) (Object, error) {
	if arg == nil || isNoneObject(arg) {
		return NoneTypeType, nil
	}
	if s, ok := arg.(String); ok {
		if ForwardRefFactory == nil {
			return nil, ExceptionNewf(TypeError, "Forward references need the annotationlib module")
		}
		return ForwardRefFactory(string(s))
	}
	if _, ok := arg.(Tuple); ok {
		text, err := ReprAsString(arg)
		if err != nil {
			return nil, err
		}
		if len(text) > 100 {
			text = text[:100]
		}
		return nil, ExceptionNewf(TypeError, "%s Got %s.", msg, text)
	}
	return arg, nil
}

// isParamExpr reports whether arg is a valid ParamSpec substitution
// expression: ... , a tuple, a list, a ParamSpec or a Concatenate alias.
func isParamExpr(arg Object) bool {
	switch arg.(type) {
	case EllipsisType, Tuple, *List:
		return true
	case *ParamSpec:
		return true
	default:
		if typeParamCommonOf(arg) != nil {
			return true
		}
		if arg != nil && arg.Type() != nil && arg.Type().Name == "_ConcatenateGenericAlias" {
			return true
		}
	}
	return false
}

// seqArgs turns a list or tuple into a tuple, converting list items.
func tupleFromSubstArg(arg Object) (Tuple, bool) {
	switch v := arg.(type) {
	case Tuple:
		return v, true
	case *List:
		return Tuple(v.Items), true
	}
	return nil, false
}

// typeVarTypingSubst implements TypeVar.__typing_subst__(arg), delegating to
// typing._typevar_subst when the _typing hooks are installed and otherwise
// using the Go fallback.
func (c *typeParamCommon) typeVarTypingSubst(self, arg Object) (Object, error) {
	if typingHooks.TypeVarSubst != nil {
		return typingHooks.TypeVarSubst(self, arg)
	}
	return typeCheckSubstArg(arg, "Parameters to generic types must be types.")
}

// paramSpecTypingSubst implements ParamSpec.__typing_subst__(arg): a list or
// tuple is checked elementwise and returned as a tuple, ... / ParamSpec /
// Concatenate pass through, anything else is the measured TypeError.
func paramSpecTypingSubst(self, arg Object) (Object, error) {
	if typingHooks.ParamSpecSubst != nil {
		return typingHooks.ParamSpecSubst(self, arg)
	}
	if seq, ok := tupleFromSubstArg(arg); ok {
		checked := make(Tuple, len(seq))
		for i, item := range seq {
			v, err := typeCheckSubstArg(item, "Expected a type.")
			if err != nil {
				return nil, err
			}
			checked[i] = v
		}
		return checked, nil
	}
	if isParamExpr(arg) {
		return arg, nil
	}
	text, err := StrAsString(arg)
	if err != nil {
		return nil, err
	}
	return nil, ExceptionNewf(TypeError, "Expected a list of types, an ellipsis, ParamSpec, or Concatenate. Got %s", text)
}

// typeVarPrepareSubst implements TypeVar.__typing_prepare_subst__(alias,
// args) like CPython 3.15: the alias must have __parameters__ containing self,
// which is checked by iterating the sequence; the arguments are returned
// unchanged.
func typeVarPrepareSubst(self Object, alias Object, args Object) (Object, error) {
	paramsObj, err := GetAttrString(alias, "__parameters__")
	if err != nil {
		if IsException(AttributeError, err) {
			if t, ok := alias.(*Type); ok && t.IsClass() {
				return nil, ExceptionNewf(AttributeError, "type object '%s' has no attribute '__parameters__'", t.DisplayName())
			}
			return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '__parameters__'", alias.Type().DisplayName())
		}
		return nil, err
	}
	items, err := SequenceList(paramsObj)
	if err != nil {
		if IsException(TypeError, err) {
			return nil, ExceptionNewf(TypeError, "argument of type '%s' is not iterable", paramsObj.Type().DisplayName())
		}
		return nil, err
	}
	for _, item := range items.Items {
		if IsIdentical(item, self) {
			return args, nil
		}
	}
	return nil, ExceptionNewf(ValueError, "sequence.index(x): x not in sequence")
}

// objectReprString returns str(obj) for an error message.
func objectReprString(obj Object) string {
	text, err := StrAsString(obj)
	if err != nil {
		return "?"
	}
	return text
}

// paramSpecPrepareSubst implements ParamSpec.__typing_prepare_subst__ from
// typing._paramspec_prepare_subst.
func paramSpecPrepareSubst(self *ParamSpec, alias Object, args Tuple) (Object, error) {
	paramsObj, err := GetAttrString(alias, "__parameters__")
	if err != nil {
		return nil, err
	}
	params, ok := paramsObj.(Tuple)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__parameters__ must be a tuple")
	}
	i := -1
	for idx, param := range params {
		if IsIdentical(param, self) {
			i = idx
			break
		}
	}
	if i < 0 {
		return nil, ExceptionNewf(ValueError, "ParamSpec not found in parameters")
	}
	if i == len(args) && self.hasDefault {
		def, err := self.evaluateDefault()
		if err != nil {
			return nil, err
		}
		args = append(append(Tuple{}, args...), def)
	}
	if i >= len(args) {
		return nil, ExceptionNewf(TypeError, "Too few arguments for %s", objectReprString(alias))
	}
	if len(params) == 1 && !isParamExpr(args[0]) {
		args = Tuple{args}
	} else if list, ok := args[i].(*List); ok {
		replaced := make(Tuple, 0, len(args))
		replaced = append(replaced, args[:i]...)
		replaced = append(replaced, Tuple(list.Items))
		replaced = append(replaced, args[i+1:]...)
		args = replaced
	}
	return args, nil
}

// typeVarTupleSubst implements TypeVarTuple.__typing_subst__, which CPython
// 3.15 always rejects with this TypeError.
func typeVarTupleSubst(arg Object) (Object, error) {
	return nil, ExceptionNewf(TypeError, "Substitution of bare TypeVarTuple is not supported")
}

// unpackedTupleArgs returns the __typing_unpacked_tuple_args__ attribute of
// arg, or nil when absent.
func unpackedTupleArgs(arg Object) Object {
	if arg == nil || arg.Type() == nil {
		return nil
	}
	res, err := GetAttrString(arg, "__typing_unpacked_tuple_args__")
	if err != nil {
		return nil
	}
	return res
}

// typeVarTuplePrepareSubst implements the core of
// typing._typevartuple_prepare_subst.
func typeVarTuplePrepareSubst(self *TypeVarTuple, alias Object, args Tuple) (Object, error) {
	paramsObj, err := GetAttrString(alias, "__parameters__")
	if err != nil {
		return nil, err
	}
	params, ok := paramsObj.(Tuple)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__parameters__ must be a tuple")
	}
	tvtIndex := -1
	for idx, param := range params {
		if IsIdentical(param, self) {
			tvtIndex = idx
			break
		}
	}
	if tvtIndex < 0 {
		return nil, ExceptionNewf(ValueError, "TypeVarTuple not found in parameters")
	}
	for _, param := range params[tvtIndex+1:] {
		if _, ok := param.(*TypeVarTuple); ok {
			return nil, ExceptionNewf(TypeError, "More than one TypeVarTuple parameter in %s", objectReprString(alias))
		}
	}
	alen := len(args)
	plen := len(params)
	left := tvtIndex
	right := plen - tvtIndex - 1
	varTupleIndex := -1
	var fillArg Object
	for k, arg := range args {
		if _, isType := arg.(*Type); isType {
			continue
		}
		subargs, ok := unpackedTupleArgs(arg).(Tuple)
		if ok && len(subargs) == 2 {
			if _, isEllipsis := subargs[1].(EllipsisType); isEllipsis {
				if varTupleIndex >= 0 {
					return nil, ExceptionNewf(TypeError, "More than one unpacked arbitrary-length tuple argument")
				}
				varTupleIndex = k
				fillArg = subargs[0]
			}
		}
	}
	if varTupleIndex >= 0 {
		if varTupleIndex < left {
			left = varTupleIndex
		}
		if alen-varTupleIndex-1 < right {
			right = alen - varTupleIndex - 1
		}
	} else if left+right > alen {
		return nil, ExceptionNewf(TypeError, "Too few arguments for %s; actual %d, expected at least %d", objectReprString(alias), alen, plen-1)
	}
	var replacement Tuple
	if left == alen-right && self.hasDefault {
		def, err := self.evaluateDefault()
		if err != nil {
			return nil, err
		}
		replacement = unpackArgs(def)
	} else {
		replacement = args[left : alen-right]
	}
	out := make(Tuple, 0, plen)
	out = append(out, args[:left]...)
	for i := 0; i < tvtIndex-left; i++ {
		out = append(out, fillArg)
	}
	out = append(out, replacement)
	for i := 0; i < plen-right-left-tvtIndex-1; i++ {
		out = append(out, fillArg)
	}
	out = append(out, args[alen-right:]...)
	return out, nil
}

// unpackArgs implements typing._unpack_args for a TypeVarTuple default: an
// unpacked tuple alias contributes its elements, anything else stays whole.
func unpackArgs(arg Object) Tuple {
	sub := unpackedTupleArgs(arg)
	if sub == nil {
		return Tuple{arg}
	}
	subargs, ok := sub.(Tuple)
	if !ok {
		return Tuple{arg}
	}
	if len(subargs) > 0 {
		if _, isEllipsis := subargs[len(subargs)-1].(EllipsisType); isEllipsis {
			return Tuple{arg}
		}
	}
	return subargs
}
