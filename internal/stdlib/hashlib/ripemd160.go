// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// RIPEMD-160 hash implementation for _hashlib's "ripemd160" digest name.
//
// Ported from golang.org/x/crypto/ripemd160 (Copyright 2010 The Go Authors,
// BSD-style licence) into this package so _hashlib needs no go.mod
// dependency. The block step lives in ripemd160_block.go.

package hashlib

import (
	"encoding/binary"
	"errors"
	"hash"
	"math/bits"
)

// ripemd160Size is the RIPEMD-160 digest length in bytes.
const ripemd160Size = 20

// ripemd160BlockSize is the RIPEMD-160 block length in bytes.
const ripemd160BlockSize = 64

// ripemd160IV is the RIPEMD-160 initial state.
var ripemd160IV = [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}

// errBadState is returned by UnmarshalBinary for a malformed saved state.
var errBadState = errors.New("hash: invalid marshaled state")

// ripemd160Digest is the streaming RIPEMD-160 state.
type ripemd160Digest struct {
	s  [5]uint32
	x  [ripemd160BlockSize]byte
	nx int
	tc uint64
}

// newRIPEMD160 returns a fresh RIPEMD-160 hash.
func newRIPEMD160() hash.Hash {
	d := &ripemd160Digest{}
	d.Reset()
	return d
}

// Reset restores the RIPEMD-160 initial state.
func (d *ripemd160Digest) Reset() {
	d.s = ripemd160IV
	d.nx = 0
	d.tc = 0
}

// Size returns the digest length in bytes.
func (d *ripemd160Digest) Size() int { return ripemd160Size }

// BlockSize returns the block length in bytes.
func (d *ripemd160Digest) BlockSize() int { return ripemd160BlockSize }

// Write absorbs p into the RIPEMD-160 state.
func (d *ripemd160Digest) Write(p []byte) (int, error) {
	nn := len(p)
	d.tc += uint64(nn)
	if d.nx > 0 {
		n := len(p)
		if n > ripemd160BlockSize-d.nx {
			n = ripemd160BlockSize - d.nx
		}
		copy(d.x[d.nx:], p[:n])
		d.nx += n
		if d.nx == ripemd160BlockSize {
			ripemd160Block(d, d.x[:])
			d.nx = 0
		}
		p = p[n:]
	}
	n := ripemd160Block(d, p)
	p = p[n:]
	if len(p) > 0 {
		d.nx = copy(d.x[:], p)
	}
	return nn, nil
}

// Sum appends the RIPEMD-160 digest to in without altering the state.
func (d0 *ripemd160Digest) Sum(in []byte) []byte {
	d := *d0
	tc := d.tc
	var tmp [64]byte
	tmp[0] = 0x80
	if tc%64 < 56 {
		_, _ = d.Write(tmp[0 : 56-tc%64])
	} else {
		_, _ = d.Write(tmp[0 : 64+56-tc%64])
	}
	tc <<= 3
	var lenBytes [8]byte
	for i := uint(0); i < 8; i++ {
		lenBytes[i] = byte(tc >> (8 * i))
	}
	_, _ = d.Write(lenBytes[:])
	var out [ripemd160Size]byte
	for i, s := range d.s {
		binary.LittleEndian.PutUint32(out[i*4:], s)
	}
	return append(in, out[:]...)
}

// MarshalBinary serializes the RIPEMD-160 state so Clone can copy it.
func (d *ripemd160Digest) MarshalBinary() ([]byte, error) {
	data := make([]byte, 5*4+ripemd160BlockSize+4+8)
	for i, s := range d.s {
		binary.LittleEndian.PutUint32(data[i*4:], s)
	}
	copy(data[20:], d.x[:])
	binary.LittleEndian.PutUint32(data[84:], uint32(d.nx))
	binary.LittleEndian.PutUint64(data[88:], d.tc)
	return data, nil
}

// UnmarshalBinary restores the RIPEMD-160 state from data.
func (d *ripemd160Digest) UnmarshalBinary(data []byte) error {
	if len(data) != 5*4+ripemd160BlockSize+4+8 {
		return errBadState
	}
	for i := range d.s {
		d.s[i] = binary.LittleEndian.Uint32(data[i*4:])
	}
	copy(d.x[:], data[20:84])
	d.nx = int(binary.LittleEndian.Uint32(data[84:]))
	d.tc = binary.LittleEndian.Uint64(data[88:])
	return nil
}

// rotateLeft32 is bits.RotateLeft32 with an int shift.
func rotateLeft32(x uint32, n int) uint32 {
	return bits.RotateLeft32(x, n)
}
