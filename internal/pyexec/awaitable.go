// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The AsyncNextDefault awaitable and the coroutine type registration init,
// split from asyncgen.go so each file stays under the 500-line limit.

package pyexec

import (
	"github.com/go-python/gpython/internal/pytypes"
)

type AsyncNextDefault struct {
	inner pytypes.Object
	def   pytypes.Object
}

// NewAsyncNextWithDefault wraps inner so that StopAsyncIteration becomes
// default.
func NewAsyncNextWithDefault(inner, def pytypes.Object) pytypes.Object {
	return &AsyncNextDefault{inner: inner, def: def}
}

// Type of the anext default awaitable.
func (a *AsyncNextDefault) Type() *pytypes.Type {
	return AsyncNextDefaultType
}

// M__repr__ returns a short awaitable repr.
func (a *AsyncNextDefault) M__repr__() (pytypes.Object, error) {
	return pytypes.String("<async_generator_asend_default object>"), nil
}

// M__iter__ returns the awaitable as its own iterator.
func (a *AsyncNextDefault) M__iter__() (pytypes.Object, error) {
	return a, nil
}

// M__await__ returns the awaitable itself.
func (a *AsyncNextDefault) M__await__() (pytypes.Object, error) {
	return a, nil
}

// M__next__ drives the inner awaitable with None.
func (a *AsyncNextDefault) M__next__() (pytypes.Object, error) {
	return a.Send(pytypes.None)
}

// Send forwards value to the inner awaitable, converting
// StopAsyncIteration into StopIteration(default).
func (a *AsyncNextDefault) Send(value pytypes.Object) (pytypes.Object, error) {
	res, err := SendAwait(a.inner, value)
	if err != nil {
		if pytypes.IsException(pytypes.StopAsyncIteration, err) {
			return nil, stopIterationInstance(a.def)
		}
		return nil, err
	}
	return res, nil
}

// Throw forwards a throw to the inner awaitable.
func (a *AsyncNextDefault) Throw(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return throwIterator(a.inner, args, kwargs)
}

// Close forwards close to the inner awaitable.
func (a *AsyncNextDefault) Close() (pytypes.Object, error) {
	if c, ok := a.inner.(pytypes.I_close); ok {
		return c.Close()
	}
	return pytypes.None, nil
}

// coroutineOneArg unpacks the single argument of a coroutine method call.
func coroutineOneArg(method string, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes exactly one argument (%d given)", method, len(args))
	}
	return args[0], nil
}

