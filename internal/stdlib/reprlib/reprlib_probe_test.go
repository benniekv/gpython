// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 reprlib module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package reprlib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestReprlibProbe runs the phase 59 reprlib differential probe against the
// golden output.
func TestReprlibProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/reprlib_probe.py")
}
