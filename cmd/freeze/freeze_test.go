// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sampleAppOutput is the exact output of testdata/sampleapp/main.py when
// frozen and run with no on-disk Lib tree or Python interpreter.
const sampleAppOutput = "frozen: True\n" +
	"file: /app/main.py\n" +
	"name: __main__\n" +
	"path: ['/app', '/lib/python3.15']\n" +
	"greet: hello world\n" +
	"helper: from helper\n" +
	"colorsys file: /lib/python3.15/colorsys.py\n" +
	"colorsys hsv: (0.0, 1.0, 1.0)\n"

// cleanFrozenEnv returns the current environment without GPYTHON_LIB or
// PYTHONPATH so a frozen binary cannot reach an on-disk Lib tree.
func cleanFrozenEnv(t *testing.T) []string {
	t.Helper()
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "GPYTHON_LIB=") || strings.HasPrefix(entry, "PYTHONPATH=") {
			continue
		}
		env = append(env, entry)
	}
	return env
}

// runFrozen runs a frozen binary from a fresh empty scratch directory with
// GPYTHON_LIB and PYTHONPATH unset.
func runFrozen(t *testing.T, binary string) string {
	t.Helper()
	scratch := t.TempDir()
	cmd := exec.Command(binary)
	cmd.Dir = scratch
	cmd.Env = cleanFrozenEnv(t)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", binary, err, output)
	}
	return string(output)
}

// TestFreezeEndToEnd freezes the sample application, builds it with go build,
// and runs the binary from an empty scratch directory with no Lib and no
// Python, checking sys.frozen, the virtual __file__ and the output.
func TestFreezeEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping go build end-to-end test in -short mode")
	}
	repo := repoRootForTest(t)
	out := filepath.Join(t.TempDir(), "sampleapp")
	res, err := freezeApp(freezeOptions{
		Script:      "testdata/sampleapp/main.py",
		Output:      out,
		GpythonRoot: repo,
	})
	if err != nil {
		t.Fatalf("freezeApp failed: %v", err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("output binary %s missing: %v", out, err)
	}
	if len(res.Closure.AppFiles) != 3 {
		t.Errorf("AppFiles = %v, want 3 files", testModuleRels(res.Closure.AppFiles))
	}
	for _, rel := range []string{"main.py", "mypkg/__init__.py", "mypkg/helper.py"} {
		if !testHasRel(res.Closure.AppFiles, rel) {
			t.Errorf("AppFiles missing %s; got %v", rel, testModuleRels(res.Closure.AppFiles))
		}
	}
	if len(res.Closure.LibFiles) != 1 || res.Closure.LibFiles[0].Rel != "colorsys.py" {
		t.Errorf("LibFiles = %v, want just colorsys.py", testModuleRels(res.Closure.LibFiles))
	}
	got := runFrozen(t, out)
	if got != sampleAppOutput {
		t.Errorf("frozen program output:\n%s\nwant:\n%s", got, sampleAppOutput)
	}
}

// TestFreezeMinimalSmallerAndOmitsLibFS compares the default and -minimal
// binaries: the minimal one is smaller, does not carry the gpython.LibFS
// symbol, and still runs from a scratch directory via CLI flags.
func TestFreezeMinimalSmallerAndOmitsLibFS(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping go build minimal-size test in -short mode")
	}
	repo := repoRootForTest(t)
	dir := t.TempDir()
	defOut := filepath.Join(dir, "sample-default")
	if _, err := freezeApp(freezeOptions{
		Script:      "testdata/sampleapp/main.py",
		Output:      defOut,
		GpythonRoot: repo,
	}); err != nil {
		t.Fatalf("freezeApp default failed: %v", err)
	}

	minOut := filepath.Join(dir, "sample-minimal")
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-minimal", "-keep", "-gpython-root", repo, "-o", minOut,
		"testdata/sampleapp/main.py",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("freeze -minimal = %d, stderr %s", code, stderr.String())
	}
	var stagingDir string
	for _, line := range strings.Split(stdout.String(), "\n") {
		if strings.HasPrefix(line, "kept staging directory ") {
			stagingDir = strings.TrimPrefix(line, "kept staging directory ")
		}
	}
	if stagingDir == "" {
		t.Fatalf("freeze -keep output did not name the staging directory:\n%s", stdout.String())
	}
	t.Cleanup(func() { _ = os.RemoveAll(stagingDir) })
	mainGo, err := os.ReadFile(filepath.Join(stagingDir, "main.go"))
	if err != nil {
		t.Fatalf("ReadFile(staged main.go) failed: %v", err)
	}
	if strings.Contains(string(mainGo), `gpython "github.com/go-python/gpython"`) {
		t.Error("minimal staged main.go imports the root gpython LibFS package")
	}
	if !strings.Contains(string(mainGo), "fs.Sub(libFS, \"lib\")") {
		t.Error("minimal staged main.go does not mount the embedded lib closure")
	}

	defInfo, err := os.Stat(defOut)
	if err != nil {
		t.Fatalf("Stat(default) failed: %v", err)
	}
	minInfo, err := os.Stat(minOut)
	if err != nil {
		t.Fatalf("Stat(minimal) failed: %v", err)
	}
	t.Logf("binary sizes: default=%d minimal=%d", defInfo.Size(), minInfo.Size())
	if minInfo.Size() >= defInfo.Size() {
		t.Errorf("minimal binary %d bytes is not smaller than default %d bytes", minInfo.Size(), defInfo.Size())
	}
	if binaryHasSymbol(t, defOut, "github.com/go-python/gpython.LibFS") != true {
		t.Error("default binary does not carry the gpython.LibFS symbol")
	}
	if binaryHasSymbol(t, minOut, "github.com/go-python/gpython.LibFS") {
		t.Error("minimal binary carries the gpython.LibFS symbol")
	}
	if got := runFrozen(t, minOut); got != sampleAppOutput {
		t.Errorf("minimal frozen program output:\n%s\nwant:\n%s", got, sampleAppOutput)
	}
}

