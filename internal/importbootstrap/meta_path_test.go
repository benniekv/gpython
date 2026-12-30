// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 13: the meta path order and find_spec arguments, the path
// hooks and path importer cache, FileFinder module and package lookup, the
// .pth rules, sys.path[0] for a script, and importlib.invalidate_caches.
//
// File fixtures live here in temp directories; the Python test
// internal/pytypes/tests/meta_path.py asserts the same behaviours without touching files
// so its stdout is identical under CPython and gpython.

package importbootstrap_test

import (
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// metaTestPyList converts a Python list of strings to Go strings.
func metaTestPyList(t *testing.T, obj pytypes.Object) []string {
	t.Helper()
	list, ok := obj.(*pytypes.List)
	if !ok {
		t.Fatalf("value is %T, want *pytypes.List", obj)
	}
	out := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		s, ok := item.(pytypes.String)
		if !ok {
			t.Fatalf("list item is %T, want pytypes.String", item)
		}
		out = append(out, string(s))
	}
	return out
}

// metaTestRunScript compiles and runs src in ctx as __main__ and returns
// the module so the test can inspect its globals.
func metaTestRunScript(t *testing.T, ctx pytypes.Context, src string) *pytypes.Module {
	t.Helper()
	code, err := python.Compile(src, "<meta_path_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	mod, err := python.RunCode(ctx, code, "<meta_path_test>", nil)
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod
}

// metaTestSysGlobals returns the context's sys module globals.
func metaTestSysGlobals(t *testing.T, ctx pytypes.Context) pytypes.StringDict {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	return sysMod.Globals
}

// TestMetaPathOrderAndFindSpecArgs checks that Python code can insert a
// finder into sys.meta_path and that _find_spec walks the list in order,
// calling find_spec(name, path, target) with path None for a top-level
// module and the parent's __path__ list for a child.
func TestMetaPathOrderAndFindSpecArgs(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "app/__init__.py", "value = 1\n")
	writeImportTestFile(t, dir, "app/sub/__init__.py", "subvalue = 2\n")
	writeImportTestFile(t, dir, "app/sub/mod.py", "modvalue = 3\n")
	ctx := newImportTestContext(t, dir)

	mod := metaTestRunScript(t, ctx, `
import sys
calls = []

class Tracer:
    def find_spec(self, name, path=None, target=None):
        calls.append((name, path, target))
        return None

sys.meta_path.insert(0, Tracer())
import app.sub.mod
`)
	callsObj, ok := mod.Globals.Get("calls")
	if !ok {
		t.Fatal("probe did not set calls")
	}
	calls, ok := callsObj.(*pytypes.List)
	if !ok {
		t.Fatalf("calls is %T, want *pytypes.List", callsObj)
	}
	if calls.Len() != 3 {
		t.Fatalf("calls len = %d, want 3", calls.Len())
	}
	wantNames := []string{"app", "app.sub", "app.sub.mod"}
	wantPaths := [][]string{nil, {filepath.Join(dir, "app")}, {filepath.Join(dir, "app", "sub")}}
	for i, item := range calls.Items {
		tup, ok := item.(pytypes.Tuple)
		if !ok || len(tup) != 3 {
			t.Fatalf("call %d = %v (%T), want a 3-tuple", i, item, item)
		}
		name, ok := tup[0].(pytypes.String)
		if !ok || string(name) != wantNames[i] {
			t.Errorf("call %d name = %v, want %q", i, tup[0], wantNames[i])
		}
		if i == 0 {
			if tup[1] != pytypes.Object(pytypes.None) {
				t.Errorf("top-level path = %v, want None", tup[1])
			}
		} else {
			gotEntries := metaTestPyList(t, tup[1])
			if len(gotEntries) != 1 || gotEntries[0] != wantPaths[i][0] {
				t.Errorf("call %d path = %v, want [%s]", i, gotEntries, wantPaths[i][0])
			}
		}
		if tup[2] != pytypes.Object(pytypes.None) {
			t.Errorf("call %d target = %v, want None", i, tup[2])
		}
	}
	if _, err := ctx.GetModule("app.sub.mod"); err != nil {
		t.Errorf("app.sub.mod was not loaded: %v", err)
	}

	// The first non-None spec wins: a finder returning a real spec for app
	// stops the walk before a later recording finder sees the name.
	dir2 := t.TempDir()
	writeImportTestFile(t, dir2, "app/__init__.py", "value = 7\n")
	ctx2 := newImportTestContext(t, dir2)
	mod2 := metaTestRunScript(t, ctx2, `
import sys
seen = []
path_finder = sys.meta_path[2]
trusted = path_finder.find_spec("app", None, None)
assert trusted is not None

class Recorder:
    def find_spec(self, name, path=None, target=None):
        seen.append(name)
        return None

class First:
    def __init__(self, spec):
        self.spec = spec
    def find_spec(self, name, path=None, target=None):
        if name == "app":
            return self.spec
        return None

sys.meta_path.insert(0, Recorder())
sys.meta_path.insert(0, First(trusted))
import app
`)
	seenObj, ok := mod2.Globals.Get("seen")
	if !ok {
		t.Fatal("probe did not set seen")
	}
	seenList, ok := seenObj.(*pytypes.List)
	if !ok {
		t.Fatalf("seen is %T, want *pytypes.List", seenObj)
	}
	for _, item := range seenList.Items {
		if s, ok := item.(pytypes.String); ok && string(s) == "app" {
			t.Error("the second finder was called for app although the first returned a spec")
		}
	}
	if _, err := ctx2.GetModule("app"); err != nil {
		t.Errorf("app was not loaded through the custom finder: %v", err)
	}
}

