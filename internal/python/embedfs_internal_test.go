// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the embedded filesystem mount registry and the default sys.path
// ordering with a registered /lib/python3.15 mount.

package python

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

// TestDefaultContextOptsEmbeddedMountOrder checks that the embedded marker
// "..." is the first sys.path entry when a mount is registered at
// EmbeddedLibPath, that the canonical EmbeddedLibPath is not repeated on
// sys.path, that the marker precedes the core, PYTHONPATH, carried Lib and
// aux entries, and that removing the mount removes the marker.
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
	markerIndex := indexOf(EmbeddedLibMarker)
	dotIndex := indexOf(".")
	libIndex := indexOf(absLib)
	auxIndex := indexOf(DefaultAuxSysPaths[0])
	if markerIndex != 0 {
		t.Fatalf("sys.path %q does not start with the embedded marker %q (index %d)",
			opts.SysPaths, EmbeddedLibMarker, markerIndex)
	}
	if libIndex < 0 {
		t.Fatalf("sys.path %q does not contain the on-disk Lib %q", opts.SysPaths, absLib)
	}
	if auxIndex < 0 {
		t.Fatalf("sys.path %q does not contain the aux path %q", opts.SysPaths, DefaultAuxSysPaths[0])
	}
	if !(markerIndex < dotIndex && dotIndex < libIndex && libIndex < auxIndex) {
		t.Errorf("sys.path order marker=%d dot=%d lib=%d aux=%d (%q), want marker < dot < lib < aux",
			markerIndex, dotIndex, libIndex, auxIndex, opts.SysPaths)
	}
	if idx := indexOf(EmbeddedLibPath); idx >= 0 {
		t.Errorf("sys.path %q repeats the canonical mount path %q at %d; want the marker only",
			opts.SysPaths, EmbeddedLibPath, idx)
	}

	unregisterEmbeddedPath(EmbeddedLibPath)
	after := DefaultContextOpts()
	for _, entry := range after.SysPaths {
		if entry == EmbeddedLibMarker {
			t.Errorf("sys.path %q still contains the embedded marker after unregister", after.SysPaths)
		}
	}
}

// TestDefaultContextOptsForScriptEmbeddedMount checks script mode keeps the
// script directory in sys.path[0] while the embedded marker follows, and
// the core "." entry is dropped.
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
	if len(opts.SysPaths) < 2 || opts.SysPaths[0] != sub {
		t.Fatalf("script sys.path = %q, want script dir %q at [0]", opts.SysPaths, sub)
	}
	if opts.SysPaths[1] != EmbeddedLibMarker {
		t.Errorf("script sys.path[1] = %q, want the embedded marker %q (full %q)",
			opts.SysPaths[1], EmbeddedLibMarker, opts.SysPaths)
	}
	for _, entry := range opts.SysPaths {
		if entry == "." {
			t.Errorf("script sys.path %q still holds the core \".\" entry", opts.SysPaths)
		}
	}
}

