// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 61 enumerate start keyword prerequisite.

package builtin

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestEnumerateStartKeyword checks enumerate(iterable, *, start) arguments.
func TestEnumerateStartKeyword(t *testing.T) {
	obj, err := EnumerateNew(EnumerateType, pytypes.Tuple{pytypes.String("ab")},
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "start", Value: pytypes.Int(3)}))
	if err != nil {
		t.Fatalf("EnumerateNew: %v", err)
	}
	iter, err := obj.(*Enumerate).M__iter__()
	if err != nil {
		t.Fatalf("M__iter__: %v", err)
	}
	item, err := pytypes.Next(iter)
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	pair := item.(pytypes.Tuple)
	if pair[0] != pytypes.Object(pytypes.Int(3)) || pair[1] != pytypes.Object(pytypes.String("a")) {
		t.Errorf("first item = %v", pair)
	}
	if _, err := EnumerateNew(EnumerateType, pytypes.Tuple{pytypes.String("ab")},
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "iterable", Value: pytypes.String("ab")})); err == nil {
		t.Error("iterable keyword did not fail")
	}
	if _, err := EnumerateNew(EnumerateType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("missing iterable did not fail")
	}
}
