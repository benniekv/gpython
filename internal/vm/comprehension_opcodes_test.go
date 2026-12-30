// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 23 opcode handlers LOAD_FAST_AND_CLEAR and END_FOR and
// the FOR_ITER/END_FOR pairing they rely on.

package vm

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// newOpcodeTestVm builds a minimal Vm with one frame holding varnames and
// local slots for direct opcode-handler tests.
func newOpcodeTestVm(varnames []string, locals pytypes.Tuple) *Vm {
	code := &pytypes.Code{Varnames: varnames, Nlocals: int32(len(varnames))}
	frame := &pytypes.Frame{
		Code:      code,
		LocalVars: locals,
		Stack:     make([]pytypes.Object, 0, 4),
	}
	return &Vm{frame: frame}
}

// TestLoadFastAndClearOpcode checks CPython 3.15.2 LOAD_FAST_AND_CLEAR
// semantics: the local's previous value (or nil when unbound) is pushed and
// the slot is cleared, and an out-of-range slot returns a SystemError.
func TestLoadFastAndClearOpcode(t *testing.T) {
	vm := newOpcodeTestVm([]string{"x"}, pytypes.Tuple{nil})
	if err := do_LOAD_FAST_AND_CLEAR(vm, 0); err != nil {
		t.Fatalf("unbound LOAD_FAST_AND_CLEAR failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != nil {
		t.Errorf("unbound stack = %#v, want [nil]", vm.frame.Stack)
	}
	if vm.frame.LocalVars[0] != nil {
		t.Errorf("unbound local = %#v, want nil", vm.frame.LocalVars[0])
	}

	vm = newOpcodeTestVm([]string{"x"}, pytypes.Tuple{pytypes.Int(7)})
	if err := do_LOAD_FAST_AND_CLEAR(vm, 0); err != nil {
		t.Fatalf("bound LOAD_FAST_AND_CLEAR failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("bound stack = %#v, want one item", vm.frame.Stack)
	}
	if got, ok := vm.frame.Stack[0].(pytypes.Int); !ok || got != 7 {
		t.Errorf("pushed value = %#v, want pytypes.Int(7)", vm.frame.Stack[0])
	}
	if vm.frame.LocalVars[0] != nil {
		t.Errorf("cleared local = %#v, want nil", vm.frame.LocalVars[0])
	}

	// A nil value pushed by LOAD_FAST_AND_CLEAR is stored back unchanged by
	// STORE_FAST, which is how the compiler restores an unbound target.
	vm.frame.LocalVars[0] = pytypes.Int(9)
	if err := do_LOAD_FAST_AND_CLEAR(vm, 0); err != nil {
		t.Fatalf("LOAD_FAST_AND_CLEAR failed: %v", err)
	}
	vm.frame.Stack = vm.frame.Stack[:0]
	vm.PUSH(nil)
	if err := do_STORE_FAST(vm, 0); err != nil {
		t.Fatalf("STORE_FAST nil failed: %v", err)
	}
	if vm.frame.LocalVars[0] != nil {
		t.Errorf("STORE_FAST nil set local = %#v, want nil", vm.frame.LocalVars[0])
	}

	vm = newOpcodeTestVm([]string{"x"}, pytypes.Tuple{nil})
	err := do_LOAD_FAST_AND_CLEAR(vm, 5)
	if err == nil {
		t.Fatal("out-of-range LOAD_FAST_AND_CLEAR succeeded, want SystemError")
	}
	if text, ok := systemErrorText(err); !ok || !strings.Contains(text, "bad local variable index") {
		t.Errorf("out-of-range error = %v (text %q, ok %v)", err, text, ok)
	}
}

// TestEndForOpcode checks that END_FOR removes TOS (CPython 3.15.2 documents
// it as equivalent to POP_TOP) and that an empty stack returns a SystemError.
func TestEndForOpcode(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(1))
	vm.PUSH(pytypes.Int(2))
	if err := do_END_FOR(vm, 0); err != nil {
		t.Fatalf("END_FOR failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("stack after END_FOR = %#v, want one item", vm.frame.Stack)
	}
	if got, ok := vm.frame.Stack[0].(pytypes.Int); !ok || got != 1 {
		t.Errorf("remaining item = %#v, want pytypes.Int(1)", vm.frame.Stack[0])
	}

	err := do_END_FOR(newOpcodeTestVm(nil, nil), 0)
	if err == nil {
		t.Fatal("empty END_FOR succeeded, want SystemError")
	}
	if text, ok := systemErrorText(err); !ok || !strings.Contains(text, "stack underflow") {
		t.Errorf("empty END_FOR error = %v (text %q, ok %v)", err, text, ok)
	}
}

// TestForIterEndForPairing checks the gpython pairing: FOR_ITER leaves the
// iterator on the stack when it is exhausted and jumps, and the matching
// END_FOR pops it; a yielded item is pushed above the iterator.
func TestForIterEndForPairing(t *testing.T) {
	it, err := pytypes.Iter(pytypes.NewListFromItems(nil))
	if err != nil {
		t.Fatalf("Iter failed: %v", err)
	}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	if err := do_FOR_ITER(vm, 0); err != nil {
		t.Fatalf("FOR_ITER failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != it {
		t.Errorf("stack after exhausted FOR_ITER = %#v, want iterator retained", vm.frame.Stack)
	}
	if err := do_END_FOR(vm, 0); err != nil {
		t.Fatalf("END_FOR after FOR_ITER failed: %v", err)
	}
	if len(vm.frame.Stack) != 0 {
		t.Errorf("stack after END_FOR = %#v, want empty", vm.frame.Stack)
	}

	it, err = pytypes.Iter(pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(3)}))
	if err != nil {
		t.Fatalf("Iter failed: %v", err)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	if err := do_FOR_ITER(vm, 0); err != nil {
		t.Fatalf("FOR_ITER yielded item failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 {
		t.Fatalf("stack after FOR_ITER yield = %#v, want iterator and item", vm.frame.Stack)
	}
	if got, ok := vm.frame.Stack[1].(pytypes.Int); !ok || got != 3 {
		t.Errorf("yielded item = %#v, want pytypes.Int(3)", vm.frame.Stack[1])
	}
}
