// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The bytearray builtin type (Gap 4 prerequisite pulled forward for phase 54).
//
// The minimum needed by the carried Lib/re/_compiler.py and
// Lib/_collections_abc.py: construction, indexing and slicing, in-place
// append, find, iteration and take_bytes. Recorded deviation from CPython
// 3.15: iteration is the generic iterator over a tuple of ints, so
// type(iter(bytearray())) reports the generic iterator type rather than
// bytearray_iterator.

package pytypes

import (
	"bytes"
)

// ByteArrayType is the bytearray builtin type.
var ByteArrayType = NewTypeX("bytearray",
	"bytearray(iterable_of_ints) -> bytearray\nbytearray(string, encoding[, errors]) -> bytearray\nbytearray(bytes_or_buffer) -> mutable copy of bytes_or_buffer\nbytearray(int) -> bytes array of size given by the parameter initialized with null bytes\nbytearray() -> empty bytes array\n\nConstruct a mutable bytearray object from:\n  - an iterable yielding integers in range(256)\n  - a text string encoded using the specified encoding\n  - a bytes or a buffer object\n  - any object implementing the buffer API.\n  - an integer",
	ByteArrayNew, nil)

// ByteArray is a mutable sequence of bytes.
type ByteArray struct {
	data []byte
}

// Type returns the Python type object.
func (a *ByteArray) Type() *Type {
	return ByteArrayType
}

// SreBuffer returns the underlying bytes so the _sre engine can match a
// bytearray subject the way CPython's buffer protocol accepts it.
func (a *ByteArray) SreBuffer() []byte {
	return a.data
}

// byteArrayIndex converts a Python integer-like object to a Go int with
// CPython's TypeError for a value that has no __index__.
func byteArrayIndex(obj Object) (int, error) {
	switch v := obj.(type) {
	case Int:
		return int(v), nil
	case Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	}
	if _, ok := obj.(I__index__); ok {
		return IndexInt(obj)
	}
	return 0, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// byteArrayData extracts a byte slice from a bytes-like object (bytes or
// bytearray).
func byteArrayData(obj Object) ([]byte, bool) {
	switch v := obj.(type) {
	case Bytes:
		return []byte(v), true
	case *ByteArray:
		return v.data, true
	}
	return nil, false
}

// ByteArrayNew implements the bytearray constructor.
func ByteArrayNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var src, encObj, errObj Object
	if err := ParseTupleAndKeywords(args, kwargs, "|OOO:bytearray",
		[]string{"source", "encoding", "errors"}, &src, &encObj, &errObj); err != nil {
		return nil, err
	}
	if src == nil {
		if encObj != nil || errObj != nil {
			return nil, ExceptionNewf(TypeError, "encoding or errors without sequence argument")
		}
		return &ByteArray{data: []byte{}}, nil
	}
	if s, ok := src.(String); ok {
		if encObj == nil {
			return nil, ExceptionNewf(TypeError, "string argument without an encoding")
		}
		encArgs := Tuple{encObj}
		if errObj != nil {
			encArgs = Tuple{encObj, errObj}
		}
		encoded, err := StringEncodeWithContext(nil, s, encArgs, StringDict{})
		if err != nil {
			return nil, err
		}
		b, ok := encoded.(Bytes)
		if !ok {
			return nil, ExceptionNewf(TypeError, "encoder did not return bytes")
		}
		return &ByteArray{data: append([]byte(nil), b...)}, nil
	}
	if _, isInt := src.(Int); isInt {
		n, err := MakeGoInt(src)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, ExceptionNewf(ValueError, "negative count")
		}
		return &ByteArray{data: make([]byte, n)}, nil
	}
	if data, ok := byteArrayData(src); ok {
		return &ByteArray{data: append([]byte(nil), data...)}, nil
	}
	// Any other iterable of ints in 0..255.
	out := &ByteArray{data: []byte{}}
	var loopErr error
	iterErr := Iterate(src, func(item Object) bool {
		value, err := byteArrayIndex(item)
		if err != nil {
			loopErr = err
			return true
		}
		if value < 0 || value >= 256 {
			loopErr = ExceptionNewf(ValueError, "byte must be in range(0, 256)")
			return true
		}
		out.data = append(out.data, byte(value))
		return false
	})
	if iterErr != nil {
		return nil, iterErr
	}
	if loopErr != nil {
		return nil, loopErr
	}
	return out, nil
}

// M__len__ returns the number of bytes.
func (a *ByteArray) M__len__() (Object, error) {
	return Int(len(a.data)), nil
}

