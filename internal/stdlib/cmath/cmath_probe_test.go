// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 61 cmath module. The golden output was
// generated from CPython 3.15.3 and is byte-identical under CPython 3.15.3 and
// bin/gpython.

package cmath_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestCMathProbe runs the phase 61 cmath differential probe against the
// golden output.
func TestCMathProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/cmath_probe.py")
}
