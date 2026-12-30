// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 93 sys.path rule: finding the carried Lib directory in
// a development checkout and an installed prefix, the PYTHONPATH overlay, the
// sys.path entry order and the script-mode sys.path[0] rule.

package python

import (
	"os"
	"path/filepath"
	"testing"
)

// TestFindCarriedLibDevelopmentCheckout checks that FindCarriedLib finds the
// repository Lib/ from the package working directory without a hard-coded
// home path and without GPYTHON_LIB.
func TestFindCarriedLibDevelopmentCheckout(t *testing.T) {
	t.Setenv(CarriedLibEnv, "")
	t.Setenv(PythonPathEnv, "")

	lib := FindCarriedLib()
	if lib == "" {
		t.Fatal("FindCarriedLib returned no path from the repository tree")
	}
	if !filepath.IsAbs(lib) {
		t.Errorf("FindCarriedLib = %q, want an absolute path", lib)
	}
	if filepath.Base(lib) != "Lib" {
		t.Errorf("FindCarriedLib = %q, want a path ending in Lib", lib)
	}
	if info, err := os.Stat(filepath.Join(lib, "MANIFEST.md")); err != nil || info.IsDir() {
		t.Errorf("FindCarriedLib path %q does not contain MANIFEST.md: %v", lib, err)
	}
}

// TestFindCarriedLibEnvOverride checks the GPYTHON_LIB override: a valid
// directory wins, and an invalid value yields no carried Lib rather than
// falling back to checkout discovery.
func TestFindCarriedLibEnvOverride(t *testing.T) {
	lib := t.TempDir()
	t.Setenv(CarriedLibEnv, lib)
	got := FindCarriedLib()
	want, err := filepath.Abs(lib)
	if err != nil {
		t.Fatalf("Abs failed: %v", err)
	}
	if got != want {
		t.Errorf("FindCarriedLib with GPYTHON_LIB = %q, want %q", got, want)
	}

	t.Setenv(CarriedLibEnv, filepath.Join(lib, "does-not-exist"))
	if got := FindCarriedLib(); got != "" {
		t.Errorf("FindCarriedLib with missing GPYTHON_LIB = %q, want empty", got)
	}
}

// TestDevLibFromDir checks the checkout marker rule: a directory holding
// go.mod and Lib/MANIFEST.md is a development root, found by walking up from a
// subdirectory. A directory holding only one marker is not.
func TestDevLibFromDir(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(go.mod) failed: %v", err)
	}
	lib := filepath.Join(root, "Lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatalf("MkdirAll(Lib) failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(lib, "MANIFEST.md"), []byte("# manifest\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(MANIFEST.md) failed: %v", err)
	}
	sub := filepath.Join(root, "bin", "nested")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll(sub) failed: %v", err)
	}
	got := devLibFromDir(sub)
	want, err := filepath.Abs(lib)
	if err != nil {
		t.Fatalf("Abs failed: %v", err)
	}
	if got != want {
		t.Errorf("devLibFromDir(%q) = %q, want %q", sub, got, want)
	}

	// One marker is not enough: remove go.mod and the walk finds nothing.
	if err := os.Remove(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("Remove(go.mod) failed: %v", err)
	}
	if got := devLibFromDir(sub); got != "" {
		t.Errorf("devLibFromDir without go.mod = %q, want empty", got)
	}
}

// TestExecutableDirsFor checks that a symlinked executable contributes both
// the symlink's directory and its target's directory as discovery candidates.
func TestExecutableDirsFor(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	targetDir := filepath.Join(root, "libexec", "gpython")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll(bin) failed: %v", err)
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(targetDir) failed: %v", err)
	}
	target := filepath.Join(targetDir, "gpython")
	if err := os.WriteFile(target, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(target) failed: %v", err)
	}
	link := filepath.Join(bin, "gpython")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	dirs := executableDirsFor(link)
	if len(dirs) != 2 || dirs[0] != bin || dirs[1] != targetDir {
		t.Errorf("executableDirsFor(%q) = %q, want [%q %q]", link, dirs, bin, targetDir)
	}
	plain := filepath.Join(bin, "plain")
	if err := os.WriteFile(plain, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(plain) failed: %v", err)
	}
	dirs = executableDirsFor(plain)
	if len(dirs) != 1 || dirs[0] != bin {
		t.Errorf("executableDirsFor(%q) = %q, want [%q]", plain, dirs, bin)
	}
}

