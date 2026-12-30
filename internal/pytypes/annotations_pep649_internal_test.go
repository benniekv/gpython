// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the py package's PEP 649 annotation helpers: the measured
// Format constants, callable validation, the __annotate__(1) call/result
// validation and Function.SetAnnotate's cache rules.

package pytypes

import (
	"testing"
)

// pep649TestCallable is a minimal Go callable used to exercise
// annotationIsCallable, validateAnnotateValue and callAnnotate.
type pep649TestCallable struct {
	fn func(args Tuple, kwargs StringDict) (Object, error)
}

// Type reports the test callable's type; it reuses ObjectType.
func (c *pep649TestCallable) Type() *Type { return ObjectType }

// M__call__ runs the test callable's function.
func (c *pep649TestCallable) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return c.fn(args, kwargs)
}

// TestAnnotationFormatConstants checks the Format enum values measured from
// CPython 3.15.2/3.15.3's annotationlib.Format.
func TestAnnotationFormatConstants(t *testing.T) {
	got := []int{
		AnnotationFormatValue,
		AnnotationFormatValueWithFakeGlobals,
		AnnotationFormatForwardRef,
		AnnotationFormatString,
	}
	want := []int{1, 2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Format constant[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

// pep649NilTypeObject is an Object whose Type() returns nil, exercising
// annotationIsCallable's nil-type guard.
type pep649NilTypeObject struct{}

// Type returns nil.
func (pep649NilTypeObject) Type() *Type { return nil }

// TestAnnotationIsCallable checks the callable predicate: a Function, a Go
// callable and a type are callable; None, an int, a nil-typed object and a
// plain instance are not.
func TestAnnotationIsCallable(t *testing.T) {
	if !annotationIsCallable(&Function{}) {
		t.Error("annotationIsCallable(Function) = false, want true")
	}
	if !annotationIsCallable(&pep649TestCallable{}) {
		t.Error("annotationIsCallable(Go callable) = false, want true")
	}
	if !annotationIsCallable(IntType) {
		t.Error("annotationIsCallable(type) = false, want true")
	}
	if annotationIsCallable(None) {
		t.Error("annotationIsCallable(None) = true, want false")
	}
	if annotationIsCallable(Int(1)) {
		t.Error("annotationIsCallable(1) = true, want false")
	}
	if annotationIsCallable(pep649NilTypeObject{}) {
		t.Error("annotationIsCallable(nil-typed object) = true, want false")
	}
	if annotationIsCallable(nil) {
		t.Error("annotationIsCallable(nil) = true, want false")
	}
}

// TestValidateAnnotateValue checks the __annotate__ setter validation:
// None returns None, a callable is returned unchanged and any other value
// raises CPython's "__annotate__ must be callable or None" TypeError.
func TestValidateAnnotateValue(t *testing.T) {
	v, err := validateAnnotateValue(nil)
	if err != nil || v != None {
		t.Errorf("validateAnnotateValue(nil) = %#v, %v; want None, nil", v, err)
	}
	v, err = validateAnnotateValue(None)
	if err != nil || v != None {
		t.Errorf("validateAnnotateValue(None) = %#v, %v; want None, nil", v, err)
	}
	callable := &pep649TestCallable{}
	v, err = validateAnnotateValue(callable)
	if err != nil || v != callable {
		t.Errorf("validateAnnotateValue(callable) = %#v, %v; want callable, nil", v, err)
	}
	_, err = validateAnnotateValue(Int(5))
	if err == nil {
		t.Fatal("validateAnnotateValue(5) succeeded, want TypeError")
	}
	text, ok := pep649ExcText(err)
	if !ok || text != "__annotate__ must be callable or None" {
		t.Errorf("validateAnnotateValue(5) error = %q (exception %v), want the callable-or-None TypeError", text, ok)
	}
}

// pep649ExcText returns the str() text of a *Exception error and whether err
// is one.
func pep649ExcText(err error) (string, bool) {
	exc, ok := err.(*Exception)
	if !ok {
		return "", false
	}
	text, strErr := StrAsString(exc)
	if strErr != nil {
		return "", false
	}
	return text, true
}

// TestCallAnnotate checks callAnnotate calls the function with the single
// positional argument Format.VALUE (1), returns the dict, normalises a zero
// StringDict and raises CPython's non-dict TypeError for another result or
// propagates the annotate function's own error.
func TestCallAnnotate(t *testing.T) {
	var gotArgs Tuple
	var gotKwargs StringDict
	wantDict := NewStringDictFromItems(DictItem{Key: "x", Value: IntType})
	callable := &pep649TestCallable{fn: func(args Tuple, kwargs StringDict) (Object, error) {
		gotArgs = args
		gotKwargs = kwargs
		return wantDict, nil
	}}
	dict, err := callAnnotate(callable)
	if err != nil {
		t.Fatalf("callAnnotate failed: %v", err)
	}
	if len(gotArgs) != 1 || gotArgs[0] != Int(1) {
		t.Errorf("annotate args = %#v, want [1]", gotArgs)
	}
	if len(gotKwargs.Keys()) != 0 {
		t.Errorf("annotate kwargs = %v, want empty", gotKwargs.Keys())
	}
	if !dict.Same(wantDict) {
		t.Errorf("callAnnotate dict = %#v, want the returned dict", dict)
	}

	// A zero Go StringDict is normalised to a backing-stored empty dict.
	zeroCallable := &pep649TestCallable{fn: func(args Tuple, kwargs StringDict) (Object, error) {
		return StringDict{}, nil
	}}
	dict, err = callAnnotate(zeroCallable)
	if err != nil {
		t.Fatalf("callAnnotate(zero dict) failed: %v", err)
	}
	if dict.IsZero() {
		t.Error("callAnnotate returned a zero StringDict, want a normalised empty dict")
	}

	// A non-dict result raises the measured TypeError text.
	badCallable := &pep649TestCallable{fn: func(args Tuple, kwargs StringDict) (Object, error) {
		return Int(5), nil
	}}
	_, err = callAnnotate(badCallable)
	text, ok := pep649ExcText(err)
	if !ok || text != "__annotate__() must return a dict, not int" {
		t.Errorf("callAnnotate(int) error = %q (exception %v), want the non-dict TypeError", text, ok)
	}

	// An annotate function's own exception propagates unchanged.
	boom := ExceptionNewf(ValueError, "boom")
	errCallable := &pep649TestCallable{fn: func(args Tuple, kwargs StringDict) (Object, error) {
		return nil, boom
	}}
	_, err = callAnnotate(errCallable)
	if err != boom {
		t.Errorf("callAnnotate error = %v, want the propagated %v", err, boom)
	}
}

// TestFunctionSetAnnotate checks Function.SetAnnotate sets a callable and
// clears the cached annotations, clears the callable for nil/None while
// keeping the cache, and rejects a non-callable with CPython 3.15's
// "__annotate__ must be callable or None" TypeError.
func TestFunctionSetAnnotate(t *testing.T) {
	cache := NewStringDict()
	f := &Function{Annotations: cache}
	callable := &pep649TestCallable{}
	if err := f.SetAnnotate(callable); err != nil {
		t.Fatalf("SetAnnotate(callable) failed: %v", err)
	}
	if f.Annotate != callable {
		t.Errorf("f.Annotate = %#v, want the callable", f.Annotate)
	}
	if !f.Annotations.IsZero() {
		t.Error("SetAnnotate(callable) did not clear the annotations cache")
	}

	cache2 := NewStringDictFromItems(DictItem{Key: "x", Value: IntType})
	f.Annotations = cache2
	if err := f.SetAnnotate(None); err != nil {
		t.Fatalf("SetAnnotate(None) failed: %v", err)
	}
	if f.Annotate != nil {
		t.Errorf("f.Annotate after None = %#v, want nil", f.Annotate)
	}
	if !f.Annotations.Same(cache2) {
		t.Error("SetAnnotate(None) did not keep the cached annotations")
	}

	if err := f.SetAnnotate(Int(5)); err == nil {
		t.Fatal("SetAnnotate(5) succeeded, want TypeError")
	} else if text, ok := pep649ExcText(err); !ok || text != "__annotate__ must be callable or None" {
		t.Errorf("SetAnnotate(5) error = %q, want callable-or-None TypeError", text)
	}
	if f.Annotate != nil || !f.Annotations.Same(cache2) {
		t.Error("failed SetAnnotate changed the function's annotate state")
	}
}
