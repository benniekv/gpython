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

package py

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
	Frame *Frame
	Code  *Code
	State CoroutineState
}

// CoroutineType is the Python type of native coroutine objects: "coroutine".
var CoroutineType = NewType("coroutine", "coroutine object")

// CoroutineWrapperType is the Python type of the iterator returned by
// coroutine.__await__(): "coroutine_wrapper".
var CoroutineWrapperType = NewType("coroutine_wrapper", "coroutine_wrapper object")

// CoroutineWrapper is the iterator a coroutine's __await__ returns. It
// delegates send/throw/close to the wrapped coroutine.
type CoroutineWrapper struct {
	coro *Coroutine
}

// AsyncGenerator is a Python asynchronous generator object (PEP 525).
type AsyncGenerator struct {
	Frame *Frame
	Code  *Code
	State CoroutineState
}

// AsyncGeneratorType is the Python type of async generator objects:
// "async_generator".
var AsyncGeneratorType = NewType("async_generator", "async_generator object")

// AsyncGenAsendType is the Python type of the awaitable returned by
// async_generator.__anext__() and async_generator.asend():
// "async_generator_asend".
var AsyncGenAsendType = NewType("async_generator_asend", "async_generator_asend object")

// AsyncGenAthrowType is the Python type of the awaitable returned by
// async_generator.athrow() and async_generator.aclose():
// "async_generator_athrow".
var AsyncGenAthrowType = NewType("async_generator_athrow", "async_generator_athrow object")

// AsyncNextDefaultType is the Python type of the awaitable returned by
// anext(iter, default) when a default is supplied.
//
// Deviation from CPython 3.15: CPython's anext returns the awaitable from
// __anext__ unchanged or an internal default-handling wrapper; gpython wraps
// the awaitable in this type so a StopAsyncIteration from the inner awaitable
// is replaced by the default.
var AsyncNextDefaultType = NewType("async_generator_asend_default", "awaitable with a default value")

// asyncGenYielded marks a value yielded by an async generator's own `yield`
// statement (wrapped by the ASYNC_GEN_WRAP opcode), distinguishing it from a
// value yielded by an await suspension inside the generator.
type asyncGenYielded struct {
	value Object
}

// Type of the asyncGenYielded marker (it never escapes to Python).
func (o *asyncGenYielded) Type() *Type { return ObjectType }

// WrapAsyncGenYield wraps a value yielded by an async generator's yield
// statement with the internal marker ASYNC_GEN_WRAP uses.
func WrapAsyncGenYield(value Object) Object {
	return &asyncGenYielded{value: value}
}

// UnwrapAsyncGenYield reports whether obj is a wrapped async generator yield
// value and returns the wrapped value.
func UnwrapAsyncGenYield(obj Object) (Object, bool) {
	if w, ok := obj.(*asyncGenYielded); ok {
		return w.value, true
	}
	return nil, false
}

// NewCoroutine creates a coroutine object that owns the ready-to-run frame.
func NewCoroutine(frame *Frame) *Coroutine {
	return &Coroutine{
		Frame: frame,
		Code:  frame.Code,
		State: CoroCreated,
	}
}

// NewAsyncGenerator creates an async generator object that owns the
// ready-to-run frame.
func NewAsyncGenerator(frame *Frame) *AsyncGenerator {
	return &AsyncGenerator{
		Frame: frame,
		Code:  frame.Code,
		State: CoroCreated,
	}
}

// stopIterationInstance builds a StopIteration exception carrying value.
func stopIterationInstance(value Object) *Exception {
	args := Tuple{}
	if value != nil && value != None {
		args = Tuple{value}
	}
	return &Exception{Base: StopIteration, Args: args, Dict: NewStringDict()}
}

// stopAsyncIterationInstance builds a StopAsyncIteration exception.
func stopAsyncIterationInstance() *Exception {
	return &Exception{Base: StopAsyncIteration, Args: Tuple{}, Dict: NewStringDict()}
}

// StopIterationValue returns the value carried by a StopIteration error and
// whether err is a StopIteration. The value is None when no argument was
// given or when err is the bare StopIteration type used by gpython's older
// generator paths.
func StopIterationValue(err error) (Object, bool) {
	if err == nil || !IsException(StopIteration, err) {
		return nil, false
	}
	switch x := err.(type) {
	case *Exception:
		if args, ok := x.Args.(Tuple); ok && len(args) > 0 {
			return args[0], true
		}
		if v, ok := x.Dict.Get("value"); ok {
			return v, true
		}
	case ExceptionInfo:
		if ex, ok := x.Value.(*Exception); ok {
			if args, ok := ex.Args.(Tuple); ok && len(args) > 0 {
				return args[0], true
			}
		}
	}
	return None, true
}