// TestInstalledLibDir checks the installed prefix layout:
// <prefix>/bin/../lib/python3.15 is found when it exists and ignored when
// absent.
func TestInstalledLibDir(t *testing.T) {
	prefix := t.TempDir()
	bin := filepath.Join(prefix, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatalf("MkdirAll(bin) failed: %v", err)
	}
	lib := filepath.Join(prefix, "lib", "python3.15")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatalf("MkdirAll(lib) failed: %v", err)
	}
	got := installedLibDir(bin)
	want, err := filepath.Abs(lib)
	if err != nil {
		t.Fatalf("Abs failed: %v", err)
	}
	if got != want {
		t.Errorf("installedLibDir(%q) = %q, want %q", bin, got, want)
	}

	empty := t.TempDir()
	if got := installedLibDir(filepath.Join(empty, "bin")); got != "" {
		t.Errorf("installedLibDir on a prefix without lib/python3.15 = %q, want empty", got)
	}
}

// TestDefaultContextOptsSysPathOrder checks the ordered sys.path contract:
// core paths, PYTHONPATH entries, the carried Lib, the aux paths and the user
// site-packages directory last.
func TestDefaultContextOptsSysPathOrder(t *testing.T) {
	lib := t.TempDir()
	t.Setenv(CarriedLibEnv, lib)
	t.Setenv(PythonPathEnv, string(filepath.ListSeparator)+"/gp93/one"+string(filepath.ListSeparator)+string(filepath.ListSeparator)+"/gp93/two")

	opts := DefaultContextOpts()

	var wantPrefix []string
	wantPrefix = append(wantPrefix, DefaultCoreSysPaths...)
	wantPrefix = append(wantPrefix, "/gp93/one", "/gp93/two")
	if abs, err := filepath.Abs(lib); err == nil {
		wantPrefix = append(wantPrefix, abs)
	}
	for _, entry := range DefaultAuxSysPaths {
		dup := false
		for _, existing := range wantPrefix {
			if existing == entry {
				dup = true
				break
			}
		}
		if !dup {
			wantPrefix = append(wantPrefix, entry)
		}
	}
	if len(opts.SysPaths) < len(wantPrefix) {
		t.Fatalf("SysPaths = %q, want at least the prefix %q", opts.SysPaths, wantPrefix)
	}
	for i, want := range wantPrefix {
		if opts.SysPaths[i] != want {
			t.Errorf("SysPaths[%d] = %q, want %q (full %q)", i, opts.SysPaths[i], want, opts.SysPaths)
		}
	}
}

// TestDefaultContextOptsForScriptKeepsScriptDir checks that script mode keeps
// the absolute script directory in sys.path[0] while the carried Lib still
// appears later in sys.path.
func TestDefaultContextOptsForScriptKeepsScriptDir(t *testing.T) {
	lib := t.TempDir()
	t.Setenv(CarriedLibEnv, lib)
	t.Setenv(PythonPathEnv, "")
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
		t.Fatalf("script SysPaths[0] = %q, want %q", opts.SysPaths, sub)
	}
	absLib, err := filepath.Abs(lib)
	if err != nil {
		t.Fatalf("Abs failed: %v", err)
	}
	found := false
	for _, entry := range opts.SysPaths[1:] {
		if entry == absLib {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("script sys.path %q does not contain the carried Lib %q", opts.SysPaths, absLib)
	}
}

// BenchmarkFindCarriedLib measures the filesystem search performed by the
// carried Lib discovery on each DefaultContextOpts call.
func BenchmarkFindCarriedLib(b *testing.B) {
	b.Setenv(CarriedLibEnv, "")
	b.Setenv(PythonPathEnv, "")
	for i := 0; i < b.N; i++ {
		_ = FindCarriedLib()
	}
}
