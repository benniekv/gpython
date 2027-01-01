// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Namespace mapping access for class frames whose __prepare__ returned a
// mapping object instead of a plain dict (PEP 3115).

package pytypes

// NamespaceGet looks name up in a frame's namespace: the Python mapping when
// Namespace is set, otherwise the StringDict Locals. It reports whether the
// name was found; a KeyError from a custom mapping counts as absent.
func (f *Frame) NamespaceGet(name string) (Object, bool, error) {
	if f.Namespace == nil {
		obj, ok := f.Locals.Get(name)
		return obj, ok, nil
	}
	if dict, ok := f.Namespace.(StringDict); ok {
		obj, found := dict.Get(name)
		return obj, found, nil
	}
	obj, err := GetItem(f.Namespace, String(name))
	if err != nil {
		if IsException(KeyError, err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return obj, true, nil
}

// NamespaceSet stores name in a frame's namespace mapping.
func (f *Frame) NamespaceSet(name string, value Object) error {
	if f.Namespace == nil {
		if f.Locals.IsZero() {
			f.Locals = NewStringDict()
		}
		f.Locals.Set(name, value)
		return nil
	}
	if dict, ok := f.Namespace.(StringDict); ok {
		dict.Set(name, value)
		return nil
	}
	_, err := SetItem(f.Namespace, String(name), value)
	return err
}

// NamespaceDelete removes name from a frame's namespace mapping. It reports
// whether the name was present.
func (f *Frame) NamespaceDelete(name string) (bool, error) {
	if f.Namespace == nil {
		if _, ok := f.Locals.Get(name); !ok {
			return false, nil
		}
		return f.Locals.Delete(name), nil
	}
	if dict, ok := f.Namespace.(StringDict); ok {
		if _, found := dict.Get(name); !found {
			return false, nil
		}
		return dict.Delete(name), nil
	}
	_, err := DelItem(f.Namespace, String(name))
	if err != nil {
		if IsException(KeyError, err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
