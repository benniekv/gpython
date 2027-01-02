// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// exec, wait and wait-status support for posix.

package os

import (
	stdos "os"
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixExecv implements execv(path, args).
func posixExecv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "execv() takes exactly 2 arguments")
	}
	path, _, _, err := pathArg("execv", args[0])
	if err != nil {
		return nil, err
	}
	argv, err := strList("execv", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Exec(path, argv, stdos.Environ()); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixExecve implements execve(path, args, env).
func posixExecve(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "execve() takes exactly 3 arguments")
	}
	path, _, _, err := pathArg("execve", args[0])
	if err != nil {
		return nil, err
	}
	argv, err := strList("execve", args[1])
	if err != nil {
		return nil, err
	}
	env, err := strList("execve", args[2])
	if err != nil {
		return nil, err
	}
	if err := syscall.Exec(path, argv, env); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// strList converts a sequence of str/bytes to a Go string slice.
func strList(name string, obj pytypes.Object) ([]string, error) {
	seq, err := pytypes.SequenceTuple(obj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() argument must be a sequence", name)
	}
	out := make([]string, len(seq))
	for i, item := range seq {
		switch v := item.(type) {
		case pytypes.String:
			out[i] = string(v)
		case pytypes.Bytes:
			out[i] = string(v)
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() argument items must be str or bytes", name)
		}
	}
	return out, nil
}

// posixFork implements fork(). Go's runtime cannot safely fork without exec,
// so the gpython fork reports ENOSYS. FIXME phase 64: subprocess and the fork
// contract belong to phase 64, which can revisit this.
func posixFork(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fork() takes no arguments")
	}
	return nil, pytypes.NewOSError(int(syscall.ENOSYS),
		pytypes.OSErrorStrerror(int(syscall.ENOSYS)), nil)
}

// posixWait implements wait().
func posixWait(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "wait() takes no arguments")
	}
	pid, status, err := waitOne(-1, 0)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Tuple{pytypes.Int(pid), pytypes.Int(status)}, nil
}

// waitOne wraps wait4.
func waitOne(pid, options int) (int, int, error) {
	var status syscall.WaitStatus
	wpid, err := syscall.Wait4(pid, &status, options, nil)
	return wpid, int(status), err
}

// posixWaitpid implements waitpid(pid, options).
func posixWaitpid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "waitpid() takes exactly 2 arguments")
	}
	pid, err := intArg("waitpid", args[0])
	if err != nil {
		return nil, err
	}
	opts, err := intArg("waitpid", args[1])
	if err != nil {
		return nil, err
	}
	wpid, status, err := waitOne(pid, opts)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Tuple{pytypes.Int(wpid), pytypes.Int(status)}, nil
}

// posixWait3 implements wait3(options).
func posixWait3(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "wait3() takes exactly one argument")
	}
	opts, err := intArg("wait3", args[0])
	if err != nil {
		return nil, err
	}
	var status syscall.WaitStatus
	var ru syscall.Rusage
	wpid, err := syscall.Wait4(-1, &status, opts, &ru)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Tuple{pytypes.Int(wpid), pytypes.Int(status), makeRusage(ru)}, nil
}

// posixWait4 implements wait4(pid, options).
func posixWait4(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "wait4() takes exactly 2 arguments")
	}
	pid, err := intArg("wait4", args[0])
	if err != nil {
		return nil, err
	}
	opts, err := intArg("wait4", args[1])
	if err != nil {
		return nil, err
	}
	var status syscall.WaitStatus
	var ru syscall.Rusage
	wpid, err := syscall.Wait4(pid, &status, opts, &ru)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Tuple{pytypes.Int(wpid), pytypes.Int(status), makeRusage(ru)}, nil
}

// posixWaitid implements waitid(idtype, id, options).
func posixWaitid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "waitid() takes 2 or 3 arguments")
	}
	idtype, err := intArg("waitid", args[0])
	if err != nil {
		return nil, err
	}
	id, err := intArg("waitid", args[1])
	if err != nil {
		return nil, err
	}
	opts := 4 // WEXITED
	if len(args) == 3 {
		opts, err = intArg("waitid", args[2])
		if err != nil {
			return nil, err
		}
	}
	pid := id
	switch idtype {
	case 0: // P_ALL
		pid = -1
	case 2: // P_PGID
		pid = -id
	case 1: // P_PID
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "idtype must be P_PID, P_PGID, P_ALL or P_PIDFD")
	}
	wpid, status, err := waitOne(pid, opts)
	if err != nil {
		return nil, osErr(err, nil)
	}
	code := 1
	siStatus := status
	switch {
	case status == 0xffff:
		code = 6
		siStatus = 0
	case status&0x7f == 0:
		code = 1
		siStatus = (status >> 8) & 0xff
	case status&0xff == 0x7f:
		code = 2
		siStatus = (status >> 8) & 0xff
	default:
		code = 3
		siStatus = status & 0x7f
	}
	return pystructseqNewWaitid(pytypes.Int(wpid), pytypes.Int(0),
		pytypes.Int(17), pytypes.Int(siStatus), pytypes.Int(code)), nil
}

// posixWaitstatusToExitcode implements waitstatus_to_exitcode(status).
func posixWaitstatusToExitcode(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "waitstatus_to_exitcode() takes exactly one argument")
	}
	status, err := intArg("waitstatus_to_exitcode", args[0])
	if err != nil {
		return nil, err
	}
	if status&0x7f == 0 {
		return pytypes.Int((status >> 8) & 0xff), nil
	}
	if status&0xff == 0x7f {
		return pytypes.Int((status >> 8) & 0xff), nil
	}
	if status == 0xffff {
		return pytypes.Int(0), nil
	}
	return pytypes.Int(-(status & 0x7f)), nil
}

// makeRusage builds resource.struct_rusage-compatible value.
func makeRusage(ru syscall.Rusage) pytypes.Object {
	tv := func(t syscall.Timeval) pytypes.Float {
		return pytypes.Float(t.Sec) + pytypes.Float(t.Usec)/1e6
	}
	return pystructseqNewRusage(
		tv(ru.Utime), tv(ru.Stime), pytypes.Int(ru.Maxrss), pytypes.Int(ru.Ixrss),
		pytypes.Int(ru.Idrss), pytypes.Int(ru.Isrss), pytypes.Int(ru.Minflt), pytypes.Int(ru.Majflt),
		pytypes.Int(ru.Nswap), pytypes.Int(ru.Inblock), pytypes.Int(ru.Oublock), pytypes.Int(ru.Msgsnd),
		pytypes.Int(ru.Msgrcv), pytypes.Int(ru.Nsignals), pytypes.Int(ru.Nvcsw), pytypes.Int(ru.Nivcsw))
}
