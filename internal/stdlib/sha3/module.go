// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _sha3 module: the sha3_224..sha3_512 and shake_128/shake_256 hash
// types, their constructor signatures and the SHA-3 type attributes.

package sha3

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// sha3UpdateDoc is CPython 3.15's SHA3.update docstring.
const sha3UpdateDoc = "Update this hash object's state with the provided bytes-like object."

// sha3Alg describes one _sha3 type.
type sha3Alg struct {
	name      string
	doc       string
	capacity  int
	rate      int
	suffix    string
	updateDoc string
	xof       bool
}

// sha3Algs are the six _sha3 types in CPython's order.
var sha3Algs = []sha3Alg{
	{name: "sha3_224", doc: "sha3_224([data], *, usedforsecurity=True) -> SHA3 object\n\nReturn a new SHA3 hash object with a hashbit length of 28 bytes.",
		capacity: 448, rate: 1152, suffix: "\x06", updateDoc: sha3UpdateDoc},
	{name: "sha3_256", doc: "sha3_256([data], *, usedforsecurity=True) -> SHA3 object\n\nReturn a new SHA3 hash object with a hashbit length of 32 bytes.",
		capacity: 512, rate: 1088, suffix: "\x06", updateDoc: sha3UpdateDoc},
	{name: "sha3_384", doc: "sha3_384([data], *, usedforsecurity=True) -> SHA3 object\n\nReturn a new SHA3 hash object with a hashbit length of 48 bytes.",
		capacity: 768, rate: 832, suffix: "\x06", updateDoc: sha3UpdateDoc},
	{name: "sha3_512", doc: "sha3_512([data], *, usedforsecurity=True) -> SHA3 object\n\nReturn a new SHA3 hash object with a hashbit length of 64 bytes.",
		capacity: 1024, rate: 576, suffix: "\x06", updateDoc: sha3UpdateDoc},
	{name: "shake_128", doc: "shake_128([data], *, usedforsecurity=True) -> SHAKE object\n\nReturn a new SHAKE hash object.",
		capacity: 256, rate: 1344, suffix: "\x1f", updateDoc: sha3UpdateDoc, xof: true},
	{name: "shake_256", doc: "shake_256([data], *, usedforsecurity=True) -> SHAKE object\n\nReturn a new SHAKE hash object.",
		capacity: 512, rate: 1088, suffix: "\x1f", updateDoc: sha3UpdateDoc, xof: true},
}

// sha3Types maps a type name to its Python type object.
var sha3Types = map[string]*pytypes.Type{}

// sha3Module is the _sha3 ModuleImpl registered at package init.
var sha3Module = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_sha3"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "implementation", Value: pytypes.String("HACL")},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	),
}

// init creates the six SHA-3 types, installs their constructors and registers
// the module.
func init() {
	globals := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "implementation", Value: pytypes.String("HACL")},
		pytypes.DictItem{Key: "_GIL_MINSIZE", Value: pytypes.Int(2048)},
	)
	for i := range sha3Algs {
		spec := sha3Algs[i]
		// SMOKE-FIX: setattr(_sha3.sha3_256(), "_capacity_bits", 1) raised
		// "no attribute" instead of CPython's read-only AttributeError;
		// expose the SHA-3 constants as read-only properties (covered by
		// sha3_probe.py "set capacity").
		extras := map[string]pytypes.Object{
			"_capacity_bits": hashlib.ReadOnlyConstant("_sha3."+spec.name, "_capacity_bits", pytypes.Int(spec.capacity)),
			"_rate_bits":     hashlib.ReadOnlyConstant("_sha3."+spec.name, "_rate_bits", pytypes.Int(spec.rate)),
			"_suffix":        hashlib.ReadOnlyConstant("_sha3."+spec.name, "_suffix", pytypes.Bytes(spec.suffix)),
		}
		var t *pytypes.Type
		if spec.xof {
			t = hashlib.NewXOFHashType(spec.name, "_sha3", spec.doc, spec.updateDoc, extras)
		} else {
			t = hashlib.NewFixedHashType(spec.name, "_sha3", spec.doc, spec.updateDoc, extras)
		}
		name := spec.name
		typ := t
		t.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			data, err := hashlib.ParseSingleDataArg("sha3_224", args, kwargs)
			if err != nil {
				return nil, err
			}
			h := hashlib.NewHash(typ, hashlib.LookupAlg(name))
			if err := hashlib.WriteHashData(h, data); err != nil {
				return nil, err
			}
			return h, nil
		}
		if err := t.Ready(); err != nil {
			panic(err)
		}
		sha3Types[name] = t
		globals.Set(name, t)
	}
	sha3Module.Globals = globals
	pytypes.RegisterModule(sha3Module)
}
