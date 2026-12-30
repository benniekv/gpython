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

// TestDumpMatchesGolden runs the CLI dump on the carried python.gram and
// compares its stdout with the CPython pegen golden.
func TestDumpMatchesGolden(t *testing.T) {
	want, err := os.ReadFile("../../internal/pegen/testdata/clean_grammar.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"dump", "../../Grammar/python.gram", "../../Grammar/Tokens"},
		{"-dump", "../../Grammar/python.gram", "../../Grammar/Tokens"},
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 0 {
			t.Fatalf("run(%v) exit %d, stderr: %s", args, code, errOut.String())
		}
		if out.String() != string(want) {
			t.Fatalf("run(%v) output differs: got %d bytes, want %d bytes", args, out.Len(), len(want))
		}
	}
}

// TestDumpMetagrammar runs the CLI on the carried metagrammar without a
// Tokens file.
func TestDumpMetagrammar(t *testing.T) {
	want, err := os.ReadFile("../../internal/pegen/testdata/clean_metagrammar.txt")
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"dump", "../../Grammar/metagrammar.gram", "../../Grammar/Tokens"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, errOut.String())
	}
	if out.String() != string(want) {
		t.Fatalf("metagrammar output differs")
	}
}

// TestCPythonBackendsAreNotPartOfThePort checks that the c and python targets
// report that CPython's backends are not part of the Go port and exit 1. The
// Go backend is the generate subcommand.
func TestCPythonBackendsAreNotPartOfThePort(t *testing.T) {
	for _, cmd := range []string{"c", "python"} {
		var out, errOut bytes.Buffer
		if code := run([]string{cmd}, &out, &errOut); code != 1 {
			t.Errorf("run(%q) exit %d, want 1", cmd, code)
		}
		if !strings.Contains(errOut.String(), "not part of the Go port") {
			t.Errorf("run(%q) stderr %q does not say the backend is not part of the Go port", cmd, errOut.String())
		}
	}
}

// TestGenerateWithoutGrammarIsUsageError checks that generate with no grammar
// argument is a usage error and exits 2.
func TestGenerateWithoutGrammarIsUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"generate"}, &out, &errOut); code != 2 {
		t.Errorf("run(generate) exit %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "usage: pegen generate") {
		t.Errorf("run(generate) stderr = %q", errOut.String())
	}
}

// TestUsageAndHelp checks the exit codes and output of the argument handling.
func TestUsageAndHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Errorf("run(nil) exit %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "usage: pegen dump") {
		t.Errorf("run(nil) stderr = %q", errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"help"}, &out, &errOut); code != 0 {
		t.Errorf("run(help) exit %d, want 0", code)
	}
	if !strings.Contains(out.String(), "usage: pegen dump") {
		t.Errorf("run(help) stdout = %q", out.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"dump"}, &out, &errOut); code != 2 {
		t.Errorf("run(dump) exit %d, want 2", code)
	}
}

// TestDumpErrors checks that a malformed grammar and a missing file exit 1
// with the error on stderr.
func TestDumpErrors(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.gram")
	if err := os.WriteFile(bad, []byte("start:\n    | a\n    |\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"dump", bad}, &out, &errOut); code != 1 {
		t.Fatalf("malformed dump exit %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "3:6:") {
		t.Fatalf("malformed grammar stderr = %q, want line and column 3:6", errOut.String())
	}
	errOut.Reset()
	out.Reset()
	if code := run([]string{"dump", filepath.Join(dir, "missing.gram")}, &out, &errOut); code != 1 {
		t.Fatalf("missing file exit %d, want 1", code)
	}
	if errOut.Len() == 0 {
		t.Fatal("missing file produced no stderr output")
	}
}
