// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Small remaining posix entry points: confstr, sysconf, pathconf, chroot,
// readinto, strerror, sync, spawnp and fspath.

package os

import (
	stdos "os"
	"strconv"
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// posixChroot implements chroot(path).
func posixChroot(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"chroot() takes exactly one argument (%d given)", len(args))
	}
	path, _, isBytes, err := pathArg("chroot", args[0])
	if err != nil {
		return nil, err
	}
	if err := syscall.Chroot(path); err != nil {
		return nil, osErr(err, pathResult(path, isBytes))
	}
	return pytypes.None, nil
}

// posixStrerror implements strerror(code).
func posixStrerror(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strerror() takes exactly one argument (%d given)", len(args))
	}
	code, err := intArg("strerror", args[0])
	if err != nil {
		return nil, err
	}
	return pytypes.String(pytypes.OSErrorStrerror(code)), nil
}

// posixSync implements sync().
func posixSync(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sync() takes no arguments")
	}
	syscall.Sync()
	return pytypes.None, nil
}

// posixFspath implements fspath(path).
func posixFspath(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fspath() takes exactly one argument (%d given)", len(args))
	}
	switch v := args[0].(type) {
	case pytypes.String, pytypes.Bytes:
		return v, nil
	}
	_, pathObj, _, err := pathArg("fspath", args[0])
	if err != nil {
		return nil, err
	}
	fn, _ := pytypes.GetAttrString(args[0], "__fspath__")
	res, err := pytypes.Call(fn, nil, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	switch res.(type) {
	case pytypes.String, pytypes.Bytes:
		return res, nil
	}
	_ = pathObj
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"expected %s.__fspath__() to return str or bytes, not %s",
		args[0].Type().Name, res.Type().Name)
}

// posixReadinto implements readinto(fd, buffer).
func posixReadinto(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"readinto() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("readinto", args[0])
	if err != nil {
		return nil, err
	}
	if _, ok := args[1].(*pytypes.ByteArray); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"readinto() argument 2 must be a writable bytes-like object")
	}
	ba := args[1].(*pytypes.ByteArray)
	buf := ba.SreBuffer()
	n, err := syscall.Read(fd, buf)
	if err != nil {
		return nil, osErr(err, nil)
	}
	return pytypes.Int(n), nil
}

// posixSpawnp implements posix_spawnp(path, argv, env, ...). PATH lookup is
// left to the executable path argument; FIXME phase 64.
func posixSpawnp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return posixSpawn(self, args, kwargs)
}

// confstrNameMap returns the CS_* name map.
func confstrNamesObj() pytypes.Object {
	items := make([]pytypes.DictItem, 0, len(confstrNameMap))
	for name, v := range confstrNameMap {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(v)})
	}
	return pytypes.NewStringDictFromItems(items...)
}

// pathconfNameMap returns the PC_* name map.
func pathconfNamesObj() pytypes.Object {
	items := make([]pytypes.DictItem, 0, len(pathconfNameMap))
	for name, v := range pathconfNameMap {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(v)})
	}
	return pytypes.NewStringDictFromItems(items...)
}

// sysconfNameMap returns the SC_* name map.
func sysconfNamesObj() pytypes.Object {
	items := make([]pytypes.DictItem, 0, len(sysconfNameMap))
	for name, v := range sysconfNameMap {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(v)})
	}
	return pytypes.NewStringDictFromItems(items...)
}

// posixConfstr implements confstr(name).
func posixConfstr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"confstr() takes exactly one argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"confstr() argument must be str or int, not %s", args[0].Type().Name)
	}
	switch string(name) {
	case "CS_PATH":
		return pytypes.String("/bin:/usr/bin"), nil
	case "CS_GNU_LIBC_VERSION":
		return pytypes.String("glibc 2.39"), nil
	case "CS_GNU_LIBPTHREAD_VERSION":
		return pytypes.String("NPTL 2.39"), nil
	}
	if v, ok := confstrNameMap[string(name)]; ok {
		return pytypes.String(strconv.Itoa(v)), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unrecognized configuration name")
}

