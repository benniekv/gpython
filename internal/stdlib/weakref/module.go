// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package weakref implements the minimal _weakref module that phase 55's
// collections and functools imports need, extended in phase 59 with the
// names the carried Lib/weakref.py imports so copy.py can load, and registers
// the Python module _weakref.
//
// CPython's _weakref is provided by Modules/_weakref.c and used heavily by
// copy, collections.OrderedDict and the abc machinery. gpython has no weak
// references yet, so proxy returns the object itself and ref keeps a strong
// reference; phase 74 owns the full _weakref surface (weak semantics,
// callbacks, invalidation) and the weak reference semantics.
package weakref

// FIXME phase 74: ref holds a strong reference instead of a weak one, proxy
// returns the target unchanged, getweakrefcount always reports 0 and
// getweakrefs always reports none; the WeakKeyDictionary and WeakValueDictionary
// callbacks and the proxy invalidation behaviour remain unimplemented.

import "github.com/go-python/gpython/internal/pytypes"

// weakrefModule is the _weakref ModuleImpl registered at package init.
var weakrefModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_weakref"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "ref", Value: refType},
		pytypes.DictItem{Key: "ReferenceType", Value: refType},
		pytypes.DictItem{Key: "ProxyType", Value: proxyType},
		pytypes.DictItem{Key: "CallableProxyType", Value: callableProxyType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("proxy", proxyMethod, 0,
			"Return a proxy object for the referent."),
		pytypes.MustNewMethod("getweakrefcount", getWeakrefCountMethod, 0,
			"Return the number of weak references to object."),
		pytypes.MustNewMethod("getweakrefs", getWeakrefsMethod, 0,
			"Return a list of all weak reference objects pointing to object."),
		pytypes.MustNewMethod("_remove_dead_weakref", removeDeadWeakrefMethod, 0,
			"Remove a dead weak reference from a dictionary."),
	},
}

// proxyMethod implements _weakref.proxy(object[, callback]).
//
// FIXME phase 74: gpython returns the referent instead of a weak proxy.
func proxyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "proxy() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "proxy expected 1 or 2 arguments, got %d", len(args))
	}
	return args[0], nil
}

// getWeakrefCountMethod implements _weakref.getweakrefcount(object).
//
// FIXME phase 74: gpython does not track weak references, so the count is
// always 0.
func getWeakrefCountMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getweakrefcount() takes exactly one argument (%d given)", len(args))
	}
	return pytypes.Int(0), nil
}

// getWeakrefsMethod implements _weakref.getweakrefs(object).
//
// FIXME phase 74: gpython does not track weak references, so the result is
// always an empty list.
func getWeakrefsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getweakrefs() takes exactly one argument (%d given)", len(args))
	}
	return pytypes.NewList(), nil
}

// removeDeadWeakrefMethod implements _weakref._remove_dead_weakref(dict, key).
//
// FIXME phase 74: gpython cannot observe dead weak references, so this is a
// no-op returning None.
func removeDeadWeakrefMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_remove_dead_weakref() takes exactly 2 arguments (%d given)", len(args))
	}
	return pytypes.None, nil
}

// init registers the _weakref module.
func init() {
	pytypes.RegisterModule(weakrefModule)
}
