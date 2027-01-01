// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The reversed() builtin and its reverse iterators.
//
// CPython's reversed is a type object whose constructor returns either the
// result of the sequence's __reversed__ method or a reverse iterator over a
// sequence that has __len__ and __getitem__. The carried Lib/_collections_abc.py
// calls reversed([]) at import time (phase 55 prerequisite), so the builtin
// lives in internal/stdlib/builtin like the other iterator types.

package builtin

import (
	"github.com/go-python/gpython/internal/pyrange"
	"github.com/go-python/gpython/internal/pytypes"
)

// reversedDoc is CPython 3.15's reversed.__doc__.
const reversedDoc = `Return a reverse iterator over the values of the given sequence.`

// ReversedType is the builtin `reversed` type object.
var ReversedType = pytypes.NewTypeX("reversed", reversedDoc, reversedNew, nil)

// reverseIterator is the generic reverse iterator over a sequence with
// __len__ and __getitem__ (and the shared implementation for lists and
// dicts). Index starts at len-1 and decreases to -1.
type reverseIterator struct {
	seq pytypes.Object
	pos int
	// dictKeys is true for the dict reverse-key iterator, which reads the
	// key list captured at construction time.
	keys pytypes.Tuple
}

// reverseIteratorType is the generic reversed iterator type; the list and
// dict variants use CPython's names so type(r).__name__ matches 3.15.
var (
	reverseIteratorType      = pytypes.NewType("reversed", "reversed iterator")
	listReverseIteratorType  = pytypes.NewType("list_reverseiterator", "list_reverseiterator object")
	dictReverseKeyIterType   = pytypes.NewType("dict_reversekeyiterator", "dict_reversekeyiterator object")
	rangeReverseIteratorType = pytypes.NewType("range_iterator", "range_iterator object")
	tupleReverseIteratorType = pytypes.NewType("reversed", "tuple reverse iterator")
	strReverseIteratorType   = pytypes.NewType("reversed", "str reverse iterator")
	bytesReverseIteratorType = pytypes.NewType("reversed", "bytes reverse iterator")
)

// reversedNew implements reversed(sequence, /).
func reversedNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "reversed() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "reversed expected 1 argument, got %d", len(args))
	}
	return reversedObject(args[0])
}

// reversedObject returns seq.__reversed__() when present, otherwise a
// reverse iterator over seq.
func reversedObject(seq pytypes.Object) (pytypes.Object, error) {
	if rev, err := pytypes.GetAttrString(seq, "__reversed__"); err == nil {
		return pytypes.Call(rev, pytypes.Tuple{}, pytypes.StringDict{})
	} else if !pytypes.IsException(pytypes.AttributeError, err) {
		return nil, err
	}
	if d, ok := seq.(pytypes.StringDict); ok {
		items := d.Keys()
		keys := make(pytypes.Tuple, len(items))
		for i := range items {
			keys[i] = pytypes.String(items[len(items)-1-i])
		}
		return &reverseIterator{keys: keys, pos: len(keys)}, nil
	}
	lenAttr, err := pytypes.GetAttrString(seq, "__len__")
	if err != nil {
		return nil, reversedTypeError(seq)
	}
	lenObj, err := pytypes.Call(lenAttr, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	length, err := pytypes.Index(lenObj)
	if err != nil {
		return nil, err
	}
	if _, err := pytypes.GetAttrString(seq, "__getitem__"); err != nil {
		return nil, reversedTypeError(seq)
	}
	return &reverseIterator{seq: seq, pos: int(length) - 1}, nil
}

// reversedTypeError builds CPython 3.15's not-reversible TypeError.
func reversedTypeError(seq pytypes.Object) error {
	return pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object is not reversible", seq.Type().Name)
}

// Type of the reverse iterator, chosen to match CPython's type name.
func (r *reverseIterator) Type() *pytypes.Type {
	if r.keys != nil {
		return dictReverseKeyIterType
	}
	switch r.seq.(type) {
	case *pytypes.List:
		return listReverseIteratorType
	case pytypes.Tuple:
		return tupleReverseIteratorType
	case pytypes.String:
		return strReverseIteratorType
	case pytypes.Bytes, *pytypes.ByteArray:
		return bytesReverseIteratorType
	case *pyrange.Range:
		return rangeReverseIteratorType
	}
	return reverseIteratorType
}

// M__iter__ returns the iterator itself.
func (r *reverseIterator) M__iter__() (pytypes.Object, error) {
	return r, nil
}

// M__next__ yields the next item in reverse order or StopIteration.
func (r *reverseIterator) M__next__() (pytypes.Object, error) {
	if r.keys != nil {
		if r.pos <= 0 {
			return nil, pytypes.StopIteration
		}
		r.pos--
		return r.keys[r.pos], nil
	}
	if r.pos < 0 {
		return nil, pytypes.StopIteration
	}
	item, err := pytypes.GetItem(r.seq, pytypes.Int(r.pos))
	if err != nil {
		if pytypes.IsException(pytypes.IndexError, err) {
			return nil, pytypes.StopIteration
		}
		return nil, err
	}
	r.pos--
	return item, nil
}

// Interface checks for the reverse iterator.
var (
	_ pytypes.I__iter__ = (*reverseIterator)(nil)
	_ pytypes.I__next__ = (*reverseIterator)(nil)
)
