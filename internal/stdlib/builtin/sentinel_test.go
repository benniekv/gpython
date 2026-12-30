// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSentinelRegistered checks that the sentinel builtin is present in the
// builtins module globals, points at pytypes.SentinelType and carries the
// PEP 661 doc string.
func TestSentinelRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	got, ok := impl.Globals.Get("sentinel")
	if !ok {
		t.Fatal("builtins.sentinel is not registered")
	}
	typ, ok := got.(*pytypes.Type)
	if !ok {
		t.Fatalf("builtins.sentinel is %T, want *pytypes.Type", got)
	}
	if typ != pytypes.SentinelType {
		t.Errorf("builtins.sentinel = %s, want pytypes.SentinelType", typ.Name)
	}
	if typ.Name != "sentinel" {
		t.Errorf("builtins.sentinel.Name = %q, want sentinel", typ.Name)
	}
	if typ.Doc != "Create a unique sentinel object with the given name." {
		t.Errorf("builtins.sentinel.Doc = %q, want the PEP 661 doc", typ.Doc)
	}
}
