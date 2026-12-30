// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// SipHash-1-3 used by _imp.source_hash.
package imp

import (
	"encoding/binary"
	"math/bits"
)

// siphash13 implements CPython's siphash13 keyed hash with k1 = 0, matching
// _Py_KeyedHash() used by _imp.source_hash.
func siphash13(k0, k1 uint64, src []byte) uint64 {
	v0 := k0 ^ 0x736f6d6570736575
	v1 := k1 ^ 0x646f72616e646f6d
	v2 := k0 ^ 0x6c7967656e657261
	v3 := k1 ^ 0x7465646279746573
	v := [4]uint64{v0, v1, v2, v3}
	b := uint64(len(src)) << 56
	i := 0
	for ; i+8 <= len(src); i += 8 {
		mi := binary.LittleEndian.Uint64(src[i : i+8])
		v[3] ^= mi
		sipRound(&v)
		v[0] ^= mi
	}
	var t uint64
	for j := 0; i+j < len(src); j++ {
		t |= uint64(src[i+j]) << (8 * j)
	}
	b |= t
	v[3] ^= b
	sipRound(&v)
	v[0] ^= b
	v[2] ^= 0xff
	sipRound(&v)
	sipRound(&v)
	sipRound(&v)
	return v[0] ^ v[1] ^ v[2] ^ v[3]
}

// sipRound performs one SipHash-1-3 single round.
func sipRound(v *[4]uint64) {
	v[0] += v[1]
	v[2] += v[3]
	v[1] = bits.RotateLeft64(v[1], 13) ^ v[0]
	v[3] = bits.RotateLeft64(v[3], 16) ^ v[2]
	v[0] = bits.RotateLeft64(v[0], 32)
	v[2] += v[1]
	v[0] += v[3]
	v[1] = bits.RotateLeft64(v[1], 17) ^ v[2]
	v[3] = bits.RotateLeft64(v[3], 21) ^ v[0]
	v[2] = bits.RotateLeft64(v[2], 32)
}
