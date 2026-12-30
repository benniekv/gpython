// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package varaccessbenchmark

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// TestCarriedFileUnchanged checks the carried CPython benchmark is
// byte-identical to the v3.15.2 source.
func TestCarriedFileUnchanged(t *testing.T) {
	data, err := os.ReadFile("var_access_benchmark.py")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	sum := sha256.Sum256(data)
	const want = "ff0fd735a9a548cebce4380d9e1e7660f5f86a3d2ca3c240e4314a1231a27ea9"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("var_access_benchmark.py sha256 = %s, want %s", got, want)
	}
}
