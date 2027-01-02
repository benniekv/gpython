// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 61 math and _math_integer modules.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package math_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestMathProbe runs the phase 61 math differential probe against the golden
// output.
func TestMathProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/math_probe.py")
}
