// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestScanLib detects top-level .py modules and .py-bearing packages, skips
// ignored entries and directories without Python files.
func TestScanLib(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{
		"mod.py",
		"pkg/__init__.py",
		"empty/readme.txt",
		"test/test_x.py",
		"__pycache__/x.py",
		"idlelib/idle.py",
		"idlelib/idle_test/x.py",
	} {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("MkdirAll failed: %v", err)
		}
		if err := os.WriteFile(p, []byte("x = 1\n"), 0o644); err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}
	}
	got, err := scanLib(dir)
	if err != nil {
		t.Fatalf("scanLib failed: %v", err)
	}
	want := map[string]bool{"mod": true, "pkg": true, "idlelib": true}
	if len(got) != len(want) {
		t.Fatalf("scanLib = %v, want %v", got, want)
	}
	for name := range want {
		if !got[name] {
			t.Errorf("scanLib missing %q", name)
		}
	}
}

// TestSanityRejectsTestModules checks the CPython test-module rule.
func TestSanityRejectsTestModules(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mytestmod.py"), []byte("x=1\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if _, err := buildModuleNames(dir); err == nil {
		t.Fatal("buildModuleNames accepted a module containing 'test'")
	}
}

// TestBuildModuleNamesIncludesGoModules checks the Go-provided modules are
// unioned with Lib/ and sorted, and the ignore rules remove ignored names.
func TestBuildModuleNamesIncludesGoModules(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"zzmod.py", "doctest.py", "unittest.py", "test/t.py", "xxlimited/x.py"} {
		p := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("MkdirAll failed: %v", err)
		}
		if err := os.WriteFile(p, []byte("x=1\n"), 0o644); err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}
	}
	names, err := buildModuleNames(dir)
	if err != nil {
		t.Fatalf("buildModuleNames failed: %v", err)
	}
	set := make(map[string]bool)
	for i, n := range names {
		set[n] = true
		if i > 0 && names[i-1] >= n {
			t.Errorf("names not sorted at %q then %q", names[i-1], n)
		}
	}
	for _, want := range []string{"zzmod", "doctest", "unittest", "sys", "builtins", "importlib"} {
		if !set[want] {
			t.Errorf("module list missing %q", want)
		}
	}
	for _, bad := range []string{"test", "xxlimited", "__pycache__", "idlelib.idle_test"} {
		if set[bad] {
			t.Errorf("module list contains ignored %q", bad)
		}
	}
}

// TestMakeGoDeterministic checks deterministic gofmt-clean output.
func TestMakeGoDeterministic(t *testing.T) {
	names := []string{"abc", "sys"}
	first, err := makeGo(names, "sys")
	if err != nil {
		t.Fatalf("makeGo failed: %v", err)
	}
	second, err := makeGo(names, "sys")
	if err != nil {
		t.Fatalf("makeGo second failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("makeGo is not deterministic")
	}
	text := string(first)
	for _, want := range []string{"package sys", "var StdlibModuleNames = []string{", `"abc"`, `"sys"`, "const StdlibModuleCount = 2"} {
		if !strings.Contains(text, want) {
			t.Errorf("makeGo output missing %q", want)
		}
	}
}

// TestRunCheckAndWrite exercises writing, current check, stale check and
// missing Lib exit codes.
func TestRunCheckAndWrite(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "Lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(lib, "sample.py"), []byte("x=1\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	out := filepath.Join(dir, "names_gen.go")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-lib", lib, "-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("write run = %d, stderr %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-lib", lib, "-out", out, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check current = %d, stderr %s", code, stderr.String())
	}
	if err := os.WriteFile(out, []byte("package sys\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-lib", lib, "-out", out, "-check"}, &stdout, &stderr); code != 1 {
		t.Errorf("check stale = %d, want 1", code)
	}
	if code := run([]string{"-lib", filepath.Join(dir, "missing")}, &stdout, &stderr); code != 1 {
		t.Errorf("missing lib = %d, want 1", code)
	}
	if code := run([]string{"extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("extra arg = %d, want 2", code)
	}
}

// TestCommittedCurrent checks the committed Go table is current against the
// carried Lib/ tree.
func TestCommittedCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	var stdout, stderr bytes.Buffer
	if code := run([]string{
		"-lib", filepath.Join(root, "Lib"),
		"-out", filepath.Join(root, "internal", "stdlib", "sys", "stdlib_module_names_gen.go"),
		"-check",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("committed check = %d, stderr %s", code, stderr.String())
	}
}
