// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Access checks, umask, mkfifo, mknod and extended attributes for posix.

package os

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixAccess implements access(path, mode, *, dir_fd=None, effective_ids=False, follow_symlinks=True).
func posixAccess(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"access() takes exactly 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("access", kwargs, "path", "mode", "dir_fd", "effective_ids", "follow_symlinks"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("access", args[0])
	if err != nil {
		return nil, err
	}
	mode, err := intArg("access", args[1])
	if err != nil {
		return nil, err
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	effective := false
	if v, ok := kwargs.Get("effective_ids"); ok {
		effective, err = optionalBool(v, false)
		if err != nil {
			return nil, err
		}
	}
	follow := keywordFollow(kwargs)
	flags := 0
	if effective {
		flags |= 0x200 // AT_EACCESS
	}
	if !follow {
		flags |= 0x100 // AT_SYMLINK_NOFOLLOW
	}
	if dirfd == atFdcwd && flags == 0 {
		err = syscall.Access(path, uint32(mode))
	} else {
		err = syscall.Faccessat(dirfd, path, uint32(mode), flags)
	}
	if err != nil {
		if errno, ok := errnoOf(err); ok && errno != syscall.ENOENT {
			// access returns False for ENOENT/ENOTDIR, true otherwise.
			_ = isBytes
			return pytypes.NewBool(errno != syscall.EACCES && errno != syscall.EROFS &&
				errno != syscall.ENOENT), nil
		}
		if errno, ok := errnoOf(err); ok && errno == syscall.ENOENT {
			return pytypes.False, nil
		}
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.True, nil
}

// posixUmask implements umask(mask).
func posixUmask(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"umask() takes exactly one argument (%d given)", len(args))
	}
	mask, err := intArg("umask", args[0])
	if err != nil {
		return nil, err
	}
	old := syscall.Umask(mask)
	return pytypes.Int(old), nil
}

