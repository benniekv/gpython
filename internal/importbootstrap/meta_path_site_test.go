// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The .pth, script sys.path, sourceless loader and invalidate_caches tests
// for the path finders.
package importbootstrap_test

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPthProcessing checks the .pth rules at context startup and through
// AddSiteDir: alphabetical file order, path lines appended at the end of
// sys.path in order relative to the .pth file, comments and blank lines
// ignored, import lines executed, duplicates skipped, a missing path
// skipped, and a failing import line not stopping startup.
func TestPthProcessing(t *testing.T) {
	base := t.TempDir()
	siteDir := filepath.Join(base, "site-packages")
	if err := os.MkdirAll(siteDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(siteDir) failed: %v", err)
	}
	extraA := filepath.Join(base, "extra_a")
	extraB := filepath.Join(base, "extra_b")
	relDir := filepath.Join(siteDir, "rel")
	for _, d := range []string{extraA, extraB, relDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) failed: %v", d, err)
		}
	}
	writeImportTestFile(t, extraA, "pth_a_mod.py", "val = 11\n")
	writeImportTestFile(t, extraB, "pth_b_mod.py", "val = 22\n")
	writeImportTestFile(t, relDir, "rel_mod.py", "val = 33\n")

	writeImportTestFile(t, siteDir, "a.pth",
		"# a comment\n\n   \n"+
			"import sys; sys.pth_order = getattr(sys, \"pth_order\", []) + [\"a\"]\n"+
			extraA+"\nrel\nnonexistent_pth_path_xyz\n")
	writeImportTestFile(t, siteDir, "b.pth",
		"import sys; sys.pth_order = getattr(sys, \"pth_order\", []) + [\"b\"]\n"+
			extraB+"\n"+extraA+"\n")
	// A non-.pth file is ignored.
	writeImportTestFile(t, siteDir, "ignored.txt", extraB+"\n")

	opts := python.DefaultContextOpts()
	opts.SysPaths = []string{siteDir}
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})

	sysGlobals := metaTestSysGlobals(t, ctx)
	pathObj, ok := sysGlobals.Get("path")
	if !ok {
		t.Fatal("sys has no path")
	}
	gotPath := metaTestPyList(t, pathObj)
	wantPath := []string{siteDir, extraA, relDir, extraB}
	if len(gotPath) != len(wantPath) {
		t.Fatalf("sys.path = %q, want %q", gotPath, wantPath)
	}
	for i := range wantPath {
		if gotPath[i] != wantPath[i] {
			t.Errorf("sys.path[%d] = %q, want %q (full %q)", i, gotPath[i], wantPath[i], gotPath)
		}
	}
	orderObj, ok := sysGlobals.Get("pth_order")
	if !ok {
		t.Fatal(".pth import line did not set sys.pth_order")
	}
	gotOrder := metaTestPyList(t, orderObj)
	if len(gotOrder) != 2 || gotOrder[0] != "a" || gotOrder[1] != "b" {
		t.Errorf("sys.pth_order = %q, want [a b]", gotOrder)
	}
	for _, name := range []string{"pth_a_mod", "pth_b_mod", "rel_mod"} {
		if _, err := importbootstrap.ImportModuleLevelObject(ctx, name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
			t.Errorf("import %s from a .pth path failed: %v", name, err)
		}
	}

	// AddSiteDir on a context with an empty sys.path also adds the site
	// directory itself and still tolerates a failing import line.
	base2 := t.TempDir()
	site2 := filepath.Join(base2, "site")
	extra2 := filepath.Join(base2, "extra")
	if err := os.MkdirAll(site2, 0o755); err != nil {
		t.Fatalf("MkdirAll(site2) failed: %v", err)
	}
	if err := os.MkdirAll(extra2, 0o755); err != nil {
		t.Fatalf("MkdirAll(extra2) failed: %v", err)
	}
	writeImportTestFile(t, site2, "x.pth", "import nosuch_pth_module_xyz\n"+extra2+"\n")
	opts2 := python.DefaultContextOpts()
	opts2.SysPaths = []string{}
	ctx2 := python.NewContext(opts2)
	t.Cleanup(func() {
		if err := ctx2.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	if err := importbootstrap.AddSiteDir(ctx2, site2); err != nil {
		t.Fatalf("AddSiteDir failed: %v", err)
	}
	sysGlobals2 := metaTestSysGlobals(t, ctx2)
	pathObj2, ok := sysGlobals2.Get("path")
	if !ok {
		t.Fatal("sys has no path in ctx2")
	}
	gotPath2 := metaTestPyList(t, pathObj2)
	wantPath2 := []string{site2, extra2}
	if len(gotPath2) != len(wantPath2) || gotPath2[0] != wantPath2[0] || gotPath2[1] != wantPath2[1] {
		t.Errorf("AddSiteDir sys.path = %q, want %q", gotPath2, wantPath2)
	}
}

// TestScriptSysPath checks that DefaultContextOptsForScript puts the
// absolute script directory in sys.path[0], as CPython 3.15 does for
// `python script.py`.
func TestScriptSysPath(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	script := writeImportTestFile(t, sub, "pp.py", "import sys\n")
	opts := python.DefaultContextOptsForScript(script)
	if len(opts.SysPaths) == 0 || opts.SysPaths[0] != sub {
		t.Fatalf("script SysPaths[0] = %v, want %q", opts.SysPaths, sub)
	}
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	sysGlobals := metaTestSysGlobals(t, ctx)
	pathObj, ok := sysGlobals.Get("path")
	if !ok {
		t.Fatal("sys has no path")
	}
	gotPath := metaTestPyList(t, pathObj)
	if len(gotPath) == 0 || gotPath[0] != sub {
		t.Errorf("sys.path[0] = %q, want %q", gotPath, sub)
	}

	// A relative script path resolves against the current directory, as
	// measured from python3.15 (`python sub/pp.py` from dir).
	oldCwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldCwd); err != nil {
			t.Errorf("Chdir back failed: %v", err)
		}
	}()
	relOpts := python.DefaultContextOptsForScript(filepath.Join("sub", "pp.py"))
	if len(relOpts.SysPaths) == 0 || relOpts.SysPaths[0] != sub {
		t.Errorf("relative script SysPaths[0] = %q, want %q", relOpts.SysPaths, sub)
	}
}

