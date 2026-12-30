// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/python"
)

// A python Enumerate object
type Enumerate struct {
	Iterable python.Object
	Start    python.Int
}

// A python Enumerate iterator
type EnumerateIterator struct {
	Enumerate
	Index python.Int
}

var EnumerateType = python.NewTypeX("enumerate", `enumerate(iterable, start=0)

Return an enumerate object.`,
	EnumerateNew, nil)

var EnumerateIteratorType = python.NewType("enumerate_iterator", `enumerate_iterator object`)

// Type of this object
func (e *Enumerate) Type() *python.Type {
	return EnumerateType
}

// Type of this object
func (ei *EnumerateIterator) Type() *python.Type {
	return EnumerateIteratorType
}

// EnumerateTypeNew
func EnumerateNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var iterable python.Object
	var start python.Object
	err := python.UnpackTuple(args, kwargs, "enumerate", 1, 2, &iterable, &start)
	if err != nil {
		return nil, err
	}

	if start == nil {
		start = python.Int(0)
	}
	startIndex, err := python.Index(start)
	if err != nil {
		return nil, err
	}
	iter, err := python.Iter(iterable)
	if err != nil {
		return nil, err
	}

	return &Enumerate{Iterable: iter, Start: startIndex}, nil
}

// Enumerate iterator
func (e *Enumerate) M__iter__() (python.Object, error) {
	return &EnumerateIterator{
		Enumerate: *e,
		Index:     e.Start,
	}, nil
}

// EnumerateIterator iterator
func (ei *EnumerateIterator) M__iter__() (python.Object, error) {
	return ei, nil
}

// EnumerateIterator iterator next
func (ei *EnumerateIterator) M__next__() (python.Object, error) {
	value, err := python.Next(ei.Enumerate.Iterable)
	if err != nil {
		return nil, err
	}
	res := make(python.Tuple, 2)
	res[0] = ei.Index
	res[1] = value
	ei.Index += 1
	return res, nil
}

// Check interface is satisfied
var _ python.I__iter__ = (*Enumerate)(nil)
var _ python.I_iterator = (*EnumerateIterator)(nil)
