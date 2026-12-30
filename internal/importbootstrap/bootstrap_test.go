// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the importbootstrap facade and the hooks it installs in the core.
package importbootstrap_test

import (
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestFacadeAndHooksInstalled checks that importing internal/importbootstrap
// installs the core LazyResolve hook and that the documented facade entry
// points and types are present.
func TestFacadeAndHooksInstalled(t *testing.T) {
	if pytypes.LazyResolve == nil {
		t.Fatal("pytypes.LazyResolve is nil after importing internal/importbootstrap")
	}
	if !pytypes.LazyResolve.IsLazyProxy(&importbootstrap.LazyImport{}) {
		t.Error("IsLazyProxy(*LazyImport) = false, want true")
	}
	if pytypes.LazyResolve.IsLazyProxy(pytypes.None) {
		t.Error("IsLazyProxy(None) = true, want false")
	}

	// The exported types and type objects must exist with the moved names.
	spec := importbootstrap.NewModuleSpec("facade_probe", nil, nil, nil, nil)
	if spec.Type() != importbootstrap.ModuleSpecType {
		t.Error("NewModuleSpec type is not ModuleSpecType")
	}
	loader := importbootstrap.NewSourceFileLoader("facade_probe", "/tmp/facade_probe.py")
	if loader.Type() != importbootstrap.SourceFileLoaderType {
		t.Error("NewSourceFileLoader type is not SourceFileLoaderType")
	}
	sourceless := importbootstrap.NewSourcelessFileLoader("facade_probe", "/tmp/facade_probe.pyc")
	if sourceless.Type() != importbootstrap.SourcelessFileLoaderType {
		t.Error("NewSourcelessFileLoader type is not SourcelessFileLoaderType")
	}
	if importbootstrap.BuiltinImporter == nil || importbootstrap.FrozenImporter == nil {
		t.Error("BuiltinImporter or FrozenImporter is nil")
	}
	if importbootstrap.LazyImportType == nil || importbootstrap.FileFinderType == nil {
		t.Error("LazyImportType or FileFinderType is nil")
	}
}
