// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package collections implements CPython's _collections accelerator
// (Modules/_collectionsmodule.c) and registers the Python module
// _collections.
//
// The carried Lib/collections/__init__.py imports deque, _deque_iterator,
// defaultdict, OrderedDict, _tuplegetter and _count_elements from
// _collections and defines the remaining classes (Counter, ChainMap, UserDict,
// UserList, UserString, namedtuple) in Python on top of it. The Python module
// collections is the carried source and is never reimplemented in Go.
//
// Deviation from CPython 3.15: gpython's dict is string-keyed (Gap 2), so
// defaultdict, OrderedDict and _count_elements accept string keys only.
package collections

import "github.com/go-python/gpython/internal/pytypes"

// The _collections module types. CPython reports their __module__ as
// "collections" (transplanted from the C module), so NewTypeInModule sets it.
var (
	dequeType                = pytypes.NewTypeInModule("deque", "collections", dequeDoc)
	dequeIteratorType        = pytypes.NewTypeInModule("_deque_iterator", "collections", "deque iterator")
	dequeReverseIteratorType = pytypes.NewTypeInModule("_deque_reverse_iterator", "collections", "deque reverse iterator")
	defaultdictType          = pytypes.NewTypeInModule("defaultdict", "collections", defaultdictDoc)
	orderedDictType          = pytypes.NewTypeInModule("OrderedDict", "collections", orderedDictDoc)
	tuplegetterType          = pytypes.NewTypeInModule("_tuplegetter", "collections", "_tuplegetter(index, doc)")
)

// collectionsModule is the _collections ModuleImpl registered at package init.
var collectionsModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_collections"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "deque", Value: dequeType},
		pytypes.DictItem{Key: "_deque_iterator", Value: dequeIteratorType},
		pytypes.DictItem{Key: "_deque_reverse_iterator", Value: dequeReverseIteratorType},
		pytypes.DictItem{Key: "defaultdict", Value: defaultdictType},
		pytypes.DictItem{Key: "OrderedDict", Value: orderedDictType},
		pytypes.DictItem{Key: "_tuplegetter", Value: tuplegetterType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("_count_elements", countElementsMethod, 0,
			"Tally elements from the iterable."),
	},
}

// mustReady readies a type created after pytypes' own TypeMakeReady pass.
func mustReady(t *pytypes.Type) {
	if err := t.Ready(); err != nil {
		panic(err)
	}
}

// init sets up the types and registers the _collections module.
func init() {
	setupDeque()
	setupDefaultDict()
	setupOrderedDict()
	setupTupleGetter()
	for _, t := range []*pytypes.Type{
		dequeType, dequeIteratorType, dequeReverseIteratorType,
		defaultdictType, orderedDictType, tuplegetterType,
	} {
		mustReady(t)
	}
	pytypes.InstallReprMethod(dequeType)
	pytypes.InstallReprMethod(defaultdictType)
	pytypes.InstallReprMethod(orderedDictType)
	pytypes.RegisterModule(collectionsModule)
}
