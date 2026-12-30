// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 26 async and await on the gpython VM, driven from
// Go with a hand-written send/throw/close driver: coroutine states and
// properties, await chains, custom awaitable suspension, throw delegation and
// close GeneratorExit handling, async generators with asend/__anext__/athrow/
// aclose, and a Python-level program asserting async for/with/comprehensions.
// The expected behaviour was measured from CPython 3.15.2/3.15.3.

package vm_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// asyncModuleCounter gives each runAsyncProgram module a unique name.
var asyncModuleCounter int

// runAsyncProgram compiles and executes src in a fresh context and returns
// the module globals. The context is closed when the test finishes.
func runAsyncProgram(t *testing.T, src string) pytypes.StringDict {
	t.Helper()
	code, err := compile.Compile(src, "<async>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	asyncModuleCounter++
	name := fmt.Sprintf("async_vm_mod_%d", asyncModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<async>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, mod.Globals, mod.Globals, nil); err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod.Globals
}

// asyncGlobalFunction returns the module-level function named name.
func asyncGlobalFunction(t *testing.T, globals pytypes.StringDict, name string) pytypes.Object {
	t.Helper()
	fn, ok := globals.Get(name)
	if !ok {
		t.Fatalf("global %q not found", name)
	}
	return fn
}

// asyncCall calls fn with the given positional arguments.
func asyncCall(t *testing.T, fn pytypes.Object, args ...pytypes.Object) pytypes.Object {
	t.Helper()
	res, err := pytypes.Call(fn, pytypes.Tuple(args), pytypes.StringDict{})
	if err != nil {
		t.Fatalf("call failed: %v", err)
	}
	return res
}

// asyncAttr reads an attribute of obj as a Python object.
func asyncAttr(t *testing.T, obj pytypes.Object, name string) pytypes.Object {
	t.Helper()
	res, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("getattr(%s) failed: %v", name, err)
	}
	return res
}

