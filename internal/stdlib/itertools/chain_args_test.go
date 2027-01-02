// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Regression test for chain() retaining the VM argument slice.

package itertools

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestChainNewCopiesArguments checks that chain() copies the argument tuple
// before building its outer iterator. The VM passes an argument tuple that
// aliases the value stack; mutating that slice after the call (as the next
// call does) must not change the iterables chain yields.
//
// SMOKE-FIX: this is the dataclasses._create_slots regression where an
// enclosing itertools.filterfalse call overwrote chain's arguments.
func TestChainNewCopiesArguments(t *testing.T) {
	args := pytypes.Tuple{pytypes.String("ab"), pytypes.Tuple{}}
	ch, err := chainNew(chainType, args, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("chainNew failed: %v", err)
	}
	// Simulate the VM reusing the argument stack slice for the next call.
	args[0] = pytypes.Int(1)
	args[1] = pytypes.Int(2)
	items, err := listFromIterable(ch)
	if err != nil {
		t.Fatalf("listFromIterable(chain) failed: %v", err)
	}
	if len(items) != 2 || items[0] != pytypes.Object(pytypes.String("a")) || items[1] != pytypes.Object(pytypes.String("b")) {
		t.Errorf("chain items after args mutation = %v, want [a b]", items)
	}
}
