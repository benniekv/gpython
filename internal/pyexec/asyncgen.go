// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Async generator objects (PEP 525) and their awaitables, split from
// coroutine.go so both files stay focused.

package pyexec

import (
	"github.com/go-python/gpython/internal/python"
)

func (ag *AsyncGenerator) Type() *python.Type {
	return AsyncGeneratorType
}

// M__repr__ returns the async_generator repr.
func (ag *AsyncGenerator) M__repr__() (python.Object, error) {
	return python.String("<async_generator object " + ag.Code.Name + ">"), nil
}

// M__str__ returns the async_generator repr.
func (ag *AsyncGenerator) M__str__() (python.Object, error) {
	return ag.M__repr__()
}

// M__getattr__ exposes __name__, __qualname__ and __doc__ for an async
// generator.
func (ag *AsyncGenerator) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "__name__":
		return python.String(ag.Code.Name), nil
	case "__qualname__":
		// Deviation from CPython 3.15: gpython's Code does not retain the
		// qualname MAKE_FUNCTION was given, so a nested async generator
		// reports its code name here.
		return python.String(ag.Code.Name), nil
	case "__doc__":
		return coroutineDoc(ag.Code), nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'async_generator' object has no attribute '%s'", name)
}

// M__aiter__ returns the async generator itself.
func (ag *AsyncGenerator) M__aiter__() (python.Object, error) {
	return ag, nil
}

// M__anext__ returns the awaitable that advances the async generator one
// step with a None send value.
func (ag *AsyncGenerator) M__anext__() (python.Object, error) {
	return &AsyncGenAwait{
		ag:     ag,
		typ:    AsyncGenAsendType,
		kind:   agAsend,
		arg:    python.None,
		opName: "anext()",
	}, nil
}

// AsyncGenAwait is the awaitable returned by async_generator.__anext__,
// asend, athrow and aclose. Its Type is AsyncGenAsendType for __anext__ and
// asend, and AsyncGenAthrowType for athrow and aclose.
type AsyncGenAwait struct {
	ag        *AsyncGenerator
	typ       *python.Type
	kind      agAwaitKind
	arg       python.Object
	rawArgs   python.Tuple
	rawKwargs python.StringDict
	exc       *python.Exception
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
	value python.Object
	err   error
}

// step advances the async generator frame one step. sendVal is sent into a
// suspended frame; a throw or close supplies rawArgs/directExc. opName is the
// Python method name used in CPython's "asynchronous generator is already
// running" errors.
func (ag *AsyncGenerator) step(sendVal python.Object, hasThrow bool, rawArgs python.Tuple, rawKwargs python.StringDict, directExc *python.Exception, opName string) agStepEvent {
	if ag.State == CoroRunning {
		return agStepEvent{kind: agEventError,
			err: python.ExceptionNewf(python.RuntimeError, "%s: asynchronous generator is already running", opName)}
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
		} else if sendVal != nil && sendVal != python.None {
			return agStepEvent{kind: agEventError,
				err: python.ExceptionNewf(python.TypeError, "can't send non-None value to a just-started async generator")}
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
	res, err := python.VmRunFrame(frame)
	if err != nil {
		ag.State = CoroClosed
		ag.Frame = nil
		if python.IsException(python.StopIteration, err) {
			return agStepEvent{kind: agEventError,
				err: python.ExceptionNewf(python.RuntimeError, "async generator raised StopIteration")}
		}
		if python.IsException(python.StopAsyncIteration, err) {
			return agStepEvent{kind: agEventError,
				err: python.ExceptionNewf(python.RuntimeError, "async generator raised StopAsyncIteration")}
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
func (a *AsyncGenAwait) Type() *python.Type {
	return a.typ
}

// M__repr__ returns a short awaitable repr.
func (a *AsyncGenAwait) M__repr__() (python.Object, error) {
	return python.String("<" + a.typ.Name + " object>"), nil
}

// M__iter__ returns the awaitable as its own iterator.
func (a *AsyncGenAwait) M__iter__() (python.Object, error) {
	return a, nil
}

// M__next__ resumes the awaitable with None.
func (a *AsyncGenAwait) M__next__() (python.Object, error) {
	return a.Send(python.None)
}

// M__await__ returns the awaitable itself.
func (a *AsyncGenAwait) M__await__() (python.Object, error) {
	return a, nil
}

// finish maps an async generator step event to the awaitable protocol: a
// user yield completes the awaitable with StopIteration(value), an await
// suspension yields its value, completion raises StopAsyncIteration (or
// completes aclose with None), and an error propagates.
func (a *AsyncGenAwait) finish(ev agStepEvent) (python.Object, error) {
	switch ev.kind {
	case agEventUserYield:
		a.done = true
		if a.kind == agAclose {
			return nil, python.ExceptionNewf(python.RuntimeError, "async generator ignored GeneratorExit")
		}
		return nil, stopIterationInstance(ev.value)
	case agEventAwaitYield:
		return ev.value, nil
	case agEventFinished:
		a.done = true
		if a.kind == agAclose {
			return nil, stopIterationInstance(python.None)
		}
		return nil, stopAsyncIterationInstance()
	case agEventError:
		a.done = true
		if a.kind == agAclose && python.IsException(python.GeneratorExit, ev.err) {
			return nil, stopIterationInstance(python.None)
		}
		return nil, ev.err
	}
	return nil, python.ExceptionNewf(python.SystemError, "async generator: unknown step event")
}

// Send drives the awaitable. The first call starts the async generator
// operation; later calls resume an inner await suspension.
func (a *AsyncGenAwait) Send(value python.Object) (python.Object, error) {
	if a.done {
		return nil, python.ExceptionNewf(python.RuntimeError, "%s", agAwaitReuseMessage(a.kind))
	}
	if !a.started {
		if value != nil && value != python.None {
			return nil, python.ExceptionNewf(python.TypeError, "can't send non-None value to a just-started async generator")
		}
		a.started = true
		var ev agStepEvent
		switch a.kind {
		case agAsend:
			ev = a.ag.step(a.arg, false, nil, python.StringDict{}, nil, a.opName)
		case agAthrow:
			ev = a.ag.step(nil, true, a.rawArgs, a.rawKwargs, a.exc, a.opName)
		case agAclose:
			ev = a.ag.step(nil, true, nil, python.StringDict{}, a.exc, a.opName)
		}
		return a.finish(ev)
	}
	return a.finish(a.ag.step(value, false, nil, python.StringDict{}, nil, a.opName))
}

// Throw throws args into the async generator at its current suspension.
func (a *AsyncGenAwait) Throw(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if a.done {
		return nil, python.ExceptionNewf(python.RuntimeError, "%s", agAwaitReuseMessage(a.kind))
	}
	if !a.started {
		a.started = true
	}
	return a.finish(a.ag.step(nil, true, args, kwargs, nil, a.opName))
}

// Close marks the awaitable done without closing the async generator, as
// CPython's async_generator_asend.close does.
func (a *AsyncGenAwait) Close() (python.Object, error) {
	a.done = true
	return python.None, nil
}

// AsyncNextDefault is the awaitable returned by anext(iter, default). It
// forwards every step to the inner awaitable and replaces StopAsyncIteration
// with the default value.
