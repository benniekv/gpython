// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TestFrozenDictScript compares internal/pytypes/tests/frozendict.py with
// internal/pytypes/tests/frozendict_golden.txt, generated from CPython 3.15.2
// (/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15) and verified
// byte-identical under CPython 3.15.3
// (/home/linuxbrew/.linuxbrew/bin/python3.15) and bin/gpython. The script
// exercises PEP 814 frozendict construction, repr, mapping protocol, views,
// equality/hash booleans, union operators, immutability, dict integration and
// the measured error texts.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestFrozenDictScript runs the differential PEP 814 script against the
// CPython-generated golden output.
func TestFrozenDictScript(t *testing.T) {
	gpytest.RunScript(t, "tests/frozendict.py")
}
