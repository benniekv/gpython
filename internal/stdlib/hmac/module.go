// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _hmac module: the HMAC type, UnknownHashError and the module
// registration.

package hmac

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// hmacType is the _hmac.HMAC type.
var hmacType = hashlib.NewHMACType("HMAC", "_hmac", "")

// newExceptionType creates _hmac.UnknownHashError, a ValueError subclass.
func newExceptionType(base *pytypes.Type, name, module string) *pytypes.Type {
	t := base.NewTypeFlags(name, "", nil, nil, 0)
	t.Base = base
	t.Module = module
	if err := t.Ready(); err != nil {
		panic(err)
	}
	return t
}

// unknownHashType is _hmac.UnknownHashError.
var unknownHashType = newExceptionType(pytypes.ValueError, "UnknownHashError", "_hmac")

// unknownHashError builds _hmac's unknown-algorithm error.
func unknownHashError(text string) error {
	return pytypes.ExceptionNewf(unknownHashType, "unsupported hash algorithm %s", text)
}

// computeNames are the fixed-algorithm compute_<name> functions.
var computeNames = []string{
	"md5", "sha1", "sha224", "sha256", "sha384", "sha512",
	"sha3_224", "sha3_256", "sha3_384", "sha3_512",
	"blake2b_32", "blake2s_32",
}

// hmacModule is the _hmac ModuleImpl registered at package init.
var hmacModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_hmac"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "HMAC", Value: hmacType},
		pytypes.DictItem{Key: "UnknownHashError", Value: unknownHashType},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("compute_digest", computeDigestFunc, 0,
			"Compute the HMAC digest for the given algorithm."),
		pytypes.MustNewMethod("new", newFunc, 0,
			"Return a new hmac object."),
	},
}

// init prepares the HMAC type, installs the compute functions and registers
// the module.
func init() {
	if err := hmacType.Ready(); err != nil {
		panic(err)
	}
	for _, name := range computeNames {
		fnName := name
		hmacModule.Methods = append(hmacModule.Methods, pytypes.MustNewMethod(
			"compute_"+name,
			func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
				return computeFixedFunc(fnName, args, kwargs)
			}, 0, "Compute the HMAC digest for the given algorithm."))
	}
	pytypes.RegisterModule(hmacModule)
}
