// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the minimal _weakref shim.

package weakref

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestWeakrefProxy covers proxy returning its target and its errors.
func TestWeakrefProxy(t *testing.T) {
	target := pytypes.Int(5)
	got, err := proxyMethod(nil, pytypes.Tuple{target}, pytypes.StringDict{})
	if err != nil || got != target {
		t.Errorf("proxy = %v, %v, want target", got, err)
	}
	if _, err := proxyMethod(nil, pytypes.Tuple{pytypes.String("x"), pytypes.None}, pytypes.StringDict{}); err != nil {
		t.Errorf("proxy with callback: %v", err)
	}
	if _, err := proxyMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("proxy with no argument succeeded")
	}
	if _, err := proxyMethod(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "a", Value: pytypes.Int(1)})); err == nil {
		t.Error("proxy with keyword argument succeeded")
	}
	if weakrefModule.Info.Name != "_weakref" {
		t.Errorf("module name = %q", weakrefModule.Info.Name)
	}
}
