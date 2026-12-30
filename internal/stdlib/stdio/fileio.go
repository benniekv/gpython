// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// FileIO: the raw unbuffered OS file stream, and the open()/FileIO mode
// parsers.

package stdio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// openMode is the parsed form of an open() or FileIO() mode string.
type openMode struct {
	action       rune
	perm         FileMode
	binary       bool
	textExplicit bool
	plus         bool
	truncate     bool
	exclusive    bool
	appendMode   bool
	canonical    string
}

// parseOpenMode parses the full open() mode string with CPython 3.15's
// measured validation order and error texts.
func parseOpenMode(mode string) (openMode, error) {
	var info openMode
	var action rune
	actions := 0
	hasB, hasT, seenPlus, seenB := false, false, false, false
	for _, c := range mode {
		switch c {
		case 'r', 'w', 'x', 'a':
			action = c
			actions++
		case 'b':
			if seenB {
				return info, pytypes.ExceptionNewf(pytypes.ValueError, "invalid mode: '%s'", mode)
			}
			seenB = true
			hasB = true
		case 't':
			hasT = true
		case '+':
			if seenPlus {
				return info, pytypes.ExceptionNewf(pytypes.ValueError, "invalid mode: '%s'", mode)
			}
			seenPlus = true
		default:
			return info, pytypes.ExceptionNewf(pytypes.ValueError, "invalid mode: '%s'", mode)
		}
	}
	if hasB && hasT {
		return info, pytypes.ExceptionNewf(pytypes.ValueError, "can't have text and binary mode at once")
	}
	if actions > 1 {
		return info, pytypes.ExceptionNewf(pytypes.ValueError,
			"must have exactly one of create/read/write/append mode")
	}
	if actions == 0 {
		return info, pytypes.ExceptionNewf(pytypes.ValueError,
			"Must have exactly one of create/read/write/append mode and at most one plus")
	}
	info.action = action
	info.binary = hasB
	info.textExplicit = hasT
	info.plus = seenPlus
	switch action {
	case 'r':
		info.perm = FileRead
	case 'w':
		info.perm = FileWrite
		info.truncate = true
	case 'x':
		info.perm = FileWrite
		info.exclusive = true
	case 'a':
		info.perm = FileWrite
		info.appendMode = true
	}
	if seenPlus {
		info.perm |= FileReadWrite
	}
	info.canonical = string(action)
	if hasB {
		info.canonical += "b"
	}
	if hasT {
		info.canonical += "t"
	}
	if seenPlus {
		info.canonical += "+"
	}
	if !hasB {
		info.perm |= FileText
	} else {
		info.perm |= FileBinary
	}
	return info, nil
}

// parseFileIOMode parses FileIO's raw-mode spelling. FileIO accepts only
// r/w/x/a, b, + (no t), ignores repeated b, and reports "invalid mode: X"
// without quotes, as measured on CPython 3.15.2.
func parseFileIOMode(mode string) (openMode, error) {
	var info openMode
	var action rune
	actions := 0
	plusCount := 0
	for _, c := range mode {
		switch c {
		case 'r', 'w', 'x', 'a':
			action = c
			actions++
		case 'b':
			// FileIO ignores repeated b characters, matching CPython.
		case '+':
			plusCount++
		default:
			return info, pytypes.ExceptionNewf(pytypes.ValueError, "invalid mode: %s", mode)
		}
	}
	if actions > 1 || actions == 0 || plusCount > 1 {
		return info, pytypes.ExceptionNewf(pytypes.ValueError,
			"Must have exactly one of create/read/write/append mode and at most one plus")
	}
	info.action = action
	info.binary = true
	info.plus = plusCount == 1
	switch action {
	case 'r':
		info.perm = FileRead
	case 'w':
		info.perm = FileWrite
		info.truncate = true
	case 'x':
		info.perm = FileWrite
		info.exclusive = true
	case 'a':
		info.perm = FileWrite
		info.appendMode = true
	}
	if info.plus {
		info.perm |= FileReadWrite
	}
	info.canonical = string(action) + "b"
	if info.plus {
		info.canonical += "+"
	}
	info.perm |= FileBinary
	return info, nil
}

// FileModeFrom parses a mode string into the historic FileMode bit set. It is
// kept for internal/pyio compatibility and uses the open() parser.
func FileModeFrom(mode string) (perm FileMode, trunc, excl bool, err error) {
	info, err := parseOpenMode(mode)
	if err != nil {
		return 0, false, false, err
	}
	return info.perm, info.truncate, info.exclusive, nil
}

// osFlags converts a parsed mode into os.OpenFile flags.
func osFlags(info openMode) int {
	var flags int
	switch {
	case info.perm&FileReadWrite == FileReadWrite:
		flags = os.O_RDWR
	case info.perm&FileWrite != 0:
		flags = os.O_WRONLY
	default:
		flags = os.O_RDONLY
	}
	if info.exclusive {
		flags |= os.O_CREATE | os.O_EXCL
	} else if info.perm&FileWrite != 0 {
		flags |= os.O_CREATE
		if info.truncate {
			flags |= os.O_TRUNC
		}
	}
	if info.appendMode {
		flags |= os.O_APPEND
	}
	return flags
}

// FileIONew constructs a FileIO object from the Python constructor arguments.
func FileIONew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return newFileIO(metatype, args, kwargs,
		[]string{"file", "mode", "closefd", "opener"}, "FileIO")
}

