// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 93 import probe: with sys.path set to the carried Lib/
// tree, every carried module the disposition table claims supported imports
// from the Lib tree through SourceFileLoader, the Go-provided extension
// modules resolve as built-in modules, and the remaining carried modules fail
// only on a recorded missing Part F accelerator (or an unsupported module of
// phase 78).

package stdlib_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// libProbeSupported lists the carried pure-Python modules that import today
// with sys.path set to the carried Lib tree (the supported set recorded in
// 12-cpython-lib.md Part 3). Each must resolve to a .py file under Lib/.
var libProbeSupported = []string{
	"__future__",
	"__hello__",
	"__phello__",
	"_pyrepl",
	"_sitebuiltins",
	"bisect",
	"cmd",
	"codecs",
	"codeop",
	"collections",
	"colorsys",
	"compression",
	"concurrent",
	"email",
	"encodings",
	"enum",
	"filecmp",
	"fileinput",
	"functools",
	"hashlib",
	"heapq",
	"hmac",
	"idlelib",
	"keyword",
	"linecache",
	"locale",
	"netrc",
	"nturl2path",
	"profile",
	"profiling",
	"pydoc_data",
	"quopri",
	"reprlib",
	"runpy",
	"shlex",
	"stat",
	"turtledemo",
	"urllib",
	"warnings",
	"wsgiref",
	"xmlrpc",
}

// libProbeGoProvided lists the disposition category (a) C extension modules
// whose Python names are registered by Go packages today. They must import as
// built-in modules, not from Lib/.
var libProbeGoProvided = []string{
	"_bisect",
	"_codecs",
	"_collections",
	"_functools",
	"_heapq",
	"_imp",
	"_io",
	"_operator",
	"_sre",
	"_thread",
	"_weakref",
	"array",
	"binascii",
	"builtins",
	"io",
	"itertools",
	"marshal",
	"math",
	"sys",
	"time",
}

// libProbeMissing is one carried module that fails today. missing is the C
// extension named in the import error, with its owning phase looked up in
// libProbeAcceleratorPhase. When a module now gets past the missing
// accelerator and fails in another way, want holds the measured error text
// fragment and owner names the owning phase or blocker.
type libProbeMissing struct {
	name    string
	missing string
	want    string
	owner   string
}

// libProbeAcceleratorPhase maps each missing C extension in the probe to the
// Part F phase that owns it (12-cpython-lib.md Part 3 disposition table).
var libProbeAcceleratorPhase = map[string]string{
	"_ast":         "phase 65",
	"_codecs":      "phase 53",
	"_contextvars": "phase 67",
	"_curses":      "phase 78 (unsupported)",
	"_csv":         "phase 58",
	"_lsprof":      "phase 76",
	"_opcode":      "phase 65",
	"_operator":    "phase 55",
	"_signal":      "phase 64",
	"_socket":      "phase 69",
	"_struct":      "phase 58",
	"_thread":      "phase 67",
	"_weakref":     "phase 74",
	"atexit":       "phase 74",
	"errno":        "phase 63",
	"gc":           "phase 74",
	"itertools":    "phase 55",
	"select":       "phase 63",
	"termios":      "phase 63",
	"unicodedata":  "phase 59",
}

