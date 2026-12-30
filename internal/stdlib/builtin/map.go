// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/python"
)

// A python Map object
type Map struct {
	iters python.Tuple
	fun   python.Object
}

var MapType = python.NewTypeX("filter", `map(func, *iterables) --> map object

Make an iterator that computes the function using arguments from
each of the iterables.  Stops when the shortest iterable is exhausted.`,
	MapTypeNew, nil)

// Type of this object
func (m *Map) Type() *python.Type {
	return FilterType
}

// MapType
func MapTypeNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (res python.Object, err error) {
	numargs := len(args)
	if numargs < 2 {
		return nil, python.ExceptionNewf(python.TypeError, "map() must have at least two arguments.")
	}
	iters := make(python.Tuple, numargs-1)
	for i := 1; i < numargs; i++ {
		iters[i-1], err = python.Iter(args[i])
		if err != nil {
			return nil, err
		}
	}
	return &Map{iters: iters, fun: args[0]}, nil
}

func (m *Map) M__iter__() (python.Object, error) {
	return m, nil
}

func (m *Map) M__next__() (python.Object, error) {
	numargs := len(m.iters)
	argtuple := make(python.Tuple, numargs)

	for i := 0; i < numargs; i++ {
		val, err := python.Next(m.iters[i])
		if err != nil {
			return nil, err
		}
		argtuple[i] = val
	}
	return python.Call(m.fun, argtuple, python.StringDict{})
}

// Check interface is satisfied
var _ python.I__iter__ = (*Map)(nil)
var _ python.I__next__ = (*Map)(nil)
