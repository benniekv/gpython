// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 31 PEP 750 opcode handlers in isolation: the stack
// effects of BUILD_INTERPOLATION and BUILD_TEMPLATE, their underflow and bad
// operand SystemErrors, the conversion argument encoding and the objects they
// push.

package vm

import (
	"testing"

	"github.com/go-python/gpython/internal/py"
	"github.com/go-python/gpython/internal/stdlib/templatelib"
)

// TestBuildInterpolationOpcode checks BUILD_INTERPOLATION's stack handling,
// conversion codes and format-spec bit.
func TestBuildInterpolationOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_BUILD_INTERPOLATION(&Vm{}, 0)); !ok {
		t.Error("BUILD_INTERPOLATION without a frame did not return SystemError")
	}
	if _, ok := systemErrorText(do_BUILD_INTERPOLATION(newTypeParamTestVm(nil, nil, nil), 0)); !ok {
		t.Error("BUILD_INTERPOLATION underflow did not return SystemError")
	}

	// No format spec, no conversion (arg base 2).
	vm := newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Int(7))
	vm.PUSH(py.String("x"))
	if err := do_BUILD_INTERPOLATION(vm, 2); err != nil {
		t.Fatalf("BUILD_INTERPOLATION(2) failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("stack len = %d, want 1", len(vm.frame.Stack))
	}
	interp, ok := vm.frame.Stack[0].(*templatelib.Interpolation)
	if !ok {
		t.Fatalf("pushed %T, want *templatelib.Interpolation", vm.frame.Stack[0])
	}
	if interp.Value != py.Int(7) || interp.Expression != py.String("x") ||
		interp.Conversion != py.None || interp.FormatSpec != py.String("") {
		t.Errorf("Interpolation = %+v, want value 7 expression x None ''", interp)
	}

	// Format spec present with conversion 'r' (arg 2|1|(2<<2) = 11).
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.String("hi"))
	vm.PUSH(py.String("x"))
	vm.PUSH(py.String(">10"))
	if err := do_BUILD_INTERPOLATION(vm, 11); err != nil {
		t.Fatalf("BUILD_INTERPOLATION(11) failed: %v", err)
	}
	interp = vm.frame.Stack[0].(*templatelib.Interpolation)
	if interp.Value != py.String("hi") || interp.Conversion != py.String("r") ||
		interp.FormatSpec != py.String(">10") {
		t.Errorf("Interpolation = %+v, want hi 'r' >10", interp)
	}

	// Conversions 's' (1<<2) and 'a' (3<<2).
	for _, test := range []struct {
		arg  int32
		want py.Object
	}{
		{2 | (1 << 2), py.String("s")},
		{2 | (3 << 2), py.String("a")},
	} {
		vm = newTypeParamTestVm(nil, nil, nil)
		vm.PUSH(py.Int(1))
		vm.PUSH(py.String("e"))
		if err := do_BUILD_INTERPOLATION(vm, test.arg); err != nil {
			t.Fatalf("BUILD_INTERPOLATION(%d) failed: %v", test.arg, err)
		}
		interp = vm.frame.Stack[0].(*templatelib.Interpolation)
		if interp.Conversion != test.want {
			t.Errorf("BUILD_INTERPOLATION(%d) conversion = %v, want %v", test.arg, interp.Conversion, test.want)
		}
	}

	// An unknown conversion code is a SystemError.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Int(1))
	vm.PUSH(py.String("e"))
	err := do_BUILD_INTERPOLATION(vm, 2|(7<<2))
	if !py.IsException(py.SystemError, err) {
		t.Errorf("bad conversion error = %v, want SystemError", err)
	}
}

// TestBuildTemplateOpcode checks BUILD_TEMPLATE's stack handling, the
// Template it pushes and its SystemError cases.
func TestBuildTemplateOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(&Vm{}, 0)); !ok {
		t.Error("BUILD_TEMPLATE without a frame did not return SystemError")
	}
	vm := newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Tuple{py.String("a")})
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE underflow did not return SystemError")
	}
	// Non-tuple strings operand.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.String("not a tuple"))
	vm.PUSH(py.Tuple{})
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE non-tuple strings did not return SystemError")
	}
	// Non-tuple interpolations operand.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Tuple{py.String("")})
	vm.PUSH(py.String("not a tuple"))
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE non-tuple interpolations did not return SystemError")
	}
	// Success: strings below interpolations.
	vm = newTypeParamTestVm(nil, nil, nil)
	interp := &templatelib.Interpolation{Value: py.Int(1), Expression: py.String("x"), Conversion: py.None, FormatSpec: py.String("")}
	vm.PUSH(py.Tuple{py.String("a"), py.String("b")})
	vm.PUSH(py.Tuple{interp})
	if err := do_BUILD_TEMPLATE(vm, 0); err != nil {
		t.Fatalf("BUILD_TEMPLATE failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("stack len = %d, want 1", len(vm.frame.Stack))
	}
	tpl, ok := vm.frame.Stack[0].(*templatelib.Template)
	if !ok {
		t.Fatalf("pushed %T, want *templatelib.Template", vm.frame.Stack[0])
	}
	if len(tpl.Strings) != 2 || tpl.Strings[0] != py.String("a") || tpl.Strings[1] != py.String("b") {
		t.Errorf("Template.Strings = %v, want ('a', 'b')", tpl.Strings)
	}
	if len(tpl.Interpolations) != 1 || tpl.Interpolations[0] != interp {
		t.Errorf("Template.Interpolations = %v, want the interpolation", tpl.Interpolations)
	}
}
