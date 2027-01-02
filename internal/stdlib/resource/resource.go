// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package resource implements CPython 3.15's resource accelerator module.
//
// The module exposes the measured 22 Linux constants, struct_rusage,
// getrlimit, setrlimit, prlimit, getrusage and getpagesize, matching
// Modules/resource.c.
package resource

import (
	"math/big"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// rusageType is resource.struct_rusage with the sixteen Linux rusage fields.
var rusageType = pystructseq.NewType(pystructseq.Spec{
	Name:   "struct_rusage",
	Module: "resource",
	Doc:    "struct_rusage: Result from getrusage.",
	Fields: []string{
		"ru_utime", "ru_stime", "ru_maxrss", "ru_ixrss", "ru_idrss",
		"ru_isrss", "ru_minflt", "ru_majflt", "ru_nswap", "ru_inblock",
		"ru_oublock", "ru_msgsnd", "ru_msgrcv", "ru_nsignals",
		"ru_nvcsw", "ru_nivcsw",
	},
	SeqLen: 16,
})

// resourceModule is the resource module implementation.
var resourceModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "resource",
		Doc:  "Resource usage information.",
		// CPython loads resource from lib-dynload, so dir(resource)
		// includes __file__.
		FileDesc: "<builtin resource>",
	},
	CodeSrc: "del __builtins__\n",
}

// init builds the module globals and methods and registers resource.
func init() {
	items := make([]pytypes.DictItem, 0, len(resourceConstants)+2)
	for name, value := range resourceConstants {
		var obj pytypes.Object = pytypes.Int(value)
		// The three RLIM_* infinity spellings are stored as -1 sentinels in
		// resourceConstants; RUSAGE_CHILDREN is a real -1.
		if value == -1 && strings.HasPrefix(name, "RLIM_") {
			obj = rlimitValue(^uint64(0))
		}
		items = append(items, pytypes.DictItem{Key: name, Value: obj})
	}
	items = append(items,
		pytypes.DictItem{Key: "error", Value: pytypes.OSError},
		pytypes.DictItem{Key: "struct_rusage", Value: rusageType},
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin resource>")},
	)
	resourceModule.Globals = pytypes.NewStringDictFromItems(items...)
	resourceModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("getpagesize", getpagesize, 0, "Returns the number of bytes in a page."),
		pytypes.MustNewMethod("getrlimit", getrlimit, 0,
			"getrlimit(resource) -> (soft_limit, hard_limit)"),
		pytypes.MustNewMethod("setrlimit", setrlimit, 0,
			"setrlimit(resource, limits) -> None"),
		pytypes.MustNewMethod("prlimit", prlimit, 0,
			"prlimit(pid, resource[, limits]) -> (soft_limit, hard_limit)"),
		pytypes.MustNewMethod("getrusage", getrusage, 0,
			"getrusage(resource) -> struct_rusage"),
	}
	pytypes.RegisterModule(resourceModule)
}

// intArg converts one integer argument with CPython's TypeError wording.
func intArg(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return n, nil
}

// checkCount enforces an exact argument count.
func checkCount(name string, args pytypes.Tuple, want int) error {
	if len(args) != want {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly %d argument%s (%d given)", name, want,
			map[bool]string{true: "", false: "s"}[want == 1], len(args))
	}
	return nil
}

// getpagesize implements getpagesize().
func getpagesize(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := checkCount("getpagesize", args, 0); err != nil {
		return nil, err
	}
	return pytypes.Int(os.Getpagesize()), nil
}

// getrlimit implements getrlimit(resource).
func getrlimit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := checkCount("getrlimit", args, 1); err != nil {
		return nil, err
	}
	res, err := intArg("getrlimit", args[0])
	if err != nil {
		return nil, err
	}
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(res, &rl); err != nil {
		return nil, rlimitError(err)
	}
	return pytypes.Tuple{rlimitValue(rl.Cur), rlimitValue(rl.Max)}, nil
}

// rlimitValue converts an rlimit uint64 to a Python int, using BigInt for
// values above IntMax (RLIM_INFINITY on 64-bit Linux).
func rlimitValue(v uint64) pytypes.Object {
	if v <= uint64(pytypes.IntMax) {
		return pytypes.Int(v)
	}
	return (*pytypes.BigInt)(new(big.Int).SetUint64(v))
}

