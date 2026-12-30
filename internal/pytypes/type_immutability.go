// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Immutability of builtin type objects.

package pytypes

// immutableTypeAttrError returns CPython 3.15's TypeError for assigning or
// deleting an attribute on an immutable builtin type object, or nil when self
// is not such a type object. Heap classes (TPFLAGS_HEAPTYPE) stay mutable and
// Python instances are not class objects at all, so both pass through.
func immutableTypeAttrError(self Object, name string) error {
	t, ok := self.(*Type)
	if !ok || t.ObjectType != TypeType || t.Flags&TPFLAGS_HEAPTYPE != 0 {
		return nil
	}
	return ExceptionNewf(TypeError, "cannot set '%s' attribute of immutable type '%s'", name, t.Name)
}
