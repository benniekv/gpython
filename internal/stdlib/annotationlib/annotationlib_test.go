// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the minimal annotationlib shim.

package annotationlib

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestAnnotationlibModuleRegistered checks the module and its source.
func TestAnnotationlibModuleRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("annotationlib")
	if impl == nil {
		t.Fatal("annotationlib module is not registered")
	}
	if impl.Info.Name != "annotationlib" {
		t.Errorf("Info.Name = %q, want annotationlib", impl.Info.Name)
	}
	if _, ok := impl.Globals.Get("_register_forward_ref_factory"); !ok {
		t.Error("annotationlib globals lack _register_forward_ref_factory")
	}
	for _, want := range []string{
		"class Format(enum.IntEnum):",
		"class ForwardRef:",
		"def get_annotations(",
		"def call_annotate_function(",
		"def call_evaluate_function(",
		"def get_annotate_from_class_namespace(",
		"def annotations_to_string(",
		"def type_repr(",
		"_register_forward_ref_factory(ForwardRef)",
	} {
		if !strings.Contains(impl.CodeSrc, want) {
			t.Errorf("annotationlib source lacks %q", want)
		}
	}
}

// TestAnnotationlibRegisterForwardRef covers the factory registration, the
// installed pytypes hook, and its arity check.
func TestAnnotationlibRegisterForwardRef(t *testing.T) {
	cls := pytypes.MustNewMethod("ForwardRef", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return pytypes.String("forward:" + string(args[0].(pytypes.String))), nil
	}, 0, "")
	got, err := annotationlibRegisterForwardRef(nil, pytypes.Tuple{cls}, pytypes.NewStringDict())
	if err != nil || got != pytypes.None {
		t.Fatalf("register = %v, %v", got, err)
	}
	if pytypes.ForwardRefFactory == nil {
		t.Fatal("ForwardRefFactory was not installed")
	}
	ref, err := pytypes.ForwardRefFactory("Foo")
	if err != nil || ref != pytypes.Object(pytypes.String("forward:Foo")) {
		t.Errorf("ForwardRefFactory(Foo) = %v, %v", ref, err)
	}
	if _, err := annotationlibRegisterForwardRef(nil, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil {
		t.Error("missing class argument was accepted")
	}
	if _, err := annotationlibRegisterForwardRef(nil, pytypes.Tuple{cls}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("keyword argument was accepted")
	}
}
