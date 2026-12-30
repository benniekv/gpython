// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _imp dynamic-loader stubs, code filename fix-up and source hashing.
package imp

import (
	"encoding/binary"

	"github.com/go-python/gpython/internal/pytypes"
)

// impCreateDynamic is a documented stub: gpython cannot load C extensions.
func impCreateDynamic(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var spec pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "create_dynamic", 1, 2, &spec); err != nil {
		return nil, err
	}
	nameObj, err := pytypes.GetAttrString(spec, "name")
	if err != nil {
		return nil, err
	}
	if _, ok := nameObj.(pytypes.String); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "name must be string, not %s", nameObj.Type().Name)
	}
	return nil, pytypes.ExceptionNewf(pytypes.ImportError, "%s",
		"gpython does not support dynamic extension modules")
}

// impExecDynamic is a documented stub: gpython has no dynamic module state.
func impExecDynamic(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var mod pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "exec_dynamic", 1, 1, &mod); err != nil {
		return nil, err
	}
	return pytypes.Int(0), nil
}

// impFixCoFilename implements _imp._fix_co_filename(code, path).
func impFixCoFilename(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var codeObj, pathObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_fix_co_filename", 2, 2, &codeObj, &pathObj); err != nil {
		return nil, err
	}
	code, ok := codeObj.(*pytypes.Code)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_fix_co_filename() argument 1 must be code, not %s", codeObj.Type().Name)
	}
	path, ok := pathObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_fix_co_filename() argument 2 must be str, not %s", pathObj.Type().Name)
	}
	fixCodeFilename(code, string(path))
	return pytypes.None, nil
}

// fixCodeFilename rewrites a code object's filename and the filenames of any
// nested code objects in its constants, as CPython's update_compiled_module
// does.
func fixCodeFilename(code *pytypes.Code, path string) {
	if code == nil {
		return
	}
	code.Filename = path
	for _, c := range code.Consts {
		if nested, ok := c.(*pytypes.Code); ok {
			fixCodeFilename(nested, path)
		}
	}
}

// impSourceHash implements _imp.source_hash(key, source).
func impSourceHash(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var keyObj, sourceObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "source_hash", 2, 2, &keyObj, &sourceObj); err != nil {
		return nil, err
	}
	key, err := pytypes.MakeGoInt(keyObj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", keyObj.Type().Name)
	}
	source, ok := sourceObj.(pytypes.Bytes)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not '%s'", sourceObj.Type().Name)
	}
	h := siphash13(uint64(int64(key)), 0, []byte(source))
	var out [8]byte
	binary.LittleEndian.PutUint64(out[:], h)
	return pytypes.Bytes(out[:]), nil
}
