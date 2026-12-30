// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The id() builtin (Gap 4 prerequisite pulled forward for phase 54).
//
// CPython's id returns the address of the object, unique for the object's
// lifetime. gpython uses the Go pointer for pointer-backed objects and a
// stable per-value registry entry for the immediate value types (str, bytes,
// int, bool, None), so id(x) == id(x) holds while x is alive.

package builtin

import (
	"reflect"
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

const idDoc = `id(object) -> integer

Return the identity of an object.  This is guaranteed to be unique among
simultaneously existing objects.  (Hint: it's the object's memory address.)`

// idState holds the identity table for non-pointer Python values.
var idState struct {
	mu   sync.Mutex
	next int64
	ids  map[interface{}]int64
}

// builtin_id implements id(object).
func builtin_id(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var obj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "id", 1, 1, &obj); err != nil {
		return nil, err
	}
	v := reflect.ValueOf(obj)
	switch v.Kind() {
	case reflect.Ptr, reflect.UnsafePointer, reflect.Map, reflect.Chan, reflect.Func:
		if v.IsNil() {
			return pytypes.Int(0), nil
		}
		return pytypes.Int(v.Pointer()), nil
	case reflect.Slice:
		if v.IsNil() {
			return pytypes.Int(0), nil
		}
		return pytypes.Int(v.Pointer()), nil
	}
	// Non-pointer values: key on a comparable representation so equal values
	// share a stable id.
	var key interface{}
	switch o := obj.(type) {
	case pytypes.String:
		key = "s:" + string(o)
	case pytypes.Bytes:
		key = "b:" + string(o)
	case pytypes.Int:
		key = o
	case pytypes.Bool:
		key = o
	case nil:
		key = "<nil>"
	default:
		// Fall back to a fresh id for an uncomparable value.
		idState.mu.Lock()
		idState.next++
		id := idState.next
		idState.mu.Unlock()
		return pytypes.Int(id), nil
	}
	idState.mu.Lock()
	if idState.ids == nil {
		idState.ids = make(map[interface{}]int64)
	}
	id, ok := idState.ids[key]
	if !ok {
		idState.next++
		id = idState.next
		idState.ids[key] = id
	}
	idState.mu.Unlock()
	return pytypes.Int(id), nil
}
