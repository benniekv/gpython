// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The simple itertools iterators: count, cycle, repeat, accumulate, batched,
// chain, compress, dropwhile, filterfalse, islice, pairwise, starmap,
// takewhile and zip_longest.

package itertools

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// isNumber reports whether o is a Python number accepted by count().
func isNumber(o pytypes.Object) bool {
	switch o.(type) {
	case pytypes.Int, *pytypes.BigInt, pytypes.Float, pytypes.Complex, pytypes.Bool:
		return true
	}
	return false
}

// countData is the state of a count iterator.
type countData struct {
	n    pytypes.Object
	step pytypes.Object
}

// countNew implements itertools.count(start=0, step=1).
func countNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var start pytypes.Object = pytypes.Int(0)
	var step pytypes.Object = pytypes.Int(1)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "|OO:count", []string{"start", "step"}, &start, &step); err != nil {
		return nil, err
	}
	if !isNumber(start) || !isNumber(step) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "a number is required")
	}
	data := &countData{n: start, step: step}
	obj := &iterObj{
		typ:  countType,
		data: data,
		repr: func() (pytypes.Object, error) {
			n, err := pytypes.ReprAsString(data.n)
			if err != nil {
				return nil, err
			}
			s, err := pytypes.ReprAsString(data.step)
			if err != nil {
				return nil, err
			}
			return pytypes.String("count(" + n + ", " + s + ")"), nil
		},
	}
	obj.next = func() (pytypes.Object, error) {
		cur := data.n
		next, err := pytypes.Add(cur, data.step)
		if err != nil {
			return nil, err
		}
		data.n = next
		return cur, nil
	}
	return obj, nil
}

// cycleNew implements itertools.cycle(iterable).
func cycleNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "cycle", 1, 1, &iterable); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	var saved []pytypes.Object
	index := 0
	sourceDone := false
	obj := &iterObj{typ: cycleType}
	obj.next = func() (pytypes.Object, error) {
		if !sourceDone {
			item, err := pytypes.Next(it)
			if err == nil {
				saved = append(saved, item)
				return item, nil
			}
			if !pytypes.IsException(pytypes.StopIteration, err) {
				return nil, err
			}
			sourceDone = true
		}
		if len(saved) == 0 {
			return nil, pytypes.StopIteration
		}
		if index >= len(saved) {
			index = 0
		}
		item := saved[index]
		index++
		return item, nil
	}
	return obj, nil
}

// repeatData is the state of a repeat iterator.
type repeatData struct {
	obj   pytypes.Object
	times int64 // -1 means infinite
	left  int64
}

// repeatNew implements itertools.repeat(object[, times]).
func repeatNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "repeat() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "repeat expected 1 or 2 arguments, got %d", len(args))
	}
	data := &repeatData{obj: args[0], times: -1, left: -1}
	if len(args) == 2 && !isNone(args[1]) {
		n, err := pytypes.MakeGoInt64(args[1])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			n = 0
		}
		data.times = n
		data.left = n
	}
	obj := &iterObj{
		typ:  repeatType,
		data: data,
		repr: func() (pytypes.Object, error) {
			s, err := pytypes.ReprAsString(data.obj)
			if err != nil {
				return nil, err
			}
			if data.times < 0 {
				return pytypes.String("repeat(" + s + ")"), nil
			}
			return pytypes.String("repeat(" + s + ", " + itoa(data.times) + ")"), nil
		},
	}
	obj.next = func() (pytypes.Object, error) {
		if data.times >= 0 {
			if data.left <= 0 {
				return nil, pytypes.StopIteration
			}
			data.left--
		}
		return data.obj, nil
	}
	return obj, nil
}

// repeatLengthHint implements repeat.__length_hint__.
func repeatLengthHint(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	o, ok := self.(*iterObj)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "descriptor '__length_hint__' requires a 'repeat' object")
	}
	data, ok := o.data.(*repeatData)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "descriptor '__length_hint__' requires a 'repeat' object")
	}
	if data.times < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "cannot fit 'int' into an index-sized integer")
	}
	if data.left < 0 {
		return pytypes.Int(0), nil
	}
	return pytypes.Int(data.left), nil
}

