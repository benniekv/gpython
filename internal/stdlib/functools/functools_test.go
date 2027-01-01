// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _functools accelerator internals.

package functools

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// addMethod builds a callable adding its two arguments.
func addMethod() *pytypes.Method {
	return pytypes.MustNewMethod("add", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.Add(args[0], args[1])
	}, 0, "")
}

// TestPartialGo covers partial construction, placeholder merging, calling and
// errors.
func TestPartialGo(t *testing.T) {
	add := addMethod()
	p, err := partialNew(partialType, pytypes.Tuple{add, pytypes.Int(1)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("partialNew: %v", err)
	}
	res, err := p.(*Partial).M__call__(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("partial call = %v, %v", res, err)
	}
	if _, err := partialNew(partialType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("partial of non-callable succeeded")
	}
	if _, err := partialNew(partialType, pytypes.Tuple{add, Placeholder}, pytypes.StringDict{}); err == nil {
		t.Error("trailing placeholder succeeded")
	}
	if _, err := partialNew(partialType, pytypes.Tuple{add}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: Placeholder})); err == nil {
		t.Error("keyword placeholder succeeded")
	}
	// Merge a nested partial with a placeholder.
	p2, err := partialNew(partialType, pytypes.Tuple{add, Placeholder, pytypes.Int(10)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("partialNew placeholder: %v", err)
	}
	res, err = p2.(*Partial).M__call__(pytypes.Tuple{pytypes.Int(5)}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(15)) {
		t.Errorf("partial placeholder call = %v, %v", res, err)
	}
	p3, err := partialNew(partialType, pytypes.Tuple{p2, pytypes.Int(7)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("partialNew nested: %v", err)
	}
	res, err = p3.(*Partial).M__call__(pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(17)) {
		t.Errorf("nested partial call = %v, %v", res, err)
	}
	if _, err := p2.(*Partial).M__call__(pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("unfilled placeholder call succeeded")
	}
	if _, err := p.(*Partial).M__repr__(); err != nil {
		t.Errorf("partial repr: %v", err)
	}
	if bound, err := p.(*Partial).M__get__(pytypes.Int(1), pytypes.IntType); err != nil || bound == nil {
		t.Errorf("partial get = %v, %v", bound, err)
	}
	if got := p.(*Partial).GetDict(); got.IsZero() {
		t.Error("GetDict returned zero dict")
	}
}

// TestReduceAndCmpToKeyGo covers reduce, cmp_to_key and its key comparisons.
func TestReduceAndCmpToKeyGo(t *testing.T) {
	add := addMethod()
	res, err := reduceMethod(nil, pytypes.Tuple{add, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3)}}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(6)) {
		t.Errorf("reduce = %v, %v", res, err)
	}
	res, err = reduceMethod(nil, pytypes.Tuple{add, pytypes.Tuple{}, pytypes.Int(10)}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(10)) {
		t.Errorf("reduce initial = %v, %v", res, err)
	}
	if _, err := reduceMethod(nil, pytypes.Tuple{add, pytypes.Tuple{}}, pytypes.StringDict{}); err == nil {
		t.Error("reduce empty succeeded")
	}
	cmp := pytypes.MustNewMethod("cmp", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		a, _ := args[0].(pytypes.Int)
		b, _ := args[1].(pytypes.Int)
		return pytypes.Int(a - b), nil
	}, 0, "")
	factory, err := cmpToKeyMethod(nil, pytypes.Tuple{cmp}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("cmpToKeyMethod: %v", err)
	}
	k1, err := factory.(*cmpKeyFactory).M__call__(pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("key call: %v", err)
	}
	k2, err := factory.(*cmpKeyFactory).M__call__(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("key call: %v", err)
	}
	if res, err := k1.(*cmpKey).M__lt__(k2); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key lt = %v, %v", res, err)
	}
	if res, err := k2.(*cmpKey).M__gt__(k1); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key gt = %v, %v", res, err)
	}
	if res, err := k1.(*cmpKey).M__eq__(k1); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key eq = %v, %v", res, err)
	}
	if res, err := k1.(*cmpKey).M__ne__(k2); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key ne = %v, %v", res, err)
	}
	if res, err := k1.(*cmpKey).M__le__(k2); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key le = %v, %v", res, err)
	}
	if res, err := k2.(*cmpKey).M__ge__(k1); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("key ge = %v, %v", res, err)
	}
	if _, err := k1.(*cmpKey).M__call__(pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("key call wrapper: %v", err)
	}
}

// TestLRUGo covers cache hits, misses, eviction, cache_info and cache_clear.
func TestLRUGo(t *testing.T) {
	fn := pytypes.MustNewMethod("double", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		x, _ := args[0].(pytypes.Int)
		return pytypes.Mul(x, pytypes.Int(2))
	}, 0, "")
	infoType := pytypes.MustNewMethod("CacheInfo", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		return args, nil
	}, 0, "")
	w, err := lruNew(lruWrapperType, pytypes.Tuple{fn, pytypes.Int(2), pytypes.False, infoType}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("lruNew: %v", err)
	}
	lru := w.(*LRUWrapper)
	if res, err := lru.M__call__(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(4)) {
		t.Errorf("lru call = %v, %v", res, err)
	}
	if _, err := lru.M__call__(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("lru hit: %v", err)
	}
	if lru.hits != 1 || lru.misses != 1 {
		t.Errorf("hits/misses = %d/%d, want 1/1", lru.hits, lru.misses)
	}
	for i := 0; i < 3; i++ {
		if _, err := lru.M__call__(pytypes.Tuple{pytypes.Int(i + 10)}, pytypes.StringDict{}); err != nil {
			t.Fatalf("lru eviction call: %v", err)
		}
	}
	if len(lru.entries) != 2 {
		t.Errorf("cache size = %d, want 2", len(lru.entries))
	}
	infoAttr, err := lru.M__getattr__("cache_info")
	if err != nil {
		t.Fatalf("cache_info attr: %v", err)
	}
	if _, err := pytypes.Call(infoAttr, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("cache_info call: %v", err)
	}
	clearAttr, err := lru.M__getattr__("cache_clear")
	if err != nil {
		t.Fatalf("cache_clear attr: %v", err)
	}
	if _, err := pytypes.Call(clearAttr, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("cache_clear call: %v", err)
	}
	if lru.hits != 0 || lru.misses != 0 || len(lru.entries) != 0 {
		t.Errorf("after clear: %d/%d/%d", lru.hits, lru.misses, len(lru.entries))
	}
	if _, err := lru.M__getattr__("missing"); err == nil {
		t.Error("unknown attribute succeeded")
	}
	if _, err := lru.M__repr__(); err != nil {
		t.Errorf("lru repr: %v", err)
	}
	if _, err := lruNew(lruWrapperType, pytypes.Tuple{pytypes.Int(1), pytypes.None, pytypes.False, infoType}, pytypes.StringDict{}); err == nil {
		t.Error("lruNew with non-callable succeeded")
	}
	if p := Placeholder; p == nil {
		t.Error("Placeholder is nil")
	} else if res, err := p.(*placeholder).M__repr__(); err != nil || res != pytypes.Object(pytypes.String("Placeholder")) {
		t.Errorf("Placeholder repr = %v, %v", res, err)
	}
}