// exceptionFromThrowArgs builds the exception instance for coroutine.throw,
// generator.throw and athrow from CPython's accepted forms: throw(exc),
// throw(type), throw(type, value) and the deprecated throw(type, value, tb).
func exceptionFromThrowArgs(args Tuple, kwargs StringDict) (*Exception, error) {
	if kwargs.Len() > 0 {
		// Accept typ/val/tb keywords the way CPython's argument clinic does.
		var collected Tuple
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
		return nil, ExceptionNewf(TypeError, "throw() takes 1 to 3 arguments (%d given)", len(args))
	}
	switch first := args[0].(type) {
	case *Exception:
		return first, nil
	case *Type:
		if first.Flags&TPFLAGS_BASE_EXC_SUBCLASS == 0 {
			return nil, ExceptionNewf(TypeError, "exceptions must derive from BaseException")
		}
		var callArgs Tuple
		if len(args) >= 2 && args[1] != None {
			if ex, ok := args[1].(*Exception); ok && IsException(first, ex) {
				return ex, nil
			}
			if tup, ok := args[1].(Tuple); ok {
				callArgs = tup
			} else {
				callArgs = Tuple{args[1]}
			}
		}
		obj, err := Call(first, callArgs, StringDict{})
		if err != nil {
			return nil, err
		}
		if ex, ok := obj.(*Exception); ok {
			return ex, nil
		}
		return nil, ExceptionNewf(TypeError, "exception type returned a non-exception instance")
	}
	return nil, ExceptionNewf(TypeError, "exceptions must derive from BaseException")
}

// throwIterator throws args into an awaitable iterator. Native gpython
// coroutines and async generator awaitables implement I_throw directly; a
// Python object's throw method is looked up and called with the raw args.
func throwIterator(iter Object, args Tuple, kwargs StringDict) (Object, error) {
	if t, ok := iter.(I_throw); ok {
		return t.Throw(args, kwargs)
	}
	method, err := GetAttrString(iter, "throw")
	if err != nil {
		return nil, err
	}
	return Call(method, args, kwargs)
}

// SendAwait drives an awaitable iterator one step: it calls next(iterator)
// for a None value and send(iterator, value) otherwise. A native coroutine is
// driven through Coroutine.Send because it is not itself an iterator.
func SendAwait(iterator Object, value Object) (Object, error) {
	if coro, ok := iterator.(*Coroutine); ok {
		return coro.Send(value)
	}
	if value == nil || value == None {
		return Next(iterator)
	}
	return Send(iterator, value)
}

