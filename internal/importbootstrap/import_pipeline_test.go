// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 12 import pipeline: the error types and texts, the
// __import__ return value rule, globals/locals handling, sys.modules caching
// and removal on failure, the parent/child relationship, relative import
// resolution, the __package__ calculation and the two import entry points.
//
// File-module probes live here (in a temp directory) because the Python test
// internal/python/tests/import_pipeline.py must produce identical output under CPython
// and gpython and cannot create files that the frozen bootstrap might find
// differently.

package importbootstrap_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// newImportTestContext creates a context whose sys.path contains dirs.
func newImportTestContext(t *testing.T, dirs ...string) python.Context {
	t.Helper()
	opts := python.DefaultContextOpts()
	opts.SysPaths = append([]string(nil), dirs...)
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	return ctx
}

// writeImportTestFile writes a file (creating parent dirs) under dir.
func writeImportTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) failed: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) failed: %v", path, err)
	}
	return path
}

// importTestErrorParts extracts the exception type, str() text, .name and
// .path from a pipeline error.
func importTestErrorParts(t *testing.T, err error) (typeName, text, name string, path python.Object) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var exc *python.Exception
	switch e := err.(type) {
	case *python.Exception:
		exc = e
	case python.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*python.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *python.Exception", e.Value)
		}
	default:
		t.Fatalf("error is %T, want *python.Exception or python.ExceptionInfo", err)
	}
	typeName = exc.Base.Name
	text, strErr := python.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	name = ""
	if nameObj, err := python.GetAttrString(exc, "name"); err == nil {
		if s, ok := nameObj.(python.String); ok {
			name = string(s)
		}
	}
	path = python.Object(python.None)
	if pathObj, err := python.GetAttrString(exc, "path"); err == nil {
		path = pathObj
	}
	return typeName, text, name, path
}

// sysModulesDict returns the context's Python-visible sys.modules dict.
func sysModulesDict(t *testing.T, ctx python.Context) python.StringDict {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	obj, ok := sysMod.Globals.Get("modules")
	if !ok {
		t.Fatal("sys module has no modules attribute")
	}
	dict, ok := obj.(python.StringDict)
	if !ok {
		t.Fatalf("sys.modules is %T, want StringDict", obj)
	}
	return dict
}

