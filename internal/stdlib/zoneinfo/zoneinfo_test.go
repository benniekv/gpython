// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 _zoneinfo accelerator package.

package zoneinfo

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestZoneinfoModule covers the module registration and metadata.
func TestZoneinfoModule(t *testing.T) {
	if pytypes.GetModuleImpl("_zoneinfo") != zoneinfoModule {
		t.Error("_zoneinfo module not registered")
	}
	if zoneinfoModule.Info.Name != "_zoneinfo" || zoneinfoModule.Info.Doc == "" {
		t.Errorf("_zoneinfo module info = %+v", zoneinfoModule.Info)
	}
	if zoneinfoModule.CodeSrc == "" {
		t.Error("_zoneinfo module has no source body")
	}
}
