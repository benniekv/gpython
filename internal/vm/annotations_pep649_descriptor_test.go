// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module and function __annotations__/__annotate__ descriptor error tests
// for phase 30 (PEP 649). Helpers live in annotations_pep649_test.go.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/py"
)

// TestPEP649ModuleDescriptor checks the module globals and descriptor
// semantics: __annotate__/__conditional_annotations__ created by execution,
// __annotations__ absent until first read, getter caching, setter clearing
// __annotate__, delete clearing both, the __annotate__ getter inserting None,
// setter validation and the TypeError texts.
func TestPEP649ModuleDescriptor(t *testing.T) {
	run := runAnnotationSource(t, "x: int = 1\n")
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	m := run.mod
	if _, ok := m.Globals.Get("__annotate__"); !ok {
		t.Fatal("module lacks __annotate__ after execution")
	}
	if _, ok := m.Globals.Get("__annotations__"); ok {
		t.Error("module has __annotations__ before first attribute access")
	}
	ann := annotationDict(t, m)
	if len(ann.Keys()) != 1 || ann.Keys()[0] != "x" {
		t.Errorf("module annotations = %v, want [x]", ann.Keys())
	}
	if _, ok := m.Globals.Get("__annotations__"); !ok {
		t.Error("module __annotations__ was not cached in globals")
	}

	// Setting __annotate__ to a callable clears the cached __annotations__.
	callable := &py.Function{}
	if _, err := py.SetAttrString(m, "__annotate__", callable); err != nil {
		t.Fatalf("set module __annotate__ failed: %v", err)
	}
	if _, ok := m.Globals.Get("__annotations__"); ok {
		t.Error("setting module __annotate__ callable did not clear __annotations__")
	}
	if _, err := py.SetAttrString(m, "__annotate__", py.None); err != nil {
		t.Fatalf("set module __annotate__ None failed: %v", err)
	}
	if v, ok := m.Globals.Get("__annotate__"); !ok || !isNone(v) {
		t.Errorf("module __annotate__ after None = %#v (present %v), want None", v, ok)
	}
	// Annotate getter inserts None if absent.
	m.Globals.Delete("__annotate__")
	if v, err := py.GetAttrString(m, "__annotate__"); err != nil || !isNone(v) {
		t.Errorf("fresh module __annotate__ = %#v, %v; want None, nil", v, err)
	}
	if v, ok := m.Globals.Get("__annotate__"); !ok || !isNone(v) {
		t.Errorf("module __annotate__ getter did not insert None: %#v (present %v)", v, ok)
	}
	// Setter validation and delete error texts.
	if _, err := py.SetAttrString(m, "__annotate__", py.Int(1)); !py.IsException(py.TypeError, err) {
		t.Errorf("set module __annotate__ 1 error = %v, want TypeError", err)
	}
	if err := py.DeleteAttrString(m, "__annotate__"); !py.IsException(py.TypeError, err) {
		t.Errorf("del module __annotate__ error = %v, want TypeError", err)
	}
	// Setting __annotations__ accepts any value and deletes __annotate__.
	if _, err := py.SetAttrString(m, "__annotations__", py.Int(5)); err != nil {
		t.Fatalf("set module __annotations__ 5 failed: %v", err)
	}
	if v, err := py.GetAttrString(m, "__annotations__"); err != nil || v != py.Int(5) {
		t.Errorf("module __annotations__ after set 5 = %#v, %v; want 5", v, err)
	}
	if _, ok := m.Globals.Get("__annotate__"); ok {
		t.Error("setting module __annotations__ did not delete __annotate__")
	}
	if err := py.DeleteAttrString(m, "__annotations__"); err != nil {
		t.Fatalf("del module __annotations__ failed: %v", err)
	}
	if _, err := py.GetAttrString(m, "__annotations__"); err != nil {
		t.Errorf("module __annotations__ after delete failed: %v", err)
	}
	if err := py.DeleteAttrString(m, "__annotations__"); err != nil {
		t.Fatalf("second del module __annotations__ failed: %v", err)
	}
	if err := py.DeleteAttrString(m, "__annotations__"); !py.IsException(py.AttributeError, err) {
		t.Errorf("del absent module __annotations__ error = %v, want AttributeError", err)
	}
}

// TestPEP649FunctionDescriptorErrors checks the function descriptor error
// paths that the differential script only checks by exception type: the
// non-dict annotate result TypeError, __annotate__ validation and delete
// errors, and the format check's odd comparisons.
func TestPEP649FunctionDescriptorErrors(t *testing.T) {
	run := runAnnotationSource(t, "def f(x: int):\n    pass\n")
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	fnObj, ok := run.mod.Globals.Get("f")
	if !ok {
		t.Fatal("function f missing")
	}
	fn := fnObj.(*py.Function)
	// A bad annotate result raises the measured TypeError on __annotations__.
	if err := fn.SetAnnotate(&pep649BadCallable{}); err != nil {
		t.Fatalf("SetAnnotate failed: %v", err)
	}
	_, err := py.GetAttrString(fn, "__annotations__")
	text, ok := annotationPEP649ErrorText(t, err)
	if !ok || text != "__annotate__() must return a dict, not int" {
		t.Errorf("bad annotate return error = %q (%v), want non-dict TypeError", text, ok)
	}
	if err := fn.SetAnnotate(py.Int(5)); !py.IsException(py.TypeError, err) {
		t.Errorf("SetAnnotate(5) error = %v, want TypeError", err)
	}
	if err := py.DeleteAttrString(fn, "__annotate__"); !py.IsException(py.TypeError, err) {
		t.Errorf("del f.__annotate__ error = %v, want TypeError", err)
	} else if _, text := annotationErrorParts(t, err); text != "__annotate__ cannot be deleted" {
		t.Errorf("del f.__annotate__ text = %q, want %q", text, "__annotate__ cannot be deleted")
	}
	// The compiler-generated __annotate__ rejects formats 3, 4 and 5 with
	// NotImplementedError and non-numeric comparison operands with TypeError.
	run2 := runAnnotationSource(t, "def g(x: int):\n    pass\n")
	if run2.err != nil {
		typeName, text := annotationErrorParts(t, run2.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	gObj, _ := run2.mod.Globals.Get("g")
	g := gObj.(*py.Function)
	for _, bad := range []py.Object{py.Int(3), py.Int(4), py.Int(5)} {
		_, err := py.GetAttrString(g, "__annotate__")
		if err != nil {
			t.Fatalf("g.__annotate__ get failed: %v", err)
		}
		_, err = py.Call(g.Annotate, py.Tuple{bad}, py.StringDict{})
		if !py.IsException(py.NotImplementedError, err) {
			t.Errorf("g.__annotate__(%v) error = %v, want NotImplementedError", bad, err)
		}
	}
	if _, err := py.Call(g.Annotate, py.Tuple{py.String("x")}, py.StringDict{}); !py.IsException(py.TypeError, err) {
		t.Errorf("g.__annotate__('x') error = %v, want TypeError", err)
	}
}
