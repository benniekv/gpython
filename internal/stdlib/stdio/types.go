// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _io type objects, their inheritance and the constructor entry points.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// FileMode is the mode bit set used by FileIO and open(). It matches the
// historic internal/pyio constants re-exported through the pyio facade.
type FileMode int

// Mode flags for FileMode.
const (
	FileRead   FileMode = 0x01
	FileWrite  FileMode = 0x02
	FileText   FileMode = 0x4000
	FileBinary FileMode = 0x8000

	FileReadWrite = FileRead + FileWrite
)

// The _io base classes. CPython declares them in C and io.py wraps them in
// Python classes with the same names minus the leading underscore.
var (
	// IOBaseType is _io._IOBase, the root of the stream hierarchy.
	IOBaseType = pytypes.NewTypeInModule("_IOBase", "_io",
		"The abstract base class of all I/O classes. It defines the basic "+
			"interface to a stream.")
	// RawIOBaseType is _io._RawIOBase, the base for unbuffered byte streams.
	RawIOBaseType = IOBaseType.NewType("_RawIOBase",
		"Base class for raw binary I/O.", nil, nil)
	// BufferedIOBaseType is _io._BufferedIOBase, the base for buffered byte streams.
	BufferedIOBaseType = IOBaseType.NewType("_BufferedIOBase",
		"Base class for buffered binary I/O.", nil, nil)
	// TextIOBaseType is _io._TextIOBase, the base for text streams.
	TextIOBaseType = IOBaseType.NewType("_TextIOBase",
		"Base class for text I/O.", nil, nil)
)

// The io module classes. CPython's io.py defines IOBase, RawIOBase,
// BufferedIOBase and TextIOBase as Python subclasses of the _io classes; the
// concrete stream classes are the _io ones re-exported unchanged.
var (
	ioIOBaseType         = wrapType("IOBase", "io", IOBaseType, "IOBase")
	ioRawIOBaseType      = multiBaseType("RawIOBase", "io", RawIOBaseType)
	ioBufferedIOBaseType = multiBaseType("BufferedIOBase", "io", BufferedIOBaseType)
	ioTextIOBaseType     = multiBaseType("TextIOBase", "io", TextIOBaseType)
)

// multiBaseType builds an io.* ABC class mirroring CPython io.py's
// `class X(_io._X, IOBase)`: the _io base first and io.IOBase second.
func multiBaseType(name, module string, primary *pytypes.Type) *pytypes.Type {
	t := &pytypes.Type{
		ObjectType: pytypes.TypeType,
		Name:       name,
		Module:     module,
		Doc:        "Base class for " + name + ".",
		Dict:       pytypes.NewStringDict(),
		Bases:      pytypes.Tuple{primary, ioIOBaseType},
		Base:       primary,
		Flags:      primary.Flags,
	}
	pytypes.TypeDelayReady(t)
	return t
}

// wrapType creates a distinct type named name in module with base as base.
// It is used for the io.IOBase wrapper type.
func wrapType(name, module string, base *pytypes.Type, docName string) *pytypes.Type {
	t := base.NewType(name, "The abstract base class of all "+docName+" classes.", nil, nil)
	t.Module = module
	return t
}

// The concrete stream classes, all named exactly as CPython's _io module
// names them. They are created before init runs and readied in init.
var (
	// FileIOType is the OS file raw I/O class.
	FileIOType = RawIOBaseType.NewType("FileIO",
		"Open a file.  Use file(name, mode, buffering) to open a file and "+
			"return the corresponding file object.", nil, nil)
	// BytesIOType is the in-memory bytes stream class.
	BytesIOType = BufferedIOBaseType.NewType("BytesIO",
		"Create a new in-memory binary stream.", nil, nil)
	// StringIOType is the in-memory text stream class.
	StringIOType = TextIOBaseType.NewType("StringIO",
		"Create a new in-memory text stream.", nil, nil)
	// BufferedReaderType is the buffered reader class.
	BufferedReaderType = BufferedIOBaseType.NewType("BufferedReader",
		"Create a new buffered reader over a raw stream.", nil, nil)
	// BufferedWriterType is the buffered writer class.
	BufferedWriterType = BufferedIOBaseType.NewType("BufferedWriter",
		"Create a new buffered writer over a raw stream.", nil, nil)
	// BufferedRandomType is the buffered random-access class.
	BufferedRandomType = BufferedIOBaseType.NewType("BufferedRandom",
		"Create a new buffered random-access stream.", nil, nil)
	// BufferedRWPairType is the buffered reader/writer pair class.
	BufferedRWPairType = BufferedIOBaseType.NewType("BufferedRWPair",
		"Create a new buffered reader/writer pair.", nil, nil)
	// TextIOWrapperType is the text wrapper class.
	TextIOWrapperType = TextIOBaseType.NewType("TextIOWrapper",
		"Character and line based layer over a BufferedIOBase object.", nil, nil)
	// IncrementalNewlineDecoderType is _io.IncrementalNewlineDecoder.
	IncrementalNewlineDecoderType = pytypes.NewTypeInModule("IncrementalNewlineDecoder", "_io",
		"Decoder for universal newline translation.")
	// LegacyFileType is the historic gpython "file" type. It is the Type()
	// reported by the internal/pyio compatibility constructors NewTextFile
	// and OpenTextFile so existing callers observe the "file" type name.
	LegacyFileType = TextIOBaseType.NewType("file", "represents an open file", nil, nil)
	// ReaderType is io.Reader, the simple blocking reader protocol.
	ReaderType = pytypes.NewTypeInModule("Reader", "io",
		"Protocol for simple I/O reader instances.")
	// WriterType is io.Writer, the simple blocking writer protocol.
	WriterType = pytypes.NewTypeInModule("Writer", "io",
		"Protocol for simple I/O writer instances.")
)

