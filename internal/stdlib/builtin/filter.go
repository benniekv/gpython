// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/python"
)

// A python Filter object
type Filter struct {
	it  python.Object
	fun python.Object
}

var FilterType = python.NewTypeX("filter", `filter(function or None, iterable) --> filter object

Return an iterator yielding those items of iterable for which function(item)
is true. If function is None, return the items that are true.`,
	FilterTypeNew, nil)

// Type of this object
func (f *Filter) Type() *python.Type {
	return FilterType
}

// FilterTypeNew
func FilterTypeNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (res python.Object, err error) {
	var fun, seq python.Object
	var it python.Object
	err = python.UnpackTuple(args, kwargs, "filter", 2, 2, &fun, &seq)
	if err != nil {
		return nil, err
	}
	it, err = python.Iter(seq)
	if err != nil {
		return nil, err
	}
	return &Filter{it: it, fun: fun}, nil
}

func (f *Filter) M__iter__() (python.Object, error) {
	return f, nil
}

func (f *Filter) M__next__() (python.Object, error) {
	var ok bool
	for {
		item, err := python.Next(f.it)
		if err != nil {
			return nil, err
		}
		// if (lz->func == Py_None || lz->func == (PyObject *)&PyBool_Type)
		if _, _ok := f.fun.(python.Bool); _ok || f.fun == python.None {
			ok, err = python.ObjectIsTrue(item)
		} else {
			var good python.Object
			good, err = python.Call(f.fun, python.Tuple{item}, python.StringDict{})
			if err != nil {
				return nil, err
			}
			ok, err = python.ObjectIsTrue(good)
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
var _ python.I__iter__ = (*Filter)(nil)
var _ python.I__next__ = (*Filter)(nil)
