// Copyright 2019 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// CallIterator objects

package builtin

import (
	"github.com/go-python/gpython/internal/python"
)

// A python CallIterator object
type CallIterator struct {
	callable python.Object
	sentinel python.Object
}

var CallIteratorType = python.NewType("callable_iterator", "callable_iterator type")

// Type of this object
func (o *CallIterator) Type() *python.Type {
	return CallIteratorType
}

func (cit *CallIterator) M__iter__() (python.Object, error) {
	return cit, nil
}

// Get next one from the iteration
func (cit *CallIterator) M__next__() (python.Object, error) {
	value, err := python.Call(cit.callable, nil, python.StringDict{})

	if err != nil {
		return nil, err
	}

	if value == cit.sentinel {
		return nil, python.StopIteration
	}

	return value, nil
}

// Define a new CallIterator
func NewCallIterator(callable python.Object, sentinel python.Object) *CallIterator {
	c := &CallIterator{
		callable: callable,
		sentinel: sentinel,
	}
	return c
}

// Check interface is satisfied
var _ python.I_iterator = (*CallIterator)(nil)
