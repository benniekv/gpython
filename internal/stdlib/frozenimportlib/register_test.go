// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Test that internal/stdlib/frozenimportlib registers its shim modules.
package frozenimportlib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestFrozenImportlibModulesRegistered checks that _frozen_importlib and
// _frozen_importlib_external are registered, appear in the inittab, and
// expose the globals the carried 3.15 importlib reads. The full abc and types
// modules are registered by internal/stdlib/abc and internal/stdlib/types
// since phase 56; typing became the carried Lib/typing.py on the Go _typing
// accelerator in phase 57.
func TestFrozenImportlibModulesRegistered(t *testing.T) {
	names := []string{"_frozen_importlib", "_frozen_importlib_external"}
	inittab := make(map[string]bool)
	for _, entry := range pytypes.Inittab() {
		inittab[entry.Name] = true
		if entry.Init == nil {
			t.Errorf("inittab entry %q has nil Init", entry.Name)
		}
	}
	for _, name := range names {
		impl := pytypes.GetModuleImpl(name)
		if impl == nil {
			t.Errorf("pytypes.GetModuleImpl(%q) = nil, want the registered shim", name)
			continue
		}
		if impl.Info.Name != name {
			t.Errorf("%s Info.Name = %q", name, impl.Info.Name)
		}
		if !inittab[name] {
			t.Errorf("pytypes.Inittab() does not contain %q", name)
		}
	}

	// The shim globals the modern importlib source reads must be present
	// under the plain Python names, not package-qualified ones.
	checks := []struct {
		module string
		global string
	}{
		{"_frozen_importlib", "ModuleSpec"},
		{"_frozen_importlib", "BuiltinImporter"},
		{"_frozen_importlib", "FrozenImporter"},
		{"_frozen_importlib_external", "FileFinder"},
		{"_frozen_importlib_external", "SourceFileLoader"},
		{"_frozen_importlib_external", "SourcelessFileLoader"},
	}
	for _, c := range checks {
		impl := pytypes.GetModuleImpl(c.module)
		if impl == nil {
			continue
		}
		if _, ok := impl.Globals.Get(c.global); !ok {
			t.Errorf("%s module has no %s global", c.module, c.global)
		}
	}
}
