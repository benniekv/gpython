// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The open() function, open_code(), text_encoding() and the shared open stack
// builder.

package stdio

import (
	"fmt"
	"os"
	"syscall"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
)

// Open implements the open() builtin shared by builtins, _io and io. The
// default text encoding is pycodec.DefaultTextEncoding() (PEP 686); explicit
// encodings are validated after the OS file is opened, matching the measured
// CPython 3.15.2 order (an unknown encoding still truncates a "w" file).
func Open(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	kwlist := []string{
		"file", "mode", "buffering", "encoding",
		"errors", "newline", "closefd", "opener",
	}
	var (
		filename  pytypes.Object
		mode      pytypes.Object = pytypes.String("r")
		buffering pytypes.Object = pytypes.Int(-1)
		encoding  pytypes.Object = pytypes.None
		errorsObj pytypes.Object = pytypes.None
		newline   pytypes.Object = pytypes.None
		closefd   pytypes.Object = pytypes.Bool(true)
		opener    pytypes.Object = pytypes.None
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|sizzzpO:open", kwlist,
		&filename, &mode, &buffering, &encoding, &errorsObj,
		&newline, &closefd, &opener); err != nil {
		return nil, err
	}
	// SMOKE-FIX: phase 63's carried Lib/pathlib calls io.open(self, ...) with
	// a PosixPath; open() accepted only str and raised "open() argument 1
	// must be str, not PosixPath". CPython's open accepts os.PathLike via
	// __fspath__, so resolve it here with the measured TypeError text.
	resolved, err := openFSPath(filename)
	if err != nil {
		return nil, err
	}
	filename = resolved
	modeStr := string(mode.(pytypes.String))
	info, err := parseOpenMode(modeStr)
	if err != nil {
		return nil, err
	}
	if info.binary {
		if encoding != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"binary mode doesn't take an encoding argument")
		}
		if errorsObj != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"binary mode doesn't take an errors argument")
		}
		if newline != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"binary mode doesn't take a newline argument")
		}
	}
	bufSize, _ := pytypes.MakeGoInt(buffering)
	lineBuffering := false
	if !info.binary {
		if bufSize == 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"can't have unbuffered text I/O")
		}
		if bufSize == 1 {
			lineBuffering = true
			bufSize = -1
		}
	}
	// Text newline values are validated by newTextIOWrapper after the file
	// has been opened (and truncated when the mode is "w"), as CPython does.
	closefdBool := closefd == pytypes.Bool(true)
	if opener != pytypes.None {
		// SMOKE-FIX: phase 63's carried Lib/tempfile.py TemporaryFile passes
		// an opener callback; open() raised NotImplementedError "opener not
		// implemented yet". Call opener(file, flags) for its fd and wrap it.
		raw, err := openWithOpener(filename, info, opener)
		if err != nil {
			return nil, err
		}
		return finishOpen(raw, info, bufSize, encoding, errorsObj, newline,
			closefdBool, lineBuffering)
	}
	stream, err := openTextOrBinary(filename, info, bufSize, encoding, errorsObj,
		newline, closefdBool, lineBuffering)
	if err != nil {
		return nil, err
	}
	return stream, nil
}

// openWithOpener implements open(..., opener=callable): opener receives the
// path and open flags and returns a file descriptor.
func openWithOpener(fileObj pytypes.Object, info openMode, opener pytypes.Object) (*Stream, error) {
	res, err := pytypes.Call(opener,
		pytypes.Tuple{fileObj, pytypes.Int(osFlags(info))}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	fd, err := pytypes.MakeGoInt(res)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected an integer from opener, got %s", res.Type().Name)
	}
	if fd < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"opener returned a negative file descriptor: %d", fd)
	}
	path, _ := pathString(fileObj)
	f := os.NewFile(uintptr(fd), path)
	if f == nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
	}
	return &Stream{
		kind:      kindFileIO,
		typ:       FileIOType,
		file:      f,
		closefd:   true,
		fileFlags: info.perm,
		nameObj:   fileObj,
		modeStr:   string(info.action) + "b" + plusSuffix(info.plus),
	}, nil
}

