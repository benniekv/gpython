// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// File-descriptor open/close, pipes, reads, writes and seeks for posix.

package os

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixOpen implements open(path, flags, mode=0o777, *, dir_fd=None).
func posixOpen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"open() takes 2 or 3 arguments (%d given)", len(args))
	}
	if err := checkKeywords("open", kwargs, "path", "flags", "mode", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("open", args[0])
	if err != nil {
		return nil, err
	}
	flags, err := intArg("open", args[1])
	if err != nil {
		return nil, err
	}
	mode := 0o777
	if len(args) == 3 {
		mode, err = intArg("open", args[2])
		if err != nil {
			return nil, err
		}
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	var fd int
	if dirfd == atFdcwd {
		fd, err = syscall.Open(path, flags, uint32(mode))
	} else {
		fd, err = syscall.Openat(dirfd, path, flags, uint32(mode))
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	// PEP 446: newly created file descriptors are non-inheritable.
	syscall.CloseOnExec(fd)
	return pytypes.Int(fd), nil
}

// posixClose implements close(fd).
func posixClose(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"close() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("close", args[0])
	if err != nil {
		return nil, err
	}
	if err := syscall.Close(fd); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixCloserange implements closerange(fd_low, fd_high).
func posixCloserange(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"closerange() takes exactly 2 arguments (%d given)", len(args))
	}
	low, err := intArg("closerange", args[0])
	if err != nil {
		return nil, err
	}
	high, err := intArg("closerange", args[1])
	if err != nil {
		return nil, err
	}
	for fd := low; fd < high; fd++ {
		// Errors are ignored, matching CPython's close_range fallback.
		_ = syscall.Close(fd)
	}
	return pytypes.None, nil
}

// posixDup implements dup(fd).
func posixDup(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dup() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("dup", args[0])
	if err != nil {
		return nil, err
	}
	nfd, err := syscall.Dup(fd)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(nfd), nil
}

// posixDup2 implements dup2(fd, fd2, inheritable=True).
func posixDup2(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dup2() takes 2 or 3 arguments (%d given)", len(args))
	}
	if err := checkKeywords("dup2", kwargs, "fd", "fd2", "inheritable"); err != nil {
		return nil, err
	}
	oldfd, err := fdArg("dup2", args[0])
	if err != nil {
		return nil, err
	}
	newfd, err := fdArg("dup2", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Dup2(oldfd, newfd); err != nil {
		return nil, osErr(err, nil)
	}
	inherit := true
	if len(args) == 3 {
		inherit, err = optionalBool(args[2], true)
		if err != nil {
			return nil, err
		}
	} else if v, ok := kwargs.Get("inheritable"); ok {
		inherit, err = optionalBool(v, true)
		if err != nil {
			return nil, err
		}
	}
	syscall.CloseOnExec(newfd)
	if inherit {
		_, _ = fcntlInt(newfd, syscall.F_SETFD, 0)
	}
	return pytypes.Int(newfd), nil
}

// posixPipe implements pipe().
func posixPipe(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pipe() takes no arguments (%d given)", len(args))
	}
	var fds [2]int
	if err := syscall.Pipe(fds[:]); err != nil {
		return nil, osErr(err, nil)
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	return pytypes.Tuple{pytypes.Int(fds[0]), pytypes.Int(fds[1])}, nil
}

// posixPipe2 implements pipe2(flags).
func posixPipe2(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pipe2() takes exactly one argument (%d given)", len(args))
	}
	flags, err := intArg("pipe2", args[0])
	if err != nil {
		return nil, err
	}
	var fds [2]int32
	_, _, errno := syscall.Syscall(293, // SYS_PIPE2 on linux/amd64
		uintptr(unsafe.Pointer(&fds[0])), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{pytypes.Int(fds[0]), pytypes.Int(fds[1])}, nil
}

// posixRead implements read(fd, length).
func posixRead(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"read() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("read", args[0])
	if err != nil {
		return nil, err
	}
	length, err := intArg("read", args[1])
	if err != nil {
		return nil, err
	}
	if length < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "negative read length")
	}
	buf := make([]byte, length)
	n, err := syscall.Read(fd, buf)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Bytes(buf[:n]), nil
}

// posixWrite implements write(fd, data).
func posixWrite(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"write() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("write", args[0])
	if err != nil {
		return nil, err
	}
	n, err := syscall.Write(fd, bytesArg(args[1]))
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(n), nil
}

// bytesArg returns a bytes-like argument as a Go byte slice.
func bytesArg(obj pytypes.Object) []byte {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return []byte(v)
	case pytypes.String:
		return []byte(v)
	}
	return nil
}

// posixPread implements pread(fd, length, offset).
func posixPread(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pread() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("pread", args[0])
	if err != nil {
		return nil, err
	}
	length, err := intArg("pread", args[1])
	if err != nil {
		return nil, err
	}
	offset, err := int64Arg("pread", args[2])
	if err != nil {
		return nil, err
	}
	buf := make([]byte, length)
	n, err := syscall.Pread(fd, buf, offset)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Bytes(buf[:n]), nil
}

// posixPwrite implements pwrite(fd, buffer, offset).
func posixPwrite(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pwrite() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("pwrite", args[0])
	if err != nil {
		return nil, err
	}
	offset, err := int64Arg("pwrite", args[2])
	if err != nil {
		return nil, err
	}
	n, err := syscall.Pwrite(fd, bytesArg(args[1]), offset)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(n), nil
}

// posixLseek implements lseek(fd, position, how).
func posixLseek(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"lseek() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("lseek", args[0])
	if err != nil {
		return nil, err
	}
	pos, err := int64Arg("lseek", args[1])
	if err != nil {
		return nil, err
	}
	how, err := intArg("lseek", args[2])
	if err != nil {
		return nil, err
	}
	res, err := syscall.Seek(fd, pos, how)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(res), nil
}

// posixFtruncate implements ftruncate(fd, length).
func posixFtruncate(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"ftruncate() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("ftruncate", args[0])
	if err != nil {
		return nil, err
	}
	length, err := int64Arg("ftruncate", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Ftruncate(fd, length); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixFsync implements fsync(fd).
func posixFsync(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fsync() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("fsync", args[0])
	if err != nil {
		return nil, err
	}
	if err := syscall.Fsync(fd); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixFdatasync implements fdatasync(fd).
func posixFdatasync(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fdatasync() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("fdatasync", args[0])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_FDATASYNC, uintptr(fd), 0, 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixIsatty implements isatty(fd).
func posixIsatty(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"isatty() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("isatty", args[0])
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(isattyFD(fd)), nil
}
