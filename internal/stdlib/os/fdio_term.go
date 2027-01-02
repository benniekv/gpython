// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Terminal descriptor helpers for posix.

package os

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixCtermid implements ctermid().
func posixCtermid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "ctermid() takes no arguments")
	}
	return pytypes.String("/dev/tty"), nil
}

// posixDeviceEncoding implements device_encoding(fd).
func posixDeviceEncoding(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"device_encoding() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("device_encoding", args[0])
	if err != nil {
		return nil, err
	}
	if !isattyFD(fd) {
		return pytypes.None, nil
	}
	return pytypes.String("utf-8"), nil
}

// posixGetTerminalSize implements get_terminal_size(fd=1).
func posixGetTerminalSize(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_terminal_size() takes at most 1 argument (%d given)", len(args))
	}
	fd := 1
	if len(args) == 1 && args[0] != pytypes.Object(pytypes.None) {
		var err error
		fd, err = fdArg("get_terminal_size", args[0])
		if err != nil {
			return nil, err
		}
	}
	var ws winsizeT
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(0x5413), uintptr(unsafe.Pointer(&ws))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pystructNewTerminalSize(int(ws.Col), int(ws.Row)), nil
}

// winsizeT mirrors struct winsize for TIOCGWINSZ.
type winsizeT struct {
	Row, Col, Xpixel, Ypixel uint16
}

// pystructNewTerminalSize builds os.terminal_size via pystructseq.
func pystructNewTerminalSize(cols, lines int) pytypes.Object {
	return newTerminalSize(cols, lines)
}

// isattyFD reports whether fd is a terminal using the TCGETS ioctl.
func isattyFD(fd int) bool {
	var t syscall.Termios
	// SMOKE-FIX: phase 63's carried Lib/pty.py calls os.isatty on a pty; the
	// TCGETS lookup in posixConstants missed (TCGETS lives in termios) and the
	// zero request made every isatty return False. TCGETS is 0x5401 on Linux.
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(0x5401), uintptr(unsafe.Pointer(&t)))
	return errno == 0
}

// _ keeps strconv referenced for the descriptor name helper.
