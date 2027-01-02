// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package vm

import "github.com/go-python/gpython/internal/pytypes"

// refreshActiveException restores the caller's active handled exception when a
// bare raise runs in a called frame. CPython keeps the active exception in
// the thread state, so a bare raise inside a function called from an except
// block reraises the caller's exception.
//
// SMOKE-FIX: phase 63's carried Lib/shutil.py rmtree onexc hook does this and
// hit RuntimeError "No active exception to reraise".
func (vm *Vm) refreshActiveException() {
	if !vm.exc.IsSet() {
		if held := pytypes.GetHandledException(vm.context); held.IsSet() {
			vm.exc = held
		}
	}
}

// Do nothing code. Used as a placeholder by the bytecode optimizer.
func do_NOP(vm *Vm, arg int32) error {
	return nil
}

// Removes the top-of-stack (TOS) item.
func do_POP_TOP(vm *Vm, arg int32) error {
	vm.DROPN(1)
	return nil
}
