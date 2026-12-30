// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the embedded mount source-read error mapping and the FileFinder
// path hook over an embedded mount.

package importbootstrap

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestSourceReadErrorMapping checks the exception type of a missing source
// versus another read failure.
func TestSourceReadErrorMapping(t *testing.T) {
	if err := SourceReadError("/gp94/x.py", fs.ErrNotExist); !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("SourceReadError(ErrNotExist) = %v, want FileNotFoundError", err)
	}
	if err := SourceReadError("/gp94/x.py", errors.New("read failed")); !pytypes.IsException(pytypes.OSError, err) {
		t.Errorf("SourceReadError(other) = %v, want OSError", err)
	}
}

// TestEmbeddedMarkerPathHook checks that the embedded marker "..." resolves
// through the FileFinder path hook to the mount at python.EmbeddedLibPath, that a
// module found through it keeps the canonical mount path as origin, and
// that without a mount the marker is refused as an ordinary non-directory.
func TestEmbeddedMarkerPathHook(t *testing.T) {
	hook := &fileFinderPathHook{}
	if _, err := hook.M__call__(pytypes.Tuple{pytypes.String(python.EmbeddedLibMarker)}, pytypes.StringDict{}); err == nil {
		t.Fatal("path_hook(\"...\") without a mount succeeded, want ImportError")
	}

	python.RegisterEmbeddedPath(python.EmbeddedLibPath, fstest.MapFS{
		"mod.py":          &fstest.MapFile{Data: []byte("X = 1\n")},
		"pkg/__init__.py": &fstest.MapFile{Data: []byte("")},
	})
	t.Cleanup(func() { python.UnregisterEmbeddedPath(python.EmbeddedLibPath) })

	obj, err := hook.M__call__(pytypes.Tuple{pytypes.String(python.EmbeddedLibMarker)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("path_hook(\"...\") failed: %v", err)
	}
	finder, ok := obj.(*FileFinder)
	if !ok {
		t.Fatalf("path_hook(\"...\") = %T, want *FileFinder", obj)
	}
	if finder.Path != python.EmbeddedLibPath {
		t.Errorf("finder.Path = %q, want %q", finder.Path, python.EmbeddedLibPath)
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
	if spec.Origin != pytypes.Object(pytypes.String(python.EmbeddedLibPath+"/mod.py")) {
		t.Errorf("mod origin = %v, want %q", spec.Origin, python.EmbeddedLibPath+"/mod.py")
	}
	pkgSpec, err := finder.findSpecForFS("pkg")
	if err != nil {
		t.Fatalf("findSpecForFS(pkg) failed: %v", err)
	}
	if pkgSpec == nil {
		t.Fatal("findSpecForFS(pkg) = nil, want a package spec")
	}
	if pkgSpec.Origin != pytypes.Object(pytypes.String(python.EmbeddedLibPath+"/pkg/__init__.py")) {
		t.Errorf("pkg origin = %v, want %q", pkgSpec.Origin, python.EmbeddedLibPath+"/pkg/__init__.py")
	}
}
