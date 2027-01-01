// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Default identity comparison for objects that define no __eq__ or __ne__.

package pytypes

import "reflect"

// objectIdentical reports whether a and b are the same object, using Go
// interface equality when the dynamic type is comparable. Python's default
// rich comparison falls back to object identity, so two functions or two
// module objects compare unequal unless they are the same object.
func objectIdentical(a, b Object) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}
	if !reflect.TypeOf(a).Comparable() {
		return false
	}
	return a == b
}
