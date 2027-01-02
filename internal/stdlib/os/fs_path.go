// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Directory and file creation, removal, rename and link operations for posix.

package os

import (
	stdos "os"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixMkdir implements posix.mkdir(path, mode=0o777, *, dir_fd=None).
func posixMkdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mkdir() takes 1 or 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("mkdir", kwargs, "path", "mode", "dir_fd"); err != nil {
		return nil, err
	}
	pathObj := args[0]
	if len(args) == 0 {
		pathObj = bindArg(args, kwargs, 0, "path")
	}
	path, _, isBytes, err := pathArg("mkdir", pathObj)
	if err != nil {
		return nil, err
	}
	mode := 0o777
	if len(args) == 2 {
		mode, err = intArg("mkdir", args[1])
		if err != nil {
			return nil, err
		}
	} else if v, ok := kwargs.Get("mode"); ok {
		mode, err = intArg("mkdir", v)
		if err != nil {
			return nil, err
		}
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Mkdir(path, uint32(mode))
	} else {
		err = syscall.Mkdirat(dirfd, path, uint32(mode))
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// posixRmdir implements posix.rmdir(path, *, dir_fd=None).
func posixRmdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"rmdir() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("rmdir", kwargs, "path", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("rmdir", args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Rmdir(path)
	} else {
		err = unlinkatRaw(dirfd, path, 0x200) // AT_REMOVEDIR
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// unlinkatRaw issues unlinkat(2).
func unlinkatRaw(dirfd int, path string, flags int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(263, // SYS_UNLINKAT on linux/amd64
		uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(flags))
	if errno != 0 {
		return errno
	}
	return nil
}

// posixRemove implements remove/unlink.
func posixRemove(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"remove() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("remove", kwargs, "path", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("remove", args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Unlink(path)
	} else {
		err = unlinkatRaw(dirfd, path, 0)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// posixRename implements rename/replace.
func posixRename(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"rename() takes exactly 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("rename", kwargs, "src", "dst", "src_dir_fd", "dst_dir_fd"); err != nil {
		return nil, err
	}
	src, _, srcBytes, err := pathArg("rename", args[0])
	if err != nil {
		return nil, err
	}
	dst, _, _, err := pathArg("rename", args[1])
	if err != nil {
		return nil, err
	}
	srcfd, err := dirFdArg(kwargs, "src_dir_fd")
	if err != nil {
		return nil, err
	}
	dstfd, err := dirFdArg(kwargs, "dst_dir_fd")
	if err != nil {
		return nil, err
	}
	if srcfd == atFdcwd && dstfd == atFdcwd {
		err = syscall.Rename(src, dst)
	} else {
		err = syscall.Renameat(srcfd, src, dstfd, dst)
	}
	if err != nil {
		return nil, osErr(err, pathResult(src, srcBytes))
	}
	return pytypes.None, nil
}

// posixLink implements posix.link(src, dst, *, src_dir_fd=None, dst_dir_fd=None, follow_symlinks=True).
func posixLink(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"link() takes exactly 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("link", kwargs, "src", "dst", "src_dir_fd", "dst_dir_fd", "follow_symlinks"); err != nil {
		return nil, err
	}
	src, _, srcBytes, err := pathArg("link", args[0])
	if err != nil {
		return nil, err
	}
	dst, _, _, err := pathArg("link", args[1])
	if err != nil {
		return nil, err
	}
	srcfd, err := dirFdArg(kwargs, "src_dir_fd")
	if err != nil {
		return nil, err
	}
	dstfd, err := dirFdArg(kwargs, "dst_dir_fd")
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
	flags := 0
	if !follow {
		flags = 0x400 // AT_SYMLINK_FOLLOW inverted: Linux linkat flag
	}
	if srcfd == atFdcwd && dstfd == atFdcwd && follow {
		err = syscall.Link(src, dst)
	} else {
		err = linkatRaw(srcfd, src, dstfd, dst, flags)
	}
	if err != nil {
		return nil, osErr(err, pathResult(src, srcBytes))
	}
	return pytypes.None, nil
}

// linkatRaw issues linkat(2).
func linkatRaw(olddirfd int, oldpath string, newdirfd int, newpath string, flags int) error {
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(265, // SYS_LINKAT on linux/amd64
		uintptr(olddirfd), uintptr(unsafe.Pointer(oldp)),
		uintptr(newdirfd), uintptr(unsafe.Pointer(newp)), uintptr(flags), 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// posixSymlink implements symlink(src, dst, target_is_directory=False, *, dir_fd=None).
func posixSymlink(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"symlink() takes 2 or 3 arguments (%d given)", len(args))
	}
	if err := checkKeywords("symlink", kwargs, "src", "dst", "target_is_directory", "dir_fd"); err != nil {
		return nil, err
	}
	src, _, srcBytes, err := pathArg("symlink", args[0])
	if err != nil {
		return nil, err
	}
	dst, _, _, err := pathArg("symlink", args[1])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Symlink(src, dst)
	} else {
		err = symlinkatRaw(src, dirfd, dst)
	}
	if err != nil {
		return nil, osErr(err, pathResult(dst, srcBytes))
	}
	return pytypes.None, nil
}

// symlinkatRaw issues symlinkat(2).
func symlinkatRaw(target string, newdirfd int, linkpath string) error {
	t, err := syscall.BytePtrFromString(target)
	if err != nil {
		return err
	}
	l, err := syscall.BytePtrFromString(linkpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall(266, // SYS_SYMLINKAT on linux/amd64
		uintptr(unsafe.Pointer(t)), uintptr(newdirfd), uintptr(unsafe.Pointer(l)))
	if errno != 0 {
		return errno
	}
	return nil
}

// posixReadlink implements posix.readlink(path, *, dir_fd=None).
func posixReadlink(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"readlink() takes exactly one argument (%d given)", len(args))
	}
	if err := checkKeywords("readlink", kwargs, "path", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("readlink", args[0])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	var target string
	if dirfd == atFdcwd {
		target, err = stdos.Readlink(path)
	} else {
		target, err = readlinkatRaw(dirfd, path)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pathResult(target, isBytes), nil
}

// readlinkatRaw issues readlinkat(2).
func readlinkatRaw(dirfd int, path string) (string, error) {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return "", err
	}
	var buf [4096]byte
	n, _, errno := syscall.Syscall6(267, // SYS_READLINKAT on linux/amd64
		uintptr(dirfd), uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0)
	if errno != 0 {
		return "", errno
	}
	return string(buf[:n]), nil
}
