// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Scheduling, device numbers and private path helpers for posix.

package os

import (
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixSchedYield implements sched_yield().
func posixSchedYield(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_yield() takes no arguments")
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_SCHED_YIELD, 0, 0, 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixSchedPriorityMax implements sched_get_priority_max(policy).
func posixSchedPriorityMax(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return schedPriority("sched_get_priority_max", args, 146)
}

// posixSchedPriorityMin implements sched_get_priority_min(policy).
func posixSchedPriorityMin(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return schedPriority("sched_get_priority_min", args, 147)
}

// schedPriority issues one of the sched priority syscalls.
func schedPriority(name string, args pytypes.Tuple, num uintptr) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly one argument", name)
	}
	policy, err := intArg(name, args[0])
	if err != nil {
		return nil, err
	}
	r, _, errno := syscall.Syscall(num, uintptr(policy), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(int32(r)), nil
}

// posixSchedGetscheduler implements sched_getscheduler(pid).
func posixSchedGetscheduler(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_getscheduler() takes exactly one argument")
	}
	pid, err := intArg("sched_getscheduler", args[0])
	if err != nil {
		return nil, err
	}
	r, _, errno := syscall.Syscall(145, uintptr(pid), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Int(int32(r)), nil
}

// posixSchedSetscheduler implements sched_setscheduler(pid, policy, param).
func posixSchedSetscheduler(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_setscheduler() takes exactly 3 arguments")
	}
	pid, err := intArg("sched_setscheduler", args[0])
	if err != nil {
		return nil, err
	}
	policy, err := intArg("sched_setscheduler", args[1])
	if err != nil {
		return nil, err
	}
	prio, err := schedParamPriority(args[2])
	if err != nil {
		return nil, err
	}
	param := int32(prio)
	if _, _, errno := syscall.Syscall(144, uintptr(pid), uintptr(policy),
		uintptr(unsafe.Pointer(&param))); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// schedParamPriority extracts sched_priority from a sched_param value.
func schedParamPriority(obj pytypes.Object) (int, error) {
	if p, err := pytypes.GetAttrString(obj, "sched_priority"); err == nil && p != nil {
		return intArg("sched_param", p)
	}
	if seq, err := pytypes.SequenceTuple(obj); err == nil && len(seq) >= 1 {
		return intArg("sched_param", seq[0])
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "sched_param expected")
}

// posixSchedGetparam implements sched_getparam(pid).
func posixSchedGetparam(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_getparam() takes exactly one argument")
	}
	pid, err := intArg("sched_getparam", args[0])
	if err != nil {
		return nil, err
	}
	var prio int32
	if _, _, errno := syscall.Syscall(143, uintptr(pid), uintptr(unsafe.Pointer(&prio)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pystructseqNewSchedParam(int(prio)), nil
}

// posixSchedSetparam implements sched_setparam(pid, param).
func posixSchedSetparam(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_setparam() takes exactly 2 arguments")
	}
	pid, err := intArg("sched_setparam", args[0])
	if err != nil {
		return nil, err
	}
	prio, err := schedParamPriority(args[1])
	if err != nil {
		return nil, err
	}
	param := int32(prio)
	if _, _, errno := syscall.Syscall(142, uintptr(pid), uintptr(unsafe.Pointer(&param)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixSchedRRGetInterval implements sched_rr_get_interval(pid).
func posixSchedRRGetInterval(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_rr_get_interval() takes exactly one argument")
	}
	pid, err := intArg("sched_rr_get_interval", args[0])
	if err != nil {
		return nil, err
	}
	var ts syscall.Timespec
	if _, _, errno := syscall.Syscall(148, uintptr(pid), uintptr(unsafe.Pointer(&ts)), 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.Float(float64(ts.Sec) + float64(ts.Nsec)/1e9), nil
}

// posixSchedGetaffinity implements sched_getaffinity(pid).
func posixSchedGetaffinity(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_getaffinity() takes exactly one argument")
	}
	pid, err := intArg("sched_getaffinity", args[0])
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 128)
	n, _, errno := syscall.Syscall6(204, uintptr(pid), uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])), 0, 0, 0)
	if errno != 0 {
		return nil, osErr(errno, nil)
	}
	cpus := pytypes.NewStringDict()
	_ = cpus
	set := pytypes.NewList()
	for i := uintptr(0); i < n; i++ {
		b := buf[i]
		for bit := 0; bit < 8; bit++ {
			if b&(1<<uint(bit)) != 0 {
				set.Append(pytypes.Int(int(i)*8 + bit))
			}
		}
	}
	return set, nil
}

