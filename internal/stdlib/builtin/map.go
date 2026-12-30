// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/py"
)

// A python Map object
type Map struct {
	iters py.Tuple
	fun   py.Object
}

var MapType = py.NewTypeX("filter", `map(func, *iterables) --> map object

Make an iterator that computes the function using arguments from
each of the iterables.  Stops when the shortest iterable is exhausted.`,
	MapTypeNew, nil)

// Type of this object
func (m *Map) Type() *py.Type {
	return FilterType
}

// MapType
func MapTypeNew(metatype *py.Type, args py.Tuple, kwargs py.StringDict) (res py.Object, err error) {
	numargs := len(args)
	if numargs < 2 {
		return nil, py.ExceptionNewf(py.TypeError, "map() must have at least two arguments.")
	}
	iters := make(py.Tuple, numargs-1)
	for i := 1; i < numargs; i++ {
		iters[i-1], err = py.Iter(args[i])
		if err != nil {
			return nil, err
		}
	}
	return &Map{iters: iters, fun: args[0]}, nil
}

func (m *Map) M__iter__() (py.Object, error) {
	return m, nil
}

func (m *Map) M__next__() (py.Object, error) {
	numargs := len(m.iters)
	argtuple := make(py.Tuple, numargs)

	for i := 0; i < numargs; i++ {
		val, err := py.Next(m.iters[i])
		if err != nil {
			return nil, err
		}
		argtuple[i] = val
	}
	return py.Call(m.fun, argtuple, py.StringDict{})
}

// Check interface is satisfied
var _ py.I__iter__ = (*Map)(nil)
var _ py.I__next__ = (*Map)(nil)
