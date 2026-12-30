// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// repoRootForTest returns the absolute repository root from cmd/freeze.
func repoRootForTest(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs(repo root) failed: %v", err)
	}
	return root
}

// writeTestFiles writes files under root, creating parent directories.
func writeTestFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s) failed: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s) failed: %v", path, err)
		}
	}
}

// testModuleRels returns sorted "module=rel" strings for files.
func testModuleRels(files []moduleFile) []string {
	rels := make([]string, 0, len(files))
	for _, f := range files {
		rels = append(rels, f.Module+"="+f.Rel)
	}
	return rels
}

// testHasRel reports whether files contains rel.
func testHasRel(files []moduleFile, rel string) bool {
	for _, f := range files {
		if f.Rel == rel {
			return true
		}
	}
	return false
}

// testExcludedHas reports whether excluded contains module with a reason
// substring.
func testExcludedHas(excluded []excludedModule, module, reasonPart string) bool {
	for _, e := range excluded {
		if e.Module == module && strings.Contains(e.Reason, reasonPart) {
			return true
		}
	}
	return false
}

// testHasSubstring reports whether any entry contains part.
func testHasSubstring(entries []string, part string) bool {
	for _, e := range entries {
		if strings.Contains(e, part) {
			return true
		}
	}
	return false
}

// TestWalkClosureAbsoluteAndPackage checks absolute imports, package
// __init__.py files, submodules, a carried Lib module, and deterministic
// ordering across two identical walks.
func TestWalkClosureAbsoluteAndPackage(t *testing.T) {
	app := t.TempDir()
	writeTestFiles(t, app, map[string]string{
		"main.py":         "import helper\nfrom pkg.sub import VALUE\nfrom pkg import top\nimport colorsys\n",
		"helper.py":       "X = 1\n",
		"pkg/__init__.py": "top = 1\n",
		"pkg/sub.py":      "VALUE = 2\n",
	})
	opts := walkOptions{
		Script: filepath.Join(app, "main.py"),
		LibDir: filepath.Join(repoRootForTest(t), "Lib"),
	}
	c1, err := walkClosure(opts)
	if err != nil {
		t.Fatalf("walkClosure failed: %v", err)
	}
	wantApp := []string{
		"helper=helper.py",
		"__main__=main.py",
		"pkg=pkg/__init__.py",
		"pkg.sub=pkg/sub.py",
	}
	if got := testModuleRels(c1.AppFiles); !reflect.DeepEqual(got, wantApp) {
		t.Errorf("AppFiles = %v, want %v", got, wantApp)
	}
	wantLib := []string{"colorsys=colorsys.py"}
	if got := testModuleRels(c1.LibFiles); !reflect.DeepEqual(got, wantLib) {
		t.Errorf("LibFiles = %v, want %v", got, wantLib)
	}
	if len(c1.Excluded) != 0 || len(c1.Unresolved) != 0 || len(c1.Warnings) != 0 {
		t.Errorf("unexpected Excluded=%v Unresolved=%v Warnings=%v", c1.Excluded, c1.Unresolved, c1.Warnings)
	}
	c2, err := walkClosure(opts)
	if err != nil {
		t.Fatalf("second walkClosure failed: %v", err)
	}
	if !reflect.DeepEqual(c1, c2) {
		t.Errorf("walkClosure is not deterministic:\nfirst: %+v\nsecond: %+v", c1, c2)
	}
}

// TestWalkClosureRelativeImports checks relative imports across packages and
// the errors raised for relative imports with no parent or too many levels.
func TestWalkClosureRelativeImports(t *testing.T) {
	app := t.TempDir()
	writeTestFiles(t, app, map[string]string{
		"main.py":              "from pkg import mod\n",
		"pkg/__init__.py":      "from .helper import f\nfrom . import other\nfrom .deep.nested import g\n",
		"pkg/helper.py":        "def f():\n    return 1\n",
		"pkg/other.py":         "VALUE = 2\n",
		"pkg/deep/__init__.py": "from .. import helper\n",
		"pkg/deep/nested.py":   "def g():\n    return 3\n",
	})
	lib := t.TempDir()
	writeTestFiles(t, lib, map[string]string{"colorsys.py": "VALUE = 0\n"})
	c, err := walkClosure(walkOptions{
		Script: filepath.Join(app, "main.py"),
		LibDir: lib,
	})
	if err != nil {
		t.Fatalf("walkClosure failed: %v", err)
	}
	for _, rel := range []string{
		"main.py", "pkg/__init__.py", "pkg/helper.py", "pkg/other.py",
		"pkg/deep/__init__.py", "pkg/deep/nested.py",
	} {
		if !testHasRel(c.AppFiles, rel) {
			t.Errorf("AppFiles missing %s; got %v", rel, testModuleRels(c.AppFiles))
		}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no parent package", map[string]string{"main.py": "from . import x\n"}, "relative import with no known parent package"},
		{"beyond top level", map[string]string{
			"main.py":         "import pkg\n",
			"pkg/__init__.py": "from .. import x\n",
		}, "beyond top-level package"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeTestFiles(t, dir, tc.files)
			_, err := walkClosure(walkOptions{Script: filepath.Join(dir, "main.py"), LibDir: lib})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("walkClosure error = %v, want containing %q", err, tc.want)
			}
		})
	}
}

