// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the _io accelerator and the io module. The
// golden output was generated from CPython 3.15.2 and is byte-identical under
// CPython 3.15.3 and bin/gpython.
package stdio_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestIOStackScript runs the differential _io/io probe against the golden.
func TestIOStackScript(t *testing.T) {
	gpytest.RunScript(t, "tests/io_stack.py")
}
