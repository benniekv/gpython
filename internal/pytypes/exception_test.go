// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"reflect"
	"testing"
)

// mroNames returns the names of the types in t's method resolution order.
func mroNames(t *Type) []string {
	names := make([]string, len(t.Mro))
	for i, base := range t.Mro {
		names[i] = base.(*Type).Name
	}
	return names
}

// TestExceptionTypeMRO checks the exception types added for CPython 3.15
// against the MRO that python3.15 reports for each one. The Go type table
// must agree with CPython, including ExceptionGroup's two bases
// BaseExceptionGroup and Exception.
func TestExceptionTypeMRO(t *testing.T) {
	for _, tc := range []struct {
		name string
		typ  *Type
		want []string
	}{
		{
			name: "BaseExceptionGroup",
			typ:  BaseExceptionGroup,
			want: []string{"BaseExceptionGroup", "BaseException", "object"},
		},
		{
			name: "ExceptionGroup",
			typ:  ExceptionGroup,
			want: []string{"ExceptionGroup", "BaseExceptionGroup", "Exception", "BaseException", "object"},
		},
		{
			name: "RecursionError",
			typ:  RecursionError,
			want: []string{"RecursionError", "RuntimeError", "Exception", "BaseException", "object"},
		},
		{
			name: "ModuleNotFoundError",
			typ:  ModuleNotFoundError,
			want: []string{"ModuleNotFoundError", "ImportError", "Exception", "BaseException", "object"},
		},
		{
			name: "StopAsyncIteration",
			typ:  StopAsyncIteration,
			want: []string{"StopAsyncIteration", "Exception", "BaseException", "object"},
		},
		{
			name: "PythonFinalizationError",
			typ:  PythonFinalizationError,
			want: []string{"PythonFinalizationError", "RuntimeError", "Exception", "BaseException", "object"},
		},
		{
			name: "EncodingWarning",
			typ:  EncodingWarning,
			want: []string{"EncodingWarning", "Warning", "Exception", "BaseException", "object"},
		},
		{
			name: "StopIteration",
			typ:  StopIteration,
			want: []string{"StopIteration", "Exception", "BaseException", "object"},
		},
	} {
		got := mroNames(tc.typ)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s MRO = %v, want %v", tc.name, got, tc.want)
		}
		if tc.typ.Flags&TPFLAGS_BASE_EXC_SUBCLASS == 0 {
			t.Errorf("%s lacks TPFLAGS_BASE_EXC_SUBCLASS", tc.name)
		}
	}
}

// TestExceptionGroupRelations checks the relationships that distinguish the
// exception group types and the OSError aliases: a BaseExceptionGroup is not
// an Exception, an ExceptionGroup is both, and EnvironmentError and IOError
// are OSError itself rather than subclasses.
func TestExceptionGroupRelations(t *testing.T) {
	if !BaseExceptionGroup.IsSubtype(BaseException) {
		t.Error("BaseExceptionGroup is not a BaseException")
	}
	if BaseExceptionGroup.IsSubtype(ExceptionType) {
		t.Error("BaseExceptionGroup must not be an Exception")
	}
	if !ExceptionGroup.IsSubtype(BaseExceptionGroup) {
		t.Error("ExceptionGroup is not a BaseExceptionGroup")
	}
	if !ExceptionGroup.IsSubtype(ExceptionType) {
		t.Error("ExceptionGroup is not an Exception")
	}
	if !ExceptionGroup.IsSubtype(BaseException) {
		t.Error("ExceptionGroup is not a BaseException")
	}
	if ExceptionGroup.IsSubtype(ValueError) {
		t.Error("ExceptionGroup must not be a ValueError")
	}
	if EnvironmentError != OSError {
		t.Error("EnvironmentError is not the OSError type")
	}
	if IOError != OSError {
		t.Error("IOError is not the OSError type")
	}
}
