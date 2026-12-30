// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// IMPORT_FROM, pending lazy submodule registration and
// FindAndLoadLazySubmodule tests for the PEP 810 lazy import runtime.
package importbootstrap_test

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"strings"
	"testing"
)

// TestLazyImportFromResolutionAndBinding checks IMPORT_FROM on a lazy proxy:
// the real import runs, the attribute is returned, sys.modules gains the
// module, and the resolved module replaces a matching globals binding on name
// load so a second access does not re-import.
func TestLazyImportFromResolutionAndBinding(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "lmod.py", "VALUE = 42\n")
	writeImportTestFile(t, dir, "lmod2.py", "OTHER = 9\n")
	writeImportTestFile(t, dir, "lmod3.py", "THIRD = 3\n")
	ctx := newImportTestContext(t, dir)

	globals := pytypes.NewStringDict()
	globals.Set("__name__", pytypes.String("__main__"))
	globals.Set("__package__", pytypes.String(""))

	// IMPORT_NAME in lazy mode with a fromlist creates a proxy but does not
	// import; IMPORT_FROM resolves it and looks up the attribute.
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "lmod", globals, globals,
		pytypes.Tuple{pytypes.String("VALUE")}, 0, true, true)
	if err != nil || !isLazy {
		t.Fatalf("ImportNameLazy failed: isLazy=%v err=%v", isLazy, err)
	}
	proxy, ok := obj.(*importbootstrap.LazyImport)
	if !ok {
		t.Fatalf("proxy is %T, want *importbootstrap.LazyImport", obj)
	}
	sysMods := sysModulesDict(t, ctx)
	if _, ok := sysMods.Get("lmod"); ok {
		t.Error("lazy IMPORT_NAME imported lmod eagerly")
	}
	value, err := importbootstrap.ImportFrom(ctx, proxy, "VALUE")
	if err != nil {
		t.Fatalf("ImportFrom(proxy, VALUE) failed: %v", err)
	}
	if value != pytypes.Object(pytypes.Int(42)) {
		t.Errorf("ImportFrom(proxy, VALUE) = %v, want 42", value)
	}
	if _, ok := sysMods.Get("lmod"); !ok {
		t.Error("IMPORT_FROM resolution did not add lmod to sys.modules")
	}
	if ctx.Store().IsLazyModule("lmod") || ctx.Store().IsLazyModule("lmod.VALUE") {
		t.Error("lazy_modules entries remained after IMPORT_FROM resolution")
	}

	// A module that cannot be imported propagates ModuleNotFoundError.
	missing, _, err := importbootstrap.ImportNameLazy(ctx, "nosuch_lazy_mod", globals, globals,
		pytypes.Tuple{pytypes.String("X")}, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy(nosuch) failed: %v", err)
	}
	if _, err := importbootstrap.ImportFrom(ctx, missing.(*importbootstrap.LazyImport), "X"); err == nil {
		t.Fatal("ImportFrom on a missing lazy module did not fail")
	} else if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("missing lazy module error type = %s, want ModuleNotFoundError", typeName)
	}

	// ReifyLazyImport resolves and replaces the proxy in the namespace.
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "lmod2", globals, globals, pytypes.None, 0, true, true)
	if err != nil || !isLazy {
		t.Fatalf("ImportNameLazy(lmod2) failed: isLazy=%v err=%v", isLazy, err)
	}
	proxy2 := obj.(*importbootstrap.LazyImport)
	globals.Set("lmod2", proxy2)
	resolved, err := importbootstrap.ReifyLazyImport(ctx, proxy2, "lmod2", globals)
	if err != nil {
		t.Fatalf("ReifyLazyImport failed: %v", err)
	}
	mod2, ok := resolved.(*pytypes.Module)
	if !ok {
		t.Fatalf("resolved lmod2 is %T, want *pytypes.Module", resolved)
	}
	bound, ok := globals.Get("lmod2")
	if !ok || bound != pytypes.Object(mod2) {
		t.Errorf("globals[lmod2] = %v, want the resolved module", bound)
	}
	if sysEntry, ok := sysMods.Get("lmod2"); !ok || sysEntry != pytypes.Object(mod2) {
		t.Errorf("sys.modules[lmod2] = %v, want the resolved module", sysEntry)
	}
	again, err := importbootstrap.ResolveLazyImport(ctx, proxy2)
	if err != nil {
		t.Fatalf("second ResolveLazyImport failed: %v", err)
	}
	if again != pytypes.Object(mod2) {
		t.Error("second resolution returned a different module object")
	}

	// A module-scope import in "all" mode stores the proxy in globals; loading
	// the name reifies it and binds the module so a second load is the module.
	ctx2 := newImportTestContext(t, dir)
	if err := ctx2.Store().SetLazyImportsMode("all"); err != nil {
		t.Fatalf("SetLazyImportsMode all failed: %v", err)
	}
	mod := lazyTestRunScript(t, ctx2, "import lmod3\n")
	raw, ok := mod.Globals.Get("lmod3")
	if !ok {
		t.Fatal("lmod3 not bound in globals")
	}
	if _, isProxy := raw.(*importbootstrap.LazyImport); !isProxy {
		t.Fatalf("globals[lmod3] is %T, want *importbootstrap.LazyImport before name load", raw)
	}
	code, err := python.Compile("bound = lmod3\n", "<lazy_import_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	if _, err := ctx2.RunCode(code, mod.Globals, mod.Globals, nil); err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	raw, ok = mod.Globals.Get("lmod3")
	if !ok {
		t.Fatal("lmod3 disappeared from globals")
	}
	mod3, ok := raw.(*pytypes.Module)
	if !ok {
		t.Fatalf("globals[lmod3] after name load is %T, want *pytypes.Module", raw)
	}
	boundObj, ok := mod.Globals.Get("bound")
	if !ok || boundObj != pytypes.Object(mod3) {
		t.Errorf("bound = %v, want the resolved lmod3 module", boundObj)
	}
	sysMods2 := sysModulesDict(t, ctx2)
	if entry, ok := sysMods2.Get("lmod3"); !ok || entry != pytypes.Object(mod3) {
		t.Errorf("sys.modules[lmod3] = %v, want the resolved module", entry)
	}
	if ctx2.Store().IsLazyModule("lmod3") {
		t.Error("lmod3 remained in lazy_modules after name load")
	}
}

