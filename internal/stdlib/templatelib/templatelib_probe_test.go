// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 59 carried string.templatelib module.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package templatelib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestTemplateLibProbe runs the phase 59 string.templatelib differential
// probe against the golden output.
func TestTemplateLibProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/templatelib_probe.py")
}
