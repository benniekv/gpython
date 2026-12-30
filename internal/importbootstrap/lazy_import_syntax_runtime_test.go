// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 32 runtime wire-up: the lazy import syntax compiles to
// IMPORT_NAME mode 1, so `lazy import m` creates a LazyImport proxy that is
// resolved on first name load, `lazy from m import x` resolves to x, and a
// plain import keeps its eager behaviour. The lazy machinery itself is phase
// 15 (internal/python/lazy_import.go); these tests prove the parser, AST, compiler and VM
// are connected to it.

package importbootstrap_test

import (
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestLazyImportSyntaxRuntimeDeferred checks that a module-scope
// `lazy import` binds a LazyImport proxy without loading the module, and
// that loading the name reifies it into the module and sys.modules.
func TestLazyImportSyntaxRuntimeDeferred(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "lmod.py", "VALUE = 42\n")
	ctx := newImportTestContext(t, dir)

	mod := lazyTestRunScript(t, ctx, "lazy import lmod\n")
	bound, ok := mod.Globals.Get("lmod")
	if !ok {
		t.Fatal("lazy import did not bind lmod in module globals")
	}
	if _, isProxy := bound.(*importbootstrap.LazyImport); !isProxy {
		t.Fatalf("lmod binding is %T, want *importbootstrap.LazyImport", bound)
	}
	if !ctx.Store().IsLazyModule("lmod") {
		t.Error("lazy import syntax did not register lmod in sys.lazy_modules")
	}
	sysMods := sysModulesDict(t, ctx)
	if _, loaded := sysMods.Get("lmod"); loaded {
		t.Error("lazy import syntax loaded lmod into sys.modules eagerly")
	}

	// Loading the name resolves the proxy and replaces the global binding.
	ctx2 := newImportTestContext(t, dir)
	mod2 := lazyTestRunScript(t, ctx2, "lazy import lmod\nvalue = lmod.VALUE\n")
	if value, ok := mod2.Globals.Get("value"); !ok || value != pytypes.Object(pytypes.Int(42)) {
		t.Errorf("lmod.VALUE = %v (ok=%v), want 42", value, ok)
	}
	resolved, ok := mod2.Globals.Get("lmod")
	if !ok {
		t.Fatal("lmod binding disappeared after resolution")
	}
	if _, isModule := resolved.(*pytypes.Module); !isModule {
		t.Errorf("resolved lmod binding is %T, want *pytypes.Module", resolved)
	}
	if _, loaded := sysModulesDict(t, ctx2).Get("lmod"); !loaded {
		t.Error("resolved lazy import is absent from sys.modules")
	}
	if ctx2.Store().IsLazyModule("lmod") {
		t.Error("resolved lazy import remained in sys.lazy_modules")
	}
}

// TestLazyImportSyntaxRuntimeFromAndAlias checks the lazy from-import and
// aliased forms at runtime, and that a plain import at module scope stays
// eager.
func TestLazyImportSyntaxRuntimeFromAndAlias(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "lmod.py", "VALUE = 42\n")

	ctx := newImportTestContext(t, dir)
	mod := lazyTestRunScript(t, ctx, "lazy from lmod import VALUE\n")
	if value, ok := mod.Globals.Get("VALUE"); !ok || value != pytypes.Object(pytypes.Int(42)) {
		t.Errorf("lazy from import VALUE = %v (ok=%v), want 42", value, ok)
	}
	if _, loaded := sysModulesDict(t, ctx).Get("lmod"); !loaded {
		t.Error("lazy from import did not load lmod into sys.modules")
	}

	ctx2 := newImportTestContext(t, dir)
	mod2 := lazyTestRunScript(t, ctx2, "lazy import lmod as lm\nvalue = lm.VALUE\n")
	if value, ok := mod2.Globals.Get("value"); !ok || value != pytypes.Object(pytypes.Int(42)) {
		t.Errorf("lazy aliased import VALUE = %v (ok=%v), want 42", value, ok)
	}

	ctx3 := newImportTestContext(t, dir)
	mod3 := lazyTestRunScript(t, ctx3, "import lmod\n")
	bound, ok := mod3.Globals.Get("lmod")
	if !ok {
		t.Fatal("plain import did not bind lmod")
	}
	if _, isModule := bound.(*pytypes.Module); !isModule {
		t.Errorf("plain import binding is %T, want *pytypes.Module (eager)", bound)
	}
	if ctx3.Store().IsLazyModule("lmod") {
		t.Error("plain import registered lmod as a lazy module")
	}
}

// TestLazyImportSyntaxCompileRejects checks that the runtime Compile entry
// rejects an illegal placement with CPython's message rather than creating a
// proxy that fails at run time.
func TestLazyImportSyntaxCompileRejects(t *testing.T) {
	_, err := python.Compile("def f():\n    lazy import lmod\n", "<lazy_runtime>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Fatal("python.Compile accepted a lazy import inside a function")
	}
	typeName, text := lazyTestErrParts(t, err)
	if typeName != "SyntaxError" || text != "lazy import not allowed inside functions" {
		t.Errorf("Compile error = %s %q, want SyntaxError lazy import not allowed inside functions", typeName, text)
	}
}
