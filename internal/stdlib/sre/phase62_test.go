// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit test for the phase 62 parseIndex int-subclass fix in the _sre engine.

package sre

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestParseIndexIntSubclass checks a heap subclass of int (the shape of
// Lib/re/__init__.py's _ZeroSentinel) is accepted by parseIndex.
func TestParseIndexIntSubclass(t *testing.T) {
	cls := pytypes.IntType.NewType("Phase62IntSub", "", nil, nil)
	if err := cls.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	inst := cls.Alloc()
	inst.IntVal = pytypes.Int(0)
	if v, err := parseIndex(inst, "count"); err != nil || v != 0 {
		t.Errorf("parseIndex(int subclass 0) = %d, %v", v, err)
	}
	inst.IntVal = pytypes.Int(7)
	if v, err := parseIndex(inst, "count"); err != nil || v != 7 {
		t.Errorf("parseIndex(int subclass 7) = %d, %v", v, err)
	}
}
