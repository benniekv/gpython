// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 difflib module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package difflib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestDifflibProbe runs the phase 59 difflib differential probe against the
// golden output.
func TestDifflibProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/difflib_probe.py")
}
