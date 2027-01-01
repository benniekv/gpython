// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Range object

// Package pyrange implements Python's range object and its iterator.
package pyrange

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Range object
// FIXME one day support BigInts too!
type Range struct {
	Start  pytypes.Int
	Stop   pytypes.Int
	Step   pytypes.Int
	Length pytypes.Int
}

// A python Range iterator
type RangeIterator struct {
	Range
	Index pytypes.Int
}

var RangeType = pytypes.NewTypeX("range", `range(stop) -> range object
range(start, stop[, step]) -> range object

Return a virtual sequence of numbers from start to stop by step.`,
	RangeNew, nil)

var RangeIteratorType = pytypes.NewType("range_iterator", `range_iterator object`)

// Type of this object
func (o *Range) Type() *pytypes.Type {
	return RangeType
}

// Type of this object
func (o *RangeIterator) Type() *pytypes.Type {
	return RangeIteratorType
}

// rangeIndex converts a range bound to a pytypes.Int.
//
// FIXME phase 55: a BigInt bound that does not fit int64 is clamped to
// IntMax or IntMin. CPython's range keeps arbitrary-precision bounds; the
// carried Lib/_collections_abc.py constructs range(1 << 1000) at import
// time (longrange_iterator), which only needs the range object to exist.
// Full arbitrary-precision range bounds remain unimplemented.
func rangeIndex(obj pytypes.Object) (pytypes.Int, error) {
	index, err := pytypes.Index(obj)
	if err == nil {
		return index, nil
	}
	if ob, ok := obj.(*pytypes.BigInt); ok && pytypes.IsException(pytypes.OverflowError, err) {
		negative, cmpErr := ob.M__lt__(pytypes.Int(0))
		if cmpErr != nil {
			return 0, cmpErr
		}
		if negative == pytypes.True {
			return pytypes.IntMin, nil
		}
		return pytypes.IntMax, nil
	}
	return 0, err
}

// RangeNew
func RangeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var start pytypes.Object
	var stop pytypes.Object
	var step pytypes.Object = pytypes.Int(1)
	err := pytypes.UnpackTuple(args, kwargs, "range", 1, 3, &start, &stop, &step)
	if err != nil {
		return nil, err
	}
	startIndex, err := rangeIndex(start)
	if err != nil {
		return nil, err
	}
	if len(args) == 1 {
		length := computeRangeLength(0, startIndex, 1)
		return &Range{
			Start:  pytypes.Int(0),
			Stop:   startIndex,
			Step:   pytypes.Int(1),
			Length: length,
		}, nil
	}
	stopIndex, err := rangeIndex(stop)
	if err != nil {
		return nil, err
	}
	stepIndex, err := rangeIndex(step)
	if err != nil {
		return nil, err
	}
	length := computeRangeLength(startIndex, stopIndex, stepIndex)
	return &Range{
		Start:  startIndex,
		Stop:   stopIndex,
		Step:   stepIndex,
		Length: length,
	}, nil
}

func (r *Range) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	if slice, ok := key.(*pytypes.Slice); ok {
		return computeRangeSlice(r, slice)
	}

	index, err := pytypes.Index(key)
	if err != nil {
		return nil, err
	}
	index = computeNegativeIndex(index, r.Length)

	if index < 0 || index >= r.Length {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "range object index out of range")
	}
	result := computeItem(r, index)
	return result, nil
}

// Make a range iterator from a range
func (r *Range) M__iter__() (pytypes.Object, error) {
	return &RangeIterator{
		Range: *r,
		Index: r.Start,
	}, nil
}

func (r *Range) M__str__() (pytypes.Object, error) {
	return r.M__repr__()
}

func (r *Range) M__repr__() (pytypes.Object, error) {
	return r.repr()
}

func (r *Range) M__len__() (pytypes.Object, error) {
	return r.Length, nil
}

// Range iterator
func (it *RangeIterator) M__iter__() (pytypes.Object, error) {
	return it, nil
}

