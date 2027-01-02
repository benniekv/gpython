// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PBKDF2-HMAC computed over the registry algorithms for _hashlib.pbkdf2_hmac.

package hashlib

import (
	"encoding/binary"
)

// pbkdf2HMAC derives dklen bytes with PBKDF2-HMAC over alg.
func pbkdf2HMAC(alg *Alg, password, salt []byte, iterations, dklen int) ([]byte, error) {
	hashLen := alg.DigestSize
	if hashLen <= 0 {
		return nil, errUnsupportedAlg
	}
	blocks := (dklen + hashLen - 1) / hashLen
	out := make([]byte, 0, blocks*hashLen)
	var counter [4]byte
	for block := 1; block <= blocks; block++ {
		binary.BigEndian.PutUint32(counter[:], uint32(block))
		msg := make([]byte, 0, len(salt)+4)
		msg = append(msg, salt...)
		msg = append(msg, counter[:]...)
		u, err := HMACDigest(alg, password, msg)
		if err != nil {
			return nil, err
		}
		t := append([]byte(nil), u...)
		for j := 2; j <= iterations; j++ {
			u, err = HMACDigest(alg, password, u)
			if err != nil {
				return nil, err
			}
			for i := range t {
				t[i] ^= u[i]
			}
		}
		out = append(out, t...)
	}
	return out[:dklen], nil
}
