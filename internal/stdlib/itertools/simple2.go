// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The remaining simple itertools iterators: dropwhile, filterfalse, islice,
// pairwise, starmap, takewhile and zip_longest.

package itertools

import "github.com/go-python/gpython/internal/pytypes"

// dropwhileNew implements itertools.dropwhile(predicate, iterable).
func dropwhileNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var predicate, iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "dropwhile", 2, 2, &predicate, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	dropping := true
	obj := &iterObj{typ: dropwhileType}
	obj.next = func() (pytypes.Object, error) {
		for {
			item, err := pytypes.Next(it)
			if err != nil {
				return nil, err
			}
			if !dropping {
				return item, nil
			}
			drop, err := truthOf(predicate, item)
			if err != nil {
				return nil, err
			}
			if !drop {
				dropping = false
				return item, nil
			}
		}
	}
	return obj, nil
}

// filterfalseNew implements itertools.filterfalse(predicate, iterable).
func filterfalseNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var predicate, iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "filterfalse", 2, 2, &predicate, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	obj := &iterObj{typ: filterfalseType}
	obj.next = func() (pytypes.Object, error) {
		for {
			item, err := pytypes.Next(it)
			if err != nil {
				return nil, err
			}
			var keep bool
			if isNone(predicate) {
				keep, err = objectTruth(item)
			} else {
				keep, err = truthOf(predicate, item)
			}
			if err != nil {
				return nil, err
			}
			if !keep {
				return item, nil
			}
		}
	}
	return obj, nil
}

// isliceNew implements itertools.islice(iterable, stop) and
// itertools.islice(iterable, start, stop[, step]).
func isliceNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "islice() takes no keyword arguments")
	}
	if len(args) < 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "islice expected at least 2 arguments, got %d", len(args))
	}
	if len(args) > 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "islice expected at most 4 arguments, got %d", len(args))
	}
	it, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	stopErr := pytypes.ExceptionNewf(pytypes.ValueError,
		"Stop argument for islice() must be None or an integer: 0 <= x <= sys.maxsize.")
	stepErr := pytypes.ExceptionNewf(pytypes.ValueError,
		"Step for islice() must be a positive integer or None.")
	var start, stop, step int64
	step = 1
	parseBound := func(obj pytypes.Object) (int64, error) {
		if isNone(obj) {
			return -1, nil
		}
		n, err := pytypes.MakeGoInt64(obj)
		if err != nil || n < 0 {
			return 0, stopErr
		}
		return n, nil
	}
	switch len(args) {
	case 2:
		start = 0
		stop, err = parseBound(args[1])
		if err != nil {
			return nil, err
		}
	case 3, 4:
		start, err = parseBound(args[1])
		if err != nil {
			return nil, err
		}
		if start < 0 {
			start = 0
		}
		stop, err = parseBound(args[2])
		if err != nil {
			return nil, err
		}
		if len(args) == 4 && !isNone(args[3]) {
			step, err = pytypes.MakeGoInt64(args[3])
			if err != nil || step <= 0 {
				return nil, stepErr
			}
		}
	}
	var index int64 // number of source items consumed
	nextIndex := start
	obj := &iterObj{typ: isliceType}
	obj.next = func() (pytypes.Object, error) {
		if stop >= 0 && nextIndex >= stop {
			return nil, pytypes.StopIteration
		}
		for index < nextIndex {
			if _, err := pytypes.Next(it); err != nil {
				return nil, err
			}
			index++
		}
		item, err := pytypes.Next(it)
		if err != nil {
			return nil, err
		}
		index++
		nextIndex += step
		return item, nil
	}
	return obj, nil
}

// pairwiseNew implements itertools.pairwise(iterable).
func pairwiseNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "pairwise", 1, 1, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	first, err := pytypes.Next(it)
	if err != nil {
		if pytypes.IsException(pytypes.StopIteration, err) {
			return &iterObj{typ: pairwiseType, next: func() (pytypes.Object, error) {
				return nil, pytypes.StopIteration
			}}, nil
		}
		return nil, err
	}
	prev := first
	obj := &iterObj{typ: pairwiseType}
	obj.next = func() (pytypes.Object, error) {
		next, err := pytypes.Next(it)
		if err != nil {
			return nil, err
		}
		pair := pytypes.Tuple{prev, next}
		prev = next
		return pair, nil
	}
	return obj, nil
}

// starmapNew implements itertools.starmap(function, iterable).
func starmapNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fn, iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "starmap", 2, 2, &fn, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	obj := &iterObj{typ: starmapType}
	obj.next = func() (pytypes.Object, error) {
		item, err := pytypes.Next(it)
		if err != nil {
			return nil, err
		}
		callArgs, err := pytypes.SequenceTuple(item)
		if err != nil {
			return nil, err
		}
		return pytypes.Call(fn, callArgs, pytypes.StringDict{})
	}
	return obj, nil
}

// takewhileNew implements itertools.takewhile(predicate, iterable).
func takewhileNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var predicate, iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "takewhile", 2, 2, &predicate, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	stopped := false
	obj := &iterObj{typ: takewhileType}
	obj.next = func() (pytypes.Object, error) {
		if stopped {
			return nil, pytypes.StopIteration
		}
		item, err := pytypes.Next(it)
		if err != nil {
			return nil, err
		}
		ok, err := truthOf(predicate, item)
		if err != nil {
			return nil, err
		}
		if !ok {
			stopped = true
			return nil, pytypes.StopIteration
		}
		return item, nil
	}
	return obj, nil
}

// zipLongestNew implements itertools.zip_longest(*iterables, fillvalue=None).
func zipLongestNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fill pytypes.Object = pytypes.None
	if kw, ok := kwargs.Get("fillvalue"); ok {
		fill = kw
	}
	for _, key := range kwargs.Keys() {
		if key != "fillvalue" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "zip_longest() got an unexpected keyword argument '%s'", key)
		}
	}
	iters := make([]pytypes.Object, len(args))
	exhausted := make([]bool, len(args))
	for i, arg := range args {
		it, err := pytypes.Iter(arg)
		if err != nil {
			return nil, err
		}
		iters[i] = it
	}
	obj := &iterObj{typ: zipLongestType}
	obj.next = func() (pytypes.Object, error) {
		if len(iters) == 0 {
			return nil, pytypes.StopIteration
		}
		out := make(pytypes.Tuple, len(iters))
		allDone := true
		for i := range iters {
			if exhausted[i] {
				out[i] = fill
				continue
			}
			item, err := pytypes.Next(iters[i])
			if err != nil {
				if !pytypes.IsException(pytypes.StopIteration, err) {
					return nil, err
				}
				exhausted[i] = true
				out[i] = fill
				continue
			}
			allDone = false
			out[i] = item
		}
		if allDone {
			return nil, pytypes.StopIteration
		}
		return out, nil
	}
	return obj, nil
}
