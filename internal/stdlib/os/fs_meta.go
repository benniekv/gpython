// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Metadata operations (chmod, chown, utime, truncate) for posix.

package os

import (
	stdos "os"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixChmod implements chmod(path, mode, *, dir_fd=None, follow_symlinks=True).
func posixChmod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"chmod() takes exactly 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("chmod", kwargs, "path", "mode", "dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	mode, err := intArg("chmod", args[1])
	if err != nil {
		return nil, err
	}
	if n, ok := args[0].(pytypes.Int); ok {
		if err := syscall.Fchmod(int(n), uint32(mode)); err != nil {
			return nil, osErr(err, nil)
		}
		return pytypes.None, nil
	}
	path, _, isBytes, err := pathArg("chmod", args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd && keywordFollow(kwargs) {
		err = syscall.Chmod(path, uint32(mode))
	} else {
		flags := 0
		if !keywordFollow(kwargs) {
			flags = 0x100
		}
		err = syscall.Fchmodat(dirfd, path, uint32(mode), flags)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// keywordFollow reads the follow_symlinks keyword, defaulting to true.
func keywordFollow(kwargs pytypes.StringDict) bool {
	v, ok := kwargs.Get("follow_symlinks")
	if !ok || v == nil || v == pytypes.Object(pytypes.None) {
		return true
	}
	b, err := optionalBool(v, true)
	if err != nil {
		return true
	}
	return b
}

// posixFchmod implements fchmod(fd, mode).
func posixFchmod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fchmod() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("fchmod", args[0])
	if err != nil {
		return nil, err
	}
	mode, err := intArg("fchmod", args[1])
	if err != nil {
		return nil, err
	}
	if err := syscall.Fchmod(fd, uint32(mode)); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixChown implements chown(path, uid, gid, *, dir_fd=None, follow_symlinks=True).
func posixChown(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return posixChownImpl("chown", args, kwargs, true)
}

// posixLchown implements lchown(path, uid, gid).
func posixLchown(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return posixChownImpl("lchown", args, kwargs, false)
}

// posixChownImpl implements chown and lchown.
func posixChownImpl(name string, args pytypes.Tuple, kwargs pytypes.StringDict, follow bool) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly 3 arguments (%d given)", name, len(args))
	}
	if err := checkKeywords(name, kwargs, "path", "uid", "gid", "dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	if v, ok := kwargs.Get("follow_symlinks"); ok {
		b, err := optionalBool(v, true)
		if err != nil {
			return nil, err
		}
		follow = b
	}
	uid, err := intArg(name, args[1])
	if err != nil {
		return nil, err
	}
	gid, err := intArg(name, args[2])
	if err != nil {
		return nil, err
	}
	if n, ok := args[0].(pytypes.Int); ok {
		if err := syscall.Fchown(int(n), uid, gid); err != nil {
			return nil, osErr(err, nil)
		}
		return pytypes.None, nil
	}
	path, _, isBytes, err := pathArg(name, args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd && follow {
		err = syscall.Chown(path, uid, gid)
	} else if dirfd == atFdcwd && !follow && name == "lchown" {
		err = syscall.Lchown(path, uid, gid)
	} else {
		flags := 0
		if !follow {
			flags = 0x100
		}
		err = syscall.Fchownat(dirfd, path, uid, gid, flags)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// posixFchown implements fchown(fd, uid, gid).
func posixFchown(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fchown() takes exactly 3 arguments (%d given)", len(args))
	}
	fd, err := fdArg("fchown", args[0])
	if err != nil {
		return nil, err
	}
	uid, err := intArg("fchown", args[1])
	if err != nil {
		return nil, err
	}
	gid, err := intArg("fchown", args[2])
	if err != nil {
		return nil, err
	}
	if err := syscall.Fchown(fd, uid, gid); err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.None, nil
}

// posixUtime implements utime(path, times=None, *, ns=..., dir_fd=None, follow_symlinks=True).
func posixUtime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"utime() takes 1 or 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("utime", kwargs, "path", "times", "ns", "dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	var atime, mtime syscall.Timespec
	now := time.Now()
	atime = syscall.NsecToTimespec(now.UnixNano())
	mtime = atime
	if v, ok := kwargs.Get("ns"); ok && v != nil && v != pytypes.Object(pytypes.None) {
		seq, err := pytypes.SequenceTuple(v)
		if err != nil || len(seq) != 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"utime: 'ns' must be a tuple of two ints")
		}
		an, err := int64Arg("utime", seq[0])
		if err != nil {
			return nil, err
		}
		mn, err := int64Arg("utime", seq[1])
		if err != nil {
			return nil, err
		}
		atime = syscall.NsecToTimespec(an)
		mtime = syscall.NsecToTimespec(mn)
	} else if len(args) == 2 && args[1] != pytypes.Object(pytypes.None) {
		seq, err := pytypes.SequenceTuple(args[1])
		if err != nil || len(seq) != 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"utime: 'times' must be either a tuple of two numbers or None")
		}
		an, err := timeSecondsToNsec(seq[0])
		if err != nil {
			return nil, err
		}
		mn, err := timeSecondsToNsec(seq[1])
		if err != nil {
			return nil, err
		}
		atime = syscall.NsecToTimespec(an)
		mtime = syscall.NsecToTimespec(mn)
	}
	if n, ok := args[0].(pytypes.Int); ok {
		tv := []syscall.Timeval{
			syscall.NsecToTimeval(atime.Nano()),
			syscall.NsecToTimeval(mtime.Nano()),
		}
		if err := syscall.Futimes(int(n), tv); err != nil {
			return nil, osErr(err, nil)
		}
		return pytypes.None, nil
	}
	path, _, isBytes, err := pathArg("utime", args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	follow := keywordFollow(kwargs)
	times := []syscall.Timespec{atime, mtime}
	if dirfd == atFdcwd && follow {
		err = syscall.UtimesNano(path, times)
	} else {
		err = utimensatRaw(dirfd, path, times, follow)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// timeSecondsToNsec converts a Python seconds value to nanoseconds.
func timeSecondsToNsec(obj pytypes.Object) (int64, error) {
	switch v := obj.(type) {
	case pytypes.Float:
		return int64(float64(v) * 1e9), nil
	case pytypes.Int:
		return int64(v) * 1e9, nil
	case *pytypes.BigInt:
		n, err := v.GoInt64()
		if err != nil {
			return 0, err
		}
		return n * 1e9, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"utime: 'times' must be a tuple of two numbers or None")
}

// utimensatRaw issues utimensat(2).
func utimensatRaw(dirfd int, path string, times []syscall.Timespec, follow bool) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	flags := 0
	if !follow {
		flags = 0x100 // AT_SYMLINK_NOFOLLOW
	}
	_, _, errno := syscall.Syscall6(280, // SYS_UTIMENSAT on linux/amd64
		uintptr(dirfd), uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&times[0])), uintptr(flags), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// posixTruncate implements truncate(path, length).
func posixTruncate(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"truncate() takes exactly 2 arguments (%d given)", len(args))
	}
	length, err := int64Arg("truncate", args[1])
	if err != nil {
		return nil, err
	}
	if n, ok := args[0].(pytypes.Int); ok {
		if err := syscall.Ftruncate(int(n), length); err != nil {
			return nil, osErr(err, nil)
		}
		return pytypes.None, nil
	}
	path, _, isBytes, err := pathArg("truncate", args[0])
	if err != nil {
		return nil, err
	}
	if err := stdos.Truncate(path, length); err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}
