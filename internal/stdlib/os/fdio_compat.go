// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Descriptor inheritance/blocking flags and vectored I/O for posix.

package os

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixGetInheritable implements get_inheritable(fd).
func posixGetInheritable(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_inheritable() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("get_inheritable", args[0])
	if err != nil {
		return nil, err
	}
	flags, err := fcntlInt(fd, syscall.F_GETFD, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.NewBool(flags&syscall.FD_CLOEXEC == 0), nil
}

// posixSetInheritable implements set_inheritable(fd, inheritable).
func posixSetInheritable(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"set_inheritable() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("set_inheritable", args[0])
	if err != nil {
		return nil, err
	}
	inherit, err := optionalBool(args[1], true)
	if err != nil {
		return nil, err
	}
	flags, err := fcntlInt(fd, syscall.F_GETFD, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	if inherit {
		flags &^= syscall.FD_CLOEXEC
	} else {
		flags |= syscall.FD_CLOEXEC
	}
	if _, err := fcntlInt(fd, syscall.F_SETFD, flags); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// fcntlInt issues one integer fcntl.
func fcntlInt(fd, cmd, arg int) (int, error) {
	res, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd),
		uintptr(cmd), uintptr(arg))
	if errno != 0 {
		return 0, errno
	}
	return int(res), nil
}

// posixGetBlocking implements get_blocking(fd).
func posixGetBlocking(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_blocking() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("get_blocking", args[0])
	if err != nil {
		return nil, err
	}
	flags, err := fcntlInt(fd, syscall.F_GETFL, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.NewBool(flags&syscall.O_NONBLOCK == 0), nil
}

// posixSetBlocking implements set_blocking(fd, blocking).
func posixSetBlocking(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"set_blocking() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("set_blocking", args[0])
	if err != nil {
		return nil, err
	}
	blocking, err := optionalBool(args[1], true)
	if err != nil {
		return nil, err
	}
	flags, err := fcntlInt(fd, syscall.F_GETFL, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	if blocking {
		flags &^= syscall.O_NONBLOCK
	} else {
		flags |= syscall.O_NONBLOCK
	}
	if _, err := fcntlInt(fd, syscall.F_SETFL, flags); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixReadv implements readv(fd, buffers).
func posixReadv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"readv() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("readv", args[0])
	if err != nil {
		return nil, err
	}
	seq, err := pytypes.SequenceTuple(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "readv() argument 2 must be an iterable")
	}
	var all []byte
	for _, item := range seq {
		length := 0
		if b, ok := item.(pytypes.Bytes); ok {
			length = len(b)
		} else if ba, ok := item.(*pytypes.ByteArray); ok {
			length = len(ba.SreBuffer())
		} else {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"a bytes-like object is required, not '%s'", item.Type().Name)
		}
		buf := make([]byte, length)
		n, err := syscall.Read(fd, buf)
		if err != nil {
			return nil, osErr(err, nil)
		}
		all = append(all, buf[:n]...)
		if n < length {
			break
		}
	}
	_ = unsafe.Pointer(nil)
	return pytypes.Tuple{pytypes.Int(len(all)), pytypes.Bytes(all)}, nil
}

// posixWritev implements writev(fd, buffers).
func posixWritev(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"writev() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("writev", args[0])
	if err != nil {
		return nil, err
	}
	seq, err := pytypes.SequenceTuple(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "writev() argument 2 must be an iterable")
	}
	total := 0
	for _, item := range seq {
		b := bytesArg(item)
		n, err := syscall.Write(fd, b)
		if err != nil {
			return nil, osErr(err, nil)
		}
		total += n
	}
	return pytypes.Int(total), nil
}

// posixPreadv implements preadv(fd, buffers, offset, flags=0).
func posixPreadv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 3 || len(args) > 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"preadv() takes 3 or 4 arguments (%d given)", len(args))
	}
	fd, err := fdArg("preadv", args[0])
	if err != nil {
		return nil, err
	}
	offset, err := int64Arg("preadv", args[2])
	if err != nil {
		return nil, err
	}
	seq, _ := pytypes.SequenceTuple(args[1])
	total := 0
	for _, item := range seq {
		length := len(bytesArg(item))
		buf := make([]byte, length)
		n, err := syscall.Pread(fd, buf, offset)
		if err != nil {
			return nil, osErr(err, nil)
		}
		offset += int64(n)
		total += n
		if n < length {
			break
		}
	}
	return pytypes.Int(total), nil
}

// posixPwritev implements pwritev(fd, buffers, offset, flags=0).
func posixPwritev(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 3 || len(args) > 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pwritev() takes 3 or 4 arguments (%d given)", len(args))
	}
	fd, err := fdArg("pwritev", args[0])
	if err != nil {
		return nil, err
	}
	offset, err := int64Arg("pwritev", args[2])
	if err != nil {
		return nil, err
	}
	seq, _ := pytypes.SequenceTuple(args[1])
	total := 0
	for _, item := range seq {
		b := bytesArg(item)
		n, err := syscall.Pwrite(fd, b, offset)
		if err != nil {
			return nil, osErr(err, nil)
		}
		offset += int64(n)
		total += n
	}
	return pytypes.Int(total), nil
}
