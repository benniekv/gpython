// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 93 relation between the carried Lib sys.path rule and
// ResolveAndCompile's defaultPaths: UseSysPaths=false resolves only against
// the current directory, while UseSysPaths=true searches the context sys.path
// that now contains the carried Lib directory.

package stdlib_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// TestResolveAndCompileDefaultPathsVsSysPaths checks that a script name is
// not resolved from inside the carried Lib when UseSysPaths is false, and is
// resolved from Lib (with Lib on sys.path) when UseSysPaths is true.
func TestResolveAndCompileDefaultPathsVsSysPaths(t *testing.T) {
	libRoot, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	work := t.TempDir()
	wantProbe := filepath.Join(work, "probe_script.py")
	if err := os.WriteFile(wantProbe, []byte("x = 1\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(probe) failed: %v", err)
	}

	oldCwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if err := os.Chdir(work); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldCwd); err != nil {
			t.Errorf("Chdir back failed: %v", err)
		}
	}()

	opts := python.DefaultContextOpts()
	opts.SysPaths = []string{libRoot}
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})

	// defaultPaths (".") resolves a script in the current directory.
	out, err := ctx.ResolveAndCompile("probe_script.py", pytypes.CompileOpts{CurDir: work})
	if err != nil {
		t.Fatalf("ResolveAndCompile relative script failed: %v", err)
	}
	gotProbe, err := filepath.Abs(wantProbe)
	if err != nil {
		t.Fatalf("Abs(probe) failed: %v", err)
	}
	if out.SrcPathname != gotProbe {
		t.Errorf("SrcPathname = %q, want %q", out.SrcPathname, gotProbe)
	}

	// UseSysPaths=false does not search the carried Lib for a script path.
	if _, err := ctx.ResolveAndCompile("bisect.py", pytypes.CompileOpts{CurDir: work}); !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("ResolveAndCompile(bisect.py, UseSysPaths=false) = %v, want FileNotFoundError", err)
	}

	// UseSysPaths=true searches sys.path, which holds the carried Lib.
	out, err = ctx.ResolveAndCompile("bisect.py", pytypes.CompileOpts{UseSysPaths: true, CurDir: work})
	if err != nil {
		t.Fatalf("ResolveAndCompile(bisect.py, UseSysPaths=true) failed: %v", err)
	}
	wantLibBisect, err := filepath.Abs(filepath.Join(libRoot, "bisect.py"))
	if err != nil {
		t.Fatalf("Abs(Lib/bisect.py) failed: %v", err)
	}
	if out.SrcPathname != wantLibBisect {
		t.Errorf("SrcPathname = %q, want %q", out.SrcPathname, wantLibBisect)
	}
}