// TestImportPipelineErrorTexts checks CPython 3.15's exact ImportError and
// ModuleNotFoundError types, texts and attributes.
func TestImportPipelineErrorTexts(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "modx.py", "x = 1\n")
	writeImportTestFile(t, dir, "pkg/__init__.py", "val = 1\n")
	ctx := newImportTestContext(t, dir)

	t.Run("missing top-level", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "nosuchmod_xyz", python.NewStringDict(), python.NewStringDict(), nil, 0)
		typeName, text, name, path := importTestErrorParts(t, err)
		if typeName != "ModuleNotFoundError" {
			t.Errorf("type = %s, want ModuleNotFoundError", typeName)
		}
		if text != "No module named 'nosuchmod_xyz'" {
			t.Errorf("text = %q", text)
		}
		if name != "nosuchmod_xyz" {
			t.Errorf("name = %q, want nosuchmod_xyz", name)
		}
		if path != python.Object(python.None) {
			t.Errorf("path = %v, want None", path)
		}
		if !python.IsException(python.ImportError, err) {
			t.Error("ModuleNotFoundError is not an ImportError")
		}
	})

	t.Run("missing submodule", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.nosuchsub", python.NewStringDict(), python.NewStringDict(), nil, 0)
		typeName, text, name, _ := importTestErrorParts(t, err)
		if typeName != "ModuleNotFoundError" || text != "No module named 'pkg.nosuchsub'" || name != "pkg.nosuchsub" {
			t.Errorf("got %s %q name=%q", typeName, text, name)
		}
	})

	t.Run("parent not a package", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "modx.sub", python.NewStringDict(), python.NewStringDict(), nil, 0)
		typeName, text, name, _ := importTestErrorParts(t, err)
		if typeName != "ModuleNotFoundError" {
			t.Errorf("type = %s, want ModuleNotFoundError", typeName)
		}
		if text != "No module named 'modx.sub'; 'modx' is not a package" {
			t.Errorf("text = %q", text)
		}
		if name != "modx.sub" {
			t.Errorf("name = %q, want modx.sub", name)
		}
	})

	t.Run("relative without parent package", func(t *testing.T) {
		globals := python.NewStringDictFromItems(
			python.DictItem{Key: "__package__", Value: python.None},
			python.DictItem{Key: "__name__", Value: python.String("__main__")},
		)
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "x", globals, python.NewStringDict(), nil, 1)
		typeName, text, name, _ := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "attempted relative import with no known parent package" {
			t.Errorf("got %s %q", typeName, text)
		}
		if name != "" {
			t.Errorf("name = %q, want empty (None)", name)
		}
	})

	t.Run("relative beyond top-level", func(t *testing.T) {
		globals := python.NewStringDictFromItems(
			python.DictItem{Key: "__package__", Value: python.String("pkg")},
			python.DictItem{Key: "__name__", Value: python.String("pkg.mod")},
		)
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "x", globals, python.NewStringDict(), nil, 2)
		typeName, text, _, _ := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "attempted relative import beyond top-level package" {
			t.Errorf("got %s %q", typeName, text)
		}
	})

	t.Run("sanity check values", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "", python.NewStringDict(), python.NewStringDict(), nil, 0)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "ValueError" || text != "Empty module name" {
			t.Errorf("empty name: got %s %q", typeName, text)
		}
		_, err = importbootstrap.ImportModuleLevelObject(ctx, "sys", python.NewStringDict(), python.NewStringDict(), nil, -1)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "ValueError" || text != "level must be >= 0" {
			t.Errorf("negative level: got %s %q", typeName, text)
		}
		globals := python.NewStringDictFromItems(python.DictItem{Key: "__package__", Value: python.Int(3)})
		_, err = importbootstrap.ImportModuleLevelObject(ctx, "sys", globals, python.NewStringDict(), nil, 1)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "TypeError" || text != "package must be a string" {
			t.Errorf("bad package: got %s %q", typeName, text)
		}
	})

	t.Run("cannot import name file module", func(t *testing.T) {
		mod, err := importbootstrap.ImportModuleLevelObject(ctx, "modx", python.NewStringDict(), python.NewStringDict(), nil, 0)
		if err != nil {
			t.Fatalf("import modx failed: %v", err)
		}
		_, err = importbootstrap.ImportFrom(ctx, mod, "nosuchattr")
		typeName, text, name, path := importTestErrorParts(t, err)
		wantPath := filepath.Join(dir, "modx.py")
		wantText := "cannot import name 'nosuchattr' from 'modx' (" + wantPath + ")"
		if typeName != "ImportError" || text != wantText {
			t.Errorf("got %s %q want %q", typeName, text, wantText)
		}
		if name != "modx" {
			t.Errorf("name = %q, want modx", name)
		}
		if path != python.Object(python.String(wantPath)) {
			t.Errorf("path = %v, want %q", path, wantPath)
		}
	})

	t.Run("cannot import name builtin module", func(t *testing.T) {
		sysMod, err := ctx.GetModule("sys")
		if err != nil {
			t.Fatalf("GetModule(sys) failed: %v", err)
		}
		_, err = importbootstrap.ImportFrom(ctx, sysMod, "nosuchattr")
		typeName, text, name, path := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "cannot import name 'nosuchattr' from 'sys' (unknown location)" {
			t.Errorf("got %s %q", typeName, text)
		}
		if name != "sys" {
			t.Errorf("name = %q, want sys", name)
		}
		if path != python.Object(python.None) {
			t.Errorf("path = %v, want None", path)
		}
	})

	t.Run("cannot import name frozen module", func(t *testing.T) {
		// gpython's frozen importlib has no __file__ (phase 10 deviation),
		// so the origin is unknown location; CPython 3.15 would print the
		// source path because it sets __file__ on frozen modules.
		mod, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", python.NewStringDict(), python.NewStringDict(), nil, 0)
		if err != nil {
			t.Fatalf("import importlib failed: %v", err)
		}
		_, err = importbootstrap.ImportFrom(ctx, mod, "nosuchattr")
		typeName, text, _, path := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "cannot import name 'nosuchattr' from 'importlib' (unknown location)" {
			t.Errorf("got %s %q", typeName, text)
		}
		if path != python.Object(python.None) {
			t.Errorf("path = %v, want None", path)
		}
	})

	t.Run("partially initialized circular import", func(t *testing.T) {
		dir2 := t.TempDir()
		aPath := writeImportTestFile(t, dir2, "circ_a.py", "from circ_b import thing\n")
		writeImportTestFile(t, dir2, "circ_b.py", "from circ_a import missing\n")
		ctx2 := newImportTestContext(t, dir2)
		_, err := importbootstrap.ImportModuleLevelObject(ctx2, "circ_a", python.NewStringDict(), python.NewStringDict(), nil, 0)
		typeName, text, name, path := importTestErrorParts(t, err)
		want := "cannot import name 'missing' from partially initialized module 'circ_a'" +
			" (most likely due to a circular import) (" + aPath + ")"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q want %q", typeName, text, want)
		}
		if name != "circ_a" {
			t.Errorf("name = %q, want circ_a", name)
		}
		if path != python.Object(python.String(aPath)) {
			t.Errorf("path = %v, want %q", path, aPath)
		}
	})
}

