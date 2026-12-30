// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 12 import pipeline: the error types and texts, the
// __import__ return value rule, globals/locals handling, sys.modules caching
// and removal on failure, the parent/child relationship, relative import
// resolution, the __package__ calculation and the two import entry points.
//
// File-module probes live here (in a temp directory) because the Python test
// internal/pytypes/tests/import_pipeline.py must produce identical output under CPython
// and gpython and cannot create files that the frozen bootstrap might find
// differently.

package importbootstrap_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// newImportTestContext creates a context whose sys.path contains dirs.
func newImportTestContext(t *testing.T, dirs ...string) pytypes.Context {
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
func importTestErrorParts(t *testing.T, err error) (typeName, text, name string, path pytypes.Object) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*pytypes.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *pytypes.Exception", e.Value)
		}
	default:
		t.Fatalf("error is %T, want *pytypes.Exception or pytypes.ExceptionInfo", err)
	}
	typeName = exc.Base.Name
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	name = ""
	if nameObj, err := pytypes.GetAttrString(exc, "name"); err == nil {
		if s, ok := nameObj.(pytypes.String); ok {
			name = string(s)
		}
	}
	path = pytypes.Object(pytypes.None)
	if pathObj, err := pytypes.GetAttrString(exc, "path"); err == nil {
		path = pathObj
	}
	return typeName, text, name, path
}

