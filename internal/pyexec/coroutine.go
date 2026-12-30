// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Coroutine and async generator objects (PEP 492, PEP 525)
//
// A coroutine is a frame created for a code object with CO_COROUTINE, and an
// async generator is a frame created for a code object with
// CO_ASYNC_GENERATOR. Both are driven by hand-written Python drivers through
// send/throw/close and by the VM's await machinery; there is no event loop
// here (asyncio is phase 72).
//
// The runtime keeps a small state machine for each object:
//
//	CoroCreated   the frame has not run yet
//	CoroSuspended paused at a YIELD_VALUE (an await suspension, or a user
//	              yield for an async generator)
//	CoroRunning   a frame evaluation is in progress
//	CoroClosed    finished, failed or closed; the frame has been released
//
// When a coroutine is paused at an await, Frame.SendIter names the iterator
// driven by the active SEND instruction and Frame.SendTarget holds the SEND
// instruction's absolute target. Throw delegates to that iterator's throw
// method and, when it finishes with StopIteration, resumes the frame at
// SendTarget with the StopIteration value on the stack.

package pyexec

import (
	"github.com/go-python/gpython/internal/python"
)

// CoroutineState is the lifecycle state of a coroutine or async generator.
type CoroutineState uint8

// The coroutine states.
const (
	CoroCreated CoroutineState = iota
	CoroSuspended
	CoroRunning
	CoroClosed
)

// Coroutine is a Python coroutine object. Frame is nil once the coroutine is
// closed or has finished.
type Coroutine struct {
	Frame *python.Frame
	Code  *python.Code
	State CoroutineState
}

// CoroutineType is the Python type of native coroutine objects: "coroutine".
var CoroutineType = python.NewType("coroutine", "coroutine object")

// CoroutineWrapperType is the Python type of the iterator returned by
// coroutine.__await__(): "coroutine_wrapper".
var CoroutineWrapperType = python.NewType("coroutine_wrapper", "coroutine_wrapper object")

// CoroutineWrapper is the iterator a coroutine's __await__ returns. It
// delegates send/throw/close to the wrapped coroutine.
type CoroutineWrapper struct {
	coro *Coroutine
}

// AsyncGenerator is a Python asynchronous generator object (PEP 525).
type AsyncGenerator struct {
	Frame *python.Frame
	Code  *python.Code
	State CoroutineState
}

// AsyncGeneratorType is the Python type of async generator objects:
// "async_generator".
var AsyncGeneratorType = python.NewType("async_generator", "async_generator object")

// AsyncGenAsendType is the Python type of the awaitable returned by
// async_generator.__anext__() and async_generator.asend():
// "async_generator_asend".
var AsyncGenAsendType = python.NewType("async_generator_asend", "async_generator_asend object")

// AsyncGenAthrowType is the Python type of the awaitable returned by
// async_generator.athrow() and async_generator.aclose():
// "async_generator_athrow".
var AsyncGenAthrowType = python.NewType("async_generator_athrow", "async_generator_athrow object")

// AsyncNextDefaultType is the Python type of the awaitable returned by
// anext(iter, default) when a default is supplied.
//
// Deviation from CPython 3.15: CPython's anext returns the awaitable from
// __anext__ unchanged or an internal default-handling wrapper; gpython wraps
// the awaitable in this type so a StopAsyncIteration from the inner awaitable
// is replaced by the default.
var AsyncNextDefaultType = python.NewType("async_generator_asend_default", "awaitable with a default value")

// asyncGenYielded marks a value yielded by an async generator's own `yield`
// statement (wrapped by the ASYNC_GEN_WRAP opcode), distinguishing it from a
// value yielded by an await suspension inside the generator.
type asyncGenYielded struct {
	value python.Object
}

// Type of the asyncGenYielded marker (it never escapes to Python).
func (o *asyncGenYielded) Type() *python.Type { return python.ObjectType }

// WrapAsyncGenYield wraps a value yielded by an async generator's yield
// statement with the internal marker ASYNC_GEN_WRAP uses.
func WrapAsyncGenYield(value python.Object) python.Object {
	return &asyncGenYielded{value: value}
}

// UnwrapAsyncGenYield reports whether obj is a wrapped async generator yield
// value and returns the wrapped value.
func UnwrapAsyncGenYield(obj python.Object) (python.Object, bool) {
	if w, ok := obj.(*asyncGenYielded); ok {
		return w.value, true
	}
	return nil, false
}

