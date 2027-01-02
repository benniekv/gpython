// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _sha1 module: sha1(data=b'', *, usedforsecurity=True) and the SHA1Type
// hash type.

package sha1

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// sha1UpdateDoc is CPython 3.15's sha1.update docstring.
const sha1UpdateDoc = "Update this hash object's state with the provided string."

// sha1Type is the _sha1.SHA1Type hash type (type name "sha1").
var sha1Type = hashlib.NewFixedHashType("sha1", "_sha1", "", sha1UpdateDoc, nil)

// sha1Module is the _sha1 ModuleImpl registered at package init.
var sha1Module = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_sha1"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "SHA1Type", Value: sha1Type},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("sha1", sha1Func, 0, "Return a new sha1 hash object."),
	},
}

// init prepares the sha1 type and registers _sha1.
func init() {
	if err := sha1Type.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(sha1Module)
}

// sha1Func implements _sha1.sha1(data=b”, *, usedforsecurity=True).
func sha1Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	data, err := hashlib.ParseSingleDataArg("sha1", args, kwargs)
	if err != nil {
		return nil, err
	}
	h := hashlib.NewHash(sha1Type, hashlib.LookupAlg("sha1"))
	if err := hashlib.WriteHashData(h, data); err != nil {
		return nil, err
	}
	return h, nil
}