// libProbeMissingModules is the recorded measured set of carried modules that
// fail for a missing Part F accelerator today, with the first missing
// extension reported by the import.
var libProbeMissingModules = []libProbeMissing{
	{name: "_aix_support", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "_android_support", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "_apple_support", want: "is not an acceptable base type", owner: "phase 52 (Python subclassing of _io types) and phase 63"},
	{name: "_ast_unparse", missing: "_ast"},
	{name: "_py_abc", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "_pyio", want: "No module named 'errno'", owner: "phase 63 (errno)"},
	{name: "_threading_local", want: "cannot import name", owner: "phase 74 (minimal _weakref shim lacks getweakrefcount)"},
	{name: "_weakrefset", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "ast", missing: "_ast"},
	{name: "bz2", want: "is not an acceptable base type", owner: "phase 52 (Python subclassing of _io types) and phase 68"},
	{name: "cProfile", missing: "_lsprof"},
	{name: "copy", want: "cannot import name", owner: "phase 74 (minimal _weakref shim lacks getweakrefcount)"},
	{name: "csv", missing: "_csv"},
	{name: "ftplib", missing: "_socket"},
	{name: "gzip", missing: "_struct"},
	{name: "imaplib", missing: "errno"},
	{name: "lzma", want: "is not an acceptable base type", owner: "phase 52 (Python subclassing of _io types) and phase 68"},
	{name: "opcode", missing: "_opcode"},
	{name: "plistlib", want: "unsupported operand type(s) for *: 'bytes' and 'int'", owner: "phase 56 (bytes replication)"},
	{name: "poplib", missing: "errno"},
	{name: "posixpath", missing: "errno"},
	{name: "re", want: "unsupported operand type(s) for *: 'bytes' and 'int'", owner: "phase 56 (bytes replication)"},
	{name: "pty", missing: "select"},
	{name: "pyclbr", missing: "_ast"},
	{name: "pydoc", missing: "_ast"},
	{name: "queue", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "rlcompleter", missing: "atexit"},
	{name: "signal", missing: "_signal"},
	{name: "smtplib", missing: "_socket"},
	{name: "socket", missing: "_socket"},
	{name: "socketserver", missing: "_socket"},
	{name: "stringprep", missing: "unicodedata"},
	{name: "struct", missing: "_struct"},
	{name: "subprocess", missing: "errno"},
	{name: "tarfile", want: "No module named 'errno'", owner: "phase 63 (errno)"},
	{name: "threading", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "timeit", missing: "gc"},
	{name: "trace", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "tty", missing: "termios"},
	{name: "weakref", want: "cannot import name", owner: "phase 74 (minimal _weakref shim lacks getweakrefcount)"},
	{name: "curses", missing: "_curses"},
	{name: "dbm", missing: "_struct"},
	{name: "ensurepip", missing: "errno"},
	{name: "logging", want: "unsupported operand type(s) for *: 'bytes' and 'int'", owner: "phase 56 (bytes replication)"},
	{name: "sysconfig", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
	{name: "unittest", want: "unsupported operand type(s) for *: 'bytes' and 'int'", owner: "phase 56 (bytes replication)"},
	{name: "venv", want: "unsupported operand type(s) for *: 'bytes' and 'int'", owner: "phase 56 (bytes replication)"},
	{name: "zipfile", want: "No module named 'errno'", owner: "phase 63 (errno)"},
	{name: "zoneinfo", want: "cannot import name 'ref' from '_weakref'", owner: "phase 74 (minimal _weakref shim lacks ref)"},
}

// newLibProbeContext creates a fresh context whose sys.path is exactly the
// carried Lib directory, independent of any discovered checkout root or
// PYTHONPATH in the test environment.
func newLibProbeContext(t *testing.T, libRoot string) pytypes.Context {
	t.Helper()
	opts := python.ContextOpts{SysPaths: []string{libRoot}}
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	return ctx
}

// libProbeExceptionText returns the str() text of an import error.
func libProbeExceptionText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*pytypes.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *pytypes.Exception", e.Value)
		}
	default:
		return err.Error()
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return text
}

// libProbeModuleAttr returns a module attribute as a string, or "" when the
// attribute is absent or None.
func libProbeModuleAttr(obj pytypes.Object, name string) string {
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil || attr == nil || attr == pytypes.Object(pytypes.None) {
		return ""
	}
	if s, ok := attr.(pytypes.String); ok {
		return string(s)
	}
	return ""
}

