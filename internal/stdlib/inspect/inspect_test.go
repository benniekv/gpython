// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the minimal inspect shim.

package inspect

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestInspectModuleRegistered checks the module is registered with its
// contextlib helpers present in the source.
func TestInspectModuleRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("inspect")
	if impl == nil {
		t.Fatal("inspect module is not registered")
	}
	if impl.Info.Name != "inspect" {
		t.Errorf("Info.Name = %q, want inspect", impl.Info.Name)
	}
	for _, name := range []string{"getattr_static", "_descriptor_get", "iscoroutinefunction", "isgeneratorfunction", "isasyncgenfunction", "markcoroutinefunction"} {
		if !contains(impl.CodeSrc, "def "+name+"(") {
			t.Errorf("inspect source lacks def %s", name)
		}
	}
}

// contains reports whether s contains sub.
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
