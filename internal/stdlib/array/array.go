// Copyright 2023 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package array provides the implementation of the python's 'array' module.
package array

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// FIXME(sbinet): consider creating an "array handler" type for each of the typecodes
// and make the handler a field of the "array" type.
// or make "array" an interface ?

// array provides efficient manipulation of C-arrays (as Go slices).
type array struct {
	descr byte // typecode of elements
	esize int  // element size in bytes
	data  any

	append func(v pytypes.Object) (pytypes.Object, error)
	extend func(seq pytypes.Object) (pytypes.Object, error)
}

// Type of this StringDict object
func (*array) Type() *pytypes.Type {
	return ArrayType
}

var (
	_ pytypes.Object       = (*array)(nil)
	_ pytypes.I__getitem__ = (*array)(nil)
	_ pytypes.I__setitem__ = (*array)(nil)
	_ pytypes.I__len__     = (*array)(nil)
	_ pytypes.I__repr__    = (*array)(nil)
	_ pytypes.I__str__     = (*array)(nil)
)

var (
	typecodes = pytypes.String("bBuhHiIlLqQfd")
	ArrayType = pytypes.ObjectType.NewType("array.array", array_doc, array_new, nil)

	descr2esize = map[byte]int{
		'b': 1,
		'B': 1,
		'u': 2,
		'h': 2,
		'H': 2,
		'i': 2,
		'I': 2,
		'l': 8,
		'L': 8,
		'q': 8,
		'Q': 8,
		'f': 4,
		'd': 8,
	}
)

func init() {
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "array",
			Doc: "This module defines an object type which can efficiently represent\n" +
				"an array of basic values: characters, integers, floating point\n" +
				"numbers.  Arrays are sequence types and behave very much like lists,\n" +
				"except that the type of objects stored in them is constrained.\n",
		},
		Methods: []*pytypes.Method{},
		Globals: pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "typecodes", Value: typecodes}, pytypes.DictItem{Key: "array", Value: ArrayType}, pytypes.DictItem{Key: "ArrayType", Value: ArrayType}),
	})

	ArrayType.Dict.Set("itemsize", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			arr := self.(*array)
			return pytypes.Int(arr.esize), nil
		},
		Doc: "the size, in bytes, of one array item",
	})

	ArrayType.Dict.Set("typecode", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			arr := self.(*array)
			return pytypes.String(arr.descr), nil
		},
		Doc: "the typecode character used to create the array",
	})

	ArrayType.Dict.Set("append", pytypes.MustNewMethod("append", array_append, 0, array_append_doc))
	ArrayType.Dict.Set("extend", pytypes.MustNewMethod("extend", array_extend, 0, array_extend_doc))
}

const array_doc = `array(typecode [, initializer]) -> array

Return a new array whose items are restricted by typecode, and
initialized from the optional initializer value, which must be a list,
string or iterable over elements of the appropriate type.

Arrays represent basic values and behave very much like lists, except
the type of objects stored in them is constrained. The type is specified
at object creation time by using a type code, which is a single character.
The following type codes are defined:

    Type code   C Type             Minimum size in bytes
    'b'         signed integer     1
    'B'         unsigned integer   1
    'u'         Unicode character  2 (see note)
    'h'         signed integer     2
    'H'         unsigned integer   2
    'i'         signed integer     2
    'I'         unsigned integer   2
    'l'         signed integer     4
    'L'         unsigned integer   4
    'q'         signed integer     8 (see note)
    'Q'         unsigned integer   8 (see note)
    'f'         floating point     4
    'd'         floating point     8

NOTE: The 'u' typecode corresponds to Python's unicode character. On
narrow builds this is 2-bytes on wide builds this is 4-bytes.

NOTE: The 'q' and 'Q' type codes are only available if the platform
C compiler used to build Python supports 'long long', or, on Windows,
'__int64'.

Methods:

append() -- append a new item to the end of the array
buffer_info() -- return information giving the current memory info
byteswap() -- byteswap all the items of the array
count() -- return number of occurrences of an object
extend() -- extend array by appending multiple elements from an iterable
fromfile() -- read items from a file object
fromlist() -- append items from the list
frombytes() -- append items from the string
index() -- return index of first occurrence of an object
insert() -- insert a new item into the array at a provided position
pop() -- remove and return item (default last)
remove() -- remove first occurrence of an object
reverse() -- reverse the order of the items in the array
tofile() -- write all items to a file object
tolist() -- return the array converted to an ordinary list
tobytes() -- return the array converted to a string

Attributes:

typecode -- the typecode character used to create the array
itemsize -- the length in bytes of one array item

`

