// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the id builtin pulled forward for phase 54.

package builtin

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestBuiltinId checks that id is registered and returns stable integer
// identities for pointer objects and immediate values.
func TestBuiltinId(t *testing.T) {
	impl := pytypes.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	if _, ok := impl.Globals.Get("id"); ok {
		// The method is registered as a method, not a global.
		t.Error("builtins.id found as a global")
	}
	idMethod := phase4Method(t, phase4BuiltinsModule(t), "id")
	if idMethod.Name != "id" {
		t.Fatalf("method name = %q", idMethod.Name)
	}

	call := func(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return idMethod.CallWithKeywords(nil, args, kwargs)
	}
	list := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1)})
	first, err := call(pytypes.Tuple{list}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("id(list): %v", err)
	}
	second, err := call(pytypes.Tuple{list}, pytypes.NewStringDict())
	if err != nil || first != second {
		t.Errorf("id(list) not stable: %v, %v, %v", first, second, err)
	}
	other := pytypes.NewList()
	third, err := call(pytypes.Tuple{other}, pytypes.NewStringDict())
	if err != nil || third == first {
		t.Errorf("distinct lists share id %v and %v (err %v)", first, third, err)
	}
	// Immediate values use the stable value registry.
	for _, v := range []pytypes.Object{pytypes.String("x"), pytypes.Bytes("x"), pytypes.Int(5), pytypes.Bool(true)} {
		a, err := call(pytypes.Tuple{v}, pytypes.NewStringDict())
		if err != nil {
			t.Fatalf("id(%v): %v", v, err)
		}
		b, err := call(pytypes.Tuple{v}, pytypes.NewStringDict())
		if err != nil || a != b {
			t.Errorf("id(%v) not stable: %v, %v, %v", v, a, b, err)
		}
		if _, ok := a.(pytypes.Int); !ok {
			t.Errorf("id(%v) returned %s, want int", v, a.Type().Name)
		}
	}
	// Errors: zero args, two args, keyword.
	if _, err := call(pytypes.Tuple{}, pytypes.NewStringDict()); err == nil {
		t.Error("id() succeeded")
	}
	if _, err := call(pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict()); err == nil {
		t.Error("id(1, 2) succeeded")
	}
	if _, err := call(pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil ||
		!strings.Contains(err.Error(), "keyword") {
		t.Errorf("id(x=1) error = %v", err)
	}
	if _, err := call(pytypes.Tuple{pytypes.None}, pytypes.NewStringDict()); err != nil {
		t.Errorf("id(None) = %v", err)
	}
}
