// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TestIntrospectionPEP667Script compares internal/pytypes/tests/introspection_pep667.py
// with internal/pytypes/tests/introspection_pep667_golden.txt, generated from
// CPython 3.15.2 (/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15)
// and verified byte-identical under CPython 3.15.3
// (/home/linuxbrew/.linuxbrew/bin/python3.15) and bin/gpython. The script
// covers PEP 667 locals() snapshots and FrameLocalsProxy operations through
// traceback.tb_frame.f_locals, plus the __static_attributes__ and
// __firstlineno__ class attributes.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestIntrospectionPEP667Script runs the differential frame and class
// introspection script against the CPython-generated golden output.
func TestIntrospectionPEP667Script(t *testing.T) {
	gpytest.RunScript(t, "tests/introspection_pep667.py")
}
