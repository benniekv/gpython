// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
)

// TestFrozenDictRegistered checks that the frozendict builtin is present in
// the builtins module globals, points at python.FrozenDictType and carries the
// PEP 814 doc string.
func TestFrozenDictRegistered(t *testing.T) {
	impl := python.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	got, ok := impl.Globals.Get("frozendict")
	if !ok {
		t.Fatal("builtins.frozendict is not registered")
	}
	typ, ok := got.(*python.Type)
	if !ok {
		t.Fatalf("builtins.frozendict is %T, want *python.Type", got)
	}
	if typ != python.FrozenDictType {
		t.Errorf("builtins.frozendict = %s, want python.FrozenDictType", typ.Name)
	}
	if typ.Name != "frozendict" {
		t.Errorf("builtins.frozendict.Name = %q, want frozendict", typ.Name)
	}
	if typ.Doc == "" {
		t.Error("builtins.frozendict has no doc string")
	}
}