// NewCoroutine creates a coroutine object that owns the ready-to-run frame.
func NewCoroutine(frame *python.Frame) *Coroutine {
	return &Coroutine{
		Frame: frame,
		Code:  frame.Code,
		State: CoroCreated,
	}
}

// NewAsyncGenerator creates an async generator object that owns the
// ready-to-run frame.
func NewAsyncGenerator(frame *python.Frame) *AsyncGenerator {
	return &AsyncGenerator{
		Frame: frame,
		Code:  frame.Code,
		State: CoroCreated,
	}
}

// stopIterationInstance builds a StopIteration exception carrying value.
func stopIterationInstance(value python.Object) *python.Exception {
	args := python.Tuple{}
	if value != nil && value != python.None {
		args = python.Tuple{value}
	}
	return &python.Exception{Base: python.StopIteration, Args: args, Dict: python.NewStringDict()}
}

// stopAsyncIterationInstance builds a StopAsyncIteration exception.
func stopAsyncIterationInstance() *python.Exception {
	return &python.Exception{Base: python.StopAsyncIteration, Args: python.Tuple{}, Dict: python.NewStringDict()}
}

// StopIterationValue returns the value carried by a StopIteration error and
// whether err is a StopIteration. The value is None when no argument was
// given or when err is the bare StopIteration type used by gpython's older
// generator paths.
func StopIterationValue(err error) (python.Object, bool) {
	if err == nil || !python.IsException(python.StopIteration, err) {
		return nil, false
	}
	switch x := err.(type) {
	case *python.Exception:
		if args, ok := x.Args.(python.Tuple); ok && len(args) > 0 {
			return args[0], true
		}
		if v, ok := x.Dict.Get("value"); ok {
			return v, true
		}
	case python.ExceptionInfo:
		if ex, ok := x.Value.(*python.Exception); ok {
			if args, ok := ex.Args.(python.Tuple); ok && len(args) > 0 {
				return args[0], true
			}
		}
	}
	return python.None, true
}

// exceptionFromThrowArgs builds the exception instance for coroutine.throw,
// generator.throw and athrow from CPython's accepted forms: throw(exc),
// throw(type), throw(type, value) and the deprecated throw(type, value, tb).
func exceptionFromThrowArgs(args python.Tuple, kwargs python.StringDict) (*python.Exception, error) {
	if kwargs.Len() > 0 {
		// Accept typ/val/tb keywords the way CPython's argument clinic does.
		var collected python.Tuple
		for _, name := range []string{"typ", "val", "tb"} {
			if v, ok := kwargs.Get(name); ok {
				collected = append(collected, v)
			}
		}
		if len(args) == 0 && len(collected) > 0 {
			args = collected
		}
	}
	if len(args) == 0 || len(args) > 3 {
		return nil, python.ExceptionNewf(python.TypeError, "throw() takes 1 to 3 arguments (%d given)", len(args))
	}
	switch first := args[0].(type) {
	case *python.Exception:
		return first, nil
	case *python.Type:
		if first.Flags&python.TPFLAGS_BASE_EXC_SUBCLASS == 0 {
			return nil, python.ExceptionNewf(python.TypeError, "exceptions must derive from BaseException")
		}
		var callArgs python.Tuple
		if len(args) >= 2 && args[1] != python.None {
			if ex, ok := args[1].(*python.Exception); ok && python.IsException(first, ex) {
				return ex, nil
			}
			if tup, ok := args[1].(python.Tuple); ok {
				callArgs = tup
			} else {
				callArgs = python.Tuple{args[1]}
			}
		}
		obj, err := python.Call(first, callArgs, python.StringDict{})
		if err != nil {
			return nil, err
		}
		if ex, ok := obj.(*python.Exception); ok {
			return ex, nil
		}
		return nil, python.ExceptionNewf(python.TypeError, "exception type returned a non-exception instance")
	}
	return nil, python.ExceptionNewf(python.TypeError, "exceptions must derive from BaseException")
}

// throwIterator throws args into an awaitable iterator. Native gpython
// coroutines and async generator awaitables implement I_throw directly; a
// Python object's throw method is looked up and called with the raw args.
func throwIterator(iter python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if t, ok := iter.(python.I_throw); ok {
		return t.Throw(args, kwargs)
	}
	method, err := python.GetAttrString(iter, "throw")
	if err != nil {
		return nil, err
	}
	return python.Call(method, args, kwargs)
}

