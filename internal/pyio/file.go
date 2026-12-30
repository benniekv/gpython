// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// File object
//
// FIXME cpython 3.3 has a compicated heirachy of types to implement
// this which we do not emulate yet

// Package pyio implements Python's file object and the text-mode transcoding
// layer for open(). It depends on internal/python for the object model and
// internal/pycodec for the process encoding defaults.
package pyio

import (
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/python"
	"io"
	"os"
	"unicode/utf8"
)

var FileType = python.NewType("file", `represents an open file`)
var errClosed = python.ExceptionNewf(python.ValueError, "I/O operation on closed file.")

func init() {
	FileType.Dict.Set("write", python.MustNewMethod("write", func(self python.Object, value python.Object) (python.Object, error) {
		return self.(*File).Write(value)
	}, 0, "write(arg) -> writes the contents of arg to the file, returning the number of characters written."))

	FileType.Dict.Set("read", python.MustNewMethod("read", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
		return self.(*File).Read(args, kwargs)
	}, 0, "read([size]) -> read at most size bytes, returned as a string.\n\nIf the size argument is negative or omitted, read until EOF is reached.\nNotice that when in non-blocking mode, less data than what was requested\nmay be returned, even if no size parameter was given."))
	FileType.Dict.Set("close", python.MustNewMethod("close", func(self python.Object) (python.Object, error) {
		return self.(*File).Close()
	}, 0, "close() -> None or (perhaps) an integer.  Close the file.\n\nSets data attribute .closed to True.  A closed file cannot be used for\nfurther I/O operations.  close() may be called more than once without\nerror.  Some kinds of file objects (for example, opened by popen())\nmay return an exit status upon closing."))
	FileType.Dict.Set("flush", python.MustNewMethod("flush", func(self python.Object) (python.Object, error) {
		return self.(*File).Flush()
	}, 0, "flush() -> Flush the write buffers of the stream if applicable. This does nothing for read-only and non-blocking streams."))
	FileType.Dict.Set("readline", python.MustNewMethod("readline", func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
		return self.(*File).ReadLine(args, kwargs)
	}, 0, "readline(size=-1, /) -> Read and return one line from the stream. If size is specified, at most size bytes will be read.\n\nThe line terminator is always b'\\n' for binary files; for text files, the newline argument to open can be used to select the line terminator(s) recognized."))
}

type FileMode int

const (
	FileRead   FileMode = 0x01
	FileWrite  FileMode = 0x02
	FileText   FileMode = 0x4000
	FileBinary FileMode = 0x8000

	FileReadWrite = FileRead + FileWrite
)

type File struct {
	*os.File
	FileMode
	// encoding is the text-mode encoding name reported by .encoding and used
	// to transcode reads and writes. An empty value in text mode selects the
	// runtime filesystem encoding, which is what the standard streams and the
	// test harness capture files use so a later SetUTF8Mode is reflected.
	// Binary files leave it empty and expose no encoding attribute.
	encoding string
	// errors is the text-mode error handler name reported by .errors. An
	// empty value means "strict" unless errorsSet records that an explicit
	// empty errors="" was passed to open().
	errors string
	// errorsSet distinguishes an explicit empty errors="" (reported as ""
	// and raising LookupError on the first error) from an unset handler.
	errorsSet bool
}

// NewTextFile wraps an open OS file as a Python text-mode file object with
// the runtime filesystem encoding and the given error handler name. An empty
// errors string means "strict". It is used for the standard streams, whose
// .encoding must follow the UTF-8 mode chosen after package init (for example
// by cmd/gpython's -X utf8 option).
func NewTextFile(file *os.File, mode FileMode, errors string) *File {
	return &File{File: file, FileMode: mode, errors: errors}
}

// Type of this object
func (o *File) Type() *python.Type {
	return FileType
}

func (o *File) Can(mode FileMode) bool {
	return o.FileMode&mode == mode
}

// textEncoding returns the encoding name used for text reads and writes.
func (o *File) textEncoding() string {
	if o.encoding != "" {
		return o.encoding
	}
	return pycodec.FilesystemEncoding()
}

// errorHandler returns the error handler name used for text reads and writes.
func (o *File) errorHandler() string {
	if o.errors != "" || o.errorsSet {
		return o.errors
	}
	return "strict"
}