// newFileIO implements FileIO(...). open() uses openStream directly instead
// so it shares one argument parser with the text keyword arguments.
func newFileIO(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict,
	kwlist []string, name string) (pytypes.Object, error) {
	var (
		fileObj pytypes.Object
		modeObj pytypes.Object = pytypes.String("r")
		closefd pytypes.Object = pytypes.Bool(true)
		opener  pytypes.Object = pytypes.None
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|spO:"+name, kwlist,
		&fileObj, &modeObj, &closefd, &opener); err != nil {
		return nil, err
	}
	mode, ok := modeObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() argument 2 must be str, not %s", name, modeObj.Type().Name)
	}
	info, err := parseFileIOMode(string(mode))
	if err != nil {
		return nil, err
	}
	if opener != pytypes.None {
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError, "opener not implemented yet")
	}

	var (
		f       *os.File
		nameObj pytypes.Object
	)
	switch v := fileObj.(type) {
	case pytypes.String, pytypes.Bytes:
		if closefd != pytypes.Bool(true) {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"Cannot use closefd=False with file name")
		}
		path, _ := pathString(v)
		nameObj = v
		f, err = os.OpenFile(path, osFlags(info), 0666)
		if err != nil {
			return nil, osError(err, nameObj)
		}
		if fi, statErr := f.Stat(); statErr == nil && fi.IsDir() {
			// Closing a file we just opened; the close error cannot change
			// the IsADirectoryError returned below.
			_ = f.Close()
			return nil, osError(&os.PathError{Op: "open", Path: path, Err: syscall.EISDIR}, nameObj)
		}
	case pytypes.Int:
		fd := uintptr(v)
		nameObj = v
		f = os.NewFile(fd, fmt.Sprint(int(v)))
		if f == nil {
			return nil, pytypes.ExceptionNewf(pytypes.OSError, "[Errno 9] Bad file descriptor")
		}
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, bytes or os.PathLike object, not %s", fileObj.Type().Name)
	}
	return &Stream{
		kind:      kindFileIO,
		typ:       FileIOType,
		file:      f,
		closefd:   closefd == pytypes.Bool(true),
		fileFlags: info.perm,
		nameObj:   nameObj,
		modeStr:   info.canonical,
	}, nil
}

// FileIORead implements FileIO.read(size=-1).
func (s *Stream) fileIORead(n int64) (pytypes.Object, error) {
	if err := s.checkReadable("read"); err != nil {
		return nil, err
	}
	if n == 0 {
		return pytypes.Bytes{}, nil
	}
	var data []byte
	var err error
	if n < 0 {
		data, err = readAllFile(s.file)
	} else {
		data = make([]byte, n)
		var got int
		got, err = s.file.Read(data)
		data = data[:got]
		if errors.Is(err, io.EOF) && got >= 0 {
			err = nil
		}
	}
	if err != nil {
		return nil, osError(err, s.nameOrPath())
	}
	return pytypes.Bytes(data), nil
}

// readAllFile reads the rest of an OS file into memory, returning io.EOF as
// success.
func readAllFile(f *os.File) ([]byte, error) {
	var out []byte
	buf := make([]byte, 32*1024)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			out = append(out, buf[:n]...)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return out, nil
			}
			return nil, err
		}
	}
}

// fileIOWrite writes bytes to the OS file.
func (s *Stream) fileIOWrite(b []byte) (int, error) {
	if err := s.checkWritable("write"); err != nil {
		return 0, err
	}
	n, err := s.file.Write(b)
	if err != nil {
		return 0, osError(err, s.nameOrPath())
	}
	return n, nil
}

// fileIOSeek seeks the OS file and returns the new position.
func (s *Stream) fileIOSeek(offset int64, whence int) (int64, error) {
	if err := s.checkClosed("seek"); err != nil {
		return 0, err
	}
	if whence != 0 && whence != 1 && whence != 2 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid whence (%d, should be 0, 1 or 2)", whence)
	}
	if whence == 0 && offset < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "negative seek value %d", offset)
	}
	pos, err := s.file.Seek(offset, whence)
	if err != nil {
		return 0, osError(err, s.nameOrPath())
	}
	return pos, nil
}

// fileIOTell returns the current OS file offset.
func (s *Stream) fileIOTell() (int64, error) {
	if err := s.checkClosed("tell"); err != nil {
		return 0, err
	}
	pos, err := s.file.Seek(0, 1)
	if err != nil {
		return 0, osError(err, s.nameOrPath())
	}
	return pos, nil
}

// fileIOTruncate truncates the file to size (or the current position).
func (s *Stream) fileIOTruncate(size int64, hasSize bool) (int64, error) {
	if err := s.checkClosed("truncate"); err != nil {
		return 0, err
	}
	if !hasSize {
		pos, err := s.file.Seek(0, 1)
		if err != nil {
			return 0, osError(err, s.nameOrPath())
		}
		size = pos
	}
	if err := s.file.Truncate(size); err != nil {
		return 0, osError(err, s.nameOrPath())
	}
	return size, nil
}

// fileIOFileno returns the OS file descriptor.
func (s *Stream) fileIOFileno() (int, error) {
	if err := s.checkClosed("fileno"); err != nil {
		return 0, err
	}
	return int(s.file.Fd()), nil
}
