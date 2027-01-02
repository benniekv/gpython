// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pyselect implements CPython 3.15's select accelerator module.
//
// The package is named pyselect because select is a Go keyword; the Python
// module is registered as "select". It exposes the measured 29 Linux constants,
// select.select and the poll and epoll classes, matching
// Modules/selectmodule.c.
package pyselect

import (
	"errors"
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// selectModule is the select module implementation.
var selectModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "select",
		Doc:  "This module provides access to the select() and poll() functions available in most operating systems.",
		// CPython loads select from lib-dynload, so dir(select) has __file__.
		FileDesc: "<builtin select>",
	},
	CodeSrc: "del __builtins__\n",
}

// init builds the module globals and methods and registers select.
func init() {
	items := make([]pytypes.DictItem, 0, len(selectConstants)+3)
	for name, value := range selectConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	items = append(items,
		pytypes.DictItem{Key: "error", Value: pytypes.OSError},
		pytypes.DictItem{Key: "poll", Value: pollType},
		pytypes.DictItem{Key: "epoll", Value: epollType},
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin select>")},
	)
	selectModule.Globals = pytypes.NewStringDictFromItems(items...)
	selectModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("select", selectSelect, 0,
			"select(rlist, wlist, xlist, timeout=None) -> (rlist, wlist, xlist)"),
	}
	pytypes.RegisterModule(selectModule)
}

// syscallError converts a Go errno to the matching OSError.
func syscallError(err error) error {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), nil)
	}
	if err == nil {
		return nil
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}

// fdOf extracts an int file descriptor from an int or an object with fileno().
func fdOf(obj pytypes.Object) (int, error) {
	if n, err := pytypes.MakeGoInt(obj); err == nil {
		return n, nil
	}
	fn, err := pytypes.GetAttrString(obj, "fileno")
	if err == nil && fn != nil {
		res, callErr := pytypes.Call(fn, nil, pytypes.StringDict{})
		if callErr != nil {
			return 0, callErr
		}
		if n, intErr := pytypes.MakeGoInt(res); intErr == nil {
			return n, nil
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"argument must be an int, or have a fileno() method.")
}

// setBit sets bit fd in the fd set.
func setBit(set *syscall.FdSet, fd int) {
	set.Bits[fd/64] |= 1 << (uint(fd) % 64)
}

// hasBit reports whether bit fd is set in the fd set.
func hasBit(set *syscall.FdSet, fd int) bool {
	return set.Bits[fd/64]&(1<<(uint(fd)%64)) != 0
}

// timeoutSeconds converts a Python timeout to float seconds.
func timeoutSeconds(obj pytypes.Object) (float64, error) {
	switch v := obj.(type) {
	case pytypes.Float:
		return float64(v), nil
	case pytypes.Int:
		return float64(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		n, err := v.GoInt64()
		if err != nil {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "timeout is too large")
		}
		return float64(n), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"timeout must be a float or None")
}

// selectSelect implements select.select(rlist, wlist, xlist[, timeout]).
func selectSelect(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 3 || len(args) > 4 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"select() takes 3 or 4 arguments (%d given)", len(args))
	}
	lists := make([][]pytypes.Object, 3)
	fds := make([][]int, 3)
	var sets [3]syscall.FdSet
	maxfd := -1
	for i := 0; i < 3; i++ {
		seq, err := pytypes.SequenceTuple(args[i])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"select() argument %d must be an iterable", i+1)
		}
		lists[i] = []pytypes.Object(seq)
		fds[i] = make([]int, len(seq))
		for j, obj := range seq {
			fd, err := fdOf(obj)
			if err != nil {
				return nil, err
			}
			if fd < 0 || fd >= 1024 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError,
					"filedescriptor out of range in select()")
			}
			fds[i][j] = fd
			setBit(&sets[i], fd)
			if fd > maxfd {
				maxfd = fd
			}
		}
	}
	var tv *syscall.Timeval
	if len(args) == 4 && args[3] != pytypes.Object(pytypes.None) {
		sec, err := timeoutSeconds(args[3])
		if err != nil {
			return nil, err
		}
		if sec < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"timeout must be non-negative")
		}
		total := int64(sec * 1e6)
		tv = &syscall.Timeval{Sec: total / 1000000, Usec: total % 1000000}
	}
	if maxfd < 0 {
		// No descriptors: sleep for the timeout, then return empty lists.
		if tv != nil {
			syscall.Nanosleep(&syscall.Timespec{
				Sec: tv.Sec, Nsec: tv.Usec * 1000,
			}, nil)
		}
		return pytypes.Tuple{pytypes.NewList(), pytypes.NewList(), pytypes.NewList()}, nil
	}
	_, err := syscall.Select(maxfd+1, &sets[0], &sets[1], &sets[2], tv)
	if err != nil {
		return nil, syscallError(err)
	}
	ready := [3]*pytypes.List{
		pytypes.NewList(), pytypes.NewList(), pytypes.NewList(),
	}
	for set := 0; set < 3; set++ {
		for j, fd := range fds[set] {
			if hasBit(&sets[set], fd) {
				ready[set].Append(lists[set][j])
			}
		}
	}
	return pytypes.Tuple{ready[0], ready[1], ready[2]}, nil
}
