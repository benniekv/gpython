// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 pytypes prerequisites: a Go type derived from a
// ready base gets its MRO, and str() dispatches to a Python exception
// subclass's __str__.

package pytypes

import "testing"

// TestNewTypeFlagsClearsReady checks a type built from an already-ready base
// runs Ready instead of returning early with an empty MRO.
func TestNewTypeFlagsClearsReady(t *testing.T) {
	sub := StringType.NewType("Phase62StrSub", "", nil, nil)
	if sub.Flags&TPFLAGS_READY != 0 {
		t.Error("new subclass inherited the base READY flag")
	}
	if err := sub.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	if len(sub.Mro) == 0 || !sub.IsSubtype(StringType) {
		t.Errorf("Mro = %v, subtype = %v", sub.Mro, sub.IsSubtype(StringType))
	}
	if len(sub.Mro) < 2 || sub.Mro[1] != Object(StringType) {
		t.Errorf("Mro = %v, want StringType second", sub.Mro)
	}
}

// TestStrDispatchesPythonExceptionStr checks Str uses a heap exception
// class's own __str__ before falling back to Exception.M__str__.
func TestStrDispatchesPythonExceptionStr(t *testing.T) {
	cls := ExceptionType.NewType("Phase62Err", "", nil, nil)
	if err := cls.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	cls.Dict.Set("__str__", MustNewMethod("__str__", func(self Object, args Tuple) (Object, error) {
		return String("custom-text"), nil
	}, 0, ""))
	e := &Exception{Base: cls, Args: Tuple{Int(1)}, Dict: NewStringDict()}
	got, err := Str(e)
	if err != nil || got != Object(String("custom-text")) {
		t.Errorf("Str(custom exception) = %v, %v", got, err)
	}
	plain := ExceptionNewf(ValueError, "plain")
	if got, err := Str(plain); err != nil || got != Object(String("plain")) {
		t.Errorf("Str(plain exception) = %v, %v", got, err)
	}
}
