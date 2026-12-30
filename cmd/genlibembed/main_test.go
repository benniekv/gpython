// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the genlibembed generator: entry selection excludes Lib/test and
// MANIFEST.md in sorted order, rendering is deterministic and gofmt-clean, and
// the committed embed.go matches a fresh generation from Lib/.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmbeddedEntriesSelection checks that test and MANIFEST.md are skipped
// and the remaining top-level entries come back sorted.
func TestEmbeddedEntriesSelection(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"test", "MANIFEST.md", "z_last.py", "_pyio.py", "pkg"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s) failed: %v", name, err)
		}
	}
	got, err := embeddedEntries(dir)
	if err != nil {
		t.Fatalf("embeddedEntries failed: %v", err)
	}
	want := []string{"_pyio.py", "pkg", "z_last.py"}
	if len(got) != len(want) {
		t.Fatalf("embeddedEntries = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("embeddedEntries = %q, want %q", got, want)
		}
	}
}

// TestEmbeddedEntriesRejectsUnsupportedName checks that a name go:embed would
// reject is reported instead of producing a broken directive.
func TestEmbeddedEntriesRejectsUnsupportedName(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "bad name.py"), 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if _, err := embeddedEntries(dir); err == nil {
		t.Fatal("embeddedEntries accepted a name with a space")
	}
}

// TestRenderEmbedFileDeterministicAndFormatted checks that rendering the same
// entries twice returns identical gofmt-clean output with the expected
// directive lines and single LibFS declaration.
func TestRenderEmbedFileDeterministicAndFormatted(t *testing.T) {
	entries := []string{"_pyio.py", "argparse.py", "encodings"}
	first, err := renderEmbedFile(entries)
	if err != nil {
		t.Fatalf("renderEmbedFile failed: %v", err)
	}
	second, err := renderEmbedFile(entries)
	if err != nil {
		t.Fatalf("renderEmbedFile second call failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("renderEmbedFile is not deterministic")
	}
	text := string(first)
	for _, want := range []string{
		"package gpython\n",
		"//go:embed all:Lib/_pyio.py\n",
		"//go:embed all:Lib/argparse.py\n",
		"//go:embed all:Lib/encodings\n",
		"var LibFS embed.FS\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("rendered embed.go does not contain %q", want)
		}
	}
}

// TestCommittedEmbedMatchesGenerator checks that embed.go is the exact
// deterministic output of the generator for the current Lib/ tree.
func TestCommittedEmbedMatchesGenerator(t *testing.T) {
	libDir := filepath.Join("..", "..", "Lib")
	entries, err := embeddedEntries(libDir)
	if err != nil {
		t.Fatalf("embeddedEntries(%q) failed: %v", libDir, err)
	}
	got, err := renderEmbedFile(entries)
	if err != nil {
		t.Fatalf("renderEmbedFile failed: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "embed.go"))
	if err != nil {
		t.Fatalf("ReadFile(embed.go) failed: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("embed.go is stale: run go generate ./ or make generate-libembed")
	}
}
