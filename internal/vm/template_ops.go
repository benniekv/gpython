// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// VM handlers for the PEP 750 t-string opcodes.
//
// CPython 3.15 builds the runtime Template and Interpolation objects with
// BUILD_INTERPOLATION and BUILD_TEMPLATE (Python/bytecodes.c).  gpython has
// its own opcode numbers (201 and 202) with the same stack shape and the same
// BUILD_INTERPOLATION argument packing.
package vm

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/templatelib"
)

// do_BUILD_INTERPOLATION builds the string.templatelib.Interpolation for one
// replacement field.  The stack holds the value, the expression source
// string and, when bit 0 of the argument is set, the format specification
// string; the three (or two) operands are replaced by the Interpolation.
// Bits 2..3 of the argument hold the conversion code (0 none, 1 's', 2 'r',
// 3 'a').  An unknown conversion code is a SystemError, as in CPython.
func do_BUILD_INTERPOLATION(vm *Vm, arg int32) error {
	hasFormat := arg&1 != 0
	conversion := int(arg >> 2)
	needed := 2
	if hasFormat {
		needed = 3
	}
	if !callStackHas(vm, needed) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BUILD_INTERPOLATION stack underflow")
	}
	format := pytypes.Object(pytypes.String(""))
	if hasFormat {
		format = vm.POP()
	}
	expression := vm.POP()
	value := vm.POP()
	interpolation, err := templatelib.BuildInterpolation(value, expression, conversion, format)
	if err != nil {
		return err
	}
	vm.PUSH(interpolation)
	return nil
}

// do_BUILD_TEMPLATE builds the string.templatelib.Template from the
// interpolations tuple on TOS and the strings tuple below it.  Malformed
// bytecode whose operands are not tuples is a SystemError rather than a Go
// type-assertion panic; compiled t-strings always push tuples.
func do_BUILD_TEMPLATE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BUILD_TEMPLATE stack underflow")
	}
	interpolationsObj := vm.POP()
	stringsObj := vm.POP()
	interpolations, ok := interpolationsObj.(pytypes.Tuple)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BUILD_TEMPLATE interpolations must be a tuple, not %s",
			interpolationsObj.Type().Name)
	}
	stringsTuple, ok := stringsObj.(pytypes.Tuple)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BUILD_TEMPLATE strings must be a tuple, not %s",
			stringsObj.Type().Name)
	}
	vm.PUSH(templatelib.BuildTemplate(stringsTuple, interpolations))
	return nil
}