// sysModulesDict returns the context's Python-visible sys.modules dict.
func sysModulesDict(t *testing.T, ctx pytypes.Context) pytypes.StringDict {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	obj, ok := sysMod.Globals.Get("modules")
	if !ok {
		t.Fatal("sys module has no modules attribute")
	}
	dict, ok := obj.(pytypes.StringDict)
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
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "nosuchmod_xyz", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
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
		if path != pytypes.Object(pytypes.None) {
			t.Errorf("path = %v, want None", path)
		}
		if !pytypes.IsException(pytypes.ImportError, err) {
			t.Error("ModuleNotFoundError is not an ImportError")
		}
	})

	t.Run("missing submodule", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.nosuchsub", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
		typeName, text, name, _ := importTestErrorParts(t, err)
		if typeName != "ModuleNotFoundError" || text != "No module named 'pkg.nosuchsub'" || name != "pkg.nosuchsub" {
			t.Errorf("got %s %q name=%q", typeName, text, name)
		}
	})

	t.Run("parent not a package", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "modx.sub", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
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
		globals := pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "__package__", Value: pytypes.None},
			pytypes.DictItem{Key: "__name__", Value: pytypes.String("__main__")},
		)
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "x", globals, pytypes.NewStringDict(), nil, 1)
		typeName, text, name, _ := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "attempted relative import with no known parent package" {
			t.Errorf("got %s %q", typeName, text)
		}
		if name != "" {
			t.Errorf("name = %q, want empty (None)", name)
		}
	})

	t.Run("relative beyond top-level", func(t *testing.T) {
		globals := pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "__package__", Value: pytypes.String("pkg")},
			pytypes.DictItem{Key: "__name__", Value: pytypes.String("pkg.mod")},
		)
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "x", globals, pytypes.NewStringDict(), nil, 2)
		typeName, text, _, _ := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "attempted relative import beyond top-level package" {
			t.Errorf("got %s %q", typeName, text)
		}
	})

	t.Run("sanity check values", func(t *testing.T) {
		_, err := importbootstrap.ImportModuleLevelObject(ctx, "", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "ValueError" || text != "Empty module name" {
			t.Errorf("empty name: got %s %q", typeName, text)
		}
		_, err = importbootstrap.ImportModuleLevelObject(ctx, "sys", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, -1)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "ValueError" || text != "level must be >= 0" {
			t.Errorf("negative level: got %s %q", typeName, text)
		}
		globals := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "__package__", Value: pytypes.Int(3)})
		_, err = importbootstrap.ImportModuleLevelObject(ctx, "sys", globals, pytypes.NewStringDict(), nil, 1)
		if typeName, text, _, _ := importTestErrorParts(t, err); typeName != "TypeError" || text != "package must be a string" {
			t.Errorf("bad package: got %s %q", typeName, text)
		}
	})

	t.Run("cannot import name file module", func(t *testing.T) {
		mod, err := importbootstrap.ImportModuleLevelObject(ctx, "modx", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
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
		if path != pytypes.Object(pytypes.String(wantPath)) {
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
		if path != pytypes.Object(pytypes.None) {
			t.Errorf("path = %v, want None", path)
		}
	})

	t.Run("cannot import name frozen module", func(t *testing.T) {
		// gpython's frozen importlib has no __file__ (phase 10 deviation),
		// so the origin is unknown location; CPython 3.15 would print the
		// source path because it sets __file__ on frozen modules.
		mod, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
		if err != nil {
			t.Fatalf("import importlib failed: %v", err)
		}
		_, err = importbootstrap.ImportFrom(ctx, mod, "nosuchattr")
		typeName, text, _, path := importTestErrorParts(t, err)
		if typeName != "ImportError" || text != "cannot import name 'nosuchattr' from 'importlib' (unknown location)" {
			t.Errorf("got %s %q", typeName, text)
		}
		if path != pytypes.Object(pytypes.None) {
			t.Errorf("path = %v, want None", path)
		}
	})

	t.Run("partially initialized circular import", func(t *testing.T) {
		dir2 := t.TempDir()
		aPath := writeImportTestFile(t, dir2, "circ_a.py", "from circ_b import thing\n")
		writeImportTestFile(t, dir2, "circ_b.py", "from circ_a import missing\n")
		ctx2 := newImportTestContext(t, dir2)
		_, err := importbootstrap.ImportModuleLevelObject(ctx2, "circ_a", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
		typeName, text, name, path := importTestErrorParts(t, err)
		want := "cannot import name 'missing' from partially initialized module 'circ_a'" +
			" (most likely due to a circular import) (" + aPath + ")"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q want %q", typeName, text, want)
		}
		if name != "circ_a" {
			t.Errorf("name = %q, want circ_a", name)
		}
		if path != pytypes.Object(pytypes.String(aPath)) {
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

	mod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import pkg.sub failed: %v", err)
	}
	top, ok := mod.(*pytypes.Module)
	if !ok {
		t.Fatalf("returned %T, want *pytypes.Module", mod)
	}
	if v, _ := top.Globals.Get("__name__"); v != pytypes.Object(pytypes.String("pkg")) {
		t.Errorf("empty fromlist returned %v, want top-level pkg", v)
	}
	// Parent/child side effect.
	subObj, ok := top.Globals.Get("sub")
	if !ok {
		t.Fatal("pkg has no sub attribute after importing pkg.sub")
	}
	subMod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("sub")}, 0)
	if err != nil {
		t.Fatalf("import pkg.sub with fromlist failed: %v", err)
	}
	if subMod != subObj {
		t.Errorf("non-empty fromlist returned %v, want pkg.sub", subMod)
	}

	// A dotted import through BuiltinImport returns the top-level package.
	res, err := importbootstrap.BuiltinImport(ctx, nil, pytypes.Tuple{
		pytypes.String("pkg.sub"), pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{},
	}, pytypes.StringDict{}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("BuiltinImport(pkg.sub) failed: %v", err)
	}
	if res != mod {
		t.Errorf("BuiltinImport(pkg.sub) = %v, want pkg", res)
	}

	// globals is ignored when level == 0.
	weirdGlobals := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__name__", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "__package__", Value: pytypes.Int(2)},
	)
	res, err = importbootstrap.BuiltinImport(ctx, nil, pytypes.Tuple{
		pytypes.String("sys"), weirdGlobals, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)}), pytypes.Tuple{},
	}, pytypes.StringDict{}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("level 0 import with weird globals failed: %v", err)
	}
	if m, ok := res.(*pytypes.Module); !ok || m == nil {
		t.Errorf("import sys returned %v", res)
	}

	// globals must be a dict when level > 0.
	_, err = importbootstrap.BuiltinImport(ctx, nil, pytypes.Tuple{
		pytypes.String("sys"), pytypes.Int(1), pytypes.NewStringDict(), pytypes.Tuple{}, pytypes.Int(1),
	}, pytypes.StringDict{}, pytypes.NewStringDict())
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
	mod, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("existing")}, 0)
	if err != nil {
		t.Fatalf("import pkg with existing attr failed: %v", err)
	}
	pkg := mod.(*pytypes.Module)
	if v, _ := pkg.Globals.Get("existing"); v != pytypes.Object(pytypes.String("yes")) {
		t.Errorf("pkg.existing = %v, want yes", v)
	}
	if _, ok := sysModulesDict(t, ctx).Get("pkg.existing"); ok {
		t.Error("pkg.existing was imported although pkg already had the attribute")
	}

	// A missing submodule in fromlist is swallowed by __import__.
	mod, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("nosuchsub")}, 0)
	if err != nil {
		t.Fatalf("__import__(pkg, fromlist=[nosuchsub]) errored: %v", err)
	}
	if mod != pytypes.Object(pkg) {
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
	mods.Set("pkg.halted", pytypes.None)
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("halted")}, 0)
	typeName, text, name, _ = importTestErrorParts(t, err)
	if typeName != "ModuleNotFoundError" || text != "import of pkg.halted halted; None in sys.modules" || name != "pkg.halted" {
		t.Errorf("got %s %q name=%q", typeName, text, name)
	}
	mods.Delete("pkg.halted")

	// '*' expands through __all__ when the module has one.
	mod, err = importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("*")}, 0)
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
	_, err = importbootstrap.ImportModuleLevelObject(ctx3, "pall", pytypes.NewStringDict(), pytypes.NewStringDict(), pytypes.Tuple{pytypes.String("*")}, 0)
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
	fake, err := importbootstrap.ImportModuleLevelObject(ctx2, "fake", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import fake failed: %v", err)
	}
	// Remove the attribute fake.x but put fake.x in sys.modules.
	fakeMod := fake.(*pytypes.Module)
	fakeMod.Globals.Delete("x")
	child := &pytypes.Module{
		ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "fake.x"}},
		Globals:    pytypes.NewStringDict(),
		Context:    ctx2,
	}
	mods2 := sysModulesDict(t, ctx2)
	mods2.Set("fake.x", child)
	got, err := importbootstrap.ImportFrom(ctx2, fakeMod, "x")
	if err != nil {
		t.Fatalf("ImportFrom fallback failed: %v", err)
	}
	if got != pytypes.Object(child) {
		t.Errorf("ImportFrom fallback = %v, want the sys.modules child", got)
	}
}
