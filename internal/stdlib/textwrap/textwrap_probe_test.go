// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 textwrap module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package textwrap_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestTextwrapProbe runs the phase 59 textwrap differential probe against the
// golden output.
func TestTextwrapProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/textwrap_probe.py")
}
