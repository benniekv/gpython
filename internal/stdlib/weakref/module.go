// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package weakref implements the minimal _weakref module that phase 55's
// collections and functools imports need, and registers the Python module
// _weakref.
//
// CPython's _weakref is provided by Modules/_weakref.c and used heavily by
// copy, collections.OrderedDict and the abc machinery. gpython has no weak
// references yet, so proxy returns the object itself; phase 74 owns the full
// _weakref surface (ref, WeakKeyDictionary support, callbacks) and the weak
// reference semantics.
package weakref

// FIXME phase 74: only proxy is provided, and it returns the target object
// unchanged rather than a weak proxy; ref, getweakrefcount and the proxy
// invalidation behaviour remain unimplemented.

import "github.com/go-python/gpython/internal/pytypes"

// weakrefModule is the _weakref ModuleImpl registered at package init.
var weakrefModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_weakref"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("proxy", proxyMethod, 0,
			"Return a proxy object for the referent."),
	},
}

// proxyMethod implements _weakref.proxy(object[, callback]).
func proxyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "proxy() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "proxy expected 1 or 2 arguments, got %d", len(args))
	}
	return args[0], nil
}

// init registers the _weakref module.
func init() {
	pytypes.RegisterModule(weakrefModule)
}