// frameThrowResume raises an exception into a suspended frame. When the frame
// is paused at an await and rawArgs are supplied, the throw is delegated to
// the active await iterator, matching CPython's yield-from-like throw
// delegation; otherwise directExc (or args normalised to an exception) is
// raised at the frame's current position. It reports whether the caller must
// run the frame; a delegated throw that yields a value returns that value
// without running the frame.
func frameThrowResume(frame *Frame, rawArgs Tuple, rawKwargs StringDict, directExc *Exception) (Object, bool, error) {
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
func (c *Coroutine) Type() *Type {
	return CoroutineType
}

// M__repr__ returns the coroutine repr.
func (c *Coroutine) M__repr__() (Object, error) {
	return String("<coroutine object " + c.Code.Name + ">"), nil
}

// M__str__ returns the coroutine repr.
func (c *Coroutine) M__str__() (Object, error) {
	return c.M__repr__()
}

// M__getattr__ exposes __name__, __qualname__ and __doc__ for a coroutine.
// They are resolved here rather than through type dictionary properties so
// type(coroutine).__name__ still returns the type's name: gpython's attribute
// lookup reads a type object's own dictionary before its metatype's
// properties.
func (c *Coroutine) M__getattr__(name string) (Object, error) {
	switch name {
	case "__name__":
		return String(c.Code.Name), nil
	case "__qualname__":
		// Deviation from CPython 3.15: gpython's Code does not retain the
		// qualname MAKE_FUNCTION was given, so a nested coroutine reports
		// its code name here.
		return String(c.Code.Name), nil
	case "__doc__":
		return coroutineDoc(c.Code), nil
	}
	return nil, ExceptionNewf(AttributeError, "'coroutine' object has no attribute '%s'", name)
}

// M__await__ returns a coroutine_wrapper iterator for c.
func (c *Coroutine) M__await__() (Object, error) {
	return &CoroutineWrapper{coro: c}, nil
}

// Send resumes the coroutine with value, returning the next yielded value or
// raising StopIteration with the return value when it finishes.
func (c *Coroutine) Send(value Object) (Object, error) {
	switch c.State {
	case CoroClosed:
		return nil, ExceptionNewf(RuntimeError, "cannot reuse already awaited coroutine")
	case CoroRunning:
		return nil, ExceptionNewf(ValueError, "coroutine already executing")
	case CoroCreated:
		if value != nil && value != None {
			return nil, ExceptionNewf(TypeError, "can't send non-None value to a just-started coroutine")
		}
		c.State = CoroRunning
	case CoroSuspended:
		c.State = CoroRunning
		c.Frame.Stack = append(c.Frame.Stack, value)
	}
	return c.runFrame()
}

// runFrame evaluates the coroutine frame once and updates its state.
func (c *Coroutine) runFrame() (Object, error) {
	frame := c.Frame
	if frame == nil {
		c.State = CoroClosed
		return nil, ExceptionNewf(RuntimeError, "cannot reuse already awaited coroutine")
	}
	frame.Yielded = false
	res, err := VmRunFrame(frame)
	if err != nil {
		c.release()
		if IsException(StopIteration, err) {
			return nil, ExceptionNewf(RuntimeError, "coroutine raised StopIteration")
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
func (c *Coroutine) Throw(args Tuple, kwargs StringDict) (Object, error) {
	switch c.State {
	case CoroClosed:
		return nil, ExceptionNewf(RuntimeError, "cannot reuse already awaited coroutine")
	case CoroRunning:
		return nil, ExceptionNewf(ValueError, "coroutine already executing")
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
	return nil, ExceptionNewf(SystemError, "coroutine: unknown state")
}

// Close closes the coroutine by raising GeneratorExit at its suspension point.
func (c *Coroutine) Close() (Object, error) {
	switch c.State {
	case CoroClosed:
		return None, nil
	case CoroRunning:
		return nil, ExceptionNewf(ValueError, "coroutine already executing")
	case CoroCreated:
		c.release()
		return None, nil
	case CoroSuspended:
		exc := &Exception{Base: GeneratorExit, Args: Tuple{}, Dict: NewStringDict()}
		c.State = CoroRunning
		c.Frame.PendingException = exc
		c.Frame.SendIter = nil
		c.Frame.Yielded = false
		res, err := VmRunFrame(c.Frame)
		if err != nil {
			c.release()
			if IsException(GeneratorExit, err) {
				return None, nil
			}
			if IsException(StopIteration, err) {
				return nil, ExceptionNewf(RuntimeError, "coroutine raised StopIteration")
			}
			return nil, err
		}
		if c.Frame.Yielded {
			// CPython leaves the coroutine suspended (and cr_frame set) when
			// close() is ignored by a yield; only the RuntimeError is raised.
			c.State = CoroSuspended
			return nil, ExceptionNewf(RuntimeError, "coroutine ignored GeneratorExit")
		}
		c.release()
		return res, nil
	}
	return None, nil
}

// Type of a coroutine wrapper iterator.
func (w *CoroutineWrapper) Type() *Type {
	return CoroutineWrapperType
}

// M__repr__ returns the coroutine_wrapper repr.
func (w *CoroutineWrapper) M__repr__() (Object, error) {
	return String("<coroutine_wrapper object>"), nil
}

// M__iter__ returns the wrapper as its own iterator.
func (w *CoroutineWrapper) M__iter__() (Object, error) {
	return w, nil
}

// M__next__ resumes the wrapped coroutine with None.
func (w *CoroutineWrapper) M__next__() (Object, error) {
	return w.coro.Send(None)
}

// M__await__ returns the wrapper itself, which is awaitable.
func (w *CoroutineWrapper) M__await__() (Object, error) {
	return w, nil
}

// Send delegates to the wrapped coroutine's Send.
func (w *CoroutineWrapper) Send(value Object) (Object, error) {
	return w.coro.Send(value)
}

// Throw delegates to the wrapped coroutine's Throw.
func (w *CoroutineWrapper) Throw(args Tuple, kwargs StringDict) (Object, error) {
	return w.coro.Throw(args, kwargs)
}

// Close delegates to the wrapped coroutine's Close.
func (w *CoroutineWrapper) Close() (Object, error) {
	return w.coro.Close()
}

// Type of an async generator object.
func (ag *AsyncGenerator) Type() *Type {
	return AsyncGeneratorType
}

// M__repr__ returns the async_generator repr.
func (ag *AsyncGenerator) M__repr__() (Object, error) {
	return String("<async_generator object " + ag.Code.Name + ">"), nil
}

// M__str__ returns the async_generator repr.
func (ag *AsyncGenerator) M__str__() (Object, error) {
	return ag.M__repr__()
}

// M__getattr__ exposes __name__, __qualname__ and __doc__ for an async
// generator.
func (ag *AsyncGenerator) M__getattr__(name string) (Object, error) {
	switch name {
	case "__name__":
		return String(ag.Code.Name), nil
	case "__qualname__":
		// Deviation from CPython 3.15: gpython's Code does not retain the
		// qualname MAKE_FUNCTION was given, so a nested async generator
		// reports its code name here.
		return String(ag.Code.Name), nil
	case "__doc__":
		return coroutineDoc(ag.Code), nil
	}
	return nil, ExceptionNewf(AttributeError, "'async_generator' object has no attribute '%s'", name)
}

// M__aiter__ returns the async generator itself.
func (ag *AsyncGenerator) M__aiter__() (Object, error) {
	return ag, nil
}

// M__anext__ returns the awaitable that advances the async generator one
// step with a None send value.
func (ag *AsyncGenerator) M__anext__() (Object, error) {
	return &AsyncGenAwait{
		ag:     ag,
		typ:    AsyncGenAsendType,
		kind:   agAsend,
		arg:    None,
		opName: "anext()",
	}, nil
}

// AsyncGenAwait is the awaitable returned by async_generator.__anext__,
// asend, athrow and aclose. Its Type is AsyncGenAsendType for __anext__ and
// asend, and AsyncGenAthrowType for athrow and aclose.
type AsyncGenAwait struct {
	ag        *AsyncGenerator
	typ       *Type
	kind      agAwaitKind
	arg       Object
	rawArgs   Tuple
	rawKwargs StringDict
	exc       *Exception
	opName    string
	started   bool
	done      bool
}

// agAwaitKind selects the async generator operation an AsyncGenAwait drives.
type agAwaitKind uint8

const (
	agAsend agAwaitKind = iota
	agAthrow
	agAclose
)

// agStepEventKind names the outcome of one AsyncGenerator step.
type agStepEventKind uint8

const (
	agEventUserYield agStepEventKind = iota
	agEventAwaitYield
	agEventFinished
	agEventError
)

// agStepEvent is the outcome of advancing an async generator frame once.
type agStepEvent struct {
	kind  agStepEventKind
	value Object
	err   error
}

// step advances the async generator frame one step. sendVal is sent into a
// suspended frame; a throw or close supplies rawArgs/directExc. opName is the
// Python method name used in CPython's "asynchronous generator is already
// running" errors.
func (ag *AsyncGenerator) step(sendVal Object, hasThrow bool, rawArgs Tuple, rawKwargs StringDict, directExc *Exception, opName string) agStepEvent {
	if ag.State == CoroRunning {
		return agStepEvent{kind: agEventError,
			err: ExceptionNewf(RuntimeError, "%s: asynchronous generator is already running", opName)}
	}
	if ag.State == CoroClosed {
		return agStepEvent{kind: agEventFinished}
	}
	frame := ag.Frame
	if frame == nil {
		ag.State = CoroClosed
		return agStepEvent{kind: agEventFinished}
	}
	switch ag.State {
	case CoroCreated:
		if hasThrow {
			if directExc == nil {
				exc, err := exceptionFromThrowArgs(rawArgs, rawKwargs)
				if err != nil {
					return agStepEvent{kind: agEventError, err: err}
				}
				directExc = exc
			}
			frame.PendingException = directExc
		} else if sendVal != nil && sendVal != None {
			return agStepEvent{kind: agEventError,
				err: ExceptionNewf(TypeError, "can't send non-None value to a just-started async generator")}
		}
	case CoroSuspended:
		if hasThrow {
			yielded, restarted, err := frameThrowResume(frame, rawArgs, rawKwargs, directExc)
			if err != nil {
				return agStepEvent{kind: agEventError, err: err}
			}
			if !restarted {
				return agStepEvent{kind: agEventAwaitYield, value: yielded}
			}
		} else {
			frame.Stack = append(frame.Stack, sendVal)
		}
	default:
		return agStepEvent{kind: agEventFinished}
	}
	ag.State = CoroRunning
	return ag.runFrame()
}

// runFrame evaluates the async generator frame once and classifies the
// outcome as a user yield, an await suspension, normal completion or error.
func (ag *AsyncGenerator) runFrame() agStepEvent {
	frame := ag.Frame
	frame.Yielded = false
	res, err := VmRunFrame(frame)
	if err != nil {
		ag.State = CoroClosed
		ag.Frame = nil
		if IsException(StopIteration, err) {
			return agStepEvent{kind: agEventError,
				err: ExceptionNewf(RuntimeError, "async generator raised StopIteration")}
		}
		if IsException(StopAsyncIteration, err) {
			return agStepEvent{kind: agEventError,
				err: ExceptionNewf(RuntimeError, "async generator raised StopAsyncIteration")}
		}
		return agStepEvent{kind: agEventError, err: err}
	}
	if frame.Yielded {
		ag.State = CoroSuspended
		if value, ok := UnwrapAsyncGenYield(res); ok {
			return agStepEvent{kind: agEventUserYield, value: value}
		}
		return agStepEvent{kind: agEventAwaitYield, value: res}
	}
	ag.State = CoroClosed
	ag.Frame = nil
	return agStepEvent{kind: agEventFinished, value: res}
}

// reuseMessage returns CPython 3.15's error text for reusing an already
// awaited async generator awaitable.
func agAwaitReuseMessage(kind agAwaitKind) string {
	if kind == agAsend {
		return "cannot reuse already awaited __anext__()/asend()"
	}
	return "cannot reuse already awaited aclose()/athrow()"
}

// Type of an async generator awaitable.
func (a *AsyncGenAwait) Type() *Type {
	return a.typ
}

// M__repr__ returns a short awaitable repr.
func (a *AsyncGenAwait) M__repr__() (Object, error) {
	return String("<" + a.typ.Name + " object>"), nil
}

// M__iter__ returns the awaitable as its own iterator.
func (a *AsyncGenAwait) M__iter__() (Object, error) {
	return a, nil
}

// M__next__ resumes the awaitable with None.
func (a *AsyncGenAwait) M__next__() (Object, error) {
	return a.Send(None)
}

// M__await__ returns the awaitable itself.
func (a *AsyncGenAwait) M__await__() (Object, error) {
	return a, nil
}

// finish maps an async generator step event to the awaitable protocol: a
// user yield completes the awaitable with StopIteration(value), an await
// suspension yields its value, completion raises StopAsyncIteration (or
// completes aclose with None), and an error propagates.
func (a *AsyncGenAwait) finish(ev agStepEvent) (Object, error) {
	switch ev.kind {
	case agEventUserYield:
		a.done = true
		if a.kind == agAclose {
			return nil, ExceptionNewf(RuntimeError, "async generator ignored GeneratorExit")
		}
		return nil, stopIterationInstance(ev.value)
	case agEventAwaitYield:
		return ev.value, nil
	case agEventFinished:
		a.done = true
		if a.kind == agAclose {
			return nil, stopIterationInstance(None)
		}
		return nil, stopAsyncIterationInstance()
	case agEventError:
		a.done = true
		if a.kind == agAclose && IsException(GeneratorExit, ev.err) {
			return nil, stopIterationInstance(None)
		}
		return nil, ev.err
	}
	return nil, ExceptionNewf(SystemError, "async generator: unknown step event")
}

// Send drives the awaitable. The first call starts the async generator
// operation; later calls resume an inner await suspension.
func (a *AsyncGenAwait) Send(value Object) (Object, error) {
	if a.done {
		return nil, ExceptionNewf(RuntimeError, "%s", agAwaitReuseMessage(a.kind))
	}
	if !a.started {
		if value != nil && value != None {
			return nil, ExceptionNewf(TypeError, "can't send non-None value to a just-started async generator")
		}
		a.started = true
		var ev agStepEvent
		switch a.kind {
		case agAsend:
			ev = a.ag.step(a.arg, false, nil, StringDict{}, nil, a.opName)
		case agAthrow:
			ev = a.ag.step(nil, true, a.rawArgs, a.rawKwargs, a.exc, a.opName)
		case agAclose:
			ev = a.ag.step(nil, true, nil, StringDict{}, a.exc, a.opName)
		}
		return a.finish(ev)
	}
	return a.finish(a.ag.step(value, false, nil, StringDict{}, nil, a.opName))
}

// Throw throws args into the async generator at its current suspension.
func (a *AsyncGenAwait) Throw(args Tuple, kwargs StringDict) (Object, error) {
	if a.done {
		return nil, ExceptionNewf(RuntimeError, "%s", agAwaitReuseMessage(a.kind))
	}
	if !a.started {
		a.started = true
	}
	return a.finish(a.ag.step(nil, true, args, kwargs, nil, a.opName))
}

// Close marks the awaitable done without closing the async generator, as
// CPython's async_generator_asend.close does.
func (a *AsyncGenAwait) Close() (Object, error) {
	a.done = true
	return None, nil
}

// AsyncNextDefault is the awaitable returned by anext(iter, default). It
// forwards every step to the inner awaitable and replaces StopAsyncIteration
// with the default value.
type AsyncNextDefault struct {
	inner Object
	def   Object
}

// NewAsyncNextWithDefault wraps inner so that StopAsyncIteration becomes
// default.
func NewAsyncNextWithDefault(inner, def Object) Object {
	return &AsyncNextDefault{inner: inner, def: def}
}

// Type of the anext default awaitable.
func (a *AsyncNextDefault) Type() *Type {
	return AsyncNextDefaultType
}

// M__repr__ returns a short awaitable repr.
func (a *AsyncNextDefault) M__repr__() (Object, error) {
	return String("<async_generator_asend_default object>"), nil
}

// M__iter__ returns the awaitable as its own iterator.
func (a *AsyncNextDefault) M__iter__() (Object, error) {
	return a, nil
}

// M__await__ returns the awaitable itself.
func (a *AsyncNextDefault) M__await__() (Object, error) {
	return a, nil
}

// M__next__ drives the inner awaitable with None.
func (a *AsyncNextDefault) M__next__() (Object, error) {
	return a.Send(None)
}

// Send forwards value to the inner awaitable, converting
// StopAsyncIteration into StopIteration(default).
func (a *AsyncNextDefault) Send(value Object) (Object, error) {
	res, err := SendAwait(a.inner, value)
	if err != nil {
		if IsException(StopAsyncIteration, err) {
			return nil, stopIterationInstance(a.def)
		}
		return nil, err
	}
	return res, nil
}

// Throw forwards a throw to the inner awaitable.
func (a *AsyncNextDefault) Throw(args Tuple, kwargs StringDict) (Object, error) {
	return throwIterator(a.inner, args, kwargs)
}

// Close forwards close to the inner awaitable.
func (a *AsyncNextDefault) Close() (Object, error) {
	if c, ok := a.inner.(I_close); ok {
		return c.Close()
	}
	return None, nil
}

// coroutineOneArg unpacks the single argument of a coroutine method call.
func coroutineOneArg(method string, args Tuple) (Object, error) {
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "%s() takes exactly one argument (%d given)", method, len(args))
	}
	return args[0], nil
}

// init installs the coroutine and async generator method and property
// tables.
func init() {
	CoroutineType.Dict.Set("send", MustNewMethod("send", func(self Object, args Tuple) (Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*Coroutine).Send(value)
	}, 0, "send(arg) -> send 'arg' into coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("throw", MustNewMethod("throw", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(*Coroutine).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("close", MustNewMethod("close", func(self Object) (Object, error) {
		return self.(*Coroutine).Close()
	}, 0, "close() -> raise GeneratorExit inside coroutine."))
	CoroutineType.Dict.Set("cr_frame", &Property{Fget: func(self Object) (Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil {
			return None, nil
		}
		return c.Frame, nil
	}})
	CoroutineType.Dict.Set("cr_code", &Property{Fget: func(self Object) (Object, error) {
		return self.(*Coroutine).Code, nil
	}})
	CoroutineType.Dict.Set("cr_running", &Property{Fget: func(self Object) (Object, error) {
		return NewBool(self.(*Coroutine).State == CoroRunning), nil
	}})
	CoroutineType.Dict.Set("cr_await", &Property{Fget: func(self Object) (Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil || c.Frame.SendIter == nil {
			return None, nil
		}
		return c.Frame.SendIter, nil
	}})

	CoroutineWrapperType.Dict.Set("send", MustNewMethod("send", func(self Object, args Tuple) (Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*CoroutineWrapper).Send(value)
	}, 0, "send(arg) -> send 'arg' into the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("throw", MustNewMethod("throw", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(*CoroutineWrapper).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("close", MustNewMethod("close", func(self Object) (Object, error) {
		return self.(*CoroutineWrapper).Close()
	}, 0, "close() -> raise GeneratorExit inside the wrapped coroutine."))

	AsyncGeneratorType.Dict.Set("asend", MustNewMethod("asend", func(self Object, args Tuple) (Object, error) {
		if len(args) != 1 {
			return nil, ExceptionNewf(TypeError, "asend() takes exactly one argument (%d given)", len(args))
		}
		opName := "asend()"
		if args[0] == None {
			opName = "anext()"
		}
		return &AsyncGenAwait{
			ag:     self.(*AsyncGenerator),
			typ:    AsyncGenAsendType,
			kind:   agAsend,
			arg:    args[0],
			opName: opName,
		}, nil
	}, 0, "asend(value) -> send 'value' into async generator."))
	AsyncGeneratorType.Dict.Set("athrow", MustNewMethod("athrow", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		// Copy args: the VM's call stack slice may be reused before the
		// returned awaitable is driven.
		rawArgs := append(Tuple(nil), args...)
		return &AsyncGenAwait{
			ag:        self.(*AsyncGenerator),
			typ:       AsyncGenAthrowType,
			kind:      agAthrow,
			rawArgs:   rawArgs,
			rawKwargs: kwargs,
			opName:    "athrow()",
		}, nil
	}, 0, "athrow(typ[,val[,tb]]) -> raise exception in async generator."))
	AsyncGeneratorType.Dict.Set("aclose", MustNewMethod("aclose", func(self Object) (Object, error) {
		return &AsyncGenAwait{
			ag:     self.(*AsyncGenerator),
			typ:    AsyncGenAthrowType,
			kind:   agAclose,
			exc:    &Exception{Base: GeneratorExit, Args: Tuple{}, Dict: NewStringDict()},
			opName: "aclose()",
		}, nil
	}, 0, "aclose() -> raise GeneratorExit inside async generator."))
	AsyncGeneratorType.Dict.Set("ag_frame", &Property{Fget: func(self Object) (Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil {
			return None, nil
		}
		return ag.Frame, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_code", &Property{Fget: func(self Object) (Object, error) {
		return self.(*AsyncGenerator).Code, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_running", &Property{Fget: func(self Object) (Object, error) {
		return NewBool(self.(*AsyncGenerator).State == CoroRunning), nil
	}})
	AsyncGeneratorType.Dict.Set("ag_await", &Property{Fget: func(self Object) (Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil || ag.Frame.SendIter == nil {
			return None, nil
		}
		return ag.Frame.SendIter, nil
	}})

	for _, t := range []*Type{AsyncGenAsendType, AsyncGenAthrowType} {
		t.Dict.Set("send", MustNewMethod("send", func(self Object, args Tuple) (Object, error) {
			value, err := coroutineOneArg("send", args)
			if err != nil {
				return nil, err
			}
			return self.(*AsyncGenAwait).Send(value)
		}, 0, "send(arg) -> send 'arg' into the async generator awaitable."))
		t.Dict.Set("throw", MustNewMethod("throw", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
			return self.(*AsyncGenAwait).Throw(args, kwargs)
		}, 0, "throw(typ[,val[,tb]]) -> raise exception in the async generator awaitable."))
		t.Dict.Set("close", MustNewMethod("close", func(self Object) (Object, error) {
			return self.(*AsyncGenAwait).Close()
		}, 0, "close() -> close the async generator awaitable."))
	}
}

// coroutineDoc returns a code object's docstring as a Python object.
func coroutineDoc(code *Code) Object {
	if len(code.Consts) > 0 {
		if s, ok := code.Consts[0].(String); ok {
			return s
		}
	}
	return None
}
