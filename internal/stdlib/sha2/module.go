// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _sha2 module: sha224, sha256, sha384 and sha512 constructors with their
// SHA224Type..SHA512Type hash types.

package sha2

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// sha2UpdateDoc is CPython 3.15's sha2 update docstring.
const sha2UpdateDoc = "Update this hash object's state with the provided string."

// The four _sha2 hash types. CPython names them SHA224Type..SHA512Type.
var (
	sha224Type = hashlib.NewFixedHashType("SHA224Type", "_sha2", "", sha2UpdateDoc, nil)
	sha256Type = hashlib.NewFixedHashType("SHA256Type", "_sha2", "", sha2UpdateDoc, nil)
	sha384Type = hashlib.NewFixedHashType("SHA384Type", "_sha2", "", sha2UpdateDoc, nil)
	sha512Type = hashlib.NewFixedHashType("SHA512Type", "_sha2", "", sha2UpdateDoc, nil)
)

// sha2Module is the _sha2 ModuleImpl registered at package init.
var sha2Module = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_sha2", Doc: "SHA2 module"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "SHA224Type", Value: sha224Type},
		pytypes.DictItem{Key: "SHA256Type", Value: sha256Type},
		pytypes.DictItem{Key: "SHA384Type", Value: sha384Type},
		pytypes.DictItem{Key: "SHA512Type", Value: sha512Type},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("sha224", sha224Func, 0, "Return a new sha224 hash object."),
		pytypes.MustNewMethod("sha256", sha256Func, 0, "Return a new sha256 hash object."),
		pytypes.MustNewMethod("sha384", sha384Func, 0, "Return a new sha384 hash object."),
		pytypes.MustNewMethod("sha512", sha512Func, 0, "Return a new sha512 hash object."),
	},
}

// init prepares the _sha2 types and registers the module.
func init() {
	for _, t := range []*pytypes.Type{sha224Type, sha256Type, sha384Type, sha512Type} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	pytypes.RegisterModule(sha2Module)
}

// newSHA2 implements the shared constructor body for the four functions.
func newSHA2(name string, typ *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	data, err := hashlib.ParseSingleDataArg(name, args, kwargs)
	if err != nil {
		return nil, err
	}
	h := hashlib.NewHash(typ, hashlib.LookupAlg(name))
	if err := hashlib.WriteHashData(h, data); err != nil {
		return nil, err
	}
	return h, nil
}

// sha224Func implements _sha2.sha224(data=b”, *, usedforsecurity=True).
func sha224Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return newSHA2("sha224", sha224Type, args, kwargs)
}

// sha256Func implements _sha2.sha256(data=b”, *, usedforsecurity=True).
func sha256Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return newSHA2("sha256", sha256Type, args, kwargs)
}

// sha384Func implements _sha2.sha384(data=b”, *, usedforsecurity=True).
func sha384Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return newSHA2("sha384", sha384Type, args, kwargs)
}

// sha512Func implements _sha2.sha512(data=b”, *, usedforsecurity=True).
func sha512Func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return newSHA2("sha512", sha512Type, args, kwargs)
}
