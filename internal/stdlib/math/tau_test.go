// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit test for the phase 60 math.tau prerequisite.

package math

import (
	"math"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestTauGlobal checks that math.tau is registered with CPython's value.
func TestTauGlobal(t *testing.T) {
	impl := pytypes.GetModuleImpl("math")
	if impl == nil {
		t.Fatal("math not registered")
	}
	tau, ok := impl.Globals.Get("tau")
	if !ok {
		t.Fatal("math.tau missing")
	}
	if tau != pytypes.Object(pytypes.Float(2*math.Pi)) {
		t.Errorf("math.tau = %v", tau)
	}
	if pi, ok := impl.Globals.Get("pi"); !ok || pi != pytypes.Object(pytypes.Float(math.Pi)) {
		t.Errorf("math.pi = %v", pi)
	}
}
