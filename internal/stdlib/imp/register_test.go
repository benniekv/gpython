// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Test that internal/stdlib/imp registers the _imp module.
package imp_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestImpModuleRegistered checks that _imp is in the inittab and its
// ModuleImpl is registered with the expected inittab module surface.
func TestImpModuleRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("_imp")
	if impl == nil {
		t.Fatal("pytypes.GetModuleImpl(\"_imp\") = nil, want the registered _imp module")
	}
	if impl.Info.Name != "_imp" {
		t.Errorf("_imp Info.Name = %q, want _imp", impl.Info.Name)
	}
	if _, ok := impl.Globals.Get("check_hash_based_pycs"); !ok {
		t.Error("_imp has no check_hash_based_pycs global")
	}
	if _, ok := impl.Globals.Get("pyc_magic_number_token"); !ok {
		t.Error("_imp has no pyc_magic_number_token global")
	}
	found := false
	for _, entry := range pytypes.Inittab() {
		if entry.Name == "_imp" {
			found = true
			if entry.Init == nil {
				t.Error("_imp inittab entry has nil Init")
			}
			break
		}
	}
	if !found {
		t.Error("pytypes.Inittab() does not contain _imp")
	}
}
