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

	"github.com/go-python/gpython/internal/python"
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
	vm.PUSH(python.Int(7))
	vm.PUSH(python.String("x"))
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
	if interp.Value != python.Int(7) || interp.Expression != python.String("x") ||
		interp.Conversion != python.None || interp.FormatSpec != python.String("") {
		t.Errorf("Interpolation = %+v, want value 7 expression x None ''", interp)
	}

	// Format spec present with conversion 'r' (arg 2|1|(2<<2) = 11).
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(python.String("hi"))
	vm.PUSH(python.String("x"))
	vm.PUSH(python.String(">10"))
	if err := do_BUILD_INTERPOLATION(vm, 11); err != nil {
		t.Fatalf("BUILD_INTERPOLATION(11) failed: %v", err)
	}
	interp = vm.frame.Stack[0].(*templatelib.Interpolation)
	if interp.Value != python.String("hi") || interp.Conversion != python.String("r") ||
		interp.FormatSpec != python.String(">10") {
		t.Errorf("Interpolation = %+v, want hi 'r' >10", interp)
	}

	// Conversions 's' (1<<2) and 'a' (3<<2).
	for _, test := range []struct {
		arg  int32
		want python.Object
	}{
		{2 | (1 << 2), python.String("s")},
		{2 | (3 << 2), python.String("a")},
	} {
		vm = newTypeParamTestVm(nil, nil, nil)
		vm.PUSH(python.Int(1))
		vm.PUSH(python.String("e"))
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
	vm.PUSH(python.Int(1))
	vm.PUSH(python.String("e"))
	err := do_BUILD_INTERPOLATION(vm, 2|(7<<2))
	if !python.IsException(python.SystemError, err) {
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
	vm.PUSH(python.Tuple{python.String("a")})
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE underflow did not return SystemError")
	}
	// Non-tuple strings operand.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(python.String("not a tuple"))
	vm.PUSH(python.Tuple{})
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE non-tuple strings did not return SystemError")
	}
	// Non-tuple interpolations operand.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(python.Tuple{python.String("")})
	vm.PUSH(python.String("not a tuple"))
	if _, ok := systemErrorText(do_BUILD_TEMPLATE(vm, 0)); !ok {
		t.Error("BUILD_TEMPLATE non-tuple interpolations did not return SystemError")
	}
	// Success: strings below interpolations.
	vm = newTypeParamTestVm(nil, nil, nil)
	interp := &templatelib.Interpolation{Value: python.Int(1), Expression: python.String("x"), Conversion: python.None, FormatSpec: python.String("")}
	vm.PUSH(python.Tuple{python.String("a"), python.String("b")})
	vm.PUSH(python.Tuple{interp})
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
	if len(tpl.Strings) != 2 || tpl.Strings[0] != python.String("a") || tpl.Strings[1] != python.String("b") {
		t.Errorf("Template.Strings = %v, want ('a', 'b')", tpl.Strings)
	}
	if len(tpl.Interpolations) != 1 || tpl.Interpolations[0] != interp {
		t.Errorf("Template.Interpolations = %v, want the interpolation", tpl.Interpolations)
	}
}