// asyncErrText returns the str() message of a *pytypes.Exception error.
func asyncErrText(err error) string {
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

// asyncAnext calls obj.__anext__() and returns its awaitable.
func asyncAnext(t *testing.T, obj pytypes.Object) *pyexec.AsyncGenAwait {
	t.Helper()
	method := asyncAttr(t, obj, "__anext__")
	awObj, err := pytypes.Call(method, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("__anext__() failed: %v", err)
	}
	aw, ok := awObj.(*pyexec.AsyncGenAwait)
	if !ok {
		t.Fatalf("__anext__() = %T, want *pyexec.AsyncGenAwait", awObj)
	}
	return aw
}

// asyncRuntimeSource defines the coroutine and async generator helpers the Go
// driver tests exercise.
const asyncRuntimeSource = `
class Tick:
    def __init__(self, n):
        self.n = n
        self.i = 0
    def __await__(self):
        return self
    def __iter__(self):
        return self
    def __next__(self):
        return self.send(None)
    def send(self, v):
        if self.i < self.n:
            self.i += 1
            return self.i
        raise StopIteration("done")
    def throw(self, *args):
        if isinstance(args[0], BaseException):
            raise args[0]
        raise ValueError("thrown")

log = []

async def inner():
    return 5

async def outer():
    return await inner()

async def awaits_tick():
    r = await Tick(1)
    return r

async def catcher():
    try:
        await Tick(1)
    except ValueError as e:
        return "caught:" + str(e)
    finally:
        log.append("finally")

async def closer():
    try:
        await Tick(1)
    except GeneratorExit:
        log.append("ge")
        raise

async def closer_ignore():
    try:
        await Tick(1)
    except GeneratorExit:
        return await Tick(1)

async def agen():
    x = yield 1
    yield x + 1

async def agclose():
    try:
        yield 1
    except GeneratorExit:
        log.append("agge")
        raise

async def agignore():
    try:
        yield 1
    except GeneratorExit:
        yield 2
`

// TestCoroutineRuntimeGoDriver drives coroutines directly from Go through
// Send, Throw and Close and checks their state transitions and errors.
func TestCoroutineRuntimeGoDriver(t *testing.T) {
	globals := runAsyncProgram(t, asyncRuntimeSource)

	// outer -> inner -> return 5 completes on the first send.
	obj := asyncCall(t, asyncGlobalFunction(t, globals, "outer"))
	coro, ok := obj.(*pyexec.Coroutine)
	if !ok {
		t.Fatalf("outer() = %T, want *pyexec.Coroutine", obj)
	}
	if coro.State != pyexec.CoroCreated || coro.Frame == nil || coro.Code.Name != "outer" {
		t.Errorf("new coroutine state=%v frame=%v code=%q", coro.State, coro.Frame, coro.Code.Name)
	}
	if _, err := coro.Send(pytypes.Int(1)); err == nil || asyncErrText(err) != "can't send non-None value to a just-started coroutine" {
		t.Errorf("fresh Send(1) error = %v", err)
	}
	if coro.State != pyexec.CoroCreated {
		t.Errorf("state after rejected send = %v, want Created", coro.State)
	}
	if _, err := coro.Send(pytypes.None); err == nil {
		t.Fatal("Send(None) succeeded, want StopIteration")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != pytypes.Int(5) {
		t.Errorf("Send(None) error = %v (stop %v value %v), want StopIteration(5)", err, isStop, val)
	}
	if coro.State != pyexec.CoroClosed || coro.Frame != nil {
		t.Errorf("completed coroutine state=%v frame=%v, want Closed/nil", coro.State, coro.Frame)
	}
	if _, err := coro.Send(pytypes.None); err == nil || asyncErrText(err) != "cannot reuse already awaited coroutine" {
		t.Errorf("closed Send error = %v", err)
	}
	if res, err := coro.Close(); err != nil || res != pytypes.None {
		t.Errorf("closed Close = %v, %v; want None", res, err)
	}

	// awaits_tick yields Tick's value and Throw delegates to Tick.throw.
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "awaits_tick"))
	coro = obj.(*pyexec.Coroutine)
	v, err := coro.Send(pytypes.None)
	if err != nil || v != pytypes.Int(1) {
		t.Fatalf("awaits_tick Send(None) = %v, %v; want 1", v, err)
	}
	if coro.State != pyexec.CoroSuspended || coro.Frame.SendIter == nil {
		t.Errorf("suspended state=%v SendIter=%v", coro.State, coro.Frame.SendIter)
	}
	exc := &pytypes.Exception{Base: pytypes.ValueError, Args: pytypes.Tuple{pytypes.String("boom")}, Dict: pytypes.NewStringDict()}
	if _, err := coro.Throw(pytypes.Tuple{exc}, pytypes.StringDict{}); err == nil || !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("awaits_tick Throw error = %v, want ValueError", err)
	}
	if coro.State != pyexec.CoroClosed || coro.Frame != nil {
		t.Errorf("failed coroutine state=%v frame=%v, want Closed/nil", coro.State, coro.Frame)
	}

	// catcher catches the delegated throw and returns the caught message.
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "catcher"))
	coro = obj.(*pyexec.Coroutine)
	if _, err := coro.Send(pytypes.None); err != nil {
		t.Fatalf("catcher first Send = %v", err)
	}
	exc = &pytypes.Exception{Base: pytypes.ValueError, Args: pytypes.Tuple{pytypes.String("boom")}, Dict: pytypes.NewStringDict()}
	_, err = coro.Throw(pytypes.Tuple{exc}, pytypes.StringDict{})
	val, isStop := pyexec.StopIterationValue(err)
	if !isStop || val != pytypes.String("caught:boom") {
		t.Fatalf("catcher Throw = %v (stop %v value %v), want StopIteration('caught:boom')", err, isStop, val)
	}
	logObj := asyncAttr(t, globals, "log")
	items, ok := logObj.(*pytypes.List)
	if !ok || len(items.Items) == 0 || items.Items[0] != pytypes.String("finally") {
		t.Errorf("log = %#v, want ['finally']", logObj)
	}

	// closer handles GeneratorExit and close returns None.
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "closer"))
	coro = obj.(*pyexec.Coroutine)
	if _, err := coro.Send(pytypes.None); err != nil {
		t.Fatalf("closer first Send = %v", err)
	}
	if res, err := coro.Close(); err != nil || res != pytypes.None {
		t.Errorf("closer Close = %v, %v; want None", res, err)
	}
	if coro.State != pyexec.CoroClosed || coro.Frame != nil {
		t.Errorf("closer state=%v frame=%v, want Closed/nil", coro.State, coro.Frame)
	}
	items = asyncAttr(t, globals, "log").(*pytypes.List)
	if len(items.Items) != 2 || items.Items[1] != pytypes.String("ge") {
		t.Errorf("log after closer = %#v, want second entry 'ge'", items.Items)
	}

	// closer_ignore awaits again inside the GeneratorExit handler: close
	// raises RuntimeError and leaves the coroutine suspended with a frame.
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "closer_ignore"))
	coro = obj.(*pyexec.Coroutine)
	if _, err := coro.Send(pytypes.None); err != nil {
		t.Fatalf("closer_ignore first Send = %v", err)
	}
	if _, err := coro.Close(); err == nil || asyncErrText(err) != "coroutine ignored GeneratorExit" {
		t.Errorf("closer_ignore Close error = %v", err)
	}
	if coro.State != pyexec.CoroSuspended || coro.Frame == nil {
		t.Errorf("closer_ignore after ignored close state=%v frame=%v, want Suspended/non-nil", coro.State, coro.Frame)
	}
}

