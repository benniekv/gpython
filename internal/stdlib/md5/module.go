// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _md5 module: md5(data=b'', *, usedforsecurity=True) and the MD5Type
// hash type.

package md5

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// md5UpdateDoc is CPython 3.15's md5.update docstring.
const md5UpdateDoc = "Update this hash object's state with the provided string."

// md5Doc is CPython 3.15's md5 function docstring.
const md5Doc = "Return a new MD5 hash object; optionally initialized with a string."

// md5Type is the _md5.MD5Type hash type (type name "md5").
var md5Type = hashlib.NewFixedHashType("md5", "_md5", "", md5UpdateDoc, nil)

// md5Module is the _md5 ModuleImpl registered at package init.
var md5Module = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_md5"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "MD5Type", Value: md5Type},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("md5", md5Func, 0, md5Doc),
	},
}

// init prepares the md5 type and registers _md5.
func init() {
	if err := md5Type.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(md5Module)
}

// md5Func implements _md5.md5(data=b”, *, usedforsecurity=True).
func md5Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	data, err := hashlib.ParseSingleDataArg("md5", args, kwargs)
	if err != nil {
		return nil, err
	}
	alg := hashlib.LookupAlg("md5")
	h := hashlib.NewHash(md5Type, alg)
	if err := hashlib.WriteHashData(h, data); err != nil {
		return nil, err
	}
	return h, nil
}
