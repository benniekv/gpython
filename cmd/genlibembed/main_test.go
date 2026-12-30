// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the genlibembed generator: rendering is deterministic and
// gofmt-clean with one all:Lib directive, a missing or non-directory Lib path
// is reported, and the committed embed.go matches a fresh generation.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckLibDir checks that a missing path and a file path are reported and
// that a directory is accepted.
func TestCheckLibDir(t *testing.T) {
	dir := t.TempDir()
	if err := checkLibDir(dir); err != nil {
		t.Errorf("checkLibDir(dir) = %v, want nil", err)
	}
	if err := checkLibDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("checkLibDir(missing) = nil, want an error")
	}
	file := filepath.Join(dir, "Lib")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if err := checkLibDir(file); err == nil {
		t.Error("checkLibDir(file) = nil, want a not-a-directory error")
	}
}

// TestRenderEmbedFileSingleDirective checks that the rendered embed.go has
// exactly one //go:embed line, the all:Lib pattern directly above the LibFS
// declaration, and is deterministic.
func TestRenderEmbedFileSingleDirective(t *testing.T) {
	first, err := renderEmbedFile()
	if err != nil {
		t.Fatalf("renderEmbedFile failed: %v", err)
	}
	second, err := renderEmbedFile()
	if err != nil {
		t.Fatalf("renderEmbedFile second call failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("renderEmbedFile is not deterministic")
	}
	text := string(first)
	want := "//\n//go:embed " + embedPattern + "\nvar LibFS embed.FS\n"
	if !strings.Contains(text, want) {
		t.Errorf("rendered embed.go does not contain %q:\n%s", want, text)
	}
	if n := strings.Count(text, "\n//go:embed "); n != 1 {
		t.Errorf("rendered embed.go has %d //go:embed directive lines, want 1:\n%s", n, text)
	}
	for _, wantLine := range []string{
		"package gpython\n",
		"import \"embed\"\n",
	} {
		if !strings.Contains(text, wantLine) {
			t.Errorf("rendered embed.go does not contain %q", wantLine)
		}
	}
}

// TestCommittedEmbedMatchesGenerator checks that embed.go is the exact
// deterministic output of the generator for the current Lib/ tree.
func TestCommittedEmbedMatchesGenerator(t *testing.T) {
	if err := checkLibDir(filepath.Join("..", "..", "Lib")); err != nil {
		t.Fatalf("checkLibDir(Lib) failed: %v", err)
	}
	got, err := renderEmbedFile()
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
