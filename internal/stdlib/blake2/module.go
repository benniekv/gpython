// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _blake2 module: the blake2b and blake2s types, their parameter
// constants and the module registration.

package blake2

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// blake2UpdateDoc is CPython 3.15's blake2 update docstring.
const blake2UpdateDoc = "Update this hash object's state with the provided bytes-like object."

// The BLAKE2 parameter limits exposed as type and module constants.
const (
	blake2bMaxDigestSize = 64
	blake2bMaxKeySize    = 64
	blake2bPersonSize    = 16
	blake2bSaltSize      = 16
	blake2sMaxDigestSize = 32
	blake2sMaxKeySize    = 32
	blake2sPersonSize    = 8
	blake2sSaltSize      = 8
)

// blake2bType and blake2sType are the Python hash types.
var (
	blake2bType = hashlib.NewFixedHashType("blake2b", "_blake2",
		"Return a new BLAKE2b hash object.", blake2UpdateDoc,
		map[string]pytypes.Object{
			"MAX_DIGEST_SIZE": pytypes.Int(blake2bMaxDigestSize),
			"MAX_KEY_SIZE":    pytypes.Int(blake2bMaxKeySize),
			"PERSON_SIZE":     pytypes.Int(blake2bPersonSize),
			"SALT_SIZE":       pytypes.Int(blake2bSaltSize),
		})
	blake2sType = hashlib.NewFixedHashType("blake2s", "_blake2",
		"Return a new BLAKE2s hash object.", blake2UpdateDoc,
		map[string]pytypes.Object{
			"MAX_DIGEST_SIZE": pytypes.Int(blake2sMaxDigestSize),
			"MAX_KEY_SIZE":    pytypes.Int(blake2sMaxKeySize),
			"PERSON_SIZE":     pytypes.Int(blake2sPersonSize),
			"SALT_SIZE":       pytypes.Int(blake2sSaltSize),
		})
)

// blake2Spec is the per-variant constructor configuration.
type blake2Spec struct {
	name          string
	maxDigest     int
	maxKey        int
	maxSalt       int
	maxPerson     int
	blockSize     int
	nodeOffsetMax uint64
	typ           *pytypes.Type
}

// blake2bSpec and blake2sSpec configure the two constructors.
var (
	blake2bSpec = blake2Spec{name: "blake2b", maxDigest: blake2bMaxDigestSize,
		maxKey: blake2bMaxKeySize, maxSalt: blake2bSaltSize, maxPerson: blake2bPersonSize,
		blockSize: 128, nodeOffsetMax: ^uint64(0), typ: blake2bType}
	blake2sSpec = blake2Spec{name: "blake2s", maxDigest: blake2sMaxDigestSize,
		maxKey: blake2sMaxKeySize, maxSalt: blake2sSaltSize, maxPerson: blake2sPersonSize,
		blockSize: 64, nodeOffsetMax: (1 << 48) - 1, typ: blake2sType}
)

// blake2Module is the _blake2 ModuleImpl registered at package init.
var blake2Module = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_blake2",
		Doc:  "_blake2 provides BLAKE2b and BLAKE2s for hashlib\n",
	},
}

// init creates and ready the BLAKE2 types, connects the constructors and
// registers the module.
func init() {
	blake2bType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return newBlake2(blake2bSpec, args, kwargs)
	}
	blake2sType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return newBlake2(blake2sSpec, args, kwargs)
	}
	for _, t := range []*pytypes.Type{blake2bType, blake2sType} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	blake2Module.Globals = pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "BLAKE2B_MAX_DIGEST_SIZE", Value: pytypes.Int(blake2bMaxDigestSize)},
		pytypes.DictItem{Key: "BLAKE2B_MAX_KEY_SIZE", Value: pytypes.Int(blake2bMaxKeySize)},
		pytypes.DictItem{Key: "BLAKE2B_PERSON_SIZE", Value: pytypes.Int(blake2bPersonSize)},
		pytypes.DictItem{Key: "BLAKE2B_SALT_SIZE", Value: pytypes.Int(blake2bSaltSize)},
		pytypes.DictItem{Key: "BLAKE2S_MAX_DIGEST_SIZE", Value: pytypes.Int(blake2sMaxDigestSize)},
		pytypes.DictItem{Key: "BLAKE2S_MAX_KEY_SIZE", Value: pytypes.Int(blake2sMaxKeySize)},
		pytypes.DictItem{Key: "BLAKE2S_PERSON_SIZE", Value: pytypes.Int(blake2sPersonSize)},
		pytypes.DictItem{Key: "BLAKE2S_SALT_SIZE", Value: pytypes.Int(blake2sSaltSize)},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
		pytypes.DictItem{Key: "blake2b", Value: blake2bType},
		pytypes.DictItem{Key: "blake2s", Value: blake2sType},
	)
	pytypes.RegisterModule(blake2Module)
}