// itoa formats a small integer without importing strconv in the main files.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// accumulateNew implements itertools.accumulate(iterable, func=None, *,
// initial=None).
func accumulateNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	var fn pytypes.Object
	var initial pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|O$O:accumulate",
		[]string{"iterable", "func", "initial"}, &iterable, &fn, &initial); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	var total pytypes.Object
	started := false
	initialPending := false
	if !isNone(initial) {
		total = initial
		started = true
		initialPending = true
	}
	obj := &iterObj{typ: accumulateType}
	obj.next = func() (pytypes.Object, error) {
		if initialPending {
			initialPending = false
			return total, nil
		}
		item, err := pytypes.Next(it)
		if err != nil {
			return nil, err
		}
		if !started {
			total = item
			started = true
			return total, nil
		}
		if fn == nil || isNone(fn) {
			total, err = pytypes.Add(total, item)
		} else {
			total, err = pytypes.Call(fn, pytypes.Tuple{total, item}, pytypes.StringDict{})
		}
		if err != nil {
			return nil, err
		}
		return total, nil
	}
	return obj, nil
}

// batchedNew implements itertools.batched(iterable, n, *, strict=False).
func batchedNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	var nObj pytypes.Object
	var strict pytypes.Object = pytypes.False
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "OO|$O:batched",
		[]string{"iterable", "n", "strict"}, &iterable, &nObj, &strict); err != nil {
		return nil, err
	}
	n, err := pytypes.IndexInt(nObj)
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "n must be at least one")
	}
	strictOn, err := pytypes.ObjectIsTrue(strict)
	if err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	obj := &iterObj{typ: batchedType}
	obj.next = func() (pytypes.Object, error) {
		var batch pytypes.Tuple
		for len(batch) < n {
			item, err := pytypes.Next(it)
			if err != nil {
				if pytypes.IsException(pytypes.StopIteration, err) {
					break
				}
				return nil, err
			}
			batch = append(batch, item)
		}
		if len(batch) == 0 {
			return nil, pytypes.StopIteration
		}
		if strictOn && len(batch) < n {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "batched(): incomplete batch")
		}
		return batch, nil
	}
	return obj, nil
}

// chainData is the state of a chain iterator.
type chainData struct {
	outer pytypes.Object // iterator over the iterables
	inner pytypes.Object // current inner iterator, nil before the first
}

// newChain wraps an iterator over iterables in a chain object.
func newChain(outer pytypes.Object) *iterObj {
	data := &chainData{outer: outer}
	obj := &iterObj{typ: chainType, data: data}
	obj.next = func() (pytypes.Object, error) {
		for {
			if data.inner == nil {
				nextIterable, err := pytypes.Next(data.outer)
				if err != nil {
					return nil, err
				}
				inner, err := pytypes.Iter(nextIterable)
				if err != nil {
					return nil, err
				}
				data.inner = inner
			}
			item, err := pytypes.Next(data.inner)
			if err == nil {
				return item, nil
			}
			if !pytypes.IsException(pytypes.StopIteration, err) {
				return nil, err
			}
			data.inner = nil
		}
	}
	return obj
}

// chainNew implements itertools.chain(*iterables).
func chainNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "chain() takes no keyword arguments")
	}
	// SMOKE-FIX: TestDataclassesProbe failed with TypeError "'NoneType' object
	// is not iterable" in dataclasses._create_slots, which builds
	// itertools.filterfalse(..., itertools.chain(field_names, ...)). The VM
	// passes an argument tuple that aliases the value stack, and chain's outer
	// iterator kept the slice after the call returned, so the enclosing
	// filterfalse call overwrote it. Copy the arguments before retaining them.
	outer := pytypes.NewIterator(pytypes.Tuple(args.Copy()))
	return newChain(outer), nil
}

// chainFromIterableMethod implements itertools.chain.from_iterable(iterable).
func chainFromIterableMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "from_iterable() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "from_iterable expected 1 argument, got %d", len(args))
	}
	outer, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	return newChain(outer), nil
}

// compressNew implements itertools.compress(data, selectors).
func compressNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var dataObj, selectors pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "compress", 2, 2, &dataObj, &selectors); err != nil {
		return nil, err
	}
	dataIt, err := pytypes.Iter(dataObj)
	if err != nil {
		return nil, err
	}
	selIt, err := pytypes.Iter(selectors)
	if err != nil {
		return nil, err
	}
	obj := &iterObj{typ: compressType}
	obj.next = func() (pytypes.Object, error) {
		for {
			item, err := pytypes.Next(dataIt)
			if err != nil {
				return nil, err
			}
			sel, err := pytypes.Next(selIt)
			if err != nil {
				return nil, err
			}
			keep, err := objectTruth(sel)
			if err != nil {
				return nil, err
			}
			if keep {
				return item, nil
			}
		}
	}
	return obj, nil
}
