// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 55 accelerator.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package collections_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestCollectionsProbe runs the phase 55 differential probe against the golden.
func TestCollectionsProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/collections_probe.py")
}