// M__getattr__ exposes the text-layer attributes encoding, errors and
// newlines. Binary files reject them with AttributeError, matching CPython
// 3.15's BufferedReader/BufferedWriter. newlines is always None because the
// carried newline translation layer is out of scope for phase 33.
func (o *File) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "encoding", "errors", "newlines":
		if o.Can(FileBinary) {
			return nil, python.ExceptionNewf(python.AttributeError,
				"'file' object has no attribute '%s'", name)
		}
		switch name {
		case "encoding":
			return python.String(o.textEncoding()), nil
		case "errors":
			return python.String(o.errorHandler()), nil
		}
		return python.None, nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'file' object has no attribute '%s'", name)
}

func (o *File) Write(value python.Object) (python.Object, error) {
	if o.Can(FileBinary) {
		// FIXME Bytearray
		b, ok := value.(python.Bytes)
		if !ok {
			if _, isString := value.(python.String); isString {
				return nil, python.ExceptionNewf(python.TypeError, "a bytes-like object is required, not 'str'")
			}
			return nil, python.ExceptionNewf(python.TypeError, "expected a string or other character buffer object")
		}
		n, err := o.File.Write(b)
		if err != nil && err.(*os.PathError).Err == os.ErrClosed {
			return nil, errClosed
		}
		return python.Int(n), err
	}

	s, ok := value.(python.String)
	if !ok {
		if _, isBytes := value.(python.Bytes); isBytes {
			return nil, python.ExceptionNewf(python.TypeError, "write() argument must be str, not bytes")
		}
		return nil, python.ExceptionNewf(python.TypeError, "expected a string or other character buffer object")
	}
	b, err := encodeText(s, o.textEncoding(), o.errorHandler())
	if err != nil {
		return nil, err
	}
	_, err = o.File.Write(b)
	if err != nil {
		if perr, ok := err.(*os.PathError); ok && perr.Err == os.ErrClosed {
			return nil, errClosed
		}
		return nil, err
	}
	return python.Int(utf8.RuneCountInString(string(s))), nil
}

func (o *File) readResult(b []byte) (python.Object, error) {
	if o.Can(FileBinary) {
		if b != nil {
			return python.Bytes(b), nil
		}

		return python.Bytes{}, nil
	}

	if len(b) == 0 {
		return python.String(""), nil
	}
	return decodeText(b, o.textEncoding(), o.errorHandler())
}

func (o *File) Read(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var arg python.Object = python.None

	err := python.UnpackTuple(args, kwargs, "read", 0, 1, &arg)
	if err != nil {
		return nil, err
	}

	var r io.Reader = o.File

	switch pyN, ok := arg.(python.Int); {
	case arg == python.None:
		// read all

	case ok:
		// number of bytes to read
		// 0: read nothing
		// < 0: read all
		// > 0: read n
		n, _ := pyN.GoInt64()
		if n == 0 {
			return o.readResult(nil)
		}
		if n > 0 {
			r = io.LimitReader(r, n)
		}

	default:
		// invalid type
		return nil, python.ExceptionNewf(python.TypeError, "read() argument 1 must be int, not %s", arg.Type().Name)
	}

	b, err := io.ReadAll(r)
	if err != nil {
		if err == io.EOF {
			return o.readResult(nil)
		}
		if perr, ok := err.(*os.PathError); ok && perr.Err == os.ErrClosed {
			return nil, errClosed
		}

		return nil, err
	}

	return o.readResult(b)
}