// openTextOrBinary opens fileObj with the parsed mode and wraps the raw
// FileIO in the buffered and text layers.
func openTextOrBinary(fileObj pytypes.Object, info openMode, buffering int,
	encoding, errorsObj, newline pytypes.Object, closefd, lineBuffering bool) (*Stream, error) {
	raw, err := openRawFile(fileObj, info, closefd)
	if err != nil {
		return nil, err
	}
	return finishOpen(raw, info, buffering, encoding, errorsObj, newline,
		closefd, lineBuffering)
}

// finishOpen wraps an opened raw stream in the buffered and text layers.
func finishOpen(raw *Stream, info openMode, buffering int,
	encoding, errorsObj, newline pytypes.Object, closefd, lineBuffering bool) (*Stream, error) {
	if info.binary {
		if buffering == 0 {
			return raw, nil
		}
		size := buffering
		if size < 0 {
			size = defaultBufferSize
		}
		return wrapBuffered(raw, size), nil
	}
	size := buffering
	if size <= 0 {
		size = defaultBufferSize
	}
	buf := wrapBuffered(raw, size)
	text, err := newTextIOWrapper(buf, encoding, errorsObj, newline, lineBuffering, false)
	if err != nil {
		// Closing the buffer releases the OS file opened above; the close
		// error cannot change the validation error being returned.
		_ = buf.closeStream()
		return nil, err
	}
	text.nameObj = raw.nameObj
	text.modeStr = info.canonical
	return text, nil
}

// openRawFile opens the path (or wraps the fd) as a FileIO Stream.
func openRawFile(fileObj pytypes.Object, info openMode, closefd bool) (*Stream, error) {
	var (
		f    *os.File
		name = fileObj
		err  error
	)
	switch v := fileObj.(type) {
	case pytypes.String, pytypes.Bytes:
		if !closefd {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"Cannot use closefd=False with file name")
		}
		path, _ := pathString(v)
		f, err = os.OpenFile(path, osFlags(info), 0666)
		if err != nil {
			return nil, osError(err, fileObj)
		}
		if fi, statErr := f.Stat(); statErr == nil && fi.IsDir() {
			// Closing a file we just opened; the close error cannot change
			// the IsADirectoryError returned below.
			_ = f.Close()
			return nil, osError(&os.PathError{Op: "open", Path: path, Err: syscall.EISDIR}, fileObj)
		}
	case pytypes.Int:
		// SMOKE-FIX: phase 63's carried Lib/fileinput.py inplace mode calls
		// os.fdopen(fd), which delegates to io.open(fd, ...); io.open
		// rejected integer file descriptors with a TypeError. Wrap the fd in
		// an os.File stream as CPython's FileIO does.
		fd := int(v)
		if fd < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"negative file descriptor")
		}
		f = os.NewFile(uintptr(fd), fmt.Sprintf("%d", fd))
		if f == nil {
			return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
		}
		name = fileObj
		if !closefd {
			// closefd=False means the stream must not close the caller's fd.
			// os.File.Close would close it, so duplicate it and close the
			// duplicate instead.
			dupfd, err := syscall.Dup(fd)
			if err != nil {
				return nil, osError(err, nil)
			}
			f = os.NewFile(uintptr(dupfd), fmt.Sprintf("%d", dupfd))
			closefd = true
		}
		return &Stream{
			kind:      kindFileIO,
			typ:       FileIOType,
			file:      f,
			closefd:   closefd,
			fileFlags: info.perm,
			nameObj:   name,
			modeStr:   string(info.action) + "b" + plusSuffix(info.plus),
		}, nil
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, bytes or os.PathLike object, not %s", fileObj.Type().Name)
	}
	return &Stream{
		kind:      kindFileIO,
		typ:       FileIOType,
		file:      f,
		closefd:   closefd,
		fileFlags: info.perm,
		nameObj:   name,
		modeStr:   string(info.action) + "b" + plusSuffix(info.plus),
	}, nil
}

