// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestFrozenDictRegistered checks that the frozendict builtin is present in
// the builtins module globals, points at pytypes.FrozenDictType and carries the
// PEP 814 doc string.
func TestFrozenDictRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	got, ok := impl.Globals.Get("frozendict")
	if !ok {
		t.Fatal("builtins.frozendict is not registered")
	}
	typ, ok := got.(*pytypes.Type)
	if !ok {
		t.Fatalf("builtins.frozendict is %T, want *pytypes.Type", got)
	}
	if typ != pytypes.FrozenDictType {
		t.Errorf("builtins.frozendict = %s, want pytypes.FrozenDictType", typ.Name)
	}
	if typ.Name != "frozendict" {
		t.Errorf("builtins.frozendict.Name = %q, want frozendict", typ.Name)
	}
	if typ.Doc == "" {
		t.Error("builtins.frozendict has no doc string")
	}
}
