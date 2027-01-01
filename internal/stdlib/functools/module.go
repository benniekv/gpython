// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package functools implements CPython's _functools accelerator
// (Modules/_functoolsmodule.c) and registers the Python module _functools.
//
// The carried Lib/functools.py defines update_wrapper, wraps, total_ordering,
// lru_cache, cache, singledispatch, singledispatchmethod, cached_property and
// partialmethod in Python, and imports partial, Placeholder, _PlaceholderType,
// _lru_cache_wrapper, cmp_to_key and reduce from _functools. The Python module
// functools is the carried source and is never reimplemented in Go.
package functools

import "github.com/go-python/gpython/internal/pytypes"

// Placeholder is the functools.Placeholder singleton.
var Placeholder pytypes.Object

// placeholderType is functools._PlaceholderType.
var placeholderType = pytypes.NewTypeInModule("_PlaceholderType", "functools",
	"The type of the Placeholder singleton.")

// partialType is functools.partial.
var partialType = pytypes.NewTypeInModule("partial", "functools",
	"partial(func, *args, **keywords) - new function with partial application")

// lruWrapperType is functools._lru_cache_wrapper.
var lruWrapperType = pytypes.NewTypeInModule("_lru_cache_wrapper", "functools",
	"Least-recently-used cache decorator.")

// cmpKeyFactoryType is the type of the callable cmp_to_key returns.
var cmpKeyFactoryType = pytypes.NewTypeInModule("KeyWrapper", "functools",
	"Key wrapper factory returned by cmp_to_key.")

// functoolsModule is the _functools ModuleImpl registered at package init.
var functoolsModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_functools"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "partial", Value: partialType},
		pytypes.DictItem{Key: "_PlaceholderType", Value: placeholderType},
		pytypes.DictItem{Key: "_lru_cache_wrapper", Value: lruWrapperType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("reduce", reduceMethod, 0,
			"reduce(function, iterable[, initial]) -> value"),
		pytypes.MustNewMethod("cmp_to_key", cmpToKeyMethod, 0,
			"Convert a cmp= function into a key= function"),
	},
}

// init sets up the placeholder singleton and types and registers _functools.
func init() {
	for _, t := range []*pytypes.Type{placeholderType, partialType, lruWrapperType, cmpKeyFactoryType} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	Placeholder = &placeholder{}
	placeholderType.New = notInstantiable("functools._PlaceholderType")
	functoolsModule.Globals.Set("Placeholder", Placeholder)
	setupPartial()
	setupLRU()
	setupCmpToKey()
	pytypes.RegisterModule(functoolsModule)
}

// notInstantiable builds a constructor that rejects direct instantiation.
func notInstantiable(name string) pytypes.NewFunc {
	return func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", name)
	}
}

// placeholder is the functools.Placeholder singleton object.
type placeholder struct{}

// Type returns functools._PlaceholderType.
func (p *placeholder) Type() *pytypes.Type { return placeholderType }

// M__repr__ returns "Placeholder".
func (p *placeholder) M__repr__() (pytypes.Object, error) {
	return pytypes.String("Placeholder"), nil
}

// M__reduce__ returns "Placeholder" for pickle support.
func (p *placeholder) M__reduce__() (pytypes.Object, error) {
	return pytypes.String("Placeholder"), nil
}

// Interface checks for placeholder.
var (
	_ pytypes.I__repr__ = (*placeholder)(nil)
)
