// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// SM3 hash implementation for _hashlib's OpenSSL "sm3" digest name.
//
// SM3 is the Chinese national cryptographic hash standard GB/T 32905-2016,
// whose compression function is specified in terms of 64 rounds over a
// 512-bit block.

package hashlib

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

// sm3BlockSize is the SM3 block size in bytes.
const sm3BlockSize = 64

// sm3Size is the SM3 digest size in bytes.
const sm3Size = 32

// sm3IV is the SM3 initial state vector.
var sm3IV = [8]uint32{
	0x7380166f, 0x4914b2b9, 0x172442d7, 0xda8a0600,
	0xa96f30bc, 0x163138aa, 0xe38dee4d, 0xb0fb0e4e,
}

// sm3Digest is the streaming SM3 hash state.
type sm3Digest struct {
	s   [8]uint32
	x   [sm3BlockSize]byte
	nx  int
	len uint64
}

// newSM3 returns a fresh SM3 hash.
func newSM3() hash.Hash {
	d := &sm3Digest{}
	d.Reset()
	return d
}

// Reset restores the SM3 initial state.
func (d *sm3Digest) Reset() {
	d.s = sm3IV
	d.nx = 0
	d.len = 0
}

// Size returns the digest length in bytes.
func (d *sm3Digest) Size() int { return sm3Size }

// BlockSize returns the block length in bytes.
func (d *sm3Digest) BlockSize() int { return sm3BlockSize }

// Write absorbs p into the SM3 state.
func (d *sm3Digest) Write(p []byte) (int, error) {
	nn := len(p)
	d.len += uint64(nn)
	if d.nx > 0 {
		n := copy(d.x[d.nx:], p)
		d.nx += n
		if d.nx == sm3BlockSize {
			sm3Block(&d.s, d.x[:])
			d.nx = 0
		}
		p = p[n:]
	}
	for len(p) >= sm3BlockSize {
		sm3Block(&d.s, p[:sm3BlockSize])
		p = p[sm3BlockSize:]
	}
	if len(p) > 0 {
		d.nx = copy(d.x[:], p)
	}
	return nn, nil
}

// Sum appends the SM3 digest to in without altering the state.
func (d0 *sm3Digest) Sum(in []byte) []byte {
	d := *d0
	origLen := d.len
	one := [1]byte{0x80}
	_, _ = d.Write(one[:])
	for d.len%sm3BlockSize != 56 {
		_, _ = d.Write([]byte{0})
	}
	var lenBytes [8]byte
	binary.BigEndian.PutUint64(lenBytes[:], origLen*8)
	_, _ = d.Write(lenBytes[:])
	var out [sm3Size]byte
	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint32(out[4*i:], d.s[i])
	}
	return append(in, out[:]...)
}

// MarshalBinary serializes the SM3 state so Clone can copy it.
func (d *sm3Digest) MarshalBinary() ([]byte, error) {
	data := make([]byte, 8*4+sm3BlockSize+4+8)
	for i, v := range d.s {
		binary.BigEndian.PutUint32(data[4*i:], v)
	}
	copy(data[32:], d.x[:])
	binary.BigEndian.PutUint32(data[96:], uint32(d.nx))
	binary.BigEndian.PutUint64(data[100:], d.len)
	return data, nil
}

// UnmarshalBinary restores the SM3 state from data.
func (d *sm3Digest) UnmarshalBinary(data []byte) error {
	if len(data) != 8*4+sm3BlockSize+4+8 {
		return errBadState
	}
	for i := range d.s {
		d.s[i] = binary.BigEndian.Uint32(data[4*i:])
	}
	copy(d.x[:], data[32:96])
	d.nx = int(binary.BigEndian.Uint32(data[96:]))
	d.len = binary.BigEndian.Uint64(data[100:])
	return nil
}

// sm3Block is the SM3 compression function over one 64-byte block.
func sm3Block(v *[8]uint32, block []byte) {
	var w [68]uint32
	var w1 [64]uint32
	for i := 0; i < 16; i++ {
		w[i] = binary.BigEndian.Uint32(block[4*i:])
	}
	for j := 16; j < 68; j++ {
		w[j] = sm3P1(w[j-16]^w[j-9]^bits.RotateLeft32(w[j-3], 15)) ^
			bits.RotateLeft32(w[j-13], 7) ^ w[j-6]
	}
	for j := 0; j < 64; j++ {
		w1[j] = w[j] ^ w[j+4]
	}
	a, b, c, d, e, f, g, h := v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7]
	for j := 0; j < 64; j++ {
		var ff, gg, tj uint32
		if j < 16 {
			ff = a ^ b ^ c
			gg = e ^ f ^ g
			tj = 0x79cc4519
		} else {
			ff = (a & b) | (a & c) | (b & c)
			gg = (e & f) | (^e & g)
			tj = 0x7a879d8a
		}
		ss1 := bits.RotateLeft32(bits.RotateLeft32(a, 12)+e+bits.RotateLeft32(tj, j%32), 7)
		ss2 := ss1 ^ bits.RotateLeft32(a, 12)
		tt1 := ff + d + ss2 + w1[j]
		tt2 := gg + h + ss1 + w[j]
		d = c
		c = bits.RotateLeft32(b, 9)
		b = a
		a = tt1
		h = g
		g = bits.RotateLeft32(f, 19)
		f = e
		e = sm3P0(tt2)
	}
	v[0] ^= a
	v[1] ^= b
	v[2] ^= c
	v[3] ^= d
	v[4] ^= e
	v[5] ^= f
	v[6] ^= g
	v[7] ^= h
}

// sm3P0 is the SM3 permutation P0.
func sm3P0(x uint32) uint32 {
	return x ^ bits.RotateLeft32(x, 9) ^ bits.RotateLeft32(x, 17)
}

// sm3P1 is the SM3 permutation P1.
func sm3P1(x uint32) uint32 {
	return x ^ bits.RotateLeft32(x, 15) ^ bits.RotateLeft32(x, 23)
}
