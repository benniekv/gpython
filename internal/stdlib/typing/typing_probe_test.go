// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 57 typing and _typing modules.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package typing_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestTypingProbe runs the phase 57 typing differential probe against the
// golden output.
func TestTypingProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/typing_probe.py")
}
