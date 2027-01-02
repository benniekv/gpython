// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for non-string defaultdict keys used by Lib/statistics.py.

package collections

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestDefaultDictNonStringKeys checks integer keys and the factory.
func TestDefaultDictNonStringKeys(t *testing.T) {
	obj, err := defaultdictNew(defaultdictType, pytypes.Tuple{pytypes.IntType}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("defaultdictNew: %v", err)
	}
	d := obj.(*DefaultDict)
	v, err := d.M__getitem__(pytypes.Int(1))
	if err != nil || v != pytypes.Object(pytypes.Int(0)) {
		t.Fatalf("d[1] = %v, %v", v, err)
	}
	if _, err := d.M__setitem__(pytypes.Int(1), pytypes.Int(5)); err != nil {
		t.Fatalf("d[1] = 5: %v", err)
	}
	if v, err := d.M__getitem__(pytypes.Int(1)); err != nil || v != pytypes.Object(pytypes.Int(5)) {
		t.Errorf("d[1] = %v, %v", v, err)
	}
	if res, err := d.M__contains__(pytypes.Int(1)); err != nil || res != pytypes.True {
		t.Errorf("1 in d = %v, %v", res, err)
	}
	if res, err := d.M__contains__(pytypes.Int(2)); err != nil || res != pytypes.False {
		t.Errorf("2 in d = %v, %v", res, err)
	}
	got, err := ddItemsMethod(d, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	it, err := pytypes.Iter(got)
	if err != nil {
		t.Fatalf("Iter: %v", err)
	}
	item, err := pytypes.Next(it)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	pair := item.(pytypes.Tuple)
	if pair[0] != pytypes.Object(pytypes.Int(1)) || pair[1] != pytypes.Object(pytypes.Int(5)) {
		t.Errorf("item = %v", pair)
	}
	rep, err := d.M__repr__()
	if err != nil || rep != pytypes.Object(pytypes.String("defaultdict(<class 'int'>, {1: 5})")) {
		t.Errorf("repr = %v, %v", rep, err)
	}
	if _, err := d.M__delitem__(pytypes.Int(1)); err != nil {
		t.Errorf("del d[1]: %v", err)
	}
	if res, err := d.M__contains__(pytypes.Int(1)); err != nil || res != pytypes.False {
		t.Errorf("1 in d after del = %v, %v", res, err)
	}
}
