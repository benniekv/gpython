// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sys

import (
	"testing"

	"github.com/go-python/gpython/internal/py"
	"github.com/go-python/gpython/internal/pycodec"
)

// sysTestResetMode restores the cached UTF-8 mode after the test.
func sysTestResetMode(t *testing.T) {
	t.Helper()
	was := pycodec.UTF8Mode()
	t.Cleanup(func() { pycodec.SetUTF8Mode(was) })
}

// TestSysEncodingQueries checks sys.getdefaultencoding,
// sys.getfilesystemencoding and sys.getfilesystemencodeerrors against the
// measured CPython 3.15 values in both UTF-8 modes.
func TestSysEncodingQueries(t *testing.T) {
	sysTestResetMode(t)
	t.Setenv("LC_ALL", "C")

	pycodec.SetUTF8Mode(true)
	got, err := sys_getdefaultencoding(nil)
	if err != nil || got != py.Object(py.String("utf-8")) {
		t.Errorf("getdefaultencoding(utf8 on) = %#v, %v; want utf-8", got, err)
	}
	got, err = sys_getfilesystemencoding(nil)
	if err != nil || got != py.Object(py.String("utf-8")) {
		t.Errorf("getfilesystemencoding(utf8 on) = %#v, %v; want utf-8", got, err)
	}

	pycodec.SetUTF8Mode(false)
	got, err = sys_getdefaultencoding(nil)
	if err != nil || got != py.Object(py.String("utf-8")) {
		t.Errorf("getdefaultencoding(utf8 off) = %#v, %v; want utf-8", got, err)
	}
	got, err = sys_getfilesystemencoding(nil)
	if err != nil || got != py.Object(py.String("ascii")) {
		t.Errorf("getfilesystemencoding(LC_ALL=C utf8 off) = %#v, %v; want ascii", got, err)
	}
	got, err = sys_getfilesystemencodeerrors(nil)
	if err != nil || got != py.Object(py.String("surrogateescape")) {
		t.Errorf("getfilesystemencodeerrors() = %#v, %v; want surrogateescape", got, err)
	}

	t.Setenv("LC_ALL", "")
	got, err = sys_getfilesystemencoding(nil)
	if err != nil || got != py.Object(py.String("utf-8")) {
		t.Errorf("getfilesystemencoding(LC_ALL unset utf8 off) = %#v, %v; want utf-8", got, err)
	}
}

// TestFlagsAttributes checks every measured sys.flags attribute, the utf8_mode
// dependency on the runtime mode, the repr and the unknown-attribute error.
func TestFlagsAttributes(t *testing.T) {
	sysTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	flags := &Flags{}
	if flags.Type() != FlagsType {
		t.Error("Flags.Type() != FlagsType")
	}
	if FlagsType.Name != "flags" || FlagsType.Module != "sys" {
		t.Errorf("FlagsType name/module = %q/%q, want flags/sys", FlagsType.Name, FlagsType.Module)
	}

	want := map[string]py.Object{
		"debug":                  py.Int(0),
		"inspect":                py.Int(0),
		"interactive":            py.Int(0),
		"optimize":               py.Int(0),
		"dont_write_bytecode":    py.Int(0),
		"no_user_site":           py.Int(0),
		"no_site":                py.Int(0),
		"ignore_environment":     py.Int(0),
		"verbose":                py.Int(0),
		"bytes_warning":          py.Int(0),
		"quiet":                  py.Int(0),
		"hash_randomization":     py.Int(1),
		"isolated":               py.Int(0),
		"dev_mode":               py.False,
		"utf8_mode":              py.Int(1),
		"warn_default_encoding":  py.Int(0),
		"safe_path":              py.False,
		"int_max_str_digits":     py.Int(4300),
		"context_aware_warnings": py.Int(0),
		"gil":                    py.Int(1),
		"lazy_imports":           py.Int(-1),
		"thread_inherit_context": py.Int(0),
		"n_fields":               py.Int(22),
		"n_sequence_fields":      py.Int(18),
		"n_unnamed_fields":       py.Int(0),
	}
	for name, wantVal := range want {
		got, err := py.GetAttrString(flags, name)
		if err != nil {
			t.Errorf("sys.flags.%s failed: %v", name, err)
			continue
		}
		if got != wantVal {
			t.Errorf("sys.flags.%s = %#v, want %#v", name, got, wantVal)
		}
	}

	pycodec.SetUTF8Mode(false)
	got, err := py.GetAttrString(flags, "utf8_mode")
	if err != nil || got != py.Object(py.Int(0)) {
		t.Errorf("sys.flags.utf8_mode with UTF-8 mode off = %#v, %v; want 0", got, err)
	}

	rep, err := py.ReprAsString(flags)
	if err != nil {
		t.Fatalf("ReprAsString(flags) failed: %v", err)
	}
	wantRepr := "sys.flags(debug=0, inspect=0, interactive=0, optimize=0, dont_write_bytecode=0, no_user_site=0, no_site=0, ignore_environment=0, verbose=0, bytes_warning=0, quiet=0, hash_randomization=1, isolated=0, dev_mode=False, utf8_mode=0, warn_default_encoding=0, safe_path=False, int_max_str_digits=4300)"
	if rep != wantRepr {
		t.Errorf("repr(sys.flags) = %q, want %q", rep, wantRepr)
	}

	if _, err := py.GetAttrString(flags, "nope"); err == nil {
		t.Fatal("sys.flags.nope succeeded, want AttributeError")
	} else if !py.IsException(py.AttributeError, err) {
		t.Errorf("sys.flags.nope error = %v, want AttributeError", err)
	} else if exc, ok := err.(*py.Exception); !ok {
		t.Errorf("sys.flags.nope error is %T, want *py.Exception", err)
	} else if msg, strErr := py.Str(exc); strErr != nil {
		t.Errorf("Str(sys.flags.nope) failed: %v", strErr)
	} else if msg != py.Object(py.String("'sys.flags' object has no attribute 'nope'")) {
		t.Errorf("sys.flags.nope message = %#v, want 'sys.flags' object has no attribute 'nope'", msg)
	}
}