// TestWalkClosureExtraExcludeAndErrors is a table-driven check of -m extra
// modules, -x exclusions, the Lib/test exclusion, unknown-module errors,
// guarded optional imports, from-import attributes, builtins and dynamic
// import warnings.
func TestWalkClosureExtraExcludeAndErrors(t *testing.T) {
	lib := filepath.Join(repoRootForTest(t), "Lib")
	for _, tc := range []struct {
		name     string
		appFiles map[string]string
		extra    []string
		exclude  []string
		wantErr  string
		check    func(t *testing.T, c *closure)
	}{
		{
			name:     "extra module adds carried Lib",
			appFiles: map[string]string{"main.py": "print(1)\n"},
			extra:    []string{"colorsys"},
			check: func(t *testing.T, c *closure) {
				if !testHasRel(c.LibFiles, "colorsys.py") {
					t.Errorf("LibFiles missing colorsys.py; got %v", testModuleRels(c.LibFiles))
				}
			},
		},
		{
			name:     "exclude by flag",
			appFiles: map[string]string{"main.py": "import colorsys\n"},
			exclude:  []string{"colorsys"},
			check: func(t *testing.T, c *closure) {
				if len(c.LibFiles) != 0 {
					t.Errorf("LibFiles = %v, want empty", testModuleRels(c.LibFiles))
				}
				if !testExcludedHas(c.Excluded, "colorsys", "excluded by -x") {
					t.Errorf("Excluded = %v, want colorsys excluded by -x", c.Excluded)
				}
			},
		},
		{
			name: "exclude package prefix",
			appFiles: map[string]string{
				"main.py":         "import pkg.sub\n",
				"pkg/__init__.py": "VALUE = 1\n",
				"pkg/sub.py":      "VALUE = 2\n",
			},
			exclude: []string{"pkg"},
			check: func(t *testing.T, c *closure) {
				if len(c.AppFiles) != 1 || !testHasRel(c.AppFiles, "main.py") {
					t.Errorf("AppFiles = %v, want only main.py", testModuleRels(c.AppFiles))
				}
				if !testExcludedHas(c.Excluded, "pkg.sub", "excluded") {
					t.Errorf("Excluded = %v, want pkg.sub excluded", c.Excluded)
				}
			},
		},
		{
			name:     "Lib test excluded",
			appFiles: map[string]string{"main.py": "import test.support\n"},
			check: func(t *testing.T, c *closure) {
				if len(c.LibFiles) != 0 {
					t.Errorf("LibFiles = %v, want empty", testModuleRels(c.LibFiles))
				}
				for _, f := range c.LibFiles {
					if strings.HasPrefix(f.Rel, "test/") || f.Rel == "test.py" {
						t.Errorf("collected Lib/test file %s", f.Rel)
					}
				}
				if !testExcludedHas(c.Excluded, "test.support", "Lib/test") {
					t.Errorf("Excluded = %v, want test.support excluded", c.Excluded)
				}
			},
		},
		{
			name:     "unknown module errors",
			appFiles: map[string]string{"main.py": "import definitely_missing_freeze_module\n"},
			wantErr:  "cannot resolve module",
		},
		{
			name:     "guarded optional import recorded",
			appFiles: map[string]string{"main.py": "try:\n    import definitely_missing_optional\nexcept ImportError:\n    pass\n"},
			check: func(t *testing.T, c *closure) {
				if !testHasSubstring(c.Unresolved, "definitely_missing_optional") {
					t.Errorf("Unresolved = %v, want definitely_missing_optional recorded", c.Unresolved)
				}
			},
		},
		{
			name: "from import attribute is optional",
			appFiles: map[string]string{
				"main.py":         "from pkg import attr\n",
				"pkg/__init__.py": "attr = 1\n",
			},
			check: func(t *testing.T, c *closure) {
				if len(c.AppFiles) != 2 || !testHasRel(c.AppFiles, "main.py") || !testHasRel(c.AppFiles, "pkg/__init__.py") {
					t.Errorf("AppFiles = %v, want main.py and pkg/__init__.py", testModuleRels(c.AppFiles))
				}
			},
		},
		{
			name:     "provided builtin skipped",
			appFiles: map[string]string{"main.py": "import sys\nimport math\n"},
			check: func(t *testing.T, c *closure) {
				if len(c.LibFiles) != 0 || len(c.Unresolved) != 0 {
					t.Errorf("LibFiles = %v Unresolved = %v, want empty", c.LibFiles, c.Unresolved)
				}
			},
		},
		{
			name:     "carried Lib optional accelerator recorded",
			appFiles: map[string]string{"main.py": "import stat\n"},
			check: func(t *testing.T, c *closure) {
				if !testHasRel(c.LibFiles, "stat.py") {
					t.Errorf("LibFiles missing stat.py; got %v", testModuleRels(c.LibFiles))
				}
				if !testHasSubstring(c.Unresolved, "_stat") {
					t.Errorf("Unresolved = %v, want _stat recorded", c.Unresolved)
				}
			},
		},
		{
			name:     "dynamic import warning",
			appFiles: map[string]string{"main.py": "__import__(\"colorsys\")\nimport importlib\nimportlib.import_module(\"bisect\")\n"},
			check: func(t *testing.T, c *closure) {
				if len(c.LibFiles) != 0 {
					t.Errorf("LibFiles = %v, want empty (dynamic imports are not auto-collected)", testModuleRels(c.LibFiles))
				}
				if !testHasSubstring(c.Warnings, `dynamic import of "colorsys"`) {
					t.Errorf("Warnings = %v, want colorsys warning", c.Warnings)
				}
				if !testHasSubstring(c.Warnings, `dynamic import of "bisect"`) {
					t.Errorf("Warnings = %v, want bisect warning", c.Warnings)
				}
			},
		},
		{
			name:     "parse error rejected",
			appFiles: map[string]string{"main.py": "def (:\n"},
			wantErr:  "parse",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := t.TempDir()
			writeTestFiles(t, app, tc.appFiles)
			c, err := walkClosure(walkOptions{
				Script:       filepath.Join(app, "main.py"),
				ExtraModules: tc.extra,
				Exclude:      tc.exclude,
				LibDir:       lib,
			})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("walkClosure error = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("walkClosure failed: %v", err)
			}
			tc.check(t, c)
		})
	}
}