// binaryHasSymbol reports whether go tool nm lists a symbol containing name.
func binaryHasSymbol(t *testing.T, binary, name string) bool {
	t.Helper()
	cmd := exec.Command("go", "tool", "nm", binary)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go tool nm %s failed: %v\n%s", binary, err, output)
	}
	return strings.Contains(string(output), name)
}

// TestFreezeDeterminism freezes the same sample twice, compares the staged
// generated and collected files byte for byte, and checks that running a
// frozen binary twice gives identical output.
func TestFreezeDeterminism(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping go build determinism test in -short mode")
	}
	repo := repoRootForTest(t)
	var results []*freezeResult
	for i := 0; i < 2; i++ {
		out := filepath.Join(t.TempDir(), "sampleapp")
		res, err := freezeApp(freezeOptions{
			Script:      "testdata/sampleapp/main.py",
			Output:      out,
			GpythonRoot: repo,
			Keep:        true,
		})
		if err != nil {
			t.Fatalf("freezeApp run %d failed: %v", i, err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(res.StagingDir) })
		results = append(results, res)
	}
	first := snapshotStaging(t, results[0].StagingDir)
	second := snapshotStaging(t, results[1].StagingDir)
	if !reflect.DeepEqual(first, second) {
		t.Errorf("two freezes produced different staged files:\nfirst: %#v\nsecond: %#v", first, second)
	}
	run1 := runFrozen(t, results[0].Output)
	run2 := runFrozen(t, results[0].Output)
	if run1 != run2 {
		t.Errorf("frozen binary output differs between runs:\nfirst:\n%s\nsecond:\n%s", run1, run2)
	}
	if run1 != sampleAppOutput {
		t.Errorf("frozen binary output:\n%s\nwant:\n%s", run1, sampleAppOutput)
	}
}

// TestFreezeKeepStagingOnBuildFailure checks that a go build failure reports
// the compiler output and keeps the staging directory when -keep is set.
func TestFreezeKeepStagingOnBuildFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping go build failure test in -short mode")
	}
	fakeRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(fakeRoot, "go.mod"),
		[]byte("module github.com/go-python/gpython\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(fake go.mod) failed: %v", err)
	}
	_, err := freezeApp(freezeOptions{
		Script:      "testdata/sampleapp/main.py",
		Output:      filepath.Join(t.TempDir(), "broken"),
		GpythonRoot: fakeRoot,
		Keep:        true,
	})
	if err == nil {
		t.Fatal("freezeApp succeeded against a fake module root without gpython packages")
	}
	msg := err.Error()
	if !strings.Contains(msg, "go build failed") {
		t.Errorf("error %q does not report the go build failure", msg)
	}
	if !strings.Contains(msg, "github.com/go-python/gpython") {
		t.Errorf("error %q does not include the compiler output mentioning the module", msg)
	}
	const marker = "staging directory kept at "
	idx := strings.LastIndex(msg, marker)
	if idx < 0 {
		t.Fatalf("error %q does not report the kept staging directory", msg)
	}
	stagingDir := strings.TrimSuffix(msg[idx+len(marker):], ")")
	t.Cleanup(func() { _ = os.RemoveAll(stagingDir) })
	if _, statErr := os.Stat(filepath.Join(stagingDir, "go.mod")); statErr != nil {
		t.Errorf("kept staging directory %s is missing go.mod: %v", stagingDir, statErr)
	}
}

