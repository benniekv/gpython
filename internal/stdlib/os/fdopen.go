// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"os"
	"strconv"

	"github.com/go-python/gpython/internal/pytypes"
	stdio "github.com/go-python/gpython/internal/stdlib/stdio"
)

const closefd_doc = `Close a file descriptor`

func closefd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pyfd pytypes.Object
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "i", []string{"fd"}, &pyfd)
	if err != nil {
		return nil, err
	}

	var (
		fd   = uintptr(pyfd.(pytypes.Int))
		name = strconv.Itoa(int(fd))
	)

	f := os.NewFile(fd, name)
	if f == nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
	}

	err = f.Close()
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

const fdopen_doc = `fdopen(fd, mode="r", buffering=-1, encoding=None) -> file object

Open a file descriptor through the _io stream stack.`

func fdopen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pyfd        pytypes.Object
		pymode      pytypes.Object = pytypes.String("r")
		pybuffering pytypes.Object = pytypes.Int(-1)
		pyencoding  pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(
		args, kwargs,
		"i|s#is#", []string{"fd", "mode", "buffering", "encoding"},
		&pyfd, &pymode, &pybuffering, &pyencoding,
	)
	if err != nil {
		return nil, err
	}

	var (
		fd   = uintptr(pyfd.(pytypes.Int))
		name = strconv.Itoa(int(fd))
		mode string
	)
	switch v := pymode.(type) {
	case pytypes.String:
		mode = string(v)
	case pytypes.Bytes:
		mode = string(v)
	}
	buffering, err := pytypes.MakeGoInt(pybuffering)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(fd, name)
	if f == nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
	}
	obj, err := stdio.OpenFD(f, pyfd, mode, buffering, pyencoding)
	if err != nil {
		// The fd was wrapped by os.NewFile above and is not owned by any
		// returned stream when OpenFD fails; closing it releases it.
		_ = f.Close()
		return nil, err
	}
	return obj, nil
}
