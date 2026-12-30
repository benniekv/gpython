// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 24 opcode handlers: CHECK_EG_MATCH, CHECK_EXC_MATCH,
// PUSH_EXC_INFO, CLEANUP_THROW, RERAISE, WITH_EXCEPT_START, COPY, SWAP,
// RESUME, PREP_RERAISE_STAR and the POP_JUMP_IF_NONE / POP_JUMP_IF_NOT_NONE
// branches, plus their stack checks.

package vm

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// newVMException constructs an exception instance through its type.
func newVMException(t *testing.T, typ *pytypes.Type, args ...pytypes.Object) *pytypes.Exception {
	t.Helper()
	obj, err := pytypes.Call(typ, pytypes.Tuple(args), pytypes.StringDict{})
	if err != nil {
		t.Fatalf("call %s failed: %v", typ.Name, err)
	}
	e, ok := obj.(*pytypes.Exception)
	if !ok {
		t.Fatalf("call %s returned %T, want *pytypes.Exception", typ.Name, obj)
	}
	return e
}

// newVMExceptionGroup constructs an ExceptionGroup with msg and items.
func newVMExceptionGroup(t *testing.T, msg string, items ...pytypes.Object) *pytypes.Exception {
	t.Helper()
	obj, err := pytypes.Call(pytypes.ExceptionGroup, pytypes.Tuple{pytypes.String(msg), pytypes.NewListFromItems(items)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("ExceptionGroup(%q) failed: %v", msg, err)
	}
	return obj.(*pytypes.Exception)
}

// TestCopyAndSwapOpcodes checks CPython 3.11+ COPY(n)/SWAP(n) indexing:
// COPY pushes PEEK(n), SWAP exchanges TOS with PEEK(n), and out-of-range
// indexes return a SystemError.
func TestCopyAndSwapOpcodes(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(1))
	vm.PUSH(pytypes.Int(2))
	vm.PUSH(pytypes.Int(3))
	if err := do_COPY(vm, 2); err != nil {
		t.Fatalf("COPY 2 failed: %v", err)
	}
	if len(vm.frame.Stack) != 4 || vm.frame.Stack[3] != pytypes.Int(2) {
		t.Errorf("stack after COPY 2 = %#v, want [..., 2]", vm.frame.Stack)
	}
	if err := do_SWAP(vm, 2); err != nil {
		t.Fatalf("SWAP 2 failed: %v", err)
	}
	// Before SWAP 2: [1,2,3,2]; TOS=2, PEEK(2)=3 -> [1,2,2,3].
	if len(vm.frame.Stack) != 4 || vm.frame.Stack[2] != pytypes.Int(2) || vm.frame.Stack[3] != pytypes.Int(3) {
		t.Errorf("stack after SWAP 2 = %#v, want [1,2,2,3]", vm.frame.Stack)
	}
	if err := do_SWAP(vm, 1); err != nil {
		t.Errorf("SWAP 1 failed: %v", err)
	}
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"COPY 0", func() error { return do_COPY(vm, 0) }},
		{"COPY 9", func() error { return do_COPY(vm, 9) }},
		{"SWAP 0", func() error { return do_SWAP(vm, 0) }},
		{"SWAP 9", func() error { return do_SWAP(vm, 9) }},
	} {
		err := tc.run()
		if _, ok := systemErrorText(err); !ok {
			t.Errorf("%s error = %v, want SystemError", tc.name, err)
		}
	}
}

