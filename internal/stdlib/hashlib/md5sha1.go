// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// MD5-SHA1 combined hash used by _hashlib's "md5-sha1" digest name.

package hashlib

import (
	"crypto/md5"
	"crypto/sha1"
	"hash"
)

// md5SHA1Core hashes every block with both MD5 and SHA-1 and concatenates
// their digests, matching OpenSSL's MD5-SHA1 digest.
type md5SHA1Core struct {
	md5  hash.Hash
	sha1 hash.Hash
}

// newMD5SHA1Core returns a fresh MD5-SHA1 state.
func newMD5SHA1Core() HashCore {
	return &md5SHA1Core{md5: md5.New(), sha1: sha1.New()}
}

// Write absorbs p into both underlying hashes.
func (c *md5SHA1Core) Write(p []byte) (int, error) {
	if _, err := c.md5.Write(p); err != nil {
		return 0, err
	}
	return c.sha1.Write(p)
}

// Sum returns the 16-byte MD5 digest followed by the 20-byte SHA-1 digest.
func (c *md5SHA1Core) Sum(b []byte) []byte {
	b = c.md5.Sum(b)
	return c.sha1.Sum(b)
}

// Reset restores both hashes.
func (c *md5SHA1Core) Reset() {
	c.md5.Reset()
	c.sha1.Reset()
}

// Clone returns an independent copy of both hashes.
func (c *md5SHA1Core) Clone() HashCore {
	return &md5SHA1Core{md5: (&stdCore{h: c.md5, fresh: md5.New}).Clone().(*stdCore).h,
		sha1: (&stdCore{h: c.sha1, fresh: sha1.New}).Clone().(*stdCore).h}
}
