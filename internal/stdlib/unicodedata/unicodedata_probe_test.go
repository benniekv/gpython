// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 unicodedata module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package unicodedata_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestUnicodeDataProbe runs the phase 59 unicodedata differential probe
// against the golden output.
func TestUnicodeDataProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/unicodedata_probe.py")
}
