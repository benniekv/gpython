// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package posixsubprocess implements CPython 3.15's _posixsubprocess
// accelerator module.
//
// The package is named posixsubprocess because a directory starting with an
// underscore is skipped by the Go tool; the Python module is registered as
// "_posixsubprocess". It exposes fork_exec, matching
// Modules/_posixsubprocess.c, implemented over syscall.ForkExec.
//
// Deviations from CPython 3.15:
//   - Go's syscall.ForkExec runs clone+exec rather than returning twice from
//     fork(2). The fd close_fds gaps, child errpipe error serialization,
//     preexec_fn Python evaluation, uid/gid/extra_groups/chroot and umask are
//     deferred to phase 64, which owns subprocess and the full fork/exec
//     contract. FIXME phase 64.
package posixsubprocess

import (
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// subprocessModule is the _posixsubprocess module implementation.
var subprocessModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_posixsubprocess",
		Doc:  "Module that allows subprocess.Popen to avoid using a Python wrapper to fork/exec.",
		// CPython loads _posixsubprocess from lib-dynload, so dir() has __file__.
		FileDesc: "<builtin _posixsubprocess>",
	},
	CodeSrc: "del __builtins__\n",
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin _posixsubprocess>")},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("fork_exec", forkExec, 0, forkExecDoc),
	},
}

// forkExecDoc is CPython's _posixsubprocess.fork_exec docstring.
const forkExecDoc = `Spawn a fresh new child process.

Fork a child process, close parent file descriptors as appropriate in
the child and duplicate the few that are needed before calling exec() in
the child process.

If close_fds is True, close file descriptors 3 and higher, except those
listed in the sorted tuple pass_fds.

The preexec_fn, if supplied, will be called immediately before closing
file descriptors and exec.

WARNING: preexec_fn is NOT SAFE if your application uses threads.
         It may trigger infrequent, difficult to debug deadlocks.

If an error occurs in the child process before the exec, it is
serialized and written to the errpipe_write fd per subprocess.py.

Returns: the child process's PID.

Raises: Only on an error in the parent process.`

// init registers the _posixsubprocess module.
func init() {
	pytypes.RegisterModule(subprocessModule)
}

// intVal converts a Python integer argument.
func intVal(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return n, nil
}

// strSeq converts a sequence of str/bytes to a Go string slice.
func strSeq(name string, obj pytypes.Object) ([]string, error) {
	seq, err := pytypes.SequenceTuple(obj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s must be a sequence of strings", name)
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
				"%s items must be str or bytes, not %s", name, item.Type().Name)
		}
	}
	return out, nil
}

// forkExec implements _posixsubprocess.fork_exec(...).
func forkExec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fork_exec() takes no keyword arguments")
	}
	if len(args) != 22 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fork_exec() takes exactly 22 arguments (%d given)", len(args))
	}
	argv, err := strSeq("args", args[0])
	if err != nil {
		return nil, err
	}
	if len(argv) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"argv must not be empty")
	}
	execList, err := strSeq("executable_list", args[1])
	if err != nil {
		return nil, err
	}
	execPath := argv[0]
	if len(execList) > 0 {
		execPath = execList[0]
	}
	// close_fds (args[2]) and pass_fds (args[3]) feed the fd table below.
	passSeq, err := pytypes.SequenceTuple(args[3])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pass_fds must be a sequence")
	}
	passFds := make(map[int]int, len(passSeq))
	maxChildFd := 2
	for _, item := range passSeq {
		fd, err := intVal("pass_fds", item)
		if err != nil {
			return nil, err
		}
		passFds[fd] = fd
		if fd > maxChildFd {
			maxChildFd = fd
		}
	}
	dir := ""
	if args[4] != pytypes.Object(pytypes.None) {
		switch v := args[4].(type) {
		case pytypes.String:
			dir = string(v)
		case pytypes.Bytes:
			dir = string(v)
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"cwd must be str, bytes or None")
		}
	}
	var env []string
	if args[5] != pytypes.Object(pytypes.None) {
		env, err = strSeq("env", args[5])
		if err != nil {
			return nil, err
		}
	}
	fdArgs := make([]int, 6)
	for i := 0; i < 6; i++ {
		fdArgs[i], err = intVal("fork_exec", args[6+i])
		if err != nil {
			return nil, err
		}
	}
	p2cread, p2cwrite := fdArgs[0], fdArgs[1]
	c2pread, c2pwrite := fdArgs[2], fdArgs[3]
	errread, errwrite := fdArgs[4], fdArgs[5]
	_ = p2cwrite
	_ = c2pread
	_ = errread
	restoreSignals, _ := args[14].(pytypes.Bool)
	callSetsid, _ := args[15].(pytypes.Bool)
	pgidToSet, err := intVal("pgid_to_set", args[16])
	if err != nil {
		return nil, err
	}
	gid, err := intVal("gid", args[17])
	if err != nil {
		return nil, err
	}
	uid, err := intVal("uid", args[19])
	if err != nil {
		return nil, err
	}
	childUmask, err := intVal("child_umask", args[20])
	if err != nil {
		return nil, err
	}
	if args[21] != pytypes.Object(pytypes.None) {
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError,
			"preexec_fn is not supported by gpython's fork_exec")
	}
	_ = restoreSignals
	_ = childUmask
	// Build the child fd table: 0/1/2 from the pipe arguments or inherited,
	// pass_fds at their own numbers.
	files := make([]uintptr, maxChildFd+1)
	files[0] = 0
	files[1] = 1
	files[2] = 2
	if p2cread >= 0 {
		files[0] = uintptr(p2cread)
	}
	if c2pwrite >= 0 {
		files[1] = uintptr(c2pwrite)
	}
	if errwrite >= 0 {
		files[2] = uintptr(errwrite)
	}
	for child, parent := range passFds {
		if child < len(files) {
			files[child] = uintptr(parent)
		}
	}
	for i := 3; i < len(files); i++ {
		if files[i] == 0 {
			// FIXME phase 64: close_fds should close gaps in the child;
			// Go's ForkExec requires a valid fd for every entry.
			files[i] = uintptr(i)
		}
	}
	attr := &syscall.ProcAttr{
		Dir:   dir,
		Env:   env,
		Files: files,
	}
	sysAttr := &syscall.SysProcAttr{}
	if callSetsid {
		sysAttr.Setsid = true
	}
	if pgidToSet >= 0 {
		sysAttr.Setpgid = true
		sysAttr.Pgid = pgidToSet
	}
	if uid >= 0 || gid >= 0 {
		cred := &syscall.Credential{}
		if uid >= 0 {
			cred.Uid = uint32(uid)
		} else {
			cred.Uid = uint32(syscall.Getuid())
		}
		if gid >= 0 {
			cred.Gid = uint32(gid)
		} else {
			cred.Gid = uint32(syscall.Getgid())
		}
		sysAttr.Credential = cred
	}
	attr.Sys = sysAttr
	pid, err := syscall.ForkExec(execPath, argv, attr)
	if err != nil {
		if errno, ok := err.(syscall.Errno); ok {
			return nil, pytypes.NewOSError(int(errno),
				pytypes.OSErrorStrerror(int(errno)), nil)
		}
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	return pytypes.Int(pid), nil
}
