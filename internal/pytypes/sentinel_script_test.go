// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TestSentinelScript compares internal/pytypes/tests/sentinel.py with
// internal/pytypes/tests/sentinel_golden.txt, generated from CPython 3.15.2
// (/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15) and verified
// byte-identical under CPython 3.15.3
// (/home/linuxbrew/.linuxbrew/bin/python3.15) and bin/gpython. The script
// exercises PEP 661 sentinel type metadata, construction, repr/str, identity,
// equality and hashing, attributes and mutability, subclass refusal, the
// dunder helpers, union creation and the measured error texts.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestSentinelScript runs the differential PEP 661 script against the
// CPython-generated golden output.
func TestSentinelScript(t *testing.T) {
	gpytest.RunScript(t, "tests/sentinel.py")
}