// TestPopJumpIfNone checks POP_JUMP_IF_NONE and POP_JUMP_IF_NOT_NONE pop TOS
// and jump absolutely exactly when the None test holds.
func TestPopJumpIfNone(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.frame.Lasti = 1
	vm.PUSH(pytypes.None)
	if err := do_POP_JUMP_IF_NONE(vm, 42); err != nil {
		t.Fatalf("POP_JUMP_IF_NONE failed: %v", err)
	}
	if vm.frame.Lasti != 42 || len(vm.frame.Stack) != 0 {
		t.Errorf("None jump: Lasti=%d stack=%#v, want 42 and empty", vm.frame.Lasti, vm.frame.Stack)
	}
	vm.frame.Lasti = 1
	vm.PUSH(pytypes.Int(1))
	if err := do_POP_JUMP_IF_NONE(vm, 42); err != nil {
		t.Fatalf("POP_JUMP_IF_NONE non-None failed: %v", err)
	}
	if vm.frame.Lasti != 1 || len(vm.frame.Stack) != 0 {
		t.Errorf("non-None jump: Lasti=%d stack=%#v, want 1 and empty", vm.frame.Lasti, vm.frame.Stack)
	}
	vm.frame.Lasti = 1
	vm.PUSH(pytypes.Int(1))
	if err := do_POP_JUMP_IF_NOT_NONE(vm, 42); err != nil {
		t.Fatalf("POP_JUMP_IF_NOT_NONE failed: %v", err)
	}
	if vm.frame.Lasti != 42 || len(vm.frame.Stack) != 0 {
		t.Errorf("not-None jump: Lasti=%d stack=%#v, want 42 and empty", vm.frame.Lasti, vm.frame.Stack)
	}
	vm.frame.Lasti = 1
	vm.PUSH(pytypes.None)
	if err := do_POP_JUMP_IF_NOT_NONE(vm, 42); err != nil {
		t.Fatalf("POP_JUMP_IF_NOT_NONE None failed: %v", err)
	}
	if vm.frame.Lasti != 1 {
		t.Errorf("None not-jump: Lasti=%d, want 1", vm.frame.Lasti)
	}
	if err := do_POP_JUMP_IF_NONE(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("empty POP_JUMP_IF_NONE succeeded, want SystemError")
	}
	if err := do_POP_JUMP_IF_NOT_NONE(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("empty POP_JUMP_IF_NOT_NONE succeeded, want SystemError")
	}
}

