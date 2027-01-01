// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 649/749 deferred annotation support shared by functions, classes and
// modules: format constants, callable validation and the __annotate__(1)
// call/cache helper.
package pytypes

// Annotation format constants measured from CPython 3.15.2 and 3.15.3's
// annotationlib.Format IntEnum: VALUE=1, VALUE_WITH_FAKE_GLOBALS=2,
// FORWARDREF=3, STRING=4. gpython has no annotationlib module yet (phase 75);
// these Go constants record the numeric contract the generated __annotate__
// functions check (format > 2 raises NotImplementedError).
const (
	// AnnotationFormatValue is Format.VALUE: the evaluated annotation object.
	AnnotationFormatValue = 1
	// AnnotationFormatValueWithFakeGlobals is
	// Format.VALUE_WITH_FAKE_GLOBALS, accepted by compiler-generated
	// __annotate__ functions like VALUE.
	AnnotationFormatValueWithFakeGlobals = 2
	// AnnotationFormatForwardRef is Format.FORWARDREF; compiler-generated
	// __annotate__ functions raise NotImplementedError for it, as CPython
	// 3.15 does.
	AnnotationFormatForwardRef = 3
	// AnnotationFormatString is Format.STRING; compiler-generated
	// __annotate__ functions raise NotImplementedError for it.
	AnnotationFormatString = 4
)

// ForwardRefFactory builds a typing/annotationlib ForwardRef for a string
// union member. The annotationlib stdlib package installs it when its module
// initialises; when nil, a string member in Union[...] raises TypeError.
var ForwardRefFactory func(arg string) (Object, error)

// annotationIsCallable reports whether obj can be called as a Python callable,
// matching the subset of CPython's PyCallable_Check needed for __annotate__:
// anything implementing the Go I__call__ interface (functions, methods, types,
// bound builtin methods) or a Python instance whose type defines __call__.
func annotationIsCallable(obj Object) bool {
	if obj == nil || isNoneObject(obj) {
		return false
	}
	if _, ok := obj.(I__call__); ok {
		return true
	}
	t := obj.Type()
	if t == nil {
		return false
	}
	return t.GetAttrOrNil("__call__") != nil
}

// validateAnnotateValue implements CPython 3.15's __annotate__ setter
// validation: only None or a callable is accepted and the error is
// "TypeError: __annotate__ must be callable or None". It returns None for a
// nil or None value so callers can store it in a class/module dictionary.
func validateAnnotateValue(value Object) (Object, error) {
	if value == nil || isNoneObject(value) {
		return None, nil
	}
	if !annotationIsCallable(value) {
		return nil, ExceptionNewf(TypeError, "__annotate__ must be callable or None")
	}
	return value, nil
}

// callAnnotate calls a __annotate__ callable with Format.VALUE (1) and
// validates the result, matching CPython 3.15's descriptor getters: the return
// must be a dict, otherwise "TypeError: __annotate__() must return a dict, not
// <type>". gpython's dict is StringDict.
func callAnnotate(annotate Object) (StringDict, error) {
	res, err := Call(annotate, Tuple{Int(AnnotationFormatValue)}, StringDict{})
	if err != nil {
		return StringDict{}, err
	}
	dict, ok := res.(StringDict)
	if !ok {
		return StringDict{}, ExceptionNewf(TypeError, "__annotate__() must return a dict, not %s", res.Type().Name)
	}
	if dict.IsZero() {
		// Normalise a zero Go StringDict to a backing-stored empty dict so
		// the cache check (!IsZero) sees it as a valid cached result.
		dict = NewStringDict()
	}
	return dict, nil
}