// TestImportReturnValueRule checks the empty/non-empty fromlist return rule,
// that globals is ignored at level 0, that locals is ignored, and that a
// submodule becomes an attribute of its parent.
func TestImportReturnValueRule(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "pkg/__init__.py", "val = 1\n")
	writeImportTestFile(t, dir, "pkg/sub.py", "subval = 2\n")
	ctx := newImportTestContext(t, dir)

	mod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import pkg.sub failed: %v", err)
	}
	top, ok := mod.(*python.Module)
	if !ok {
		t.Fatalf("returned %T, want *python.Module", mod)
	}
	if v, _ := top.Globals.Get("__name__"); v != python.Object(python.String("pkg")) {
		t.Errorf("empty fromlist returned %v, want top-level pkg", v)
	}
	// Parent/child side effect.
	subObj, ok := top.Globals.Get("sub")
	if !ok {
		t.Fatal("pkg has no sub attribute after importing pkg.sub")
	}
	subMod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("sub")}, 0)
	if err != nil {
		t.Fatalf("import pkg.sub with fromlist failed: %v", err)
	}
	if subMod != subObj {
		t.Errorf("non-empty fromlist returned %v, want pkg.sub", subMod)
	}

	// A dotted import through BuiltinImport returns the top-level package.
	res, err := importbootstrap.BuiltinImport(ctx, nil, python.Tuple{
		python.String("pkg.sub"), python.NewStringDict(), python.NewStringDict(), python.Tuple{},
	}, python.StringDict{}, python.NewStringDict())
	if err != nil {
		t.Fatalf("BuiltinImport(pkg.sub) failed: %v", err)
	}
	if res != mod {
		t.Errorf("BuiltinImport(pkg.sub) = %v, want pkg", res)
	}

	// globals is ignored when level == 0.
	weirdGlobals := python.NewStringDictFromItems(
		python.DictItem{Key: "__name__", Value: python.Int(1)},
		python.DictItem{Key: "__package__", Value: python.Int(2)},
	)
	res, err = importbootstrap.BuiltinImport(ctx, nil, python.Tuple{
		python.String("sys"), weirdGlobals, python.NewStringDictFromItems(python.DictItem{Key: "x", Value: python.Int(1)}), python.Tuple{},
	}, python.StringDict{}, python.NewStringDict())
	if err != nil {
		t.Fatalf("level 0 import with weird globals failed: %v", err)
	}
	if m, ok := res.(*python.Module); !ok || m == nil {
		t.Errorf("import sys returned %v", res)
	}

	// globals must be a dict when level > 0.
	_, err = importbootstrap.BuiltinImport(ctx, nil, python.Tuple{
		python.String("sys"), python.Int(1), python.NewStringDict(), python.Tuple{}, python.Int(1),
	}, python.StringDict{}, python.NewStringDict())
	typeName, text, _, _ := importTestErrorParts(t, err)
	if typeName != "TypeError" || text != "globals must be a dict" {
		t.Errorf("got %s %q, want TypeError globals must be a dict", typeName, text)
	}
}

