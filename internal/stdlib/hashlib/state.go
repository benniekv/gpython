// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hash state interfaces and the algorithm registry shared by the hash
// accelerators of phase 60.

package hashlib

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding"
	"hash"
	"strings"
)

// HashCore is the streaming state of a fixed-length hash object.
type HashCore interface {
	// Write absorbs more bytes into the hash state.
	Write(p []byte) (int, error)
	// Sum appends the current digest to b without altering the state.
	Sum(b []byte) []byte
	// Reset restores the state to its initial configuration.
	Reset()
	// Clone returns an independent copy of the state.
	Clone() HashCore
}

// XOFStream is the streaming state of an extendable-output hash.
type XOFStream interface {
	// Write absorbs more bytes into the state.
	Write(p []byte) (int, error)
	// Read squeezes output bytes from the state.
	Read(p []byte) (int, error)
	// Reset restores the initial state.
	Reset()
	// Clone returns an independent copy of the state.
	Clone() XOFStream
}

// stdCore wraps a Go hash.Hash that implements encoding.BinaryMarshaler and
// BinaryUnmarshaler, which is how Clone copies md5/sha1/sha2/sha3 state.
type stdCore struct {
	h     hash.Hash
	fresh func() hash.Hash
}

// Write absorbs p into the wrapped hash.
func (c *stdCore) Write(p []byte) (int, error) { return c.h.Write(p) }

// Sum appends the digest to b.
func (c *stdCore) Sum(b []byte) []byte { return c.h.Sum(b) }

// Reset restores the hash to its initial state.
func (c *stdCore) Reset() { c.h.Reset() }

// Clone copies the hash state through its binary marshal format.
func (c *stdCore) Clone() HashCore {
	data, err := c.h.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		panic(err)
	}
	dst := c.fresh()
	if err := dst.(encoding.BinaryUnmarshaler).UnmarshalBinary(data); err != nil {
		panic(err)
	}
	return &stdCore{h: dst, fresh: c.fresh}
}

// newStdCore wraps h in a clonable core whose copies come from fresh.
func newStdCore(h hash.Hash, fresh func() hash.Hash) HashCore {
	return &stdCore{h: h, fresh: fresh}
}

// shakeCore wraps a crypto/sha3 SHAKE state.
type shakeCore struct {
	s     *sha3.SHAKE
	fresh func() *sha3.SHAKE
}

// Write absorbs p into the SHAKE state.
func (c *shakeCore) Write(p []byte) (int, error) { return c.s.Write(p) }

// Read squeezes output bytes into p.
func (c *shakeCore) Read(p []byte) (int, error) { return c.s.Read(p) }

// Reset restores the SHAKE state.
func (c *shakeCore) Reset() { c.s.Reset() }

// Clone copies the SHAKE state through its binary marshal format.
func (c *shakeCore) Clone() XOFStream {
	data, err := c.s.MarshalBinary()
	if err != nil {
		panic(err)
	}
	dst := c.fresh()
	if err := dst.UnmarshalBinary(data); err != nil {
		panic(err)
	}
	return &shakeCore{s: dst, fresh: c.fresh}
}

// Alg describes one hash algorithm of the registry.
type Alg struct {
	// Name is the canonical Python algorithm name, such as "sha256".
	Name string
	// BlockSize is the Python block_size attribute in bytes.
	BlockSize int
	// DigestSize is the Python digest_size attribute in bytes (0 for XOFs).
	DigestSize int
	// New builds a fresh fixed-length state; nil for an XOF.
	New func() HashCore
	// NewXOF builds a fresh extendable-output state; nil for a fixed hash.
	NewXOF func() XOFStream
}

