// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Directory listings for Python objects

// Package pyintrospect implements the attribute listing behind Python's
// dir().
package pyintrospect

import (
	"github.com/go-python/gpython/internal/pytypes"
	"sort"
)

// Dir returns the list the dir() builtin produces for obj.
//
// A module's module-level __dir__ (PEP 562) is read directly from the
// module dictionary, not through attribute lookup, so a module __getattr__
// hook returning something for "__dir__" is not used. Without it, a
// module's names are the keys of its globals dictionary. For every other
// object the __dir__ special method is looked up on the object's type
// (never in the instance dictionary) and called; a Go M__dir__ method is
// used first when present. Otherwise the names are the object's instance
// dictionary plus the dictionaries of its type and every base in the MRO;
// for a class object they are the dictionaries of the class and its bases.
// The result is sorted in place with Python ordering, preserving
// duplicates from a custom __dir__, as CPython 3.15 does.
//
// Deviations from CPython 3.15 recorded for the model:
//   - gpython stores Go special methods (the reflected M__name__ methods
//     such as M__add__) as Go methods rather than Type.Dict entries, and
//     several builtin type members are not implemented yet, so
//     dir(1), dir('s') and similar list only the names actually registered
//     in gpython's type dictionaries, not CPython's full surface.
//   - A plain dict's keys are not listed as attributes, matching CPython,
//     even though gpython's GetAttrString still reads dict keys as
//     attributes (the phase 8 dict attribute-model deviation recorded in
//     internal/pytypes/internal.go).
//   - The sequence returned by a custom __dir__ is converted with
//     pytypes.SequenceList; a str result is iterated as a sequence only if the
//     model allows it, which CPython does character by character.
//   - CPython 3.15's module type also has a bound __dir__ method, so
//     getattr(module, "__dir__") succeeds there; gpython has no ModuleType
//     __dir__ method and implements the listing only through this Dir
//     helper and the dir() builtin. CPython modules also expose a live
//     __dict__ attribute; gpython's Module has no __dict__ attribute yet
//     (module object model work still owed by a later phase).
func Dir(obj pytypes.Object) (pytypes.Object, error) {
	// PEP 562: a module-level __dir__ lives in the module dictionary and
	// takes precedence over the default listing.
	if m, ok := obj.(*pytypes.Module); ok {
		if custom, ok := m.Globals.Get("__dir__"); ok {
			return callDirResult(custom)
		}
		return sortedNameList(m.Globals.Keys()), nil
	}

	// A Go object implementing the __dir__ interface is next.
	if d, ok := obj.(pytypes.I__dir__); ok {
		res, err := d.M__dir__()
		if err != nil {
			return nil, err
		}
		return sortDirResult(res)
	}

	// The __dir__ special method is looked up on the type (and its MRO),
	// not in the instance dictionary.
	t := obj.Type()
	if t != nil {
		if method := t.NativeGetAttrOrNil("__dir__"); method != nil {
			fn := method
			if desc, ok := method.(pytypes.I__get__); ok {
				var err error
				fn, err = desc.M__get__(obj, t)
				if err != nil {
					return nil, err
				}
			}
			return callDirResult(fn)
		}
	}
	return sortedNameList(defaultDirNames(obj, t)), nil
}

// callDirResult calls a __dir__ callable with no arguments and returns its
// result converted to a sorted list.
func callDirResult(fn pytypes.Object) (pytypes.Object, error) {
	res, err := pytypes.Call(fn, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	return sortDirResult(res)
}

// sortDirResult converts the sequence returned by __dir__ to a list and
// sorts it using Python ordering, preserving duplicates.
func sortDirResult(res pytypes.Object) (pytypes.Object, error) {
	list, err := pytypes.SequenceList(res)
	if err != nil {
		return nil, err
	}
	if err := pytypes.SortInPlace(list, pytypes.NewStringDict(), "dir"); err != nil {
		return nil, err
	}
	return list, nil
}

// sortedNameList returns a sorted Python list of names.
func sortedNameList(names []string) pytypes.Object {
	sort.Strings(names)
	return pytypes.NewListFromStrings(names)
}

// defaultDirNames collects the default dir() names of obj, whose type is t.
func defaultDirNames(obj pytypes.Object, t *pytypes.Type) []string {
	names := make(map[string]struct{})
	if typ, ok := obj.(*pytypes.Type); ok {
		if typ.Type() == pytypes.TypeType {
			// A class object lists its own dictionary and the bases'
			// dictionaries, as type.__dir__ does.
			addTypeMroNames(typ, names)
		} else {
			// An instance of a Python class is a *Type whose own
			// dictionary is the instance dictionary.
			addDictNames(typ.Dict, names)
			addTypeMroNames(typ.Type(), names)
		}
		return nameKeys(names)
	}

	// A plain dict's keys are not attributes in CPython, so do not read
	// the dict through IGetDict here even though gpython's GetAttrString
	// treats them as attributes.
	if _, isDict := obj.(pytypes.StringDict); !isDict {
		if _, isDictPtr := obj.(*pytypes.StringDict); !isDictPtr {
			if d, ok := obj.(pytypes.IGetDict); ok {
				addDictNames(d.GetDict(), names)
			}
		}
	}
	addTypeMroNames(t, names)
	return nameKeys(names)
}

// addDictNames adds the keys of dict to names.
func addDictNames(dict pytypes.StringDict, names map[string]struct{}) {
	for _, name := range dict.Keys() {
		names[name] = struct{}{}
	}
}

// addTypeMroNames adds the dictionary keys of t and every type in its MRO.
// A type that has not been readied yet has no MRO, so its base chain is
// walked instead.
func addTypeMroNames(t *pytypes.Type, names map[string]struct{}) {
	if t == nil {
		return
	}
	if len(t.Mro) > 0 {
		for _, baseObj := range t.Mro {
			if base, ok := baseObj.(*pytypes.Type); ok {
				addDictNames(base.Dict, names)
			}
		}
		return
	}
	seen := make(map[*pytypes.Type]bool)
	var walk func(*pytypes.Type)
	walk = func(x *pytypes.Type) {
		if x == nil || seen[x] {
			return
		}
		seen[x] = true
		addDictNames(x.Dict, names)
		for _, baseObj := range x.Bases {
			if base, ok := baseObj.(*pytypes.Type); ok {
				walk(base)
			}
		}
		walk(x.Base)
	}
	walk(t)
}

// nameKeys returns the keys of the set as a slice.
func nameKeys(names map[string]struct{}) []string {
	keys := make([]string, 0, len(names))
	for name := range names {
		keys = append(keys, name)
	}
	return keys
}