// TestLazySubmoduleRegistrationAndBinding checks the pending parent/child
// declaration created for a dotted lazy import: resolving the root loads the
// top-level package only, leaves the child pending, and attribute access on
// the parent imports and binds the child into the module dictionary.
func TestLazySubmoduleRegistrationAndBinding(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "pkg/__init__.py", "# package\n")
	writeImportTestFile(t, dir, "pkg/sub.py", "VALUE = 5\n")
	ctx := newImportTestContext(t, dir)
	if err := ctx.Store().SetLazyImportsMode("all"); err != nil {
		t.Fatalf("SetLazyImportsMode all failed: %v", err)
	}
	mod := lazyTestRunScript(t, ctx, "import pkg.sub\n")
	raw, ok := mod.Globals.Get("pkg")
	if !ok {
		t.Fatal("pkg is not bound in globals")
	}
	proxy, ok := raw.(*importbootstrap.LazyImport)
	if !ok {
		t.Fatalf("globals[pkg] is %T, want *importbootstrap.LazyImport", raw)
	}
	sysMods := sysModulesDict(t, ctx)
	if _, ok := sysMods.Get("pkg"); ok {
		t.Error("pkg imported eagerly")
	}
	if _, ok := sysMods.Get("pkg.sub"); ok {
		t.Error("pkg.sub imported eagerly")
	}
	if !ctx.Store().IsLazyModule("pkg.sub") {
		t.Error("pkg.sub is not in sys.lazy_modules")
	}

	// Resolving the root gives the top-level package, not pkg.sub.
	resolved, err := importbootstrap.ReifyLazyImport(ctx, proxy, "pkg", mod.Globals)
	if err != nil {
		t.Fatalf("ReifyLazyImport(pkg) failed: %v", err)
	}
	pkg, ok := resolved.(*pytypes.Module)
	if !ok {
		t.Fatalf("resolved pkg is %T, want *pytypes.Module", resolved)
	}
	if _, ok := sysMods.Get("pkg"); !ok {
		t.Error("pkg is not in sys.modules after root resolution")
	}
	if _, ok := sysMods.Get("pkg.sub"); ok {
		t.Error("root resolution imported pkg.sub eagerly")
	}
	if !ctx.Store().IsLazyModule("pkg.sub") {
		t.Error("pkg.sub was dropped from lazy_modules before its attribute import")
	}

	// Accessing the child attribute imports pkg.sub and binds it on pkg.
	childObj, err := pytypes.GetAttrString(pkg, "sub")
	if err != nil {
		t.Fatalf("GetAttrString(pkg, sub) failed: %v", err)
	}
	sub, ok := childObj.(*pytypes.Module)
	if !ok {
		t.Fatalf("pkg.sub is %T, want *pytypes.Module", childObj)
	}
	if entry, ok := sysMods.Get("pkg.sub"); !ok || entry != pytypes.Object(sub) {
		t.Errorf("sys.modules[pkg.sub] = %v, want %v", entry, sub)
	}
	if dictEntry, ok := pkg.Globals.Get("sub"); !ok || dictEntry != pytypes.Object(sub) {
		t.Errorf("pkg dictionary sub = %v, want %v", dictEntry, sub)
	}
	if ctx.Store().IsLazyModule("pkg.sub") {
		t.Error("pkg.sub remained in lazy_modules after binding")
	}
	again, err := pytypes.GetAttrString(pkg, "sub")
	if err != nil || again != pytypes.Object(sub) {
		t.Errorf("second pkg.sub lookup = %v, %v", again, err)
	}

	// A second context checks SetLazyAttributes dropping the pending entry:
	// once cleared, the child attribute is no longer auto-imported.
	ctx2 := newImportTestContext(t, dir)
	if err := ctx2.Store().SetLazyImportsMode("all"); err != nil {
		t.Fatalf("SetLazyImportsMode all failed: %v", err)
	}
	mod2 := lazyTestRunScript(t, ctx2, "import pkg.sub\n")
	raw2, ok := mod2.Globals.Get("pkg")
	if !ok {
		t.Fatal("pkg not bound in second context")
	}
	proxy2 := raw2.(*importbootstrap.LazyImport)
	if _, err := importbootstrap.ReifyLazyImport(ctx2, proxy2, "pkg", mod2.Globals); err != nil {
		t.Fatalf("second context ReifyLazyImport failed: %v", err)
	}
	if !ctx2.Store().IsLazyModule("pkg.sub") {
		t.Error("second context did not register pkg.sub")
	}
	if err := importbootstrap.SetLazyAttributes(ctx2, pytypes.None, "pkg.sub"); err != nil {
		t.Fatalf("SetLazyAttributes failed: %v", err)
	}
	if ctx2.Store().IsLazyModule("pkg.sub") {
		t.Error("SetLazyAttributes did not discard pkg.sub from lazy_modules")
	}
	pkgObj, err := ctx2.GetModule("pkg")
	if err != nil {
		t.Fatalf("GetModule(pkg) failed: %v", err)
	}
	if _, err := pytypes.GetAttrString(pkgObj, "sub"); err == nil {
		t.Error("pkg.sub still loaded after SetLazyAttributes cleared pending entry")
	} else if typeName, _ := lazyTestErrParts(t, err); typeName != "AttributeError" {
		t.Errorf("cleared pending lookup error = %s, want AttributeError", typeName)
	}
}

