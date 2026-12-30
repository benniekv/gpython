// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 async/await opcode handlers: GET_AWAITABLE,
// GET_AITER, GET_ANEXT, END_ASYNC_FOR, BEFORE_ASYNC_WITH, SETUP_ASYNC_WITH,
// SEND, END_SEND, ASYNC_GEN_WRAP, ASYNC_WITH_CLEANUP and
// ASYNC_WITH_CLEANUP_FINISH, including their CPython 3.15 error texts and
// stack effects.

package vm

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/pytypes"
)

// asyncTestType makes a fresh type object for an opcode-test Go object.
func asyncTestType(name string) *pytypes.Type {
	return pytypes.ObjectType.NewType(name, name+" test type", nil, nil)
}

// asyncTestIter is an awaitable iterator whose next/send results are scripted.
type asyncTestIter struct {
	typ         *pytypes.Type
	nextResults []pytypes.Object
	err         error
	sent        []pytypes.Object
}

// Type of the test iterator.
func (o *asyncTestIter) Type() *pytypes.Type { return o.typ }

// M__iter__ returns the iterator itself.
func (o *asyncTestIter) M__iter__() (pytypes.Object, error) { return o, nil }

// M__next__ returns the next scripted result or error.
func (o *asyncTestIter) M__next__() (pytypes.Object, error) {
	return o.step()
}

// Send records value and returns the next scripted result or error.
func (o *asyncTestIter) Send(value pytypes.Object) (pytypes.Object, error) {
	o.sent = append(o.sent, value)
	return o.step()
}

// step consumes one scripted result.
func (o *asyncTestIter) step() (pytypes.Object, error) {
	if o.err != nil {
		return nil, o.err
	}
	if len(o.nextResults) == 0 {
		return nil, &pytypes.Exception{Base: pytypes.StopIteration, Args: pytypes.Tuple{}, Dict: pytypes.NewStringDict()}
	}
	r := o.nextResults[0]
	o.nextResults = o.nextResults[1:]
	return r, nil
}

// asyncTestAwaitable implements the awaitable protocol returning itself.
type asyncTestAwaitable struct {
	typ   *pytypes.Type
	value pytypes.Object
}

// Type of the test awaitable.
func (o *asyncTestAwaitable) Type() *pytypes.Type { return o.typ }

// M__await__ returns the configured value.
func (o *asyncTestAwaitable) M__await__() (pytypes.Object, error) {
	return o.value, nil
}

// M__iter__ makes the test awaitable an iterator.
func (o *asyncTestAwaitable) M__iter__() (pytypes.Object, error) { return o, nil }

// M__next__ makes the test awaitable satisfy the iterator check GET_AWAITABLE
// performs on the result of __await__().
func (o *asyncTestAwaitable) M__next__() (pytypes.Object, error) { return pytypes.None, nil }

// asyncTestAIter is an object whose __aiter__ returns a configured result.
type asyncTestAIter struct {
	typ    *pytypes.Type
	result pytypes.Object
}

// Type of the test async iterable.
func (o *asyncTestAIter) Type() *pytypes.Type { return o.typ }

// M__aiter__ returns the configured result.
func (o *asyncTestAIter) M__aiter__() (pytypes.Object, error) {
	return o.result, nil
}

// asyncTestAnext is an async iterator with a scripted __anext__ result.
type asyncTestAnext struct {
	typ    *pytypes.Type
	result pytypes.Object
	calls  int
}

// Type of the test async iterator.
func (o *asyncTestAnext) Type() *pytypes.Type { return o.typ }

// M__anext__ returns the configured awaitable.
func (o *asyncTestAnext) M__anext__() (pytypes.Object, error) {
	o.calls++
	return o.result, nil
}

// asyncTestCM is an asynchronous context manager for the async with opcodes.
type asyncTestCM struct {
	typ    *pytypes.Type
	enter  pytypes.Object
	exit   pytypes.Object
	called bool
}

