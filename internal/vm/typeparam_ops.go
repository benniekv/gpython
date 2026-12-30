// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// VM handlers for the PEP 695 type parameter and type statement opcodes.
//
// CPython 3.15 implements these operations through CALL_INTRINSIC_1/2 with
// INTRINSIC_TYPEVAR, INTRINSIC_TYPEALIAS, INTRINSIC_SET_FUNCTION_TYPE_PARAMS
// and the related intrinsics. gpython has no intrinsic opcodes, so each
// operation has its own opcode at numbers 195..200 and the compiler emits it
// directly.
package vm

import "github.com/go-python/gpython/internal/py"

// do_LOAD_LOCALS pushes the current frame's namespace mapping onto the stack.
// The class body compiler stores it in the hidden __classdict__ cell so PEP
// 695 annotation scopes nested in the class can see the class namespace.
func do_LOAD_LOCALS(vm *Vm, arg int32) error {
	if vm == nil || vm.frame == nil {
		return py.ExceptionNewf(py.SystemError, "LOAD_LOCALS outside a frame")
	}
	vm.PUSH(vm.frame.Locals)
	return nil
}

// do_LOAD_FROM_DICT_OR_GLOBALS implements CPython 3.15's opcode of the same
// name: it pops the mapping on TOS, looks up co_names[namei] in it, and falls
// back to the frame's globals and builtins when the mapping does not contain
// the name.
func do_LOAD_FROM_DICT_OR_GLOBALS(vm *Vm, namei int32) error {
	if !callStackHas(vm, 1) {
		return py.ExceptionNewf(py.SystemError, "LOAD_FROM_DICT_OR_GLOBALS stack underflow")
	}
	mapping := vm.POP()
	name := vm.frame.Code.Names[namei]
	if dict, ok := mapping.(py.StringDict); ok {
		if obj, found := dict.Get(name); found {
			if lz, isLazy := obj.(*py.LazyImport); isLazy {
				var err error
				obj, err = py.ReifyLazyImport(vm.frame.Context, lz, name, dict)
				if err != nil {
					return err
				}
			}
			vm.PUSH(obj)
			return nil
		}
	} else {
		obj, err := py.GetItem(mapping, py.String(name))
		if err == nil {
			vm.PUSH(obj)
			return nil
		}
		if !py.IsException(py.KeyError, err) {
			return err
		}
	}
	if obj, ok := vm.frame.Globals.Get(name); ok {
		if lz, isLazy := obj.(*py.LazyImport); isLazy {
			var err error
			obj, err = py.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Globals)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	if obj, ok := vm.frame.Builtins.Get(name); ok {
		if lz, isLazy := obj.(*py.LazyImport); isLazy {
			var err error
			obj, err = py.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Builtins)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	return py.ExceptionNewf(py.NameError, nameErrorMsg, name)
}

// do_BUILD_TYPE_PARAM builds a TypeVar, TypeVarTuple or ParamSpec. The stack
// holds the name string, the bound thunk (or None) and the default thunk (or
// None), in that order; the argument selects the kind (0 TypeVar, 1
// TypeVarTuple, 2 ParamSpec).
func do_BUILD_TYPE_PARAM(vm *Vm, arg int32) error {
	if !callStackHas(vm, 3) {
		return py.ExceptionNewf(py.SystemError, "BUILD_TYPE_PARAM stack underflow")
	}
	defaultThunk := vm.POP()
	boundThunk := vm.POP()
	nameObj := vm.POP()
	name, ok := nameObj.(py.String)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "BUILD_TYPE_PARAM name is not a string")
	}
	var bound, def py.Object
	if boundThunk != py.None {
		bound = boundThunk
	}
	if defaultThunk != py.None {
		def = defaultThunk
	}
	obj, err := py.NewTypeParam(int(arg), string(name), bound, def)
	if err != nil {
		return err
	}
	vm.PUSH(obj)
	return nil
}

// do_MAKE_TYPE_ALIAS builds a typing.TypeAliasType. The stack holds the type
// parameter tuple, the lazy value thunk, the alias name and the qualified
// name, in that order. The defining module is the current frame's
// __name__ global when present and a string, otherwise None (CPython reports
// None for an alias created in exec() globals without __name__).
func do_MAKE_TYPE_ALIAS(vm *Vm, arg int32) error {
	if !callStackHas(vm, 4) {
		return py.ExceptionNewf(py.SystemError, "MAKE_TYPE_ALIAS stack underflow")
	}
	qualnameObj := vm.POP()
	nameObj := vm.POP()
	thunk := vm.POP()
	paramsObj := vm.POP()
	qualname, ok := qualnameObj.(py.String)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "MAKE_TYPE_ALIAS qualname is not a string")
	}
	name, ok := nameObj.(py.String)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "MAKE_TYPE_ALIAS name is not a string")
	}
	params, ok := paramsObj.(py.Tuple)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "MAKE_TYPE_ALIAS type params are not a tuple")
	}
	var module py.Object = py.None
	if modObj, ok := vm.frame.Globals.Get("__name__"); ok {
		if modStr, isString := modObj.(py.String); isString {
			module = modStr
		}
	}
	vm.PUSH(py.NewTypeAliasType(string(name), string(qualname), module, params, thunk))
	return nil
}

// do_SET_FUNCTION_TYPE_PARAMS sets __type_params__ on the function below the
// type parameter tuple on the stack and leaves the function on top.
func do_SET_FUNCTION_TYPE_PARAMS(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return py.ExceptionNewf(py.SystemError, "SET_FUNCTION_TYPE_PARAMS stack underflow")
	}
	fnObj := vm.POP()
	paramsObj := vm.POP()
	fn, ok := fnObj.(*py.Function)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "SET_FUNCTION_TYPE_PARAMS expects a function")
	}
	params, ok := paramsObj.(py.Tuple)
	if !ok {
		return py.ExceptionNewf(py.SystemError, "SET_FUNCTION_TYPE_PARAMS expects a tuple")
	}
	fn.TypeParams = params
	vm.PUSH(fn)
	return nil
}

// do_UNPACKED_ALIAS replaces TOS with the starred generic alias used by a
// PEP 696 TypeVarTuple default such as *tuple[int, ...].
func do_UNPACKED_ALIAS(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return py.ExceptionNewf(py.SystemError, "UNPACKED_ALIAS stack underflow")
	}
	vm.SET_TOP(py.NewUnpackedAlias(vm.TOP()))
	return nil
}
