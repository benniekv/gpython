// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 13: the meta path order and find_spec arguments, the path
// hooks and path importer cache, FileFinder module and package lookup, the
// .pth rules, sys.path[0] for a script, and importlib.invalidate_caches.
//
// File fixtures live here in temp directories; the Python test
// internal/py/tests/meta_path.py asserts the same behaviours without touching files
// so its stdout is identical under CPython and gpython.

package py_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-python/gpython/internal/py"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// metaTestPyList converts a Python list of strings to Go strings.
func metaTestPyList(t *testing.T, obj py.Object) []string {
	t.Helper()
	list, ok := obj.(*py.List)
	if !ok {
		t.Fatalf("value is %T, want *py.List", obj)
	}
	out := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		s, ok := item.(py.String)
		if !ok {
			t.Fatalf("list item is %T, want py.String", item)
		}
		out = append(out, string(s))
	}
	return out
}

// metaTestRunScript compiles and runs src in ctx as __main__ and returns
// the module so the test can inspect its globals.
func metaTestRunScript(t *testing.T, ctx py.Context, src string) *py.Module {
	t.Helper()
	code, err := py.Compile(src, "<meta_path_test>", py.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	mod, err := py.RunCode(ctx, code, "<meta_path_test>", nil)
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod
}

// metaTestSysGlobals returns the context's sys module globals.
func metaTestSysGlobals(t *testing.T, ctx py.Context) py.StringDict {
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
	calls, ok := callsObj.(*py.List)
	if !ok {
		t.Fatalf("calls is %T, want *py.List", callsObj)
	}
	if calls.Len() != 3 {
		t.Fatalf("calls len = %d, want 3", calls.Len())
	}
	wantNames := []string{"app", "app.sub", "app.sub.mod"}
	wantPaths := [][]string{nil, {filepath.Join(dir, "app")}, {filepath.Join(dir, "app", "sub")}}
	for i, item := range calls.Items {
		tup, ok := item.(py.Tuple)
		if !ok || len(tup) != 3 {
			t.Fatalf("call %d = %v (%T), want a 3-tuple", i, item, item)
		}
		name, ok := tup[0].(py.String)
		if !ok || string(name) != wantNames[i] {
			t.Errorf("call %d name = %v, want %q", i, tup[0], wantNames[i])
		}
		if i == 0 {
			if tup[1] != py.Object(py.None) {
				t.Errorf("top-level path = %v, want None", tup[1])
			}
		} else {
			gotEntries := metaTestPyList(t, tup[1])
			if len(gotEntries) != 1 || gotEntries[0] != wantPaths[i][0] {
				t.Errorf("call %d path = %v, want [%s]", i, gotEntries, wantPaths[i][0])
			}
		}
		if tup[2] != py.Object(py.None) {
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
	seenList, ok := seenObj.(*py.List)
	if !ok {
		t.Fatalf("seen is %T, want *py.List", seenObj)
	}
	for _, item := range seenList.Items {
		if s, ok := item.(py.String); ok && string(s) == "app" {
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
	hooks, ok := hooksObj.(*py.List)
	if !ok {
		t.Fatalf("sys.path_hooks is %T, want *py.List", hooksObj)
	}
	if len(hooks.Items) != 1 {
		t.Fatalf("sys.path_hooks len = %d, want 1 (FileFinder only)", len(hooks.Items))
	}
	hook := hooks.Items[0]
	finderObj, err := py.Call(hook, py.Tuple{py.String(dir)}, py.StringDict{})
	if err != nil {
		t.Fatalf("path hook on dir failed: %v", err)
	}
	finder, ok := finderObj.(*py.FileFinder)
	if !ok {
		t.Fatalf("path hook returned %T, want *py.FileFinder", finderObj)
	}
	if finder.Path != dir {
		t.Errorf("finder.Path = %q, want %q", finder.Path, dir)
	}
	repr, err := py.ReprAsString(finder)
	if err != nil {
		t.Fatalf("ReprAsString(finder) failed: %v", err)
	}
	if repr != "FileFinder('"+dir+"')" {
		t.Errorf("finder repr = %q", repr)
	}
	_, err = py.Call(hook, py.Tuple{py.String(filepath.Join(dir, "plain_mod.py"))}, py.StringDict{})
	if !py.IsException(py.ImportError, err) {
		t.Errorf("path hook on a file gave %v, want ImportError", err)
	} else if _, text, _, _ := importTestErrorParts(t, err); text != "only directories are supported" {
		t.Errorf("path hook error text = %q", text)
	}

	// Import a plain module and a package through the path finder.
	if _, err := py.ImportModuleLevelObject(ctx, "plain_mod", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import plain_mod failed: %v", err)
	}
	if _, err := py.ImportModuleLevelObject(ctx, "pkg.child", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import pkg.child failed: %v", err)
	}
	plain, err := ctx.GetModule("plain_mod")
	if err != nil {
		t.Fatalf("GetModule(plain_mod) failed: %v", err)
	}
	if v, _ := plain.Globals.Get("x"); v != py.Object(py.Int(5)) {
		t.Errorf("plain_mod.x = %v, want 5", v)
	}
	if v, _ := plain.Globals.Get("__file__"); v != py.Object(py.String(filepath.Join(dir, "plain_mod.py"))) {
		t.Errorf("plain_mod.__file__ = %v", v)
	}
	if obj, _ := plain.Globals.Get("__loader__"); obj == nil {
		t.Error("plain_mod has no __loader__")
	} else if loader, ok := obj.(*py.SourceFileLoader); !ok {
		t.Errorf("plain_mod.__loader__ = %T, want *py.SourceFileLoader", obj)
	} else {
		// Exercise the Python-visible SourceFileLoader methods.
		filenameAttr, err := py.GetAttrString(loader, "get_filename")
		if err != nil {
			t.Fatalf("loader.get_filename lookup failed: %v", err)
		}
		filename, err := py.Call(filenameAttr, py.Tuple{}, py.StringDict{})
		if err != nil || filename != py.Object(py.String(filepath.Join(dir, "plain_mod.py"))) {
			t.Errorf("loader.get_filename() = %v, %v", filename, err)
		}
		sourceAttr, err := py.GetAttrString(loader, "get_source")
		if err != nil {
			t.Fatalf("loader.get_source lookup failed: %v", err)
		}
		source, err := py.Call(sourceAttr, py.Tuple{py.String("plain_mod")}, py.StringDict{})
		if err != nil || source != py.Object(py.String("x = 5\n")) {
			t.Errorf("loader.get_source() = %v, %v", source, err)
		}
		isPkgAttr, err := py.GetAttrString(loader, "is_package")
		if err != nil {
			t.Fatalf("loader.is_package lookup failed: %v", err)
		}
		isPkg, err := py.Call(isPkgAttr, py.Tuple{py.String("plain_mod")}, py.StringDict{})
		if err != nil || isPkg != py.Object(py.False) {
			t.Errorf("loader.is_package() = %v, %v; want False", isPkg, err)
		}
	}
	child, err := ctx.GetModule("pkg.child")
	if err != nil {
		t.Fatalf("GetModule(pkg.child) failed: %v", err)
	}
	if v, _ := child.Globals.Get("__package__"); v != py.Object(py.String("pkg")) {
		t.Errorf("pkg.child.__package__ = %v, want pkg", v)
	}

	cacheObj, ok := sysGlobals.Get("path_importer_cache")
	if !ok {
		t.Fatal("sys has no path_importer_cache")
	}
	cache, ok := cacheObj.(py.StringDict)
	if !ok {
		t.Fatalf("sys.path_importer_cache is %T, want py.StringDict", cacheObj)
	}
	cached, ok := cache.Get(dir)
	if !ok {
		t.Fatalf("sys.path_importer_cache has no entry for %q", dir)
	}
	cachedFinder, ok := cached.(*py.FileFinder)
	if !ok || cachedFinder.Path != dir {
		t.Fatalf("cached finder = %v (%T), want FileFinder(%q)", cached, cached, dir)
	}

	// A cached None means the path entry has no finder: a new module in
	// that directory is not found until the cache entry is removed.
	writeImportTestFile(t, dir, "second_mod.py", "y = 6\n")
	cache.Set(dir, py.None)
	_, err = py.ImportModuleLevelObject(ctx, "second_mod", py.NewStringDict(), py.NewStringDict(), nil, 0)
	if !py.IsException(py.ModuleNotFoundError, err) {
		t.Errorf("import with cached None gave %v, want ModuleNotFoundError", err)
	}
	cache.Delete(dir)
	if _, err := py.ImportModuleLevelObject(ctx, "second_mod", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import second_mod after clearing cache failed: %v", err)
	}

	// A namespace package (a directory with no __init__.py) is found by the
	// path finder, has a path list, and its child imports through __path__.
	writeImportTestFile(t, dir, "nspkg/inside.py", "z = 9\n")
	if _, err := py.ImportModuleLevelObject(ctx, "nspkg", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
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
	if _, err := py.ImportModuleLevelObject(ctx, "nspkg.inside", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import nspkg.inside failed: %v", err)
	}

	// FileFinder.path_hook is reachable on the FileFinder type.
	hookAttr, err := py.GetAttrString(py.FileFinderType, "path_hook")
	if err != nil {
		t.Fatalf("FileFinder.path_hook lookup failed: %v", err)
	}
	hookObj, err := py.Call(hookAttr, py.Tuple{}, py.StringDict{})
	if err != nil {
		t.Fatalf("FileFinder.path_hook() failed: %v", err)
	}
	if _, ok := hookObj.(*py.FileFinder); ok {
		t.Error("FileFinder.path_hook() returned a FileFinder, want a callable hook")
	}
	hookFinder, err := py.Call(hookObj, py.Tuple{py.String(dir)}, py.StringDict{})
	if err != nil {
		t.Fatalf("FileFinder.path_hook() callable failed: %v", err)
	}
	if f, ok := hookFinder.(*py.FileFinder); !ok || f.Path != dir {
		t.Errorf("hook from FileFinder.path_hook returned %v, want FileFinder(%q)", hookFinder, dir)
	}

	// The curDir fallback keeps embedded callers working when the calling
	// module's directory is not on sys.path.
	dir3 := t.TempDir()
	writeImportTestFile(t, dir3, "fallback_mod.py", "fb = 1\n")
	ctx3 := newImportTestContext(t) // empty sys.path
	globals := py.NewStringDictFromItems(py.DictItem{
		Key: "__file__", Value: py.String(filepath.Join(dir3, "caller.py")),
	})
	if _, err := py.ImportModuleLevelObject(ctx3, "fallback_mod", globals, py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import through caller directory fallback failed: %v", err)
	}
}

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

	opts := py.DefaultContextOpts()
	opts.SysPaths = []string{siteDir}
	ctx := py.NewContext(opts)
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
		if _, err := py.ImportModuleLevelObject(ctx, name, py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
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
	opts2 := py.DefaultContextOpts()
	opts2.SysPaths = []string{}
	ctx2 := py.NewContext(opts2)
	t.Cleanup(func() {
		if err := ctx2.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	if err := py.AddSiteDir(ctx2, site2); err != nil {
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
	opts := py.DefaultContextOptsForScript(script)
	if len(opts.SysPaths) == 0 || opts.SysPaths[0] != sub {
		t.Fatalf("script SysPaths[0] = %v, want %q", opts.SysPaths, sub)
	}
	ctx := py.NewContext(opts)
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
	relOpts := py.DefaultContextOptsForScript(filepath.Join("sub", "pp.py"))
	if len(relOpts.SysPaths) == 0 || relOpts.SysPaths[0] != sub {
		t.Errorf("relative script SysPaths[0] = %q, want %q", relOpts.SysPaths, sub)
	}
}

// TestSourcelessLoaderAndCustomLoader checks the SourcelessFileLoader
// surface and the generic loader path where a custom finder returns a spec
// whose loader provides create_module/exec_module.
func TestSourcelessLoaderAndCustomLoader(t *testing.T) {
	loader := py.NewSourcelessFileLoader("smod", "/tmp/smod.pyc")
	typeName, err := py.GetAttrString(loader.Type(), "__name__")
	if err != nil || typeName != py.Object(py.String("SourcelessFileLoader")) {
		t.Errorf("type name = %v, %v", typeName, err)
	}
	repr, err := py.ReprAsString(loader)
	if err != nil || len(repr) == 0 {
		t.Fatalf("ReprAsString(sourceless loader) failed: %q, %v", repr, err)
	}
	wantPrefix := "<_frozen_importlib_external.SourcelessFileLoader object at 0x"
	if len(repr) < len(wantPrefix) || repr[:len(wantPrefix)] != wantPrefix {
		t.Errorf("sourceless loader repr = %q", repr)
	}
	if doc, err := loader.GetDoc(nil); err != nil || doc != py.Object(py.None) {
		t.Errorf("SourcelessFileLoader.GetDoc = %v, %v", doc, err)
	}
	nameObj, err := py.GetAttrString(loader, "name")
	if err != nil || nameObj != py.Object(py.String("smod")) {
		t.Errorf("sourceless loader name = %v, %v", nameObj, err)
	}
	pathObj, err := py.GetAttrString(loader, "path")
	if err != nil || pathObj != py.Object(py.String("/tmp/smod.pyc")) {
		t.Errorf("sourceless loader path = %v, %v", pathObj, err)
	}
	fnAttr, err := py.GetAttrString(loader, "get_filename")
	if err != nil {
		t.Fatalf("get_filename lookup failed: %v", err)
	}
	fn, err := py.Call(fnAttr, py.Tuple{}, py.StringDict{})
	if err != nil || fn != py.Object(py.String("/tmp/smod.pyc")) {
		t.Errorf("sourceless get_filename = %v, %v", fn, err)
	}
	ipAttr, err := py.GetAttrString(loader, "is_package")
	if err != nil {
		t.Fatalf("is_package lookup failed: %v", err)
	}
	ip, err := py.Call(ipAttr, py.Tuple{py.String("smod")}, py.StringDict{})
	if err != nil || ip != py.Object(py.False) {
		t.Errorf("sourceless is_package = %v, %v", ip, err)
	}

	// SourceFileLoader.is_package is True for __init__.py and get_source
	// returns None for a path that cannot be read.
	pkgLoader := py.NewSourceFileLoader("pkg", filepath.Join("/tmp", "__init__.py"))
	ipAttr, err = py.GetAttrString(pkgLoader, "is_package")
	if err != nil {
		t.Fatalf("source is_package lookup failed: %v", err)
	}
	ip, err = py.Call(ipAttr, py.Tuple{py.String("pkg")}, py.StringDict{})
	if err != nil || ip != py.Object(py.True) {
		t.Errorf("source is_package(__init__.py) = %v, %v; want True", ip, err)
	}
	missingLoader := py.NewSourceFileLoader("missing", filepath.Join(t.TempDir(), "missing.py"))
	srcAttr, err := py.GetAttrString(missingLoader, "get_source")
	if err != nil {
		t.Fatalf("source get_source lookup failed: %v", err)
	}
	src, err := py.Call(srcAttr, py.Tuple{py.String("missing")}, py.StringDict{})
	if err != nil || src != py.Object(py.None) {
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
	if v, _ := loaded.Globals.Get("marker"); v != py.Object(py.Int(99)) {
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
	if _, err := py.ImportModuleLevelObject(ctx, "one_mod", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import one_mod failed: %v", err)
	}

	// Create a new module but restore the directory mtime so the cached
	// listing is stale in exactly the way invalidate_caches must repair.
	writeImportTestFile(t, dir, "two_mod.py", "v = 2\n")
	if err := os.Chtimes(dir, pinned, pinned); err != nil {
		t.Fatalf("Chtimes after write failed: %v", err)
	}
	_, err := py.ImportModuleLevelObject(ctx, "two_mod", py.NewStringDict(), py.NewStringDict(), nil, 0)
	if !py.IsException(py.ModuleNotFoundError, err) {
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
	cache, ok := cacheObj.(py.StringDict)
	if !ok {
		t.Fatalf("sys.path_importer_cache is %T, want dict", cacheObj)
	}
	if _, ok := cache.Get(dir); !ok {
		t.Fatalf("expected a cached finder for %q before invalidate_caches", dir)
	}
	cache.Set("relative_invalidate_probe", py.None)
	absNoneKey := filepath.Join(dir, "absent_abs_entry")
	cache.Set(absNoneKey, py.None)

	importlibObj, err := py.ImportModuleLevelObject(ctx, "importlib", py.NewStringDict(), py.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	invalidate, err := py.GetAttrString(importlibObj, "invalidate_caches")
	if err != nil {
		t.Fatalf("importlib has no invalidate_caches: %v", err)
	}
	if _, err := py.Call(invalidate, py.Tuple{}, py.StringDict{}); err != nil {
		t.Fatalf("invalidate_caches() failed: %v", err)
	}

	if v, ok := sysGlobals.Get("inv_called"); !ok || v != py.Object(py.Int(1)) {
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
	if _, err := py.ImportModuleLevelObject(ctx, "two_mod", py.NewStringDict(), py.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import two_mod after invalidate_caches failed: %v", err)
	}
}
