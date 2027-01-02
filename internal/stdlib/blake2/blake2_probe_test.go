// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 60 blake2 module and accelerator.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package blake2_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestBlake2Probe runs the phase 60 blake2 differential probe against the golden
// output.
func TestBlake2Probe(t *testing.T) {
	gpytest.RunScript(t, "tests/blake2_probe.py")
}
