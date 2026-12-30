// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import "testing"

// TestResolveEncodingNameANSI checks the POSIX C-locale alias resolves to the
// ascii codec while unknown names keep CPython's LookupError text.
func TestResolveEncodingNameANSI(t *testing.T) {
	codec, err := ResolveEncodingName("ANSI_X3.4-1968")
	if err != nil || codec != "ascii" {
		t.Errorf("ResolveEncodingName(ANSI_X3.4-1968) = %q, %v; want ascii, nil", codec, err)
	}
	if _, err := ResolveEncodingName("nope"); err == nil {
		t.Fatal("ResolveEncodingName(nope) succeeded, want LookupError")
	} else if got := exceptionText(t, err); got != "unknown encoding: nope" {
		t.Errorf("ResolveEncodingName(nope) error = %q, want %q", got, "unknown encoding: nope")
	}
}

// exceptionText returns str() of a Python exception carried as a Go error.
func exceptionText(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *Exception", err, err)
	}
	obj, strErr := Str(exc)
	if strErr != nil {
		t.Fatalf("Str(exception) failed: %v", strErr)
	}
	s, ok := obj.(String)
	if !ok {
		t.Fatalf("str(exception) is %T, want String", obj)
	}
	return string(s)
}
