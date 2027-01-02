// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 _datetime accelerator package.

package datetime

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestDatetimeCapsuleAndModule covers the placeholder capsule object and the
// module registration.
func TestDatetimeCapsuleAndModule(t *testing.T) {
	if datetimeCAPI.Type() != capsuleType || capsuleType.Name != "PyCapsule" {
		t.Error("capsule type wrong")
	}
	rep, err := datetimeCAPI.M__repr__()
	if err != nil {
		t.Fatalf("capsule repr error: %v", err)
	}
	if !strings.Contains(string(rep.(pytypes.String)), `capsule object "datetime.datetime_CAPI"`) {
		t.Errorf("capsule repr = %q", rep)
	}
	if pytypes.GetModuleImpl("_datetime") != datetimeModule {
		t.Error("_datetime module not registered")
	}
	if datetimeModule.Info.Name != "_datetime" || datetimeModule.Info.Doc == "" {
		t.Errorf("_datetime module info = %+v", datetimeModule.Info)
	}
	if v, ok := datetimeModule.Globals.Get("datetime_CAPI"); !ok || v != pytypes.Object(datetimeCAPI) {
		t.Errorf("datetime_CAPI global = %v, %v", v, ok)
	}
}
