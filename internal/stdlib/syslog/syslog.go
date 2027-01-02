// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package syslog implements CPython 3.15's syslog accelerator module.
//
// The module exposes the measured 34 constants, LOG_MASK, LOG_UPTO, openlog,
// syslog, closelog and setlogmask. Messages are formatted in RFC 3164 style
// and sent as a datagram to /dev/log; errors are ignored exactly as libc's
// syslog() ignores them.
package syslog

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-python/gpython/internal/pytypes"
)

// syslogModule is the syslog module implementation.
var syslogModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "syslog",
		Doc:  "SYSLOG bindings",
		// CPython loads syslog from lib-dynload, so dir(syslog) has __file__.
		FileDesc: "<builtin syslog>",
	},
	CodeSrc: "del __builtins__\n",
}

// state holds the openlog identity and log mask.
type state struct {
	mu       sync.Mutex
	ident    string
	option   int
	facility int
	mask     int
}

// logState is the process-wide syslog state.
var logState = &state{facility: 8 << 3, mask: 0xff}

// init builds the module globals and methods and registers syslog.
func init() {
	items := make([]pytypes.DictItem, 0, len(syslogConstants))
	for name, value := range syslogConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	items = append(items, pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin syslog>")})
	syslogModule.Globals = pytypes.NewStringDictFromItems(items...)
	syslogModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("openlog", syslogOpenlog, 0, "Set the log identity and options."),
		pytypes.MustNewMethod("syslog", syslogSyslog, 0, "Write a message to the system log."),
		pytypes.MustNewMethod("closelog", syslogCloselog, 0, "Close the system log."),
		pytypes.MustNewMethod("setlogmask", syslogSetlogmask, 0, "Set the log mask and return the previous one."),
		pytypes.MustNewMethod("LOG_MASK", syslogLogMask, 0, "Return the mask for one priority."),
		pytypes.MustNewMethod("LOG_UPTO", syslogLogUpto, 0, "Return the mask for priorities up to and including one."),
	}
	pytypes.RegisterModule(syslogModule)
}

// intArg converts one integer argument.
func intArg(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return n, nil
}

// syslogOpenlog implements openlog([ident[, logoption[, facility]]]).
func syslogOpenlog(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"openlog() takes at most 3 arguments (%d given)", len(args))
	}
	logState.mu.Lock()
	defer logState.mu.Unlock()
	if len(args) >= 1 {
		if s, ok := args[0].(pytypes.String); ok {
			logState.ident = string(s)
		} else if args[0] != pytypes.Object(pytypes.None) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"openlog() argument 1 must be str or None, not %s", args[0].Type().Name)
		}
	}
	if len(args) >= 2 {
		v, err := intArg("openlog", args[1])
		if err != nil {
			return nil, err
		}
		logState.option = v
	}
	if len(args) >= 3 {
		v, err := intArg("openlog", args[2])
		if err != nil {
			return nil, err
		}
		logState.facility = v
	}
	return pytypes.None, nil
}

// syslogSyslog implements syslog([priority,] message).
func syslogSyslog(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"syslog() takes 1 or 2 arguments (%d given)", len(args))
	}
	priority := 6
	msgArg := args[0]
	if len(args) == 2 {
		v, err := intArg("syslog", args[0])
		if err != nil {
			return nil, err
		}
		priority = v
		msgArg = args[1]
	}
	msg, ok := msgArg.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"syslog() argument must be str, not %s", msgArg.Type().Name)
	}
	logState.mu.Lock()
	ident, facility, mask := logState.ident, logState.facility, logState.mask
	logState.mu.Unlock()
	level := priority & 7
	if mask != 0 && mask&(1<<uint(level)) == 0 {
		return pytypes.None, nil
	}
	pri := facility | level
	header := "<" + strconv.Itoa(pri) + ">" + time.Now().Format("Jan _2 15:04:05")
	if ident != "" {
		header += " " + ident + "[" + strconv.Itoa(os.Getpid()) + "]:"
	}
	payload := []byte(header + " " + strings.TrimRight(string(msg), "\x00") + "\x00")
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return pytypes.None, nil
	}
	defer syscall.Close(fd)
	addr := &syscall.SockaddrUnix{Name: "/dev/log"}
	if err := syscall.Sendto(fd, payload, 0, addr); err != nil {
		// libc syslog ignores delivery errors; so do we.
		_ = err
	}
	return pytypes.None, nil
}

// syslogCloselog implements closelog().
func syslogCloselog(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"closelog() takes no arguments (%d given)", len(args))
	}
	logState.mu.Lock()
	logState.ident = ""
	logState.option = 0
	logState.mu.Unlock()
	return pytypes.None, nil
}

// syslogSetlogmask implements setlogmask(mask).
func syslogSetlogmask(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setlogmask() takes exactly one argument (%d given)", len(args))
	}
	v, err := intArg("setlogmask", args[0])
	if err != nil {
		return nil, err
	}
	logState.mu.Lock()
	old := logState.mask
	if v != 0 {
		logState.mask = v & 0xff
	}
	logState.mu.Unlock()
	return pytypes.Int(old), nil
}

// syslogLogMask implements LOG_MASK(priority).
func syslogLogMask(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"LOG_MASK() takes exactly one argument (%d given)", len(args))
	}
	v, err := intArg("LOG_MASK", args[0])
	if err != nil {
		return nil, err
	}
	return pytypes.Int(1 << uint(v)), nil
}

// syslogLogUpto implements LOG_UPTO(priority).
func syslogLogUpto(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"LOG_UPTO() takes exactly one argument (%d given)", len(args))
	}
	v, err := intArg("LOG_UPTO", args[0])
	if err != nil {
		return nil, err
	}
	return pytypes.Int((1 << uint(v+1)) - 1), nil
}
