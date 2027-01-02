// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _blake2.blake2b and _blake2.blake2s constructors and their parameter
// validation.

package blake2

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// blake2ArgNames lists the keyword arguments accepted by blake2b and blake2s
// in CPython's order.
var blake2ArgNames = []string{
	"data", "digest_size", "key", "salt", "person", "fanout", "depth",
	"leaf_size", "node_offset", "node_depth", "inner_size", "last_node",
	"usedforsecurity",
}

// newBlake2 implements blake2b(data=b”, *, digest_size=..., key=b”,
// salt=b”, person=b”, fanout=1, depth=1, leaf_size=0, node_offset=0,
// node_depth=0, inner_size=0, last_node=False, usedforsecurity=True).
func newBlake2(spec blake2Spec, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most 1 positional argument (%d given)", spec.name, len(args))
	}
	vals := map[string]pytypes.Object{}
	for _, item := range kwargs.Items() {
		known := false
		for _, name := range blake2ArgNames {
			if name == item.Key {
				known = true
				break
			}
		}
		if !known {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", spec.name, item.Key)
		}
		vals[item.Key] = item.Value
	}
	var data pytypes.Object = pytypes.Bytes("")
	if len(args) == 1 {
		data = args[0]
		if _, dup := vals["data"]; dup {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"argument for %s() given by name ('data') and position (1)", spec.name)
		}
	} else if v, ok := vals["data"]; ok {
		data = v
	}
	dataBytes, err := hashlib.BytesLikeHash(data)
	if err != nil {
		return nil, err
	}
	digestSize := int64(spec.maxDigest)
	if v, ok := vals["digest_size"]; ok {
		digestSize, err = hashlib.IntArg(v)
		if err != nil {
			return nil, err
		}
		if digestSize < 1 || digestSize > int64(spec.maxDigest) {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"digest_size for %s must be between 1 and %d bytes, got %d",
				spec.name, spec.maxDigest, digestSize)
		}
	}
	key, err := blake2BytesParam(vals, "key", "key", spec.maxKey)
	if err != nil {
		return nil, err
	}
	salt, err := blake2BytesParam(vals, "salt", "salt", spec.maxSalt)
	if err != nil {
		return nil, err
	}
	person, err := blake2BytesParam(vals, "person", "person", spec.maxPerson)
	if err != nil {
		return nil, err
	}
	fanout, err := blake2IntParam(vals, "fanout", 1, 0, 255)
	if err != nil {
		return nil, err
	}
	depth, err := blake2IntParam(vals, "depth", 1, 1, 255)
	if err != nil {
		return nil, err
	}
	nodeDepth, err := blake2IntParam(vals, "node_depth", 0, 0, 255)
	if err != nil {
		return nil, err
	}
	innerSize, err := blake2IntParam(vals, "inner_size", 0, 0, int64(spec.maxDigest))
	if err != nil {
		return nil, err
	}
	leafSize := uint64(0)
	if v, ok := vals["leaf_size"]; ok {
		leafSize, err = hashlib.UintArg(v, "leaf_size", math.MaxUint32)
		if err != nil {
			return nil, err
		}
	}
	nodeOffset := uint64(0)
	if v, ok := vals["node_offset"]; ok {
		nodeOffset, err = hashlib.UintArg(v, "node_offset", spec.nodeOffsetMax)
		if err != nil {
			return nil, err
		}
	}
	lastNode := false
	if v, ok := vals["last_node"]; ok {
		b, berr := pytypes.MakeBool(v)
		if berr != nil {
			return nil, berr
		}
		lastNode = b == pytypes.True
	}
	var core hashlib.HashCore
	if spec.name == "blake2b" {
		core = hashlib.NewBlake2bCore(hashlib.Blake2bParams{
			DigestSize: int(digestSize), Key: key, Salt: salt, Person: person,
			Fanout: int(fanout), Depth: int(depth), LeafSize: uint32(leafSize),
			NodeOffset: nodeOffset, NodeDepth: int(nodeDepth),
			InnerSize: int(innerSize), LastNode: lastNode,
		})
	} else {
		core = hashlib.NewBlake2sCore(hashlib.Blake2sParams{
			DigestSize: int(digestSize), Key: key, Salt: salt, Person: person,
			Fanout: int(fanout), Depth: int(depth), LeafSize: uint32(leafSize),
			NodeOffset: nodeOffset, NodeDepth: int(nodeDepth),
			InnerSize: int(innerSize), LastNode: lastNode,
		})
	}
	h := hashlib.NewFixedHash(spec.typ, spec.name, spec.blockSize, int(digestSize), core)
	if err := hashlib.WriteHashData(h, dataBytes); err != nil {
		return nil, err
	}
	return h, nil
}

// blake2BytesParam converts and length-checks the key, salt or person
// parameter kw.
func blake2BytesParam(vals map[string]pytypes.Object, kw, label string, max int) ([]byte, error) {
	v, ok := vals[kw]
	if !ok {
		return nil, nil
	}
	data, err := hashlib.BytesLike(v)
	if err != nil {
		return nil, err
	}
	if len(data) > max {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"maximum %s length is %d bytes, got %d", label, max, len(data))
	}
	return data, nil
}

// blake2IntParam converts an integer parameter kw with a default and a
// [lo, hi] range.
func blake2IntParam(vals map[string]pytypes.Object, kw string, def, lo, hi int64) (int64, error) {
	v, ok := vals[kw]
	if !ok {
		return def, nil
	}
	return hashlib.IntRangeArg(v, kw, lo, hi)
}
