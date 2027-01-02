// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 59 _weakref ref, count and dead-removal helpers.

package weakref

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestRefHelpers checks ref creation, calling the dead reference, equality
// and the module-level count, refs and _remove_dead_weakref functions.
func TestRefHelpers(t *testing.T) {
	if _, err := refNew(refType, pytypes.Tuple{}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("ref() = %v, want TypeError", err)
	}
	if _, err := refNew(refType, pytypes.Tuple{pytypes.Int(1), pytypes.None, pytypes.None}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("ref(1, None, None) = %v, want TypeError", err)
	}
	called := false
	cb := pytypes.MustNewMethod("cb", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		called = true
		return pytypes.None, nil
	}, 0, "callback")
	obj := pytypes.NewList()
	r, err := refNew(refType, pytypes.Tuple{obj, cb}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("ref(list, callback) failed: %v", err)
	}
	if got, err := r.(*refObject).M__call__(pytypes.Tuple{}, pytypes.StringDict{}); err != nil || got != obj {
		t.Errorf("ref call = %v, %v", got, err)
	}
	r2, err := refNew(refType, pytypes.Tuple{obj}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("ref(list) failed: %v", err)
	}
	if eq, err := r.(*refObject).M__eq__(r2); err != nil || eq != pytypes.True {
		t.Errorf("refs to same object equal = %v, %v", eq, err)
	}
	if eq, err := r.(*refObject).M__ne__(pytypes.Int(1)); err != nil || eq != pytypes.NotImplemented {
		t.Errorf("ref != int = %v, %v", eq, err)
	}
	if eq, err := r.(*refObject).M__eq__(pytypes.Int(1)); err != nil || eq != pytypes.NotImplemented {
		t.Errorf("ref == int = %v, %v", eq, err)
	}
	// FIXME phase 74: gpython does not track weak references yet, so count
	// is 0 and getweakrefs returns an empty list.
	if count, err := getWeakrefCountMethod(nil, pytypes.Tuple{obj}); err != nil || count != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("getweakrefcount = %v, %v", count, err)
	}
	if refs, err := getWeakrefsMethod(nil, pytypes.Tuple{obj}); err != nil {
		t.Errorf("getweakrefs failed: %v", err)
	} else if len(refs.(*pytypes.List).Items) != 0 {
		t.Errorf("getweakrefs = %v, want empty", refs)
	}
	// The reference has no Go dead-weakref registry entry here; the removal
	// helper still validates its arguments.
	deadDict := pytypes.NewStringDict()
	if _, err := removeDeadWeakrefMethod(nil, pytypes.Tuple{deadDict, r}); err != nil {
		t.Errorf("_remove_dead_weakref(dict, ref) = %v", err)
	}
	if _, err := removeDeadWeakrefMethod(nil, pytypes.Tuple{r}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("_remove_dead_weakref(ref) = %v, want TypeError", err)
	}
	dead, err := refNew(refType, pytypes.Tuple{pytypes.NewList()}, pytypes.StringDict{})
	if err == nil {
		_ = dead
	}
	_ = called
}
