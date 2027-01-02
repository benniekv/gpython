// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// BLAKE2s implementation for the _blake2 accelerator.

package hashlib

import (
	"encoding/binary"
	"math/bits"
)

// b2sIV is the BLAKE2s initialization vector (the SHA-256 IV).
var b2sIV = [8]uint32{
	0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a,
	0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
}

// Blake2sParams holds the parameters of _blake2.blake2s.
type Blake2sParams struct {
	// DigestSize is the output length in bytes (1..32).
	DigestSize int
	// Key is the optional secret key (0..32 bytes).
	Key []byte
	// Salt is the optional salt (0..8 bytes).
	Salt []byte
	// Person is the optional personalization string (0..8 bytes).
	Person []byte
	// Fanout is the tree fanout (0..255).
	Fanout int
	// Depth is the tree depth (1..255).
	Depth int
	// LeafSize is the leaf block size (uint32).
	LeafSize uint32
	// NodeOffset is the 48-bit node offset in the tree.
	NodeOffset uint64
	// NodeDepth is the depth of this node (0..255).
	NodeDepth int
	// InnerSize is the inner hash length (0..32).
	InnerSize int
	// LastNode marks the last node of the tree.
	LastNode bool
}

// b2sCore is the streaming BLAKE2s state.
type b2sCore struct {
	h         [8]uint32
	initial   [8]uint32
	t         uint64
	buf       [64]byte
	buflen    int
	keyBuf    [64]byte
	keyBlock  int
	outlen    int
	lastNode  bool
	lastBlock bool
}

// newBlake2sCore creates a BLAKE2s state for the validated parameters p.
func newBlake2sCore(p Blake2sParams) *b2sCore {
	var param [32]byte
	param[0] = byte(p.DigestSize)
	param[1] = byte(len(p.Key))
	param[2] = byte(p.Fanout)
	param[3] = byte(p.Depth)
	binary.LittleEndian.PutUint32(param[4:8], p.LeafSize)
	for i := 0; i < 6; i++ {
		param[8+i] = byte(p.NodeOffset >> (8 * uint(i)))
	}
	param[14] = byte(p.NodeDepth)
	param[15] = byte(p.InnerSize)
	copy(param[16:24], p.Salt)
	copy(param[24:32], p.Person)
	s := &b2sCore{outlen: p.DigestSize, lastNode: p.LastNode}
	for i := 0; i < 8; i++ {
		s.initial[i] = b2sIV[i] ^ binary.LittleEndian.Uint32(param[4*i:])
	}
	if len(p.Key) > 0 {
		copy(s.keyBuf[:], p.Key)
		s.keyBlock = 64
	}
	s.Reset()
	return s
}

// newDefaultBlake2s creates the default BLAKE2s-256 state.
func newDefaultBlake2s() HashCore {
	return newBlake2sCore(Blake2sParams{DigestSize: 32, Fanout: 1, Depth: 1})
}

// NewBlake2sCore builds a BLAKE2s state for the validated parameters p, for
// the _blake2.blake2s constructor.
func NewBlake2sCore(p Blake2sParams) HashCore {
	return newBlake2sCore(p)
}

// Reset restores the state to the initial parameter block and key block.
func (s *b2sCore) Reset() {
	s.h = s.initial
	s.t = 0
	s.buf = s.keyBuf
	s.buflen = s.keyBlock
	s.lastBlock = false
}

// Clone returns an independent copy of the state.
func (s *b2sCore) Clone() HashCore {
	d := *s
	return &d
}

// Write absorbs p into the BLAKE2s state.
func (s *b2sCore) Write(p []byte) (int, error) {
	total := len(p)
	if len(p) == 0 {
		return 0, nil
	}
	if s.buflen+len(p) > 64 {
		fill := 64 - s.buflen
		copy(s.buf[s.buflen:], p[:fill])
		s.t += 64
		s.compress(s.buf[:])
		s.buflen = 0
		p = p[fill:]
	}
	for len(p) > 64 {
		s.t += 64
		s.compress(p[:64])
		p = p[64:]
	}
	if len(p) > 0 {
		// SMOKE-FIX: blake2s incremental update(b"ab") then update(b"c")
		// hashed only the last chunk because the copy overwrote buf[0];
		// append at buflen (covered by blake2_probe.py incremental).
		s.buflen += copy(s.buf[s.buflen:], p)
	}
	return total, nil
}

// Sum appends the finalized digest to b without changing the state.
func (s *b2sCore) Sum(b []byte) []byte {
	d := *s
	d.t += uint64(d.buflen)
	for i := d.buflen; i < 64; i++ {
		d.buf[i] = 0
	}
	d.lastBlock = true
	d.compress(d.buf[:])
	var out [32]byte
	for i := 0; i < 8; i++ {
		binary.LittleEndian.PutUint32(out[4*i:], d.h[i])
	}
	return append(b, out[:d.outlen]...)
}

// compress runs the BLAKE2s compression function on one 64-byte block.
func (s *b2sCore) compress(block []byte) {
	var m [16]uint32
	for i := 0; i < 16; i++ {
		m[i] = binary.LittleEndian.Uint32(block[4*i:])
	}
	var v [16]uint32
	copy(v[:8], s.h[:])
	copy(v[8:], b2sIV[:])
	v[12] ^= uint32(s.t)
	v[13] ^= uint32(s.t >> 32)
	if s.lastBlock {
		v[14] = ^v[14]
		// SMOKE-FIX: blake2s(keyed, tree) differed from CPython because the
		// last-node flag was applied to a non-final key block; set f1 only
		// with the final block flag (covered by blake2_probe.py tree).
		if s.lastNode {
			v[15] = ^v[15]
		}
	}
	for r := 0; r < 10; r++ {
		sig := &b2Sigma[r]
		b2sG(&v, 0, 4, 8, 12, m[sig[0]], m[sig[1]])
		b2sG(&v, 1, 5, 9, 13, m[sig[2]], m[sig[3]])
		b2sG(&v, 2, 6, 10, 14, m[sig[4]], m[sig[5]])
		b2sG(&v, 3, 7, 11, 15, m[sig[6]], m[sig[7]])
		b2sG(&v, 0, 5, 10, 15, m[sig[8]], m[sig[9]])
		b2sG(&v, 1, 6, 11, 12, m[sig[10]], m[sig[11]])
		b2sG(&v, 2, 7, 8, 13, m[sig[12]], m[sig[13]])
		b2sG(&v, 3, 4, 9, 14, m[sig[14]], m[sig[15]])
	}
	for i := 0; i < 8; i++ {
		s.h[i] ^= v[i] ^ v[i+8]
	}
}

// b2sG is the BLAKE2s mixing function.
func b2sG(v *[16]uint32, a, b, c, d int, x, y uint32) {
	v[a] = v[a] + v[b] + x
	v[d] = bits.RotateLeft32(v[d]^v[a], -16)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -12)
	v[a] = v[a] + v[b] + y
	v[d] = bits.RotateLeft32(v[d]^v[a], -8)
	v[c] = v[c] + v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -7)
}
