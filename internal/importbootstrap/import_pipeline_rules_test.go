// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The sys.modules cache, package calculation and import_module entry
// point tests for the import pipeline.
package importbootstrap_test

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"strings"
	"testing"
)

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
