// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Implement builtin functions eval and exec

package vm

import (
	"strings"

	"github.com/go-python/gpython/internal/python"
)

func builtinEvalOrExec(ctx python.Context, args python.Tuple, kwargs, currentLocals, currentGlobals, builtins python.StringDict, mode python.CompileMode) (python.Object, error) {
	var (
		cmd     python.Object
		globals python.Object = python.None
		locals  python.Object = python.None
	)
	err := python.UnpackTuple(args, kwargs, string(mode), 1, 3, &cmd, &globals, &locals)
	if err != nil {
		return nil, err
	}
	if globals == python.None {
		globals = currentGlobals
		if locals == python.None {
			locals = currentLocals
		}
	} else if locals == python.None {
		locals = globals
	}
	// FIXME this can be a mapping too
	globalsDict, err := python.DictCheck(globals)
	if err != nil {
		return nil, python.ExceptionNewf(python.TypeError, "globals must be a dict")
	}
	localsDict, err := python.DictCheck(locals)
	if err != nil {
		return nil, python.ExceptionNewf(python.TypeError, "locals must be a dict")
	}

	// Set __builtins__ if not set
	if _, ok := globalsDict.Get("__builtins__"); !ok {
		globalsDict.Set("__builtins__", builtins)
	}

	var codeStr string
	var code *python.Code
	switch x := cmd.(type) {
	case *python.Code:
		code = x
	case python.String:
		codeStr = string(x)
	case python.Bytes:
		codeStr = string(x)
	default:
		return nil, python.ExceptionNewf(python.TypeError, "%s() arg 1 must be a string, bytes or code object", mode)

	}
	if code == nil {
		codeStr = strings.TrimLeft(codeStr, " \t")
		code, err = python.Compile(codeStr, "<string>", mode, 0, true)
		if err != nil {
			return nil, err
		}
	}
	if code.GetNumFree() > 0 {
		return nil, python.ExceptionNewf(python.TypeError, "code passed to %s() may not contain free variables", mode)
	}
	return ctx.RunCode(code, globalsDict, localsDict, nil)
}

func builtinEval(ctx python.Context, args python.Tuple, kwargs, currentLocals, currentGlobals, builtins python.StringDict) (python.Object, error) {
	return builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, python.EvalMode)
}

func builtinExec(ctx python.Context, args python.Tuple, kwargs, currentLocals, currentGlobals, builtins python.StringDict) (python.Object, error) {
	_, err := builtinEvalOrExec(ctx, args, kwargs, currentLocals, currentGlobals, builtins, python.ExecMode)
	if err != nil {
		return nil, err
	}
	return python.None, nil
}
