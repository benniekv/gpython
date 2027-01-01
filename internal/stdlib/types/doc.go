// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package types implements CPython's _types accelerator and the types module.
//
// CPython 3.15 exposes the type objects in Modules/_typesmodule.c and builds
// the types module in Lib/types.py on top of `from _types import *`. gpython
// maps each _types name to the Go type object gpython already has, or to a
// placeholder type object where the runtime has no such concrete type yet, and
// defines the pure-Python half (SimpleNamespace, DynamicClassAttribute,
// new_class, resolve_bases, prepare_class, get_original_bases, coroutine and
// _GeneratorWrapper) in Python source.
//
// Recorded deviations from CPython 3.15.2:
//   - FIXME phase 65: gpython has no separate builtin_function_or_method,
//     wrapper_descriptor, method-wrapper, method_descriptor,
//     classmethod_descriptor, getset_descriptor, member_descriptor,
//     PyCapsule or lazy_import type; those names are placeholder type objects.
//     BuiltinFunctionType and BuiltinMethodType alias pytypes.MethodType and
//     MethodType aliases it too.
//   - EllipsisType is pytypes.EllipsisTypeType (named "EllipsisType", not
//     "ellipsis"); NotImplementedType is a placeholder because gpython's
//     NotImplemented is an exception instance (not a singleton type).
//   - FIXME phase 36: GeneratorType, CoroutineType and AsyncGeneratorType are
//     the pyexec types; their __module__ is empty rather than "builtins".
//   - SimpleNamespace is a Python class here (CPython 3.15 has a C version in
//     _types); it implements the same surface without __slots__, with
//     gpython's generic attribute-error wording and NotImplementedError
//     singleton, and unsupported ordering uses gpython's arithmetic TypeError.
//   - FIXME phase 65: coroutine() validates its argument and returns coroutine
//     or generator functions unchanged; the CO_ITERABLE_COROUTINE code flag
//     rewrite and the pure-Python _GeneratorWrapper fallback are not
//     performed because the runtime has no code.replace().
package types
