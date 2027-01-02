// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Filesystem queries and directory traversal for the posix accelerator.

package os

import (
	"fmt"
	stdos "os"
	"strings"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// atFdcwd is Linux's AT_FDCWD constant.
const atFdcwd = -100

// statAtRaw issues newfstatat for dir_fd-relative stats.
func statAtRaw(dirfd int, path string, flags int, st *syscall.Stat_t) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(262, // SYS_NEWFSTATAT on linux/amd64
		uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(st)),
		uintptr(flags), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// dirFdArg resolves a dir_fd keyword argument, -100 when unset.
func dirFdArg(kwargs pytypes.StringDict, key string) (int, error) {
	v, ok := kwargs.Get(key)
	if !ok || v == nil || v == pytypes.Object(pytypes.None) {
		return atFdcwd, nil
	}
	return intArg(key, v)
}

// posixStat implements posix.stat(path, *, dir_fd=None, follow_symlinks=True).
func posixStat(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return posixStatImpl("stat", args, kwargs, true)
}

// posixLstat implements posix.lstat(path, *, dir_fd=None).
func posixLstat(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return posixStatImpl("lstat", args, kwargs, false)
}

// posixStatImpl implements stat and lstat.
func posixStatImpl(name string, args pytypes.Tuple, kwargs pytypes.StringDict, follow bool) (pytypes.Object, error) {
	if len(args) != 1 {
		if p, ok := kwargs.Get("path"); ok && len(args) == 0 {
			args = pytypes.Tuple{p}
		} else {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() takes exactly one argument (%d given)", name, len(args))
		}
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly one argument (%d given)", name, len(args))
	}
	if err := checkKeywords(name, kwargs, "path", "dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	if v, ok := kwargs.Get("follow_symlinks"); ok {
		b, err := optionalBool(v, true)
		if err != nil {
			return nil, err
		}
		follow = b
	}
	if n, ok := args[0].(pytypes.Int); ok {
		var st syscall.Stat_t
		if err := syscall.Fstat(int(n), &st); err != nil {
			return nil, osErr(err, args[0])
		}
		return makeStatResult(&st), nil
	}
	if !isPathLikeObj(args[0]) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s: path should be string, bytes, os.PathLike or integer, not %s",
			name, argTypeName(args[0]))
	}
	path, _, isBytes, err := pathArg(name, args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if dirfd == atFdcwd {
		if follow {
			err = syscall.Stat(path, &st)
		} else {
			err = syscall.Lstat(path, &st)
		}
	} else {
		flags := 0
		if !follow {
			flags = 0x100 // AT_SYMLINK_NOFOLLOW
		}
		err = statAtRaw(dirfd, path, flags, &st)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return makeStatResult(&st), nil
}

// posixFstat implements posix.fstat(fd).
func posixFstat(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fstat() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("fstat", args[0])
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return nil, osErr(err, nil)
	}
	return makeStatResult(&st), nil
}

// posixStatvfs implements posix.statvfs(path).
func posixStatvfs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"statvfs() takes exactly one argument (%d given)", len(args))
	}
	path, _, isBytes, err := pathArg("statvfs", args[0])
	if err != nil {
		return nil, err
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return makeStatvfsResult(&st), nil
}

// posixFstatvfs implements posix.fstatvfs(fd).
func posixFstatvfs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fstatvfs() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("fstatvfs", args[0])
	if err != nil {
		return nil, err
	}
	var st syscall.Statfs_t
	if err := syscall.Fstatfs(fd, &st); err != nil {
		return nil, osErr(err, nil)
	}
	return makeStatvfsResult(&st), nil
}

