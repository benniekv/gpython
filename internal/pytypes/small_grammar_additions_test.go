// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// TestSmallGrammarAdditionsScript compares internal/pytypes/tests/small_grammar_additions.py
// with internal/pytypes/tests/small_grammar_additions_golden.txt, generated from
// CPython 3.15.2 (/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15)
// and verified byte-identical under CPython 3.15.3
// (/home/linuxbrew/.linuxbrew/bin/python3.15) and bin/gpython. The script
// exercises parenthesised context managers, bracketless except and except*
// (PEP 758) and unpacking in comprehensions (PEP 798), including the measured
// syntax and runtime error texts.

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// TestSmallGrammarAdditionsScript runs the differential phase 37 script
// against the CPython-generated golden output.
func TestSmallGrammarAdditionsScript(t *testing.T) {
	gpytest.RunScript(t, "tests/small_grammar_additions.py")
}