// init installs the coroutine and async generator method and property
// tables.
func init() {
	CoroutineType.Dict.Set("send", pytypes.MustNewMethod("send", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*Coroutine).Send(value)
	}, 0, "send(arg) -> send 'arg' into coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("throw", pytypes.MustNewMethod("throw", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return self.(*Coroutine).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in coroutine,\nreturn next yielded value or raise StopIteration."))
	CoroutineType.Dict.Set("close", pytypes.MustNewMethod("close", func(self pytypes.Object) (pytypes.Object, error) {
		return self.(*Coroutine).Close()
	}, 0, "close() -> raise GeneratorExit inside coroutine."))
	CoroutineType.Dict.Set("cr_frame", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil {
			return pytypes.None, nil
		}
		return c.Frame, nil
	}})
	CoroutineType.Dict.Set("cr_code", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		return self.(*Coroutine).Code, nil
	}})
	CoroutineType.Dict.Set("cr_running", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		return pytypes.NewBool(self.(*Coroutine).State == CoroRunning), nil
	}})
	CoroutineType.Dict.Set("cr_await", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		c := self.(*Coroutine)
		if c.Frame == nil || c.Frame.SendIter == nil {
			return pytypes.None, nil
		}
		return c.Frame.SendIter, nil
	}})

	CoroutineWrapperType.Dict.Set("send", pytypes.MustNewMethod("send", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		value, err := coroutineOneArg("send", args)
		if err != nil {
			return nil, err
		}
		return self.(*CoroutineWrapper).Send(value)
	}, 0, "send(arg) -> send 'arg' into the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("throw", pytypes.MustNewMethod("throw", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return self.(*CoroutineWrapper).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in the wrapped coroutine."))
	CoroutineWrapperType.Dict.Set("close", pytypes.MustNewMethod("close", func(self pytypes.Object) (pytypes.Object, error) {
		return self.(*CoroutineWrapper).Close()
	}, 0, "close() -> raise GeneratorExit inside the wrapped coroutine."))

	AsyncGeneratorType.Dict.Set("asend", pytypes.MustNewMethod("asend", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		if len(args) != 1 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "asend() takes exactly one argument (%d given)", len(args))
		}
		opName := "asend()"
		if args[0] == pytypes.None {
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
	AsyncGeneratorType.Dict.Set("athrow", pytypes.MustNewMethod("athrow", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		// Copy args: the VM's call stack slice may be reused before the
		// returned awaitable is driven.
		rawArgs := append(pytypes.Tuple(nil), args...)
		return &AsyncGenAwait{
			ag:        self.(*AsyncGenerator),
			typ:       AsyncGenAthrowType,
			kind:      agAthrow,
			rawArgs:   rawArgs,
			rawKwargs: kwargs,
			opName:    "athrow()",
		}, nil
	}, 0, "athrow(typ[,val[,tb]]) -> raise exception in async generator."))
	AsyncGeneratorType.Dict.Set("aclose", pytypes.MustNewMethod("aclose", func(self pytypes.Object) (pytypes.Object, error) {
		return &AsyncGenAwait{
			ag:     self.(*AsyncGenerator),
			typ:    AsyncGenAthrowType,
			kind:   agAclose,
			exc:    &pytypes.Exception{Base: pytypes.GeneratorExit, Args: pytypes.Tuple{}, Dict: pytypes.NewStringDict()},
			opName: "aclose()",
		}, nil
	}, 0, "aclose() -> raise GeneratorExit inside async generator."))
	AsyncGeneratorType.Dict.Set("ag_frame", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil {
			return pytypes.None, nil
		}
		return ag.Frame, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_code", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		return self.(*AsyncGenerator).Code, nil
	}})
	AsyncGeneratorType.Dict.Set("ag_running", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		return pytypes.NewBool(self.(*AsyncGenerator).State == CoroRunning), nil
	}})
	AsyncGeneratorType.Dict.Set("ag_await", &pytypes.Property{Fget: func(self pytypes.Object) (pytypes.Object, error) {
		ag := self.(*AsyncGenerator)
		if ag.Frame == nil || ag.Frame.SendIter == nil {
			return pytypes.None, nil
		}
		return ag.Frame.SendIter, nil
	}})

	for _, t := range []*pytypes.Type{AsyncGenAsendType, AsyncGenAthrowType} {
		t.Dict.Set("send", pytypes.MustNewMethod("send", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
			value, err := coroutineOneArg("send", args)
			if err != nil {
				return nil, err
			}
			return self.(*AsyncGenAwait).Send(value)
		}, 0, "send(arg) -> send 'arg' into the async generator awaitable."))
		t.Dict.Set("throw", pytypes.MustNewMethod("throw", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			return self.(*AsyncGenAwait).Throw(args, kwargs)
		}, 0, "throw(typ[,val[,tb]]) -> raise exception in the async generator awaitable."))
		t.Dict.Set("close", pytypes.MustNewMethod("close", func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*AsyncGenAwait).Close()
		}, 0, "close() -> close the async generator awaitable."))
	}
}

// coroutineDoc returns a code object's docstring as a Python object.
func coroutineDoc(code *pytypes.Code) pytypes.Object {
	if len(code.Consts) > 0 {
		if s, ok := code.Consts[0].(pytypes.String); ok {
			return s
		}
	}
	return pytypes.None
}
