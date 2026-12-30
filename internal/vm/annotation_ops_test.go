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

	"github.com/go-python/gpython/internal/pytypes"
)

// pep649TestVm returns a Vm whose frame has an empty stack and no locals.
func pep649TestVm() *Vm {
	return newTypeParamTestVm(nil, nil, nil)
}

// pep649SetAttrStack pushes value then fn (fn on TOS) and calls
// do_SET_FUNCTION_ATTRIBUTE with flag.
func pep649SetAttrStack(t *testing.T, fn, value pytypes.Object, flag int32) (*Vm, error) {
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
	vm.PUSH(pytypes.NewStringDict())
	if _, ok := systemErrorText(do_SET_FUNCTION_ATTRIBUTE(vm, 16)); !ok {
		t.Error("SET_FUNCTION_ATTRIBUTE with one stack item did not return SystemError")
	}
	vm = pep649TestVm()
	vm.PUSH(pytypes.None)
	vm.PUSH(pytypes.Int(1))
	err := do_SET_FUNCTION_ATTRIBUTE(vm, 16)
	if !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("non-function TOS error = %v, want TypeError", err)
	}
}

// TestSetFunctionAttributeOpcodeFlags checks each flag sets the matching
// function field and leaves the function on the stack.
func TestSetFunctionAttributeOpcodeFlags(t *testing.T) {
	fn := &pytypes.Function{}
	defaults := pytypes.Tuple{pytypes.Int(1)}
	vm, err := pep649SetAttrStack(t, fn, defaults, 1)
	if err != nil {
		t.Fatalf("flag 1 failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != fn {
		t.Errorf("stack after flag 1 = %#v, want [fn]", vm.frame.Stack)
	}
	if len(fn.Defaults) != 1 || fn.Defaults[0] != pytypes.Int(1) {
		t.Errorf("Defaults = %#v, want (1,)", fn.Defaults)
	}

	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "y", Value: pytypes.Int(2)})
	fn = &pytypes.Function{}
	if _, err := pep649SetAttrStack(t, fn, kw, 2); err != nil {
		t.Fatalf("flag 2 failed: %v", err)
	}
	if v, ok := fn.KwDefaults.Get("y"); !ok || v != pytypes.Int(2) {
		t.Errorf("KwDefaults = %#v, want {y: 2}", fn.KwDefaults)
	}

	anns := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.IntType})
	fn = &pytypes.Function{}
	if _, err := pep649SetAttrStack(t, fn, anns, 4); err != nil {
		t.Fatalf("flag 4 failed: %v", err)
	}
	if v, ok := fn.Annotations.Get("x"); !ok || v != pytypes.IntType {
		t.Errorf("Annotations = %#v, want {x: int}", fn.Annotations)
	}
	if fn.Annotate != nil {
		t.Errorf("flag 4 left Annotate set to %#v", fn.Annotate)
	}

	closure := pytypes.Tuple{&pytypes.Cell{}}
	fn = &pytypes.Function{}
	if _, err := pep649SetAttrStack(t, fn, closure, 8); err != nil {
		t.Fatalf("flag 8 failed: %v", err)
	}
	if len(fn.Closure) != 1 {
		t.Errorf("Closure = %v, want a one-cell tuple", fn.Closure)
	}

	callable := &pytypes.Function{}
	fn = &pytypes.Function{Annotations: pytypes.NewStringDict()}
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
	cache := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "k", Value: pytypes.IntType})
	fn = &pytypes.Function{Annotate: callable, Annotations: cache}
	if _, err := pep649SetAttrStack(t, fn, pytypes.None, 16); err != nil {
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
		value pytypes.Object
		want  *pytypes.Type
	}{
		{"defaults non-tuple", 1, pytypes.Int(1), pytypes.TypeError},
		{"kwdefaults non-dict", 2, pytypes.Int(1), pytypes.TypeError},
		{"annotations non-dict", 4, pytypes.Int(1), pytypes.TypeError},
		{"closure non-tuple", 8, pytypes.Int(1), pytypes.TypeError},
		{"annotate non-callable", 16, pytypes.Int(1), pytypes.TypeError},
	}
	for _, tc := range tests {
		_, err := pep649SetAttrStack(t, &pytypes.Function{}, tc.value, tc.flag)
		if !pytypes.IsException(tc.want, err) {
			t.Errorf("%s: error = %v, want %v", tc.name, err, tc.want)
		}
	}
	if _, err := pep649SetAttrStack(t, &pytypes.Function{}, pytypes.None, 99); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("unknown flag error = %v, want SystemError", err)
	}
	// A failed flag leaves the stack untouched for the caller's exception
	// unwinding to see (the handler never pops before validating).
	vm := pep649TestVm()
	vm.PUSH(pytypes.None)
	vm.PUSH(&pytypes.Function{})
	if err := do_SET_FUNCTION_ATTRIBUTE(vm, 99); err == nil {
		t.Fatal("unknown flag succeeded")
	}
	if len(vm.frame.Stack) != 2 {
		t.Errorf("failed SET_FUNCTION_ATTRIBUTE stack len = %d, want 2", len(vm.frame.Stack))
	}
}