// M__getitem__ returns the byte at an index or a copied bytearray slice.
func (a *ByteArray) M__getitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, _, step, slicelength, err := slice.GetIndices(len(a.data))
		if err != nil {
			return nil, err
		}
		out := make([]byte, slicelength)
		for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
			out[j] = a.data[i]
		}
		return &ByteArray{data: out}, nil
	}
	i, err := IndexIntCheck(key, len(a.data))
	if err != nil {
		return nil, err
	}
	return Int(a.data[i]), nil
}

// M__setitem__ updates a byte or slice of the bytearray.
func (a *ByteArray) M__setitem__(key, value Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, slicelength, err := slice.GetIndices(len(a.data))
		if err != nil {
			return nil, err
		}
		var repl []byte
		if data, ok := byteArrayData(value); ok {
			repl = data
		} else {
			var loopErr error
			iterErr := Iterate(value, func(item Object) bool {
				v, err := byteArrayIndex(item)
				if err != nil {
					loopErr = err
					return true
				}
				if v < 0 || v >= 256 {
					loopErr = ExceptionNewf(ValueError, "byte must be in range(0, 256)")
					return true
				}
				repl = append(repl, byte(v))
				return false
			})
			if iterErr != nil {
				return nil, iterErr
			}
			if loopErr != nil {
				return nil, loopErr
			}
		}
		if step != 1 {
			if len(repl) != slicelength {
				return nil, ExceptionNewf(ValueError,
					"attempt to assign bytes of size %d to extended slice of size %d", len(repl), slicelength)
			}
			for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
				a.data[i] = repl[j]
			}
			return None, nil
		}
		if stop < start {
			stop = start
		}
		// SMOKE-FIX: hashlib.file_digest on a binary reading-mode object
		// produced the sha256 of zero bytes while probing phase 60: the
		// carried Lib/hashlib.py creates memoryview(buf) and writes into buf
		// with buf[:n] = data, and replacing the backing slice detached the
		// view. When the length is unchanged, copy in place so existing
		// memoryviews observe the write, as CPython's bytearray does. A
		// length-changing assignment still allocates a new slice; CPython
		// raises BufferError for an exported buffer there, which stays
		// unmodelled.
		if len(repl) == stop-start {
			copy(a.data[start:stop], repl)
			return None, nil
		}
		out := make([]byte, 0, len(a.data)-(stop-start)+len(repl))
		out = append(out, a.data[:start]...)
		out = append(out, repl...)
		out = append(out, a.data[stop:]...)
		a.data = out
		return None, nil
	}
	i, err := IndexIntCheck(key, len(a.data))
	if err != nil {
		return nil, err
	}
	v, err := byteArrayIndex(value)
	if err != nil {
		return nil, err
	}
	if v < 0 || v >= 256 {
		return nil, ExceptionNewf(ValueError, "byte must be in range(0, 256)")
	}
	a.data[i] = byte(v)
	return None, nil
}

// M__iter__ returns an iterator over the byte values.
func (a *ByteArray) M__iter__() (Object, error) {
	items := make(Tuple, len(a.data))
	for i, b := range a.data {
		items[i] = Int(b)
	}
	return NewIterator(items), nil
}

// M__repr__ returns bytearray(b'...').
func (a *ByteArray) M__repr__() (Object, error) {
	inner, err := Bytes(a.data).M__repr__()
	if err != nil {
		return nil, err
	}
	return String("bytearray(" + string(inner.(String)) + ")"), nil
}

// M__str__ returns the same text as M__repr__.
func (a *ByteArray) M__str__() (Object, error) {
	return a.M__repr__()
}

// M__bytes__ returns an immutable bytes copy.
func (a *ByteArray) M__bytes__() (Object, error) {
	return Bytes(append([]byte(nil), a.data...)), nil
}

// M__eq__ compares bytearray contents with a bytearray or bytes.
func (a *ByteArray) M__eq__(other Object) (Object, error) {
	if data, ok := byteArrayData(other); ok {
		return NewBool(bytes.Equal(a.data, data)), nil
	}
	return NotImplemented, nil
}

// M__ne__ is the negation of M__eq__.
func (a *ByteArray) M__ne__(other Object) (Object, error) {
	if data, ok := byteArrayData(other); ok {
		return NewBool(!bytes.Equal(a.data, data)), nil
	}
	return NotImplemented, nil
}

// M__add__ concatenates a bytearray with a bytes-like object.
func (a *ByteArray) M__add__(other Object) (Object, error) {
	data, ok := byteArrayData(other)
	if !ok {
		return NotImplemented, nil
	}
	out := make([]byte, 0, len(a.data)+len(data))
	out = append(out, a.data...)
	out = append(out, data...)
	return &ByteArray{data: out}, nil
}

// M__iadd__ appends a bytes-like object in place.
func (a *ByteArray) M__iadd__(other Object) (Object, error) {
	data, ok := byteArrayData(other)
	if !ok {
		return NotImplemented, nil
	}
	a.data = append(a.data, data...)
	return a, nil
}