// TestFromlistRules checks that an existing attribute wins over a submodule,
// that a missing submodule is swallowed by __import__ and then becomes an
// ImportError in IMPORT_FROM, that an explicit None in sys.modules re-raises,
// that __all__ expands for '*', and that IMPORT_FROM falls back to
// sys.modules.
func TestFromlistRules(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "pkg/__init__.py", "existing = 'yes'\n__all__ = ['sub']\n")
	writeImportTestFile(t, dir, "pkg/sub.py", "subval = 2\n")
	writeImportTestFile(t, dir, "pkg/existing.py", "wrong = 1\n")
	ctx := newImportTestContext(t, dir)

	// Importing pkg alone does not import pkg.existing.
	mod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("existing")}, 0)
	if err != nil {
		t.Fatalf("import pkg with existing attr failed: %v", err)
	}
	pkg := mod.(*python.Module)
	if v, _ := pkg.Globals.Get("existing"); v != python.Object(python.String("yes")) {
		t.Errorf("pkg.existing = %v, want yes", v)
	}
	if _, ok := sysModulesDict(t, ctx).Get("pkg.existing"); ok {
		t.Error("pkg.existing was imported although pkg already had the attribute")
	}

	// A missing submodule in fromlist is swallowed by __import__.
	mod, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("nosuchsub")}, 0)
	if err != nil {
		t.Fatalf("__import__(pkg, fromlist=[nosuchsub]) errored: %v", err)
	}
	if mod != python.Object(pkg) {
		t.Errorf("returned %v, want pkg", mod)
	}
	if _, ok := sysModulesDict(t, ctx).Get("pkg.nosuchsub"); ok {
		t.Error("failed pkg.nosuchsub remained in sys.modules")
	}
	// IMPORT_FROM then raises the cannot import name ImportError.
	_, err = importbootstrap.ImportFrom(ctx, pkg, "nosuchsub")
	typeName, text, name, _ := importTestErrorParts(t, err)
	wantText := "cannot import name 'nosuchsub' from 'pkg' (" + filepath.Join(dir, "pkg", "__init__.py") + ")"
	if typeName != "ImportError" || text != wantText || name != "pkg" {
		t.Errorf("got %s %q name=%q want %q", typeName, text, name, wantText)
	}

	// An explicit None in sys.modules makes the fromlist error propagate.
	mods := sysModulesDict(t, ctx)
	mods.Set("pkg.halted", python.None)
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("halted")}, 0)
	typeName, text, name, _ = importTestErrorParts(t, err)
	if typeName != "ModuleNotFoundError" || text != "import of pkg.halted halted; None in sys.modules" || name != "pkg.halted" {
		t.Errorf("got %s %q name=%q", typeName, text, name)
	}
	mods.Delete("pkg.halted")

	// '*' expands through __all__ when the module has one.
	mod, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("*")}, 0)
	if err != nil {
		t.Fatalf("fromlist '*' failed: %v", err)
	}
	_ = mod
	if obj, ok := pkg.Globals.Get("sub"); !ok || obj == nil {
		t.Error("fromlist '*' did not import pkg.sub")
	}
	// Re-import a fresh package to test __all__ without sub already imported.
	dir3 := t.TempDir()
	writeImportTestFile(t, dir3, "pall/__init__.py", "__all__ = ['child']\n")
	writeImportTestFile(t, dir3, "pall/child.py", "v = 1\n")
	ctx3 := newImportTestContext(t, dir3)
	_, err = importbootstrap.ImportModuleLevelObject(ctx3, "pall", python.NewStringDict(), python.NewStringDict(), python.Tuple{python.String("*")}, 0)
	if err != nil {
		t.Fatalf("fromlist '*' with __all__ failed: %v", err)
	}
	if _, ok := sysModulesDict(t, ctx3).Get("pall.child"); !ok {
		t.Error("fromlist '*' did not import pall.child from __all__")
	}

	// IMPORT_FROM falls back to sys.modules for a circular import.
	dir2 := t.TempDir()
	writeImportTestFile(t, dir2, "fake.py", "x = 1\n")
	ctx2 := newImportTestContext(t, dir2)
	fake, err := importbootstrap.ImportModuleLevelObject(ctx2, "fake", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import fake failed: %v", err)
	}
	// Remove the attribute fake.x but put fake.x in sys.modules.
	fakeMod := fake.(*python.Module)
	fakeMod.Globals.Delete("x")
	child := &python.Module{
		ModuleImpl: &python.ModuleImpl{Info: python.ModuleInfo{Name: "fake.x"}},
		Globals:    python.NewStringDict(),
		Context:    ctx2,
	}
	mods2 := sysModulesDict(t, ctx2)
	mods2.Set("fake.x", child)
	got, err := importbootstrap.ImportFrom(ctx2, fakeMod, "x")
	if err != nil {
		t.Fatalf("ImportFrom fallback failed: %v", err)
	}
	if got != python.Object(child) {
		t.Errorf("ImportFrom fallback = %v, want the sys.modules child", got)
	}
}

