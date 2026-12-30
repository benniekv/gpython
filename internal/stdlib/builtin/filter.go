// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/py"
)

// A python Filter object
type Filter struct {
	it  py.Object
	fun py.Object
}

var FilterType = py.NewTypeX("filter", `filter(function or None, iterable) --> filter object

Return an iterator yielding those items of iterable for which function(item)
is true. If function is None, return the items that are true.`,
	FilterTypeNew, nil)

// Type of this object
func (f *Filter) Type() *py.Type {
	return FilterType
}

// FilterTypeNew
func FilterTypeNew(metatype *py.Type, args py.Tuple, kwargs py.StringDict) (res py.Object, err error) {
	var fun, seq py.Object
	var it py.Object
	err = py.UnpackTuple(args, kwargs, "filter", 2, 2, &fun, &seq)
	if err != nil {
		return nil, err
	}
	it, err = py.Iter(seq)
	if err != nil {
		return nil, err
	}
	return &Filter{it: it, fun: fun}, nil
}

func (f *Filter) M__iter__() (py.Object, error) {
	return f, nil
}

func (f *Filter) M__next__() (py.Object, error) {
	var ok bool
	for {
		item, err := py.Next(f.it)
		if err != nil {
			return nil, err
		}
		// if (lz->func == Py_None || lz->func == (PyObject *)&PyBool_Type)
		if _, _ok := f.fun.(py.Bool); _ok || f.fun == py.None {
			ok, err = py.ObjectIsTrue(item)
		} else {
			var good py.Object
			good, err = py.Call(f.fun, py.Tuple{item}, py.StringDict{})
			if err != nil {
				return nil, err
			}
			ok, err = py.ObjectIsTrue(good)
		}
		if ok {
			return item, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// Check interface is satisfied
var _ py.I__iter__ = (*Filter)(nil)
var _ py.I__next__ = (*Filter)(nil)