// M__contains__ tests membership of an int byte value or a bytes-like slice.
func (a *ByteArray) M__contains__(other Object) (Object, error) {
	switch v := other.(type) {
	case Int:
		if v < 0 || v > 255 {
			return nil, ExceptionNewf(ValueError, "byte must be in range(0, 256)")
		}
		return NewBool(bytes.IndexByte(a.data, byte(v)) >= 0), nil
	}
	data, ok := byteArrayData(other)
	if !ok {
		return nil, ExceptionNewf(TypeError,
			"a bytes-like object is required, not '%s'", other.Type().Name)
	}
	if len(data) == 0 {
		return True, nil
	}
	return NewBool(bytes.Contains(a.data, data)), nil
}

// find implements bytearray.find(sub[, start[, end]]) for int or bytes-like
// sub. It is used by re._compiler's charset optimizer.
func byteArrayFind(self Object, args Tuple, kwargs StringDict) (Object, error) {
	a := self.(*ByteArray)
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "bytearray.find() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 3 {
		return nil, ExceptionNewf(TypeError, "find() takes between 1 and 3 arguments (%d given)", len(args))
	}
	var sub []byte
	switch v := args[0].(type) {
	case Int:
		if v < 0 || v > 255 {
			return nil, ExceptionNewf(ValueError, "byte must be in range(0, 256)")
		}
		sub = []byte{byte(v)}
	default:
		data, ok := byteArrayData(args[0])
		if !ok {
			return nil, ExceptionNewf(TypeError,
				"argument should be integer or bytes-like object, not '%s'", args[0].Type().Name)
		}
		sub = data
	}
	start := 0
	end := len(a.data)
	if len(args) >= 2 {
		v, err := byteArrayIndex(args[1])
		if err != nil {
			return nil, err
		}
		start = v
	}
	if len(args) >= 3 {
		v, err := byteArrayIndex(args[2])
		if err != nil {
			return nil, err
		}
		end = v
	}
	if start < 0 {
		start += len(a.data)
		if start < 0 {
			start = 0
		}
	}
	if start > len(a.data) {
		start = len(a.data)
	}
	if end < 0 {
		end += len(a.data)
		if end < 0 {
			end = 0
		}
	}
	if end > len(a.data) {
		end = len(a.data)
	}
	if start > end {
		return Int(-1), nil
	}
	idx := bytes.Index(a.data[start:end], sub)
	if idx < 0 {
		return Int(-1), nil
	}
	return Int(start + idx), nil
}

// take_bytes returns an immutable bytes copy of the contents (a CPython 3.15
// bytearray method used by re._compiler to get a hashable charmap).
func byteArrayTakeBytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	a := self.(*ByteArray)
	if err := UnpackTuple(args, kwargs, "take_bytes", 0, 0); err != nil {
		return nil, err
	}
	return Bytes(append([]byte(nil), a.data...)), nil
}

// append appends one int byte to the bytearray.
func byteArrayAppend(self Object, args Tuple, kwargs StringDict) (Object, error) {
	a := self.(*ByteArray)
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "bytearray.append() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "append() takes exactly one argument (%d given)", len(args))
	}
	v, err := byteArrayIndex(args[0])
	if err != nil {
		return nil, err
	}
	if v < 0 || v >= 256 {
		return nil, ExceptionNewf(ValueError, "byte must be in range(0, 256)")
	}
	a.data = append(a.data, byte(v))
	return None, nil
}

// init registers the bytearray methods.
func init() {
	ByteArrayType.Dict.Set("find", MustNewMethod("find", byteArrayFind, 0,
		"Return the lowest index in the data where subsequence sub is found."))
	ByteArrayType.Dict.Set("take_bytes", MustNewMethod("take_bytes", byteArrayTakeBytes, 0,
		"Return an immutable bytes copy of the bytearray."))
	ByteArrayType.Dict.Set("append", MustNewMethod("append", byteArrayAppend, 0,
		"Append a byte to the bytearray."))
}

var (
	_ Object        = (*ByteArray)(nil)
	_ I__len__      = (*ByteArray)(nil)
	_ I__getitem__  = (*ByteArray)(nil)
	_ I__setitem__  = (*ByteArray)(nil)
	_ I__iter__     = (*ByteArray)(nil)
	_ I__repr__     = (*ByteArray)(nil)
	_ I__eq__       = (*ByteArray)(nil)
	_ I__ne__       = (*ByteArray)(nil)
	_ I__add__      = (*ByteArray)(nil)
	_ I__iadd__     = (*ByteArray)(nil)
	_ I__contains__ = (*ByteArray)(nil)
	_ I__bytes__    = (*ByteArray)(nil)
)