// TestSysModulesCacheAndFailureRemoval checks the sys.modules cache, the
// partially-initialized visibility rule, _initializing ordering, and that a
// failed module is removed so a later import retries it. It also checks the
// circular import visibility (two modules importing each other).
func TestSysModulesCacheAndFailureRemoval(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "seen.py", `
import sys
saw_self = "seen" in sys.modules
self_spec = sys.modules["seen"].__spec__
initializing_during_body = self_spec._initializing
`)
	writeImportTestFile(t, dir, "failmod.py", "raise ValueError('boom')\n")
	writeImportTestFile(t, dir, "circ_a.py", "import circ_b\n")
	writeImportTestFile(t, dir, "circ_b.py", "import sys\nsaw_a = 'circ_a' in sys.modules\n")
	ctx := newImportTestContext(t, dir)

	mod1, err := importbootstrap.ImportModuleLevelObject(ctx, "seen", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import seen failed: %v", err)
	}
	seen := mod1.(*python.Module)
	mods := sysModulesDict(t, ctx)
	if entry, ok := mods.Get("seen"); !ok || entry != python.Object(seen) {
		t.Errorf("sys.modules['seen'] = %v, %v; want the module", entry, ok)
	}
	if v, _ := seen.Globals.Get("saw_self"); v != python.Object(python.True) {
		t.Errorf("module body did not see itself in sys.modules: %v", v)
	}
	if v, _ := seen.Globals.Get("initializing_during_body"); v != python.Object(python.True) {
		t.Errorf("_initializing was not True during module body: %v", v)
	}
	specObj, _ := seen.Globals.Get("__spec__")
	spec := specObj.(*importbootstrap.ModuleSpec)
	if spec.Initializing {
		t.Error("spec._initializing is still True after the import finished")
	}

	// A second import returns the cached module object, not a fresh one.
	mod2, err := importbootstrap.ImportModuleLevelObject(ctx, "seen", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("second import seen failed: %v", err)
	}
	if mod2 != mod1 {
		t.Errorf("second import created a new module: %v != %v", mod2, mod1)
	}

	// Failed import leaves no sys.modules entry and can be retried.
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "failmod", python.NewStringDict(), python.NewStringDict(), nil, 0)
	typeName, text, _, _ := importTestErrorParts(t, err)
	if typeName != "ValueError" || text != "boom" {
		t.Errorf("failed import gave %s %q, want ValueError boom", typeName, text)
	}
	if _, ok := mods.Get("failmod"); ok {
		t.Error("failed module remained in sys.modules")
	}
	if _, err := ctx.GetModule("failmod"); err == nil {
		t.Error("failed module remained in the context module store")
	}
	writeImportTestFile(t, dir, "failmod.py", "fixed = True\n")
	mod3, err := importbootstrap.ImportModuleLevelObject(ctx, "failmod", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("retry of failmod after fixing it failed: %v", err)
	}
	if v, _ := mod3.(*python.Module).Globals.Get("fixed"); v != python.Object(python.True) {
		t.Errorf("retried module fixed = %v, want True", v)
	}

	// Circular imports see the partially initialized other module.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "circ_a", python.NewStringDict(), python.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("circular import failed: %v", err)
	}
	circBObj, ok := mods.Get("circ_b")
	if !ok {
		t.Fatal("circ_b is not in sys.modules")
	}
	if v, _ := circBObj.(*python.Module).Globals.Get("saw_a"); v != python.Object(python.True) {
		t.Errorf("circ_b did not see circ_a in sys.modules: %v", v)
	}
}

