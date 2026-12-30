// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the abc.ABCMeta.register virtual-subclass relation added in
// phase 52 for the _io ABCs.

package pytypes

import "testing"

// TestVirtualSubclassRelation checks direct, transitive and duplicate
// virtual subclass registrations.
func TestVirtualSubclassRelation(t *testing.T) {
	root := NewType("testVirtualRoot", "test root")
	mid := root.NewType("testVirtualMid", "test mid", nil, nil)
	leaf := NewType("testVirtualLeaf", "test leaf")
	sub := leaf.NewType("testVirtualSub", "test sub", nil, nil)
	for _, tp := range []*Type{root, mid, leaf, sub} {
		if err := tp.Ready(); err != nil {
			t.Fatalf("Ready(%s) failed: %v", tp.Name, err)
		}
	}
	if leaf.IsSubtype(mid) {
		t.Fatal("leaf is a subtype of mid before registration")
	}
	RegisterVirtualSubclass(mid, leaf)
	// Registering twice is idempotent.
	RegisterVirtualSubclass(mid, leaf)
	if !leaf.IsSubtype(mid) {
		t.Error("leaf is not a subtype of mid after registration")
	}
	if !leaf.IsSubtype(root) {
		t.Error("virtual subclass relation is not transitive to mid's base")
	}
	if !sub.IsSubtype(mid) {
		t.Error("a real subclass of a virtual subclass is not a virtual subclass")
	}
	// nil arguments are ignored.
	RegisterVirtualSubclass(nil, leaf)
	RegisterVirtualSubclass(mid, nil)
	if !leaf.IsSubtype(mid) {
		t.Error("registration lost after nil calls")
	}
	// The swift path still reports real relations.
	if !mid.IsSubtype(root) || !sub.IsSubtype(leaf) {
		t.Error("real subclass relation broken")
	}
	if mid.IsSubtype(leaf) {
		t.Error("mid reports leaf as a base")
	}
}
