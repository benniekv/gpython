// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven Go tests for the _heapq accelerator internals.

package heapq

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// heapListOf builds a Python list from ints.
func heapListOf(vals ...int) *pytypes.List {
	items := make([]pytypes.Object, len(vals))
	for i, v := range vals {
		items[i] = pytypes.Int(v)
	}
	return pytypes.NewListFromItems(items)
}

// heapInts extracts the list's ints.
func heapInts(l *pytypes.List) []int {
	out := make([]int, l.Len())
	for i, item := range l.Items {
		out[i] = int(item.(pytypes.Int))
	}
	return out
}

// TestHeapifyAndPop exercises heapify, heapPush, heapPop, heapReplace and
// heapPushPop for the min and max variants.
func TestHeapifyAndPop(t *testing.T) {
	h := heapListOf(5, 1, 3, 9, 7)
	if err := heapify(h, false); err != nil {
		t.Fatalf("heapify: %v", err)
	}
	if got := h.Items[0]; got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("min heap root = %v, want 1", got)
	}
	if err := heapPush(h, pytypes.Int(0), false); err != nil {
		t.Fatalf("heapPush: %v", err)
	}
	top, err := heapPop(h, false)
	if err != nil || top != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("heapPop = %v, %v, want 0", top, err)
	}
	top, err = heapReplace(h, pytypes.Int(100), false)
	if err != nil || top != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("heapReplace = %v, %v, want 1", top, err)
	}
	top, err = heapPushPop(h, pytypes.Int(50), false)
	if err != nil || top != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("heapPushPop = %v, %v, want 3", top, err)
	}
	if top, err = heapPushPop(heapListOf(), pytypes.Int(4), false); err != nil || top != pytypes.Object(pytypes.Int(4)) {
		t.Errorf("heapPushPop empty = %v, %v, want 4", top, err)
	}

	m := heapListOf(5, 1, 3, 9, 7)
	if err := heapify(m, true); err != nil {
		t.Fatalf("heapify max: %v", err)
	}
	if got := m.Items[0]; got != pytypes.Object(pytypes.Int(9)) {
		t.Errorf("max heap root = %v, want 9", got)
	}
	top, err = heapPop(m, true)
	if err != nil || top != pytypes.Object(pytypes.Int(9)) {
		t.Errorf("max heapPop = %v, %v, want 9", top, err)
	}
}

// TestHeapErrors checks the list-type and empty-heap errors and the module
// method wrappers.
func TestHeapErrors(t *testing.T) {
	_, err := heapList("heappush", pytypes.Tuple{pytypes.Tuple{}}, 0)
	if err == nil || !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("heapList error = %v, want TypeError", err)
	}
	if _, err := heapPop(heapListOf(), false); err == nil || !pytypes.IsException(pytypes.IndexError, err) {
		t.Errorf("empty pop error = %v, want IndexError", err)
	}
	if _, err := heapReplace(heapListOf(), pytypes.Int(1), false); err == nil || !pytypes.IsException(pytypes.IndexError, err) {
		t.Errorf("empty replace error = %v, want IndexError", err)
	}
	h := heapListOf(2, 1)
	if err := heapify(h, false); err != nil {
		t.Fatalf("heapify: %v", err)
	}
	if _, err := heappushMethod(nil, pytypes.Tuple{h, pytypes.Int(3)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappushMethod: %v", err)
	}
	if got := heapInts(h); len(got) != 3 || got[0] != 1 {
		t.Errorf("after heappushMethod = %v", got)
	}
	if _, err := heappopMethod(nil, pytypes.Tuple{h}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappopMethod: %v", err)
	}
	if _, err := heapifyMethod(nil, pytypes.Tuple{h}, pytypes.StringDict{}); err != nil {
		t.Errorf("heapifyMethod: %v", err)
	}
	if _, err := heapifyMaxMethod(nil, pytypes.Tuple{heapListOf(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heapifyMaxMethod: %v", err)
	}
	if _, err := heappushMaxMethod(nil, pytypes.Tuple{heapListOf(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappushMaxMethod: %v", err)
	}
	if _, err := heappopMaxMethod(nil, pytypes.Tuple{heapListOf(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappopMaxMethod: %v", err)
	}
	if _, err := heapreplaceMethod(nil, pytypes.Tuple{heapListOf(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heapreplaceMethod: %v", err)
	}
	if _, err := heappushpopMethod(nil, pytypes.Tuple{heapListOf(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappushpopMethod: %v", err)
	}
	if _, err := heapreplaceMaxMethod(nil, pytypes.Tuple{heapListOf(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heapreplaceMaxMethod: %v", err)
	}
	if _, err := heappushpopMaxMethod(nil, pytypes.Tuple{heapListOf(1), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("heappushpopMaxMethod: %v", err)
	}
}
