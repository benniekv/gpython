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

// TestRunFixtureWriteAndCheck exercises writing the three generated files from
// the fixture, determinism across two runs, -check current, stale and error
// exit codes.
func TestRunFixtureWriteAndCheck(t *testing.T) {
	dir := t.TempDir()
	firstDir := filepath.Join(dir, "first")
	secondDir := filepath.Join(dir, "second")
	for _, out := range []string{firstDir, secondDir} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{"-data", "testdata/ucd", "-out", out}, &stdout, &stderr); code != 0 {
			t.Fatalf("write run = %d, stderr %s", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "unicodedata 17.0.0:") {
			t.Errorf("summary missing from stdout: %q", stdout.String())
		}
	}
	for _, name := range []string{databaseFile, typeFile, nameFile} {
		a, err := os.ReadFile(filepath.Join(firstDir, name))
		if err != nil {
			t.Fatalf("ReadFile first %s: %v", name, err)
		}
		b, err := os.ReadFile(filepath.Join(secondDir, name))
		if err != nil {
			t.Fatalf("ReadFile second %s: %v", name, err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%s differs between two runs", name)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-data", "testdata/ucd", "-out", firstDir, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check current = %d, stderr %s", code, stderr.String())
	}
	if err := os.WriteFile(filepath.Join(firstDir, nameFile), []byte("// stale\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-data", "testdata/ucd", "-out", firstDir, "-check"}, &stdout, &stderr); code != 1 {
		t.Fatalf("check stale = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "stale") {
		t.Errorf("stale stderr = %q", stderr.String())
	}
}

// TestRunErrors checks the missing -data, missing directory and extra-arg
// exit codes.
func TestRunErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 1 {
		t.Errorf("no -data = %d, want 1", code)
	}
	if code := run([]string{"-data", filepath.Join(t.TempDir(), "missing")}, &stdout, &stderr); code != 1 {
		t.Errorf("missing data dir = %d, want 1", code)
	}
	if code := run([]string{"-data", "testdata/ucd", "extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("extra arg = %d, want 2", code)
	}
}
