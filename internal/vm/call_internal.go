// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// callInternal: the interpreter-aware function call path.

package vm

import (
	"sort"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pyintrospect"
	"github.com/go-python/gpython/internal/pytypes"
)

// As pytypes.Call but takes an interpreter Frame object
//
// Used to implement some interpreter magic like locals(), globals() etc, and
// to hand the active Context to context-aware methods such as str.encode and
// bytes.decode.
func callInternal(fn pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict, f *pytypes.Frame) (pytypes.Object, error) {
	// A bound context-aware method (str.encode, bytes.decode) is called with
	// its receiver and the frame's Context.
	if bm, ok := fn.(*pytypes.BoundMethod); ok {
		if method, ok := bm.Method.(*pytypes.Method); ok {
			if cf := method.ContextFunction(); cf != nil {
				return cf(f.Context, bm.Self, args, kwargs)
			}
		}
	}
	if method, ok := fn.(*pytypes.Method); ok {
		if cf := method.ContextFunction(); cf != nil {
			return cf(f.Context, method.Module, args, kwargs)
		}
		switch x := method.Internal(); x {
		case pytypes.InternalMethodNone:
		case pytypes.InternalMethodGlobals:
			return f.Globals, nil
		case pytypes.InternalMethodLocals:
			// PEP 667: optimized scopes get an independent snapshot; module
			// and class scopes get their live namespace dictionary.
			return f.BuiltinLocals(), nil
		case pytypes.InternalMethodImport:
			return importbootstrap.BuiltinImport(f.Context, nil, args, kwargs, f.Globals)
		case pytypes.InternalMethodEval:
			return builtinEval(f.Context, args, kwargs, f.BuiltinLocals(), f.Globals, f.Builtins)
		case pytypes.InternalMethodExec:
			return builtinExec(f.Context, args, kwargs, f.BuiltinLocals(), f.Globals, f.Builtins)
		case pytypes.InternalMethodVars:
			if kwargs.Len() > 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "vars() takes no keyword arguments")
			}
			switch len(args) {
			case 0:
				return f.BuiltinLocals(), nil
			case 1:
				attr, err := pytypes.GetAttrString(args[0], "__dict__")
				if err != nil {
					return nil, err
				}
				return attr, nil
			default:
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "vars() takes at most 1 argument (%d given)", len(args))
			}
		case pytypes.InternalMethodDir:
			if kwargs.Len() > 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "dir() takes no keyword arguments")
			}
			switch len(args) {
			case 0:
				names := f.BuiltinLocals().Keys()
				sort.Strings(names)
				return pytypes.NewListFromStrings(names), nil
			case 1:
				return pyintrospect.Dir(args[0])
			default:
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "dir expected at most 1 argument, got %d", len(args))
			}
		default:
			return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Internal method %v not found", x)
		}
	}
	return pytypes.CallWithGlobals(fn, args, kwargs, f.Globals)
}