// TestEmbeddedMarkerPathHook checks that the embedded marker "..." resolves
// through the FileFinder path hook to the mount at EmbeddedLibPath, that a
// module found through it keeps the canonical mount path as origin, and
// that without a mount the marker is refused as an ordinary non-directory.
func TestEmbeddedMarkerPathHook(t *testing.T) {
	hook := &fileFinderPathHook{}
	if _, err := hook.M__call__(Tuple{String(EmbeddedLibMarker)}, StringDict{}); err == nil {
		t.Fatal("path_hook(\"...\") without a mount succeeded, want ImportError")
	}

	RegisterEmbeddedPath(EmbeddedLibPath, fstest.MapFS{
		"mod.py":          &fstest.MapFile{Data: []byte("X = 1\n")},
		"pkg/__init__.py": &fstest.MapFile{Data: []byte("")},
	})
	t.Cleanup(func() { unregisterEmbeddedPath(EmbeddedLibPath) })

	obj, err := hook.M__call__(Tuple{String(EmbeddedLibMarker)}, StringDict{})
	if err != nil {
		t.Fatalf("path_hook(\"...\") failed: %v", err)
	}
	finder, ok := obj.(*FileFinder)
	if !ok {
		t.Fatalf("path_hook(\"...\") = %T, want *FileFinder", obj)
	}
	if finder.Path != EmbeddedLibPath {
		t.Errorf("finder.Path = %q, want %q", finder.Path, EmbeddedLibPath)
	}
	if finder.fsys == nil {
		t.Error("finder.fsys is nil, want the embedded mount")
	}
	spec, err := finder.findSpecForFS("mod")
	if err != nil {
		t.Fatalf("findSpecForFS(mod) failed: %v", err)
	}
	if spec == nil {
		t.Fatal("findSpecForFS(mod) = nil, want a spec")
	}
	if spec.Origin != Object(String(EmbeddedLibPath+"/mod.py")) {
		t.Errorf("mod origin = %v, want %q", spec.Origin, EmbeddedLibPath+"/mod.py")
	}
	pkgSpec, err := finder.findSpecForFS("pkg")
	if err != nil {
		t.Fatalf("findSpecForFS(pkg) failed: %v", err)
	}
	if pkgSpec == nil {
		t.Fatal("findSpecForFS(pkg) = nil, want a package spec")
	}
	if pkgSpec.Origin != Object(String(EmbeddedLibPath+"/pkg/__init__.py")) {
		t.Errorf("pkg origin = %v, want %q", pkgSpec.Origin, EmbeddedLibPath+"/pkg/__init__.py")
	}
}

// TestEmbeddedMarkerNotInsertedTwiceFromSource checks that from a source
// checkout the internal standard library is on sys.path exactly once: the
// embedded marker "..." is not repeated when PYTHONPATH also names "...",
// and the checkout's on-disk Lib is not added a second time while the mount
// is registered and GPYTHON_LIB is unset. GPYTHON_LIB stays authoritative.
func TestEmbeddedMarkerNotInsertedTwiceFromSource(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/x\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(go.mod) failed: %v", err)
	}
	lib := filepath.Join(root, "Lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatalf("MkdirAll(Lib) failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(lib, "MANIFEST.md"), []byte("x\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(MANIFEST.md) failed: %v", err)
	}
	t.Chdir(root)
	t.Setenv(CarriedLibEnv, "")
	t.Setenv(PythonPathEnv, string(filepath.ListSeparator)+"..."+string(filepath.ListSeparator)+"...")
	RegisterEmbeddedPath(EmbeddedLibPath, fstest.MapFS{})
	t.Cleanup(func() { unregisterEmbeddedPath(EmbeddedLibPath) })

	countEntry := func(paths []string, entry string) int {
		n := 0
		for _, p := range paths {
			if p == entry {
				n++
			}
		}
		return n
	}
	if got := FindCarriedLib(); got != lib {
		t.Fatalf("FindCarriedLib() = %q, want the checkout Lib %q", got, lib)
	}
	opts := DefaultContextOpts()
	if n := countEntry(opts.SysPaths, EmbeddedLibMarker); n != 1 {
		t.Errorf("sys.path contains the embedded marker %d times (%q), want exactly 1", n, opts.SysPaths)
	}
	if opts.SysPaths[0] != EmbeddedLibMarker {
		t.Errorf("sys.path[0] = %q, want the marker %q", opts.SysPaths[0], EmbeddedLibMarker)
	}
	if n := countEntry(opts.SysPaths, lib); n != 0 {
		t.Errorf("sys.path lists the on-disk checkout Lib %q while the mount serves it (%q)", lib, opts.SysPaths)
	}

	// GPYTHON_LIB is an explicit host choice: it is still added.
	t.Setenv(CarriedLibEnv, lib)
	withEnv := DefaultContextOpts()
	if n := countEntry(withEnv.SysPaths, lib); n != 1 {
		t.Errorf("GPYTHON_LIB=%q: sys.path lists it %d times (%q), want 1", lib, n, withEnv.SysPaths)
	}
	if n := countEntry(withEnv.SysPaths, EmbeddedLibMarker); n != 1 {
		t.Errorf("GPYTHON_LIB: sys.path contains the marker %d times (%q), want 1", n, withEnv.SysPaths)
	}
}