// SendAwait drives an awaitable iterator one step: it calls next(iterator)
// for a None value and send(iterator, value) otherwise. A native coroutine is
// driven through Coroutine.Send because it is not itself an iterator.
func SendAwait(iterator python.Object, value python.Object) (python.Object, error) {
	if coro, ok := iterator.(*Coroutine); ok {
		return coro.Send(value)
	}
	if value == nil || value == python.None {
		return python.Next(iterator)
	}
	return python.Send(iterator, value)
}

// frameThrowResume raises an exception into a suspended frame. When the frame
// is paused at an await and rawArgs are supplied, the throw is delegated to
// the active await iterator, matching CPython's yield-from-like throw
// delegation; otherwise directExc (or args normalised to an exception) is
// raised at the frame's current position. It reports whether the caller must
// run the frame; a delegated throw that yields a value returns that value
// without running the frame.
func frameThrowResume(frame *python.Frame, rawArgs python.Tuple, rawKwargs python.StringDict, directExc *python.Exception) (python.Object, bool, error) {
	if directExc == nil && len(rawArgs) > 0 && frame.SendIter != nil {
		res, err := throwIterator(frame.SendIter, rawArgs, rawKwargs)
		if err == nil {
			// The await iterator yielded after the throw; the outer frame
			// stays suspended at its YIELD_VALUE.
			return res, false, nil
		}
		if val, isStop := StopIterationValue(err); isStop {
			// The await iterator finished with a value. Resume the outer
			// frame at END_SEND with [iterator, value] on the stack.
			frame.Stack = append(frame.Stack, val)
			frame.Lasti = frame.SendTarget
			frame.SendIter = nil
			return nil, true, nil
		}
		frame.PendingException = err
		frame.SendIter = nil
		return nil, true, nil
	}
	if directExc == nil {
		exc, err := exceptionFromThrowArgs(rawArgs, rawKwargs)
		if err != nil {
			return nil, false, err
		}
		directExc = exc
	}
	frame.PendingException = directExc
	frame.SendIter = nil
	return nil, true, nil
}

// Type of a coroutine object.
func (c *Coroutine) Type() *python.Type {
	return CoroutineType
}

// M__repr__ returns the coroutine repr.
func (c *Coroutine) M__repr__() (python.Object, error) {
	return python.String("<coroutine object " + c.Code.Name + ">"), nil
}

// M__str__ returns the coroutine repr.
func (c *Coroutine) M__str__() (python.Object, error) {
	return c.M__repr__()
}

// M__getattr__ exposes __name__, __qualname__ and __doc__ for a coroutine.
// They are resolved here rather than through type dictionary properties so
// type(coroutine).__name__ still returns the type's name: gpython's attribute
// lookup reads a type object's own dictionary before its metatype's
// properties.
func (c *Coroutine) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "__name__":
		return python.String(c.Code.Name), nil
	case "__qualname__":
		// Deviation from CPython 3.15: gpython's Code does not retain the
		// qualname MAKE_FUNCTION was given, so a nested coroutine reports
		// its code name here.
		return python.String(c.Code.Name), nil
	case "__doc__":
		return coroutineDoc(c.Code), nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'coroutine' object has no attribute '%s'", name)
}

// M__await__ returns a coroutine_wrapper iterator for c.
func (c *Coroutine) M__await__() (python.Object, error) {
	return &CoroutineWrapper{coro: c}, nil
}

// Send resumes the coroutine with value, returning the next yielded value or
// raising StopIteration with the return value when it finishes.
func (c *Coroutine) Send(value python.Object) (python.Object, error) {
	switch c.State {
	case CoroClosed:
		return nil, python.ExceptionNewf(python.RuntimeError, "cannot reuse already awaited coroutine")
	case CoroRunning:
		return nil, python.ExceptionNewf(python.ValueError, "coroutine already executing")
	case CoroCreated:
		if value != nil && value != python.None {
			return nil, python.ExceptionNewf(python.TypeError, "can't send non-None value to a just-started coroutine")
		}
		c.State = CoroRunning
	case CoroSuspended:
		c.State = CoroRunning
		c.Frame.Stack = append(c.Frame.Stack, value)
	}
	return c.runFrame()
}

