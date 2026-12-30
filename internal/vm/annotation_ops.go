// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// VM handler for CPython 3.15's SET_FUNCTION_ATTRIBUTE opcode, used by the
// compiler to attach the PEP 649 __annotate__ function (flag 16) to a
// function object. The other flags (defaults, kwdefaults, annotations and
// closure) follow CPython 3.15's bit values so the opcode's documented shape
// is implemented; gpython's compiler still packs defaults, kwdefaults and
// closures into MAKE_FUNCTION, so only flag 16 is emitted today.
package vm

import "github.com/go-python/gpython/internal/pytypes"

// SET_FUNCTION_ATTRIBUTE flag values measured from CPython 3.15's dis output
// (`SET_FUNCTION_ATTRIBUTE 16 (annotate)`, `2 (kwdefaults)`, `1 (defaults)`,
// `8 (closure)`).
const (
	// setFunctionAttrDefaults is MAKE_FUNCTION flag 1: the value is the
	// positional defaults tuple.
	setFunctionAttrDefaults = 1
	// setFunctionAttrKwDefaults is MAKE_FUNCTION flag 2: the value is the
	// keyword-only defaults dict.
	setFunctionAttrKwDefaults = 2
	// setFunctionAttrAnnotations is MAKE_FUNCTION flag 4: the legacy
	// annotations dict attribute.
	setFunctionAttrAnnotations = 4
	// setFunctionAttrClosure is MAKE_FUNCTION flag 8: the value is the
	// closure tuple of cells.
	setFunctionAttrClosure = 8
	// setFunctionAttrAnnotate is MAKE_FUNCTION flag 16: the value is the
	// PEP 649 __annotate__ function (or None), matching CPython 3.15.
	setFunctionAttrAnnotate = 16
)

// do_SET_FUNCTION_ATTRIBUTE implements SET_FUNCTION_ATTRIBUTE. On the stack
// the attribute value is below the function (TOS is the function, TOS1 the
// value); the opcode sets the selected function attribute from arg and leaves
// the function on top, as CPython 3.15 does. The attribute flags are the
// MAKE_FUNCTION flag bits: 1 defaults, 2 kwdefaults, 4 annotations, 8 closure,
// 16 annotate.
func do_SET_FUNCTION_ATTRIBUTE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "SET_FUNCTION_ATTRIBUTE stack underflow")
	}
	value := vm.SECOND()
	fnObj := vm.TOP()
	fn, ok := fnObj.(*pytypes.Function)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError, "SET_FUNCTION_ATTRIBUTE expects a function")
	}
	switch arg {
	case setFunctionAttrDefaults:
		defaults, ok := value.(pytypes.Tuple)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "__defaults__ must be set to a tuple object")
		}
		fn.Defaults = defaults
	case setFunctionAttrKwDefaults:
		kwdefaults, ok := value.(pytypes.StringDict)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "__kwdefaults__ must be set to a dict object")
		}
		fn.KwDefaults = kwdefaults
	case setFunctionAttrAnnotations:
		annotations, ok := value.(pytypes.StringDict)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "__annotations__ must be set to a dict object")
		}
		fn.Annotations = annotations
		fn.Annotate = nil
	case setFunctionAttrClosure:
		closure, ok := value.(pytypes.Tuple)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "__closure__ must be set to a tuple object")
		}
		fn.Closure = closure
	case setFunctionAttrAnnotate:
		if err := fn.SetAnnotate(value); err != nil {
			return err
		}
	default:
		return pytypes.ExceptionNewf(pytypes.SystemError, "unknown SET_FUNCTION_ATTRIBUTE flag %d", arg)
	}
	vm.DROPN(2)
	vm.PUSH(fn)
	return nil
}
