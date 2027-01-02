// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Argument, path and error helpers shared by the posix accelerator files.

package os

import (
	"errors"
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// argTypeName returns the Python spelling of an argument type (None for None).
func argTypeName(obj pytypes.Object) string {
	if obj == nil || obj == pytypes.Object(pytypes.None) {
		return "None"
	}
	return obj.Type().Name
}

// pathArg converts a str, bytes or os.PathLike argument to a Go path. The
// boolean reports whether the original argument was bytes, so results use
// bytes too.
func pathArg(name string, obj pytypes.Object) (string, pytypes.Object, bool, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), obj, false, nil
	case pytypes.Bytes:
		return string(v), obj, true, nil
	}
	fn, err := pytypes.GetAttrString(obj, "__fspath__")
	if err == nil && fn != nil {
		res, callErr := pytypes.Call(fn, nil, pytypes.StringDict{})
		if callErr != nil {
			return "", obj, false, callErr
		}
		switch v := res.(type) {
		case pytypes.String:
			return string(v), obj, false, nil
		case pytypes.Bytes:
			return string(v), obj, true, nil
		default:
			return "", obj, false, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected %s.__fspath__() to return str or bytes, not %s",
				obj.Type().Name, res.Type().Name)
		}
	}
	return "", obj, false, pytypes.ExceptionNewf(pytypes.TypeError,
		"expected str, bytes or os.PathLike object, not %s", argTypeName(obj))
}

// pathStringArg is pathArg for the common case where the filename attribute
// records the original path object.
func pathStringArg(name string, obj pytypes.Object) (string, pytypes.Object, bool, error) {
	return pathArg(name, obj)
}

// intArg converts one Python integer argument to a Go int.
func intArg(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", argTypeName(obj))
	}
	return n, nil
}

// int64Arg converts one Python integer argument to a Go int64.
func int64Arg(name string, obj pytypes.Object) (int64, error) {
	n, err := pytypes.MakeGoInt64(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", argTypeName(obj))
	}
	return n, nil
}

// fdArg converts one Python integer argument to a Go file descriptor.
func fdArg(name string, obj pytypes.Object) (int, error) {
	return intArg(name, obj)
}

// pathResult converts a Go path to str or bytes depending on the input.
func pathResult(value string, isBytes bool) pytypes.Object {
	if isBytes {
		return pytypes.Bytes(value)
	}
	return pytypes.String(value)
}

// errnoOf extracts a syscall errno from err, or nil.
func errnoOf(err error) (syscall.Errno, bool) {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno, true
	}
	return 0, false
}

// osErr converts a Go error into a CPython OSError subclass. filename is the
// Python path object to attach, or nil.
func osErr(err error, filename pytypes.Object) error {
	if errno, ok := errnoOf(err); ok {
		return pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), filename)
	}
	if err == nil {
		return nil
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}

// pathErr is osErr with a string path converted to str/bytes according to the
// original argument.
func pathErr(err error, isBytes bool, path string) error {
	return osErr(err, pathResult(path, isBytes))
}

// osAttrErr attaches an errno plus a filename object to OSError.
func osAttrErr(errno syscall.Errno, filename pytypes.Object) error {
	return pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), filename)
}

// optionalInt returns an int keyword/positional value or def when absent/None.
func optionalInt(name string, obj pytypes.Object, def int) (int, error) {
	if obj == nil || obj == pytypes.Object(pytypes.None) {
		return def, nil
	}
	return intArg(name, obj)
}

// optionalBool returns a bool value or def when absent/None.
func optionalBool(obj pytypes.Object, def bool) (bool, error) {
	if obj == nil || obj == pytypes.Object(pytypes.None) {
		return def, nil
	}
	if b, ok := obj.(pytypes.Bool); ok {
		return bool(b), nil
	}
	if n, err := pytypes.MakeGoInt(obj); err == nil {
		return n != 0, nil
	}
	return false, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", argTypeName(obj))
}

// checkKeywords verifies every keyword name is in allowed.
func checkKeywords(name string, kwargs pytypes.StringDict, allowed ...string) error {
	for _, item := range kwargs.Items() {
		found := false
		for _, a := range allowed {
			if a == item.Key {
				found = true
				break
			}
		}
		if !found {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", name, item.Key)
		}
	}
	return nil
}

// bindArg returns positional argument at index or keyword value, with nil if
// absent.
func bindArg(args pytypes.Tuple, kwargs pytypes.StringDict, index int, key string) pytypes.Object {
	if index < len(args) {
		return args[index]
	}
	if v, ok := kwargs.Get(key); ok {
		return v
	}
	return nil
}

// environDict converts os.Environ() into the bytes-to-bytes dict CPython's
// posix.environ exposes.
func environDict() pytypes.StringDict {
	env := environEntries()
	dict := pytypes.NewStringDictSized(len(env))
	for k, v := range env {
		dict.M__setitem__(pytypes.Bytes(k), pytypes.Bytes(v))
	}
	return dict
}

// environEntries returns the current process environment as a Go map.
func environEntries() map[string]string {
	out := make(map[string]string)
	for _, entry := range osEnviron() {
		for i := 0; i < len(entry); i++ {
			if entry[i] == '=' {
				out[entry[:i]] = entry[i+1:]
				break
			}
		}
	}
	return out
}

// isPathLikeObj reports whether obj is str, bytes or has __fspath__.
func isPathLikeObj(obj pytypes.Object) bool {
	switch obj.(type) {
	case pytypes.String, pytypes.Bytes:
		return true
	}
	_, err := pytypes.GetAttrString(obj, "__fspath__")
	return err == nil
}
