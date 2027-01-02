// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 60 hashlib module and accelerator.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package hashlib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestHashlibProbe runs the phase 60 hashlib differential probe against the golden
// output.
func TestHashlibProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/hashlib_probe.py")
}
