// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the itertools accelerator constructor errors and helpers.

package itertools

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestIteratorErrors covers the constructor validation errors of the
// itertools types.
func TestIteratorErrors(t *testing.T) {
	cases := []struct {
		name string
		fn   pytypes.NewFunc
		args pytypes.Tuple
	}{
		{"count non-number", countNew, pytypes.Tuple{pytypes.String("a")}},
		{"repeat bad arity", repeatNew, pytypes.Tuple{}},
		{"islice too few", isliceNew, pytypes.Tuple{pytypes.String("abc")}},
		{"islice negative stop", isliceNew, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(-1)}},
		{"islice zero step", isliceNew, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(0), pytypes.Int(2), pytypes.Int(0)}},
		{"batched n zero", batchedNew, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(0)}},
		{"permutations r negative", permutationsNew, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(-1)}},
		{"combinations r negative", combinationsNew, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(-1)}},
		{"product repeat negative", productNew, pytypes.Tuple{pytypes.String("ab")}},
		{"tee bad arity", nil, nil},
	}
	for _, tc := range cases {
		if tc.name == "product repeat negative" {
			_, err := productNew(productType, pytypes.Tuple{pytypes.String("ab")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "repeat", Value: pytypes.Int(-1)}))
			if err == nil || !pytypes.IsException(pytypes.ValueError, err) {
				t.Errorf("product repeat: err = %v, want ValueError", err)
			}
			continue
		}
		if tc.name == "tee bad arity" {
			if _, err := teeMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
				t.Error("tee with no arguments succeeded")
			}
			if _, err := teeMethod(nil, pytypes.Tuple{pytypes.String("ab"), pytypes.Int(-1)}, pytypes.StringDict{}); err == nil || !pytypes.IsException(pytypes.ValueError, err) {
				t.Errorf("tee negative n err = %v, want ValueError", err)
			}
			continue
		}
		if _, err := tc.fn(nil, tc.args, pytypes.StringDict{}); err == nil {
			t.Errorf("%s: expected an error", tc.name)
		}
	}
}

// TestIteratorBasic covers count, repeat, batched strict, chain.from_iterable
// and the internal groupby grouper next helper.
func TestIteratorBasic(t *testing.T) {
	c, err := countNew(countType, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("countNew: %v", err)
	}
	val, err := c.(*iterObj).M__next__()
	if err != nil || val != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("count next = %v, %v", val, err)
	}
	if _, err := c.(*iterObj).M__repr__(); err != nil {
		t.Errorf("count repr: %v", err)
	}
	r, err := repeatNew(repeatType, pytypes.Tuple{pytypes.String("x"), pytypes.Int(2)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("repeatNew: %v", err)
	}
	if hint, err := repeatLengthHint(r, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || hint != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("repeat hint = %v, %v", hint, err)
	}
	if _, err := r.(*iterObj).M__repr__(); err != nil {
		t.Errorf("repeat repr: %v", err)
	}
	inf, err := repeatNew(repeatType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("repeatNew infinite: %v", err)
	}
	if _, err := repeatLengthHint(inf, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("infinite repeat length hint succeeded")
	}
	if _, err := inf.(*iterObj).M__repr__(); err != nil {
		t.Errorf("infinite repeat repr: %v", err)
	}
	// batched with strict raises on an incomplete batch.
	b, err := batchedNew(batchedType, pytypes.Tuple{pytypes.String("abc"), pytypes.Int(2)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "strict", Value: pytypes.True}))
	if err != nil {
		t.Fatalf("batchedNew: %v", err)
	}
	if _, err := b.(*iterObj).M__next__(); err != nil {
		t.Fatalf("batched first: %v", err)
	}
	if _, err := b.(*iterObj).M__next__(); err == nil || !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("batched strict incomplete err = %v, want ValueError", err)
	}
	// chain.from_iterable and tee method wiring.
	ch, err := chainFromIterableMethod(nil, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.String("ab")})}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("chainFromIterable: %v", err)
	}
	if v, err := ch.(*iterObj).M__next__(); err != nil || v != pytypes.Object(pytypes.String("a")) {
		t.Errorf("chain first = %v, %v", v, err)
	}
	if _, err := teeMethod(nil, pytypes.Tuple{pytypes.String("ab"), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("tee: %v", err)
	}
	// groupby grouper next over a small group.
	g, err := groupbyNew(groupbyType, pytypes.Tuple{pytypes.String("aab")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("groupbyNew: %v", err)
	}
	pair, err := g.(*iterObj).M__next__()
	if err != nil {
		t.Fatalf("groupby next: %v", err)
	}
	grouper := pair.(pytypes.Tuple)[1].(*iterObj)
	if v, err := grouper.M__next__(); err != nil || v != pytypes.Object(pytypes.String("a")) {
		t.Errorf("grouper first = %v, %v", v, err)
	}
	if _, err := grouper.M__next__(); err != nil {
		t.Errorf("grouper second: %v", err)
	}
	if _, err := grouper.M__next__(); err == nil {
		t.Error("exhausted grouper succeeded")
	}
	if _, err := fromTuples(combinationsType, nil).M__next__(); err == nil {
		t.Error("empty tuple iterator succeeded")
	}
}
