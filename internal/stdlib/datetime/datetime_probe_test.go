// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The phase 62 differential probe for the datetime and _datetime modules.
// The golden output was generated from CPython 3.15.3 and is byte-identical
// under CPython 3.15.3 and bin/gpython.

package datetime_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestDatetimeProbe runs the phase 62 datetime and _datetime probe.
func TestDatetimeProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/datetime_probe.py")
}
