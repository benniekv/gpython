// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/python"
)

// A python Zip object
type Zip struct {
	itTuple python.Tuple
	size    int
}

// // A python ZipIterator iterator
// type ZipIterator struct {
// 	zip Zip
// }

var ZipType = python.NewTypeX("zip", `zip(iter1 [,iter2 [...]]) --> zip object

Return a zip object whose .__next__() method returns a tuple where
the i-th element comes from the i-th iterable argument.  The .__next__()
method continues until the shortest iterable in the argument sequence
is exhausted and then it raises StopIteration.`,
	ZipTypeNew, nil)

// Type of this object
func (z *Zip) Type() *python.Type {
	return ZipType
}

// ZipTypeNew
func ZipTypeNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	tupleSize := len(args)
	itTuple := make(python.Tuple, tupleSize)
	for i := 0; i < tupleSize; i++ {
		item := args[i]
		iter, err := python.Iter(item)
		if err != nil {
			return nil, python.ExceptionNewf(python.TypeError, "zip argument #%d must support iteration", i+1)
		}
		itTuple[i] = iter
	}

	return &Zip{itTuple: itTuple, size: tupleSize}, nil
}

// Zip iterator
func (z *Zip) M__iter__() (python.Object, error) {
	return z, nil
}

func (z *Zip) M__next__() (python.Object, error) {
	result := make(python.Tuple, z.size)
	for i := 0; i < z.size; i++ {
		value, err := python.Next(z.itTuple[i])
		if err != nil {
			return nil, err
		}
		result[i] = value
	}
	return result, nil
}

// Check interface is satisfied
var _ python.I__iter__ = (*Zip)(nil)
var _ python.I__next__ = (*Zip)(nil)
