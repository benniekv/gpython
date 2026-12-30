// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the root gpython embed package: embed.go carries the single
// //go:embed all:Lib directive, LibFS holds the whole carried tree (including
// Lib/test, Lib/MANIFEST.md and dot and underscore files), and the embedded
// file count and byte total equal the tree on disk.
package gpython_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython"
)

// TestEmbedDirectiveIsSingleAllLib checks that embed.go has exactly one
// //go:embed line and that it is "//go:embed all:Lib", immediately above the
// LibFS declaration.
func TestEmbedDirectiveIsSingleAllLib(t *testing.T) {
	src, err := os.ReadFile("embed.go")
	if err != nil {
		t.Fatalf("ReadFile(embed.go) failed: %v", err)
	}
	var patterns []string
	for _, line := range strings.Split(string(src), "\n") {
		if strings.HasPrefix(line, "//go:embed ") {
			patterns = append(patterns, strings.TrimPrefix(line, "//go:embed "))
		}
	}
	if len(patterns) != 1 || patterns[0] != "all:Lib" {
		t.Fatalf("embed.go patterns = %q, want the single pattern all:Lib", patterns)
	}
	if !strings.Contains(string(src), "//\n//go:embed all:Lib\nvar LibFS embed.FS\n") {
		t.Error("embed.go does not place the directive directly above var LibFS embed.FS")
	}
}

// TestLibFSContainsWholeCarriedTree checks that the all:Lib directive embeds
// the dot and underscore files, Lib/test and Lib/MANIFEST.md, and that the
// embedded file count and byte total equal the Lib/ tree on disk.
func TestLibFSContainsWholeCarriedTree(t *testing.T) {
	pyio, err := gpython.LibFS.ReadFile("Lib/_pyio.py")
	if err != nil {
		t.Fatalf("LibFS.ReadFile(Lib/_pyio.py) failed: %v", err)
	}
	if len(pyio) != 96790 {
		t.Errorf("Lib/_pyio.py size = %d, want 96790", len(pyio))
	}
	for _, present := range []string{
		"Lib/encodings/__init__.py",
		"Lib/__future__.py",
		"Lib/test/test_math.py",
		"Lib/test/.ruff.toml",
		"Lib/MANIFEST.md",
	} {
		if _, err := gpython.LibFS.Open(present); err != nil {
			t.Errorf("LibFS.Open(%s) failed: %v (all:Lib must include it)", present, err)
		}
	}

	embeddedFiles, embeddedBytes := 0, int64(0)
	if err := fs.WalkDir(gpython.LibFS, "Lib", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		embeddedFiles++
		embeddedBytes += info.Size()
		return nil
	}); err != nil {
		t.Fatalf("WalkDir(LibFS) failed: %v", err)
	}

	diskFiles, diskBytes := 0, int64(0)
	if err := filepath.WalkDir("Lib", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		diskFiles++
		diskBytes += info.Size()
		return nil
	}); err != nil {
		t.Fatalf("WalkDir(Lib) failed: %v", err)
	}
	if embeddedFiles != diskFiles {
		t.Errorf("embedded files = %d, Lib/ on disk has %d", embeddedFiles, diskFiles)
	}
	if embeddedBytes != diskBytes {
		t.Errorf("embedded bytes = %d, Lib/ on disk has %d", embeddedBytes, diskBytes)
	}
}
