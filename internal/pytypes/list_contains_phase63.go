// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

// init registers list.__contains__, kept in this sibling file so the oversized
// list.go does not grow (phase 63 pre-commit rule).
func init() {
	// SMOKE-FIX: phase 63's carried Lib/filecmp.py passes list.__contains__
	// to filterfalse; list exposed no __contains__ method attribute (only
	// the `in` operator). Register it like CPython's list method descriptor.
	ListType.Dict.Set("__contains__", MustNewMethod("__contains__", listContains, 0,
		"Return key in self."))
}

// listContains implements list.__contains__(value), accepting both the bound
// call [1].__contains__(1) and the unbound call list.__contains__([1], 1).
func listContains(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("__contains__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError,
			"list.__contains__() takes exactly one argument (%d given)", len(rest))
	}
	for _, item := range l.Items {
		eq, err := Eq(item, rest[0])
		if err != nil {
			return nil, err
		}
		if eq == True {
			return True, nil
		}
	}
	return False, nil
}
