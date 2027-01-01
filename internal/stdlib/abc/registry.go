// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _abc class registry and abstract-method bookkeeping.

package abc

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// abcData is the value stored in a class's _abc_impl attribute. CPython's C
// type is _abc_data; gpython exposes the same placeholder object.
type abcData struct {
	impl *classEntry
}

// Type returns the _abc_data placeholder type.
func (d *abcData) Type() *pytypes.Type { return abcDataType }

// abcDataType is the type object of the _abc_impl placeholder.
var abcDataType = pytypes.NewType("_abc_data", "Internal state of an abc.ABCMeta class.")

// classEntry is the per-class registry and cache state.
type classEntry struct {
	name     string
	registry []*pytypes.Type
	positive map[*pytypes.Type]bool
	negative map[*pytypes.Type]bool
}

// registry holds every class initialised by _abc_init.
var (
	entries    = map[*pytypes.Type]*classEntry{}
	cacheToken = int64(0)
	initCalled = false
)

// entryFor returns the state for cls, creating it when missing.
func entryFor(cls *pytypes.Type) *classEntry {
	if e, ok := entries[cls]; ok {
		return e
	}
	e := &classEntry{name: cls.Name, positive: map[*pytypes.Type]bool{}, negative: map[*pytypes.Type]bool{}}
	entries[cls] = e
	return e
}

// abstractNames computes the names in cls.__abstractmethods__ the way
// _abc_init does: inherited abstract names minus names overridden concretely
// in cls, plus cls attributes marked __isabstractmethod__.
func abstractNames(cls *pytypes.Type) []string {
	set := map[string]bool{}
	for _, baseObj := range cls.Mro {
		base, ok := baseObj.(*pytypes.Type)
		if !ok || base == cls {
			continue
		}
		if obj, ok := base.Dict.Get("__abstractmethods__"); ok {
			for _, name := range abstractItems(obj) {
				set[name] = true
			}
		}
	}
	for _, item := range cls.Dict.ObjectItems() {
		key, ok := item.Key.(pytypes.String)
		if !ok {
			continue
		}
		name := string(key)
		if isAbstractValue(item.Value) {
			set[name] = true
		} else {
			delete(set, name)
		}
	}
	// An inherited abstract name may have been implemented by an
	// intermediate base (redirect_stdout inherits __exit__ from
	// _RedirectStream, which overrides the abstract one). Resolve each
	// remaining name through cls's own MRO and drop it when the resolved
	// attribute is concrete.
	for name := range set {
		if resolved := cls.Lookup(name); resolved != nil && !isAbstractValue(resolved) {
			delete(set, name)
		}
	}
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	return names
}

// abstractItems returns the string names stored in an abstractmethods set.
func abstractItems(obj pytypes.Object) []string {
	var items []pytypes.Object
	switch s := obj.(type) {
	case *pytypes.FrozenSet:
		iter, err := s.M__iter__()
		if err != nil {
			return nil
		}
		for {
			item, err := pytypes.Next(iter)
			if err != nil {
				break
			}
			items = append(items, item)
		}
	case *pytypes.Set:
		iter, err := s.M__iter__()
		if err != nil {
			return nil
		}
		for {
			item, err := pytypes.Next(iter)
			if err != nil {
				break
			}
			items = append(items, item)
		}
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		if name, ok := item.(pytypes.String); ok {
			names = append(names, string(name))
		}
	}
	return names
}

// isAbstractValue reports whether value's __isabstractmethod__ attribute is
// true.
func isAbstractValue(value pytypes.Object) bool {
	if value == nil {
		return false
	}
	attr, err := pytypes.GetAttrString(value, "__isabstractmethod__")
	if err != nil {
		return false
	}
	truth, err := pytypes.ObjectIsTrue(attr)
	if err != nil {
		return false
	}
	return truth
}

// initClass implements _abc_init(cls): compute abstract methods, store the
// frozenset on cls and install the _abc_impl state object.
func initClass(cls *pytypes.Type) error {
	names := abstractNames(cls)
	items := make([]pytypes.Object, len(names))
	for i, name := range names {
		items[i] = pytypes.String(name)
	}
	if _, err := pytypes.SetAttrString(cls, "__abstractmethods__", pytypes.NewFrozenSetFromItems(items)); err != nil {
		return err
	}
	entry := entryFor(cls)
	if _, err := pytypes.SetAttrString(cls, "_abc_impl", &abcData{impl: entry}); err != nil {
		return err
	}
	initCalled = true
	return nil
}

