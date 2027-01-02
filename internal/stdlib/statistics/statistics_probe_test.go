// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The differential probe for the phase 61 _statistics accelerator and the
// carried Lib/statistics.py. The golden output was generated from CPython
// 3.15.3 and is byte-identical under CPython 3.15.3 and bin/gpython.

package statistics_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestStatisticsProbe runs the phase 61 statistics differential probe against
// the golden output.
func TestStatisticsProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/statistics_probe.py")
}
