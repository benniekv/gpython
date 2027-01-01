// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for _contextvars.

package contextvars

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestContextVarSetGetReset covers ContextVar construction, get defaults,
// set/reset and Token.old_value.
func TestContextVarSetGetReset(t *testing.T) {
	v, err := contextVarNew(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("ContextVar(x) failed: %v", err)
	}
	if v.(*contextVar).Type() != contextVarType {
		t.Fatal("ContextVar type is wrong")
	}
	if _, err := getMethod(v, nil, pytypes.NewStringDict()); err == nil || !pytypes.IsException(pytypes.LookupError, err) {
		t.Errorf("get unset error = %v, want LookupError", err)
	}
	if got, err := getMethod(v, pytypes.Tuple{pytypes.Int(9)}, pytypes.NewStringDict()); err != nil || got != pytypes.Object(pytypes.Int(9)) {
		t.Errorf("get(default) = %v, %v; want 9", got, err)
	}
	tok, err := setMethod(v, pytypes.Tuple{pytypes.Int(3)}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("set failed: %v", err)
	}
	if got, _ := getMethod(v, nil, pytypes.NewStringDict()); got != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("get after set = %v, want 3", got)
	}
	if old, _ := oldValueMethod(tok); old != pytypes.Object(pytypes.Int(3)) && old != missing {
		t.Errorf("old_value = %v", old)
	}
	if _, err := resetMethod(v, pytypes.Tuple{tok}, pytypes.NewStringDict()); err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if _, err := getMethod(v, nil, pytypes.NewStringDict()); err == nil {
		t.Error("get after reset succeeded, want LookupError")
	}
	if _, err := resetMethod(v, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("reset with non-token succeeded")
	}
}

// TestContextVarErrorsAndDefaults covers keyword default, bad names and
// argument validation.
func TestContextVarErrorsAndDefaults(t *testing.T) {
	if _, err := contextVarNew(nil, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil {
		t.Error("ContextVar() with no name succeeded")
	}
	if _, err := contextVarNew(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("ContextVar(1) succeeded")
	}
	kw := pytypes.NewStringDict()
	kw.Set("default", pytypes.Int(7))
	v, err := contextVarNew(nil, pytypes.Tuple{pytypes.String("d")}, kw)
	if err != nil {
		t.Fatalf("ContextVar(d, default=7) failed: %v", err)
	}
	if got, err := getMethod(v, nil, pytypes.NewStringDict()); err != nil || got != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("get default = %v, %v; want 7", got, err)
	}
	if _, err := getMethod(v, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict()); err == nil {
		t.Error("get with two args succeeded")
	}
	if _, err := setMethod(v, nil, pytypes.NewStringDict()); err == nil {
		t.Error("set with no args succeeded")
	}
	if _, err := resetMethod(v, nil, pytypes.NewStringDict()); err == nil {
		t.Error("reset with no args succeeded")
	}
	if _, err := copyContextMethod(nil, nil, pytypes.NewStringDict()); err != nil {
		t.Fatalf("copy_context failed: %v", err)
	}
	if _, err := copyContextMethod(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("copy_context(1) succeeded")
	}
	c := &contextObj{values: map[*contextVar]pytypes.Object{}}
	if c.Type() != contextType {
		t.Error("Context type is wrong")
	}
}
