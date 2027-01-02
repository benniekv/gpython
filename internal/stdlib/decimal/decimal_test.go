// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _decimal module registration.

package decimal

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestDecimalModuleRegistration checks that _decimal is registered with the
// C accelerator's name and module docstring.
func TestDecimalModuleRegistration(t *testing.T) {
	impl := pytypes.GetModuleImpl("_decimal")
	if impl == nil {
		t.Fatal("_decimal is not registered")
	}
	if impl.Info.Name != "_decimal" {
		t.Errorf("module name = %q", impl.Info.Name)
	}
	if impl.Info.Doc != "C decimal arithmetic module" {
		t.Errorf("module doc = %q", impl.Info.Doc)
	}
	if pytypes.GetModuleImpl("decimal") != nil {
		t.Error("decimal must stay a carried Lib module, not a Go module")
	}
}
