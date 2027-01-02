// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Pseudo-terminal operations for the posix accelerator.

package os

import (
	stdos "os"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// ptmxDevice is the Linux Unix98 pty master device.
const ptmxDevice = "/dev/ptmx"

// posixOpenPT implements posix_openpt(oflag).
func posixOpenPT(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"posix_openpt() takes exactly one argument (%d given)", len(args))
	}
	flags, err := intArg("posix_openpt", args[0])
	if err != nil {
		return nil, err
	}
	fd, err := syscall.Open(ptmxDevice, flags, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(fd), nil
}

// posixGrantpt implements grantpt(fd).
func posixGrantpt(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"grantpt() takes exactly one argument (%d given)", len(args))
	}
	if _, err := fdArg("grantpt", args[0]); err != nil {
		return nil, err
	}
	// On Linux the pty slave ownership is set by the kernel/devpts; grantpt
	// has nothing to do and succeeds.
	return pytypes.None, nil
}

// posixUnlockpt implements unlockpt(fd).
func posixUnlockpt(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unlockpt() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("unlockpt", args[0])
	if err != nil {
		return nil, err
	}
	var lock int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		0x40045431, uintptr(unsafe.Pointer(&lock))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// ptsName returns the slave pty name for a master fd.
func ptsName(fd int) (string, error) {
	var n uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		0x80045430, uintptr(unsafe.Pointer(&n))); errno != 0 {
		return "", errno
	}
	return "/dev/pts/" + strconv.Itoa(int(n)), nil
}

// posixPtsname implements ptsname(fd).
func posixPtsname(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"ptsname() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("ptsname", args[0])
	if err != nil {
		return nil, err
	}
	name, err := ptsName(fd)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.String(name), nil
}

// winsizePty is struct winsize for the pty ioctls.
type winsizePty struct {
	Row, Col, Xpixel, Ypixel uint16
}

// posixOpenpty implements openpty() returning (master_fd, slave_fd).
func posixOpenpty(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"openpty() takes no arguments (%d given)", len(args))
	}
	master, err := syscall.Open(ptmxDevice, syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	var lock int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(master),
		0x40045431, uintptr(unsafe.Pointer(&lock))); errno != 0 {
		_ = syscall.Close(master)
		return nil, osErr(errno, nil)
	}
	name, err := ptsName(master)
	if err != nil {
		_ = syscall.Close(master)
		return nil, osErr(err, nil)
	}
	slave, err := syscall.Open(name, syscall.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		_ = syscall.Close(master)
		return nil, osErr(err, nil)
	}
	return pytypes.Tuple{pytypes.Int(master), pytypes.Int(slave)}, nil
}

// posixForkpty implements forkpty(). gpython cannot return twice from fork,
// so forkpty reports ENOSYS. FIXME phase 64: the fork contract belongs to
// phase 64.
func posixForkpty(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "forkpty() takes no arguments")
	}
	return nil, pytypes.NewOSError(int(syscall.ENOSYS),
		pytypes.OSErrorStrerror(int(syscall.ENOSYS)), nil)
}

// posixLoginTty implements login_tty(fd).
func posixLoginTty(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"login_tty() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("login_tty", args[0])
	if err != nil {
		return nil, err
	}
	if _, err := syscall.Setsid(); err != nil {
		return nil, osErr(err, nil)
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		syscall.TIOCSCTTY, 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	for _, target := range []int{0, 1, 2} {
		if fd != target {
			if err := syscall.Dup2(fd, target); err != nil {
				return nil, osErr(err, nil)
			}
		}
	}
	if fd > 2 {
		_ = syscall.Close(fd)
	}
	return pytypes.None, nil
}

// posixTcgetpgrp implements tcgetpgrp(fd).
func posixTcgetpgrp(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcgetpgrp() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("tcgetpgrp", args[0])
	if err != nil {
		return nil, err
	}
	var pgrp int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&pgrp))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(pgrp), nil
}

// posixTcsetpgrp implements tcsetpgrp(fd, pgid).
func posixTcsetpgrp(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetpgrp() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("tcsetpgrp", args[0])
	if err != nil {
		return nil, err
	}
	pgid, err := intArg("tcsetpgrp", args[1])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		syscall.TIOCSPGRP, uintptr(unsafe.Pointer(&pgid))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixTtyname implements ttyname(fd).
func posixTtyname(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"ttyname() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("ttyname", args[0])
	if err != nil {
		return nil, err
	}
	link, err := stdos.Readlink("/proc/self/fd/" + strconv.Itoa(fd))
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.String(link), nil
}
