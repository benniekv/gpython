// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package inspect provides the small inspect surface Lib/contextlib.py needs
// in Python 3.15 and registers the Python module inspect.
//
// CPython 3.15's contextlib._lookup_special imports inspect.getattr_static and
// inspect._descriptor_get to resolve __enter__ and __exit__ on a context
// manager, and ContextDecorator.__call__ asks inspect whether a function is a
// coroutine, generator or async generator. The carried Lib/inspect.py reaches
// phase 65's _ast and dis modules, so this package is a minimal pulled-forward
// prerequisite for phase 56's contextlib gate. Phase 65 replaces it with the
// full inspect module.
package inspect

// FIXME phase 65: only getattr_static, _descriptor_get, iscoroutinefunction,
// isgeneratorfunction, isasyncgenfunction, markcoroutinefunction and unwrap
// exist; the rest of inspect (signature, getsource, getmembers, ...) is absent.

import "github.com/go-python/gpython/internal/pytypes"

// inspectModule is the registered inspect module.
var inspectModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "inspect",
		Doc:  "Minimal inspect shim for contextlib (full module is phase 65).",
	},
	CodeSrc: inspectSource,
}

// inspectSource implements the functions contextlib reads.
const inspectSource = `_sentinel = object()
_is_coroutine_mark = object()

CO_GENERATOR = 0x20
CO_COROUTINE = 0x80
CO_ASYNC_GENERATOR = 0x200


def _static_lookup(cls, attr):
    for base in cls.__mro__:
        d = base.__dict__
        if attr in d:
            return d[attr]
    return _sentinel


def getattr_static(obj, attr, default=_sentinel):
    """Retrieve attributes without invoking descriptors or __getattr__."""
    if isinstance(obj, type):
        result = _static_lookup(obj, attr)
        if result is _sentinel and attr in obj.__dict__:
            result = obj.__dict__[attr]
    else:
        result = _sentinel
        try:
            d = obj.__dict__
        except AttributeError:
            d = None
        if d is not None and attr in d:
            result = d[attr]
        if result is _sentinel:
            result = _static_lookup(type(obj), attr)
    if result is _sentinel:
        if default is not _sentinel:
            return default
        raise AttributeError(attr)
    return result


def _descriptor_get(descriptor, obj):
    if isinstance(descriptor, type):
        return descriptor
    get = getattr(type(descriptor), '__get__', _sentinel)
    if get is _sentinel:
        get = getattr(descriptor, '__get__', _sentinel)
        if get is _sentinel:
            return descriptor
        return get(obj, type(obj))
    return get(descriptor, obj, type(obj))


def _has_code_flag(obj, flag):
    while True:
        code = getattr(obj, '__code__', None)
        if code is not None:
            return (code.co_flags & flag) != 0
        func = getattr(obj, '__func__', None)
        if func is None:
            return False
        obj = func


def isgeneratorfunction(obj):
    return _has_code_flag(obj, CO_GENERATOR)


def iscoroutinefunction(obj):
    if _has_code_flag(obj, CO_COROUTINE):
        return True
    target = getattr(obj, '__func__', obj)
    return getattr(target, '_is_coroutine_marker', None) is _is_coroutine_mark


def isasyncgenfunction(obj):
    return _has_code_flag(obj, CO_ASYNC_GENERATOR)


def markcoroutinefunction(func):
    if hasattr(func, '__func__'):
        func = func.__func__
    func._is_coroutine_marker = _is_coroutine_mark
    return func


# FIXME phase 65: minimal unwrap for dataclasses._add_slots, which unwraps a
# class member before looking for its __class__ cell; the full inspect module
# keeps the stop predicate, the cycle error and memo semantics.
def unwrap(func, *, stop=None):
    if stop is None:
        stop = lambda f: False
    memo = set()
    f = func
    while hasattr(f, '__wrapped__'):
        if id(f) in memo:
            raise ValueError('wrapper loop when unwrapping')
        memo.add(id(f))
        f = f.__wrapped__
        if stop(f):
            return f
    return f
`

// init registers the module.
func init() {
	pytypes.RegisterModule(inspectModule)
}
