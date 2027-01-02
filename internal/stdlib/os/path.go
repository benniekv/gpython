// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Minimal os.path and os.fspath support pulled forward for Lib/zoneinfo's
// _tzpath.py. The full os/posixpath modules belong to phase 63.

package os

import (
	"os"
	pathpkg "path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// osPathModule is the minimal os.path object: a bare module with join,
// normpath, isabs and isfile, all measured against CPython 3.15.3's posixpath
// for the forms _tzpath.py uses.
//
// FIXME phase 63: the carried Lib/posixpath.py needs errno and replaces this
// object with the full os.path module.
var osPathModule = &pytypes.Module{
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__name__", Value: pytypes.String("posixpath")},
		pytypes.DictItem{Key: "join", Value: pathMethod("join", pathJoin)},
		pytypes.DictItem{Key: "normpath", Value: pathMethod("normpath", pathNormpath)},
		pytypes.DictItem{Key: "isabs", Value: pathMethod("isabs", pathIsabs)},
		pytypes.DictItem{Key: "isfile", Value: pathMethod("isfile", pathIsfile)},
	),
}

// pathMethod builds a module-style method callable from Python.
func pathMethod(name string, fn func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error)) *pytypes.Method {
	return pytypes.MustNewMethod(name, fn, 0, "")
}

// pathStr converts a path argument to a Go string, accepting str and bytes.
func pathStr(obj pytypes.Object, name string, index int) (string, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), nil
	case pytypes.Bytes:
		return string(v), nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() argument %d must be str or bytes, not %s", name, index, obj.Type().Name)
}

// pathJoin implements os.path.join(a, *p).
func pathJoin(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "join() takes at least 1 argument (0 given)")
	}
	parts := make([]string, len(args))
	for i, arg := range args {
		part, err := pathStr(arg, "join", i+1)
		if err != nil {
			return nil, err
		}
		parts[i] = part
	}
	result := parts[0]
	for _, part := range parts[1:] {
		if pathIsAbsString(part) {
			result = part
			continue
		}
		if result != "" && !strings.HasSuffix(result, "/") {
			result += "/"
		}
		result += part
	}
	return pytypes.String(result), nil
}

// pathIsAbsString reports whether p is an absolute POSIX path.
func pathIsAbsString(p string) bool {
	return strings.HasPrefix(p, "/")
}

// pathNormpath implements os.path.normpath(p) using POSIX path cleaning.
func pathNormpath(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"normpath() takes exactly 1 argument (%d given)", len(args))
	}
	p, err := pathStr(args[0], "normpath", 1)
	if err != nil {
		return nil, err
	}
	if p == "" {
		return pytypes.String("."), nil
	}
	cleaned := pathpkg.Clean(p)
	if strings.HasSuffix(p, "/") && cleaned != "/" {
		// CPython's normpath keeps a single trailing slash only for the root;
		// it drops it for other paths, matching path.Clean except for "/.".
		cleaned = strings.TrimSuffix(cleaned, "/")
	}
	return pytypes.String(cleaned), nil
}

// pathIsabs implements os.path.isabs(p).
func pathIsabs(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"isabs() takes exactly 1 argument (%d given)", len(args))
	}
	p, err := pathStr(args[0], "isabs", 1)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "windows" {
		return pytypes.NewBool(filepath.IsAbs(p)), nil
	}
	return pytypes.NewBool(pathIsAbsString(p)), nil
}

// pathIsfile implements os.path.isfile(p).
func pathIsfile(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"isfile() takes exactly 1 argument (%d given)", len(args))
	}
	p, err := pathStr(args[0], "isfile", 1)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(p)
	if err != nil {
		return pytypes.False, nil
	}
	return pytypes.NewBool(info.Mode().IsRegular()), nil
}

// osFspath implements os.fspath(path): str and bytes pass through unchanged.
func osFspath(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fspath() takes exactly one argument (%d given)", len(args))
	}
	switch args[0].(type) {
	case pytypes.String, pytypes.Bytes:
		return args[0], nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"expected str, bytes or os.PathLike object, not %s", args[0].Type().Name)
}