func (o *File) ReadLine(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var size python.Object = python.None
	err := python.UnpackTuple(args, kwargs, "readline", 0, 1, &size)
	if err != nil {
		return nil, err
	}
	limit := int64(-1)
	if size != python.None {
		pyN, ok := size.(python.Int)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "integer argument expected, got '%s'", size.Type().Name)
		}
		limit, _ = pyN.GoInt64()
	}

	var buf []byte
	b := make([]byte, 1)
	for {
		if limit >= 0 && int64(len(buf)) >= limit {
			break
		}
		n, err := o.File.Read(b)
		if n > 0 {
			buf = append(buf, b[0])
			if b[0] == '\n' {
				break
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}
	return o.readResult(buf)
}

func (o *File) Close() (python.Object, error) {
	_ = o.File.Close()
	return python.None, nil
}

func (o *File) Flush() (python.Object, error) {
	err := o.File.Sync()
	if perr, ok := err.(*os.PathError); ok && perr.Err == os.ErrClosed {
		return nil, errClosed
	}

	return python.None, nil
}

func (o *File) M__enter__() (python.Object, error) {
	return o, nil
}

func (o *File) M__exit__(exc_type, exc_value, traceback python.Object) (python.Object, error) {
	return o.Close()
}

// OpenFile opens filename in the given mode with the runtime default text
// encoding and the "strict" error handler.
func OpenFile(filename, mode string, buffering int) (python.Object, error) {
	return OpenTextFile(filename, mode, buffering, pycodec.DefaultTextEncoding(), "strict")
}

// OpenTextFile opens filename in the given mode with the given text encoding
// and error handler names. The caller supplies the defaults
// (pycodec.DefaultTextEncoding() and "strict"); an empty encoding is validated
// and raises LookupError("unknown encoding: "), matching CPython 3.15 for an
// explicit encoding="". Binary modes ignore both and leave .encoding/.errors
// absent. The encoding name is validated after the OS file is opened, so an
// unknown encoding still truncates an existing file when opened with "w",
// matching CPython 3.15.2. Newline translation is not implemented in this
// phase, so the newline argument is validated and ignored by the caller.
func OpenTextFile(filename, mode string, buffering int, encoding, errors string) (python.Object, error) {
	fileMode, truncate, exclusive, err := FileModeFrom(mode)
	if err != nil {
		return nil, err
	}
	var fmode int

	switch fileMode & FileReadWrite {
	case FileReadWrite:
		fmode = os.O_RDWR

	case FileRead:
		fmode = os.O_RDONLY

	case FileWrite:
		fmode = os.O_WRONLY
	}

	if exclusive {
		fmode |= os.O_EXCL
	}

	if truncate {
		fmode |= os.O_CREATE | os.O_TRUNC
	} else {
		fmode |= os.O_APPEND
	}

	f, err := os.OpenFile(filename, fmode, 0666)
	if err != nil {
		switch {
		case os.IsExist(err):
			return nil, python.ExceptionNewf(python.FileExistsError, "%s", err.Error())

		case os.IsNotExist(err):
			return nil, python.ExceptionNewf(python.FileNotFoundError, "%s", err.Error())
		}

		return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
	}

	if finfo, err := f.Stat(); err == nil {
		if finfo.IsDir() {
			// Closing a file we just opened; a close error cannot change the
			// outcome because IsADirectoryError is returned below.
			_ = f.Close()
			return nil, python.ExceptionNewf(python.IsADirectoryError, "Is a directory: '%s'", filename)
		}
	}

	if fileMode&FileBinary != 0 {
		encoding = ""
		errors = ""
	} else {
		if _, err := python.ResolveEncodingName(encoding); err != nil {
			// CPython has already opened (and truncated) the file when the
			// codec lookup fails, so close it and report the LookupError.
			_ = f.Close()
			return nil, err
		}
	}

	return &File{File: f, FileMode: fileMode, encoding: encoding, errors: errors, errorsSet: true}, nil
}

// Check interface is satisfied
var _ python.I__enter__ = (*File)(nil)
var _ python.I__exit__ = (*File)(nil)

func FileModeFrom(mode string) (perm FileMode, trunc, excl bool, err error) {
	for _, m := range mode {
		switch m {
		case 'r':
			if perm&FileReadWrite != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "must have exactly one of create/read/write/append mode")
			}
			perm |= FileRead

		case 'w':
			if perm&FileReadWrite != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "must have exactly one of create/read/write/append mode")
			}
			perm |= FileWrite
			trunc = true

		case 'x':
			if perm&FileReadWrite != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "must have exactly one of create/read/write/append mode")
			}
			perm |= FileWrite
			excl = true

		case 'a':
			if perm&FileReadWrite != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "must have exactly one of create/read/write/append mode")
			}
			perm |= FileWrite
			trunc = false

		case '+':
			if perm&FileReadWrite == 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "Must have exactly one of create/read/write/append mode and at most one plus")
			}

			trunc = (perm & FileWrite) != 0
			perm |= FileReadWrite

		case 'b':
			if perm&FileReadWrite == 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "Must have exactly one of create/read/write/append mode and at most one plus")
			}

			if perm&FileText != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "can't have text and binary mode at once")
			}

			perm |= FileBinary

		case 't':
			if perm&FileReadWrite == 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "Must have exactly one of create/read/write/append mode and at most one plus")
			}

			if perm&FileBinary != 0 {
				return 0, false, false, python.ExceptionNewf(python.ValueError, "can't have text and binary mode at once")
			}

			perm |= FileText
		}
	}
	return perm, trunc, excl, nil
}
