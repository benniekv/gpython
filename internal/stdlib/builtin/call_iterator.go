// Copyright 2019 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// CallIterator objects

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python CallIterator object
type CallIterator struct {
	callable pytypes.Object
	sentinel pytypes.Object
}

var CallIteratorType = pytypes.NewType("callable_iterator", "callable_iterator type")

// Type of this object
func (o *CallIterator) Type() *pytypes.Type {
	return CallIteratorType
}

func (cit *CallIterator) M__iter__() (pytypes.Object, error) {
	return cit, nil
}

// Get next one from the iteration
func (cit *CallIterator) M__next__() (pytypes.Object, error) {
	value, err := pytypes.Call(cit.callable, nil, pytypes.StringDict{})

	if err != nil {
		return nil, err
	}

	if value == cit.sentinel {
		return nil, pytypes.StopIteration
	}

	return value, nil
}

// Define a new CallIterator
func NewCallIterator(callable pytypes.Object, sentinel pytypes.Object) *CallIterator {
	c := &CallIterator{
		callable: callable,
		sentinel: sentinel,
	}
	return c
}

// Check interface is satisfied
var _ pytypes.I_iterator = (*CallIterator)(nil)