// TestFindAndLoadLazySubmodule checks that the lazy_submodule=True path
// returns nil with no error for a missing specifier or a non-package parent,
// while the ordinary import still raises ModuleNotFoundError.
func TestFindAndLoadLazySubmodule(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "pkg/__init__.py", "# package\n")
	writeImportTestFile(t, dir, "pkg/sub.py", "VALUE = 1\n")
	writeImportTestFile(t, dir, "plain.py", "X = 1\n")
	ctx := newImportTestContext(t, dir)

	for _, name := range []string{"nosuch_lazy_mod", "pkg.missing", "plain.child"} {
		mod, err := importbootstrap.FindAndLoadLazySubmodule(ctx, name)
		if err != nil {
			t.Errorf("FindAndLoadLazySubmodule(%q) error = %v, want nil", name, err)
		}
		if mod != nil {
			t.Errorf("FindAndLoadLazySubmodule(%q) = %v, want nil", name, mod)
		}
	}

	// The ordinary path raises ModuleNotFoundError for the same names.
	_, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.missing", pytypes.StringDict{}, pytypes.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of pkg.missing did not fail")
	}
	if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("normal import error = %s, want ModuleNotFoundError", typeName)
	}
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "plain.child", pytypes.StringDict{}, pytypes.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of plain.child did not fail")
	}
	typeName, text := lazyTestErrParts(t, err)
	if typeName != "ModuleNotFoundError" || !strings.Contains(text, "is not a package") {
		t.Errorf("non-package import error = %s %q", typeName, text)
	}

	// An existing child loads normally through the lazy_submodule path too.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.StringDict{}, pytypes.StringDict{}, nil, 0); err != nil {
		t.Fatalf("import pkg failed: %v", err)
	}
	mod, err := importbootstrap.FindAndLoadLazySubmodule(ctx, "pkg.sub")
	if err != nil || mod == nil {
		t.Fatalf("FindAndLoadLazySubmodule(pkg.sub) = %v, %v, want a module", mod, err)
	}
	if mod.ModuleImpl == nil || mod.ModuleImpl.Info.Name != "pkg.sub" {
		t.Errorf("loaded module name = %+v, want pkg.sub", mod.ModuleImpl)
	}
}