// TestParseOptions checks flag parsing, repeatable -m/-x, positional extra
// modules and usage errors without running a build.
func TestParseOptions(t *testing.T) {
	var stderr bytes.Buffer
	opts, err := parseOptions([]string{
		"-o", "out", "-m", "a", "-m", "b", "-x", "c", "-x", "d",
		"-minimal", "-keep", "-gpython-root", "/repo", "script.py", "extra1", "extra2",
	}, &stderr)
	if err != nil {
		t.Fatalf("parseOptions failed: %v", err)
	}
	want := freezeOptions{
		Script:      "script.py",
		Output:      "out",
		Modules:     []string{"a", "b", "extra1", "extra2"},
		Exclude:     []string{"c", "d"},
		Minimal:     true,
		Keep:        true,
		GpythonRoot: "/repo",
	}
	if !reflect.DeepEqual(opts, want) {
		t.Errorf("parseOptions = %+v, want %+v", opts, want)
	}
	opts, err = parseOptions([]string{"script.py", "mod1", "mod2"}, &stderr)
	if err != nil {
		t.Fatalf("parseOptions positional failed: %v", err)
	}
	if opts.Script != "script.py" || !reflect.DeepEqual(opts.Modules, []string{"mod1", "mod2"}) {
		t.Errorf("positional options = %+v", opts)
	}
	if opts.Output != "" || opts.Minimal || opts.Keep || opts.GpythonRoot != "" {
		t.Errorf("default options = %+v", opts)
	}
	for _, args := range [][]string{nil, {"-nope"}, {"-o"}} {
		stderr.Reset()
		if _, err := parseOptions(args, &stderr); err == nil {
			t.Errorf("parseOptions(%v) succeeded, want error", args)
		}
	}
}

// TestRunUsageAndErrors checks the CLI exit statuses for usage errors,
// missing scripts and an invalid gpython root.
func TestRunUsageAndErrors(t *testing.T) {
	repo := repoRootForTest(t)
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Errorf("run(nil) = %d, want 2", code)
	}
	stderr.Reset()
	if code := run([]string{"-nope"}, &stdout, &stderr); code != 2 {
		t.Errorf("run(unknown flag) = %d, want 2", code)
	}
	stderr.Reset()
	if code := run([]string{"-gpython-root", repo, "testdata/sampleapp/missing.py"}, &stdout, &stderr); code != 1 {
		t.Errorf("run(missing script) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "freeze:") {
		t.Errorf("missing script stderr = %q", stderr.String())
	}
	stderr.Reset()
	if code := run([]string{"-gpython-root", t.TempDir(), "testdata/sampleapp/main.py"}, &stdout, &stderr); code != 1 {
		t.Errorf("run(bad root) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "not a gpython repository") {
		t.Errorf("bad root stderr = %q", stderr.String())
	}
}

// TestDefaultOutput checks the output-name derivation from the script name.
func TestDefaultOutput(t *testing.T) {
	for _, tc := range []struct{ script, want string }{
		{"app.py", "app"},
		{"dir/main.py", "main"},
		{"script", "script"},
		{"archive.tar.py", "archive.tar"},
		{".py", "a.out"},
	} {
		if got := defaultOutput(tc.script); got != tc.want {
			t.Errorf("defaultOutput(%q) = %q, want %q", tc.script, got, tc.want)
		}
	}
}

// TestFindGpythonRoot checks explicit roots, validation and cwd discovery.
func TestFindGpythonRoot(t *testing.T) {
	repo := repoRootForTest(t)
	got, err := findGpythonRoot(repo)
	if err != nil {
		t.Fatalf("findGpythonRoot(%q) failed: %v", repo, err)
	}
	if got != repo {
		t.Errorf("findGpythonRoot(%q) = %q", repo, got)
	}
	if _, err := findGpythonRoot(t.TempDir()); err == nil {
		t.Error("findGpythonRoot(non-repository) succeeded, want error")
	}
	got, err = findGpythonRoot("")
	if err != nil {
		t.Fatalf("findGpythonRoot(\"\") failed: %v", err)
	}
	if got != repo {
		t.Errorf("findGpythonRoot(\"\") = %q, want %q", got, repo)
	}
}

// TestDiscoverLibTree checks explicit-root Lib discovery, the GPYTHON_LIB
// override and the embedded LibFS fallback when no on-disk tree is found.
func TestDiscoverLibTree(t *testing.T) {
	repo := repoRootForTest(t)
	dir, fsys, err := discoverLibTree(repo, true)
	if err != nil {
		t.Fatalf("discoverLibTree explicit failed: %v", err)
	}
	if dir != filepath.Join(repo, "Lib") || fsys != nil {
		t.Errorf("explicit discovery = (%q, %v), want %q", dir, fsys, filepath.Join(repo, "Lib"))
	}
	fakeLib := t.TempDir()
	t.Setenv("GPYTHON_LIB", fakeLib)
	dir, fsys, err = discoverLibTree("", false)
	if err != nil {
		t.Fatalf("discoverLibTree GPYTHON_LIB failed: %v", err)
	}
	if dir != fakeLib || fsys != nil {
		t.Errorf("GPYTHON_LIB discovery = (%q, %v), want %q", dir, fsys, fakeLib)
	}
	t.Setenv("GPYTHON_LIB", filepath.Join(t.TempDir(), "missing-lib"))
	dir, fsys, err = discoverLibTree("", false)
	if err != nil {
		t.Fatalf("discoverLibTree embedded failed: %v", err)
	}
	if dir != "" || fsys == nil {
		t.Fatalf("missing Lib discovery = (%q, %v), want embedded FS", dir, fsys)
	}
	if _, err := fs.Stat(fsys, "colorsys.py"); err != nil {
		t.Errorf("embedded LibFS is missing colorsys.py: %v", err)
	}
}
