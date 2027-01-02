// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sendfile, copy_file_range, splice, fadvise, fallocate and lockf for posix.

package os

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixSendfile implements sendfile(out_fd, in_fd, offset, count).
func posixSendfile(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"sendfile() takes exactly 4 arguments (%d given)", len(args))
	}
	outFd, err := fdArg("sendfile", args[0])
	if err != nil {
		return nil, err
	}
	inFd, err := fdArg("sendfile", args[1])
	if err != nil {
		return nil, err
	}
	count, err := intArg("sendfile", args[3])
	if err != nil {
		return nil, err
	}
	var off int64 = -1
	if args[2] != pytypes.Object(pytypes.None) {
		off, err = int64Arg("sendfile", args[2])
		if err != nil {
			return nil, err
		}
	}
	n, err := syscall.Sendfile(outFd, inFd, &off, count)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(n), nil
}

// posixCopyFileRange implements copy_file_range(src, dst, count, offset_src=None, offset_dst=None).
func posixCopyFileRange(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 3 || len(args) > 5 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"copy_file_range() takes 3 to 5 arguments (%d given)", len(args))
	}
	src, err := fdArg("copy_file_range", args[0])
	if err != nil {
		return nil, err
	}
	dst, err := fdArg("copy_file_range", args[1])
	if err != nil {
		return nil, err
	}
	count, err := intArg("copy_file_range", args[2])
	if err != nil {
		return nil, err
	}
	var offIn, offOut int64
	var pIn, pOut uintptr
	if len(args) >= 4 && args[3] != pytypes.Object(pytypes.None) {
		offIn, err = int64Arg("copy_file_range", args[3])
		if err != nil {
			return nil, err
		}
		pIn = uintptr(unsafe.Pointer(&offIn))
	}
	if len(args) >= 5 && args[4] != pytypes.Object(pytypes.None) {
		offOut, err = int64Arg("copy_file_range", args[4])
		if err != nil {
			return nil, err
		}
		pOut = uintptr(unsafe.Pointer(&offOut))
	}
	n, _, errno := syscall.Syscall6(326, // SYS_COPY_FILE_RANGE on linux/amd64
		uintptr(src), uintptr(dst), pIn, pOut, uintptr(count), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(n), nil
}

// posixSplice implements splice(src, dst, count, offset_src=None, offset_dst=None).
func posixSplice(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 3 || len(args) > 5 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"splice() takes 3 to 5 arguments (%d given)", len(args))
	}
	src, err := fdArg("splice", args[0])
	if err != nil {
		return nil, err
	}
	dst, err := fdArg("splice", args[1])
	if err != nil {
		return nil, err
	}
	count, err := intArg("splice", args[2])
	if err != nil {
		return nil, err
	}
	var offIn, offOut int64
	var pIn, pOut uintptr
	if len(args) >= 4 && args[3] != pytypes.Object(pytypes.None) {
		offIn, err = int64Arg("splice", args[3])
		if err != nil {
			return nil, err
		}
		pIn = uintptr(unsafe.Pointer(&offIn))
	}
	if len(args) >= 5 && args[4] != pytypes.Object(pytypes.None) {
		offOut, err = int64Arg("splice", args[4])
		if err != nil {
			return nil, err
		}
		pOut = uintptr(unsafe.Pointer(&offOut))
	}
	n, _, errno := syscall.Syscall6(275, // SYS_SPLICE on linux/amd64
		uintptr(src), pIn, uintptr(dst), pOut, uintptr(count), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(n), nil
}

// posixPosixFadvise implements posix_fadvise(fd, offset, length, advice).
func posixPosixFadvise(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"posix_fadvise() takes exactly 4 arguments (%d given)", len(args))
	}
	fd, err := fdArg("posix_fadvise", args[0])
	if err != nil {
		return nil, err
	}
	off, err := int64Arg("posix_fadvise", args[1])
	if err != nil {
		return nil, err
	}
	length, err := int64Arg("posix_fadvise", args[2])
	if err != nil {
		return nil, err
	}
	advice, err := intArg("posix_fadvise", args[3])
	if err != nil {
		return nil, err
	}
	_, _, errno := syscall.Syscall6(221, // SYS_FADVISE64 on linux/amd64
		uintptr(fd), uintptr(off), uintptr(length), uintptr(advice), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixPosixFallocate implements posix_fallocate(fd, offset, length).
func posixPosixFallocate(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"posix_fallocate() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("posix_fallocate", args[0])
	if err != nil {
		return nil, err
	}
	off, err := int64Arg("posix_fallocate", args[1])
	if err != nil {
		return nil, err
	}
	length, err := int64Arg("posix_fallocate", args[2])
	if err != nil {
		return nil, err
	}
	_, _, errno := syscall.Syscall6(285, // SYS_FALLOCATE on linux/amd64
		uintptr(fd), 0, uintptr(off), uintptr(length), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixLockf implements lockf(fd, command, length=0, start=0, whence=0).
func posixLockf(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 5 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"lockf() takes 2 to 5 arguments (%d given)", len(args))
	}
	fd, err := fdArg("lockf", args[0])
	if err != nil {
		return nil, err
	}
	cmd, err := intArg("lockf", args[1])
	if err != nil {
		return nil, err
	}
	length, start, whence := int64(0), int64(0), 0
	if len(args) >= 3 {
		length, err = int64Arg("lockf", args[2])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 4 {
		start, err = int64Arg("lockf", args[3])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 5 {
		whence, err = intArg("lockf", args[4])
		if err != nil {
			return nil, err
		}
	}
	var typeVal int16
	var fcntlCmd int
	switch cmd {
	case 0:
		typeVal = int16(posixConstants["F_UNLCK"])
		fcntlCmd = posixConstants["F_SETLK"]
	case 1:
		typeVal = int16(posixConstants["F_WRLCK"])
		fcntlCmd = posixConstants["F_SETLK"]
	case 2:
		typeVal = int16(posixConstants["F_WRLCK"])
		fcntlCmd = posixConstants["F_SETLKW"]
	case 3:
		typeVal = int16(posixConstants["F_RDLCK"])
		fcntlCmd = posixConstants["F_SETLK"]
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unrecognized lockf command: %d", cmd)
	}
	lk := syscall.Flock_t{Type: typeVal, Whence: int16(whence), Start: start, Len: length}
	if err := syscall.FcntlFlock(uintptr(fd), fcntlCmd, &lk); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}
