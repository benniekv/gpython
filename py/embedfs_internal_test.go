// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the embedded filesystem mount registry and the default sys.path
// ordering with a registered /lib/python3.15 mount.

package py

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// TestRegisterEmbeddedPathPanics checks the programmer-error panics for an
// empty virtual path and a nil filesystem.
func TestRegisterEmbeddedPathPanics(t *testing.T) {
	assertPanics := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}
	assertPanics("empty path", func() { RegisterEmbeddedPath("", fstest.MapFS{}) })
	assertPanics("nil fs", func() { RegisterEmbeddedPath("/gp94-nil", nil) })
}

// TestLookupEmbeddedMountLongest checks prefix matching, exact mount roots,
// the root mount and relative path rejection, plus unregister.
func TestLookupEmbeddedMountLongest(t *testing.T) {
	outer := fstest.MapFS{"a.py": &fstest.MapFile{Data: []byte("a = 1\n")}}
	inner := fstest.MapFS{"b.py": &fstest.MapFile{Data: []byte("b = 2\n")}}
	RegisterEmbeddedPath("/gp94-lookup", outer)
	RegisterEmbeddedPath("/gp94-lookup/sub", inner)
	t.Cleanup(func() {
		unregisterEmbeddedPath("/gp94-lookup")
		unregisterEmbeddedPath("/gp94-lookup/sub")
	})

	cases := []struct {
		path      string
		wantMount string
		wantRel   string
		wantOK    bool
	}{
		{"/gp94-lookup", "/gp94-lookup", ".", true},
		{"/gp94-lookup/x.py", "/gp94-lookup", "x.py", true},
		{"/gp94-lookup/sub", "/gp94-lookup/sub", ".", true},
		{"/gp94-lookup/sub/y.py", "/gp94-lookup/sub", "y.py", true},
		{"/gp94-lookup/other", "/gp94-lookup", "other", true},
		{"/gp94-other/x.py", "", "", false},
		{"gp94-lookup/x.py", "", "", false},
	}
	for _, tc := range cases {
		mount, rel, ok := lookupEmbeddedMount(tc.path)
		if ok != tc.wantOK {
			t.Errorf("lookupEmbeddedMount(%q) ok = %v, want %v", tc.path, ok, tc.wantOK)
			continue
		}
		if !ok {
			continue
		}
		if mount.virtualPath != tc.wantMount || rel != tc.wantRel {
			t.Errorf("lookupEmbeddedMount(%q) = (%q, %q), want (%q, %q)",
				tc.path, mount.virtualPath, rel, tc.wantMount, tc.wantRel)
		}
	}
	if !embeddedPathMounted("/gp94-lookup") {
		t.Error("embeddedPathMounted(/gp94-lookup) = false, want true")
	}
	if embeddedPathMounted("/gp94-lookup/sub/y.py") {
		t.Error("embeddedPathMounted on a file path = true, want false (exact mount only)")
	}
	unregisterEmbeddedPath("/gp94-lookup/sub")
	if embeddedPathMounted("/gp94-lookup/sub") {
		t.Error("unregisterEmbeddedPath did not remove the mount")
	}
}

// TestRelativeToVirtualRoot checks the virtual-to-FS path mapping.
func TestRelativeToVirtualRoot(t *testing.T) {
	cases := []struct {
		root, virtual string
		want          string
		wantOK        bool
	}{
		{"/lib/python3.15", "/lib/python3.15", ".", true},
		{"/lib/python3.15", "/lib/python3.15/x.py", "x.py", true},
		{"/lib/python3.15", "/lib/python3.15/pkg/x.py", "pkg/x.py", true},
		{"/lib/python3.15", "/lib/python3.16/x.py", "", false},
		{"/", "/x.py", "x.py", true},
		{"/", "/", ".", true},
	}
	for _, tc := range cases {
		got, ok := relativeToVirtualRoot(tc.root, tc.virtual)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("relativeToVirtualRoot(%q, %q) = (%q, %v), want (%q, %v)",
				tc.root, tc.virtual, got, ok, tc.want, tc.wantOK)
		}
	}
}

