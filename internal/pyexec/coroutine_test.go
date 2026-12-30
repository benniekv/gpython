// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 internal/pyexec/coroutine.go runtime objects: coroutine and
// coroutine_wrapper types and methods, the CoroutineState transitions,
// cr_frame/cr_code/cr_running/cr_await properties, StopIteration.value,
// async_generator and its asend/athrow/aclose awaitables, and the
// AsyncNextDefault awaitable used by anext(iter, default).

package pyexec_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/python"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// pyCoroModuleCounter names each coroutine test module uniquely.
var pyCoroModuleCounter int

// pyCoroRunProgram compiles and runs src and returns its globals.
func pyCoroRunProgram(t *testing.T, src string) python.StringDict {
	t.Helper()
	code, err := compile.Compile(src, "<pycoro>", python.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	pyCoroModuleCounter++
	name := fmt.Sprintf("py_coro_mod_%d", pyCoroModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &python.ModuleImpl{
		Info: python.ModuleInfo{Name: name, FileDesc: "<pycoro>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, mod.Globals, mod.Globals, nil); err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod.Globals
}

// pyCoroGlobal returns a module global.
func pyCoroGlobal(t *testing.T, globals python.StringDict, name string) python.Object {
	t.Helper()
	obj, ok := globals.Get(name)
	if !ok {
		t.Fatalf("global %q not found", name)
	}
	return obj
}

// pyCoroCall calls fn with positional args.
func pyCoroCall(t *testing.T, fn python.Object, args ...python.Object) python.Object {
	t.Helper()
	res, err := python.Call(fn, python.Tuple(args), python.StringDict{})
	if err != nil {
		t.Fatalf("call failed: %v", err)
	}
	return res
}

// pyCoroAttr reads an attribute.
func pyCoroAttr(t *testing.T, obj python.Object, name string) python.Object {
	t.Helper()
	res, err := python.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("getattr(%s) failed: %v", name, err)
	}
	return res
}

// TestCoroutineObjectGoAPI drives a *pyexec.Coroutine through its exported Go
// methods and checks the object model exposed to Python.
func TestCoroutineObjectGoAPI(t *testing.T) {
	globals := pyCoroRunProgram(t,
		"async def empty():\n"+
			"    pass\n"+
			"async def ret():\n"+
			"    return 7\n"+
			"async def agen():\n"+
			"    x = yield 1\n"+
			"    yield x + 1\n")

	// State transitions on a coroutine that returns 7.
	obj := pyCoroCall(t, pyCoroGlobal(t, globals, "ret"))
	coro, ok := obj.(*pyexec.Coroutine)
	if !ok {
		t.Fatalf("ret() = %T, want *pyexec.Coroutine", obj)
	}
	if coro.State != pyexec.CoroCreated || coro.Frame == nil || coro.Code == nil {
		t.Fatalf("new coroutine state=%v frame=%v code=%v", coro.State, coro.Frame, coro.Code)
	}
	if coro.Type() != pyexec.CoroutineType || pyexec.CoroutineType.Name != "coroutine" {
		t.Errorf("coroutine type = %v, want coroutine", coro.Type())
	}
	if got := pyCoroAttr(t, coro, "cr_code"); got != coro.Code {
		t.Errorf("cr_code = %#v, want code", got)
	}
	if got := pyCoroAttr(t, coro, "cr_frame"); got != coro.Frame {
		t.Errorf("cr_frame = %#v, want frame", got)
	}
	if got := pyCoroAttr(t, coro, "cr_running"); got != python.False {
		t.Errorf("cr_running = %#v, want False", got)
	}
	if got := pyCoroAttr(t, coro, "cr_await"); got != python.None {
		t.Errorf("cr_await = %#v, want None", got)
	}
	if got := pyCoroAttr(t, coro, "__name__"); got != python.String("ret") {
		t.Errorf("__name__ = %#v, want 'ret'", got)
	}
	if _, err := coro.Send(python.Int(1)); err == nil || !python.IsException(python.TypeError, err) {
		t.Errorf("fresh Send(1) error = %v, want TypeError", err)
	}
	if coro.State != pyexec.CoroCreated {
		t.Errorf("state after rejected send = %v, want Created", coro.State)
	}
	if _, err := coro.Send(python.None); err == nil {
		t.Fatal("Send(None) succeeded, want StopIteration")
	} else {
		val, isStop := pyexec.StopIterationValue(err)
		if !isStop || val != python.Int(7) {
			t.Errorf("Send(None) error = %v (stop %v value %v), want StopIteration(7)", err, isStop, val)
		}
		if exc, ok := err.(*python.Exception); ok {
			if v, verr := python.GetAttrString(exc, "value"); verr != nil || v != python.Int(7) {
				t.Errorf("StopIteration.value = %#v, %v; want 7", v, verr)
			}
		}
	}
	if coro.State != pyexec.CoroClosed || coro.Frame != nil {
		t.Errorf("finished coroutine state=%v frame=%v, want Closed/nil", coro.State, coro.Frame)
	}
	if got := pyCoroAttr(t, coro, "cr_frame"); got != python.None {
		t.Errorf("closed cr_frame = %#v, want None", got)
	}
	if res, err := coro.Close(); err != nil || res != python.None {
		t.Errorf("closed Close = %v, %v; want None", res, err)
	}

	// __await__ returns a coroutine_wrapper iterator that delegates.
	obj = pyCoroCall(t, pyCoroGlobal(t, globals, "empty"))
	coro = obj.(*pyexec.Coroutine)
	awaitMethod := pyCoroAttr(t, coro, "__await__")
	wrapObj, err := python.Call(awaitMethod, nil, python.StringDict{})
	if err != nil {
		t.Fatalf("__await__() failed: %v", err)
	}
	wrapper, ok := wrapObj.(*pyexec.CoroutineWrapper)
	if !ok {
		t.Fatalf("__await__() = %T, want *pyexec.CoroutineWrapper", wrapObj)
	}
	if wrapper.Type() != pyexec.CoroutineWrapperType || wrapper.Type().Name != "coroutine_wrapper" {
		t.Errorf("wrapper type = %v, want coroutine_wrapper", wrapper.Type())
	}
	if _, err := wrapper.Send(python.Int(1)); err == nil || !python.IsException(python.TypeError, err) {
		t.Errorf("wrapper Send(1) error = %v, want TypeError", err)
	}
	if _, err := wrapper.Send(python.None); err == nil {
		t.Fatal("wrapper Send(None) succeeded, want StopIteration")
	}
	if _, err := wrapper.Close(); err != nil {
		t.Errorf("wrapper Close failed: %v", err)
	}

	// close() on a never-started coroutine closes it without running it.
	obj = pyCoroCall(t, pyCoroGlobal(t, globals, "empty"))
	coro = obj.(*pyexec.Coroutine)
	if res, err := coro.Close(); err != nil || res != python.None {
		t.Errorf("fresh Close = %v, %v; want None", res, err)
	}
	if coro.State != pyexec.CoroClosed || coro.Frame != nil {
		t.Errorf("closed fresh coroutine state=%v frame=%v, want Closed/nil", coro.State, coro.Frame)
	}
	if _, err := coro.Send(python.None); err == nil || !python.IsException(python.RuntimeError, err) {
		t.Errorf("closed Send error = %v, want RuntimeError", err)
	}
}

// TestAsyncGeneratorObjectGoAPI drives a *pyexec.AsyncGenerator through its
// awaitables and checks the async_generator object model and the anext default
// awaitable.
func TestAsyncGeneratorObjectGoAPI(t *testing.T) {
	globals := pyCoroRunProgram(t,
		"async def agen():\n"+
			"    x = yield 1\n"+
			"    yield x + 1\n"+
			"async def empty_agen():\n"+
			"    if False:\n"+
			"        yield 1\n")

	obj := pyCoroCall(t, pyCoroGlobal(t, globals, "agen"))
	ag, ok := obj.(*pyexec.AsyncGenerator)
	if !ok {
		t.Fatalf("agen() = %T, want *pyexec.AsyncGenerator", obj)
	}
	if ag.State != pyexec.CoroCreated || ag.Frame == nil || ag.Code == nil {
		t.Fatalf("new async generator state=%v frame=%v code=%v", ag.State, ag.Frame, ag.Code)
	}
	if ag.Type() != pyexec.AsyncGeneratorType || pyexec.AsyncGeneratorType.Name != "async_generator" {
		t.Errorf("async generator type = %v, want async_generator", ag.Type())
	}
	if self, err := ag.M__aiter__(); err != nil || self != ag {
		t.Errorf("__aiter__ = %v, %v; want self", self, err)
	}
	if got := pyCoroAttr(t, ag, "ag_code"); got != ag.Code {
		t.Errorf("ag_code = %#v, want code", got)
	}
	if got := pyCoroAttr(t, ag, "ag_frame"); got != ag.Frame {
		t.Errorf("ag_frame = %#v, want frame", got)
	}
	if got := pyCoroAttr(t, ag, "ag_running"); got != python.False {
		t.Errorf("ag_running = %#v, want False", got)
	}
	if got := pyCoroAttr(t, ag, "__name__"); got != python.String("agen") {
		t.Errorf("__name__ = %#v, want 'agen'", got)
	}

	anextFn := pyCoroAttr(t, ag, "__anext__")
	awObj, err := python.Call(anextFn, nil, python.StringDict{})
	if err != nil {
		t.Fatalf("__anext__() failed: %v", err)
	}
	aw, ok := awObj.(*pyexec.AsyncGenAwait)
	if !ok {
		t.Fatalf("__anext__() = %T, want *pyexec.AsyncGenAwait", awObj)
	}
	if aw.Type() != pyexec.AsyncGenAsendType || aw.Type().Name != "async_generator_asend" {
		t.Errorf("__anext__ awaitable type = %v, want async_generator_asend", aw.Type())
	}
	if _, err := aw.Send(python.None); err == nil {
		t.Fatal("first __anext__ succeeded, want StopIteration(1)")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != python.Int(1) {
		t.Errorf("first __anext__ = %v (stop %v value %v), want StopIteration(1)", err, isStop, val)
	}
	if _, err := aw.Send(python.None); err == nil || !python.IsException(python.RuntimeError, err) {
		t.Errorf("reused __anext__ error = %v, want RuntimeError", err)
	}

	// asend(10) sends into the yield and yields 11.
	awObj, err = python.Call(pyCoroAttr(t, ag, "asend"), python.Tuple{python.Int(10)}, python.StringDict{})
	if err != nil {
		t.Fatalf("asend(10) failed: %v", err)
	}
	aw = awObj.(*pyexec.AsyncGenAwait)
	if _, err := aw.Send(python.None); err == nil {
		t.Fatal("asend(10) succeeded, want StopIteration(11)")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != python.Int(11) {
		t.Errorf("asend(10) = %v (stop %v value %v), want StopIteration(11)", err, isStop, val)
	}

	// Exhausting the generator raises StopAsyncIteration and releases the
	// frame.
	awObj, err = python.Call(anextFn, nil, python.StringDict{})
	if err != nil {
		t.Fatalf("exhaust __anext__() call failed: %v", err)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(python.None); err == nil || !python.IsException(python.StopAsyncIteration, err) {
		t.Errorf("exhausted __anext__ error = %v, want StopAsyncIteration", err)
	}
	if ag.State != pyexec.CoroClosed || ag.Frame != nil {
		t.Errorf("exhausted async generator state=%v frame=%v, want Closed/nil", ag.State, ag.Frame)
	}
	if got := pyCoroAttr(t, ag, "ag_frame"); got != python.None {
		t.Errorf("closed ag_frame = %#v, want None", got)
	}

	// aclose returns an async_generator_athrow awaitable that completes with
	// StopIteration(None); athrow/done reuse errors use the aclose wording.
	obj = pyCoroCall(t, pyCoroGlobal(t, globals, "agen"))
	ag = obj.(*pyexec.AsyncGenerator)
	awObj, err = python.Call(pyCoroAttr(t, ag, "aclose"), nil, python.StringDict{})
	if err != nil {
		t.Fatalf("aclose() failed: %v", err)
	}
	if awObj.Type() != pyexec.AsyncGenAthrowType || awObj.Type().Name != "async_generator_athrow" {
		t.Errorf("aclose awaitable type = %v, want async_generator_athrow", awObj.Type())
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(python.None); err == nil {
		t.Fatal("aclose created succeeded, want StopIteration(None)")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != python.None {
		t.Errorf("aclose error = %v (stop %v value %v), want StopIteration(None)", err, isStop, val)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(python.None); err == nil || !python.IsException(python.RuntimeError, err) {
		t.Errorf("reused aclose error = %v, want RuntimeError", err)
	}

	// AsyncNextDefault converts a StopAsyncIteration into StopIteration(default).
	obj = pyCoroCall(t, pyCoroGlobal(t, globals, "empty_agen"))
	ag = obj.(*pyexec.AsyncGenerator)
	first, err := python.Call(pyCoroAttr(t, ag, "__anext__"), nil, python.StringDict{})
	if err != nil {
		t.Fatalf("__anext__() failed: %v", err)
	}
	wrapped := pyexec.NewAsyncNextWithDefault(first, python.String("D"))
	if wrapped.Type() != pyexec.AsyncNextDefaultType {
		t.Errorf("wrapper type = %v, want AsyncNextDefaultType", wrapped.Type())
	}
	if _, err := wrapped.(*pyexec.AsyncNextDefault).Send(python.None); err == nil {
		t.Fatal("wrapped Send succeeded, want StopIteration(D)")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != python.String("D") {
		t.Errorf("wrapped Send = %v (stop %v value %v), want StopIteration('D')", err, isStop, val)
	}
}
