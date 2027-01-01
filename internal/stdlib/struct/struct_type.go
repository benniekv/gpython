// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _struct.Struct type, the module functions and the unpack iterator.

package pystruct

import (
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// structDoc is CPython 3.15's Struct.__doc__.
const structDoc = "Struct(format) --> Struct object"

// structType is the _struct.Struct type.
var structType = pytypes.NewTypeInModule("Struct", "_struct", structDoc)

// unpackIteratorType is the type of the object returned by iter_unpack.
var unpackIteratorType = pytypes.NewTypeInModule("unpack_iterator", "_struct", "unpack iterator")

// Struct is a compiled struct format with its methods.
type Struct struct {
	format string
	parsed *parsedFormat
}

// Type returns the Python type object.
func (s *Struct) Type() *pytypes.Type { return structType }

// M__repr__ returns CPython 3.15's Struct repr, Struct('<format>').
func (s *Struct) M__repr__() (pytypes.Object, error) {
	rep, err := pytypes.ReprAsString(pytypes.String(s.format))
	if err != nil {
		return nil, err
	}
	return pytypes.String("Struct(" + rep + ")"), nil
}

// formatCache caches parsed formats keyed by their text.
var (
	formatCacheMu sync.Mutex
	formatCache   = map[string]*parsedFormat{}
)

// cachedFormat returns the parsed format for text, parsing it on first use.
func cachedFormat(text string) (*parsedFormat, error) {
	formatCacheMu.Lock()
	p, ok := formatCache[text]
	formatCacheMu.Unlock()
	if ok {
		return p, nil
	}
	p, err := parseFormat(text)
	if err != nil {
		return nil, err
	}
	formatCacheMu.Lock()
	formatCache[text] = p
	formatCacheMu.Unlock()
	return p, nil
}

// clearFormatCache empties the format cache for _struct._clearcache.
func clearFormatCache() {
	formatCacheMu.Lock()
	formatCache = map[string]*parsedFormat{}
	formatCacheMu.Unlock()
}

// formatArg extracts a format string from a Python str, bytes or bytearray.
func formatArg(obj pytypes.Object, name string) (string, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), nil
	case pytypes.Bytes:
		return string(v), nil
	case *pytypes.ByteArray:
		return string(v.SreBuffer()), nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() argument 1 must be a str or bytes object, not %s", name, obj.Type().Name)
}

// malformedStructFormat converts a format parse error into the "Struct()"
// argument error when CPython reports it from the constructor.
func structFormatError(obj pytypes.Object) (string, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), nil
	case pytypes.Bytes:
		return string(v), nil
	case *pytypes.ByteArray:
		return string(v.SreBuffer()), nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"Struct() argument 1 must be a str or bytes object, not %s", obj.Type().Name)
}

// structNew implements Struct(format).
func structNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var formatObj pytypes.Object
	if kwargs.Len() > 0 {
		for _, item := range kwargs.Items() {
			if item.Key != "format" {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"Struct() got an unexpected keyword argument '%s'", item.Key)
			}
			formatObj = item.Value
		}
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Struct() takes at most 1 argument (%d given)", len(args))
	}
	if len(args) == 1 {
		if formatObj != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"Struct() got multiple values for argument 'format'")
		}
		formatObj = args[0]
	}
	if formatObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Struct() missing required argument 'format' (pos 1)")
	}
	text, err := structFormatError(formatObj)
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	return &Struct{format: text, parsed: parsed}, nil
}

// unpackIterator is the iterator returned by iter_unpack.
type unpackIterator struct {
	parsed *parsedFormat
	data   []byte
	pos    int
}

// Type returns the unpack_iterator type.
func (it *unpackIterator) Type() *pytypes.Type { return unpackIteratorType }

// M__iter__ returns the iterator itself.
func (it *unpackIterator) M__iter__() (pytypes.Object, error) { return it, nil }

// M__next__ unpacks the next record or raises StopIteration.
func (it *unpackIterator) M__next__() (pytypes.Object, error) {
	if it.pos >= len(it.data) {
		return nil, pytypes.StopIteration
	}
	chunk := it.data[it.pos : it.pos+it.parsed.size]
	it.pos += it.parsed.size
	return unpackValues(it.parsed, chunk)
}