// UnsupportedOperationType is io.UnsupportedOperation. CPython derives it
// from both OSError and ValueError, so it needs two bases.
var UnsupportedOperationType = makeUnsupportedOperationType()

// makeUnsupportedOperationType builds the two-base UnsupportedOperation
// exception type, matching CPython's class UnsupportedOperation(OSError,
// ValueError).
func makeUnsupportedOperationType() *pytypes.Type {
	t := &pytypes.Type{
		ObjectType: pytypes.TypeType,
		Name:       "UnsupportedOperation",
		Module:     "_io",
		Doc:        "Exception raised when an operation is not supported.",
		New:        pytypes.OSError.New,
		Init:       pytypes.OSError.Init,
		// Drop the READY bit copied from OSError: Ready would otherwise
		// return early and leave the multiple-inheritance MRO empty.
		Flags: pytypes.OSError.Flags &^ (pytypes.TPFLAGS_READY | pytypes.TPFLAGS_READYING),
		Dict:  pytypes.NewStringDict(),
		Bases: pytypes.Tuple{pytypes.OSError, pytypes.ValueError},
		Base:  pytypes.OSError,
	}
	pytypes.TypeDelayReady(t)
	return t
}

// mustReady readies t or panics. Go types built outside pytypes are created
// after pytypes' own init already ran TypeMakeReady, so this package readies
// its types itself after registering their methods and bases.
func mustReady(t *pytypes.Type) {
	if err := t.Ready(); err != nil {
		panic(err)
	}
}

// init readies the _io and io types. Methods are registered by
// registerAllMethods before Ready so the method resolution order includes
// the inherited base methods.
func init() {
	// Constructors are installed here rather than in the var initializers
	// because each constructor refers back to the type variable it builds,
	// which Go rejects as an initialization cycle.
	FileIOType.New = FileIONew
	BytesIOType.New = BytesIONew
	StringIOType.New = StringIONew
	BufferedReaderType.New = BufferedReaderNew
	BufferedWriterType.New = BufferedWriterNew
	BufferedRandomType.New = BufferedRandomNew
	BufferedRWPairType.New = BufferedRWPairNew
	TextIOWrapperType.New = TextIOWrapperNew
	IncrementalNewlineDecoderType.New = IncrementalNewlineDecoderNew
	// NewType does not copy Module; set the CPython __module__ spelling on
	// every _io type.
	for _, t := range []*pytypes.Type{
		RawIOBaseType, BufferedIOBaseType, TextIOBaseType,
		FileIOType, BytesIOType, StringIOType,
		BufferedReaderType, BufferedWriterType, BufferedRandomType,
		BufferedRWPairType, TextIOWrapperType,
	} {
		t.Module = "_io"
	}
	// SMOKE-FIX: phase 63's shutil and tempfile import carried Lib modules
	// that subclass _io.IOBase/_io.BufferedIOBase/RawIOBase (SpooledTemporaryFile,
	// bz2.BZ2File, lzma.LZMAFile) and failed with "type 'BufferedIOBase' is
	// not an acceptable base type". CPython's _io classes carry
	// Py_TPFLAGS_BASETYPE, so enable subclassing on the _io and io classes.
	for _, t := range []*pytypes.Type{
		IOBaseType, RawIOBaseType, BufferedIOBaseType, TextIOBaseType,
		ioIOBaseType, ioRawIOBaseType, ioBufferedIOBaseType, ioTextIOBaseType,
		FileIOType, BytesIOType, StringIOType,
		BufferedReaderType, BufferedWriterType, BufferedRandomType,
		BufferedRWPairType, TextIOWrapperType, LegacyFileType,
		IncrementalNewlineDecoderType,
	} {
		t.Flags |= pytypes.TPFLAGS_BASETYPE
	}
	registerAllMethods()
	// Base classes first; Ready also readies a base recursively, so the
	// order here is for readability.
	mustReady(IOBaseType)
	mustReady(RawIOBaseType)
	mustReady(BufferedIOBaseType)
	mustReady(TextIOBaseType)
	mustReady(ioIOBaseType)
	mustReady(ioRawIOBaseType)
	mustReady(ioBufferedIOBaseType)
	mustReady(ioTextIOBaseType)
	mustReady(FileIOType)
	mustReady(BytesIOType)
	mustReady(StringIOType)
	mustReady(BufferedReaderType)
	mustReady(BufferedWriterType)
	mustReady(BufferedRandomType)
	mustReady(BufferedRWPairType)
	mustReady(TextIOWrapperType)
	mustReady(IncrementalNewlineDecoderType)
	mustReady(LegacyFileType)
	mustReady(ReaderType)
	mustReady(WriterType)
	mustReady(UnsupportedOperationType)

	registerVirtualRelations()
	registerModules()
}

// registerVirtualRelations records the ABC registrations CPython's io.py
// performs with ABCMeta.register.
func registerVirtualRelations() {
	pytypes.RegisterVirtualSubclass(ioRawIOBaseType, FileIOType)
	for _, t := range []*pytypes.Type{
		BytesIOType, BufferedReaderType, BufferedWriterType,
		BufferedRandomType, BufferedRWPairType,
	} {
		pytypes.RegisterVirtualSubclass(ioBufferedIOBaseType, t)
	}
	for _, t := range []*pytypes.Type{StringIOType, TextIOWrapperType} {
		pytypes.RegisterVirtualSubclass(ioTextIOBaseType, t)
	}
}