// registerClass implements _abc_register(cls, subclass).
func registerClass(cls *pytypes.Type, subclass pytypes.Object) (pytypes.Object, error) {
	sub, ok := subclass.(*pytypes.Type)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Can only register classes")
	}
	if sub.IsSubtype(cls) {
		return sub, nil
	}
	entry := entryFor(cls)
	for _, existing := range entry.registry {
		if existing == sub {
			return sub, nil
		}
	}
	entry.registry = append(entry.registry, sub)
	entry.positive = map[*pytypes.Type]bool{}
	entry.negative = map[*pytypes.Type]bool{}
	pytypes.RegisterVirtualSubclass(cls, sub)
	cacheToken++
	return sub, nil
}

// instanceCheck implements _abc_instancecheck(cls, instance).
func instanceCheck(cls *pytypes.Type, instance pytypes.Object) (bool, error) {
	if instance == nil {
		return false, nil
	}
	if instance.Type().IsSubtype(cls) {
		return true, nil
	}
	entry := entryFor(cls)
	for _, sub := range entry.registry {
		if instance.Type().IsSubtype(sub) {
			return true, nil
		}
	}
	// Consult cls.__subclasshook__ for the instance's class.
	return subclassCheck(cls, instance.Type())
}

// subclassCheck implements _abc_subclasscheck(cls, subclass).
func subclassCheck(cls *pytypes.Type, subclass pytypes.Object) (bool, error) {
	sub, ok := subclass.(*pytypes.Type)
	if !ok {
		return false, nil
	}
	if sub.IsSubtype(cls) {
		return true, nil
	}
	entry := entryFor(cls)
	for _, registered := range entry.registry {
		if sub.IsSubtype(registered) {
			return true, nil
		}
	}
	// Call cls.__subclasshook__(subclass) if the class defines one.
	if hook := cls.Lookup("__subclasshook__"); hook != nil {
		var result pytypes.Object
		var err error
		if getter, ok := hook.(pytypes.I__get__); ok {
			bound, gerr := getter.M__get__(cls, cls)
			if gerr == nil {
				result, err = pytypes.Call(bound, pytypes.Tuple{sub}, pytypes.NewStringDict())
			} else {
				err = gerr
			}
		} else {
			result, err = pytypes.Call(hook, pytypes.Tuple{cls, sub}, pytypes.NewStringDict())
		}
		if err != nil {
			return false, err
		}
		if result != nil && result != pytypes.NotImplemented {
			truth, terr := pytypes.ObjectIsTrue(result)
			if terr != nil {
				return false, terr
			}
			return truth, nil
		}
	}
	return false, nil
}

// resetRegistry implements _abc_reset_registry(cls).
func resetRegistry(cls *pytypes.Type) {
	entry := entryFor(cls)
	for _, sub := range entry.registry {
		pytypes.UnregisterVirtualSubclass(cls, sub)
	}
	entry.registry = nil
	entry.positive = map[*pytypes.Type]bool{}
	entry.negative = map[*pytypes.Type]bool{}
}

// resetCaches implements _abc_reset_caches(cls).
func resetCaches(cls *pytypes.Type) {
	entry := entryFor(cls)
	entry.positive = map[*pytypes.Type]bool{}
	entry.negative = map[*pytypes.Type]bool{}
}

// dump implements _abc._get_dump(cls): a 4-tuple of the registry set, the
// positive cache set, the negative cache set and the cache token.
func dump(cls *pytypes.Type) pytypes.Object {
	entry := entryFor(cls)
	regItems := make([]pytypes.Object, len(entry.registry))
	for i, sub := range entry.registry {
		regItems[i] = sub
	}
	posItems := make([]pytypes.Object, 0, len(entry.positive))
	for sub := range entry.positive {
		posItems = append(posItems, sub)
	}
	negItems := make([]pytypes.Object, 0, len(entry.negative))
	for sub := range entry.negative {
		negItems = append(negItems, sub)
	}
	return pytypes.Tuple{
		pytypes.NewSetFromItems(regItems),
		pytypes.NewSetFromItems(posItems),
		pytypes.NewSetFromItems(negItems),
		pytypes.Int(cacheToken),
	}
}
