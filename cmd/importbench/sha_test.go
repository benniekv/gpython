// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package importbench

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// TestCarriedFilesUnchanged checks the carried CPython benchmark and README
// are byte-identical to the v3.15.2 sources.
func TestCarriedFilesUnchanged(t *testing.T) {
	cases := []struct {
		file string
		sha  string
	}{
		{"importbench.py", "0f8472aa2692380c82ab4202995f7956445fb656f08999b9c87df50f78abd531"},
		{"README", "06b810ec97d10f68f5cedc6b9a970dee9a3bdef4e14d48018acc1e3dec93bcf8"},
	}
	for _, c := range cases {
		data, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("ReadFile(%s) failed: %v", c.file, err)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != c.sha {
			t.Errorf("%s sha256 = %s, want %s", c.file, got, c.sha)
		}
	}
}