// TestPackageCalculation checks __package__ of a script __main__, of
// top-level and package file modules, and the precedence __package__ over
// __spec__.parent with fallbacks from __spec__.parent and __name__/__path__.
func TestPackageCalculation(t *testing.T) {
	dir := t.TempDir()
	script := writeImportTestFile(t, dir, "script.py", "value = 1\n")
	writeImportTestFile(t, dir, "topmod.py", "x = 1\n")
	writeImportTestFile(t, dir, "pkg/__init__.py", "y = 1\n")
	writeImportTestFile(t, dir, "pkg/mod.py", "z = 1\n")
	writeImportTestFile(t, dir, "a/__init__.py", "p = 1\n")
	writeImportTestFile(t, dir, "a/x.py", "w = 1\n")
	ctx := newImportTestContext(t, dir)

	// A script run as __main__ has __package__ None and __spec__ None.
	scriptMod, err := python.RunFile(ctx, script, python.CompileOpts{}, nil)
	if err != nil {
		t.Fatalf("RunFile(script) failed: %v", err)
	}
	if v, _ := scriptMod.Globals.Get("__package__"); v != python.Object(python.None) {
		t.Errorf("script __package__ = %v, want None", v)
	}
	if v, _ := scriptMod.Globals.Get("__spec__"); v != python.Object(python.None) {
		t.Errorf("script __spec__ = %v, want None", v)
	}
	if v, _ := scriptMod.Globals.Get("__name__"); v != python.Object(python.String("__main__")) {
		t.Errorf("script __name__ = %v, want __main__", v)
	}

	expectPackage := func(t *testing.T, name, want string) *python.Module {
		t.Helper()
		obj, err := importbootstrap.ImportModuleLevelObject(ctx, name, python.NewStringDict(), python.NewStringDict(), nil, 0)
		if err != nil {
			t.Fatalf("import %s failed: %v", name, err)
		}
		m, ok := obj.(*python.Module)
		if !ok {
			t.Fatalf("import %s returned %T", name, obj)
		}
		if v, _ := m.Globals.Get("__package__"); v != python.Object(python.String(want)) {
			t.Errorf("%s __package__ = %v, want %q", name, v, want)
		}
		return m
	}
	expectPackage(t, "topmod", "")
	pkg := expectPackage(t, "pkg", "pkg")
	_ = pkg
	expectPackage(t, "pkg.mod", "pkg")

	// __package__ takes precedence over __spec__.parent.
	otherSpec := importbootstrap.NewModuleSpec("other.mod", nil, nil, nil, nil)
	globals := python.NewStringDictFromItems(
		python.DictItem{Key: "__package__", Value: python.String("pkg")},
		python.DictItem{Key: "__spec__", Value: otherSpec},
		python.DictItem{Key: "__name__", Value: python.String("pkg.mod")},
	)
	obj, err := importbootstrap.ImportModuleLevelObject(ctx, "mod", globals, python.NewStringDict(), nil, 1)
	if err != nil {
		t.Fatalf("relative import using __package__ failed: %v", err)
	}
	if v, _ := obj.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("pkg.mod")) {
		t.Errorf("resolved module = %v, want pkg.mod", v)
	}

	// Level 2 walks up one package from a subpackage's __package__.
	writeImportTestFile(t, dir, "pkg/sub/__init__.py", "s = 1\n")
	globals = python.NewStringDictFromItems(
		python.DictItem{Key: "__package__", Value: python.String("pkg.sub")},
		python.DictItem{Key: "__name__", Value: python.String("pkg.sub.mod")},
	)
	obj, err = importbootstrap.ImportModuleLevelObject(ctx, "mod", globals, python.NewStringDict(), nil, 2)
	if err != nil {
		t.Fatalf("level 2 relative import failed: %v", err)
	}
	if v, _ := obj.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("pkg.mod")) {
		t.Errorf("level 2 resolved module = %v, want pkg.mod", v)
	}

	// Without __package__, __spec__.parent is used.
	globals = python.NewStringDictFromItems(
		python.DictItem{Key: "__package__", Value: python.None},
		python.DictItem{Key: "__spec__", Value: otherSpec},
		python.DictItem{Key: "__name__", Value: python.String("anything")},
	)
	// otherSpec.parent is "other", but we do not have other/mod.py; use a
	// spec whose parent is pkg instead.
	pkgSpec := importbootstrap.NewModuleSpec("pkg.placeholder", nil, nil, nil, nil)
	globals.Set("__spec__", pkgSpec)
	obj, err = importbootstrap.ImportModuleLevelObject(ctx, "mod", globals, python.NewStringDict(), nil, 1)
	if err != nil {
		t.Fatalf("relative import using __spec__.parent failed: %v", err)
	}
	if v, _ := obj.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("pkg.mod")) {
		t.Errorf("resolved module = %v, want pkg.mod", v)
	}

	// Without __package__ or __spec__, __name__ minus the last component.
	globals = python.NewStringDictFromItems(
		python.DictItem{Key: "__package__", Value: python.None},
		python.DictItem{Key: "__spec__", Value: python.None},
		python.DictItem{Key: "__name__", Value: python.String("a.b")},
	)
	obj, err = importbootstrap.ImportModuleLevelObject(ctx, "x", globals, python.NewStringDict(), nil, 1)
	if err != nil {
		t.Fatalf("relative import from __name__ fallback failed: %v", err)
	}
	if v, _ := obj.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("a.x")) {
		t.Errorf("resolved module = %v, want a.x", v)
	}

	// With a __path__ key the fallback keeps the whole __name__.
	globals = python.NewStringDictFromItems(
		python.DictItem{Key: "__package__", Value: python.None},
		python.DictItem{Key: "__spec__", Value: python.None},
		python.DictItem{Key: "__name__", Value: python.String("a")},
		python.DictItem{Key: "__path__", Value: python.NewList()},
	)
	obj, err = importbootstrap.ImportModuleLevelObject(ctx, "x", globals, python.NewStringDict(), nil, 1)
	if err != nil {
		t.Fatalf("relative import from package __name__ fallback failed: %v", err)
	}
	if v, _ := obj.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("a.x")) {
		t.Errorf("resolved module = %v, want a.x", v)
	}
}