// runFrame evaluates the coroutine frame once and updates its state.
func (c *Coroutine) runFrame() (python.Object, error) {
	frame := c.Frame
	if frame == nil {
		c.State = CoroClosed
		return nil, python.ExceptionNewf(python.RuntimeError, "cannot reuse already awaited coroutine")
	}
	frame.Yielded = false
	res, err := python.VmRunFrame(frame)
	if err != nil {
		c.release()
		if python.IsException(python.StopIteration, err) {
			return nil, python.ExceptionNewf(python.RuntimeError, "coroutine raised StopIteration")
		}
		return nil, err
	}
	if frame.Yielded {
		c.State = CoroSuspended
		return res, nil
	}
	c.release()
	return nil, stopIterationInstance(res)
}

// release closes the coroutine and releases its frame.
func (c *Coroutine) release() {
	c.State = CoroClosed
	c.Frame = nil
}

// Throw raises args into the coroutine at its current suspension point.
func (c *Coroutine) Throw(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	switch c.State {
	case CoroClosed:
		return nil, python.ExceptionNewf(python.RuntimeError, "cannot reuse already awaited coroutine")
	case CoroRunning:
		return nil, python.ExceptionNewf(python.ValueError, "coroutine already executing")
	case CoroCreated:
		exc, err := exceptionFromThrowArgs(args, kwargs)
		if err != nil {
			return nil, err
		}
		c.Frame.PendingException = exc
		c.State = CoroRunning
		return c.runFrame()
	case CoroSuspended:
		yielded, restarted, err := frameThrowResume(c.Frame, args, kwargs, nil)
		if err != nil {
			return nil, err
		}
		if !restarted {
			return yielded, nil
		}
		c.State = CoroRunning
		return c.runFrame()
	}
	return nil, python.ExceptionNewf(python.SystemError, "coroutine: unknown state")
}

// Close closes the coroutine by raising GeneratorExit at its suspension point.
func (c *Coroutine) Close() (python.Object, error) {
	switch c.State {
	case CoroClosed:
		return python.None, nil
	case CoroRunning:
		return nil, python.ExceptionNewf(python.ValueError, "coroutine already executing")
	case CoroCreated:
		c.release()
		return python.None, nil
	case CoroSuspended:
		exc := &python.Exception{Base: python.GeneratorExit, Args: python.Tuple{}, Dict: python.NewStringDict()}
		c.State = CoroRunning
		c.Frame.PendingException = exc
		c.Frame.SendIter = nil
		c.Frame.Yielded = false
		res, err := python.VmRunFrame(c.Frame)
		if err != nil {
			c.release()
			if python.IsException(python.GeneratorExit, err) {
				return python.None, nil
			}
			if python.IsException(python.StopIteration, err) {
				return nil, python.ExceptionNewf(python.RuntimeError, "coroutine raised StopIteration")
			}
			return nil, err
		}
		if c.Frame.Yielded {
			// CPython leaves the coroutine suspended (and cr_frame set) when
			// close() is ignored by a yield; only the RuntimeError is raised.
			c.State = CoroSuspended
			return nil, python.ExceptionNewf(python.RuntimeError, "coroutine ignored GeneratorExit")
		}
		c.release()
		return res, nil
	}
	return python.None, nil
}

// Type of a coroutine wrapper iterator.
func (w *CoroutineWrapper) Type() *python.Type {
	return CoroutineWrapperType
}

// M__repr__ returns the coroutine_wrapper repr.
func (w *CoroutineWrapper) M__repr__() (python.Object, error) {
	return python.String("<coroutine_wrapper object>"), nil
}

// M__iter__ returns the wrapper as its own iterator.
func (w *CoroutineWrapper) M__iter__() (python.Object, error) {
	return w, nil
}

// M__next__ resumes the wrapped coroutine with None.
func (w *CoroutineWrapper) M__next__() (python.Object, error) {
	return w.coro.Send(python.None)
}

// M__await__ returns the wrapper itself, which is awaitable.
func (w *CoroutineWrapper) M__await__() (python.Object, error) {
	return w, nil
}

// Send delegates to the wrapped coroutine's Send.
func (w *CoroutineWrapper) Send(value python.Object) (python.Object, error) {
	return w.coro.Send(value)
}

// Throw delegates to the wrapped coroutine's Throw.
func (w *CoroutineWrapper) Throw(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return w.coro.Throw(args, kwargs)
}

// Close delegates to the wrapped coroutine's Close.
func (w *CoroutineWrapper) Close() (python.Object, error) {
	return w.coro.Close()
}

// Type of an async generator object.
