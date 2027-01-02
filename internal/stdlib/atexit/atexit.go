// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package atexit implements the minimal atexit module the carried
// Lib/weakref.py finalize class imports.
//
// Phase 74 owns the rebuilt atexit module; phase 63 pulls forward register,
// unregister, _clear, _ncallbacks and _run_exitfuncs so weakref.finalize and
// tempfile.TemporaryDirectory work. Exit callbacks are stored per process and
// are not run automatically at interpreter shutdown yet.
//
// Deviation from CPython 3.15:
//   - gpython does not run the registered callbacks when the interpreter
//     exits; _run_exitfuncs does. FIXME phase 74.
package atexit

import (
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// callback is one registered exit function.
type callback struct {
	fn     pytypes.Object
	args   pytypes.Tuple
	kwargs pytypes.StringDict
}

// state holds the registered callbacks in registration order.
type state struct {
	mu sync.Mutex
	cb []callback
}

// exitState is the single process-wide atexit table.
var exitState = &state{}

// atexitModule is the atexit module implementation.
var atexitModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "atexit",
		Doc:  "Call functions when the program exits.",
	},
	CodeSrc: "del __builtins__\n",
}

// init registers the module methods.
func init() {
	atexitModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("register", atexitRegister, 0,
			"register(func, *args, **kwargs) -> func"),
		pytypes.MustNewMethod("unregister", atexitUnregister, 0,
			"unregister(func) -> None"),
		pytypes.MustNewMethod("_clear", atexitClear, 0, "_clear() -> None"),
		pytypes.MustNewMethod("_ncallbacks", atexitNcallbacks, 0,
			"_ncallbacks() -> integer"),
		pytypes.MustNewMethod("_run_exitfuncs", atexitRun, 0,
			"_run_exitfuncs() -> None"),
	}
	pytypes.RegisterModule(atexitModule)
}

// atexitRegister implements register(func, *args, **kwargs).
func atexitRegister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"register() takes at least 1 argument (0 given)")
	}
	fn := args[0]
	rest := args[1:].Copy()
	kw := kwargs.Copy()
	exitState.mu.Lock()
	exitState.cb = append(exitState.cb, callback{fn: fn, args: rest, kwargs: kw})
	exitState.mu.Unlock()
	return fn, nil
}

// atexitUnregister implements unregister(func).
func atexitUnregister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unregister() takes exactly one argument (%d given)", len(args))
	}
	target := args[0]
	exitState.mu.Lock()
	defer exitState.mu.Unlock()
	out := exitState.cb[:0]
	for _, cb := range exitState.cb {
		if cb.fn == target {
			continue
		}
		out = append(out, cb)
	}
	exitState.cb = out
	return pytypes.None, nil
}

// atexitClear implements _clear().
func atexitClear(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_clear() takes no arguments")
	}
	exitState.mu.Lock()
	exitState.cb = nil
	exitState.mu.Unlock()
	return pytypes.None, nil
}

// atexitNcallbacks implements _ncallbacks().
func atexitNcallbacks(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_ncallbacks() takes no arguments")
	}
	exitState.mu.Lock()
	n := len(exitState.cb)
	exitState.mu.Unlock()
	return pytypes.Int(n), nil
}

// atexitRun implements _run_exitfuncs(): callbacks run in reverse order.
func atexitRun(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_run_exitfuncs() takes no arguments")
	}
	for {
		exitState.mu.Lock()
		if len(exitState.cb) == 0 {
			exitState.mu.Unlock()
			return pytypes.None, nil
		}
		cb := exitState.cb[len(exitState.cb)-1]
		exitState.cb = exitState.cb[:len(exitState.cb)-1]
		exitState.mu.Unlock()
		if _, err := pytypes.Call(cb.fn, cb.args, cb.kwargs); err != nil {
			return nil, err
		}
	}
}
