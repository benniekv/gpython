// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The AsyncNextDefault awaitable and the coroutine type registration init,
// split from asyncgen.go so each file stays under the 500-line limit.

package pyexec

import (
	"github.com/go-python/gpython/internal/python"
)

type AsyncNextDefault struct {
	inner python.Object
	def   python.Object
}

// NewAsyncNextWithDefault wraps inner so that StopAsyncIteration becomes
// default.
func NewAsyncNextWithDefault(inner, def python.Object) python.Object {
	return &AsyncNextDefault{inner: inner, def: def}
}

// Type of the anext default awaitable.
func (a *AsyncNextDefault) Type() *python.Type {
	return AsyncNextDefaultType
}

// M__repr__ returns a short awaitable repr.
func (a *AsyncNextDefault) M__repr__() (python.Object, error) {
	return python.String("<async_generator_asend_default object>"), nil
}

// M__iter__ returns the awaitable as its own iterator.
func (a *AsyncNextDefault) M__iter__() (python.Object, error) {
	return a, nil
}

// M__await__ returns the awaitable itself.
func (a *AsyncNextDefault) M__await__() (python.Object, error) {
	return a, nil
}

// M__next__ drives the inner awaitable with None.
func (a *AsyncNextDefault) M__next__() (python.Object, error) {
	return a.Send(python.None)
}

// Send forwards value to the inner awaitable, converting
// StopAsyncIteration into StopIteration(default).
func (a *AsyncNextDefault) Send(value python.Object) (python.Object, error) {
	res, err := SendAwait(a.inner, value)
	if err != nil {
		if python.IsException(python.StopAsyncIteration, err) {
			return nil, stopIterationInstance(a.def)
		}
		return nil, err
	}
	return res, nil
}

// Throw forwards a throw to the inner awaitable.
func (a *AsyncNextDefault) Throw(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return throwIterator(a.inner, args, kwargs)
}

// Close forwards close to the inner awaitable.
func (a *AsyncNextDefault) Close() (python.Object, error) {
	if c, ok := a.inner.(python.I_close); ok {
		return c.Close()
	}
	return python.None, nil
}

// coroutineOneArg unpacks the single argument of a coroutine method call.
func coroutineOneArg(method string, args python.Tuple) (python.Object, error) {
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "%s() takes exactly one argument (%d given)", method, len(args))
	}
	return args[0], nil
}

// init installs the coroutine and async generator method and property
// tables.
func init() {
	CoroutineType.Dict.Set("send", python.MustNewMethod("send", func(self python.Object, args python.Tuple) (python.Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*Coroutine).Send(value)
	}, 0, "send(arg) -> send 'arg' into coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("throw", python.MustNewMethod("throw", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
		return self.(*Coroutine).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("close", python.MustNewMethod("close", func(self python.Object) (python.Object, error) {
		return self.(*Coroutine).Close()
	}, 0, "close() -> raise GeneratorExit inside coroutine."))
	CoroutineType.Dict.Set("cr_frame", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil {
			return python.None, nil
		}
		return c.Frame, nil
	}})
	CoroutineType.Dict.Set("cr_code", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		return self.(*Coroutine).Code, nil
	}})
	CoroutineType.Dict.Set("cr_running", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		return python.NewBool(self.(*Coroutine).State == CoroRunning), nil
	}})
	CoroutineType.Dict.Set("cr_await", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil || c.Frame.SendIter == nil {
			return python.None, nil
		}
		return c.Frame.SendIter, nil
	}})

	CoroutineWrapperType.Dict.Set("send", python.MustNewMethod("send", func(self python.Object, args python.Tuple) (python.Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*CoroutineWrapper).Send(value)
	}, 0, "send(arg) -> send 'arg' into the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("throw", python.MustNewMethod("throw", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
		return self.(*CoroutineWrapper).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("close", python.MustNewMethod("close", func(self python.Object) (python.Object, error) {
		return self.(*CoroutineWrapper).Close()
	}, 0, "close() -> raise GeneratorExit inside the wrapped coroutine."))

	AsyncGeneratorType.Dict.Set("asend", python.MustNewMethod("asend", func(self python.Object, args python.Tuple) (python.Object, error) {
		if len(args) != 1 {
			return nil, python.ExceptionNewf(python.TypeError, "asend() takes exactly one argument (%d given)", len(args))
		}
		opName := "asend()"
		if args[0] == python.None {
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
	AsyncGeneratorType.Dict.Set("athrow", python.MustNewMethod("athrow", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
		// Copy args: the VM's call stack slice may be reused before the
		// returned awaitable is driven.
		rawArgs := append(python.Tuple(nil), args...)
		return &AsyncGenAwait{
			ag:        self.(*AsyncGenerator),
			typ:       AsyncGenAthrowType,
			kind:      agAthrow,
			rawArgs:   rawArgs,
			rawKwargs: kwargs,
			opName:    "athrow()",
		}, nil
	}, 0, "athrow(typ[,val[,tb]]) -> raise exception in async generator."))
	AsyncGeneratorType.Dict.Set("aclose", python.MustNewMethod("aclose", func(self python.Object) (python.Object, error) {
		return &AsyncGenAwait{
			ag:     self.(*AsyncGenerator),
			typ:    AsyncGenAthrowType,
			kind:   agAclose,
			exc:    &python.Exception{Base: python.GeneratorExit, Args: python.Tuple{}, Dict: python.NewStringDict()},
			opName: "aclose()",
		}, nil
	}, 0, "aclose() -> raise GeneratorExit inside async generator."))
	AsyncGeneratorType.Dict.Set("ag_frame", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil {
			return python.None, nil
		}
		return ag.Frame, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_code", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		return self.(*AsyncGenerator).Code, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_running", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		return python.NewBool(self.(*AsyncGenerator).State == CoroRunning), nil
	}})
	AsyncGeneratorType.Dict.Set("ag_await", &python.Property{Fget: func(self python.Object) (python.Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil || ag.Frame.SendIter == nil {
			return python.None, nil
		}
		return ag.Frame.SendIter, nil
	}})

	for _, t := range []*python.Type{AsyncGenAsendType, AsyncGenAthrowType} {
		t.Dict.Set("send", python.MustNewMethod("send", func(self python.Object, args python.Tuple) (python.Object, error) {
			value, err := coroutineOneArg("send", args)
			if err != nil {
				return nil, err
			}
			return self.(*AsyncGenAwait).Send(value)
		}, 0, "send(arg) -> send 'arg' into the async generator awaitable."))
		t.Dict.Set("throw", python.MustNewMethod("throw", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
			return self.(*AsyncGenAwait).Throw(args, kwargs)
		}, 0, "throw(typ[,val[,tb]]) -> raise exception in the async generator awaitable."))
		t.Dict.Set("close", python.MustNewMethod("close", func(self python.Object) (python.Object, error) {
			return self.(*AsyncGenAwait).Close()
		}, 0, "close() -> close the async generator awaitable."))
	}
}

// coroutineDoc returns a code object's docstring as a Python object.
func coroutineDoc(code *python.Code) python.Object {
	if len(code.Consts) > 0 {
		if s, ok := code.Consts[0].(python.String); ok {
			return s
		}
	}
	return python.None
}
