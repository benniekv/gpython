// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Test bytes hashing added for re.Pattern.__hash__.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestHashBytes checks that bytes is hashable, deterministic, and equal for
// equal contents.
func TestHashBytes(t *testing.T) {
	h1, err := pytypes.Hash(pytypes.Bytes("abc"))
	if err != nil {
		t.Fatalf("Hash(bytes) failed: %v", err)
	}
	h2, err := pytypes.Hash(pytypes.Bytes("abc"))
	if err != nil || h1 != h2 {
		t.Errorf("Hash(bytes) = %v, %v; second %v", h1, err, h2)
	}
	h3, err := pytypes.Hash(pytypes.Bytes("abd"))
	if err != nil || h3 == h1 {
		t.Errorf("different bytes hashed equal: %v vs %v", h1, h3)
	}
	// bytes and str hash by the same FNV-1a content rule in gpython.
	hs, err := pytypes.Hash(pytypes.String("abc"))
	if err != nil || hs != h1 {
		t.Errorf("Hash(str abc) = %v, want %v (err %v)", hs, h1, err)
	}
}
