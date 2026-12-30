// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Implement builtin functions eval and exec

package vm

import (
	"strings"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

func builtinEvalOrExec(ctx pytypes.Context, args pytypes.Tuple, kwargs, currentLocals, currentGlobals, builtins pytypes.StringDict, mode pytypes.CompileMode) (pytypes.Object, error) {
	var (
		cmd     pytypes.Object
		globals pytypes.Object = pytypes.None
		locals  pytypes.Object = pytypes.None
	)
	err := pytypes.UnpackTuple(args, kwargs, string(mode), 1, 3, &cmd, &globals, &locals)
	if err != nil {
		return nil, err
	}
	if globals == pytypes.None {
		globals = currentGlobals
		if locals == pytypes.None {
			locals = currentLocals
		}
	} else if locals == pytypes.None {
		locals = globals
	}
	// FIXME this can be a mapping too
	globalsDict, err := pytypes.DictCheck(globals)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "globals must be a dict")
	}
	localsDict, err := pytypes.DictCheck(locals)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "locals must be a dict")
	}

	// Set __builtins__ if not set
	if _, ok := globalsDict.Get("__builtins__"); !ok {
		globalsDict.Set("__builtins__", builtins)
	}

	var codeStr string
	var code *pytypes.Code
	switch x := cmd.(type) {
	case *pytypes.Code:
		code = x
	case pytypes.String:
		codeStr = string(x)
	case pytypes.Bytes:
		codeStr = string(x)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() arg 1 must be a string, bytes or code object", mode)

	}
	if code == nil {
		codeStr = strings.TrimLeft(codeStr, " \t")
		code, err = python.Compile(codeStr, "<string>", mode, 0, true)
		if err != nil {
			return nil, err
		}
	}
	if code.GetNumFree() > 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "code passed to %s() may not contain free variables", mode)
	}
	return ctx.RunCode(code, globalsDict, localsDict, nil)
}

func builtinEval(ctx pytypes.Context, args pytypes.Tuple, kwargs, currentLocals, currentGlobals, builtins pytypes.StringDict) (pytypes.Object, error) {
	return builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, pytypes.EvalMode)
}

func builtinExec(ctx pytypes.Context, args pytypes.Tuple, kwargs, currentLocals, currentGlobals, builtins pytypes.StringDict) (pytypes.Object, error) {
	_, err := builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, pytypes.ExecMode)
	if err != nil {
		return nil, err
	}
	return pytypes.None, nil
}