// TestWalkClosureFakeLibSkipsTest checks Lib/test exclusion and unresolved
// carried-Lib imports against a small fake Lib tree.
func TestWalkClosureFakeLibSkipsTest(t *testing.T) {
	app := t.TempDir()
	writeTestFiles(t, app, map[string]string{
		"main.py": "import good\nimport test.support\nimport bad\n",
	})
	lib := t.TempDir()
	writeTestFiles(t, lib, map[string]string{
		"good.py":                  "VALUE = 1\n",
		"bad.py":                   "import definitely_missing_lib_dep\n",
		"test/support/__init__.py": "SUPPORT = 1\n",
	})
	c, err := walkClosure(walkOptions{
		Script: filepath.Join(app, "main.py"),
		LibDir: lib,
	})
	if err != nil {
		t.Fatalf("walkClosure failed: %v", err)
	}
	if !testHasRel(c.LibFiles, "good.py") || !testHasRel(c.LibFiles, "bad.py") {
		t.Errorf("LibFiles = %v, want good.py and bad.py", testModuleRels(c.LibFiles))
	}
	for _, f := range c.LibFiles {
		if strings.HasPrefix(f.Rel, "test/") {
			t.Errorf("collected Lib/test file %s", f.Rel)
		}
	}
	if !testExcludedHas(c.Excluded, "test.support", "Lib/test") {
		t.Errorf("Excluded = %v, want test.support excluded", c.Excluded)
	}
	if !testHasSubstring(c.Unresolved, "definitely_missing_lib_dep") {
		t.Errorf("Unresolved = %v, want missing carried-Lib import recorded", c.Unresolved)
	}
}

// TestWalkClosureFSLibrary checks the embedded fs.FS Lib provider, including
// its virtual diagnostic paths and Lib/test exclusion.
func TestWalkClosureFSLibrary(t *testing.T) {
	app := t.TempDir()
	writeTestFiles(t, app, map[string]string{
		"main.py": "import colorsys\nimport test.support\n",
	})
	libFS := fstest.MapFS{
		"colorsys.py":              {Data: []byte("VALUE = 1\n")},
		"test/support/__init__.py": {Data: []byte("SUPPORT = 1\n")},
	}
	c, err := walkClosure(walkOptions{
		Script: filepath.Join(app, "main.py"),
		LibFS:  libFS,
	})
	if err != nil {
		t.Fatalf("walkClosure failed: %v", err)
	}
	if len(c.LibFiles) != 1 || c.LibFiles[0].Rel != "colorsys.py" {
		t.Fatalf("LibFiles = %v, want just colorsys.py", testModuleRels(c.LibFiles))
	}
	if c.LibFiles[0].Origin != "/lib/python3.15/colorsys.py" {
		t.Errorf("Origin = %q, want /lib/python3.15/colorsys.py", c.LibFiles[0].Origin)
	}
	if !testExcludedHas(c.Excluded, "test.support", "Lib/test") {
		t.Errorf("Excluded = %v, want test.support excluded", c.Excluded)
	}
}
