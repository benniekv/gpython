// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/py"
)

// A python Enumerate object
type Enumerate struct {
	Iterable py.Object
	Start    py.Int
}

// A python Enumerate iterator
type EnumerateIterator struct {
	Enumerate
	Index py.Int
}

var EnumerateType = py.NewTypeX("enumerate", `enumerate(iterable, start=0)

Return an enumerate object.`,
	EnumerateNew, nil)

var EnumerateIteratorType = py.NewType("enumerate_iterator", `enumerate_iterator object`)

// Type of this object
func (e *Enumerate) Type() *py.Type {
	return EnumerateType
}

// Type of this object
func (ei *EnumerateIterator) Type() *py.Type {
	return EnumerateIteratorType
}

// EnumerateTypeNew
func EnumerateNew(metatype *py.Type, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var iterable py.Object
	var start py.Object
	err := py.UnpackTuple(args, kwargs, "enumerate", 1, 2, &iterable, &start)
	if err != nil {
		return nil, err
	}

	if start == nil {
		start = py.Int(0)
	}
	startIndex, err := py.Index(start)
	if err != nil {
		return nil, err
	}
	iter, err := py.Iter(iterable)
	if err != nil {
		return nil, err
	}

	return &Enumerate{Iterable: iter, Start: startIndex}, nil
}

// Enumerate iterator
func (e *Enumerate) M__iter__() (py.Object, error) {
	return &EnumerateIterator{
		Enumerate: *e,
		Index:     e.Start,
	}, nil
}

// EnumerateIterator iterator
func (ei *EnumerateIterator) M__iter__() (py.Object, error) {
	return ei, nil
}

// EnumerateIterator iterator next
func (ei *EnumerateIterator) M__next__() (py.Object, error) {
	value, err := py.Next(ei.Enumerate.Iterable)
	if err != nil {
		return nil, err
	}
	res := make(py.Tuple, 2)
	res[0] = ei.Index
	res[1] = value
	ei.Index += 1
	return res, nil
}

// Check interface is satisfied
var _ py.I__iter__ = (*Enumerate)(nil)
var _ py.I_iterator = (*EnumerateIterator)(nil)
