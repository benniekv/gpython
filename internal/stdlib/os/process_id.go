// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Process identity, groups, signals and exit for posix.

package os

import (
	stdos "os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixExit implements _exit(status).
func posixExit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	code := 0
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_exit() takes at most 1 argument (%d given)", len(args))
	}
	if len(args) == 1 {
		n, err := intArg("_exit", args[0])
		if err != nil {
			return nil, err
		}
		code = n
	}
	stdos.Exit(code)
	return pytypes.None, nil
}

// posixAbort implements abort().
func posixAbort(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	syscall.Kill(syscall.Getpid(), syscall.SIGABRT)
	return pytypes.None, nil
}

// zeroArgProcess wraps a zero-argument function returning an int.
func intResultFn(fn func() int) func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error) {
	return func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		if len(args) != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "takes no arguments (%d given)", len(args))
		}
		return pytypes.Int(fn()), nil
	}
}

// posixGetpid implements getpid() etc through intResultFn.
var (
	posixGetpid  = intResultFn(syscall.Getpid)
	posixGetppid = intResultFn(syscall.Getppid)
	posixGetuid  = intResultFn(syscall.Getuid)
	posixGeteuid = intResultFn(syscall.Geteuid)
	posixGetgid  = intResultFn(syscall.Getgid)
	posixGetegid = intResultFn(syscall.Getegid)
)

// posixGetsid implements getsid(pid=0).
func posixGetsid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	pid := 0
	if len(args) == 1 {
		n, err := intArg("getsid", args[0])
		if err != nil {
			return nil, err
		}
		pid = n
	} else if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getsid() takes at most 1 argument")
	}
	r, _, errno := syscall.Syscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(r), nil
}

// posixGetpgrp implements getpgrp().
func posixGetpgrp(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getpgrp() takes no arguments")
	}
	return pytypes.Int(syscall.Getpgrp()), nil
}

// posixGetpgid implements getpgid(pid).
func posixGetpgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getpgid() takes exactly one argument")
	}
	pid, err := intArg("getpgid", args[0])
	if err != nil {
		return nil, err
	}
	pgid, err := syscall.Getpgid(pid)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(pgid), nil
}

// posixSetsid implements setsid().
func posixSetsid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setsid() takes no arguments")
	}
	sid, err := syscall.Setsid()
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(sid), nil
}

// posixSetpgid implements setpgid(pid, pgrp).
func posixSetpgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setpgid() takes exactly 2 arguments")
	}
	pid, err := intArg("setpgid", args[0])
	if err != nil {
		return nil, err
	}
	pgrp, err := intArg("setpgid", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Setpgid(pid, pgrp); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixSetpgrp implements setpgrp().
func posixSetpgrp(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setpgrp() takes no arguments")
	}
	if err := syscall.Setpgid(0, 0); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// setID implements the setuid/seteuid/setgid/setegid family.
func setID(name string, args pytypes.Tuple, fn func(int) error) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly one argument (%d given)", name, len(args))
	}
	id, err := intArg(name, args[0])
	if err != nil {
		return nil, err
	}
	if err := fn(id); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixSetuid implements setuid(uid).
func posixSetuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return setID("setuid", args, syscall.Setuid)
}

// posixSeteuid implements seteuid(uid).
func posixSeteuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return setID("seteuid", args, syscall.Seteuid)
}

// posixSetgid implements setgid(gid).
func posixSetgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return setID("setgid", args, syscall.Setgid)
}

// posixSetegid implements setegid(gid).
func posixSetegid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return setID("setegid", args, syscall.Setegid)
}

// posixSetreuid implements setreuid(ruid, euid).
func posixSetreuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setreuid() takes exactly 2 arguments")
	}
	ruid, err := intArg("setreuid", args[0])
	if err != nil {
		return nil, err
	}
	euid, err := intArg("setreuid", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Setreuid(ruid, euid); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixSetregid implements setregid(rgid, egid).
func posixSetregid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setregid() takes exactly 2 arguments")
	}
	rgid, err := intArg("setregid", args[0])
	if err != nil {
		return nil, err
	}
	egid, err := intArg("setregid", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Setregid(rgid, egid); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixSetresuid implements setresuid(ruid, euid, suid).
func posixSetresuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setresuid() takes exactly 3 arguments")
	}
	ids := make([]int, 3)
	for i := 0; i < 3; i++ {
		n, err := intArg("setresuid", args[i])
		if err != nil {
			return nil, err
		}
		ids[i] = n
	}
	if err := syscall.Setresuid(ids[0], ids[1], ids[2]); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixSetresgid implements setresgid(rgid, egid, sgid).
func posixSetresgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setresgid() takes exactly 3 arguments")
	}
	ids := make([]int, 3)
	for i := 0; i < 3; i++ {
		n, err := intArg("setresgid", args[i])
		if err != nil {
			return nil, err
		}
		ids[i] = n
	}
	if err := syscall.Setresgid(ids[0], ids[1], ids[2]); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixGetresuid implements getresuid().
func posixGetresuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getresuid() takes no arguments")
	}
	var r, e, s uint32
	if _, _, errno := syscall.Syscall(118, // SYS_GETRESUID on linux/amd64
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(&e)),
		uintptr(unsafe.Pointer(&s))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{pytypes.Int(r), pytypes.Int(e), pytypes.Int(s)}, nil
}

// posixGetresgid implements getresgid().
func posixGetresgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getresgid() takes no arguments")
	}
	var r, e, s uint32
	if _, _, errno := syscall.Syscall(120, // SYS_GETRESGID on linux/amd64
		uintptr(unsafe.Pointer(&r)), uintptr(unsafe.Pointer(&e)),
		uintptr(unsafe.Pointer(&s))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Tuple{pytypes.Int(r), pytypes.Int(e), pytypes.Int(s)}, nil
}

// posixGetgroups implements getgroups().
func posixGetgroups(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	gids, err := syscall.Getgroups()
	if err != nil {
		return nil, osErr(err, nil)
	}
	out := pytypes.NewListSized(len(gids))
	for i, gid := range gids {
		out.Items[i] = pytypes.Int(gid)
	}
	return out, nil
}

// posixSetgroups implements setgroups(groups).
func posixSetgroups(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setgroups() takes exactly one argument")
	}
	seq, err := pytypes.SequenceTuple(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setgroups() argument must be an iterable")
	}
	gids := make([]int, len(seq))
	for i, item := range seq {
		n, err := intArg("setgroups", item)
		if err != nil {
			return nil, err
		}
		gids[i] = n
	}
	if err := syscall.Setgroups(gids); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixInitgroups implements initgroups(username, gid).
func posixInitgroups(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "initgroups() takes exactly 2 arguments")
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "initgroups() argument 1 must be str")
	}
	gid, err := intArg("initgroups", args[1])
	if err != nil {
		return nil, err
	}
	groups := []int{gid}
	if data, err := stdos.ReadFile("/etc/group"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Split(line, ":")
			if len(parts) < 4 {
				continue
			}
			for _, member := range strings.Split(parts[3], ",") {
				if member == string(name) {
					if n, err := strconv.Atoi(parts[2]); err == nil {
						groups = append(groups, n)
					}
				}
			}
		}
	}
	if err := syscall.Setgroups(groups); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixGetgrouplist implements getgrouplist(user, group).
func posixGetgrouplist(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getgrouplist() takes exactly 2 arguments")
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getgrouplist() argument 1 must be str")
	}
	gid, err := intArg("getgrouplist", args[1])
	if err != nil {
		return nil, err
	}
	groups := []int{gid}
	if data, err := stdos.ReadFile("/etc/group"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Split(line, ":")
			if len(parts) < 4 {
				continue
			}
			for _, member := range strings.Split(parts[3], ",") {
				if member == string(name) {
					if n, err := strconv.Atoi(parts[2]); err == nil {
						groups = append(groups, n)
					}
				}
			}
		}
	}
	out := pytypes.NewListSized(len(groups))
	for i, g := range groups {
		out.Items[i] = pytypes.Int(g)
	}
	return out, nil
}

// posixKill implements kill(pid, signal).
func posixKill(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "kill() takes exactly 2 arguments")
	}
	pid, err := intArg("kill", args[0])
	if err != nil {
		return nil, err
	}
	sig, err := intArg("kill", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Kill(pid, syscall.Signal(sig)); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixKillpg implements killpg(pgid, signal).
func posixKillpg(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "killpg() takes exactly 2 arguments")
	}
	pgid, err := intArg("killpg", args[0])
	if err != nil {
		return nil, err
	}
	sig, err := intArg("killpg", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Kill(-pgid, syscall.Signal(sig)); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}