// TestSourceReadErrorMapping checks the exception type of a missing source
// versus another read failure.
func TestSourceReadErrorMapping(t *testing.T) {
	if err := sourceReadError("/gp94/x.py", fs.ErrNotExist); !IsException(FileNotFoundError, err) {
		t.Errorf("sourceReadError(ErrNotExist) = %v, want FileNotFoundError", err)
	}
	if err := sourceReadError("/gp94/x.py", errors.New("read failed")); !IsException(OSError, err) {
		t.Errorf("sourceReadError(other) = %v, want OSError", err)
	}
}

// TestDefaultContextOptsEmbeddedMountOrder checks that EmbeddedLibPath is
// added after the on-disk carried Lib and before DefaultAuxSysPaths only when
// a mount is registered, and that removing the mount removes the entry.
func TestDefaultContextOptsEmbeddedMountOrder(t *testing.T) {
	lib := t.TempDir()
	t.Setenv(CarriedLibEnv, lib)
	t.Setenv(PythonPathEnv, "/gp94/extra")
	RegisterEmbeddedPath(EmbeddedLibPath, fstest.MapFS{})
	t.Cleanup(func() { unregisterEmbeddedPath(EmbeddedLibPath) })

	opts := DefaultContextOpts()
	absLib, err := filepath.Abs(lib)
	if err != nil {
		t.Fatalf("Abs(%q) failed: %v", lib, err)
	}
	indexOf := func(entry string) int {
		for i, got := range opts.SysPaths {
			if got == entry {
				return i
			}
		}
		return -1
	}
	libIndex := indexOf(absLib)
	embeddedIndex := indexOf(EmbeddedLibPath)
	auxIndex := indexOf(DefaultAuxSysPaths[0])
	if libIndex < 0 {
		t.Fatalf("sys.path %q does not contain the on-disk Lib %q", opts.SysPaths, absLib)
	}
	if embeddedIndex < 0 {
		t.Fatalf("sys.path %q does not contain EmbeddedLibPath %q", opts.SysPaths, EmbeddedLibPath)
	}
	if auxIndex < 0 {
		t.Fatalf("sys.path %q does not contain the aux path %q", opts.SysPaths, DefaultAuxSysPaths[0])
	}
	if !(libIndex < embeddedIndex && embeddedIndex < auxIndex) {
		t.Errorf("sys.path order lib=%d embedded=%d aux=%d (%q), want lib < embedded < aux",
			libIndex, embeddedIndex, auxIndex, opts.SysPaths)
	}

	unregisterEmbeddedPath(EmbeddedLibPath)
	after := DefaultContextOpts()
	for _, entry := range after.SysPaths {
		if entry == EmbeddedLibPath {
			t.Errorf("sys.path %q still contains EmbeddedLibPath after unregister", after.SysPaths)
		}
	}
}

// TestDefaultContextOptsForScriptEmbeddedMount checks script mode keeps the
// script directory in sys.path[0] while the embedded mount follows.
func TestDefaultContextOptsForScriptEmbeddedMount(t *testing.T) {
	lib := t.TempDir()
	t.Setenv(CarriedLibEnv, lib)
	t.Setenv(PythonPathEnv, "")
	RegisterEmbeddedPath(EmbeddedLibPath, fstest.MapFS{})
	t.Cleanup(func() { unregisterEmbeddedPath(EmbeddedLibPath) })

	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	script := filepath.Join(sub, "probe.py")
	if err := os.WriteFile(script, []byte("pass\n"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	opts := DefaultContextOptsForScript(script)
	if len(opts.SysPaths) == 0 || opts.SysPaths[0] != sub {
		t.Fatalf("script sys.path = %q, want script dir %q at [0]", opts.SysPaths, sub)
	}
	found := false
	for _, entry := range opts.SysPaths[1:] {
		if entry == EmbeddedLibPath {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("script sys.path %q does not contain EmbeddedLibPath", opts.SysPaths)
	}
}