// structPackMethod implements Struct.pack(values...).
func structPackMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s := self.(*Struct)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pack() takes no keyword arguments")
	}
	return packValues(s.parsed, args)
}

// structUnpackMethod implements Struct.unpack(buffer).
func structUnpackMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s := self.(*Struct)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "unpack() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unpack() takes exactly 1 positional argument (%d given)", len(args))
	}
	data, err := bytesLikeData(args[0])
	if err != nil {
		return nil, err
	}
	return unpackExact(s.parsed, data)
}

// structUnpackFromMethod implements Struct.unpack_from(buffer, offset=0).
func structUnpackFromMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s := self.(*Struct)
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unpack_from() takes 1 to 2 positional arguments (%d given)", len(args))
	}
	data, err := bytesLikeData(args[0])
	if err != nil {
		return nil, err
	}
	off := pytypes.Object(pytypes.Int(0))
	if len(args) == 2 {
		off = args[1]
	}
	for _, item := range kwargs.Items() {
		if item.Key != "offset" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"unpack_from() got an unexpected keyword argument '%s'", item.Key)
		}
		if len(args) == 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"unpack_from() got multiple values for argument 'offset'")
		}
		off = item.Value
	}
	return unpackFromSlice(s.parsed, data, off)
}

// structPackIntoMethod implements Struct.pack_into(buffer, offset, values...).
func structPackIntoMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s := self.(*Struct)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pack_into() takes no keyword arguments")
	}
	if len(args) < 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pack_into() takes at least 2 positional arguments (%d given)", len(args))
	}
	buf, err := writableBuffer(args[0], 1)
	if err != nil {
		return nil, err
	}
	if err := packIntoSlice(s.parsed, buf, args[1], args[2:]); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// structIterUnpackMethod implements Struct.iter_unpack(buffer).
func structIterUnpackMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	s := self.(*Struct)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "iter_unpack() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter_unpack() takes exactly 1 positional argument (%d given)", len(args))
	}
	data, err := bytesLikeData(args[0])
	if err != nil {
		return nil, err
	}
	if s.parsed.size != 0 && len(data)%s.parsed.size != 0 {
		return nil, structValueError("iterative unpacking requires a buffer of a multiple of %d bytes", s.parsed.size)
	}
	return &unpackIterator{parsed: s.parsed, data: data}, nil
}

// writableBuffer returns the mutable buffer of a pack_into argument.
func writableBuffer(obj pytypes.Object, argNum int) ([]byte, error) {
	switch v := obj.(type) {
	case *pytypes.ByteArray:
		return v.SreBuffer(), nil
	case pytypes.Bytes:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pack_into() argument %d must be read-write bytes-like object, not %s",
			argNum, obj.Type().Name)
	}
	// FIXME phase 65: writable memoryview buffers are not yet supported by
	// gpython's minimal memoryview; only bytearray supports pack_into.
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"pack_into() argument %d must be read-write bytes-like object, not %s",
		argNum, obj.Type().Name)
}

// formatProperty is the read-only Struct.format property.
func formatProperty(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.String(self.(*Struct).format), nil
}

// sizeProperty is the read-only Struct.size property.
func sizeProperty(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.Int(self.(*Struct).parsed.size), nil
}

// setupStructType installs the Struct properties and methods.
func setupStructType() {
	structType.Dict.Set("format", &pytypes.Property{Fget: formatProperty})
	structType.Dict.Set("size", &pytypes.Property{Fget: sizeProperty})
	structType.Dict.Set("pack", pytypes.MustNewMethod("pack", structPackMethod, 0,
		"Pack the values and return the packed bytes."))
	structType.Dict.Set("unpack", pytypes.MustNewMethod("unpack", structUnpackMethod, 0,
		"Return a tuple containing values unpacked according to the format string."))
	structType.Dict.Set("unpack_from", pytypes.MustNewMethod("unpack_from", structUnpackFromMethod, 0,
		"Return a tuple containing values unpacked according to the format string."))
	structType.Dict.Set("pack_into", pytypes.MustNewMethod("pack_into", structPackIntoMethod, 0,
		"Pack the provided values and write the packed bytes into the buffer."))
	structType.Dict.Set("iter_unpack", pytypes.MustNewMethod("iter_unpack", structIterUnpackMethod, 0,
		"Iteratively unpack from the buffer."))
	unpackIteratorType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", "_struct.unpack_iterator")
	}
}