// Type of the test context manager.
func (o *asyncTestCM) Type() *pytypes.Type { return o.typ }

// M__aenter__ returns the scripted awaitable.
func (o *asyncTestCM) M__aenter__() (pytypes.Object, error) {
	o.called = true
	return o.enter, nil
}

// M__aexit__ returns the scripted exit result.
func (o *asyncTestCM) M__aexit__(exc, val, tb pytypes.Object) (pytypes.Object, error) {
	return o.exit, nil
}

// asyncTestNoEnter has __aexit__ but no __aenter__.
type asyncTestNoEnter struct{ typ *pytypes.Type }

// Type of the test object.
func (o *asyncTestNoEnter) Type() *pytypes.Type { return o.typ }

// M__aexit__ exists so BEFORE_ASYNC_WITH reaches the missing __aenter__ case.
func (o *asyncTestNoEnter) M__aexit__(exc, val, tb pytypes.Object) (pytypes.Object, error) {
	return pytypes.False, nil
}

// asyncTestCallable records its call arguments and returns a scripted value.
type asyncTestCallable struct {
	typ    *pytypes.Type
	result pytypes.Object
	args   pytypes.Tuple
	calls  int
}

// Type of the test callable.
func (o *asyncTestCallable) Type() *pytypes.Type { return o.typ }

// M__call__ records args and returns result.
func (o *asyncTestCallable) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	o.calls++
	o.args = args
	return o.result, nil
}

// asyncTestErrorText extracts the message of a pytypes.Exception error.
func asyncTestErrorText(err error) string {
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		return ""
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		return ""
	}
	s, _ := args[0].(pytypes.String)
	return string(s)
}

