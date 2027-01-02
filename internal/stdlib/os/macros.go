// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The wait-status macros and the couple of runtime helpers extra.go needs.

package os

import (
	"runtime"

	"github.com/go-python/gpython/internal/pytypes"
)

// runtimeNumCPU returns GOMAXPROCS-independent logical CPU count.
func runtimeNumCPU() int { return runtime.NumCPU() }

// statusArg extracts one int status argument for the W* macros.
func statusArg(name string, args pytypes.Tuple) (int, error) {
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly one argument (%d given)", name, len(args))
	}
	return intArg(name, args[0])
}

// wifexited implements WIFEXITED(status).
func wifexited(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WIFEXITED", args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(st&0x7f == 0), nil
}

// wexitstatus implements WEXITSTATUS(status).
func wexitstatus(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WEXITSTATUS", args)
	if err != nil {
		return nil, err
	}
	return pytypes.Int((st >> 8) & 0xff), nil
}

// wifsignaled implements WIFSIGNALED(status).
func wifsignaled(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WIFSIGNALED", args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(((st&0x7f)+1)>>1 > 0), nil
}

// wtermsig implements WTERMSIG(status).
func wtermsig(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WTERMSIG", args)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(st & 0x7f), nil
}

// wcoredump implements WCOREDUMP(status).
func wcoredump(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WCOREDUMP", args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(st&0x80 != 0), nil
}

// wifstopped implements WIFSTOPPED(status).
func wifstopped(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WIFSTOPPED", args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(st&0xff == 0x7f), nil
}

// wstopsig implements WSTOPSIG(status).
func wstopsig(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WSTOPSIG", args)
	if err != nil {
		return nil, err
	}
	return pytypes.Int((st >> 8) & 0xff), nil
}

// wifcontinued implements WIFCONTINUED(status).
func wifcontinued(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	st, err := statusArg("WIFCONTINUED", args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(st == 0xffff), nil
}