func array_new(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	switch n := len(args); n {
	case 0:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array() takes at least 1 argument (0 given)")
	case 1, 2:
		// ok
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array() takes at most 2 arguments (%d given)", n)
	}

	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array.array() takes no keyword arguments")
	}

	descr, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array() argument 1 must be a unicode character, not %s", args[0].Type().Name)
	}

	if len(descr) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array() argument 1 must be a unicode character, not str")
	}

	if !strings.ContainsAny(string(descr), string(typecodes)) {
		ts := new(strings.Builder)
		for i, v := range typecodes {
			if i > 0 {
				switch {
				case i == len(typecodes)-1:
					ts.WriteString(" or ")
				default:
					ts.WriteString(", ")
				}
			}
			ts.WriteString(string(v))
		}
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "bad typecode (must be %s)", ts)
	}

	arr := &array{
		descr: descr[0],
		esize: descr2esize[descr[0]],
	}

	switch descr[0] {
	case 'u':
		var data []rune
		arr.data = data
		arr.append = arr.appendRune
		arr.extend = arr.extendRune
	case 'b':
		var data []int8
		arr.data = data
		arr.append = arr.appendI8
		arr.extend = arr.extendI8
	case 'h':
		var data []int16
		arr.data = data
		arr.append = arr.appendI16
		arr.extend = arr.extendI16
	case 'i':
		var data []int32
		arr.data = data
		arr.append = arr.appendI32
		arr.extend = arr.extendI32
	case 'l', 'q':
		var data []int64
		arr.data = data
		arr.append = arr.appendI64
		arr.extend = arr.extendI64
	case 'B':
		var data []uint8
		arr.data = data
		arr.append = arr.appendU8
		arr.extend = arr.extendU8
	case 'H':
		var data []uint16
		arr.data = data
		arr.append = arr.appendU16
		arr.extend = arr.extendU16
	case 'I':
		var data []uint32
		arr.data = data
		arr.append = arr.appendU32
		arr.extend = arr.extendU32
	case 'L', 'Q':
		var data []uint64
		arr.data = data
		arr.append = arr.appendU64
		arr.extend = arr.extendU64
	case 'f':
		var data []float32
		arr.data = data
		arr.append = arr.appendF32
		arr.extend = arr.extendF32
	case 'd':
		var data []float64
		arr.data = data
		arr.append = arr.appendF64
		arr.extend = arr.extendF64
	}

	if len(args) == 2 {
		_, err := arr.extend(args[1])
		if err != nil {
			return nil, err
		}
	}

	return arr, nil
}

const array_append_doc = `Append new value v to the end of the array.`

func array_append(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	arr, ok := self.(*array)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected an array, got '%s'", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array.append() takes exactly one argument (%d given)", len(args))
	}

	return arr.append(args[0])
}

const array_extend_doc = `Append items to the end of the array.`

func array_extend(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	arr, ok := self.(*array)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected an array, got '%s'", self.Type().Name)
	}
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "extend() takes exactly 1 positional argument (%d given)", len(args))
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "extend() takes at most 1 argument (%d given)", len(args))
	}

	return arr.extend(args[0])
}

func (arr *array) M__repr__() (pytypes.Object, error) {
	o := new(strings.Builder)
	o.WriteString("array('" + string(arr.descr) + "'")
	if data := reflect.ValueOf(arr.data); arr.data != nil && data.Len() > 0 {
		switch arr.descr {
		case 'u':
			o.WriteString(", '")
			o.WriteString(string(arr.data.([]rune)))
			o.WriteString("'")
		default:
			o.WriteString(", [")
			for i := 0; i < data.Len(); i++ {
				if i > 0 {
					o.WriteString(", ")
				}
				// FIXME(sbinet): we don't get exactly the same display wrt CPython for float32
				fmt.Fprintf(o, "%v", data.Index(i))
			}
			o.WriteString("]")
		}
	}
	o.WriteString(")")
	return pytypes.String(o.String()), nil
}

func (arr *array) M__str__() (pytypes.Object, error) {
	return arr.M__repr__()
}

func (arr *array) M__len__() (pytypes.Object, error) {
	if arr.data == nil {
		return pytypes.Int(0), nil
	}
	sli := reflect.ValueOf(arr.data)
	return pytypes.Int(sli.Len()), nil
}

