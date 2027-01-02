// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 carried string module and the
// _string accelerator.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package string_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestStringProbe runs the phase 59 string and _string differential probe
// against the golden output.
func TestStringProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/string_probe.py")
}
