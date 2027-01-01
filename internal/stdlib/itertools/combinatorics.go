// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The combinatoric itertools iterators: combinations,
// combinations_with_replacement, permutations and product.
//
// CPython's combinations and combinations_with_replacement eagerly convert
// the input iterable to a tuple at construction time and then iterate over
// index tuples lazily; permutations and product also materialise their pools
// at construction. This implementation generates the same tuples in the same
// order and walks them through a shared list iterator.

package itertools

import "github.com/go-python/gpython/internal/pytypes"

// fromTuples wraps a slice of result tuples in an iterator of type typ.
func fromTuples(typ *pytypes.Type, tuples []pytypes.Tuple) *iterObj {
	pos := 0
	obj := &iterObj{typ: typ}
	obj.next = func() (pytypes.Object, error) {
		if pos >= len(tuples) {
			return nil, pytypes.StopIteration
		}
		t := tuples[pos]
		pos++
		return t, nil
	}
	return obj
}

// parseR extracts the optional r argument of combinations/permutations.
func parseR(name string, args pytypes.Tuple, kwargs pytypes.StringDict, poolLen int, defaultFull bool) (int, error) {
	if kwargs.Len() != 0 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", name)
	}
	if len(args) < 1 || len(args) > 2 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s expected 1 or 2 arguments, got %d", name, len(args))
	}
	if len(args) == 1 && defaultFull {
		return poolLen, nil
	}
	r, err := pytypes.IndexInt(args[1])
	if err != nil {
		return 0, err
	}
	if r < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "r must be non-negative")
	}
	return r, nil
}

// combinationsNew implements itertools.combinations(iterable, r=None).
func combinationsNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "combinations() missing required argument 'iterable'")
	}
	pool, err := listFromIterable(args[0])
	if err != nil {
		return nil, err
	}
	r, err := parseR("combinations", args, kwargs, len(pool), false)
	if err != nil {
		return nil, err
	}
	var results []pytypes.Tuple
	if r <= len(pool) {
		indices := make([]int, r)
		for i := range indices {
			indices[i] = i
		}
		for {
			cur := make(pytypes.Tuple, r)
			for i, idx := range indices {
				cur[i] = pool[idx]
			}
			results = append(results, cur)
			// Advance the index tuple in lexicographic order.
			i := r - 1
			for i >= 0 && indices[i] == i+len(pool)-r {
				i--
			}
			if i < 0 {
				break
			}
			indices[i]++
			for j := i + 1; j < r; j++ {
				indices[j] = indices[j-1] + 1
			}
		}
	}
	return fromTuples(combinationsType, results), nil
}

// cwrNew implements itertools.combinations_with_replacement(iterable, r=None).
func cwrNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "combinations_with_replacement() missing required argument 'iterable'")
	}
	pool, err := listFromIterable(args[0])
	if err != nil {
		return nil, err
	}
	r, err := parseR("combinations_with_replacement", args, kwargs, len(pool), false)
	if err != nil {
		return nil, err
	}
	var results []pytypes.Tuple
	if len(pool) > 0 || r == 0 {
		indices := make([]int, r)
		for {
			cur := make(pytypes.Tuple, r)
			for i, idx := range indices {
				cur[i] = pool[idx]
			}
			results = append(results, cur)
			i := r - 1
			for i >= 0 && indices[i] == len(pool)-1 {
				i--
			}
			if i < 0 {
				break
			}
			indices[i]++
			for j := i + 1; j < r; j++ {
				indices[j] = indices[i]
			}
		}
	}
	return fromTuples(cwrType, results), nil
}

// permutationsNew implements itertools.permutations(iterable, r=None).
func permutationsNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "permutations() missing required argument 'iterable'")
	}
	pool, err := listFromIterable(args[0])
	if err != nil {
		return nil, err
	}
	r, err := parseR("permutations", args, kwargs, len(pool), true)
	if err != nil {
		return nil, err
	}
	var results []pytypes.Tuple
	if r <= len(pool) {
		used := make([]bool, len(pool))
		cur := make(pytypes.Tuple, 0, r)
		var gen func()
		gen = func() {
			if len(cur) == r {
				dup := make(pytypes.Tuple, r)
				copy(dup, cur)
				results = append(results, dup)
				return
			}
			for i := range pool {
				if used[i] {
					continue
				}
				used[i] = true
				cur = append(cur, pool[i])
				gen()
				cur = cur[:len(cur)-1]
				used[i] = false
			}
		}
		gen()
	}
	return fromTuples(permutationsType, results), nil
}

// productNew implements itertools.product(*iterables, repeat=1).
func productNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	repeat := 1
	for _, key := range kwargs.Keys() {
		if key != "repeat" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "product() got an unexpected keyword argument '%s'", key)
		}
	}
	if val, ok := kwargs.Get("repeat"); ok {
		r, err := pytypes.IndexInt(val)
		if err != nil {
			return nil, err
		}
		if r < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "repeat argument cannot be negative")
		}
		repeat = r
	}
	var pools [][]pytypes.Object
	for range repeat {
		for _, arg := range args {
			pool, err := listFromIterable(arg)
			if err != nil {
				return nil, err
			}
			pools = append(pools, pool)
		}
	}
	var results []pytypes.Tuple
	if len(pools) == 0 {
		results = append(results, pytypes.Tuple{})
	} else {
		empty := false
		for _, p := range pools {
			if len(p) == 0 {
				empty = true
				break
			}
		}
		if !empty {
			cur := make(pytypes.Tuple, 0, len(pools))
			var gen func(depth int)
			gen = func(depth int) {
				if depth == len(pools) {
					dup := make(pytypes.Tuple, len(cur))
					copy(dup, cur)
					results = append(results, dup)
					return
				}
				for _, item := range pools[depth] {
					cur = append(cur, item)
					gen(depth + 1)
					cur = cur[:len(cur)-1]
				}
			}
			gen(0)
		}
	}
	return fromTuples(productType, results), nil
}