// TestGetAwaitableOpcode checks GET_AWAITABLE replaces TOS with the iterator,
// leaves a native coroutine unchanged, and reproduces the await and async
// with TypeErrors.
func TestGetAwaitableOpcode(t *testing.T) {
	awTyp := asyncTestType("TestAwaitable")
	aw := &asyncTestAwaitable{typ: awTyp, value: pytypes.None}
	aw.value = aw
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(aw)
	if err := do_GET_AWAITABLE(vm, 0); err != nil {
		t.Fatalf("GET_AWAITABLE awaitable failed: %v", err)
	}
	if vm.TOP() != aw {
		t.Errorf("GET_AWAITABLE top = %#v, want awaitable itself", vm.TOP())
	}

	// Native coroutine is returned unchanged (CPython cr_await reports the
	// coroutine itself rather than its coroutine_wrapper).
	coro := pyexec.NewCoroutine(&pytypes.Frame{Code: &pytypes.Code{Name: "c"}})
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(coro)
	if err := do_GET_AWAITABLE(vm, 0); err != nil {
		t.Fatalf("GET_AWAITABLE coroutine failed: %v", err)
	}
	if vm.TOP() != coro {
		t.Errorf("GET_AWAITABLE coroutine top = %#v, want coroutine", vm.TOP())
	}

	// Non-awaitable object.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(3))
	err := do_GET_AWAITABLE(vm, 0)
	if got := asyncTestErrorText(err); got != "'int' object can't be awaited" {
		t.Errorf("GET_AWAITABLE(int) error = %q", got)
	}
	for arg, want := range map[int32]string{
		1: "'async with' received an object from __aenter__ that does not implement __await__: int",
		2: "'async with' received an object from __aexit__ that does not implement __await__: int",
	} {
		vm = newOpcodeTestVm(nil, nil)
		vm.PUSH(pytypes.Int(3))
		if got := asyncTestErrorText(do_GET_AWAITABLE(vm, arg)); got != want {
			t.Errorf("GET_AWAITABLE(%d) error = %q, want %q", arg, got, want)
		}
	}

	// __await__ returning a non-iterator.
	badTyp := asyncTestType("BadAwait")
	bad := &asyncTestAwaitable{typ: badTyp, value: pytypes.Int(5)}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(bad)
	err = do_GET_AWAITABLE(vm, 0)
	if got := asyncTestErrorText(err); got != "BadAwait.__await__() must return an iterator, not int" {
		t.Errorf("GET_AWAITABLE bad iterator error = %q", got)
	}

	if _, ok := systemErrorText(do_GET_AWAITABLE(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty GET_AWAITABLE did not return SystemError")
	}
}

// TestGetAiterAndAnextOpcodes checks GET_AITER, GET_ANEXT and their errors.
func TestGetAiterAndAnextOpcodes(t *testing.T) {
	anextTyp := asyncTestType("TestAnext")
	aw := pytypes.Int(11)
	it := &asyncTestAnext{typ: anextTyp, result: aw}
	iterable := &asyncTestAIter{typ: asyncTestType("TestAIter"), result: it}

	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(iterable)
	if err := do_GET_AITER(vm, 0); err != nil {
		t.Fatalf("GET_AITER failed: %v", err)
	}
	if vm.TOP() != it {
		t.Errorf("GET_AITER top = %#v, want async iterator", vm.TOP())
	}
	if err := do_GET_ANEXT(vm, 0); err != nil {
		t.Fatalf("GET_ANEXT failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != it || vm.frame.Stack[1] != aw {
		t.Errorf("GET_ANEXT stack = %#v, want [iterator, awaitable]", vm.frame.Stack)
	}
	if it.calls != 1 {
		t.Errorf("__anext__ calls = %d, want 1", it.calls)
	}

	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(4))
	err := do_GET_AITER(vm, 0)
	if got := asyncTestErrorText(err); got != "'async for' requires an object with __aiter__ method, got int" {
		t.Errorf("GET_AITER(int) error = %q", got)
	}

	bad := &asyncTestAIter{typ: asyncTestType("BadAIter"), result: pytypes.Int(5)}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(bad)
	err = do_GET_AITER(vm, 0)
	if got := asyncTestErrorText(err); got != "'async for' received an object from __aiter__ that does not implement __anext__: int" {
		t.Errorf("GET_AITER bad result error = %q", got)
	}

	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(4))
	err = do_GET_ANEXT(vm, 0)
	if got := asyncTestErrorText(err); got != "'async for' received an object from __aiter__ that does not implement __anext__: int" {
		t.Errorf("GET_ANEXT(int) error = %q", got)
	}

	if _, ok := systemErrorText(do_GET_AITER(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty GET_AITER did not return SystemError")
	}
	if _, ok := systemErrorText(do_GET_ANEXT(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty GET_ANEXT did not return SystemError")
	}
}

// TestEndAsyncForOpcode checks END_ASYNC_FOR consumes a StopAsyncIteration
// handler state and pops the iterator, and re-raises any other exception.
func TestEndAsyncForOpcode(t *testing.T) {
	iterObj := pytypes.Int(1)
	newStop := &pytypes.Exception{Base: pytypes.StopAsyncIteration, Args: pytypes.Tuple{}, Dict: pytypes.NewStringDict()}
	buildHandler := func(excType pytypes.Object, excVal *pytypes.Exception) *Vm {
		vm := newOpcodeTestVm(nil, nil)
		oldTB := pytypes.None
		oldVal := pytypes.None
		oldType := pytypes.None
		vm.frame.Stack = []pytypes.Object{iterObj, oldTB, oldVal, oldType, pytypes.None, pytypes.None, excType}
		vm.frame.PushBlock(pytypes.TryBlockExceptHandler, -1, 1)
		vm.exc = pytypes.ExceptionInfo{Type: excType.(*pytypes.Type), Value: excVal}
		return vm
	}

	vm := buildHandler(pytypes.StopAsyncIteration, newStop)
	if err := do_END_ASYNC_FOR(vm, 0); err != nil {
		t.Fatalf("END_ASYNC_FOR StopAsyncIteration failed: %v", err)
	}
	if len(vm.frame.Stack) != 0 {
		t.Errorf("stack after END_ASYNC_FOR = %#v, want empty", vm.frame.Stack)
	}
	if vm.frame.Block != nil {
		t.Errorf("block after END_ASYNC_FOR = %#v, want nil", vm.frame.Block)
	}

	valErr := &pytypes.Exception{Base: pytypes.ValueError, Args: pytypes.Tuple{pytypes.String("boom")}, Dict: pytypes.NewStringDict()}
	vm = buildHandler(pytypes.ValueError, valErr)
	err := do_END_ASYNC_FOR(vm, 0)
	if err != valErr {
		t.Errorf("END_ASYNC_FOR ValueError = %#v, want the original exception", err)
	}

	if _, ok := systemErrorText(do_END_ASYNC_FOR(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty END_ASYNC_FOR did not return SystemError")
	}
}

// TestBeforeAsyncWithOpcode checks BEFORE_ASYNC_WITH resolves __aexit__ and
// __aenter__, calls __aenter__, and reports the missed-method errors.
func TestBeforeAsyncWithOpcode(t *testing.T) {
	aw := pytypes.Int(12)
	cm := &asyncTestCM{
		typ:   asyncTestType("TestCM"),
		enter: aw,
		exit:  pytypes.False,
	}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(cm)
	if err := do_BEFORE_ASYNC_WITH(vm, 0); err != nil {
		t.Fatalf("BEFORE_ASYNC_WITH failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 {
		t.Fatalf("stack = %#v, want [exit, awaitable]", vm.frame.Stack)
	}
	if vm.frame.Stack[0] == nil || vm.frame.Stack[1] != aw {
		t.Errorf("stack values = %#v, want exit and awaitable", vm.frame.Stack)
	}
	if !cm.called {
		t.Error("__aenter__ was not called")
	}

	noExit := &asyncTestAnext{typ: asyncTestType("NoExit")}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(noExit)
	err := do_BEFORE_ASYNC_WITH(vm, 0)
	if got := asyncTestErrorText(err); got != "'NoExit' object does not support the asynchronous context manager protocol (missed __aexit__ method)" {
		t.Errorf("missing __aexit__ error = %q", got)
	}

	noEnter := &asyncTestNoEnter{typ: asyncTestType("NoEnter")}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(noEnter)
	err = do_BEFORE_ASYNC_WITH(vm, 0)
	if got := asyncTestErrorText(err); got != "'NoEnter' object does not support the asynchronous context manager protocol (missed __aenter__ method)" {
		t.Errorf("missing __aenter__ error = %q", got)
	}

	if _, ok := systemErrorText(do_BEFORE_ASYNC_WITH(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty BEFORE_ASYNC_WITH did not return SystemError")
	}
}

// TestSetupAsyncWithOpcode checks SETUP_ASYNC_WITH pushes a finally block.
func TestSetupAsyncWithOpcode(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(1))
	vm.frame.Lasti = 5
	if err := do_SETUP_ASYNC_WITH(vm, 10); err != nil {
		t.Fatalf("SETUP_ASYNC_WITH failed: %v", err)
	}
	block := vm.frame.Block
	if block == nil {
		t.Fatal("SETUP_ASYNC_WITH pushed no block")
	}
	if block.Type != pytypes.TryBlockSetupFinally || block.Handler != 15 || block.Level != 1 {
		t.Errorf("block = %#v, want finally handler 15 level 1", block)
	}
}

// TestSendOpcode checks SEND's yield and StopIteration stack effects and its
// send delegation to non-None values.
func TestSendOpcode(t *testing.T) {
	iterTyp := asyncTestType("SendIter")
	it := &asyncTestIter{typ: iterTyp, nextResults: []pytypes.Object{pytypes.Int(1)}}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	vm.PUSH(pytypes.None)
	if err := do_SEND(vm, 42); err != nil {
		t.Fatalf("SEND yield failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != it || vm.frame.Stack[1] != pytypes.Int(1) {
		t.Errorf("SEND yield stack = %#v, want [iterator, 1]", vm.frame.Stack)
	}
	if vm.frame.SendIter != it || vm.frame.SendTarget != 42 {
		t.Errorf("SendIter/SendTarget = %#v/%d, want iterator/42", vm.frame.SendIter, vm.frame.SendTarget)
	}

	stop := &pytypes.Exception{Base: pytypes.StopIteration, Args: pytypes.Tuple{pytypes.Int(9)}, Dict: pytypes.NewStringDict()}
	it = &asyncTestIter{typ: iterTyp, err: stop}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	vm.PUSH(pytypes.None)
	if err := do_SEND(vm, 77); err != nil {
		t.Fatalf("SEND stop failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != it || vm.frame.Stack[1] != pytypes.Int(9) {
		t.Errorf("SEND stop stack = %#v, want [iterator, 9]", vm.frame.Stack)
	}
	if vm.frame.Lasti != 77 || vm.frame.SendIter != nil {
		t.Errorf("SEND stop Lasti/SendIter = %d/%#v, want 77/nil", vm.frame.Lasti, vm.frame.SendIter)
	}

	// Non-None send uses the iterator's Send method.
	it = &asyncTestIter{typ: iterTyp, nextResults: []pytypes.Object{pytypes.Int(3)}}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	vm.PUSH(pytypes.String("v"))
	if err := do_SEND(vm, 1); err != nil {
		t.Fatalf("SEND value failed: %v", err)
	}
	if len(it.sent) != 1 || it.sent[0] != pytypes.String("v") {
		t.Errorf("sent = %#v, want [v]", it.sent)
	}
	if vm.frame.Stack[1] != pytypes.Int(3) {
		t.Errorf("SEND value top = %#v, want 3", vm.frame.Stack[1])
	}

	// A non-StopIteration error propagates and clears SendIter.
	boom := &pytypes.Exception{Base: pytypes.ValueError, Args: pytypes.Tuple{pytypes.String("boom")}, Dict: pytypes.NewStringDict()}
	it = &asyncTestIter{typ: iterTyp, err: boom}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(it)
	vm.PUSH(pytypes.None)
	if err := do_SEND(vm, 1); err != boom {
		t.Errorf("SEND error = %#v, want ValueError", err)
	}
	if vm.frame.SendIter != nil {
		t.Errorf("SEND error SendIter = %#v, want nil", vm.frame.SendIter)
	}

	if _, ok := systemErrorText(do_SEND(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty SEND did not return SystemError")
	}
}

// TestEndSendAndAsyncGenWrapOpcodes checks END_SEND and ASYNC_GEN_WRAP.
func TestEndSendAndAsyncGenWrapOpcodes(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(1))
	vm.PUSH(pytypes.Int(4))
	vm.frame.SendIter = pytypes.Int(1)
	if err := do_END_SEND(vm, 0); err != nil {
		t.Fatalf("END_SEND failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != pytypes.Int(4) {
		t.Errorf("END_SEND stack = %#v, want [4]", vm.frame.Stack)
	}
	if vm.frame.SendIter != nil {
		t.Errorf("END_SEND SendIter = %#v, want nil", vm.frame.SendIter)
	}
	if _, ok := systemErrorText(do_END_SEND(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty END_SEND did not return SystemError")
	}

	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.String("value"))
	if err := do_ASYNC_GEN_WRAP(vm, 0); err != nil {
		t.Fatalf("ASYNC_GEN_WRAP failed: %v", err)
	}
	value, ok := pyexec.UnwrapAsyncGenYield(vm.TOP())
	if !ok || value != pytypes.String("value") {
		t.Errorf("wrapped value = %#v (ok %v), want 'value'", value, ok)
	}
	if _, ok := systemErrorText(do_ASYNC_GEN_WRAP(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty ASYNC_GEN_WRAP did not return SystemError")
	}
}

// TestAsyncWithCleanupOpcodes checks the normal-path stack transformation,
// the __aexit__ call and the suppression flag handling of
// ASYNC_WITH_CLEANUP/ASYNC_WITH_CLEANUP_FINISH.
func TestAsyncWithCleanupOpcodes(t *testing.T) {
	cbTyp := asyncTestType("ExitCallable")
	awaitable := pytypes.Int(8)
	cb := &asyncTestCallable{typ: cbTyp, result: awaitable}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(cb)
	vm.PUSH(pytypes.None)
	if err := do_ASYNC_WITH_CLEANUP(vm, 0); err != nil {
		t.Fatalf("ASYNC_WITH_CLEANUP failed: %v", err)
	}
	if cb.calls != 1 {
		t.Fatalf("__aexit__ calls = %d, want 1", cb.calls)
	}
	if len(cb.args) != 3 || cb.args[0] != pytypes.None || cb.args[1] != pytypes.None || cb.args[2] != pytypes.None {
		t.Errorf("__aexit__ args = %#v, want (None, None, None)", cb.args)
	}
	if len(vm.frame.Stack) != 3 {
		t.Fatalf("stack = %#v, want [None, flag, awaitable]", vm.frame.Stack)
	}
	if vm.frame.Stack[0] != pytypes.None || vm.frame.Stack[1] != pytypes.Int(0) || vm.frame.Stack[2] != awaitable {
		t.Errorf("cleanup stack = %#v, want [None, 0, awaitable]", vm.frame.Stack)
	}
	// Await result false with flag 0 leaves the normal-path None on top.
	vm.SET_TOP(pytypes.False)
	if err := do_ASYNC_WITH_CLEANUP_FINISH(vm, 0); err != nil {
		t.Fatalf("ASYNC_WITH_CLEANUP_FINISH failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != pytypes.None {
		t.Errorf("finish stack = %#v, want [None]", vm.frame.Stack)
	}

	// An exception-suppressing true result becomes whySilenced.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(99))
	vm.PUSH(pytypes.Int(1))
	vm.PUSH(pytypes.True)
	if err := do_ASYNC_WITH_CLEANUP_FINISH(vm, 0); err != nil {
		t.Fatalf("ASYNC_WITH_CLEANUP_FINISH suppress failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != pytypes.Int(99) || vm.frame.Stack[1] != pytypes.Int(whySilenced) {
		t.Errorf("suppress stack = %#v, want [99, whySilenced]", vm.frame.Stack)
	}

	// False during exception handling does not push whySilenced.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(pytypes.Int(99))
	vm.PUSH(pytypes.Int(1))
	vm.PUSH(pytypes.False)
	if err := do_ASYNC_WITH_CLEANUP_FINISH(vm, 0); err != nil {
		t.Fatalf("ASYNC_WITH_CLEANUP_FINISH false failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != pytypes.Int(99) {
		t.Errorf("false finish stack = %#v, want [99]", vm.frame.Stack)
	}

	if _, ok := systemErrorText(do_ASYNC_WITH_CLEANUP(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty ASYNC_WITH_CLEANUP did not return SystemError")
	}
	if _, ok := systemErrorText(do_ASYNC_WITH_CLEANUP_FINISH(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty ASYNC_WITH_CLEANUP_FINISH did not return SystemError")
	}

	// An exception path also needs the finally handler block; missing it is a
	// SystemError from the stack analysis.
	vm = newOpcodeTestVm(nil, nil)
	for i := 0; i < 7; i++ {
		vm.PUSH(pytypes.String("x"))
	}
	if err := do_ASYNC_WITH_CLEANUP(vm, 0); err == nil || !strings.Contains(err.Error(), "TryBlockExceptHandler") {
		t.Errorf("ASYNC_WITH_CLEANUP without handler block error = %v", err)
	}
}
