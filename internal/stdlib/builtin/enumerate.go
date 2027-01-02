// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Enumerate object
type Enumerate struct {
	Iterable pytypes.Object
	Start    pytypes.Int
}

// A python Enumerate iterator
type EnumerateIterator struct {
	Enumerate
	Index pytypes.Int
}

var EnumerateType = pytypes.NewTypeX("enumerate", `enumerate(iterable, start=0)

Return an enumerate object.`,
	EnumerateNew, nil)

var EnumerateIteratorType = pytypes.NewType("enumerate_iterator", `enumerate_iterator object`)

// Type of this object
func (e *Enumerate) Type() *pytypes.Type {
	return EnumerateType
}

// Type of this object
func (ei *EnumerateIterator) Type() *pytypes.Type {
	return EnumerateIteratorType
}

// EnumerateTypeNew
// SMOKE-FIX: statistics.geometric_mean raised TypeError "enumerate() does not
// take keyword arguments" for enumerate(..., start=1); CPython accepts start
// as a keyword and rejects other keywords with the invalid-keyword message.
func EnumerateNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	var start pytypes.Object
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "enumerate() takes at most 2 arguments (%d given)", len(args))
	}
	if len(args) >= 1 {
		iterable = args[0]
	}
	if len(args) >= 2 {
		start = args[1]
	}
	for _, item := range kwargs.Items() {
		if item.Key != "start" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' is an invalid keyword argument for enumerate()", item.Key)
		}
		if len(args) >= 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "argument for enumerate() given by name ('start') and position (2)")
		}
		start = item.Value
	}
	if iterable == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "enumerate() missing required argument 'iterable' (pos 1)")
	}

	if start == nil {
		start = pytypes.Int(0)
	}
	startIndex, err := pytypes.Index(start)
	if err != nil {
		return nil, err
	}
	iter, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}

	return &Enumerate{Iterable: iter, Start: startIndex}, nil
}

// Enumerate iterator
func (e *Enumerate) M__iter__() (pytypes.Object, error) {
	return &EnumerateIterator{
		Enumerate: *e,
		Index:     e.Start,
	}, nil
}

// EnumerateIterator iterator
func (ei *EnumerateIterator) M__iter__() (pytypes.Object, error) {
	return ei, nil
}

// EnumerateIterator iterator next
func (ei *EnumerateIterator) M__next__() (pytypes.Object, error) {
	value, err := pytypes.Next(ei.Enumerate.Iterable)
	if err != nil {
		return nil, err
	}
	res := make(pytypes.Tuple, 2)
	res[0] = ei.Index
	res[1] = value
	ei.Index += 1
	return res, nil
}

// Check interface is satisfied
var _ pytypes.I__iter__ = (*Enumerate)(nil)
var _ pytypes.I_iterator = (*EnumerateIterator)(nil)
