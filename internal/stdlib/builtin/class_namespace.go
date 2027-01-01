// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Helpers for __build_class__ when a metaclass __prepare__ returns a mapping
// object instead of a plain dict (PEP 3115).

package builtin

import "github.com/go-python/gpython/internal/pytypes"

// buildClassNamespace is the namespace a class body runs in: the return value
// of the metaclass __prepare__ (or a plain StringDict when it has none).
type buildClassNamespace struct {
	obj pytypes.Object
}

// newBuildClassNamespace wraps obj, which must be a StringDict or a mapping.
func newBuildClassNamespace(obj pytypes.Object) *buildClassNamespace {
	return &buildClassNamespace{obj: obj}
}

// asDict returns the namespace as a StringDict when it is one, else the zero
// StringDict and false.
func (n *buildClassNamespace) asDict() (pytypes.StringDict, bool) {
	d, ok := n.obj.(pytypes.StringDict)
	return d, ok
}

// get reads name from the namespace mapping.
func (n *buildClassNamespace) get(name string) (pytypes.Object, bool, error) {
	if d, ok := n.asDict(); ok {
		obj, found := d.Get(name)
		return obj, found, nil
	}
	obj, err := pytypes.GetItem(n.obj, pytypes.String(name))
	if err != nil {
		if pytypes.IsException(pytypes.KeyError, err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return obj, true, nil
}

// set stores name in the namespace mapping.
func (n *buildClassNamespace) set(name string, value pytypes.Object) error {
	if d, ok := n.asDict(); ok {
		d.Set(name, value)
		return nil
	}
	_, err := pytypes.SetItem(n.obj, pytypes.String(name), value)
	return err
}

// prepareClassNamespace looks up and calls meta.__prepare__ when it exists,
// returning a plain StringDict when the metaclass has no __prepare__.
func prepareClassNamespace(meta pytypes.Object, name pytypes.String, bases pytypes.Tuple, kwds pytypes.StringDict) (*buildClassNamespace, error) {
	prep, err := pytypes.GetAttrString(meta, "__prepare__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return newBuildClassNamespace(pytypes.NewStringDict()), nil
		}
		return nil, err
	}
	nsObj, err := pytypes.Call(prep, pytypes.Tuple{name, bases}, kwds)
	if err != nil {
		return nil, err
	}
	return newBuildClassNamespace(nsObj), nil
}
