// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Range object

// Package pyrange implements Python's range object and its iterator.
package pyrange

import (
	"github.com/go-python/gpython/internal/python"
)

// A python Range object
// FIXME one day support BigInts too!
type Range struct {
	Start  python.Int
	Stop   python.Int
	Step   python.Int
	Length python.Int
}

// A python Range iterator
type RangeIterator struct {
	Range
	Index python.Int
}

var RangeType = python.NewTypeX("range", `range(stop) -> range object
range(start, stop[, step]) -> range object

Return a virtual sequence of numbers from start to stop by step.`,
	RangeNew, nil)

var RangeIteratorType = python.NewType("range_iterator", `range_iterator object`)

// Type of this object
func (o *Range) Type() *python.Type {
	return RangeType
}

// Type of this object
func (o *RangeIterator) Type() *python.Type {
	return RangeIteratorType
}

// RangeNew
func RangeNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var start python.Object
	var stop python.Object
	var step python.Object = python.Int(1)
	err := python.UnpackTuple(args, kwargs, "range", 1, 3, &start, &stop, &step)
	if err != nil {
		return nil, err
	}
	startIndex, err := python.Index(start)
	if err != nil {
		return nil, err
	}
	if len(args) == 1 {
		length := computeRangeLength(0, startIndex, 1)
		return &Range{
			Start:  python.Int(0),
			Stop:   startIndex,
			Step:   python.Int(1),
			Length: length,
		}, nil
	}
	stopIndex, err := python.Index(stop)
	if err != nil {
		return nil, err
	}
	stepIndex, err := python.Index(step)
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

func (r *Range) M__getitem__(key python.Object) (python.Object, error) {
	if slice, ok := key.(*python.Slice); ok {
		return computeRangeSlice(r, slice)
	}

	index, err := python.Index(key)
	if err != nil {
		return nil, err
	}
	index = computeNegativeIndex(index, r.Length)

	if index < 0 || index >= r.Length {
		return nil, python.ExceptionNewf(python.IndexError, "range object index out of range")
	}
	result := computeItem(r, index)
	return result, nil
}

// Make a range iterator from a range
func (r *Range) M__iter__() (python.Object, error) {
	return &RangeIterator{
		Range: *r,
		Index: r.Start,
	}, nil
}

func (r *Range) M__str__() (python.Object, error) {
	return r.M__repr__()
}

func (r *Range) M__repr__() (python.Object, error) {
	return r.repr()
}

func (r *Range) M__len__() (python.Object, error) {
	return r.Length, nil
}

// Range iterator
func (it *RangeIterator) M__iter__() (python.Object, error) {
	return it, nil
}

// Range iterator next
func (it *RangeIterator) M__next__() (python.Object, error) {
	r := it.Index
	if it.Step >= 0 && r >= it.Stop {
		return nil, python.StopIteration
	}

	if it.Step < 0 && r <= it.Stop {
		return nil, python.StopIteration
	}
	it.Index += it.Step
	return r, nil
}

func computeItem(r *Range, item python.Int) python.Int {
	incr := item * r.Step
	res := r.Start + incr
	return res
}

func computeRangeLength(start, stop, step python.Int) python.Int {
	var lo, hi python.Int
	if step > 0 {
		lo = start
		hi = stop
	} else {
		lo = stop
		hi = start
		step = (-step)
	}

	if lo >= hi {
		return python.Int(0)
	}
	res := (hi-lo-1)/step + 1
	return res
}

func getIndexWithDefault(i python.Object, d python.Int) (python.Int, error) {
	if i == python.None {
		return d, nil
	} else if res, err := python.Index(i); err != nil {
		return 0, err
	} else {
		return res, nil
	}
}

func computeNegativeIndex(index, length python.Int) python.Int {
	if index < 0 {
		index += length
	}
	return index
}

func computeBoundIndex(index, length python.Int) python.Int {
	if index < 0 {
		index = 0
	} else if index > length {
		index = length
	}
	return index
}

func computeRangeSlice(r *Range, s *python.Slice) (python.Object, error) {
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
		return nil, python.ExceptionNewf(python.ValueError, "slice step cannot be zero")
	}
	start = computeNegativeIndex(start, r.Length)
	stop = computeNegativeIndex(stop, r.Length)

	start = computeBoundIndex(start, r.Length)
	stop = computeBoundIndex(stop, r.Length)

	startIndex := computeItem(r, start)
	stopIndex := computeItem(r, stop)
	stepIndex := step * r.Step

	var sliceLength python.Int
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
var _ python.I__getitem__ = (*Range)(nil)
var _ python.I__iter__ = (*Range)(nil)
var _ python.I_iterator = (*RangeIterator)(nil)

func (a *Range) M__eq__(other python.Object) (python.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return python.NotImplemented, nil
	}

	if a.Length != b.Length {
		return python.False, nil
	}

	if a.Length == 0 {
		return python.True, nil
	}
	if a.Start != b.Start {
		return python.False, nil
	}

	if a.Step == 1 {
		return python.True, nil
	}
	if a.Step != b.Step {
		return python.False, nil
	}

	return python.True, nil
}

func (a *Range) M__ne__(other python.Object) (python.Object, error) {
	b, ok := other.(*Range)
	if !ok {
		return python.NotImplemented, nil
	}

	if a.Length != b.Length {
		return python.True, nil
	}

	if a.Length == 0 {
		return python.False, nil
	}
	if a.Start != b.Start {
		return python.True, nil
	}

	if a.Step == 1 {
		return python.False, nil
	}
	if a.Step != b.Step {
		return python.True, nil
	}

	return python.False, nil
}
