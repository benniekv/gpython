// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Generator objects

// Package pyexec implements Python generator, coroutine, async generator and
// awaitable objects on top of the core frame and VM run hook.
package pyexec

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Generator object
type Generator struct {
	// Note: gi_frame can be NULL if the generator is "finished"
	Frame *pytypes.Frame

	// True if generator is being executed.
	Running bool

	// The code object backing the generator
	Code *pytypes.Code

	// List of weak reference.
	Weakreflist pytypes.Object
}

var GeneratorType = pytypes.NewType("generator", "generator object")

func init() {
	// FIXME would like to do this with introspection
	GeneratorType.Dict.Set("send", pytypes.MustNewMethod("send", func(self pytypes.Object, value pytypes.Object) (pytypes.Object, error) {
		return self.(*Generator).Send(value)
	}, 0, "send(arg) -> send 'arg' into generator,\nreturn next yielded value or raise StopIteration."))
	GeneratorType.Dict.Set("throw", pytypes.MustNewMethod("throw", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return self.(*Generator).Throw(args, kwargs)
	}, 0, "throw(typ[,val[,tb]]) -> raise exception in generator,\nreturn next yielded value or raise StopIteration."))
	GeneratorType.Dict.Set("close", pytypes.MustNewMethod("close", func(self pytypes.Object) (pytypes.Object, error) {
		return self.(*Generator).Close()
	}, 0, "close() -> raise GeneratorExit inside generator."))
}

// Type of this object
func (o *Generator) Type() *pytypes.Type {
	return GeneratorType
}

// Define a new generator
func NewGenerator(frame *pytypes.Frame) *Generator {
	g := &Generator{
		Frame:   frame,
		Running: false,
		Code:    frame.Code,
	}
	return g
}

func (it *Generator) M__iter__() (pytypes.Object, error) {
	return it, nil
}

// generator.__next__()
//
// Starts the execution of a generator function or resumes it at the
// last executed yield expression. When a generator function is
// resumed with a __next__() method, the current yield expression
// always evaluates to None. The execution then continues to the next
// yield expression, where the generator is suspended again, and the
// value of the expression_list is returned to next()‘s caller. If the
// generator exits without yielding another value, a StopIteration
// exception is raised.
//
// This method is normally called implicitly, e.g. by a for loop, or by the built-in next() function.
func (it *Generator) M__next__() (pytypes.Object, error) {
	return it.Send(pytypes.None)
}

// generator.send(value)
//
// Resumes the execution and “sends” a value into the generator
// function. The value argument becomes the result of the current
// yield expression. The send() method returns the next value yielded
// by the generator, or raises StopIteration if the generator exits
// without yielding another value. When send() is called to start the
// generator, it must be called with None as the argument, because
// there is no yield expression that could receive the value.
func (it *Generator) Send(arg pytypes.Object) (pytypes.Object, error) {
	if it.Running {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "generator already executing")
	}
	if it.Frame.Lasti == 0 {
		if arg != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "can't send non-None value to a just-started generator")
		}
	} else {
		// If already returned a non yield value then stop
		if !it.Frame.Yielded {
			return nil, pytypes.StopIteration
		}
		// Push arg onto the frame's value stack
		it.Frame.Stack = append(it.Frame.Stack, arg)
	}
	it.Running = true
	res, err := pytypes.VmRunFrame(it.Frame)
	it.Running = false
	if err != nil {
		return nil, err
	}
	if it.Frame.Yielded {
		return res, nil
	}
	return nil, pytypes.StopIteration
}

// generator.throw(type[, value[, traceback]])
//
// Raises an exception of type type at the point where generator was
// paused, and returns the next value yielded by the generator
// function. If the generator exits without yielding another value, a
// StopIteration exception is raised. If the generator function does
// not catch the passed-in exception, or raises a different exception,
// then that exception propagates to the caller.
func (it *Generator) Throw(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if it.Running {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "generator already executing")
	}
	if it.Frame.Lasti == 0 {
		// Throwing into a just-started generator never runs the body; the
		// exception propagates immediately and the generator is finished.
		exc, err := exceptionFromThrowArgs(args, kwargs)
		if err != nil {
			return nil, err
		}
		return nil, exc
	}
	if !it.Frame.Yielded {
		// An already exhausted generator propagates the exception.
		exc, err := exceptionFromThrowArgs(args, kwargs)
		if err != nil {
			return nil, err
		}
		return nil, exc
	}
	yielded, restarted, err := frameThrowResume(it.Frame, args, kwargs, nil)
	if err != nil {
		return nil, err
	}
	if !restarted {
		return yielded, nil
	}
	it.Running = true
	res, err := pytypes.VmRunFrame(it.Frame)
	it.Running = false
	if err != nil {
		return nil, err
	}
	if it.Frame.Yielded {
		return res, nil
	}
	return nil, pytypes.StopIteration
}

// generator.close()
//
// Raises a GeneratorExit at the point where the generator function
// was paused. If the generator function then raises StopIteration (by
// exiting normally, or due to already being closed) or GeneratorExit
// (by not catching the exception), close returns to its caller. If
// the generator yields a value, a RuntimeError is raised. If the
// generator raises any other exception, it is propagated to the
// caller. close() does nothing if the generator has already exited
// due to an exception or normal exit.
func (it *Generator) Close() (pytypes.Object, error) {
	if it.Running {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "generator already executing")
	}
	if it.Frame.Lasti == 0 || !it.Frame.Yielded {
		return pytypes.None, nil
	}
	exc := &pytypes.Exception{Base: pytypes.GeneratorExit, Args: pytypes.Tuple{}, Dict: pytypes.NewStringDict()}
	it.Frame.PendingException = exc
	it.Frame.SendIter = nil
	it.Frame.Yielded = false
	it.Running = true
	_, err := pytypes.VmRunFrame(it.Frame)
	it.Running = false
	if err != nil {
		if pytypes.IsException(pytypes.GeneratorExit, err) {
			return pytypes.None, nil
		}
		if pytypes.IsException(pytypes.StopIteration, err) {
			return pytypes.None, nil
		}
		return nil, err
	}
	if it.Frame.Yielded {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "generator ignored GeneratorExit")
	}
	return pytypes.None, nil
}

// Check interface is satisfied
var _ pytypes.I_generator = (*Generator)(nil)
