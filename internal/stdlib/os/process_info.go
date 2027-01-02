// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// System information, environment, priority and nice for posix.

package os

import (
	stdos "os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixSystem implements system(command).
func posixSystem(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "system() takes exactly one argument")
	}
	var cmd string
	switch v := args[0].(type) {
	case pytypes.String:
		cmd = string(v)
	case pytypes.Bytes:
		cmd = string(v)
	case pytypes.NoneType:
		return pytypes.NewBool(syscall.Access("/bin/sh", 1) == nil), nil
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "system() argument must be str")
	}
	c := exec.Command("/bin/sh", "-c", cmd)
	c.Stdout = stdos.Stdout
	c.Stderr = stdos.Stderr
	c.Stdin = stdos.Stdin
	err := c.Run()
	if err == nil {
		return pytypes.Int(0), nil
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		status := exitErr.ExitCode()
		if status >= 0 {
			return pytypes.Int(status << 8), nil
		}
	}
	return pytypes.Int(-1), nil
}

// posixUname implements uname().
func posixUname(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "uname() takes no arguments")
	}
	var u syscall.Utsname
	if err := syscall.Uname(&u); err != nil {
		return nil, osErr(err, nil)
	}
	field := func(b [65]int8) pytypes.Object {
		var buf []byte
		for _, c := range b {
			if c == 0 {
				break
			}
			buf = append(buf, byte(c))
		}
		return pytypes.String(string(buf))
	}
	return pystructseqNewUname(field(u.Sysname), field(u.Nodename),
		field(u.Release), field(u.Version), field(u.Machine)), nil
}

// posixTimes implements times().
func posixTimes(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "times() takes no arguments")
	}
	var tms syscall.Tms
	if _, _, errno := syscall.Syscall(syscall.SYS_TIMES, 0,
		uintptr(unsafe.Pointer(&tms)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	const ticks = 100.0
	var si syscall.Sysinfo_t
	elapsed := 0.0
	if err := syscall.Sysinfo(&si); err == nil {
		elapsed = float64(si.Uptime)
	}
	return pystructseqNewTimes(
		pytypes.Float(float64(tms.Utime)/ticks),
		pytypes.Float(float64(tms.Stime)/ticks),
		pytypes.Float(float64(tms.Cutime)/ticks),
		pytypes.Float(float64(tms.Cstime)/ticks),
		pytypes.Float(elapsed),
	), nil
}

// posixGetloadavg implements getloadavg().
func posixGetloadavg(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getloadavg() takes no arguments")
	}
	data, err := stdos.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, osErr(err, nil)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "cannot read load average")
	}
	out := pytypes.NewListSized(3)
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.OSError, "cannot read load average")
		}
		out.Items[i] = pytypes.Float(v)
	}
	return out, nil
}

// posixCPUCount implements cpu_count().
func posixCPUCount(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cpu_count() takes no arguments")
	}
	return pytypes.Int(runtime.NumCPU()), nil
}

// posixGetrandom implements getrandom(size, flags=0).
func posixGetrandom(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getrandom() takes 1 or 2 arguments")
	}
	size, err := intArg("getrandom", args[0])
	if err != nil {
		return nil, err
	}
	flags := 0
	if len(args) == 2 {
		flags, err = intArg("getrandom", args[1])
		if err != nil {
			return nil, err
		}
	}
	if size < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "negative argument not allowed")
	}
	buf := make([]byte, size)
	if size > 0 {
		_, _, errno := syscall.Syscall(318, // SYS_GETRANDOM on linux/amd64
			uintptr(unsafe.Pointer(&buf[0])), uintptr(size), uintptr(flags))
		if errno != 0 {
			return nil, osErr(errno, nil)
		}
	}
	return pytypes.Bytes(buf), nil
}

// posixPutenv implements putenv(key, value).
func posixPutenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "putenv() takes exactly 2 arguments")
	}
	key, err := envString("putenv", args[0], "key")
	if err != nil {
		return nil, err
	}
	value, err := envString("putenv", args[1], "value")
	if err != nil {
		return nil, err
	}
	if strings.IndexByte(key, '=') >= 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "illegal environment variable name")
	}
	if err := stdos.Setenv(key, value); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// envString converts a str or bytes environment argument.
func envString(name string, obj pytypes.Object, role string) (string, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), nil
	case pytypes.Bytes:
		return string(v), nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() %s must be str or bytes, not %s", name, role, obj.Type().Name)
}

// posixUnsetenv implements unsetenv(key).
func posixUnsetenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "unsetenv() takes exactly one argument")
	}
	key, err := envString("unsetenv", args[0], "key")
	if err != nil {
		return nil, err
	}
	if err := stdos.Unsetenv(key); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixClearenv implements _clearenv().
func posixClearenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_clearenv() takes no arguments")
	}
	for _, entry := range stdos.Environ() {
		if i := strings.IndexByte(entry, '='); i >= 0 {
			_ = stdos.Unsetenv(entry[:i])
		}
	}
	return pytypes.None, nil
}

// posixCreateEnviron implements _create_environ().
func posixCreateEnviron(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_create_environ() takes no arguments")
	}
	return environDict(), nil
}

// posixGetlogin implements getlogin().
func posixGetlogin(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getlogin() takes no arguments")
	}
	uid := strconv.Itoa(syscall.Getuid())
	if data, err := stdos.ReadFile("/etc/passwd"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Split(line, ":")
			if len(parts) >= 3 && parts[2] == uid {
				return pytypes.String(parts[0]), nil
			}
		}
	}
	return nil, pytypes.NewOSError(int(syscall.ENOENT), pytypes.OSErrorStrerror(int(syscall.ENOENT)), nil)
}

// posixGetpriority implements getpriority(which, who).
func posixGetpriority(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getpriority() takes exactly 2 arguments")
	}
	which, err := intArg("getpriority", args[0])
	if err != nil {
		return nil, err
	}
	who, err := intArg("getpriority", args[1])
	if err != nil {
		return nil, err
	}
	r, _, errno := syscall.Syscall(syscall.SYS_GETPRIORITY, uintptr(which), uintptr(who), 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(int(int32(r))), nil
}

// posixSetpriority implements setpriority(which, who, priority).
func posixSetpriority(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setpriority() takes exactly 3 arguments")
	}
	which, err := intArg("setpriority", args[0])
	if err != nil {
		return nil, err
	}
	who, err := intArg("setpriority", args[1])
	if err != nil {
		return nil, err
	}
	prio, err := intArg("setpriority", args[2])
	if err != nil {
		return nil, err
	}
	if err := syscall.Setpriority(which, who, prio); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixNice implements nice(increment).
func posixNice(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "nice() takes exactly one argument")
	}
	inc, err := intArg("nice", args[0])
	if err != nil {
		return nil, err
	}
	r, _, errno := syscall.Syscall(syscall.SYS_GETPRIORITY, 0, 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	prio := int(int32(r)) + inc
	if err := syscall.Setpriority(0, 0, prio); err != nil {
		return nil, osErr(err, nil)
	}
	r, _, errno = syscall.Syscall(syscall.SYS_GETPRIORITY, 0, 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(int(int32(r))), nil
}
