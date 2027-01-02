// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Error constructors and OS error conversion for the _io stream classes.

package stdio

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unicode"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/pytypes"
)

// errClosedPeriod returns CPython's closed-stream ValueError with the period
// used by BytesIO, TextIOWrapper, FileIO.flush and the buffered tell/flush.
func errClosedPeriod() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "I/O operation on closed file.")
}

// errClosedNoPeriod returns StringIO's closed-stream ValueError, which
// CPython 3.15 spells without the trailing period.
func errClosedNoPeriod() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "I/O operation on closed file")
}

// errClosedOp returns the per-operation closed-file ValueError CPython's
// buffered classes raise (for example "read of closed file").
func errClosedOp(op string) error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "%s of closed file", op)
}

// errUnsupported returns io.UnsupportedOperation with CPython's one-word
// operation message, used by methods a stream does not support.
func errUnsupported(op string) error {
	return pytypes.ExceptionNewf(UnsupportedOperationType, "%s", op)
}

// errDetached returns the ValueError CPython raises on a detached
// TextIOWrapper.
func errDetached() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "underlying buffer has been detached")
}

// pyReprPath formats a path object the way CPython's OSError str() does:
// a str path in single quotes, a bytes path in b'...' form.
func pyReprPath(obj pytypes.Object) string {
	switch v := obj.(type) {
	case pytypes.String:
		return "'" + string(v) + "'"
	case pytypes.Bytes:
		return "b'" + string(v) + "'"
	case pytypes.Int:
		return fmt.Sprint(int(v))
	default:
		return "'" + obj.Type().Name + "'"
	}
}

// firstUpper upper-cases the first rune of s; Go's syscall.Errno text is
// lower-case while CPython's strerror starts with a capital letter.
func firstUpper(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || size == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

// osError converts a Go error from an os file operation into the CPython
// OSError subclass with CPython's measured "[Errno N] message: 'path'"
// text. name is the Python path object the operation was given.
func osError(err error, name pytypes.Object) error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		msg := firstUpper(errno.Error())
		text := fmt.Sprintf("[Errno %d] %s: %s", int(errno), msg, pyReprPath(name))
		switch errno {
		case syscall.ENOENT:
			return pytypes.ExceptionNewf(pytypes.FileNotFoundError, "%s", text)
		case syscall.EEXIST:
			return pytypes.ExceptionNewf(pytypes.FileExistsError, "%s", text)
		case syscall.EISDIR:
			return pytypes.ExceptionNewf(pytypes.IsADirectoryError, "%s", text)
		case syscall.ENOTDIR:
			return pytypes.ExceptionNewf(pytypes.NotADirectoryError, "%s", text)
		case syscall.EACCES, syscall.EPERM:
			return pytypes.ExceptionNewf(pytypes.PermissionError, "%s", text)
		default:
			return pytypes.ExceptionNewf(pytypes.OSError, "%s", text)
		}
	}
	if errors.Is(err, os.ErrClosed) {
		return errClosedPeriod()
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}

// attrError builds CPython's AttributeError "'<TypeName>' object has no
// attribute '<name>'".
func attrError(obj pytypes.Object, name string) error {
	return pytypes.ExceptionNewf(pytypes.AttributeError,
		"'%s' object has no attribute '%s'", obj.Type().Name, name)
}

// illegalNewline returns the ValueError for an invalid newline argument.
// quoted selects StringIO's quoted spelling; open() and TextIOWrapper use
// the unquoted one, as measured on CPython 3.15.2 and 3.15.3.
func illegalNewline(value string, quoted bool) error {
	if quoted {
		return pytypes.ExceptionNewf(pytypes.ValueError, "illegal newline value: '%s'", value)
	}
	return pytypes.ExceptionNewf(pytypes.ValueError, "illegal newline value: %s", value)
}

// pathString extracts the text path of a str or bytes object; the boolean
// reports whether it was valid.
func pathString(obj pytypes.Object) (string, bool) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), true
	case pytypes.Bytes:
		return string(v), true
	default:
		return "", false
	}
}

// bytesArg extracts a bytes object from a bytes-like argument, returning
// CPython's TypeError text for a str or another type.
func bytesArg(obj pytypes.Object) (pytypes.Bytes, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return v, nil
	case *pytypes.MemoryView:
		// SMOKE-FIX: phase 63's carried Lib/pathlib.py write_bytes passes a
		// memoryview to file.write(); write rejected it as not bytes-like.
		res, err := v.M__bytes__()
		if err != nil {
			return nil, err
		}
		b, ok := res.(pytypes.Bytes)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"a bytes-like object is required, not '%s'", obj.Type().Name)
		}
		return b, nil
	case pytypes.String:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not 'str'")
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not '%s'", obj.Type().Name)
	}
}

// openFSPath resolves an open() file argument: str and bytes pass through,
// and any other object is checked for __fspath__() returning str or bytes.
// CPython's open() accepts os.PathLike objects this way.
func openFSPath(obj pytypes.Object) (pytypes.Object, error) {
	switch obj.(type) {
	case pytypes.String, pytypes.Bytes, pytypes.Int:
		return obj, nil
	}
	fn, err := pytypes.GetAttrString(obj, "__fspath__")
	if err == nil && fn != nil {
		res, callErr := pytypes.Call(fn, nil, pytypes.StringDict{})
		if callErr != nil {
			return nil, callErr
		}
		switch res.(type) {
		case pytypes.String, pytypes.Bytes:
			return res, nil
		}
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected %s.__fspath__() to return str or bytes, not %s",
			obj.Type().Name, res.Type().Name)
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"expected str, bytes or os.PathLike object, not %s", obj.Type().Name)
}