func (arr *array) M__getitem__(k pytypes.Object) (pytypes.Object, error) {
	switch k := k.(type) {
	case pytypes.Int:
		var (
			sli = reflect.ValueOf(arr.data)
			i   = int(k)
		)
		if i < 0 {
			i = sli.Len() + i
		}
		if i < 0 || sli.Len() <= i {
			return nil, pytypes.ExceptionNewf(pytypes.IndexError, "array index out of range")
		}
		switch arr.descr {
		case 'b', 'h', 'i', 'l', 'q':
			return pytypes.Int(sli.Index(i).Int()), nil
		case 'B', 'H', 'I', 'L', 'Q':
			return pytypes.Int(sli.Index(i).Uint()), nil
		case 'u':
			return pytypes.String([]rune{rune(sli.Index(i).Int())}), nil
		case 'f', 'd':
			return pytypes.Float(sli.Index(i).Float()), nil
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "bad array typecode %s", string(arr.descr))
		}
	case *pytypes.Slice:
		return nil, pytypes.NotImplementedError
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array indices must be integers")
	}
}

func (arr *array) M__setitem__(k, v pytypes.Object) (pytypes.Object, error) {
	switch k := k.(type) {
	case pytypes.Int:
		var (
			sli = reflect.ValueOf(arr.data)
			i   = int(k)
		)
		if i < 0 {
			i = sli.Len() + i
		}
		if i < 0 || sli.Len() <= i {
			return nil, pytypes.ExceptionNewf(pytypes.IndexError, "array index out of range")
		}
		switch arr.descr {
		case 'b', 'h', 'i', 'l', 'q':
			vv, ok := v.(pytypes.Int)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
			}
			sli.Index(i).SetInt(int64(vv))
		case 'B', 'H', 'I', 'L', 'Q':
			vv, ok := v.(pytypes.Int)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
			}
			sli.Index(i).SetUint(uint64(vv))
		case 'u':
			vv, ok := v.(pytypes.Int)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array item must be unicode character")
			}
			sli.Index(i).SetInt(int64(vv))
		case 'f', 'd':
			var vv float64
			switch v := v.(type) {
			case pytypes.Int:
				vv = float64(v)
			case pytypes.Float:
				vv = float64(v)
			default:
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "must be real number, not %s", v.Type().Name)
			}
			sli.Index(i).SetFloat(vv)
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "bad array typecode %s", string(arr.descr))
		}
		return pytypes.None, nil
	case *pytypes.Slice:
		return nil, pytypes.NotImplementedError
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array indices must be integers")
	}
}

func (arr *array) appendRune(v pytypes.Object) (pytypes.Object, error) {
	str, ok := v.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "array item must be unicode character")
	}

	arr.data = append(arr.data.([]rune), []rune(str)...)
	return pytypes.None, nil
}

func (arr *array) appendI8(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]int8), int8(vv))
	return pytypes.None, nil
}

func (arr *array) appendI16(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]int16), int16(vv))
	return pytypes.None, nil
}

func (arr *array) appendI32(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]int32), int32(vv))
	return pytypes.None, nil
}

func (arr *array) appendI64(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]int64), int64(vv))
	return pytypes.None, nil
}

func (arr *array) appendU8(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]uint8), uint8(vv))
	return pytypes.None, nil
}

func (arr *array) appendU16(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]uint16), uint16(vv))
	return pytypes.None, nil
}

func (arr *array) appendU32(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]uint32), uint32(vv))
	return pytypes.None, nil
}

func (arr *array) appendU64(v pytypes.Object) (pytypes.Object, error) {
	vv, err := asInt(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]uint64), uint64(vv))
	return pytypes.None, nil
}

func (arr *array) appendF32(v pytypes.Object) (pytypes.Object, error) {
	vv, err := pytypes.FloatAsFloat64(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]float32), float32(vv))
	return pytypes.None, nil
}

func (arr *array) appendF64(v pytypes.Object) (pytypes.Object, error) {
	vv, err := pytypes.FloatAsFloat64(v)
	if err != nil {
		return nil, err
	}
	arr.data = append(arr.data.([]float64), float64(vv))
	return pytypes.None, nil
}

func (arr *array) extendRune(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendRune(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendI8(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendI8(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendI16(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendI16(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendI32(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendI32(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendI64(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendI64(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendU8(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendU8(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendU16(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendU16(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendU32(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendU32(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendU64(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendU64(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendF32(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendF32(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func (arr *array) extendF64(arg pytypes.Object) (pytypes.Object, error) {
	itr, err := pytypes.Iter(arg)
	if err != nil {
		return nil, err
	}

	nxt := itr.(pytypes.I__next__)

	for {
		o, err := nxt.M__next__()
		if err == pytypes.StopIteration {
			break
		}
		_, err = arr.appendF64(o)
		if err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

func asInt(o pytypes.Object) (int64, error) {
	v, ok := o.(pytypes.Int)
	if !ok {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "unsupported operand type(s) for int: '%s'", o.Type().Name)
	}
	return int64(v), nil
}
