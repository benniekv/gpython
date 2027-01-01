// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 58 json and _json modules.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package json_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestJSONProbe runs the phase 58 json differential probe against the golden
// output.
func TestJSONProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/json_probe.py")
}
