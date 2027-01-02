// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 60 uuid module and accelerator.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package uuid_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestUUIDProbe runs the phase 60 uuid differential probe against the golden
// output.
func TestUUIDProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/uuid_probe.py")
}
