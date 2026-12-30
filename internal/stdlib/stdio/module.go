// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Registration of the _io and io Python modules.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// openDoc is the shared docstring of open().
const openDoc = `open(file, mode='r', buffering=-1, encoding=None, errors=None, newline=None, closefd=True, opener=None) -> file object

Open a file using the file() type, returns a file object.  This is the
preferred way to open a file.  See file.__doc__ for further information.`

// ioAll is CPython 3.15's io.__all__ list.
var ioAll = []string{
	"BlockingIOError", "open", "open_code", "IOBase", "RawIOBase",
	"FileIO", "BytesIO", "StringIO", "BufferedIOBase",
	"BufferedReader", "BufferedWriter", "BufferedRWPair",
	"BufferedRandom", "TextIOBase", "TextIOWrapper",
	"UnsupportedOperation", "SEEK_SET", "SEEK_CUR", "SEEK_END",
	"DEFAULT_BUFFER_SIZE", "text_encoding", "IncrementalNewlineDecoder",
	"Reader", "Writer",
}

// registerModules registers the _io and io modules with pytypes.
func registerModules() {
	ioBaseGlobals := []pytypes.DictItem{
		{Key: "BlockingIOError", Value: pytypes.BlockingIOError},
		{Key: "UnsupportedOperation", Value: UnsupportedOperationType},
		{Key: "DEFAULT_BUFFER_SIZE", Value: pytypes.Int(defaultBufferSize)},
		{Key: "FileIO", Value: FileIOType},
		{Key: "BytesIO", Value: BytesIOType},
		{Key: "StringIO", Value: StringIOType},
		{Key: "BufferedReader", Value: BufferedReaderType},
		{Key: "BufferedWriter", Value: BufferedWriterType},
		{Key: "BufferedRandom", Value: BufferedRandomType},
		{Key: "BufferedRWPair", Value: BufferedRWPairType},
		{Key: "TextIOWrapper", Value: TextIOWrapperType},
		{Key: "IncrementalNewlineDecoder", Value: IncrementalNewlineDecoderType},
	}
	ioMethods := []*pytypes.Method{
		pytypes.MustNewMethod("open", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			return Open(args, kwargs)
		}, 0, openDoc),
		pytypes.MustNewMethod("open_code", openCode, 0,
			"Opens the provided file with the intent to import the contents."),
		pytypes.MustNewMethod("text_encoding", textEncoding, 0,
			"Return the default text encoding used by open() when encoding is None."),
	}

	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "_io",
			Doc:  "The _io module provides the C implementation of the io module.",
		},
		Methods: ioMethods,
		Globals: pytypes.NewStringDictFromItems(append(ioBaseGlobals,
			pytypes.DictItem{Key: "_IOBase", Value: IOBaseType},
			pytypes.DictItem{Key: "_RawIOBase", Value: RawIOBaseType},
			pytypes.DictItem{Key: "_BufferedIOBase", Value: BufferedIOBaseType},
			pytypes.DictItem{Key: "_TextIOBase", Value: TextIOBaseType},
		)...),
	})

	ioGlobals := make([]pytypes.DictItem, 0, len(ioBaseGlobals)+12)
	ioGlobals = append(ioGlobals, ioBaseGlobals...)
	ioGlobals = append(ioGlobals,
		pytypes.DictItem{Key: "IOBase", Value: ioIOBaseType},
		pytypes.DictItem{Key: "RawIOBase", Value: ioRawIOBaseType},
		pytypes.DictItem{Key: "BufferedIOBase", Value: ioBufferedIOBaseType},
		pytypes.DictItem{Key: "TextIOBase", Value: ioTextIOBaseType},
		pytypes.DictItem{Key: "SEEK_SET", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "SEEK_CUR", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "SEEK_END", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "GenericAlias", Value: pytypes.GenericAliasType},
		pytypes.DictItem{Key: "Reader", Value: ReaderType},
		pytypes.DictItem{Key: "Writer", Value: WriterType},
		pytypes.DictItem{Key: "__all__", Value: pytypes.NewListFromStrings(ioAll)},
	)
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "io",
			Doc:  "The io module provides the Python interfaces to stream handling.",
		},
		Methods: ioMethods,
		Globals: pytypes.NewStringDictFromItems(ioGlobals...),
	})
}