// rlimitError maps EINVAL to CPython resource's ValueError.
func rlimitError(err error) error {
	if err == syscall.EINVAL {
		return pytypes.ExceptionNewf(pytypes.ValueError, "invalid resource specified")
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}

// parseLimits converts the limits argument to a syscall.Rlimit.
func parseLimits(obj pytypes.Object) (syscall.Rlimit, error) {
	seq, err := pytypes.SequenceTuple(obj)
	if err != nil || len(seq) != 2 {
		return syscall.Rlimit{}, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected tuple of two integers")
	}
	cur, err := uintArg("setrlimit", seq[0])
	if err != nil {
		return syscall.Rlimit{}, err
	}
	max, err := uintArg("setrlimit", seq[1])
	if err != nil {
		return syscall.Rlimit{}, err
	}
	return syscall.Rlimit{Cur: cur, Max: max}, nil
}

// uintArg converts a Python int (including BigInt) to uint64.
func uintArg(name string, obj pytypes.Object) (uint64, error) {
	if bigVal, ok := obj.(*pytypes.BigInt); ok {
		b := (*big.Int)(bigVal)
		if b.Sign() < 0 {
			if b.IsInt64() && b.Int64() == -1 {
				return ^uint64(0), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"can't convert negative value to unsigned int")
		}
		return b.Uint64(), nil
	}
	n, err := pytypes.MakeGoInt64(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	if n == -1 {
		// CPython treats -1 as RLIM_INFINITY in setrlimit's limits tuple.
		return ^uint64(0), nil
	}
	if n < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
			"can't convert negative value to unsigned int")
	}
	return uint64(n), nil
}

// setrlimit implements setrlimit(resource, limits).
func setrlimit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := checkCount("setrlimit", args, 2); err != nil {
		return nil, err
	}
	res, err := intArg("setrlimit", args[0])
	if err != nil {
		return nil, err
	}
	rl, err := parseLimits(args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Setrlimit(res, &rl); err != nil {
		return nil, rlimitError(err)
	}
	return pytypes.None, nil
}

// prlimit64Struct mirrors Linux's struct rlimit64.
type prlimit64Struct struct {
	Cur uint64
	Max uint64
}

// prlimit implements prlimit(pid, resource[, limits]).
func prlimit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"prlimit() takes 2 to 3 arguments (%d given)", len(args))
	}
	pid, err := intArg("prlimit", args[0])
	if err != nil {
		return nil, err
	}
	res, err := intArg("prlimit", args[1])
	if err != nil {
		return nil, err
	}
	if pid == 0 && len(args) == 2 {
		var rl syscall.Rlimit
		if err := syscall.Getrlimit(res, &rl); err != nil {
			return nil, rlimitError(err)
		}
		return pytypes.Tuple{rlimitValue(rl.Cur), rlimitValue(rl.Max)}, nil
	}
	if pid == 0 && len(args) == 3 {
		rl, err := parseLimits(args[2])
		if err != nil {
			return nil, err
		}
		if err := syscall.Setrlimit(res, &rl); err != nil {
			return nil, rlimitError(err)
		}
		return pytypes.None, nil
	}
	var newRl *prlimit64Struct
	var arg3 uintptr
	if len(args) == 3 {
		limits, err := parseLimits(args[2])
		if err != nil {
			return nil, err
		}
		newRl = &prlimit64Struct{Cur: limits.Cur, Max: limits.Max}
		arg3 = uintptr(unsafe.Pointer(newRl))
	}
	var oldRl prlimit64Struct
	_, _, errno := syscall.Syscall6(302, uintptr(pid), uintptr(res), arg3,
		uintptr(unsafe.Pointer(&oldRl)), 0, 0)
	if errno != 0 {
		return nil, rlimitError(errno)
	}
	if len(args) == 3 {
		return pytypes.None, nil
	}
	return pytypes.Tuple{rlimitValue(oldRl.Cur), rlimitValue(oldRl.Max)}, nil
}

// timevalSeconds converts a syscall.Timeval to Python seconds.
func timevalSeconds(tv syscall.Timeval) pytypes.Float {
	return pytypes.Float(tv.Sec) + pytypes.Float(tv.Usec)/1e6
}

// getrusage implements getrusage(resource).
func getrusage(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := checkCount("getrusage", args, 1); err != nil {
		return nil, err
	}
	who, err := intArg("getrusage", args[0])
	if err != nil {
		return nil, err
	}
	var ru syscall.Rusage
	if err := syscall.Getrusage(who, &ru); err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	values := []pytypes.Object{
		timevalSeconds(ru.Utime),
		timevalSeconds(ru.Stime),
		pytypes.Int(ru.Maxrss),
		pytypes.Int(ru.Ixrss),
		pytypes.Int(ru.Idrss),
		pytypes.Int(ru.Isrss),
		pytypes.Int(ru.Minflt),
		pytypes.Int(ru.Majflt),
		pytypes.Int(ru.Nswap),
		pytypes.Int(ru.Inblock),
		pytypes.Int(ru.Oublock),
		pytypes.Int(ru.Msgsnd),
		pytypes.Int(ru.Msgrcv),
		pytypes.Int(ru.Nsignals),
		pytypes.Int(ru.Nvcsw),
		pytypes.Int(ru.Nivcsw),
	}
	return pystructseq.New(rusageType, values), nil
}