// TestSysModuleGlobals checks that the registered sys module exposes flags,
// the encoding functions and streams whose encoding follows the runtime
// filesystem encoding with the measured error handler names.
func TestSysModuleGlobals(t *testing.T) {
	sysTestResetMode(t)
	t.Setenv("LC_ALL", "C")
	pycodec.SetUTF8Mode(true)
	impl := py.GetModuleImpl("sys")
	if impl == nil {
		t.Fatal("sys module is not registered")
	}
	store := py.NewModuleStore()
	module, err := store.NewModule(nil, impl)
	if err != nil {
		t.Fatalf("NewModule(sys) failed: %v", err)
	}
	flagsObj, ok := module.Globals.Get("flags")
	if !ok {
		t.Fatal("sys.flags is not installed")
	}
	if _, ok := flagsObj.(*Flags); !ok {
		t.Errorf("sys.flags is %T, want *Flags", flagsObj)
	}
	for _, name := range []string{"getdefaultencoding", "getfilesystemencoding", "getfilesystemencodeerrors"} {
		if _, ok := module.Globals.Get(name); !ok {
			t.Errorf("sys.%s is not installed", name)
		}
	}
	streamCases := []struct {
		name   string
		errors string
	}{
		{"stdin", "surrogateescape"},
		{"stdout", "surrogateescape"},
		{"stderr", "backslashreplace"},
	}
	for _, tc := range streamCases {
		obj, ok := module.Globals.Get(tc.name)
		if !ok {
			t.Errorf("sys.%s is not installed", tc.name)
			continue
		}
		enc, err := py.GetAttrString(obj, "encoding")
		if err != nil || enc != py.Object(py.String("utf-8")) {
			t.Errorf("sys.%s.encoding = %#v, %v; want utf-8", tc.name, enc, err)
		}
		errs, err := py.GetAttrString(obj, "errors")
		if err != nil || errs != py.Object(py.String(tc.errors)) {
			t.Errorf("sys.%s.errors = %#v, %v; want %s", tc.name, errs, err, tc.errors)
		}
	}
	pycodec.SetUTF8Mode(false)
	obj, _ := module.Globals.Get("stdout")
	enc, err := py.GetAttrString(obj, "encoding")
	if err != nil || enc != py.Object(py.String("ascii")) {
		t.Errorf("sys.stdout.encoding with UTF-8 mode off = %#v, %v; want ascii", enc, err)
	}
}
