// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The phase 62 differential probes for the time, calendar and _strptime
// modules. The golden outputs were generated from CPython 3.15.3 and are
// byte-identical under CPython 3.15.3 and bin/gpython.

package time_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestTimeProbe runs the phase 62 time module differential probe.
func TestTimeProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/time_probe.py")
}

// TestCalendarProbe runs the phase 62 calendar module differential probe.
func TestCalendarProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/calendar_probe.py")
}

// TestStrptimeProbe runs the phase 62 _strptime differential probe.
func TestStrptimeProbe(t *testing.T) {
	gpytest.RunScript(t, "tests/strptime_probe.py")
}
