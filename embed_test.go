// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the root gpython embed package: the generated pattern list is in
// sync with Lib/ top-level entries, LibFS carries the expected files and byte
// total, underscore and package files are present, and Lib/test and
// MANIFEST.md are absent.

package gpython_test

import (
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/go-python/gpython"
)

// TestEmbedPatternsMatchLibTree checks that embed.go's //go:embed directive
// list is exactly the top-level entries of Lib/ minus test and MANIFEST.md.
func TestEmbedPatternsMatchLibTree(t *testing.T) {
	src, err := os.ReadFile("embed.go")
	if err != nil {
		t.Fatalf("ReadFile(embed.go) failed: %v", err)
	}
	var gotPatterns []string
	for _, line := range strings.Split(string(src), "\n") {
		if !strings.HasPrefix(line, "//go:embed ") {
			continue
		}
		pattern := strings.TrimPrefix(line, "//go:embed ")
		if !strings.HasPrefix(pattern, "all:Lib/") {
			t.Fatalf("pattern %q is not of the form all:Lib/<entry>", pattern)
		}
		gotPatterns = append(gotPatterns, strings.TrimPrefix(pattern, "all:Lib/"))
	}

	entries, err := os.ReadDir("Lib")
	if err != nil {
		t.Fatalf("ReadDir(Lib) failed: %v", err)
	}
	var wantPatterns []string
	for _, entry := range entries {
		name := entry.Name()
		if name == "test" || name == "MANIFEST.md" {
			continue
		}
		wantPatterns = append(wantPatterns, name)
	}
	if len(wantPatterns) != 180 {
		t.Fatalf("Lib/ has %d embeddable top-level entries, want 180", len(wantPatterns))
	}
	if !reflect.DeepEqual(gotPatterns, wantPatterns) {
		t.Fatalf("embed.go patterns are out of sync with Lib/:\ngot  %v\nwant %v", gotPatterns, wantPatterns)
	}
}

// TestLibFSContainsCarriedSelection checks the embedded file count and total
// byte size, that underscore and package files are embedded, and that the
// test suite and manifest are excluded.
func TestLibFSContainsCarriedSelection(t *testing.T) {
	pyio, err := gpython.LibFS.ReadFile("Lib/_pyio.py")
	if err != nil {
		t.Fatalf("LibFS.ReadFile(Lib/_pyio.py) failed: %v", err)
	}
	if len(pyio) != 96790 {
		t.Errorf("Lib/_pyio.py size = %d, want 96790", len(pyio))
	}
	if _, err := gpython.LibFS.ReadFile("Lib/encodings/__init__.py"); err != nil {
		t.Errorf("LibFS.ReadFile(Lib/encodings/__init__.py) failed: %v", err)
	}
	for _, absent := range []string{
		"Lib/test",
		"Lib/test/test_math.py",
		"Lib/MANIFEST.md",
	} {
		if _, err := gpython.LibFS.Open(absent); err == nil {
			t.Errorf("LibFS contains %s, want it excluded", absent)
		} else if !strings.Contains(err.Error(), fs.ErrNotExist.Error()) {
			t.Errorf("LibFS.Open(%s) error = %v, want ErrNotExist", absent, err)
		}
	}

	files, totalBytes := 0, int64(0)
	walkErr := fs.WalkDir(gpython.LibFS, "Lib", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		totalBytes += info.Size()
		return nil
	})
	if walkErr != nil {
		t.Fatalf("WalkDir(LibFS) failed: %v", walkErr)
	}
	if files != 789 {
		t.Errorf("embedded files = %d, want 789", files)
	}
	if totalBytes != 15515939 {
		t.Errorf("embedded bytes = %d, want 15515939", totalBytes)
	}
}
