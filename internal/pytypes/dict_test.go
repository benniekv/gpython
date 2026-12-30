// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import "testing"

// TestStringDictInsertionOrder checks that Set records insertion order, that
// updating an existing key keeps its position, and that delete followed by
// re-insert moves the key to the end.
func TestStringDictInsertionOrder(t *testing.T) {
	d := NewStringDict()
	d.Set("a", Int(1))
	d.Set("b", Int(2))
	d.Set("c", Int(3))
	d.Set("b", Int(20))

	assertKeys(t, d, "a", "b", "c")
	items := d.Items()
	if len(items) != 3 {
		t.Fatalf("Items() returned %d items, want 3", len(items))
	}
	for i, item := range items {
		if item.Key != d.Keys()[i] {
			t.Errorf("Items()[%d].Key = %q, Keys()[%d] = %q", i, item.Key, i, d.Keys()[i])
		}
	}
	if v, ok := d.Get("b"); !ok || v != Int(20) {
		t.Errorf("Get(\"b\") = %v, %v; want 20, true", v, ok)
	}

	if !d.Delete("b") {
		t.Fatal("Delete(\"b\") = false, want true")
	}
	if d.Delete("b") {
		t.Fatal("Delete(\"b\") on an absent key = true, want false")
	}
	assertKeys(t, d, "a", "c")

	d.Set("b", Int(200))
	assertKeys(t, d, "a", "c", "b")

	repr, err := d.M__repr__()
	if err != nil {
		t.Fatalf("M__repr__ failed: %v", err)
	}
	if got, want := repr, String("{'a': 1, 'c': 3, 'b': 200}"); got != want {
		t.Errorf("M__repr__ = %v, want %v", got, want)
	}
}

// TestStringDictCopyIndependence checks that Copy preserves key order and that
// mutating a copy does not affect the original.
func TestStringDictCopyIndependence(t *testing.T) {
	orig := NewStringDictFromItems(
		DictItem{Key: "first", Value: Int(1)},
		DictItem{Key: "second", Value: Int(2)},
		DictItem{Key: "third", Value: Int(3)},
	)
	copied := orig.Copy()
	assertKeys(t, copied, "first", "second", "third")

	copied.Set("fourth", Int(4))
	copied.Delete("second")
	assertKeys(t, orig, "first", "second", "third")
	assertKeys(t, copied, "first", "third", "fourth")

	orig.Set("second", Int(22))
	if v, ok := copied.Get("second"); ok {
		t.Errorf("mutating orig changed copy: Get(\"second\") = %v, %v", v, ok)
	}
}

// TestStringDictZeroValue checks that the zero StringDict is readable, reports
// itself as empty, and becomes usable after Set.
func TestStringDictZeroValue(t *testing.T) {
	var d StringDict
	if d.Len() != 0 {
		t.Errorf("zero StringDict Len() = %d, want 0", d.Len())
	}
	if _, ok := d.Get("missing"); ok {
		t.Error("zero StringDict Get(\"missing\") = true, want false")
	}
	if len(d.Keys()) != 0 || len(d.Items()) != 0 {
		t.Error("zero StringDict Keys()/Items() should be empty")
	}
	if d.Delete("missing") {
		t.Error("zero StringDict Delete(\"missing\") = true, want false")
	}
	if !d.IsZero() {
		t.Error("zero StringDict IsZero() = false, want true")
	}
	repr, err := d.M__repr__()
	if err != nil {
		t.Fatalf("zero StringDict M__repr__ failed: %v", err)
	}
	if repr != String("{}") {
		t.Errorf("zero StringDict M__repr__ = %v, want {}", repr)
	}

	d.Set("only", Int(1))
	if d.IsZero() {
		t.Error("StringDict IsZero() = true after Set")
	}
	assertKeys(t, d, "only")
	if d.Len() != 1 {
		t.Errorf("Len() after Set = %d, want 1", d.Len())
	}
}

// TestStringDictEquality checks that equality ignores key order and that
// __len__ and __iter__ see the same keys.
func TestStringDictEquality(t *testing.T) {
	a := NewStringDictFromItems(
		DictItem{Key: "a", Value: Int(1)},
		DictItem{Key: "b", Value: Int(2)},
	)
	b := NewStringDictFromItems(
		DictItem{Key: "b", Value: Int(2)},
		DictItem{Key: "a", Value: Int(1)},
	)
	eq, err := a.M__eq__(b)
	if err != nil {
		t.Fatalf("M__eq__ failed: %v", err)
	}
	if eq != True {
		t.Errorf("M__eq__ for equal dicts in different orders = %v, want True", eq)
	}

	length, err := a.M__len__()
	if err != nil {
		t.Fatalf("M__len__ failed: %v", err)
	}
	if length != Int(2) {
		t.Errorf("M__len__ = %v, want 2", length)
	}
	iter, err := a.M__iter__()
	if err != nil {
		t.Fatalf("M__iter__ failed: %v", err)
	}
	it := iter.(*Iterator)
	want := []Object{String("a"), String("b")}
	for i, w := range want {
		got, err := it.M__next__()
		if err != nil {
			t.Fatalf("iterator M__next__ at %d failed: %v", i, err)
		}
		if got != w {
			t.Errorf("iterator item %d = %v, want %v", i, got, w)
		}
	}
}

// TestStringDictConstructors checks the ordered-item and Go-map constructors
// and DictNew's ordering of a mapping and of keyword arguments.
func TestStringDictConstructors(t *testing.T) {
	fromItems := NewStringDictFromItems(
		DictItem{Key: "z", Value: Int(1)},
		DictItem{Key: "a", Value: Int(2)},
	)
	assertKeys(t, fromItems, "z", "a")

	fromMap := NewStringDictFromMap(map[string]Object{"z": Int(1), "a": Int(2), "m": Int(3)})
	assertKeys(t, fromMap, "a", "m", "z")

	kwargs := NewStringDictFromItems(
		DictItem{Key: "second", Value: Int(2)},
		DictItem{Key: "first", Value: Int(1)},
	)
	obj, err := DictNew(nil, Tuple{fromItems}, kwargs)
	if err != nil {
		t.Fatalf("DictNew failed: %v", err)
	}
	got := obj.(StringDict)
	assertKeys(t, got, "z", "a", "second", "first")
}

// assertKeys checks that d has exactly want as its keys in that order.
func assertKeys(t *testing.T, d StringDict, want ...string) {
	t.Helper()
	got := d.Keys()
	if len(got) != len(want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys() = %v, want %v", got, want)
		}
	}
	items := d.Items()
	if len(items) != len(want) {
		t.Fatalf("Items() = %v, want keys %v", items, want)
	}
	for i := range want {
		if items[i].Key != want[i] {
			t.Fatalf("Items() key order = %v, want %v", items, want)
		}
	}
}
