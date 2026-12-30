// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py

import "testing"

// encodingTestReset clears the cached UTF-8 mode after the test so the next
// test re-reads PYTHONUTF8 from its own process environment.
func encodingTestReset(t *testing.T) {
	t.Helper()
	t.Cleanup(resetEncodingModeForTest)
}

// TestUTF8ModeFromEnvironment checks the PEP 686 default, the PYTHONUTF8
// overrides, the embedded default for an invalid value and the explicit
// SetUTF8Mode override.
func TestUTF8ModeFromEnvironment(t *testing.T) {
	encodingTestReset(t)
	cases := []struct {
		name string
		env  string
		want bool
	}{
		{"unset-empty", "", true},
		{"zero", "0", false},
		{"one", "1", true},
		{"invalid-defaults-on", "yes", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PYTHONUTF8", tc.env)
			resetEncodingModeForTest()
			if got := UTF8Mode(); got != tc.want {
				t.Errorf("UTF8Mode() with PYTHONUTF8=%q = %v, want %v", tc.env, got, tc.want)
			}
		})
	}

	t.Setenv("PYTHONUTF8", "")
	resetEncodingModeForTest()
	SetUTF8Mode(false)
	if UTF8Mode() {
		t.Error("UTF8Mode() after SetUTF8Mode(false) = true, want false")
	}
	SetUTF8Mode(true)
	if !UTF8Mode() {
		t.Error("UTF8Mode() after SetUTF8Mode(true) = false, want true")
	}
	// A cached mode stays until reset even if the environment changes.
	SetUTF8Mode(false)
	t.Setenv("PYTHONUTF8", "1")
	if UTF8Mode() {
		t.Error("UTF8Mode() changed with the environment after SetUTF8Mode(false)")
	}
}

// TestDefaultTextEncodingAndFilesystemEncoding checks the measured CPython
// 3.15.2 spelling in UTF-8 mode, the C/POSIX locale with UTF-8 mode off, and
// the UTF-8 locale coercion in every other environment.
func TestDefaultTextEncodingAndFilesystemEncoding(t *testing.T) {
	encodingTestReset(t)
	cases := []struct {
		name       string
		utf8Mode   bool
		lcAll      string
		lang       string
		wantText   string
		wantFS     string
		wantErrors string
	}{
		{"utf8-mode-c-locale", true, "C", "", "utf-8", "utf-8", "surrogateescape"},
		{"utf8-mode-default", true, "", "", "utf-8", "utf-8", "surrogateescape"},
		{"off-c-locale", false, "C", "", "ANSI_X3.4-1968", "ascii", "surrogateescape"},
		{"off-posix-locale", false, "POSIX", "", "ANSI_X3.4-1968", "ascii", "surrogateescape"},
		{"off-unset-locale", false, "", "", "UTF-8", "utf-8", "surrogateescape"},
		{"off-empty-locale", false, "", "C", "UTF-8", "utf-8", "surrogateescape"},
		{"off-utf8-locale", false, "en_US.UTF-8", "C", "UTF-8", "utf-8", "surrogateescape"},
		{"off-c-utf8-locale", false, "C.UTF-8", "", "UTF-8", "utf-8", "surrogateescape"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LC_ALL", tc.lcAll)
			t.Setenv("LANG", tc.lang)
			SetUTF8Mode(tc.utf8Mode)
			if got := DefaultTextEncoding(); got != tc.wantText {
				t.Errorf("DefaultTextEncoding() = %q, want %q", got, tc.wantText)
			}
			if got := FilesystemEncoding(); got != tc.wantFS {
				t.Errorf("FilesystemEncoding() = %q, want %q", got, tc.wantFS)
			}
			if got := FilesystemEncodeErrors(); got != tc.wantErrors {
				t.Errorf("FilesystemEncodeErrors() = %q, want %q", got, tc.wantErrors)
			}
		})
	}
}

// TestResolveEncodingNameANSI checks the POSIX C-locale alias resolves to the
// ascii codec while unknown names keep CPython's LookupError text.
func TestResolveEncodingNameANSI(t *testing.T) {
	encodingTestReset(t)
	codec, err := resolveEncodingName("ANSI_X3.4-1968")
	if err != nil || codec != "ascii" {
		t.Errorf("resolveEncodingName(ANSI_X3.4-1968) = %q, %v; want ascii, nil", codec, err)
	}
	if _, err := resolveEncodingName("nope"); err == nil {
		t.Fatal("resolveEncodingName(nope) succeeded, want LookupError")
	} else if got := exceptionText(t, err); got != "unknown encoding: nope" {
		t.Errorf("resolveEncodingName(nope) error = %q, want %q", got, "unknown encoding: nope")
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