// algs holds the canonical algorithms and their OpenSSL-style aliases.
var algs = map[string]*Alg{
	"md5":        {Name: "md5", BlockSize: 64, DigestSize: 16, New: func() HashCore { return newStdCore(md5.New(), md5.New) }},
	"sha1":       {Name: "sha1", BlockSize: 64, DigestSize: 20, New: func() HashCore { return newStdCore(sha1.New(), sha1.New) }},
	"sha224":     {Name: "sha224", BlockSize: 64, DigestSize: 28, New: func() HashCore { return newStdCore(sha256.New224(), sha256.New224) }},
	"sha256":     {Name: "sha256", BlockSize: 64, DigestSize: 32, New: func() HashCore { return newStdCore(sha256.New(), sha256.New) }},
	"sha384":     {Name: "sha384", BlockSize: 128, DigestSize: 48, New: func() HashCore { return newStdCore(sha512.New384(), sha512.New384) }},
	"sha512":     {Name: "sha512", BlockSize: 128, DigestSize: 64, New: func() HashCore { return newStdCore(sha512.New(), sha512.New) }},
	"sha512_224": {Name: "sha512_224", BlockSize: 128, DigestSize: 28, New: func() HashCore { return newStdCore(sha512.New512_224(), sha512.New512_224) }},
	"sha512_256": {Name: "sha512_256", BlockSize: 128, DigestSize: 32, New: func() HashCore { return newStdCore(sha512.New512_256(), sha512.New512_256) }},
	"md5-sha1":   {Name: "md5-sha1", BlockSize: 64, DigestSize: 36, New: newMD5SHA1Core},
	"ripemd160":  {Name: "ripemd160", BlockSize: 64, DigestSize: 20, New: func() HashCore { return newStdCore(newRIPEMD160(), newRIPEMD160) }},
	"sm3":        {Name: "sm3", BlockSize: 64, DigestSize: 32, New: func() HashCore { return newStdCore(newSM3(), newSM3) }},
	"blake2b":    {Name: "blake2b", BlockSize: 128, DigestSize: 64, New: newDefaultBlake2b},
	"blake2s":    {Name: "blake2s", BlockSize: 64, DigestSize: 32, New: newDefaultBlake2s},
	"sha3_224":   {Name: "sha3_224", BlockSize: 144, DigestSize: 28, New: func() HashCore { return newStdCore(sha3.New224(), func() hash.Hash { return sha3.New224() }) }},
	"sha3_256":   {Name: "sha3_256", BlockSize: 136, DigestSize: 32, New: func() HashCore { return newStdCore(sha3.New256(), func() hash.Hash { return sha3.New256() }) }},
	"sha3_384":   {Name: "sha3_384", BlockSize: 104, DigestSize: 48, New: func() HashCore { return newStdCore(sha3.New384(), func() hash.Hash { return sha3.New384() }) }},
	"sha3_512":   {Name: "sha3_512", BlockSize: 72, DigestSize: 64, New: func() HashCore { return newStdCore(sha3.New512(), func() hash.Hash { return sha3.New512() }) }},
	"shake_128":  {Name: "shake_128", BlockSize: 168, DigestSize: 0, NewXOF: func() XOFStream { return &shakeCore{s: sha3.NewSHAKE128(), fresh: sha3.NewSHAKE128} }},
	"shake_256":  {Name: "shake_256", BlockSize: 136, DigestSize: 0, NewXOF: func() XOFStream { return &shakeCore{s: sha3.NewSHAKE256(), fresh: sha3.NewSHAKE256} }},
}

// algAliases maps the OpenSSL spellings CPython's _hashlib accepts to the
// canonical names in algs. OpenSSL rejects md5_sha1 while accepting md5-sha1,
// so no generic underscore/dash folding is done.
var algAliases = map[string]string{
	"sha3-224":   "sha3_224",
	"sha3-256":   "sha3_256",
	"sha3-384":   "sha3_384",
	"sha3-512":   "sha3_512",
	"sha512-224": "sha512_224",
	"sha512-256": "sha512_256",
	"shake128":   "shake_128",
	"shake-128":  "shake_128",
	"shake256":   "shake_256",
	"shake-256":  "shake_256",
	"blake2b512": "blake2b",
	"blake2s256": "blake2s",
}

// LookupAlg returns the algorithm for a Python/OpenSSL digest name,
// case-insensitively, or nil when the name is unknown.
func LookupAlg(name string) *Alg {
	lower := strings.ToLower(name)
	if alg, ok := algs[lower]; ok {
		return alg
	}
	if canonical, ok := algAliases[lower]; ok {
		return algs[canonical]
	}
	return nil
}

// algNames returns every canonical algorithm name sorted by name; the caller
// builds the openssl_md_meth_names frozenset from it.
func algNames() []string {
	names := make([]string, 0, len(algs))
	for name := range algs {
		names = append(names, name)
	}
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	return names
}
