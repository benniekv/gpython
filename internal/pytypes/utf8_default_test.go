// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TestUTF8DefaultScript compares internal/pytypes/tests/utf8_default.py with
// internal/pytypes/tests/utf8_default_golden.txt, generated from CPython 3.15.2
// (/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15) under
// LC_ALL=C and verified byte-identical under CPython 3.15.3
// (/home/linuxbrew/.linuxbrew/bin/python3.15) and bin/gpython. The script
// exercises PEP 686 UTF-8 default encoding: the encodings, sys.flags.utf8_mode,
// stream attributes, open() transcoding and error handlers, binary-mode
// rejections and the measured error texts.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestUTF8DefaultScript runs the differential PEP 686 script against the
// CPython-generated golden output.
func TestUTF8DefaultScript(t *testing.T) {
	gpytest.RunScript(t, "tests/utf8_default.py")
}