// posixMkfifo implements mkfifo(path, mode=0o666, *, dir_fd=None).
func posixMkfifo(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mkfifo() takes 1 or 2 arguments (%d given)", len(args))
	}
	if err := checkKeywords("mkfifo", kwargs, "path", "mode", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("mkfifo", args[0])
	if err != nil {
		return nil, err
	}
	mode := 0o666
	if len(args) == 2 {
		mode, err = intArg("mkfifo", args[1])
		if err != nil {
			return nil, err
		}
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Mkfifo(path, uint32(mode))
	} else {
		err = mknodatRaw(dirfd, path, uint32(0o010000|mode), 0)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// mknodatRaw issues mknodat(2).
func mknodatRaw(dirfd int, path string, mode uint32, dev int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(259, // SYS_MKNODAT on linux/amd64
		uintptr(dirfd), uintptr(unsafe.Pointer(p)), uintptr(mode), uintptr(dev), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// posixMknod implements mknod(path, mode=0o600, device=0, *, dir_fd=None).
func posixMknod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mknod() takes 1 to 3 arguments (%d given)", len(args))
	}
	if err := checkKeywords("mknod", kwargs, "path", "mode", "device", "dir_fd"); err != nil {
		return nil, err
	}
	path, _, isBytes, err := pathArg("mknod", args[0])
	if err != nil {
		return nil, err
	}
	mode := 0o600
	device := 0
	if len(args) >= 2 {
		mode, err = intArg("mknod", args[1])
		if err != nil {
			return nil, err
		}
	}
	if len(args) >= 3 {
		device, err = intArg("mknod", args[2])
		if err != nil {
			return nil, err
		}
	}
	dirfd, err := dirFdArg(kwargs, "dir_fd")
	if err != nil {
		return nil, err
	}
	if dirfd == atFdcwd {
		err = syscall.Mknod(path, uint32(mode), device)
	} else {
		err = mknodatRaw(dirfd, path, uint32(mode), device)
	}
	if err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// xattrArgs parses (path, attribute, *, follow_symlinks=True) style arguments.
func xattrArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (string, string, bool, pytypes.Object, bool, error) {
	if len(args) < 2 {
		return "", "", false, nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at least 2 arguments (%d given)", name, len(args))
	}
	path, pathObj, isBytes, err := pathArg(name, args[0])
	if err != nil {
		return "", "", false, nil, false, err
	}
	attr, ok := args[1].(pytypes.String)
	if !ok {
		return "", "", false, nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() argument 2 must be str, not %s", name, args[1].Type().Name)
	}
	follow := keywordFollow(kwargs)
	return path, string(attr), isBytes, pathObj, follow, nil
}

// posixGetxattr implements getxattr(path, attribute, *, follow_symlinks=True).
func posixGetxattr(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	path, attr, isBytes, pathObj, follow, err := xattrArgs("getxattr", args, kwargs)
	if err != nil {
		return nil, err
	}
	num := uintptr(191) // SYS_GETXATTR
	if !follow {
		num = 192
	}
	var buf [65536]byte
	p, _ := syscall.BytePtrFromString(path)
	a, _ := syscall.BytePtrFromString(attr)
	n, _, errno := syscall.Syscall6(num, uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)), 0, 0)
	if errno != 0 {
		return nil, osErr(errno, pathObj)
	}
	_ = isBytes
	return pytypes.Bytes(append([]byte(nil), buf[:n]...)), nil
}

// posixSetxattr implements setxattr(path, attribute, value, flags=0, *, follow_symlinks=True).
func posixSetxattr(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setxattr() takes exactly 3 arguments (%d given)", len(args))
	}
	path, attr, _, pathObj, follow, err := xattrArgs("setxattr", args, kwargs)
	if err != nil {
		return nil, err
	}
	var value []byte
	switch v := args[2].(type) {
	case pytypes.Bytes:
		value = []byte(v)
	case pytypes.String:
		value = []byte(v)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not '%s'", args[2].Type().Name)
	}
	flags := 0
	if v, ok := kwargs.Get("flags"); ok {
		flags, err = intArg("setxattr", v)
		if err != nil {
			return nil, err
		}
	}
	num := uintptr(188) // SYS_SETXATTR
	if !follow {
		num = 189
	}
	p, _ := syscall.BytePtrFromString(path)
	a, _ := syscall.BytePtrFromString(attr)
	var ptr uintptr
	if len(value) > 0 {
		ptr = uintptr(unsafe.Pointer(&value[0]))
	}
	_, _, errno := syscall.Syscall6(num, uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(a)), ptr, uintptr(len(value)), uintptr(flags), 0)
	if errno != 0 {
		return nil, osErr(errno, pathObj)
	}
	return pytypes.None, nil
}

// posixListxattr implements listxattr(path, *, follow_symlinks=True).
func posixListxattr(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"listxattr() takes exactly one argument (%d given)", len(args))
	}
	path, pathObj, isBytes, err := pathArg("listxattr", args[0])
	if err != nil {
		return nil, err
	}
	follow := keywordFollow(kwargs)
	num := uintptr(194) // SYS_LISTXATTR
	if !follow {
		num = 195
	}
	var buf [65536]byte
	p, _ := syscall.BytePtrFromString(path)
	n, _, errno := syscall.Syscall(num, uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if errno != 0 {
		return nil, osErr(errno, pathObj)
	}
	var names []string
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] == 0 {
			if i > start {
				names = append(names, string(buf[start:i]))
			}
			start = i + 1
		}
	}
	out := pytypes.NewListSized(len(names))
	for i, name := range names {
		out.Items[i] = pathResult(name, isBytes)
	}
	return out, nil
}

// posixRemovexattr implements removexattr(path, attribute, *, follow_symlinks=True).
func posixRemovexattr(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	path, attr, _, pathObj, follow, err := xattrArgs("removexattr", args, kwargs)
	if err != nil {
		return nil, err
	}
	num := uintptr(197) // SYS_REMOVEXATTR
	if !follow {
		num = 198
	}
	p, _ := syscall.BytePtrFromString(path)
	a, _ := syscall.BytePtrFromString(attr)
	_, _, errno := syscall.Syscall(num, uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(a)), 0)
	if errno != 0 {
		return nil, osErr(errno, pathObj)
	}
	return pytypes.None, nil
}