// TestImportModuleEntryPointAgrees checks importlib.import_module returns the
// named module itself (including a dotted one) through the same pipeline as
// __import__, and reports the same errors.
func TestImportModuleEntryPointAgrees(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "pkg/__init__.py", "val = 1\n")
	writeImportTestFile(t, dir, "pkg/sub.py", "subval = 2\n")
	ctx := newImportTestContext(t, dir)

	importlibObj, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	importlibMod := importlibObj.(*python.Module)
	attr, err := python.GetAttrString(importlibMod, "import_module")
	if err != nil {
		t.Fatalf("importlib has no import_module: %v", err)
	}
	// import_module('pkg.sub') returns the named module pkg.sub.
	res, err := python.Call(attr, python.Tuple{python.String("pkg.sub")}, python.StringDict{})
	if err != nil {
		t.Fatalf("import_module(pkg.sub) failed: %v", err)
	}
	sub := res.(*python.Module)
	if v, _ := sub.Globals.Get("__name__"); v != python.Object(python.String("pkg.sub")) {
		t.Errorf("import_module returned %v, want pkg.sub", v)
	}

	// __import__('pkg.sub') returns the top-level package instead.
	res, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("__import__(pkg.sub) failed: %v", err)
	}
	if v, _ := res.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("pkg")) {
		t.Errorf("__import__ returned %v, want pkg", v)
	}

	// Errors agree character for character.
	_, err = python.Call(attr, python.Tuple{python.String("nosuchmod_xyz")}, python.StringDict{})
	typeName, text, name, _ := importTestErrorParts(t, err)
	if typeName != "ModuleNotFoundError" || text != "No module named 'nosuchmod_xyz'" || name != "nosuchmod_xyz" {
		t.Errorf("import_module missing: got %s %q name=%q", typeName, text, name)
	}

	// A relative import through import_module uses package as the anchor.
	res, err = python.Call(attr, python.Tuple{python.String(".sub"), python.String("pkg")}, python.StringDict{})
	if err != nil {
		t.Fatalf("import_module(.sub, package=pkg) failed: %v", err)
	}
	if v, _ := res.(*python.Module).Globals.Get("__name__"); v != python.Object(python.String("pkg.sub")) {
		t.Errorf("relative import_module returned %v, want pkg.sub", v)
	}

	// Missing package for a relative import is a TypeError.
	_, err = python.Call(attr, python.Tuple{python.String(".sub")}, python.StringDict{})
	typeName, text, _, _ = importTestErrorParts(t, err)
	if typeName != "TypeError" || !strings.Contains(text, "the 'package' argument is required") {
		t.Errorf("relative import_module without package: got %s %q", typeName, text)
	}
}
