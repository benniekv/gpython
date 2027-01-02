// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package fcntl implements CPython 3.15's fcntl accelerator module.
//
// The module exposes the measured constants and fcntl, ioctl, flock and lockf,
// matching Modules/fcntlmodule.c. Integer arguments go directly to the
// fcntl/ioctl syscalls and bytes arguments pass a pointer to their buffer.
package fcntl

import (
	"errors"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// fcntlModule is the fcntl module implementation.
var fcntlModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "fcntl",
		Doc:  "This module performs file control and I/O control on file descriptors.",
		// CPython loads fcntl from lib-dynload, so dir(fcntl) has __file__.
		FileDesc: "<builtin fcntl>",
	},
	CodeSrc: "del __builtins__\n",
}

// init builds the module globals and methods and registers fcntl.
func init() {
	items := make([]pytypes.DictItem, 0, len(fcntlConstants))
	for name, value := range fcntlConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	fcntlModule.Globals = pytypes.NewStringDictFromItems(append(items, pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin fcntl>")})...)
	fcntlModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("fcntl", fcntlFcntl, 0,
			"fcntl(fd, cmd, arg=0) -> int or bytes"),
		pytypes.MustNewMethod("ioctl", fcntlIoctl, 0,
			"ioctl(fd, request, arg=0, mutate_flag=True) -> int or bytes"),
		pytypes.MustNewMethod("flock", fcntlFlock, 0,
			"flock(fd, operation) -> None"),
		pytypes.MustNewMethod("lockf", fcntlLockf, 0,
			"lockf(fd, command, length=0, start=0, whence=0) -> None"),
	}
	pytypes.RegisterModule(fcntlModule)
}

// fdArg converts a file descriptor argument to a syscall uintptr.
func fdArg(name string, obj pytypes.Object) (uintptr, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return uintptr(n), nil
}

// intOrBuffer returns either an integer syscall argument or a byte buffer.
func intOrBuffer(name string, obj pytypes.Object) (uintptr, []byte, bool, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return 0, []byte(v), true, nil
	case pytypes.String:
		return 0, []byte(v), true, nil
	}
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"fcntl requires int or bytes, not %s", obj.Type().Name)
	}
	return uintptr(n), nil, false, nil
}

// fcntlFcntl implements fcntl(fd, cmd, arg=0).
func fcntlFcntl(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fcntl() takes 2 or 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("fcntl", args[0])
	if err != nil {
		return nil, err
	}
	cmd, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
	}
	var arg pytypes.Object = pytypes.Int(0)
	if len(args) == 3 {
		arg = args[2]
	}
	val, buf, isBuf, err := intOrBuffer("fcntl", arg)
	if err != nil {
		return nil, err
	}
	var argPtr uintptr
	if isBuf {
		if len(buf) > 0 {
			argPtr = uintptr(unsafe.Pointer(&buf[0]))
		}
	} else {
		argPtr = val
	}
	res, _, errno := syscall.Syscall(syscall.SYS_FCNTL, fd, uintptr(cmd), argPtr)
	if errno != 0 {
		return nil, pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), nil)
	}
	if isBuf {
		return pytypes.Bytes(buf), nil
	}
	return pytypes.Int(res), nil
}

// fcntlIoctl implements ioctl(fd, request, arg=0, mutate_flag=True).
func fcntlIoctl(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 4 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"ioctl() takes 2 to 4 arguments (%d given)", len(args))
	}
	fd, err := fdArg("ioctl", args[0])
	if err != nil {
		return nil, err
	}
	req, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
	}
	var arg pytypes.Object = pytypes.Int(0)
	if len(args) >= 3 {
		arg = args[2]
	}
	val, buf, isBuf, err := intOrBuffer("ioctl", arg)
	if err != nil {
		return nil, err
	}
	var argPtr uintptr
	if isBuf {
		if len(buf) > 0 {
			argPtr = uintptr(unsafe.Pointer(&buf[0]))
		}
	} else {
		argPtr = val
	}
	res, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(req), argPtr)
	if errno != 0 {
		return nil, pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), nil)
	}
	if isBuf {
		mutate := true
		if len(args) == 4 {
			if b, ok := args[3].(pytypes.Bool); ok {
				mutate = bool(b)
			}
		}
		if mutate {
			return pytypes.Bytes(buf), nil
		}
		return pytypes.None, nil
	}
	return pytypes.Int(res), nil
}

// fcntlFlock implements flock(fd, operation).
func fcntlFlock(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"flock() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("flock", args[0])
	if err != nil {
		return nil, err
	}
	op, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
	}
	if err := syscall.Flock(int(fd), op); err != nil {
		return nil, fcntlError(err)
	}
	return pytypes.None, nil
}

// fcntlLockf implements lockf(fd, command, length=0, start=0, whence=0).
func fcntlLockf(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 5 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"lockf() takes 2 to 5 arguments (%d given)", len(args))
	}
	fd, err := fdArg("lockf", args[0])
	if err != nil {
		return nil, err
	}
	cmd, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
	}
	length := int64(0)
	start := int64(0)
	whence := int64(0)
	if len(args) >= 3 {
		length, err = pytypes.MakeGoInt64(args[2])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 4 {
		start, err = pytypes.MakeGoInt64(args[3])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 5 {
		whence, err = pytypes.MakeGoInt64(args[4])
		if err != nil {
			return nil, err
		}
	}
	var lk syscall.Flock_t
	lk.Whence = int16(whence)
	lk.Start = start
	lk.Len = length
	// CPython's fcntl.lockf takes LOCK_UN/LOCK_SH/LOCK_EX optionally ORed
	// with LOCK_NB, not the F_ULOCK/F_LOCK/F_TLOCK/F_TEST numbers.
	nb := cmd&fcntlConstants["LOCK_NB"] != 0
	base := cmd &^ fcntlConstants["LOCK_NB"]
	fcntlCmd := fcntlConstants["F_SETLK"]
	if nb {
		fcntlCmd = fcntlConstants["F_SETLK"]
	}
	switch base {
	case fcntlConstants["LOCK_UN"]:
		if nb {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"unrecognized lockf argument")
		}
		lk.Type = int16(fcntlConstants["F_UNLCK"])
	case fcntlConstants["LOCK_SH"]:
		lk.Type = int16(fcntlConstants["F_RDLCK"])
	case fcntlConstants["LOCK_EX"]:
		lk.Type = int16(fcntlConstants["F_WRLCK"])
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"unrecognized lockf argument")
	}
	_ = fcntlCmd
	if err := syscall.FcntlFlock(fd, fcntlConstants["F_SETLK"], &lk); err != nil {
		return nil, fcntlError(err)
	}
	return pytypes.None, nil
}

// fcntlError converts a syscall error to the matching CPython OSError.
func fcntlError(err error) error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), nil)
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}