// TestSourcelessLoaderAndCustomLoader checks the SourcelessFileLoader
// surface and the generic loader path where a custom finder returns a spec
// whose loader provides create_module/exec_module.
func TestSourcelessLoaderAndCustomLoader(t *testing.T) {
	loader := importbootstrap.NewSourcelessFileLoader("smod", "/tmp/smod.pyc")
	typeName, err := pytypes.GetAttrString(loader.Type(), "__name__")
	if err != nil || typeName != pytypes.Object(pytypes.String("SourcelessFileLoader")) {
		t.Errorf("type name = %v, %v", typeName, err)
	}
	repr, err := pytypes.ReprAsString(loader)
	if err != nil || len(repr) == 0 {
		t.Fatalf("ReprAsString(sourceless loader) failed: %q, %v", repr, err)
	}
	wantPrefix := "<_frozen_importlib_external.SourcelessFileLoader object at 0x"
	if len(repr) < len(wantPrefix) || repr[:len(wantPrefix)] != wantPrefix {
		t.Errorf("sourceless loader repr = %q", repr)
	}
	if doc, err := loader.GetDoc(nil); err != nil || doc != pytypes.Object(pytypes.None) {
		t.Errorf("SourcelessFileLoader.GetDoc = %v, %v", doc, err)
	}
	nameObj, err := pytypes.GetAttrString(loader, "name")
	if err != nil || nameObj != pytypes.Object(pytypes.String("smod")) {
		t.Errorf("sourceless loader name = %v, %v", nameObj, err)
	}
	pathObj, err := pytypes.GetAttrString(loader, "path")
	if err != nil || pathObj != pytypes.Object(pytypes.String("/tmp/smod.pyc")) {
		t.Errorf("sourceless loader path = %v, %v", pathObj, err)
	}
	fnAttr, err := pytypes.GetAttrString(loader, "get_filename")
	if err != nil {
		t.Fatalf("get_filename lookup failed: %v", err)
	}
	fn, err := pytypes.Call(fnAttr, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || fn != pytypes.Object(pytypes.String("/tmp/smod.pyc")) {
		t.Errorf("sourceless get_filename = %v, %v", fn, err)
	}
	ipAttr, err := pytypes.GetAttrString(loader, "is_package")
	if err != nil {
		t.Fatalf("is_package lookup failed: %v", err)
	}
	ip, err := pytypes.Call(ipAttr, pytypes.Tuple{pytypes.String("smod")}, pytypes.StringDict{})
	if err != nil || ip != pytypes.Object(pytypes.False) {
		t.Errorf("sourceless is_package = %v, %v", ip, err)
	}

	// SourceFileLoader.is_package is True for __init__.py and get_source
	// returns None for a path that cannot be read.
	pkgLoader := importbootstrap.NewSourceFileLoader("pkg", filepath.Join("/tmp", "__init__.py"))
	ipAttr, err = pytypes.GetAttrString(pkgLoader, "is_package")
	if err != nil {
		t.Fatalf("source is_package lookup failed: %v", err)
	}
	ip, err = pytypes.Call(ipAttr, pytypes.Tuple{pytypes.String("pkg")}, pytypes.StringDict{})
	if err != nil || ip != pytypes.Object(pytypes.True) {
		t.Errorf("source is_package(__init__.py) = %v, %v; want True", ip, err)
	}
	missingLoader := importbootstrap.NewSourceFileLoader("missing", filepath.Join(t.TempDir(), "missing.py"))
	srcAttr, err := pytypes.GetAttrString(missingLoader, "get_source")
	if err != nil {
		t.Fatalf("source get_source lookup failed: %v", err)
	}
	src, err := pytypes.Call(srcAttr, pytypes.Tuple{pytypes.String("missing")}, pytypes.StringDict{})
	if err != nil || src != pytypes.Object(pytypes.None) {
		t.Errorf("get_source on missing file = %v, %v; want None", src, err)
	}

	// A custom loader's exec_module runs after the module enters
	// sys.modules, with create_module ignored by the Go loader.
	dir := t.TempDir()
	writeImportTestFile(t, dir, "custom_loaded.py", "ignored = 1\n")
	ctx := newImportTestContext(t, dir)
	mod := metaTestRunScript(t, ctx, `
import sys
path_finder = sys.meta_path[2]
trusted = path_finder.find_spec("custom_loaded", None, None)
assert trusted is not None

class MyLoader:
    def create_module(self, spec):
        return None
    def exec_module(self, module):
        module.marker = 99

trusted.loader = MyLoader()

class CustomFinder:
    def find_spec(self, name, path=None, target=None):
        if name == "custom_loaded":
            return trusted
        return None

sys.meta_path.insert(0, CustomFinder())
import custom_loaded
assert custom_loaded.marker == 99
`)
	loaded, err := ctx.GetModule("custom_loaded")
	if err != nil {
		t.Fatalf("GetModule(custom_loaded) failed: %v", err)
	}
	if v, _ := loaded.Globals.Get("marker"); v != pytypes.Object(pytypes.Int(99)) {
		t.Errorf("custom_loaded.marker = %v, want 99", v)
	}
	_ = mod
}

// TestInvalidateCaches checks importlib.invalidate_caches: a stale
// FileFinder directory listing is refreshed, a meta path finder's
// invalidate_caches is called, and PathFinder drops relative and None
// entries from sys.path_importer_cache while keeping and invalidating an
// absolute finder.
func TestInvalidateCaches(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "one_mod.py", "v = 1\n")
	pinned := time.Now().Add(-time.Hour).Truncate(time.Second)
	if err := os.Chtimes(dir, pinned, pinned); err != nil {
		t.Fatalf("Chtimes failed: %v", err)
	}
	ctx := newImportTestContext(t, dir)
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "one_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import one_mod failed: %v", err)
	}

	// Create a new module but restore the directory mtime so the cached
	// listing is stale in exactly the way invalidate_caches must repair.
	writeImportTestFile(t, dir, "two_mod.py", "v = 2\n")
	if err := os.Chtimes(dir, pinned, pinned); err != nil {
		t.Fatalf("Chtimes after write failed: %v", err)
	}
	_, err := importbootstrap.ImportModuleLevelObject(ctx, "two_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if !pytypes.IsException(pytypes.ModuleNotFoundError, err) {
		t.Fatalf("import of unseen two_mod gave %v, want ModuleNotFoundError from the stale cache", err)
	}

	// A Python finder with invalidate_caches records the call.
	metaTestRunScript(t, ctx, `
import sys
sys.inv_called = 0
class Inv:
    def find_spec(self, name, path=None, target=None):
        return None
    def invalidate_caches(self):
        sys.inv_called = sys.inv_called + 1
sys.meta_path.insert(0, Inv())
`)
	sysGlobals := metaTestSysGlobals(t, ctx)
	cacheObj, _ := sysGlobals.Get("path_importer_cache")
	cache, ok := cacheObj.(pytypes.StringDict)
	if !ok {
		t.Fatalf("sys.path_importer_cache is %T, want dict", cacheObj)
	}
	if _, ok := cache.Get(dir); !ok {
		t.Fatalf("expected a cached finder for %q before invalidate_caches", dir)
	}
	cache.Set("relative_invalidate_probe", pytypes.None)
	absNoneKey := filepath.Join(dir, "absent_abs_entry")
	cache.Set(absNoneKey, pytypes.None)

	importlibObj, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	invalidate, err := pytypes.GetAttrString(importlibObj, "invalidate_caches")
	if err != nil {
		t.Fatalf("importlib has no invalidate_caches: %v", err)
	}
	if _, err := pytypes.Call(invalidate, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Fatalf("invalidate_caches() failed: %v", err)
	}

	if v, ok := sysGlobals.Get("inv_called"); !ok || v != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("meta path finder invalidate_caches count = %v, %v; want 1", v, ok)
	}
	if _, ok := cache.Get("relative_invalidate_probe"); ok {
		t.Error("relative path_importer_cache key survived invalidate_caches")
	}
	if _, ok := cache.Get(absNoneKey); ok {
		t.Error("None path_importer_cache entry survived invalidate_caches")
	}
	if _, ok := cache.Get(dir); !ok {
		t.Error("absolute path_importer_cache finder was dropped")
	}
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "two_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import two_mod after invalidate_caches failed: %v", err)
	}
}
