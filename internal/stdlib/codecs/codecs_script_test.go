// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the _codecs accelerator, codecs and encodings.
// The golden output was generated from CPython 3.15.2 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package codecs_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestCodecsProbe runs the phase 53 differential probe against the golden.
func TestCodecsProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/codecs_probe.py")
}
