// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"testing"

	"github.com/go-python/gpython/internal/py"
)

// TestExceptionNamesRegistered checks that every exception name added for
// CPython 3.15 is present in the builtins module globals and points at the
// expected py type. It lives outside stdlib_test.go so the existing test file
// is not edited. EnvironmentError and IOError must be OSError itself, matching
// CPython 3.15.
func TestExceptionNamesRegistered(t *testing.T) {
	impl := py.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	for _, tc := range []struct {
		name string
		want *py.Type
	}{
		{"BaseExceptionGroup", py.BaseExceptionGroup},
		{"ExceptionGroup", py.ExceptionGroup},
		{"RecursionError", py.RecursionError},
		{"ModuleNotFoundError", py.ModuleNotFoundError},
		{"StopIteration", py.StopIteration},
		{"StopAsyncIteration", py.StopAsyncIteration},
		{"PythonFinalizationError", py.PythonFinalizationError},
		{"EncodingWarning", py.EncodingWarning},
		{"EnvironmentError", py.OSError},
		{"IOError", py.OSError},
	} {
		got, ok := impl.Globals.Get(tc.name)
		if !ok {
			t.Errorf("builtins.%s is not registered", tc.name)
			continue
		}
		typ, ok := got.(*py.Type)
		if !ok {
			t.Errorf("builtins.%s is %T, want *py.Type", tc.name, got)
			continue
		}
		if typ != tc.want {
			t.Errorf("builtins.%s is %s, want %s", tc.name, typ.Name, tc.want.Name)
		}
	}
	osError, ok := impl.Globals.Get("OSError")
	if !ok {
		t.Fatal("builtins.OSError is not registered")
	}
	for _, alias := range []string{"EnvironmentError", "IOError"} {
		got, ok := impl.Globals.Get(alias)
		if !ok || got != osError {
			t.Errorf("builtins.%s is not builtins.OSError", alias)
		}
	}
}
