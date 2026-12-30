// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// A python Zip object
type Zip struct {
	itTuple pytypes.Tuple
	size    int
}

// // A python ZipIterator iterator
// type ZipIterator struct {
// 	zip Zip
// }

var ZipType = pytypes.NewTypeX("zip", `zip(iter1 [,iter2 [...]]) --> zip object

Return a zip object whose .__next__() method returns a tuple where
the i-th element comes from the i-th iterable argument.  The .__next__()
method continues until the shortest iterable in the argument sequence
is exhausted and then it raises StopIteration.`,
	ZipTypeNew, nil)

// Type of this object
func (z *Zip) Type() *pytypes.Type {
	return ZipType
}

// ZipTypeNew
func ZipTypeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	tupleSize := len(args)
	itTuple := make(pytypes.Tuple, tupleSize)
	for i := 0; i < tupleSize; i++ {
		item := args[i]
		iter, err := pytypes.Iter(item)
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "zip argument #%d must support iteration", i+1)
		}
		itTuple[i] = iter
	}

	return &Zip{itTuple: itTuple, size: tupleSize}, nil
}

// Zip iterator
func (z *Zip) M__iter__() (pytypes.Object, error) {
	return z, nil
}

func (z *Zip) M__next__() (pytypes.Object, error) {
	result := make(pytypes.Tuple, z.size)
	for i := 0; i < z.size; i++ {
		value, err := pytypes.Next(z.itTuple[i])
		if err != nil {
			return nil, err
		}
		result[i] = value
	}
	return result, nil
}

// Check interface is satisfied
var _ pytypes.I__iter__ = (*Zip)(nil)
var _ pytypes.I__next__ = (*Zip)(nil)