// TestPathFinderHooksAndImporterCache checks the FileFinder path hook, that
// a plain module and a package import through sys.path and the path
// importer cache, and that a cached None disables the path entry.
func TestPathFinderHooksAndImporterCache(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "plain_mod.py", "x = 5\n")
	writeImportTestFile(t, dir, "pkg/__init__.py", "p = 1\n")
	writeImportTestFile(t, dir, "pkg/child.py", "q = 2\n")
	ctx := newImportTestContext(t, dir)
	sysGlobals := metaTestSysGlobals(t, ctx)

	hooksObj, ok := sysGlobals.Get("path_hooks")
	if !ok {
		t.Fatal("sys has no path_hooks")
	}
	hooks, ok := hooksObj.(*pytypes.List)
	if !ok {
		t.Fatalf("sys.path_hooks is %T, want *pytypes.List", hooksObj)
	}
	if len(hooks.Items) != 1 {
		t.Fatalf("sys.path_hooks len = %d, want 1 (FileFinder only)", len(hooks.Items))
	}
	hook := hooks.Items[0]
	finderObj, err := pytypes.Call(hook, pytypes.Tuple{pytypes.String(dir)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("path hook on dir failed: %v", err)
	}
	finder, ok := finderObj.(*importbootstrap.FileFinder)
	if !ok {
		t.Fatalf("path hook returned %T, want *importbootstrap.FileFinder", finderObj)
	}
	if finder.Path != dir {
		t.Errorf("finder.Path = %q, want %q", finder.Path, dir)
	}
	repr, err := pytypes.ReprAsString(finder)
	if err != nil {
		t.Fatalf("ReprAsString(finder) failed: %v", err)
	}
	if repr != "FileFinder('"+dir+"')" {
		t.Errorf("finder repr = %q", repr)
	}
	_, err = pytypes.Call(hook, pytypes.Tuple{pytypes.String(filepath.Join(dir, "plain_mod.py"))}, pytypes.StringDict{})
	if !pytypes.IsException(pytypes.ImportError, err) {
		t.Errorf("path hook on a file gave %v, want ImportError", err)
	} else if _, text, _, _ := importTestErrorParts(t, err); text != "only directories are supported" {
		t.Errorf("path hook error text = %q", text)
	}

	// Import a plain module and a package through the path finder.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "plain_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import plain_mod failed: %v", err)
	}
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.child", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import pkg.child failed: %v", err)
	}
	plain, err := ctx.GetModule("plain_mod")
	if err != nil {
		t.Fatalf("GetModule(plain_mod) failed: %v", err)
	}
	if v, _ := plain.Globals.Get("x"); v != pytypes.Object(pytypes.Int(5)) {
		t.Errorf("plain_mod.x = %v, want 5", v)
	}
	if v, _ := plain.Globals.Get("__file__"); v != pytypes.Object(pytypes.String(filepath.Join(dir, "plain_mod.py"))) {
		t.Errorf("plain_mod.__file__ = %v", v)
	}
	if obj, _ := plain.Globals.Get("__loader__"); obj == nil {
		t.Error("plain_mod has no __loader__")
	} else if loader, ok := obj.(*importbootstrap.SourceFileLoader); !ok {
		t.Errorf("plain_mod.__loader__ = %T, want *importbootstrap.SourceFileLoader", obj)
	} else {
		// Exercise the Python-visible SourceFileLoader methods.
		filenameAttr, err := pytypes.GetAttrString(loader, "get_filename")
		if err != nil {
			t.Fatalf("loader.get_filename lookup failed: %v", err)
		}
		filename, err := pytypes.Call(filenameAttr, pytypes.Tuple{}, pytypes.StringDict{})
		if err != nil || filename != pytypes.Object(pytypes.String(filepath.Join(dir, "plain_mod.py"))) {
			t.Errorf("loader.get_filename() = %v, %v", filename, err)
		}
		sourceAttr, err := pytypes.GetAttrString(loader, "get_source")
		if err != nil {
			t.Fatalf("loader.get_source lookup failed: %v", err)
		}
		source, err := pytypes.Call(sourceAttr, pytypes.Tuple{pytypes.String("plain_mod")}, pytypes.StringDict{})
		if err != nil || source != pytypes.Object(pytypes.String("x = 5\n")) {
			t.Errorf("loader.get_source() = %v, %v", source, err)
		}
		isPkgAttr, err := pytypes.GetAttrString(loader, "is_package")
		if err != nil {
			t.Fatalf("loader.is_package lookup failed: %v", err)
		}
		isPkg, err := pytypes.Call(isPkgAttr, pytypes.Tuple{pytypes.String("plain_mod")}, pytypes.StringDict{})
		if err != nil || isPkg != pytypes.Object(pytypes.False) {
			t.Errorf("loader.is_package() = %v, %v; want False", isPkg, err)
		}
	}
	child, err := ctx.GetModule("pkg.child")
	if err != nil {
		t.Fatalf("GetModule(pkg.child) failed: %v", err)
	}
	if v, _ := child.Globals.Get("__package__"); v != pytypes.Object(pytypes.String("pkg")) {
		t.Errorf("pkg.child.__package__ = %v, want pkg", v)
	}

	cacheObj, ok := sysGlobals.Get("path_importer_cache")
	if !ok {
		t.Fatal("sys has no path_importer_cache")
	}
	cache, ok := cacheObj.(pytypes.StringDict)
	if !ok {
		t.Fatalf("sys.path_importer_cache is %T, want pytypes.StringDict", cacheObj)
	}
	cached, ok := cache.Get(dir)
	if !ok {
		t.Fatalf("sys.path_importer_cache has no entry for %q", dir)
	}
	cachedFinder, ok := cached.(*importbootstrap.FileFinder)
	if !ok || cachedFinder.Path != dir {
		t.Fatalf("cached finder = %v (%T), want FileFinder(%q)", cached, cached, dir)
	}

	// A cached None means the path entry has no finder: a new module in
	// that directory is not found until the cache entry is removed.
	writeImportTestFile(t, dir, "second_mod.py", "y = 6\n")
	cache.Set(dir, pytypes.None)
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "second_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if !pytypes.IsException(pytypes.ModuleNotFoundError, err) {
		t.Errorf("import with cached None gave %v, want ModuleNotFoundError", err)
	}
	cache.Delete(dir)
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "second_mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import second_mod after clearing cache failed: %v", err)
	}

	// A namespace package (a directory with no __init__.py) is found by the
	// path finder, has a path list, and its child imports through __path__.
	writeImportTestFile(t, dir, "nspkg/inside.py", "z = 9\n")
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "nspkg", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import namespace package failed: %v", err)
	}
	nsMod, err := ctx.GetModule("nspkg")
	if err != nil {
		t.Fatalf("GetModule(nspkg) failed: %v", err)
	}
	nsPathObj, ok := nsMod.Globals.Get("__path__")
	if !ok {
		t.Fatal("namespace package has no __path__")
	}
	nsPath := metaTestPyList(t, nsPathObj)
	if len(nsPath) != 1 || nsPath[0] != filepath.Join(dir, "nspkg") {
		t.Errorf("namespace __path__ = %q", nsPath)
	}
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "nspkg.inside", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import nspkg.inside failed: %v", err)
	}

	// FileFinder.path_hook is reachable on the FileFinder type.
	hookAttr, err := pytypes.GetAttrString(importbootstrap.FileFinderType, "path_hook")
	if err != nil {
		t.Fatalf("FileFinder.path_hook lookup failed: %v", err)
	}
	hookObj, err := pytypes.Call(hookAttr, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("FileFinder.path_hook() failed: %v", err)
	}
	if _, ok := hookObj.(*importbootstrap.FileFinder); ok {
		t.Error("FileFinder.path_hook() returned a FileFinder, want a callable hook")
	}
	hookFinder, err := pytypes.Call(hookObj, pytypes.Tuple{pytypes.String(dir)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("FileFinder.path_hook() callable failed: %v", err)
	}
	if f, ok := hookFinder.(*importbootstrap.FileFinder); !ok || f.Path != dir {
		t.Errorf("hook from FileFinder.path_hook returned %v, want FileFinder(%q)", hookFinder, dir)
	}

	// The curDir fallback keeps embedded callers working when the calling
	// module's directory is not on sys.path.
	dir3 := t.TempDir()
	writeImportTestFile(t, dir3, "fallback_mod.py", "fb = 1\n")
	ctx3 := newImportTestContext(t) // empty sys.path
	globals := pytypes.NewStringDictFromItems(pytypes.DictItem{
		Key: "__file__", Value: pytypes.String(filepath.Join(dir3, "caller.py")),
	})
	if _, err := importbootstrap.ImportModuleLevelObject(ctx3, "fallback_mod", globals, pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import through caller directory fallback failed: %v", err)
	}
}
