// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven tests for the Go side of the _bisect accelerator.

package bisect

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// bisectList builds a Python list from ints.
func bisectList(vals ...int) *pytypes.List {
	items := make([]pytypes.Object, len(vals))
	for i, v := range vals {
		items[i] = pytypes.Int(v)
	}
	return pytypes.NewListFromItems(items)
}

// TestBisectGo exercises bisectLeft, bisectRight and insort directly.
func TestBisectGo(t *testing.T) {
	cases := []struct {
		name  string
		vals  []int
		x     int
		left  int
		right int
	}{
		{"empty", nil, 5, 0, 0},
		{"middle", []int{1, 2, 2, 4}, 2, 1, 3},
		{"missing", []int{1, 2, 4}, 3, 2, 2},
		{"low", []int{1, 2, 4}, 0, 0, 0},
		{"high", []int{1, 2, 4}, 9, 3, 3},
		{"duplicates", []int{2, 2, 2}, 2, 0, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := bisectLeft("bisect_left", pytypes.Tuple{bisectList(tc.vals...), pytypes.Int(tc.x)}, pytypes.StringDict{})
			if err != nil || res != pytypes.Object(pytypes.Int(tc.left)) {
				t.Errorf("bisect_left = %v, %v, want %d", res, err, tc.left)
			}
			res, err = bisectRight("bisect_right", pytypes.Tuple{bisectList(tc.vals...), pytypes.Int(tc.x)}, pytypes.StringDict{})
			if err != nil || res != pytypes.Object(pytypes.Int(tc.right)) {
				t.Errorf("bisect_right = %v, %v, want %d", res, err, tc.right)
			}
		})
	}
}

// TestBisectMethodErrors checks the keyword arguments and the lo error.
func TestBisectMethodErrors(t *testing.T) {
	l := bisectList(1, 2)
	_, err := bisectLeftMethod(nil, pytypes.Tuple{l, pytypes.Int(1), pytypes.Int(-1)}, pytypes.StringDict{})
	if err == nil || !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("negative lo error = %v, want ValueError", err)
	}
	res, err := bisectLeftMethod(nil, pytypes.Tuple{l, pytypes.Int(2)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "key", Value: pytypes.None}))
	if err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("bisectLeft with key=None = %v, %v", res, err)
	}
}

// TestInsortGo inserts into a list through the module methods.
func TestInsortGo(t *testing.T) {
	l := bisectList(1, 3)
	if _, err := insortLeftMethod(nil, pytypes.Tuple{l, pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Fatalf("insort_left failed: %v", err)
	}
	if _, err := insortRightMethod(nil, pytypes.Tuple{l, pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Fatalf("insort_right failed: %v", err)
	}
	want := []int{1, 2, 2, 3}
	if l.Len() != len(want) {
		t.Fatalf("len = %d, want %d", l.Len(), len(want))
	}
	for i, w := range want {
		if l.Items[i] != pytypes.Object(pytypes.Int(w)) {
			t.Errorf("l[%d] = %v, want %d", i, l.Items[i], w)
		}
	}
	if bisectModule.Info.Name != "_bisect" {
		t.Errorf("module name = %q", bisectModule.Info.Name)
	}
}
