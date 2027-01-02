// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Linux-specific descriptors and POSIX spawn wrappers for the posix
// accelerator.

package os

import (
	stdos "os"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixEventfd implements eventfd(initval, flags=EFD_CLOEXEC).
func posixEventfd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"eventfd() takes 1 or 2 arguments (%d given)", len(args))
	}
	initval, err := intArg("eventfd", args[0])
	if err != nil {
		return nil, err
	}
	flags := posixConstants["EFD_CLOEXEC"]
	if len(args) == 2 {
		flags, err = intArg("eventfd", args[1])
		if err != nil {
			return nil, err
		}
	}
	fd, _, errno := syscall.Syscall(284, uintptr(initval), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(fd), nil
}

// posixEventfdRead implements eventfd_read(fd).
func posixEventfdRead(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"eventfd_read() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("eventfd_read", args[0])
	if err != nil {
		return nil, err
	}
	var value uint64
	n, err := syscall.Read(fd, (*[8]byte)(unsafe.Pointer(&value))[:])
	if err != nil {
		return nil, osErr(err, nil)
	}
	if n != 8 {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "short read from eventfd")
	}
	return pytypes.Int(value), nil
}

// posixEventfdWrite implements eventfd_write(fd, value).
func posixEventfdWrite(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"eventfd_write() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("eventfd_write", args[0])
	if err != nil {
		return nil, err
	}
	value, err := pytypes.MakeGoInt64(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "eventfd_write() value must be int")
	}
	v := uint64(value)
	if _, err := syscall.Write(fd, (*[8]byte)(unsafe.Pointer(&v))[:]); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixTimerfdCreate implements timerfd_create(clockid, *, flags=0).
func posixTimerfdCreate(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"timerfd_create() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("timerfd_create", kwargs, "flags"); err != nil {
		return nil, err
	}
	clockid, err := intArg("timerfd_create", args[0])
	if err != nil {
		return nil, err
	}
	flags := 0
	if v, ok := kwargs.Get("flags"); ok {
		flags, err = intArg("timerfd_create", v)
		if err != nil {
			return nil, err
		}
	}
	fd, _, errno := syscall.Syscall(283, uintptr(clockid), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(fd), nil
}

// timerSpec is Linux struct itimerspec.
type timerSpec struct {
	Interval syscall.Timespec
	Value    syscall.Timespec
}

// floatToTimespec converts float seconds to a timespec.
func floatToTimespec(sec float64) syscall.Timespec {
	return syscall.NsecToTimespec(int64(sec * 1e9))
}

// timespecToFloat converts a timespec to float seconds.
func timespecToFloat(ts syscall.Timespec) pytypes.Float {
	return pytypes.Float(float64(ts.Sec) + float64(ts.Nsec)/1e9)
}

// posixTimerfdSettime implements timerfd_settime(fd, *, flags=0, initial=0.0, interval=0.0).
func posixTimerfdSettime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"timerfd_settime() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("timerfd_settime", kwargs, "flags", "initial", "interval"); err != nil {
		return nil, err
	}
	fd, err := fdArg("timerfd_settime", args[0])
	if err != nil {
		return nil, err
	}
	flags := 0
	initial, interval := 0.0, 0.0
	if v, ok := kwargs.Get("flags"); ok {
		flags, err = intArg("timerfd_settime", v)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := kwargs.Get("initial"); ok {
		n, err := pytypes.MakeGoInt64(v)
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "initial must be float")
		}
		initial = float64(n)
		if f, ok := v.(pytypes.Float); ok {
			initial = float64(f)
		}
	}
	if v, ok := kwargs.Get("interval"); ok {
		if f, ok := v.(pytypes.Float); ok {
			interval = float64(f)
		} else if n, err := pytypes.MakeGoInt64(v); err == nil {
			interval = float64(n)
		}
	}
	ts := timerSpec{Interval: floatToTimespec(interval), Value: floatToTimespec(initial)}
	var old timerSpec
	_, _, errno := syscall.Syscall6(286, uintptr(fd), uintptr(flags),
		uintptr(unsafe.Pointer(&ts)), uintptr(unsafe.Pointer(&old)), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{timespecToFloat(old.Value), timespecToFloat(old.Interval)}, nil
}