// TestCheckExcMatchOpcode checks CHECK_EXC_MATCH leaves the exception, pushes
// the match bool, and reports CPython 3.15's TypeError for a non-exception
// type.
func TestCheckExcMatchOpcode(t *testing.T) {
	exc := newVMException(t, pytypes.ValueError, pytypes.Int(1))
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(exc)
	vm.PUSH(pytypes.ValueError)
	if err := do_CHECK_EXC_MATCH(vm, 0); err != nil {
		t.Fatalf("CHECK_EXC_MATCH failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != exc || vm.frame.Stack[1] != pytypes.True {
		t.Errorf("stack = %#v, want [exc, True]", vm.frame.Stack)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(exc)
	vm.PUSH(pytypes.TypeError)
	if err := do_CHECK_EXC_MATCH(vm, 0); err != nil {
		t.Fatalf("CHECK_EXC_MATCH false failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[1] != pytypes.False {
		t.Errorf("stack = %#v, want [exc, False]", vm.frame.Stack)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(exc)
	vm.PUSH(pytypes.Int(1))
	err := do_CHECK_EXC_MATCH(vm, 0)
	if err == nil {
		t.Fatal("CHECK_EXC_MATCH with int succeeded")
	}
	if !strings.Contains(err.Error(), "catching classes that do not inherit from BaseException is not allowed") {
		t.Errorf("error = %v", err)
	}
	if err := do_CHECK_EXC_MATCH(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("CHECK_EXC_MATCH underflow succeeded, want SystemError")
	}
}

// TestPushExcInfoOpcode checks PUSH_EXC_INFO pops the exception, sets it as
// the active exception and pushes the previous active value then the new
// exception.
func TestPushExcInfoOpcode(t *testing.T) {
	oldExc := newVMException(t, pytypes.TypeError, pytypes.Int(9))
	newExc := newVMException(t, pytypes.ValueError, pytypes.Int(1))
	vm := newOpcodeTestVm(nil, nil)
	vm.exc.Type = oldExc.Type()
	vm.exc.Value = oldExc
	vm.PUSH(newExc)
	if err := do_PUSH_EXC_INFO(vm, 0); err != nil {
		t.Fatalf("PUSH_EXC_INFO failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != oldExc || vm.frame.Stack[1] != newExc {
		t.Errorf("stack = %#v, want [old, new]", vm.frame.Stack)
	}
	if vm.exc.Value != newExc || vm.exc.Type != pytypes.ValueError {
		t.Errorf("vm.exc = (%v, %#v), want (ValueError, newExc)", vm.exc.Type, vm.exc.Value)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(newExc)
	if err := do_PUSH_EXC_INFO(vm, 0); err != nil {
		t.Fatalf("PUSH_EXC_INFO with no previous failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != pytypes.None {
		t.Errorf("stack = %#v, want [None, new]", vm.frame.Stack)
	}
	if err := do_PUSH_EXC_INFO(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("PUSH_EXC_INFO underflow succeeded, want SystemError")
	}
}

// TestCheckEgMatchOpcode checks CHECK_EG_MATCH's stack layout and active
// exception update for a full match, a partial split, a naked exception, None
// and an invalid handler type.
func TestCheckEgMatchOpcode(t *testing.T) {
	group := newVMExceptionGroup(t, "m",
		newVMException(t, pytypes.ValueError, pytypes.Int(1)),
		newVMException(t, pytypes.TypeError, pytypes.Int(2)))

	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(group)
	vm.PUSH(pytypes.ValueError)
	if err := do_CHECK_EG_MATCH(vm, 0); err != nil {
		t.Fatalf("CHECK_EG_MATCH failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 {
		t.Fatalf("stack = %#v, want [rest, match]", vm.frame.Stack)
	}
	match, ok := vm.frame.Stack[1].(*pytypes.Exception)
	if !ok || vm.frame.Stack[0] == pytypes.None {
		t.Fatalf("result = %#v, want a partial match and non-None rest", vm.frame.Stack)
	}
	if match.Type().Name != "ExceptionGroup" {
		t.Fatalf("match type = %s, want ExceptionGroup", match.Type().Name)
	}
	if vm.exc.Value != match || vm.exc.Type != pytypes.ExceptionGroup {
		t.Errorf("vm.exc after match = (%v, %#v), want (ExceptionGroup, match)", vm.exc.Type, vm.exc.Value)
	}

	// A naked exception matching is wrapped in ExceptionGroup("", (exc,)).
	naked := newVMException(t, pytypes.ValueError, pytypes.Int(5))
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(naked)
	vm.PUSH(pytypes.ValueError)
	if err := do_CHECK_EG_MATCH(vm, 0); err != nil {
		t.Fatalf("CHECK_EG_MATCH naked failed: %v", err)
	}
	if vm.frame.Stack[0] != pytypes.None {
		t.Errorf("naked rest = %#v, want None", vm.frame.Stack[0])
	}
	str, err := pytypes.StrAsString(vm.frame.Stack[1])
	if err != nil || str != " (1 sub-exception)" {
		t.Errorf("naked match str = %q (err %v)", str, err)
	}

	// None as the current exception matches nothing.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.None)
	vm.PUSH(pytypes.ValueError)
	if err := do_CHECK_EG_MATCH(vm, 0); err != nil {
		t.Fatalf("CHECK_EG_MATCH None failed: %v", err)
	}
	if vm.frame.Stack[0] != pytypes.None || vm.frame.Stack[1] != pytypes.None {
		t.Errorf("None match result = %#v, want [None, None]", vm.frame.Stack)
	}

	// Invalid type and ExceptionGroup class errors come from
	// pytypes.ExceptionGroupMatch.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(group)
	vm.PUSH(pytypes.Int(1))
	err = do_CHECK_EG_MATCH(vm, 0)
	if err == nil || !strings.Contains(err.Error(), "catching classes") {
		t.Errorf("invalid type error = %v", err)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(group)
	vm.PUSH(pytypes.ExceptionGroup)
	err = do_CHECK_EG_MATCH(vm, 0)
	if err == nil || !strings.Contains(err.Error(), "catching ExceptionGroup with except*") {
		t.Errorf("ExceptionGroup class error = %v", err)
	}
	if err := do_CHECK_EG_MATCH(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("CHECK_EG_MATCH underflow succeeded, want SystemError")
	}
}

// TestReraiseOpcode checks RERAISE 0 pops the exception and returns it as the
// Go error, and RERAISE with oparg consumes saved slots as documented.
func TestReraiseOpcode(t *testing.T) {
	exc := newVMException(t, pytypes.ValueError, pytypes.Int(3))
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(exc)
	err := do_RERAISE(vm, 0)
	if err == nil {
		t.Fatal("RERAISE 0 succeeded")
	}
	if e, ok := err.(*pytypes.Exception); !ok || e != exc {
		t.Errorf("RERAISE 0 error = %#v, want the exception", err)
	}
	if len(vm.frame.Stack) != 0 {
		t.Errorf("stack after RERAISE = %#v, want empty", vm.frame.Stack)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(7)) // saved lasti slot consumed by RERAISE 1
	vm.PUSH(exc)
	if err := do_RERAISE(vm, 1); err == nil {
		t.Fatal("RERAISE 1 succeeded")
	}
	if len(vm.frame.Stack) != 0 {
		t.Errorf("stack after RERAISE 1 = %#v, want empty", vm.frame.Stack)
	}
	if err := do_RERAISE(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("RERAISE underflow succeeded, want SystemError")
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.None)
	if err := do_RERAISE(vm, 0); err == nil {
		t.Error("RERAISE of None succeeded, want SystemError")
	}
}

// TestResumeOpcode checks RESUME is a no-op for gpython.
func TestResumeOpcode(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(1))
	if err := do_RESUME(vm, 0); err != nil {
		t.Errorf("RESUME failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != pytypes.Int(1) {
		t.Errorf("stack after RESUME = %#v, want unchanged", vm.frame.Stack)
	}
}

// TestCleanupThrowOpcode checks CLEANUP_THROW replaces StopIteration with
// (None, null_in, StopIteration.value) and reraises other exceptions.
func TestCleanupThrowOpcode(t *testing.T) {
	stop := newVMException(t, pytypes.StopIteration, pytypes.Int(7))
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.None) // sub_iter
	vm.PUSH(pytypes.String("null_in"))
	vm.PUSH(pytypes.Int(0)) // last_sent_val
	vm.PUSH(stop)
	if err := do_CLEANUP_THROW(vm, 0); err != nil {
		t.Fatalf("CLEANUP_THROW StopIteration failed: %v", err)
	}
	if len(vm.frame.Stack) != 3 ||
		vm.frame.Stack[0] != pytypes.None || vm.frame.Stack[1] != pytypes.String("null_in") ||
		vm.frame.Stack[2] != pytypes.Int(7) {
		t.Errorf("stack after CLEANUP_THROW = %#v, want [None, null_in, 7]", vm.frame.Stack)
	}
	other := newVMException(t, pytypes.ValueError, pytypes.Int(1))
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.None)
	vm.PUSH(pytypes.None)
	vm.PUSH(pytypes.Int(0))
	vm.PUSH(other)
	if err := do_CLEANUP_THROW(vm, 0); err == nil {
		t.Fatal("CLEANUP_THROW non-StopIteration succeeded, want reraise")
	}
	if err := do_CLEANUP_THROW(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("CLEANUP_THROW underflow succeeded, want SystemError")
	}
}

// recordingCallable is a Go callable recording its arguments for the
// WITH_EXCEPT_START test.
type recordingCallable struct {
	args pytypes.Tuple
}

// Type reports the callable as a plain Python object.
func (c *recordingCallable) Type() *pytypes.Type { return pytypes.ObjectType }

// M__call__ records the arguments and returns None.
func (c *recordingCallable) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	c.args = args
	return pytypes.None, nil
}

// TestWithExceptStartOpcode checks WITH_EXCEPT_START calls the exit function
// with the exception type, value and traceback, passes exit_self when it is
// present, and pushes the result above the five inputs.
func TestWithExceptStartOpcode(t *testing.T) {
	exc := newVMException(t, pytypes.ValueError, pytypes.Int(1))
	cb := &recordingCallable{}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(cb)
	vm.PUSH(pytypes.None)   // exit_self absent
	vm.PUSH(pytypes.Int(0)) // lasti
	vm.PUSH(pytypes.None)   // unused previous exception
	vm.PUSH(exc)
	if err := do_WITH_EXCEPT_START(vm, 0); err != nil {
		t.Fatalf("WITH_EXCEPT_START failed: %v", err)
	}
	if len(vm.frame.Stack) != 6 || vm.frame.Stack[5] != pytypes.None {
		t.Errorf("stack = %#v, want five inputs plus result None", vm.frame.Stack)
	}
	if len(cb.args) != 3 || cb.args[0] != pytypes.ValueError || cb.args[1] != exc || cb.args[2] != pytypes.None {
		t.Errorf("called with %#v, want [ValueError, exc, None]", cb.args)
	}
	self := pytypes.String("self")
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(cb)
	vm.PUSH(self)
	vm.PUSH(pytypes.Int(0))
	vm.PUSH(pytypes.None)
	vm.PUSH(exc)
	if err := do_WITH_EXCEPT_START(vm, 0); err != nil {
		t.Fatalf("WITH_EXCEPT_START with self failed: %v", err)
	}
	if len(cb.args) != 4 || cb.args[0] != self || cb.args[1] != pytypes.ValueError {
		t.Errorf("called with %#v, want [self, ValueError, exc, None]", cb.args)
	}
	bad := newOpcodeTestVm(nil, nil)
	bad.PUSH(cb)
	bad.PUSH(pytypes.None)
	bad.PUSH(pytypes.Int(0))
	bad.PUSH(pytypes.None)
	bad.PUSH(pytypes.Int(1))
	if err := do_WITH_EXCEPT_START(bad, 0); err == nil {
		t.Error("WITH_EXCEPT_START with non-exception succeeded, want TypeError")
	}
	if err := do_WITH_EXCEPT_START(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("WITH_EXCEPT_START underflow succeeded, want SystemError")
	}
}

// TestPrepReraiseStarOpcode checks PREP_RERAISE_STAR pops the exceptions list
// and original exception and pushes the result: None when nothing is left, the
// single new exception itself, a projected reraised group, and a new group
// when a raised exception and a remainder coexist.
func TestPrepReraiseStarOpcode(t *testing.T) {
	v1 := newVMException(t, pytypes.ValueError, pytypes.Int(1))
	t2 := newVMException(t, pytypes.TypeError, pytypes.Int(2))
	orig := newVMExceptionGroup(t, "m", v1, t2)

	// [orig, [None]] -> None
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(orig)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{pytypes.None}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR none failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != pytypes.None {
		t.Errorf("result = %#v, want [None]", vm.frame.Stack)
	}

	// Naked original: returns the single entry (None or the exception).
	naked := newVMException(t, pytypes.ValueError, pytypes.Int(5))
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(naked)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{pytypes.None}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR naked None failed: %v", err)
	}
	if vm.frame.Stack[0] != pytypes.None {
		t.Errorf("naked None result = %#v, want None", vm.frame.Stack[0])
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(naked)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{naked, pytypes.None}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR naked exc failed: %v", err)
	}
	if vm.frame.Stack[0] != naked {
		t.Errorf("naked result = %#v, want the exception itself", vm.frame.Stack[0])
	}

	// Group with the original reraised whole (same metadata): projection
	// yields the original structure.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(orig)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{orig}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR projection failed: %v", err)
	}
	got, ok := vm.frame.Stack[0].(*pytypes.Exception)
	if !ok {
		t.Fatalf("projection result = %#v, want *pytypes.Exception", vm.frame.Stack[0])
	}
	str, err := pytypes.StrAsString(got)
	if err != nil || str != "m (2 sub-exceptions)" {
		t.Errorf("projection str = %q (err %v), want m (2 sub-exceptions)", str, err)
	}

	// A newly raised exception with metadata different from orig is returned
	// alone when nothing else is listed, and wrapped with the remainder when
	// both exist.
	raised := newVMException(t, pytypes.KeyError, pytypes.String("k"))
	raised.Traceback = &pytypes.Traceback{Frame: &pytypes.Frame{Code: &pytypes.Code{Name: "different"}}}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(orig)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{raised}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR raised failed: %v", err)
	}
	if vm.frame.Stack[0] != raised {
		t.Errorf("single raised result = %#v, want raised itself", vm.frame.Stack[0])
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(orig)
	vm.PUSH(pytypes.NewListFromItems([]pytypes.Object{raised, orig}))
	if err := do_PREP_RERAISE_STAR(vm, 0); err != nil {
		t.Fatalf("PREP_RERAISE_STAR raised+remainder failed: %v", err)
	}
	combined, ok := vm.frame.Stack[0].(*pytypes.Exception)
	if !ok {
		t.Fatalf("combined result = %#v, want *pytypes.Exception", vm.frame.Stack[0])
	}
	combinedStr, err := pytypes.StrAsString(combined)
	if err != nil || combinedStr != " (2 sub-exceptions)" {
		t.Errorf("combined str = %q (err %v), want ' (2 sub-exceptions)'", combinedStr, err)
	}
	if err := do_PREP_RERAISE_STAR(newOpcodeTestVm(nil, nil), 0); err == nil {
		t.Error("PREP_RERAISE_STAR underflow succeeded, want SystemError")
	}
}
