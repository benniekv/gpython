// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// BLAKE2b implementation for the _blake2 accelerator.
//
// The parameter block is written exactly as RFC 7693 section 2.5 specifies so
// keyed hashing, salt, personalization, tree parameters and the last-node flag
// match CPython's _blake2.blake2b.

package hashlib

import (
	"encoding/binary"
	"math/bits"
)

// b2bIV is the BLAKE2b initialization vector (the SHA-512 IV).
var b2bIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b,
	0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f,
	0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

// b2Sigma is the BLAKE2 message schedule permutation table.
var b2Sigma = [10][16]uint8{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
}

// Blake2bParams holds the parameters of _blake2.blake2b.
type Blake2bParams struct {
	// DigestSize is the output length in bytes (1..64).
	DigestSize int
	// Key is the optional secret key (0..64 bytes).
	Key []byte
	// Salt is the optional salt (0..16 bytes).
	Salt []byte
	// Person is the optional personalization string (0..16 bytes).
	Person []byte
	// Fanout is the tree fanout (0..255).
	Fanout int
	// Depth is the tree depth (1..255).
	Depth int
	// LeafSize is the leaf block size (uint32).
	LeafSize uint32
	// NodeOffset is the node offset in the tree.
	NodeOffset uint64
	// NodeDepth is the depth of this node (0..255).
	NodeDepth int
	// InnerSize is the inner hash length (0..64).
	InnerSize int
	// LastNode marks the last node of the tree.
	LastNode bool
}

// b2bCore is the streaming BLAKE2b state; it is a value type so Clone is a
// struct copy.
type b2bCore struct {
	h         [8]uint64
	initial   [8]uint64
	t         [2]uint64
	buf       [128]byte
	buflen    int
	keyBuf    [128]byte
	keyBlock  int
	outlen    int
	lastNode  bool
	lastBlock bool
}

// newBlake2bCore creates a BLAKE2b state for the validated parameters p.
func newBlake2bCore(p Blake2bParams) *b2bCore {
	var param [64]byte
	param[0] = byte(p.DigestSize)
	param[1] = byte(len(p.Key))
	param[2] = byte(p.Fanout)
	param[3] = byte(p.Depth)
	binary.LittleEndian.PutUint32(param[4:8], p.LeafSize)
	binary.LittleEndian.PutUint64(param[8:16], p.NodeOffset)
	param[16] = byte(p.NodeDepth)
	param[17] = byte(p.InnerSize)
	copy(param[32:48], p.Salt)
	copy(param[48:64], p.Person)
	s := &b2bCore{outlen: p.DigestSize, lastNode: p.LastNode}
	for i := 0; i < 8; i++ {
		s.initial[i] = b2bIV[i] ^ binary.LittleEndian.Uint64(param[8*i:])
	}
	if len(p.Key) > 0 {
		copy(s.keyBuf[:], p.Key)
		s.keyBlock = 128
	}
	s.Reset()
	return s
}

// newDefaultBlake2b creates the default BLAKE2b-512 state.
func newDefaultBlake2b() HashCore {
	return newBlake2bCore(Blake2bParams{DigestSize: 64, Fanout: 1, Depth: 1})
}

// NewBlake2bCore builds a BLAKE2b state for the validated parameters p, for
// the _blake2.blake2b constructor.
func NewBlake2bCore(p Blake2bParams) HashCore {
	return newBlake2bCore(p)
}

// Reset restores the state to the initial parameter block and key block.
func (s *b2bCore) Reset() {
	s.h = s.initial
	s.t = [2]uint64{}
	s.buf = s.keyBuf
	s.buflen = s.keyBlock
	s.lastBlock = false
}

// Clone returns an independent copy of the state.
func (s *b2bCore) Clone() HashCore {
	d := *s
	return &d
}

// addCounter advances the 128-bit byte counter by n.
func (s *b2bCore) addCounter(n uint64) {
	s.t[0] += n
	if s.t[0] < n {
		s.t[1]++
	}
}

// Write absorbs p into the BLAKE2b state.
func (s *b2bCore) Write(p []byte) (int, error) {
	total := len(p)
	if len(p) == 0 {
		return 0, nil
	}
	if s.buflen+len(p) > 128 {
		fill := 128 - s.buflen
		copy(s.buf[s.buflen:], p[:fill])
		s.addCounter(128)
		s.compress(s.buf[:])
		s.buflen = 0
		p = p[fill:]
	}
	for len(p) > 128 {
		s.addCounter(128)
		s.compress(p[:128])
		p = p[128:]
	}
	if len(p) > 0 {
		// SMOKE-FIX: blake2b update(b"ab") then update(b"c") hashed only the
		// last chunk because the copy overwrote buf[0]; append at buflen as
		// the reference implementation does (covered by blake2_probe.py
		// incremental).
		s.buflen += copy(s.buf[s.buflen:], p)
	}
	return total, nil
}

// Sum appends the finalized digest to b without changing the state.
func (s *b2bCore) Sum(b []byte) []byte {
	d := *s
	d.addCounter(uint64(d.buflen))
	for i := d.buflen; i < 128; i++ {
		d.buf[i] = 0
	}
	d.lastBlock = true
	d.compress(d.buf[:])
	var out [64]byte
	for i := 0; i < 8; i++ {
		binary.LittleEndian.PutUint64(out[8*i:], d.h[i])
	}
	return append(b, out[:d.outlen]...)
}

// compress runs the BLAKE2b compression function on one 128-byte block.
func (s *b2bCore) compress(block []byte) {
	var m [16]uint64
	for i := 0; i < 16; i++ {
		m[i] = binary.LittleEndian.Uint64(block[8*i:])
	}
	var v [16]uint64
	copy(v[:8], s.h[:])
	copy(v[8:], b2bIV[:])
	v[12] ^= s.t[0]
	v[13] ^= s.t[1]
	if s.lastBlock {
		v[14] = ^v[14]
		// SMOKE-FIX: blake2b(keyed, tree) differed from CPython because the
		// last-node flag was applied while compressing the non-final key
		// block; CPython sets f1 only together with the final block flag
		// (covered by blake2_probe.py tree).
		if s.lastNode {
			v[15] = ^v[15]
		}
	}
	for r := 0; r < 12; r++ {
		sig := &b2Sigma[r%10]
		b2bG(&v, 0, 4, 8, 12, m[sig[0]], m[sig[1]])
		b2bG(&v, 1, 5, 9, 13, m[sig[2]], m[sig[3]])
		b2bG(&v, 2, 6, 10, 14, m[sig[4]], m[sig[5]])
		b2bG(&v, 3, 7, 11, 15, m[sig[6]], m[sig[7]])
		b2bG(&v, 0, 5, 10, 15, m[sig[8]], m[sig[9]])
		b2bG(&v, 1, 6, 11, 12, m[sig[10]], m[sig[11]])
		b2bG(&v, 2, 7, 8, 13, m[sig[12]], m[sig[13]])
		b2bG(&v, 3, 4, 9, 14, m[sig[14]], m[sig[15]])
	}
	for i := 0; i < 8; i++ {
		s.h[i] ^= v[i] ^ v[i+8]
	}
}

// b2bG is the BLAKE2b mixing function.
func b2bG(v *[16]uint64, a, b, c, d int, x, y uint64) {
	v[a] = v[a] + v[b] + x
	v[d] = bits.RotateLeft64(v[d]^v[a], -32)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -24)
	v[a] = v[a] + v[b] + y
	v[d] = bits.RotateLeft64(v[d]^v[a], -16)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -63)
}