// posixTimerfdGettime implements timerfd_gettime(fd).
func posixTimerfdGettime(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"timerfd_gettime() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("timerfd_gettime", args[0])
	if err != nil {
		return nil, err
	}
	var ts timerSpec
	if _, _, errno := syscall.Syscall(287, uintptr(fd),
		uintptr(unsafe.Pointer(&ts)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{timespecToFloat(ts.Value), timespecToFloat(ts.Interval)}, nil
}

// posixTimerfdSettimeNs implements timerfd_settime_ns(fd, *, flags=0, initial=0, interval=0).
func posixTimerfdSettimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"timerfd_settime_ns() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("timerfd_settime_ns", args[0])
	if err != nil {
		return nil, err
	}
	flags := 0
	var initial, interval int64
	if v, ok := kwargs.Get("flags"); ok {
		flags, err = intArg("timerfd_settime_ns", v)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := kwargs.Get("initial"); ok {
		initial, err = int64Arg("timerfd_settime_ns", v)
		if err != nil {
			return nil, err
		}
	}
	if v, ok := kwargs.Get("interval"); ok {
		interval, err = int64Arg("timerfd_settime_ns", v)
		if err != nil {
			return nil, err
		}
	}
	ts := timerSpec{Interval: syscall.NsecToTimespec(interval), Value: syscall.NsecToTimespec(initial)}
	var old timerSpec
	_, _, errno := syscall.Syscall6(286, uintptr(fd), uintptr(flags),
		uintptr(unsafe.Pointer(&ts)), uintptr(unsafe.Pointer(&old)), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{
		pytypes.Int(old.Value.Sec*1e9 + old.Value.Nsec),
		pytypes.Int(old.Interval.Sec*1e9 + old.Interval.Nsec),
	}, nil
}

// posixTimerfdGettimeNs implements timerfd_gettime_ns(fd).
func posixTimerfdGettimeNs(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"timerfd_gettime_ns() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("timerfd_gettime_ns", args[0])
	if err != nil {
		return nil, err
	}
	var ts timerSpec
	if _, _, errno := syscall.Syscall(287, uintptr(fd),
		uintptr(unsafe.Pointer(&ts)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{
		pytypes.Int(ts.Value.Sec*1e9 + ts.Value.Nsec),
		pytypes.Int(ts.Interval.Sec*1e9 + ts.Interval.Nsec),
	}, nil
}

// posixMemfdCreate implements memfd_create(name, flags=MFD_CLOEXEC).
func posixMemfdCreate(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"memfd_create() takes 1 or 2 arguments (%d given)", len(args))
	}
	var name string
	switch v := args[0].(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Bytes:
		name = string(v)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"memfd_create() argument 1 must be str or bytes, not %s", args[0].Type().Name)
	}
	flags := posixConstants["MFD_CLOEXEC"]
	if len(args) == 2 {
		n, err := intArg("memfd_create", args[1])
		if err != nil {
			return nil, err
		}
		flags = n
	}
	np, err := syscall.BytePtrFromString(name)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "embedded null byte")
	}
	fd, _, errno := syscall.Syscall(319, uintptr(unsafe.Pointer(np)), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(fd), nil
}

// posixPidfdOpen implements pidfd_open(pid, flags=0).
func posixPidfdOpen(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pidfd_open() takes 1 or 2 arguments (%d given)", len(args))
	}
	pid, err := intArg("pidfd_open", args[0])
	if err != nil {
		return nil, err
	}
	flags := 0
	if len(args) == 2 {
		flags, err = intArg("pidfd_open", args[1])
		if err != nil {
			return nil, err
		}
	}
	fd, _, errno := syscall.Syscall(434, uintptr(pid), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(fd), nil
}

// posixSetns implements setns(fd, nstype=0).
func posixSetns(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setns() takes 1 or 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("setns", args[0])
	if err != nil {
		return nil, err
	}
	nstype := 0
	if len(args) == 2 {
		nstype, err = intArg("setns", args[1])
		if err != nil {
			return nil, err
		}
	}
	if _, _, errno := syscall.Syscall(308, uintptr(fd), uintptr(nstype), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixUnshare implements unshare(flags).
func posixUnshare(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unshare() takes exactly one argument (%d given)", len(args))
	}
	flags, err := intArg("unshare", args[0])
	if err != nil {
		return nil, err
	}
	if _, _, errno := syscall.Syscall(272, uintptr(flags), 0, 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixSpawn implements posix_spawn and posix_spawnp. Only the path/argv/env
// core is implemented; file_actions, signal masks, scheduler attributes and
// setsid/setpgroup are deferred. FIXME phase 64: subprocess owns the full
// posix_spawn contract.
func posixSpawn(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"posix_spawn() takes at least 3 arguments (%d given)", len(args))
	}
	path, _, _, err := pathArg("posix_spawn", args[0])
	if err != nil {
		return nil, err
	}
	argv, err := strList("posix_spawn", args[1])
	if err != nil {
		return nil, err
	}
	envMap, err := pyEnvDict(args[2])
	if err != nil {
		return nil, err
	}
	attr := &syscall.ProcAttr{Dir: "", Env: envMap, Files: []uintptr{0, 1, 2}}
	pid, err := syscall.ForkExec(path, argv, attr)
	if err != nil {
		if errno, ok := errnoOf(err); ok {
			return nil, osErr(errno, nil)
		}
		return nil, osErr(err, nil)
	}
	return pytypes.Int(pid), nil
}

// pyEnvDict converts a Python environment mapping or sequence to "k=v" strings.
func pyEnvDict(obj pytypes.Object) ([]string, error) {
	if obj == nil || obj == pytypes.Object(pytypes.None) {
		return stdos.Environ(), nil
	}
	if dict, ok := obj.(pytypes.StringDict); ok {
		out := make([]string, 0, dict.Len())
		for _, key := range dict.Keys() {
			val, ok := dict.Get(key)
			if !ok {
				continue
			}
			v, err := pytypes.StrAsString(val)
			if err != nil {
				return nil, err
			}
			out = append(out, key+"="+v)
		}
		return out, nil
	}
	return strList("env", obj)
}
