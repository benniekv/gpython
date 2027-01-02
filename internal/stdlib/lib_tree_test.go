// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdlib_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goProvidedTopLevelModules lists the top-level module names gpython provides
// in Go, so Lib/ must not carry a file or package for them. It matches the
// Go-provided modules table in Lib/MANIFEST.md; update both when a Go module
// is added or a carried Lib entry is removed.
var goProvidedTopLevelModules = []string{
	"abc",
	"array",
	"atexit",
	"binascii",
	"builtins",
	"cmath",
	"errno",
	"fcntl",
	"grp",
	"importlib",
	"marshal",
	"math",
	"mmap",
	"posix",
	"pwd",
	"resource",
	"select",
	"sys",
	"syslog",
	"termios",
	"time",
	"types",
	"_blake2",
	"_datetime",
	"_decimal",
	"_frozen_importlib",
	"_frozen_importlib_external",
	"_hashlib",
	"_hmac",
	"_imp",
	"_locale",
	"_math_integer",
	"_md5",
	"_posixsubprocess",
	"_random",
	"_sha1",
	"_sha2",
	"_sha3",
	"_stat",
	"_statistics",
	"_string",
	"_tokenize",
	"_zoneinfo",
	"unicodedata",
}

// TestLibTreeExclusions enforces the Lib/ carrying rule: Lib/ carries only
// Python stdlib modules that are not Go libraries, and contains no compiled
// Python artefacts.
//
// It fails if Lib/ holds a top-level file or directory for a Go-provided
// module, if Lib/test is missing, if Lib/site-packages appears, or if a
// __pycache__ directory or .pyc file is present anywhere under Lib/. The test
// runs from internal/stdlib, so ../../Lib is the repository's carried tree.
func TestLibTreeExclusions(t *testing.T) {
	libRoot := filepath.Join("..", "..", "Lib")
	if info, err := os.Stat(libRoot); err != nil {
		t.Fatalf("carried Lib tree %s is missing: %v", libRoot, err)
	} else if !info.IsDir() {
		t.Fatalf("carried Lib path %s is not a directory", libRoot)
	}

	for _, name := range goProvidedTopLevelModules {
		for _, rel := range []string{name + ".py", name} {
			path := filepath.Join(libRoot, rel)
			if _, err := os.Lstat(path); err == nil {
				t.Errorf("Lib/%s exists but module %q is Go-provided; remove it from Lib/", rel, name)
			} else if !os.IsNotExist(err) {
				t.Errorf("stat %s failed: %v", path, err)
			}
		}
	}

	if info, err := os.Stat(filepath.Join(libRoot, "test")); err != nil {
		t.Errorf("Lib/test (the carried CPython test suite) is missing: %v", err)
	} else if !info.IsDir() {
		t.Errorf("Lib/test is not a directory")
	}

	if _, err := os.Lstat(filepath.Join(libRoot, "site-packages")); err == nil {
		t.Errorf("Lib/site-packages exists but is excluded from the carried tree")
	} else if !os.IsNotExist(err) {
		t.Errorf("stat Lib/site-packages failed: %v", err)
	}

	err := filepath.WalkDir(libRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "__pycache__" {
			t.Errorf("Lib contains a __pycache__ directory at %s; compiled artefacts are never carried", path)
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".pyc") {
			t.Errorf("Lib contains a .pyc file at %s; compiled artefacts are never carried", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s failed: %v", libRoot, err)
	}
}
