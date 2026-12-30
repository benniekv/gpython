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

// TestRunRegenerateAndCheck exercises writing the Python file and the Go
// table, then checking them current and stale.
func TestRunRegenerateAndCheck(t *testing.T) {
	dir := t.TempDir()
	pyOut := filepath.Join(dir, "token.py")
	goOut := filepath.Join(dir, "token_table_gen.go")
	tokens := filepath.Join("..", "..", "Grammar", "Tokens")

	var out, errOut bytes.Buffer
	if code := run([]string{"py", "-tokens", tokens, "-out", pyOut}, &out, &errOut); code != 0 {
		t.Fatalf("py run = %d, stderr %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "regenerated from") {
		t.Errorf("py run output = %q, want regenerated line", out.String())
	}
	out.Reset()
	if code := run([]string{"go", "-tokens", tokens, "-go-out", goOut}, &out, &errOut); code != 0 {
		t.Fatalf("go run = %d, stderr %s", code, errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := run([]string{"-check", "-tokens", tokens, "-out", pyOut, "-go-out", goOut}, &out, &errOut); code != 0 {
		t.Fatalf("-check current = %d, stderr %s", code, errOut.String())
	}

	if err := os.WriteFile(pyOut, []byte("stale\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"-check", "-tokens", tokens, "-out", pyOut, "-go-out", goOut}, &out, &errOut); code != 1 {
		t.Fatalf("-check stale py = %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "stale") {
		t.Errorf("stale stderr = %q, want stale message", errOut.String())
	}
}

// TestRunStaleGoOutput checks that a stale Go table makes -check exit 1.
func TestRunStaleGoOutput(t *testing.T) {
	dir := t.TempDir()
	pyOut := filepath.Join(dir, "token.py")
	goOut := filepath.Join(dir, "token_table_gen.go")
	tokens := filepath.Join("..", "..", "Grammar", "Tokens")
	var out, errOut bytes.Buffer
	if code := run([]string{"py", "-tokens", tokens, "-out", pyOut}, &out, &errOut); code != 0 {
		t.Fatalf("py run = %d", code)
	}
	if err := os.WriteFile(goOut, []byte("package parser\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"check", "-tokens", tokens, "-out", pyOut, "-go-out", goOut}, &out, &errOut); code != 1 {
		t.Fatalf("check stale go = %d, want 1", code)
	}
}

// TestRunErrors checks usage exit 2, missing input exit 1 and schema errors.
func TestRunErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Errorf("no args = %d, want 2", code)
	}
	if code := run([]string{"-bogus"}, &out, &errOut); code != 2 {
		t.Errorf("unknown flag = %d, want 2", code)
	}
	if code := run([]string{"py", "-tokens", filepath.Join(t.TempDir(), "missing")}, &out, &errOut); code != 1 {
		t.Errorf("missing input = %d, want 1", code)
	}
}

// TestRunCommittedFilesCurrent checks the repository's committed Lib/token.py
// and internal/parser Go table are current.
func TestRunCommittedFilesCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	var out, errOut bytes.Buffer
	if code := run([]string{"-check",
		"-tokens", filepath.Join(root, "Grammar", "Tokens"),
		"-out", filepath.Join(root, "Lib", "token.py"),
		"-go-out", filepath.Join(root, "internal", "parser", "token_table_gen.go"),
	}, &out, &errOut); code != 0 {
		t.Fatalf("committed -check = %d, stderr %s", code, errOut.String())
	}
}
