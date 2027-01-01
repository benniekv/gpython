// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Metaclass hooks for isinstance() and issubclass().
//
// CPython's PyObject_IsInstance and PyObject_IsSubclass call the metaclass's
// __instancecheck__ / __subclasscheck__ before the ordinary subtype test.
// Phase 56's abc.ABCMeta defines both, so abc virtual registrations and
// __subclasshook__ are reached through the normal builtins.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// callClassHook looks up name in class's metaclass MRO, binds it to class and
// calls it with arg. found is false when the metaclass has no such hook.
func callClassHook(class *pytypes.Type, name string, arg pytypes.Object) (result bool, found bool, err error) {
	meta := class.ObjectType
	if meta == nil {
		return false, false, nil
	}
	hook := meta.Lookup(name)
	if hook == nil {
		return false, false, nil
	}
	fn := hook
	if getter, ok := hook.(pytypes.I__get__); ok {
		bound, gerr := getter.M__get__(class, meta)
		if gerr != nil {
			return false, true, gerr
		}
		fn = bound
	}
	out, err := pytypes.Call(fn, pytypes.Tuple{arg}, pytypes.NewStringDict())
	if err != nil {
		return false, true, err
	}
	truth, err := pytypes.ObjectIsTrue(out)
	if err != nil {
		return false, true, err
	}
	return truth, true, nil
}
