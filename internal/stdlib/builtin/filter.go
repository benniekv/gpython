// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Filter object
type Filter struct {
	it  pytypes.Object
	fun pytypes.Object
}

var FilterType = pytypes.NewTypeX("filter", `filter(function or None, iterable) --> filter object

Return an iterator yielding those items of iterable for which function(item)
is true. If function is None, return the items that are true.`,
	FilterTypeNew, nil)

// Type of this object
func (f *Filter) Type() *pytypes.Type {
	return FilterType
}

// FilterTypeNew
func FilterTypeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (res pytypes.Object, err error) {
	var fun, seq pytypes.Object
	var it pytypes.Object
	err = pytypes.UnpackTuple(args, kwargs, "filter", 2, 2, &fun, &seq)
	if err != nil {
		return nil, err
	}
	it, err = pytypes.Iter(seq)
	if err != nil {
		return nil, err
	}
	return &Filter{it: it, fun: fun}, nil
}

func (f *Filter) M__iter__() (pytypes.Object, error) {
	return f, nil
}

func (f *Filter) M__next__() (pytypes.Object, error) {
	var ok bool
	for {
		item, err := pytypes.Next(f.it)
		if err != nil {
			return nil, err
		}
		// if (lz->func == Py_None || lz->func == (PyObject *)&PyBool_Type)
		if _, _ok := f.fun.(pytypes.Bool); _ok || f.fun == pytypes.None {
			ok, err = pytypes.ObjectIsTrue(item)
		} else {
			var good pytypes.Object
			good, err = pytypes.Call(f.fun, pytypes.Tuple{item}, pytypes.StringDict{})
			if err != nil {
				return nil, err
			}
			ok, err = pytypes.ObjectIsTrue(good)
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
var _ pytypes.I__iter__ = (*Filter)(nil)
var _ pytypes.I__next__ = (*Filter)(nil)
