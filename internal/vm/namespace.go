// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// EvalCode entry points, including the class-body namespace variant.

package vm

import "github.com/go-python/gpython/internal/pytypes"

// EvalCode runs a new virtual machine on a Code object.
//
// Any parameters are expected to have been decoded into locals. Returns an
// Object and an error. The error will be a pytypes.ExceptionInfo.
//
// This is the equivalent of PyEval_EvalCode with closure support.
func EvalCode(ctx pytypes.Context, co *pytypes.Code, globals, locals pytypes.StringDict, args []pytypes.Object, kws pytypes.StringDict, defs []pytypes.Object, kwdefs pytypes.StringDict, closure pytypes.Tuple) (retval pytypes.Object, err error) {
	return evalCodeCommon(ctx, co, globals, locals, nil, args, kws, defs, kwdefs, closure)
}

// EvalCodeInNamespace is EvalCode with a Python mapping object as the frame's
// local namespace, used to run a class body whose __prepare__ returned a
// mapping rather than a plain dict (PEP 3115).
func EvalCodeInNamespace(ctx pytypes.Context, co *pytypes.Code, globals pytypes.StringDict, namespace pytypes.Object, args []pytypes.Object, kws pytypes.StringDict, defs []pytypes.Object, kwdefs pytypes.StringDict, closure pytypes.Tuple) (retval pytypes.Object, err error) {
	return evalCodeCommon(ctx, co, globals, pytypes.NewStringDict(), namespace, args, kws, defs, kwdefs, closure)
}

// init wires the namespace-aware evaluator into pytypes so the class builder
// can run a class body against a custom namespace.
func init() {
	pytypes.VmEvalCodeInNamespace = EvalCodeInNamespace
}
