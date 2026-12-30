// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Map object
type Map struct {
	iters pytypes.Tuple
	fun   pytypes.Object
}

var MapType = pytypes.NewTypeX("filter", `map(func, *iterables) --> map object

Make an iterator that computes the function using arguments from
each of the iterables.  Stops when the shortest iterable is exhausted.`,
	MapTypeNew, nil)

// Type of this object
func (m *Map) Type() *pytypes.Type {
	return FilterType
}

// MapType
func MapTypeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (res pytypes.Object, err error) {
	numargs := len(args)
	if numargs < 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "map() must have at least two arguments.")
	}
	iters := make(pytypes.Tuple, numargs-1)
	for i := 1; i < numargs; i++ {
		iters[i-1], err = pytypes.Iter(args[i])
		if err != nil {
			return nil, err
		}
	}
	return &Map{iters: iters, fun: args[0]}, nil
}

func (m *Map) M__iter__() (pytypes.Object, error) {
	return m, nil
}

func (m *Map) M__next__() (pytypes.Object, error) {
	numargs := len(m.iters)
	argtuple := make(pytypes.Tuple, numargs)

	for i := 0; i < numargs; i++ {
		val, err := pytypes.Next(m.iters[i])
		if err != nil {
			return nil, err
		}
		argtuple[i] = val
	}
	return pytypes.Call(m.fun, argtuple, pytypes.StringDict{})
}

// Check interface is satisfied
var _ pytypes.I__iter__ = (*Map)(nil)
var _ pytypes.I__next__ = (*Map)(nil)
