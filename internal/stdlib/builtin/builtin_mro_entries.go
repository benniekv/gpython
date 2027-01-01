// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 560 __mro_entries__ resolution for class bases.

package builtin

import "github.com/go-python/gpython/internal/pytypes"

// builtinResolveMroEntries implements the PEP 560 __mro_entries__ protocol
// for class bases that are not types. CPython passes the tuple of original
// bases to each non-type base's __mro_entries__ and replaces it with the
// returned tuple; gpython's GenericAlias returns its origin, so a generic
// base such as Base[T] resolves to Base.
func builtinResolveMroEntries(bases pytypes.Tuple) (pytypes.Tuple, error) {
	needs := false
	for _, base := range bases {
		// SMOKE-FIX: gpython represents a Python class instance as a *Type
		// whose ObjectType is the class (IsClass false), so the old
		// `base.(*pytypes.Type)` test treated an instance with
		// __mro_entries__ (typing's GenericAlias base in
		// `class IO(Generic[AnyStr])`) as a real base and made it the
		// metaclass, failing with "__init__() takes 3 positional arguments
		// but 4 were given". A real base is a class object (IsClass true).
		if t, ok := base.(*pytypes.Type); ok && t.IsClass() {
			continue
		}
		needs = true
		break
	}
	if !needs {
		return bases, nil
	}
	resolved := make(pytypes.Tuple, 0, len(bases))
	for _, base := range bases {
		if t, ok := base.(*pytypes.Type); ok && t.IsClass() {
			resolved = append(resolved, base)
			continue
		}
		attr, err := pytypes.GetAttrString(base, "__mro_entries__")
		if err != nil {
			if pytypes.IsException(pytypes.AttributeError, err) {
				// Leave the base in place so the existing best_base check
				// reports "bases must be types".
				resolved = append(resolved, base)
				continue
			}
			return nil, err
		}
		entriesObj, err := pytypes.Call(attr, pytypes.Tuple{bases}, pytypes.NewStringDict())
		if err != nil {
			return nil, err
		}
		entries, ok := entriesObj.(pytypes.Tuple)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__mro_entries__ must return a tuple")
		}
		resolved = append(resolved, entries...)
	}
	return resolved, nil
}
