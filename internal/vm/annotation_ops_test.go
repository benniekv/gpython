// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 30 SET_FUNCTION_ATTRIBUTE handler in isolation: the
// CPython 3.15 stack shape (function on TOS, attribute value below it),
// the flag values 1 defaults, 2 kwdefaults, 4 annotations, 8 closure and 16
// annotate, the underflow and bad-operand SystemErrors/TypeErrors and the
// __annotate__ callable-or-None validation.

package vm

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
)

// pep649TestVm returns a Vm whose frame has an empty stack and no locals.
func pep649TestVm() *Vm {
	return newTypeParamTestVm(nil, nil, nil)
}

// pep649SetAttrStack pushes value then fn (fn on TOS) and calls
// do_SET_FUNCTION_ATTRIBUTE with flag.
func pep649SetAttrStack(t *testing.T, fn, value python.Object, flag int32) (*Vm, error) {
	t.Helper()
	vm := pep649TestVm()
	vm.PUSH(value)
	vm.PUSH(fn)
	err := do_SET_FUNCTION_ATTRIBUTE(vm, flag)
	return vm, err
}

// TestSetFunctionAttributeOpcodeUnderflow checks the stack-underflow
// SystemError and non-function TOS TypeError.
func TestSetFunctionAttributeOpcodeUnderflow(t *testing.T) {
	if _, ok := systemErrorText(do_SET_FUNCTION_ATTRIBUTE(pep649TestVm(), 16)); !ok {
		t.Error("SET_FUNCTION_ATTRIBUTE with an empty stack did not return SystemError")
	}
	vm := pep649TestVm()
	vm.PUSH(python.NewStringDict())
	if _, ok := systemErrorText(do_SET_FUNCTION_ATTRIBUTE(vm, 16)); !ok {
		t.Error("SET_FUNCTION_ATTRIBUTE with one stack item did not return SystemError")
	}
	vm = pep649TestVm()
	vm.PUSH(python.None)
	vm.PUSH(python.Int(1))
	err := do_SET_FUNCTION_ATTRIBUTE(vm, 16)
	if !python.IsException(python.TypeError, err) {
		t.Errorf("non-function TOS error = %v, want TypeError", err)
	}
}

// TestSetFunctionAttributeOpcodeFlags checks each flag sets the matching
// function field and leaves the function on the stack.
func TestSetFunctionAttributeOpcodeFlags(t *testing.T) {
	fn := &python.Function{}
	defaults := python.Tuple{python.Int(1)}
	vm, err := pep649SetAttrStack(t, fn, defaults, 1)
	if err != nil {
		t.Fatalf("flag 1 failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != fn {
		t.Errorf("stack after flag 1 = %#v, want [fn]", vm.frame.Stack)
	}
	if len(fn.Defaults) != 1 || fn.Defaults[0] != python.Int(1) {
		t.Errorf("Defaults = %#v, want (1,)", fn.Defaults)
	}

	kw := python.NewStringDictFromItems(python.DictItem{Key: "y", Value: python.Int(2)})
	fn = &python.Function{}
	if _, err := pep649SetAttrStack(t, fn, kw, 2); err != nil {
		t.Fatalf("flag 2 failed: %v", err)
	}
	if v, ok := fn.KwDefaults.Get("y"); !ok || v != python.Int(2) {
		t.Errorf("KwDefaults = %#v, want {y: 2}", fn.KwDefaults)
	}

	anns := python.NewStringDictFromItems(python.DictItem{Key: "x", Value: python.IntType})
	fn = &python.Function{}
	if _, err := pep649SetAttrStack(t, fn, anns, 4); err != nil {
		t.Fatalf("flag 4 failed: %v", err)
	}
	if v, ok := fn.Annotations.Get("x"); !ok || v != python.IntType {
		t.Errorf("Annotations = %#v, want {x: int}", fn.Annotations)
	}
	if fn.Annotate != nil {
		t.Errorf("flag 4 left Annotate set to %#v", fn.Annotate)
	}

	closure := python.Tuple{&python.Cell{}}
	fn = &python.Function{}
	if _, err := pep649SetAttrStack(t, fn, closure, 8); err != nil {
		t.Fatalf("flag 8 failed: %v", err)
	}
	if len(fn.Closure) != 1 {
		t.Errorf("Closure = %v, want a one-cell tuple", fn.Closure)
	}

	callable := &python.Function{}
	fn = &python.Function{Annotations: python.NewStringDict()}
	vm, err = pep649SetAttrStack(t, fn, callable, 16)
	if err != nil {
		t.Fatalf("flag 16 failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != fn {
		t.Errorf("stack after flag 16 = %#v, want [fn]", vm.frame.Stack)
	}
	if fn.Annotate != callable {
		t.Errorf("Annotate = %#v, want the attached callable", fn.Annotate)
	}
	if !fn.Annotations.IsZero() {
		t.Error("flag 16 annotate did not clear the annotations cache")
	}

	// Flag 16 with None clears Annotate while keeping the cache.
	cache := python.NewStringDictFromItems(python.DictItem{Key: "k", Value: python.IntType})
	fn = &python.Function{Annotate: callable, Annotations: cache}
	if _, err := pep649SetAttrStack(t, fn, python.None, 16); err != nil {
		t.Fatalf("flag 16 None failed: %v", err)
	}
	if fn.Annotate != nil {
		t.Errorf("Annotate after flag 16 None = %#v, want nil", fn.Annotate)
	}
	if !fn.Annotations.Same(cache) {
		t.Error("flag 16 None did not keep the annotations cache")
	}
}

// TestSetFunctionAttributeOpcodeErrors checks the bad value types, the
// annotate callable validation and the unknown flag.
func TestSetFunctionAttributeOpcodeErrors(t *testing.T) {
	tests := []struct {
		name  string
		flag  int32
		value python.Object
		want  *python.Type
	}{
		{"defaults non-tuple", 1, python.Int(1), python.TypeError},
		{"kwdefaults non-dict", 2, python.Int(1), python.TypeError},
		{"annotations non-dict", 4, python.Int(1), python.TypeError},
		{"closure non-tuple", 8, python.Int(1), python.TypeError},
		{"annotate non-callable", 16, python.Int(1), python.TypeError},
	}
	for _, tc := range tests {
		_, err := pep649SetAttrStack(t, &python.Function{}, tc.value, tc.flag)
		if !python.IsException(tc.want, err) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, tc.want)
		}
	}
	if _, err := pep649SetAttrStack(t, &python.Function{}, python.None, 99); !python.IsException(python.SystemError, err) {
		t.Errorf("unknown flag error = %v, want SystemError", err)
	}
	// A failed flag leaves the stack untouched for the caller's exception
	// unwinding to see (the handler never pops before validating).
	vm := pep649TestVm()
	vm.PUSH(python.None)
	vm.PUSH(&python.Function{})
	if err := do_SET_FUNCTION_ATTRIBUTE(vm, 99); err == nil {
		t.Fatal("unknown flag succeeded")
	}
	if len(vm.frame.Stack) != 2 {
		t.Errorf("failed SET_FUNCTION_ATTRIBUTE stack len = %d, want 2", len(vm.frame.Stack))
	}
}
