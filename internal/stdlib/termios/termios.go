// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package termios implements CPython 3.15's termios accelerator module.
//
// The module exposes the measured 234 Linux constants, termios.error and the
// eight terminal functions, matching Modules/termios.c. Termios state is the
// Linux ioctl struct termios carried in Go's syscall.Termios.
package termios

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// termiosError is the termios.error exception class, a direct Exception
// subclass whose __module__ is "termios".
var termiosError = pytypes.ExceptionType.NewType("error", "Termios error", nil, nil)

// termiosModule is the termios module implementation.
var termiosModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "termios",
		Doc:  "This module provides an interface to the Posix calls for tty I/O control.",
		// CPython loads termios from lib-dynload, so dir(termios) has __file__.
		FileDesc: "<builtin termios>",
	},
	CodeSrc: "del __builtins__\n",
}

// init builds the module globals and methods and registers termios.
func init() {
	termiosError.Module = "termios"
	if err := termiosError.Ready(); err != nil {
		panic(err)
	}
	items := make([]pytypes.DictItem, 0, len(termiosConstants)+1)
	for name, value := range termiosConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	items = append(items,
		pytypes.DictItem{Key: "error", Value: termiosError},
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin termios>")},
	)
	termiosModule.Globals = pytypes.NewStringDictFromItems(items...)
	termiosModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("tcgetattr", tcgetattr, 0, tcgetattrDoc),
		pytypes.MustNewMethod("tcsetattr", tcsetattr, 0, tcsetattrDoc),
		pytypes.MustNewMethod("tcsendbreak", tcsendbreak, 0, "Send a break on fd."),
		pytypes.MustNewMethod("tcdrain", tcdrain, 0, "Wait until all output written to fd has been transmitted."),
		pytypes.MustNewMethod("tcflush", tcflush, 0, "Discard queued data on fd."),
		pytypes.MustNewMethod("tcflow", tcflow, 0, "Suspend or resume input or output on fd."),
		pytypes.MustNewMethod("tcgetwinsize", tcgetwinsize, 0,
			"Get the tty winsize for file descriptor fd."),
		pytypes.MustNewMethod("tcsetwinsize", tcsetwinsize, 0,
			"Set the tty winsize for file descriptor fd."),
	}
	pytypes.RegisterModule(termiosModule)
}

// tcgetattrDoc matches CPython's tcgetattr docstring.
const tcgetattrDoc = `Get the tty attributes for file descriptor fd.

Returns a list [iflag, oflag, cflag, lflag, ispeed, ospeed, cc]
where cc is a list of the tty special characters (each a string of
length 1, except the items with indices VMIN and VTIME, which are
integers when these fields are defined).  The interpretation of the
flags and the speeds as well as the indexing in the cc array must be
done using the symbolic constants defined in this module.`

// tcsetattrDoc matches CPython's tcsetattr docstring first line.
const tcsetattrDoc = `Set the tty attributes for file descriptor fd.`

// intArg converts one integer argument.
func intArg(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return n, nil
}

// termiosErr converts a syscall error to termios.error.
func termiosErr(err error) error {
	if errno, ok := err.(syscall.Errno); ok {
		return pytypes.ExceptionNewf(termiosError, "%s", pytypes.OSErrorStrerror(int(errno)))
	}
	return pytypes.ExceptionNewf(termiosError, "%s", err.Error())
}

// tcgetattr implements tcgetattr(fd).
func tcgetattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcgetattr() takes exactly one argument (%d given)", len(args))
	}
	fd, err := intArg("tcgetattr", args[0])
	if err != nil {
		return nil, err
	}
	var t syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TCGETS"]), uintptr(unsafe.Pointer(&t)))
	if errno != 0 {
		return nil, termiosErr(errno)
	}
	cc := pytypes.NewListSized(len(t.Cc))
	for i, b := range t.Cc {
		cc.Items[i] = pytypes.Bytes([]byte{b})
	}
	return pytypes.NewListFromItems([]pytypes.Object{
		pytypes.Int(t.Iflag), pytypes.Int(t.Oflag), pytypes.Int(t.Cflag),
		pytypes.Int(t.Lflag), pytypes.Int(t.Ispeed), pytypes.Int(t.Ospeed),
		cc,
	}), nil
}