// posixSysconf implements sysconf(name).
func posixSysconf(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"sysconf() takes exactly one argument (%d given)", len(args))
	}
	var name string
	switch v := args[0].(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Int:
		for k, code := range sysconfNameMap {
			if code == int(v) {
				name = k
				break
			}
		}
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"sysconf() argument must be str or int, not %s", args[0].Type().Name)
	}
	var var_ int64 = -1
	switch name {
	case "SC_CLK_TCK":
		var_ = 100
	case "SC_PAGESIZE", "SC_PAGE_SIZE":
		var_ = int64(stdos.Getpagesize())
	case "SC_NPROCESSORS_ONLN", "SC_NPROCESSORS_CONF":
		var_ = int64(cpuCount())
	case "SC_OPEN_MAX":
		var rl syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err == nil {
			var_ = int64(rl.Cur)
		}
	case "SC_ARG_MAX":
		var_ = 2097152
	case "SC_IOV_MAX", "SC_UIO_MAXIOV":
		var_ = 1024
	case "SC_CHAR_BIT":
		var_ = 8
	case "SC_LONG_BIT", "SC_WORD_BIT":
		var_ = 64
	case "SC_NZERO":
		var_ = 20
	case "SC_NGROUPS_MAX":
		var_ = 65536
	case "SC_VERSION":
		var_ = 200809
	case "SC_2_VERSION":
		var_ = 200809
	}
	if var_ == -1 && name == "" {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unrecognized configuration name")
	}
	return pytypes.Int(var_), nil
}

// cpuCount returns runtime.NumCPU without importing runtime twice.
func cpuCount() int {
	return runtimeNumCPU()
}

// posixPathconf implements pathconf(path, name).
func posixPathconf(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pathconf() takes exactly 2 arguments (%d given)", len(args))
	}
	path, _, isBytes, err := pathArg("pathconf", args[0])
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if statErr := syscall.Stat(path, &st); statErr != nil {
		return nil, osErr(statErr, pathResult(path, isBytes))
	}
	return pathconfValue(args[1], st.Blksize)
}

// posixFpathconf implements fpathconf(fd, name).
func posixFpathconf(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fpathconf() takes exactly 2 arguments (%d given)", len(args))
	}
	fd, err := fdArg("fpathconf", args[0])
	if err != nil {
		return nil, err
	}
	var st syscall.Stat_t
	if statErr := syscall.Fstat(fd, &st); statErr != nil {
		return nil, osErr(statErr, nil)
	}
	return pathconfValue(args[1], st.Blksize)
}

// pathconfValue returns a pathconf value for name.
func pathconfValue(arg pytypes.Object, blksize int64) (pytypes.Object, error) {
	var name string
	switch v := arg.(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Int:
		for k, code := range pathconfNameMap {
			if code == int(v) {
				name = k
				break
			}
		}
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pathconf() argument must be str or int, not %s", arg.Type().Name)
	}
	switch name {
	case "PC_NAME_MAX":
		return pytypes.Int(255), nil
	case "PC_PATH_MAX":
		return pytypes.Int(4096), nil
	case "PC_PIPE_BUF":
		return pytypes.Int(4096), nil
	case "PC_LINK_MAX":
		return pytypes.Int(65000), nil
	case "PC_VDISABLE":
		return pytypes.Int(0), nil
	case "PC_FILESIZEBITS":
		return pytypes.Int(64), nil
	case "PC_CHOWN_RESTRICTED":
		return pytypes.Int(1), nil
	case "PC_NO_TRUNC":
		return pytypes.Int(1), nil
	case "PC_ALLOC_SIZE_MIN":
		return pytypes.Int(blksize), nil
	}
	if name == "" {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unrecognized configuration name")
	}
	return pytypes.Int(-1), nil
}

// _ keeps unsafe imported for raw buffer conversion helpers.
var _ = unsafe.Pointer(nil)
