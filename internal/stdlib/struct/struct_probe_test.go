// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 58 struct and _struct modules.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package pystruct_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestStructProbe runs the phase 58 struct differential probe against the
// golden output.
func TestStructProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/struct_probe.py")
}