// posixStatx implements posix.statx(path, flags, mask, *, dir_fd=None, follow_symlinks=True).
func posixStatx(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"statx() takes 1 to 3 arguments (%d given)", len(args))
	}
	if err := checkKeywords("statx", kwargs, "dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("statx", args[0])
	if err != nil {
		return nil, err
	}
	follow := true
	if v, ok := kwargs.Get("follow_symlinks"); ok {
		b, err := optionalBool(v, true)
		if err != nil {
			return nil, err
		}
		follow = b
	}
	var st syscall.Stat_t
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		if follow {
			err = syscall.Stat(path, &st)
		} else {
			err = syscall.Lstat(path, &st)
		}
	} else {
		flags := 0
		if !follow {
			flags = 0x100
		}
		err = statAtRaw(dirfd, path, flags, &st)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return makeStatxResult(&st), nil
}

// listdirPath resolves the optional path argument shared by listdir/scandir.
func listdirPath(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (string, bool, pytypes.Object, error) {
	if len(args) > 1 {
		return "", false, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most 1 argument (%d given)", name, len(args))
	}
	if err := checkKeywords(name, kwargs, "path"); err != nil {
		return "", false, nil, err
	}
	var obj pytypes.Object = pytypes.Object(pytypes.String("."))
	if len(args) == 1 {
		obj = args[0]
	} else if v, ok := kwargs.Get("path"); ok {
		obj = v
	}
	if obj == nil || obj == pytypes.Object(pytypes.None) {
		obj = pytypes.String(".")
	}
	if n, ok := obj.(pytypes.Int); ok {
		path := fmt.Sprintf("/proc/self/fd/%d", int(n))
		return path, false, pytypes.String(path), nil
	}
	path, pathObj, isBytes, err := pathArg(name, obj)
	if err != nil {
		return "", false, nil, err
	}
	return path, isBytes, pathObj, nil
}

// posixListdir implements posix.listdir(path='.').
func posixListdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	path, isBytes, _, err := listdirPath("listdir", args, kwargs)
	if err != nil {
		return nil, err
	}
	entries, err := stdos.ReadDir(path)
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	out := pytypes.NewListSized(len(entries))
	for i, e := range entries {
		out.Items[i] = pathResult(e.Name(), isBytes)
	}
	return out, nil
}

// posixScandir implements posix.scandir(path='.').
func posixScandir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	path, isBytes, pathObj, err := listdirPath("scandir", args, kwargs)
	if err != nil {
		return nil, err
	}
	entries, err := buildDirEntries(path, isBytes)
	if err != nil {
		return nil, osErr(err, pathObj)
	}
	return &scandirIterator{entries: entries}, nil
}

// posixGetcwd implements posix.getcwd().
func posixGetcwd(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getcwd() takes no arguments (%d given)", len(args))
	}
	dir, err := stdos.Getwd()
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.String(dir), nil
}

// posixGetcwdb implements posix.getcwdb().
func posixGetcwdb(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getcwdb() takes no arguments (%d given)", len(args))
	}
	dir, err := stdos.Getwd()
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Bytes(dir), nil
}

// posixChdir implements posix.chdir(path).
func posixChdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"chdir() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("chdir", kwargs, "path"); err != nil {
		return nil, err
	}
	if n, ok := args[0].(pytypes.Int); ok {
		if err := syscall.Fchdir(int(n)); err != nil {
			return nil, osErr(err, args[0])
		}
		return pytypes.None, nil
	}
	if !isPathLikeObj(args[0]) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"chdir: path should be string, bytes, os.PathLike or integer, not %s",
			argTypeName(args[0]))
	}
	path, _, isBytes, err := pathArg("chdir", args[0])
	if err != nil {
		return nil, err
	}
	if err := syscall.Chdir(path); err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// posixFchdir implements posix.fchdir(fd).
func posixFchdir(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fchdir() takes exactly one argument (%d given)", len(args))
	}
	fd, err := fdArg("fchdir", args[0])
	if err != nil {
		return nil, err
	}
	if err := syscall.Fchdir(fd); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// _ keeps strings referenced by path result helpers in this file.
var _ = strings.TrimSpace
