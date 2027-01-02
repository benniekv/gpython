// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The MT19937 Mersenne Twister core of _random, ported from CPython 3.15's
// Modules/_randommodule.c.

package random

import (
	crand "crypto/rand"
	"encoding/binary"
	"math/big"
	"math/bits"
	"os"
	"time"

	"github.com/go-python/gpython/internal/pytypes"
)

// mtN is the Mersenne Twister state size.
const mtN = 624

// mtM is the middle word used by the twist.
const mtM = 397

// mtMatrixA is the BLAKE2... MT19937 matrix constant.
const mtMatrixA = 0x9908b0df

// mtUpperMask and mtLowerMask split the 32-bit state word.
const (
	mtUpperMask = 0x80000000
	mtLowerMask = 0x7fffffff
)

// mtState is the Mersenne Twister generator state.
type mtState struct {
	index int
	state [mtN]uint32
}

// initGenrand initializes the state with a 32-bit seed.
func (s *mtState) initGenrand(seed uint32) {
	s.state[0] = seed
	for i := 1; i < mtN; i++ {
		s.state[i] = 1812433253*(s.state[i-1]^(s.state[i-1]>>30)) + uint32(i)
	}
	s.index = mtN
}

// initByArray initializes the state from an array of 32-bit keys.
func (s *mtState) initByArray(key []uint32) {
	s.initGenrand(19650218)
	i, j := 1, 0
	k := mtN
	if len(key) > k {
		k = len(key)
	}
	for ; k > 0; k-- {
		s.state[i] = (s.state[i] ^ ((s.state[i-1] ^ (s.state[i-1] >> 30)) * 1664525)) +
			key[j] + uint32(j)
		i++
		j++
		if i >= mtN {
			s.state[0] = s.state[mtN-1]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = mtN - 1; k > 0; k-- {
		s.state[i] = (s.state[i] ^ ((s.state[i-1] ^ (s.state[i-1] >> 30)) * 1566083941)) -
			uint32(i)
		i++
		if i >= mtN {
			s.state[0] = s.state[mtN-1]
			i = 1
		}
	}
	s.state[0] = 0x80000000
}

// uint32 returns the next 32-bit random word, twisting when the state is
// exhausted.
func (s *mtState) uint32() uint32 {
	var mag01 [2]uint32
	mag01[1] = mtMatrixA
	if s.index >= mtN {
		kk := 0
		for ; kk < mtN-mtM; kk++ {
			y := (s.state[kk] & mtUpperMask) | (s.state[kk+1] & mtLowerMask)
			s.state[kk] = s.state[kk+mtM] ^ (y >> 1) ^ mag01[y&1]
		}
		for ; kk < mtN-1; kk++ {
			y := (s.state[kk] & mtUpperMask) | (s.state[kk+1] & mtLowerMask)
			s.state[kk] = s.state[kk+(mtM-mtN)] ^ (y >> 1) ^ mag01[y&1]
		}
		y := (s.state[mtN-1] & mtUpperMask) | (s.state[0] & mtLowerMask)
		s.state[mtN-1] = s.state[mtM-1] ^ (y >> 1) ^ mag01[y&1]
		s.index = 0
	}
	y := s.state[s.index]
	s.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// randomFloat returns a 53-bit precision float in [0, 1).
func (s *mtState) randomFloat() float64 {
	a := s.uint32() >> 5
	b := s.uint32() >> 6
	return (float64(a)*67108864.0 + float64(b)) * (1.0 / 9007199254740992.0)
}

// seedBig seeds the state from the absolute value of v, split into 32-bit
// little-endian chunks exactly like CPython's random_seed.
func (s *mtState) seedBig(v *big.Int) {
	abs := new(big.Int).Abs(v)
	nbits := abs.BitLen()
	keyused := 1
	if nbits > 0 {
		keyused = (nbits-1)/32 + 1
	}
	key := make([]uint32, keyused)
	shifted := new(big.Int).Set(abs)
	var word big.Int
	mask := new(big.Int).SetUint64(0xffffffff)
	for i := 0; i < keyused; i++ {
		word.And(shifted, mask)
		key[i] = uint32(word.Uint64())
		shifted.Rsh(shifted, 32)
	}
	s.initByArray(key)
}

// seedUint64 seeds from an unsigned 64-bit integer as CPython's
// PyLong_FromSize_t path does.
func (s *mtState) seedUint64(v uint64) {
	nbits := bits.Len64(v)
	keyused := 1
	if nbits > 0 {
		keyused = (nbits-1)/32 + 1
	}
	key := make([]uint32, keyused)
	for i := 0; i < keyused; i++ {
		key[i] = uint32(v >> (32 * uint(i)))
	}
	s.initByArray(key)
}

// randRead is the OS entropy reader, overridable in tests to force the
// time-and-pid fallback path.
var randRead = crand.Read

// seedUrandom seeds the state from the operating system CSPRNG, falling back
// to time and pid when the system source fails.
func (s *mtState) seedUrandom() {
	key := make([]uint32, mtN)
	raw := make([]byte, mtN*4)
	if _, err := randRead(raw); err == nil {
		for i := range key {
			key[i] = binary.LittleEndian.Uint32(raw[4*i:])
		}
		s.initByArray(key)
		return
	}
	now := time.Now().UnixNano()
	mono := time.Since(processStart).Nanoseconds()
	s.initByArray([]uint32{
		uint32(now),
		uint32(uint64(now) >> 32),
		uint32(os.Getpid()),
		uint32(mono),
		uint32(uint64(mono) >> 32),
	})
}

// processStart records the process start time used by the entropy fallback.
var processStart = time.Now()

// seedArg implements _random.Random.seed(arg) for the supported argument
// types; other objects seed from their Python hash.
func (s *mtState) seedArg(arg pytypes.Object) error {
	if arg == nil || arg == pytypes.Object(pytypes.None) {
		s.seedUrandom()
		return nil
	}
	switch v := arg.(type) {
	case pytypes.Bool:
		if v {
			s.seedBig(big.NewInt(1))
		} else {
			s.seedBig(big.NewInt(0))
		}
		return nil
	case pytypes.Int:
		s.seedBig(big.NewInt(int64(v)))
		return nil
	case *pytypes.BigInt:
		s.seedBig((*big.Int)(v))
		return nil
	}
	h, err := pytypes.Hash(arg)
	if err != nil {
		return err
	}
	var hv int64
	switch v := h.(type) {
	case pytypes.Int:
		hv = int64(v)
	case *pytypes.BigInt:
		hv = (*big.Int)(v).Int64()
	}
	s.seedUint64(uint64(hv))
	return nil
}

// getrandbits returns a Python int with k random bits.
func (s *mtState) getrandbits(k uint64) pytypes.Object {
	if k == 0 {
		return pytypes.Int(0)
	}
	if k <= 32 {
		return pytypes.Int(int64(s.uint32() >> (32 - k)))
	}
	words := (k-1)/32 + 1
	wordarray := make([]uint32, words)
	for i := uint64(0); i < words; i++ {
		r := s.uint32()
		remaining := k - 32*i
		if remaining < 32 {
			r >>= (32 - remaining)
		}
		wordarray[i] = r
	}
	result := new(big.Int)
	for i := int(words) - 1; i >= 0; i-- {
		result.Lsh(result, 32)
		result.Or(result, new(big.Int).SetUint64(uint64(wordarray[i])))
	}
	if result.IsInt64() {
		return pytypes.Int(result.Int64())
	}
	return (*pytypes.BigInt)(result)
}