// posixSchedSetaffinity implements sched_setaffinity(pid, mask).
func posixSchedSetaffinity(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_setaffinity() takes exactly 2 arguments")
	}
	pid, err := intArg("sched_setaffinity", args[0])
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 128)
	seq, err := pytypes.SequenceTuple(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sched_setaffinity() argument 2 must be an iterable")
	}
	for _, item := range seq {
		cpu, err := intArg("sched_setaffinity", item)
		if err != nil {
			return nil, err
		}
		if cpu < 0 || cpu >= len(buf)*8 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "CPU number out of range")
		}
		buf[cpu/8] |= 1 << uint(cpu%8)
	}
	if _, _, errno := syscall.Syscall6(203, uintptr(pid), uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])), 0, 0, 0); errno != 0 {
		return nil, osErr(errno, nil)
	}
	return pytypes.None, nil
}

// posixMajor implements major(device).
func posixMajor(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "major() takes exactly one argument")
	}
	dev, err := pytypes.MakeGoInt64(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
	}
	major := (dev >> 8) & 0xfff
	major |= (dev >> 32) &^ 0xfff
	return pytypes.Int(major), nil
}

// posixMinor implements minor(device).
func posixMinor(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "minor() takes exactly one argument")
	}
	dev, err := pytypes.MakeGoInt64(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
	}
	minor := dev & 0xff
	minor |= (dev >> 12) &^ 0xff
	return pytypes.Int(minor), nil
}

// posixMakedev implements makedev(major, minor).
func posixMakedev(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "makedev() takes exactly 2 arguments")
	}
	major, err := pytypes.MakeGoInt64(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
	}
	minor, err := pytypes.MakeGoInt64(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
	}
	dev := ((major & 0xfff) << 8) | (minor & 0xff) |
		((major &^ 0xfff) << 32) | ((minor &^ 0xff) << 12)
	return pytypes.Int(dev), nil
}

// posixPathNormpath implements _path_normpath(path).
func posixPathNormpath(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_path_normpath() takes exactly one argument")
	}
	switch args[0].(type) {
	case pytypes.String, pytypes.Bytes:
	default:
		if !isPathLikeObj(args[0]) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"_path_normpath: path should be string, bytes or os.PathLike, not %s",
				args[0].Type().Name)
		}
	}
	path, _, isBytes, err := pathArg("_path_normpath", args[0])
	if err != nil {
		return nil, err
	}
	return pathResult(normpathPOSIX(path), isBytes), nil
}

// normpathPOSIX is CPython 3.15's posixpath.normpath algorithm.
func normpathPOSIX(path string) string {
	if path == "" {
		return "."
	}
	initialSlashes := 0
	if strings.HasPrefix(path, "//") && !strings.HasPrefix(path, "///") {
		initialSlashes = 2
	} else if strings.HasPrefix(path, "/") {
		initialSlashes = 1
	}
	comps := strings.Split(path, "/")
	out := make([]string, 0, len(comps))
	for _, comp := range comps {
		if comp == "" || comp == "." {
			continue
		}
		if comp != ".." || (initialSlashes == 0 && len(out) == 0) ||
			(len(out) > 0 && out[len(out)-1] == "..") {
			out = append(out, comp)
		} else if len(out) > 0 {
			out = out[:len(out)-1]
		}
	}
	res := strings.Repeat("/", initialSlashes) + strings.Join(out, "/")
	if res == "" {
		// SMOKE-FIX: phase 63's carried Lib/posixpath.py imports
		// posix._path_normpath as normpath; returning "/" for "." and "a/.."
		// broke normpath, abspath and pathlib. CPython returns ".".
		return "."
	}
	return res
}

// posixPathSplitrootEx implements _path_splitroot_ex(path).
func posixPathSplitrootEx(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_path_splitroot_ex() takes exactly one argument")
	}
	path, _, isBytes, err := pathArg("_path_splitroot_ex", args[0])
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(path, "//") && !strings.HasPrefix(path, "///") {
		root := "//"
		return pytypes.Tuple{pathResult("", isBytes), pathResult(root, isBytes),
			pathResult(strings.TrimPrefix(path, root), isBytes)}, nil
	}
	if strings.HasPrefix(path, "/") {
		return pytypes.Tuple{pathResult("", isBytes), pathResult("/", isBytes),
			pathResult(strings.TrimPrefix(path, "/"), isBytes)}, nil
	}
	return pytypes.Tuple{pathResult("", isBytes), pathResult("", isBytes), pathResult(path, isBytes)}, nil
}

// posixInputhook implements _inputhook().
func posixInputhook(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return pytypes.None, nil
}

// posixIsInputhookInstalled implements _is_inputhook_installed().
func posixIsInputhookInstalled(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return pytypes.False, nil
}

// posixRegisterAtFork implements register_at_fork(**kwargs).
func posixRegisterAtFork(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "register_at_fork() takes no positional arguments")
	}
	// FIXME phase 64: fork callbacks are stored by CPython and run around
	// fork; gpython's fork is not implemented yet.
	return pytypes.None, nil
}

// _ keeps time imported for elapsed times_result paths.