// Range iterator next
func (it *RangeIterator) M__next__() (pytypes.Object, error) {
	r := it.Index
	if it.Step >= 0 && r >= it.Stop {
		return nil, pytypes.StopIteration
	}

	if it.Step < 0 && r <= it.Stop {
		return nil, pytypes.StopIteration
	}
	it.Index += it.Step
	return r, nil
}

func computeItem(r *Range, item pytypes.Int) pytypes.Int {
	incr := item * r.Step
	res := r.Start + incr
	return res
}

func computeRangeLength(start, stop, step pytypes.Int) pytypes.Int {
	var lo, hi pytypes.Int
	if step > 0 {
		lo = start
		hi = stop
	} else {
		lo = stop
		hi = start
		step = (-step)
	}

	if lo >= hi {
		return pytypes.Int(0)
	}
	res := (hi-lo-1)/step + 1
	return res
}

func getIndexWithDefault(i pytypes.Object, d pytypes.Int) (pytypes.Int, error) {
	if i == pytypes.None {
		return d, nil
	} else if res, err := pytypes.Index(i); err != nil {
		return 0, err
	} else {
		return res, nil
	}
}

func computeNegativeIndex(index, length pytypes.Int) pytypes.Int {
	if index < 0 {
		index += length
	}
	return index
}

func computeBoundIndex(index, length pytypes.Int) pytypes.Int {
	if index < 0 {
		index = 0
	} else if index > length {
		index = length
	}
	return index
}

func computeRangeSlice(r *Range, s *pytypes.Slice) (pytypes.Object, error) {
	start, err := getIndexWithDefault(s.Start, 0)
	if err != nil {
		return nil, err
	}
	stop, err := getIndexWithDefault(s.Stop, r.Length)
	if err != nil {
		return nil, err
	}
	step, err := getIndexWithDefault(s.Step, 1)
	if err != nil {
		return nil, err
	}

	if step == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "slice step cannot be zero")
	}
	start = computeNegativeIndex(start, r.Length)
	stop = computeNegativeIndex(stop, r.Length)

	start = computeBoundIndex(start, r.Length)
	stop = computeBoundIndex(stop, r.Length)

	startIndex := computeItem(r, start)
	stopIndex := computeItem(r, stop)
	stepIndex := step * r.Step

	var sliceLength pytypes.Int
	if start < stop {
		if stepIndex < 0 {
			startIndex, stopIndex = stopIndex-1, startIndex-1
		}
	} else {
		if stepIndex < 0 {
			startIndex, stopIndex = stopIndex+1, startIndex+1
		}
	}
	sliceLength = computeRangeLength(startIndex, stopIndex, stepIndex)

	return &Range{
		Start:  startIndex,
		Stop:   stopIndex,
		Step:   stepIndex,
		Length: sliceLength,
	}, nil
}

// Check interface is satisfied
var _ pytypes.I__getitem__ = (*Range)(nil)
var _ pytypes.I__iter__ = (*Range)(nil)
var _ pytypes.I_iterator = (*RangeIterator)(nil)

func (a *Range) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return pytypes.NotImplemented, nil
	}

	if a.Length != b.Length {
		return pytypes.False, nil
	}

	if a.Length == 0 {
		return pytypes.True, nil
	}
	if a.Start != b.Start {
		return pytypes.False, nil
	}

	if a.Step == 1 {
		return pytypes.True, nil
	}
	if a.Step != b.Step {
		return pytypes.False, nil
	}

	return pytypes.True, nil
}

func (a *Range) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return pytypes.NotImplemented, nil
	}

	if a.Length != b.Length {
		return pytypes.True, nil
	}

	if a.Length == 0 {
		return pytypes.False, nil
	}
	if a.Start != b.Start {
		return pytypes.True, nil
	}

	if a.Step == 1 {
		return pytypes.False, nil
	}
	if a.Step != b.Step {
		return pytypes.True, nil
	}

	return pytypes.False, nil
}