// TestAsyncGeneratorRuntimeGoDriver drives async generators from Go through
// their awaitables and checks the errors and lifecycle.
func TestAsyncGeneratorRuntimeGoDriver(t *testing.T) {
	globals := runAsyncProgram(t, asyncRuntimeSource)

	obj := asyncCall(t, asyncGlobalFunction(t, globals, "agen"))
	ag, ok := obj.(*pyexec.AsyncGenerator)
	if !ok {
		t.Fatalf("agen() = %T, want *pyexec.AsyncGenerator", obj)
	}
	if ag.State != pyexec.CoroCreated || ag.Frame == nil || ag.Code.Name != "agen" {
		t.Errorf("new async generator state=%v frame=%v code=%q", ag.State, ag.Frame, ag.Code.Name)
	}
	if asyncAttr(t, ag, "ag_frame") == pytypes.None || asyncAttr(t, ag, "ag_running") != pytypes.False {
		t.Error("new async generator ag_frame/ag_running mismatch")
	}

	aw1Obj := asyncAnext(t, ag)
	_, err := aw1Obj.Send(pytypes.None)
	val, isStop := pyexec.StopIterationValue(err)
	if !isStop || val != pytypes.Int(1) {
		t.Fatalf("first __anext__ = %v (stop %v value %v), want StopIteration(1)", err, isStop, val)
	}
	if _, err := aw1Obj.Send(pytypes.None); err == nil || asyncErrText(err) != "cannot reuse already awaited __anext__()/asend()" {
		t.Errorf("reused __anext__ awaitable error = %v", err)
	}

	// asend(10) sends 10 into the yield expression and yields 11.
	asendFn := asyncAttr(t, ag, "asend")
	awObj, err := pytypes.Call(asendFn, pytypes.Tuple{pytypes.Int(10)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("asend(10) call failed: %v", err)
	}
	aw2, ok := awObj.(*pyexec.AsyncGenAwait)
	if !ok {
		t.Fatalf("asend(10) = %T, want *pyexec.AsyncGenAwait", awObj)
	}
	_, err = aw2.Send(pytypes.None)
	val, isStop = pyexec.StopIterationValue(err)
	if !isStop || val != pytypes.Int(11) {
		t.Fatalf("asend(10) = %v (stop %v value %v), want StopIteration(11)", err, isStop, val)
	}

	// The next step exhausts the async generator with StopAsyncIteration.
	aw3 := asyncAnext(t, ag)
	if _, err := aw3.Send(pytypes.None); err == nil || !pytypes.IsException(pytypes.StopAsyncIteration, err) {
		t.Errorf("exhausted __anext__ error = %v, want StopAsyncIteration", err)
	}
	if ag.State != pyexec.CoroClosed || ag.Frame != nil || asyncAttr(t, ag, "ag_frame") != pytypes.None {
		t.Errorf("closed async generator state=%v frame=%v ag_frame=%v", ag.State, ag.Frame, asyncAttr(t, ag, "ag_frame"))
	}

	// aclose after a yield succeeds with StopIteration(None).
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "agclose"))
	ag = obj.(*pyexec.AsyncGenerator)
	aw4 := asyncAnext(t, ag)
	if _, err := aw4.Send(pytypes.None); err == nil {
		t.Fatal("agclose first __anext__ succeeded")
	}
	acloseFn := asyncAttr(t, ag, "aclose")
	awObj, err = pytypes.Call(acloseFn, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("aclose call failed: %v", err)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(pytypes.None); err == nil {
		t.Fatal("aclose succeeded without StopIteration")
	} else if val, isStop := pyexec.StopIterationValue(err); !isStop || val != pytypes.None {
		t.Errorf("aclose error = %v (stop %v value %v), want StopIteration(None)", err, isStop, val)
	}

	// aclose on a generator that yields during GeneratorExit raises
	// RuntimeError("async generator ignored GeneratorExit").
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "agignore"))
	ag = obj.(*pyexec.AsyncGenerator)
	aw5 := asyncAnext(t, ag)
	if _, err := aw5.Send(pytypes.None); err == nil {
		t.Fatal("agignore first __anext__ succeeded")
	}
	awObj, err = pytypes.Call(asyncAttr(t, ag, "aclose"), nil, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("agignore aclose call failed: %v", err)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(pytypes.None); err == nil || asyncErrText(err) != "async generator ignored GeneratorExit" {
		t.Errorf("agignore aclose error = %v", err)
	}

	// Fresh asend with a non-None value is rejected, and athrow on a fresh
	// generator raises the thrown exception.
	obj = asyncCall(t, asyncGlobalFunction(t, globals, "agclose"))
	ag = obj.(*pyexec.AsyncGenerator)
	awObj, err = pytypes.Call(asyncAttr(t, ag, "asend"), pytypes.Tuple{pytypes.Int(5)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("fresh asend(5) call failed: %v", err)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(pytypes.None); err == nil || asyncErrText(err) != "can't send non-None value to a just-started async generator" {
		t.Errorf("fresh asend(5) error = %v", err)
	}
	if ag.State != pyexec.CoroCreated {
		t.Errorf("state after rejected fresh asend = %v, want Created", ag.State)
	}
	exc := &pytypes.Exception{Base: pytypes.ValueError, Args: pytypes.Tuple{pytypes.String("fresh")}, Dict: pytypes.NewStringDict()}
	awObj, err = pytypes.Call(asyncAttr(t, ag, "athrow"), pytypes.Tuple{exc}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("fresh athrow call failed: %v", err)
	}
	if _, err := awObj.(*pyexec.AsyncGenAwait).Send(pytypes.None); err == nil || !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("fresh athrow error = %v, want ValueError", err)
	}
}

// TestAsyncRuntimePythonProgram compiles and runs a Python program asserting
// async for, async with, async comprehensions and aiter/anext.
func TestAsyncRuntimePythonProgram(t *testing.T) {
	src := `
class AI:
    def __init__(self, items):
        self.items = items
        self.i = 0
    def __aiter__(self):
        return self
    async def __anext__(self):
        if self.i >= len(self.items):
            raise StopAsyncIteration
        v = self.items[self.i]
        self.i += 1
        return v

async def program():
    out = []
    async for x in AI([1, 2, 3]):
        out.append(x)
    else:
        out.append("else")
    assert out == [1, 2, 3, "else"]

    log = []
    class CM:
        async def __aenter__(self):
            log.append("enter")
            return 42
        async def __aexit__(self, typ, val, tb):
            log.append((typ, str(val)))
            return True
    async with CM() as value:
        assert value == 42
        raise ValueError("boom")
    assert log[0] == "enter"
    assert log[1][0] is ValueError
    assert log[1][1] == "boom"

    assert [x * 2 async for x in AI([1, 2])] == [2, 4]
    assert {x async for x in AI([1, 2, 2])} == {1, 2}
    assert {"k" + str(x): x async for x in AI([1, 2])} == {"k1": 1, "k2": 2}
    g = (x + 1 async for x in AI([3, 4]))
    got = []
    async for v in g:
        got.append(v)
    assert got == [4, 5]

    it = aiter(AI([5, 6]))
    assert await anext(it) == 5
    assert await anext(it) == 6
    assert await anext(it, "D") == "D"
    return "ok"

c = program()
try:
    c.send(None)
    assert False
except StopIteration as e:
    assert e.value == "ok"
`
	runAsyncProgram(t, src)
	// Compiling the program only defines functions; run the driver in a
	// second program body to keep the coroutine driving in Python.
	driver := src + `
result = None
c2 = program()
try:
    c2.send(None)
except StopIteration as e:
    result = e.value
assert result == "ok"
`
	globals := runAsyncProgram(t, driver)
	res := asyncAttr(t, globals, "result")
	if res != pytypes.String("ok") {
		t.Errorf("program result = %#v, want 'ok'", res)
	}
	if strings.Contains(fmt.Sprint(res), "error") {
		t.Errorf("unexpected result %v", res)
	}
}