// plusSuffix returns "+" when plus is set.
func plusSuffix(plus bool) string {
	if plus {
		return "+"
	}
	return ""
}

// wrapBuffered wraps raw in the buffered class implied by its mode bits.
func wrapBuffered(raw *Stream, bufferSize int) *Stream {
	readable := raw.fileFlags&FileRead != 0
	writable := raw.fileFlags&FileWrite != 0
	var k kind
	var typ *pytypes.Type
	switch {
	case readable && writable:
		k, typ = kindBufferedRandom, BufferedRandomType
	case writable:
		k, typ = kindBufferedWriter, BufferedWriterType
	default:
		k, typ = kindBufferedReader, BufferedReaderType
	}
	return &Stream{
		kind:       k,
		typ:        typ,
		raw:        raw,
		bufferSize: bufferSize,
	}
}

// OpenFD wraps an already-open OS file as an open() stream. os.fdopen calls
// it so the OS module's file objects use the _io stack too.
func OpenFD(f *os.File, name pytypes.Object, mode string, buffering int,
	encoding pytypes.Object) (pytypes.Object, error) {
	info, err := parseOpenMode(mode)
	if err != nil {
		return nil, err
	}
	raw := &Stream{
		kind:      kindFileIO,
		typ:       FileIOType,
		file:      f,
		closefd:   true,
		fileFlags: info.perm,
		nameObj:   name,
		modeStr:   string(info.action) + "b" + plusSuffix(info.plus),
	}
	if info.binary {
		if buffering == 0 {
			return raw, nil
		}
		size := buffering
		if size < 0 {
			size = defaultBufferSize
		}
		return wrapBuffered(raw, size), nil
	}
	if buffering == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"can't have unbuffered text I/O")
	}
	lineBuffering := buffering == 1
	size := buffering
	if size <= 0 || size == 1 {
		size = defaultBufferSize
	}
	buf := wrapBuffered(raw, size)
	text, err := newTextIOWrapper(buf, encoding, pytypes.None, pytypes.None, lineBuffering, false)
	if err != nil {
		_ = buf.closeStream()
		return nil, err
	}
	text.nameObj = name
	text.modeStr = info.canonical
	return text, nil
}

// openCode implements _io.open_code(path): open a file for binary reading.
func openCode(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var path pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "open_code", 1, 1, &path); err != nil {
		return nil, err
	}
	switch path.(type) {
	case pytypes.String, pytypes.Bytes:
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, bytes or os.PathLike object, not %s", path.Type().Name)
	}
	info, err := parseOpenMode("rb")
	if err != nil {
		return nil, err
	}
	raw, err := openRawFile(path, info, true)
	if err != nil {
		return nil, err
	}
	return wrapBuffered(raw, defaultBufferSize), nil
}

// textEncoding implements _io.text_encoding(encoding, stacklevel=2). In
// gpython the warning machinery does not exist yet (phase 56), so None maps
// to "utf-8" in UTF-8 mode and "locale" otherwise, and any explicit value is
// returned unchanged, matching CPython 3.15.2's measured results.
func textEncoding(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		encoding   pytypes.Object
		stacklevel pytypes.Object = pytypes.Int(2)
	)
	if err := pytypes.UnpackTuple(args, kwargs, "text_encoding", 1, 2, &encoding, &stacklevel); err != nil {
		return nil, err
	}
	if encoding == pytypes.None {
		if pycodec.UTF8Mode() {
			return pytypes.String("utf-8"), nil
		}
		return pytypes.String("locale"), nil
	}
	return encoding, nil
}
