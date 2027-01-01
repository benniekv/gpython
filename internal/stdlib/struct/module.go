// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _struct module table and module-level functions.

package pystruct

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// structModuleDoc is CPython 3.15's _struct.__doc__ first line.
const structModuleDoc = "Functions to convert between Python values and C structs.\n"

// newErrorType creates a module exception type with CPython's __name__ and
// __module__. NewTypeFlags with explicit zero flags avoids inheriting a
// parent's READY flag before Ready runs.
func newErrorType(base *pytypes.Type, name, module string) *pytypes.Type {
	t := base.NewTypeFlags(name, "", nil, nil, 0)
	t.Base = base
	t.Module = module
	if err := t.Ready(); err != nil {
		panic(err)
	}
	return t
}

// structError is struct.error, the exception raised by _struct.
var structError = newErrorType(pytypes.ExceptionType, "error", "struct")

// structModule is the _struct ModuleImpl registered at package init.
var structModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_struct",
		Doc:  structModuleDoc,
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Struct", Value: structType},
		pytypes.DictItem{Key: "error", Value: structError},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("pack", structPackFunc, 0, "Pack values and return the packed bytes."),
		pytypes.MustNewMethod("unpack", structUnpackFunc, 0,
			"Return a tuple containing values unpacked according to the format string."),
		pytypes.MustNewMethod("pack_into", structPackIntoFunc, 0,
			"Pack values and write the packed bytes into the buffer."),
		pytypes.MustNewMethod("unpack_from", structUnpackFromFunc, 0,
			"Return a tuple containing values unpacked according to the format string."),
		pytypes.MustNewMethod("iter_unpack", structIterUnpackFunc, 0,
			"Iteratively unpack from the buffer."),
		pytypes.MustNewMethod("calcsize", structCalcsizeFunc, 0,
			"Return size in bytes of the struct described by the format string."),
		pytypes.MustNewMethod("_clearcache", structClearCacheFunc, 0, "Clear the internal cache."),
	},
}

// noKeywordError builds CPython's module function keyword rejection error.
func noKeywordError(name string) error {
	return pytypes.ExceptionNewf(pytypes.TypeError, "_struct.%s() takes no keyword arguments", name)
}

// structPackFunc implements _struct.pack(format, *values).
func structPackFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("pack")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pack expected at least 1 argument, got 0")
	}
	text, err := formatArg(args[0], "pack")
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	return packValues(parsed, args[1:])
}

// structUnpackFunc implements _struct.unpack(format, buffer).
func structUnpackFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("unpack")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unpack expected 2 arguments, got %d", len(args))
	}
	text, err := formatArg(args[0], "unpack")
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	data, err := bytesLikeData(args[1])
	if err != nil {
		return nil, err
	}
	return unpackExact(parsed, data)
}

// structUnpackFromFunc implements _struct.unpack_from(format, buffer, offset=0).
func structUnpackFromFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unpack_from expected 2 to 3 arguments, got %d", len(args))
	}
	text, err := formatArg(args[0], "unpack_from")
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	data, err := bytesLikeData(args[1])
	if err != nil {
		return nil, err
	}
	off := pytypes.Object(pytypes.Int(0))
	if len(args) == 3 {
		off = args[2]
	}
	for _, item := range kwargs.Items() {
		if item.Key != "offset" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"unpack_from() got an unexpected keyword argument '%s'", item.Key)
		}
		if len(args) == 3 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"unpack_from() got multiple values for argument 'offset'")
		}
		off = item.Value
	}
	return unpackFromSlice(parsed, data, off)
}

// structPackIntoFunc implements _struct.pack_into(format, buffer, offset, *values).
func structPackIntoFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("pack_into")
	}
	if len(args) < 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pack_into expected at least 3 arguments, got %d", len(args))
	}
	text, err := formatArg(args[0], "pack_into")
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	buf, err := writableBuffer(args[1], 2)
	if err != nil {
		return nil, err
	}
	if err := packIntoSlice(parsed, buf, args[2], args[3:]); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// structIterUnpackFunc implements _struct.iter_unpack(format, buffer).
func structIterUnpackFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("iter_unpack")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter_unpack expected 2 arguments, got %d", len(args))
	}
	text, err := formatArg(args[0], "iter_unpack")
	if err != nil {
		return nil, err
	}
	parsed, err := cachedFormat(text)
	if err != nil {
		return nil, err
	}
	data, err := bytesLikeData(args[1])
	if err != nil {
		return nil, err
	}
	if parsed.size != 0 && len(data)%parsed.size != 0 {
		return nil, structValueError("iterative unpacking requires a buffer of a multiple of %d bytes", parsed.size)
	}
	return &unpackIterator{parsed: parsed, data: data}, nil
}

// structCalcsizeFunc implements _struct.calcsize(format).
func structCalcsizeFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("calcsize")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"calcsize() takes exactly 1 positional argument (%d given)", len(args))
	}
	text, err := formatArg(args[0], "calcsize")
	if err != nil {
		return nil, err
	}
	size, err := formatSize(text)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(size), nil
}

// structClearCacheFunc implements _struct._clearcache().
func structClearCacheFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, noKeywordError("_clearcache")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_clearcache() takes no arguments (%d given)", len(args))
	}
	clearFormatCache()
	return pytypes.None, nil
}

// init sets up the types and registers the _struct module.
func init() {
	structType.New = structNew
	setupStructType()
	if err := structType.Ready(); err != nil {
		panic(err)
	}
	if err := unpackIteratorType.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(structModule)
}
