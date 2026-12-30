// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Range object

// Package pyrange implements Python's range object and its iterator.
package pyrange

import (
	"github.com/go-python/gpython/internal/py"
)

// A python Range object
// FIXME one day support BigInts too!
type Range struct {
	Start  py.Int
	Stop   py.Int
	Step   py.Int
	Length py.Int
}

// A python Range iterator
type RangeIterator struct {
	Range
	Index py.Int
}

var RangeType = py.NewTypeX("range", `range(stop) -> range object
range(start, stop[, step]) -> range object

Return a virtual sequence of numbers from start to stop by step.`,
	RangeNew, nil)

var RangeIteratorType = py.NewType("range_iterator", `range_iterator object`)

// Type of this object
func (o *Range) Type() *py.Type {
	return RangeType
}

// Type of this object
func (o *RangeIterator) Type() *py.Type {
	return RangeIteratorType
}

// RangeNew
func RangeNew(metatype *py.Type, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var start py.Object
	var stop py.Object
	var step py.Object = py.Int(1)
	err := py.UnpackTuple(args, kwargs, "range", 1, 3, &start, &stop, &step)
	if err != nil {
		return nil, err
	}
	startIndex, err := py.Index(start)
	if err != nil {
		return nil, err
	}
	if len(args) == 1 {
		length := computeRangeLength(0, startIndex, 1)
		return &Range{
			Start:  py.Int(0),
			Stop:   startIndex,
			Step:   py.Int(1),
			Length: length,
		}, nil
	}
	stopIndex, err := py.Index(stop)
	if err != nil {
		return nil, err
	}
	stepIndex, err := py.Index(step)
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

func (r *Range) M__getitem__(key py.Object) (py.Object, error) {
	if slice, ok := key.(*py.Slice); ok {
		return computeRangeSlice(r, slice)
	}

	index, err := py.Index(key)
	if err != nil {
		return nil, err
	}
	index = computeNegativeIndex(index, r.Length)

	if index < 0 || index >= r.Length {
		return nil, py.ExceptionNewf(py.IndexError, "range object index out of range")
	}
	result := computeItem(r, index)
	return result, nil
}

// Make a range iterator from a range
func (r *Range) M__iter__() (py.Object, error) {
	return &RangeIterator{
		Range: *r,
		Index: r.Start,
	}, nil
}

func (r *Range) M__str__() (py.Object, error) {
	return r.M__repr__()
}

func (r *Range) M__repr__() (py.Object, error) {
	return r.repr()
}

func (r *Range) M__len__() (py.Object, error) {
	return r.Length, nil
}

// Range iterator
func (it *RangeIterator) M__iter__() (py.Object, error) {
	return it, nil
}

// Range iterator next
func (it *RangeIterator) M__next__() (py.Object, error) {
	r := it.Index
	if it.Step >= 0 && r >= it.Stop {
		return nil, py.StopIteration
	}

	if it.Step < 0 && r <= it.Stop {
		return nil, py.StopIteration
	}
	it.Index += it.Step
	return r, nil
}

func computeItem(r *Range, item py.Int) py.Int {
	incr := item * r.Step
	res := r.Start + incr
	return res
}

func computeRangeLength(start, stop, step py.Int) py.Int {
	var lo, hi py.Int
	if step > 0 {
		lo = start
		hi = stop
	} else {
		lo = stop
		hi = start
		step = (-step)
	}

	if lo >= hi {
		return py.Int(0)
	}
	res := (hi-lo-1)/step + 1
	return res
}

func getIndexWithDefault(i py.Object, d py.Int) (py.Int, error) {
	if i == py.None {
		return d, nil
	} else if res, err := py.Index(i); err != nil {
		return 0, err
	} else {
		return res, nil
	}
}

func computeNegativeIndex(index, length py.Int) py.Int {
	if index < 0 {
		index += length
	}
	return index
}

func computeBoundIndex(index, length py.Int) py.Int {
	if index < 0 {
		index = 0
	} else if index > length {
		index = length
	}
	return index
}

func computeRangeSlice(r *Range, s *py.Slice) (py.Object, error) {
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
		return nil, py.ExceptionNewf(py.ValueError, "slice step cannot be zero")
	}
	start = computeNegativeIndex(start, r.Length)
	stop = computeNegativeIndex(stop, r.Length)

	start = computeBoundIndex(start, r.Length)
	stop = computeBoundIndex(stop, r.Length)

	startIndex := computeItem(r, start)
	stopIndex := computeItem(r, stop)
	stepIndex := step * r.Step

	var sliceLength py.Int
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
var _ py.I__getitem__ = (*Range)(nil)
var _ py.I__iter__ = (*Range)(nil)
var _ py.I_iterator = (*RangeIterator)(nil)

func (a *Range) M__eq__(other py.Object) (py.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return py.NotImplemented, nil
	}

	if a.Length != b.Length {
		return py.False, nil
	}

	if a.Length == 0 {
		return py.True, nil
	}
	if a.Start != b.Start {
		return py.False, nil
	}

	if a.Step == 1 {
		return py.True, nil
	}
	if a.Step != b.Step {
		return py.False, nil
	}

	return py.True, nil
}

func (a *Range) M__ne__(other py.Object) (py.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return py.NotImplemented, nil
	}

	if a.Length != b.Length {
		return py.True, nil
	}

	if a.Length == 0 {
		return py.False, nil
	}
	if a.Start != b.Start {
		return py.True, nil
	}

	if a.Step == 1 {
		return py.False, nil
	}
	if a.Step != b.Step {
		return py.True, nil
	}

	return py.False, nil
}
