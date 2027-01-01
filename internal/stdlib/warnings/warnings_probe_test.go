// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 56 warnings module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package warnings_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestWarningsProbe runs the phase 56 warnings/_warnings differential probe against the golden.
func TestWarningsProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/warnings_probe.py")
}