// TestLibImportProbeSupported imports each carried module claimed supported
// with sys.path set to the carried Lib/ tree and asserts it loads from a .py
// file under that tree through SourceFileLoader with matching __file__ and
// __spec__.origin.
func TestLibImportProbeSupported(t *testing.T) {
	libRoot, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	if _, err := os.Stat(libRoot); err != nil {
		t.Fatalf("carried Lib tree %s is missing: %v", libRoot, err)
	}
	prefix := libRoot + string(filepath.Separator)

	for _, name := range libProbeSupported {
		t.Run(name, func(t *testing.T) {
			ctx := newLibProbeContext(t, libRoot)
			obj, err := importbootstrap.ImportModuleLevelObject(ctx, name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
			if err != nil {
				t.Fatalf("import %s failed: %v", name, err)
			}
			file := libProbeModuleAttr(obj, "__file__")
			if file == "" || !strings.HasPrefix(file, prefix) || !strings.HasSuffix(file, ".py") {
				t.Errorf("%s __file__ = %q, want a .py path under %s", name, file, libRoot)
			}
			specObj, err := pytypes.GetAttrString(obj, "__spec__")
			if err != nil || specObj == nil || specObj == pytypes.Object(pytypes.None) {
				t.Fatalf("%s has no __spec__: %v", name, err)
			}
			origin := libProbeModuleAttr(specObj, "origin")
			if origin == "" || !strings.HasPrefix(origin, prefix) || !strings.HasSuffix(origin, ".py") {
				t.Errorf("%s __spec__.origin = %q, want a .py path under %s", name, origin, libRoot)
			}
			loaderObj, err := pytypes.GetAttrString(obj, "__loader__")
			if err != nil || loaderObj == nil || loaderObj == pytypes.Object(pytypes.None) {
				t.Fatalf("%s has no __loader__: %v", name, err)
			}
			if loaderObj.Type().Name != "SourceFileLoader" {
				t.Errorf("%s __loader__ type = %q, want SourceFileLoader", name, loaderObj.Type().Name)
			}
		})
	}
}

// TestLibImportProbeGoProvided imports each disposition category (a) module
// and asserts it resolves to its Go built-in implementation, not a C
// extension or a Lib file.
func TestLibImportProbeGoProvided(t *testing.T) {
	libRoot, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	for _, name := range libProbeGoProvided {
		t.Run(name, func(t *testing.T) {
			ctx := newLibProbeContext(t, libRoot)
			obj, err := importbootstrap.ImportModuleLevelObject(ctx, name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
			if err != nil {
				t.Fatalf("import %s failed: %v", name, err)
			}
			specObj, err := pytypes.GetAttrString(obj, "__spec__")
			if err != nil || specObj == nil || specObj == pytypes.Object(pytypes.None) {
				t.Fatalf("%s has no __spec__: %v", name, err)
			}
			if origin := libProbeModuleAttr(specObj, "origin"); origin != "built-in" {
				t.Errorf("%s __spec__.origin = %q, want built-in", name, origin)
			}
			loaderObj, err := pytypes.GetAttrString(obj, "__loader__")
			if err != nil || loaderObj == nil || loaderObj == pytypes.Object(pytypes.None) {
				t.Fatalf("%s has no __loader__: %v", name, err)
			}
			loaderName, nameErr := pytypes.GetAttrString(loaderObj, "__name__")
			if nameErr != nil || loaderName != pytypes.Object(pytypes.String("BuiltinImporter")) {
				t.Errorf("%s __loader__ name = %v, %v; want BuiltinImporter", name, loaderName, nameErr)
			}
		})
	}
}

// TestLibImportProbeMissingAccelerators checks the recorded failure set: each
// listed carried module still fails on its missing Part F accelerator and the
// test logs the owning phase, so the expectation is visible and deterministic.
func TestLibImportProbeMissingAccelerators(t *testing.T) {
	libRoot, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	for _, tc := range libProbeMissingModules {
		t.Run(tc.name, func(t *testing.T) {
			ctx := newLibProbeContext(t, libRoot)
			_, err := importbootstrap.ImportModuleLevelObject(ctx, tc.name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
			if tc.want != "" {
				if err == nil {
					t.Fatalf("import %s succeeded, expected failure containing %q (%s); remove it from libProbeMissingModules", tc.name, tc.want, tc.owner)
				}
				text := libProbeExceptionText(t, err)
				if !strings.Contains(text, tc.want) {
					t.Errorf("import %s error = %q, want substring %q (%s)", tc.name, text, tc.want, tc.owner)
				}
				t.Logf("%s: error contains %q owned by %s", tc.name, tc.want, tc.owner)
				return
			}
			phase, ok := libProbeAcceleratorPhase[tc.missing]
			if !ok {
				t.Fatalf("no owning phase recorded for missing module %q", tc.missing)
			}
			if err == nil {
				t.Fatalf("import %s succeeded, expected failure for missing %s (%s); remove it from libProbeMissingModules", tc.name, tc.missing, phase)
			}
			text := libProbeExceptionText(t, err)
			if !strings.Contains(text, "No module named '"+tc.missing+"'") {
				t.Errorf("import %s error = %q, want missing module %s (%s)", tc.name, text, tc.missing, phase)
			}
			t.Logf("%s: missing %s owned by %s", tc.name, tc.missing, phase)
		})
	}
}