// tcsetattr implements tcsetattr(fd, when, attributes).
func tcsetattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetattr() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := intArg("tcsetattr", args[0])
	if err != nil {
		return nil, err
	}
	when, err := intArg("tcsetattr", args[1])
	if err != nil {
		return nil, err
	}
	seq, err := pytypes.SequenceTuple(args[2])
	if err != nil || len(seq) != 7 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetattr() argument 3 must be a list of length 7")
	}
	flags := make([]uint32, 6)
	for i := 0; i < 6; i++ {
		v, err := intArg("tcsetattr", seq[i])
		if err != nil {
			return nil, err
		}
		flags[i] = uint32(v)
	}
	ccSeq, err := pytypes.SequenceTuple(seq[6])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetattr() argument 3 item 7 must be a list")
	}
	var t syscall.Termios
	t.Iflag, t.Oflag, t.Cflag, t.Lflag = flags[0], flags[1], flags[2], flags[3]
	t.Ispeed, t.Ospeed = flags[4], flags[5]
	for i := 0; i < len(ccSeq) && i < len(t.Cc); i++ {
		switch v := ccSeq[i].(type) {
		case pytypes.Bytes:
			if len(v) > 0 {
				t.Cc[i] = v[0]
			}
		case pytypes.Int:
			t.Cc[i] = byte(v)
		}
	}
	req := termiosConstants["TCSETS"]
	switch when {
	case termiosConstants["TCSANOW"]:
		req = termiosConstants["TCSETS"]
	case termiosConstants["TCSADRAIN"]:
		req = termiosConstants["TCSETSW"]
	case termiosConstants["TCSAFLUSH"]:
		req = termiosConstants["TCSETSF"]
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req),
		uintptr(unsafe.Pointer(&t)))
	if errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}

// tcsendbreak implements tcsendbreak(fd, duration).
func tcsendbreak(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsendbreak() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := intArg("tcsendbreak", args[0])
	if err != nil {
		return nil, err
	}
	dur, err := intArg("tcsendbreak", args[1])
	if err != nil {
		return nil, err
	}
	var arg uintptr
	if dur > 0 {
		arg = uintptr((dur*1000000 + 250000) / 500000)
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TCSBRK"]), arg); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}

// tcdrain implements tcdrain(fd).
func tcdrain(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcdrain() takes exactly one argument (%d given)", len(args))
	}
	fd, err := intArg("tcdrain", args[0])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TCSBRK"]), 1); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}

// tcflush implements tcflush(fd, queue_selector).
func tcflush(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcflush() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := intArg("tcflush", args[0])
	if err != nil {
		return nil, err
	}
	sel, err := intArg("tcflush", args[1])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TCFLSH"]), uintptr(sel)); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}

// tcflow implements tcflow(fd, action).
func tcflow(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcflow() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := intArg("tcflow", args[0])
	if err != nil {
		return nil, err
	}
	action, err := intArg("tcflow", args[1])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TCXONC"]), uintptr(action)); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}

// winsize mirrors Linux struct winsize for the TIOCGWINSZ/TIOCSWINSZ ioctls.
type winsize struct {
	Row, Col, Xpixel, Ypixel uint16
}

// tcgetwinsize implements tcgetwinsize(fd).
func tcgetwinsize(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcgetwinsize() takes exactly one argument (%d given)", len(args))
	}
	fd, err := intArg("tcgetwinsize", args[0])
	if err != nil {
		return nil, err
	}
	var ws winsize
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TIOCGWINSZ"]), uintptr(unsafe.Pointer(&ws))); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.Tuple{pytypes.Int(ws.Row), pytypes.Int(ws.Col)}, nil
}

// tcsetwinsize implements tcsetwinsize(fd, winsize).
func tcsetwinsize(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetwinsize() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := intArg("tcsetwinsize", args[0])
	if err != nil {
		return nil, err
	}
	seq, err := pytypes.SequenceTuple(args[1])
	if err != nil || len(seq) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tcsetwinsize() argument 2 must be a 2-sequence")
	}
	rows, err := intArg("tcsetwinsize", seq[0])
	if err != nil {
		return nil, err
	}
	cols, err := intArg("tcsetwinsize", seq[1])
	if err != nil {
		return nil, err
	}
	ws := winsize{Row: uint16(rows), Col: uint16(cols)}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd),
		uintptr(termiosConstants["TIOCSWINSZ"]), uintptr(unsafe.Pointer(&ws))); errno != 0 {
		return nil, termiosErr(errno)
	}
	return pytypes.None, nil
}
