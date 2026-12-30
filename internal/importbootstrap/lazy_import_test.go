// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 15, the PEP 810 lazy import runtime: the LazyImport proxy
// type, IMPORT_NAME's lazy decision and IMPORT_FROM resolution with the
// globals binding, the sys lazy-imports surface and its validation texts,
// the lazy submodule registration and binding on a module, and
// _find_and_load(..., lazy_submodule=True) returning None for a missing
// specifier.
//
// File fixtures live in temp directories; the Python-level differential
// check is internal/python/tests/lazy_import.python.

package importbootstrap_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// lazyTestErrParts returns the exception type name and str() text of err.
func lazyTestErrParts(t *testing.T, err error) (typeName, text string) {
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
	text, strErr := python.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return exc.Base.Name, text
}

// lazyTestCallable is a Go callable used as a lazy imports filter callback.
type lazyTestCallable struct {
	allow    bool
	calls    int
	callArgs python.Tuple
}

// Type returns ObjectType so the callable is a plain Python object.
func (c *lazyTestCallable) Type() *python.Type { return python.ObjectType }

// M__call__ records the arguments and returns allow as a Python bool.
func (c *lazyTestCallable) M__call__(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	c.calls++
	c.callArgs = args
	return python.NewBool(c.allow), nil
}

// lazyTestRunScript compiles and runs src in a fresh module of ctx and returns
// the module so its globals can be inspected.
func lazyTestRunScript(t *testing.T, ctx python.Context, src string) *python.Module {
	t.Helper()
	code, err := python.Compile(src, "<lazy_import_test>", python.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	mod, err := python.RunCode(ctx, code, "<lazy_import_test>", nil)
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod
}

// lazyTestSysCall calls a named sys module function with args and kwargs.
func lazyTestSysCall(t *testing.T, ctx python.Context, name string, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	fn, err := python.GetAttrString(sysMod, name)
	if err != nil {
		t.Fatalf("sys.%s lookup failed: %v", name, err)
	}
	return python.Call(fn, args, kwargs)
}

// TestLazyImportTypeAndDecision checks the LazyImport type and the
// ImportNameLazy decision rules: normal mode is eager, "all" makes a
// module-level import lazy, mode 1 is lazy regardless of the mode, and
// outside module scope a lazy import raises SyntaxError.
func TestLazyImportTypeAndDecision(t *testing.T) {
	ctx := newImportTestContext(t)

	if importbootstrap.LazyImportType.Name != "lazy_import" {
		t.Errorf("LazyImportType.Name = %q, want lazy_import", importbootstrap.LazyImportType.Name)
	}
	_, err := python.Call(importbootstrap.LazyImportType, python.Tuple{}, python.StringDict{})
	if typeName, text := lazyTestErrParts(t, err); typeName != "TypeError" ||
		text != "cannot create 'lazy_import' instances" {
		t.Errorf("constructing LazyImportType: %s %q", typeName, text)
	}

	globals := python.NewStringDict()
	globals.Set("__name__", python.String("__main__"))
	globals.Set("__package__", python.String(""))

	// Default mode "normal" leaves a plain module-scope import eager.
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "math", globals, globals, python.None, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy eager decision failed: %v", err)
	}
	if isLazy || obj != nil {
		t.Errorf("normal mode plain import: (obj=%v, lazy=%v), want (nil, false)", obj, isLazy)
	}

	// "all" mode makes an eligible module-scope import lazy.
	if err := ctx.Store().SetLazyImportsMode("all"); err != nil {
		t.Fatalf("SetLazyImportsMode(all) failed: %v", err)
	}
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, python.None, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy all-mode failed: %v", err)
	}
	if !isLazy {
		t.Fatal("all-mode module-scope import was not lazy")
	}
	lz, ok := obj.(*importbootstrap.LazyImport)
	if !ok {
		t.Fatalf("proxy is %T, want *importbootstrap.LazyImport", obj)
	}
	if lz.Name != "math" || lz.Level != 0 || lz.AbsName != "math" {
		t.Errorf("proxy fields = Name %q Level %d AbsName %q, want math/0/math",
			lz.Name, lz.Level, lz.AbsName)
	}
	if lz.Type() != importbootstrap.LazyImportType {
		t.Errorf("proxy Type() = %v, want LazyImportType", lz.Type())
	}
	if !ctx.Store().IsLazyModule("math") {
		t.Error("math is not registered in sys.lazy_modules")
	}
	if _, ok := globals.Get("math"); ok {
		t.Error("ImportNameLazy bound the proxy in globals; IMPORT_NAME leaves binding to STORE_NAME")
	}

	// Mode 1 is lazy even in "normal" mode, and a negative level is rejected
	// with ValueError "level must be >= 0".
	if err := ctx.Store().SetLazyImportsMode("normal"); err != nil {
		t.Fatalf("SetLazyImportsMode(normal) failed: %v", err)
	}
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, python.None, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy mode 1 failed: %v", err)
	}
	if !isLazy {
		t.Fatal("mode 1 import was not lazy in normal mode")
	}
	if _, ok := obj.(*importbootstrap.LazyImport); !ok {
		t.Fatalf("mode 1 proxy is %T, want *importbootstrap.LazyImport", obj)
	}

	if _, _, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, python.None, -1, true, true); err == nil {
		t.Fatal("negative level did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "ValueError" || text != "level must be >= 0" {
		t.Errorf("negative level error = %s %q", typeName, text)
	}

	// A lazy import outside module scope is a SyntaxError with CPython's text.
	if _, _, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, python.None, 0, true, false); err == nil {
		t.Fatal("lazy import outside module scope did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "SyntaxError" ||
		text != "'lazy import' is only allowed at module level" {
		t.Errorf("non-module lazy error = %s %q", typeName, text)
	}

	// A non-string fromlist item is rejected before any registration.
	badFromlist := python.Tuple{python.Int(1)}
	if _, _, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, badFromlist, 0, true, true); err == nil {
		t.Fatal("non-string fromlist item did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "TypeError" ||
		text != "Item in ``from list'' must be str, not int" {
		t.Errorf("bad fromlist error = %s %q", typeName, text)
	}
}

// TestSysLazyImportValidation checks the sys lazy-imports functions through
// the real sys module, including CPython 3.15.3's exact TypeError and
// ValueError texts, return values, getters and sys.lazy_modules.
func TestSysLazyImportValidation(t *testing.T) {
	ctx := newImportTestContext(t)

	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	if _, ok := sysMod.Globals.Get("lazy_imports"); ok {
		t.Error("sys.lazy_imports exists; CPython 3.15.3 has no such attribute")
	}
	lazyModulesObj, ok := sysMod.Globals.Get("lazy_modules")
	if !ok {
		t.Fatal("sys.lazy_modules is absent")
	}
	if _, ok := lazyModulesObj.(*python.Set); !ok {
		t.Fatalf("sys.lazy_modules is %T, want *python.Set", lazyModulesObj)
	}

	// Getters start with normal mode and no filter.
	got, err := lazyTestSysCall(t, ctx, "get_lazy_imports", python.Tuple{}, python.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports failed: %v", err)
	}
	if got != python.Object(python.String("normal")) {
		t.Errorf("get_lazy_imports() = %v, want normal", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", python.Tuple{}, python.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != python.Object(python.None) {
		t.Errorf("get_lazy_imports_filter() = %v, want None", got)
	}

	// set_lazy_imports validation and return value.
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports", python.Tuple{python.String("all")}, python.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports(all) failed: %v", err)
	}
	if got != python.Object(python.None) {
		t.Errorf("set_lazy_imports returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports", python.Tuple{}, python.StringDict{})
	if err != nil || got != python.Object(python.String("all")) {
		t.Errorf("get_lazy_imports after set = %v, %v", got, err)
	}

	checkSysErr := func(name string, args python.Tuple, kwargs python.StringDict, wantType, wantText string) {
		t.Helper()
		_, err := lazyTestSysCall(t, ctx, name, args, kwargs)
		if err == nil {
			t.Errorf("%s%v %v: expected %s, got nil", name, args, kwargs, wantType)
			return
		}
		typeName, text := lazyTestErrParts(t, err)
		if typeName != wantType || text != wantText {
			t.Errorf("%s: error = %s %q, want %s %q", name, typeName, text, wantType, wantText)
		}
	}
	checkSysErr("set_lazy_imports", python.Tuple{python.True}, python.StringDict{},
		"TypeError", "mode must be a string: 'normal' or 'all'")
	checkSysErr("set_lazy_imports", python.Tuple{python.String("eager")}, python.StringDict{},
		"ValueError", "mode must be 'normal' or 'all'")
	checkSysErr("set_lazy_imports", python.Tuple{}, python.StringDict{},
		"TypeError", "set_lazy_imports() missing required argument 'mode' (pos 1)")
	checkSysErr("set_lazy_imports", python.Tuple{python.String("normal"), python.String("all")}, python.StringDict{},
		"TypeError", "set_lazy_imports() takes at most 1 argument (2 given)")

	// The mode keyword argument is accepted.
	kwargs := python.NewStringDict()
	kwargs.Set("mode", python.String("normal"))
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports", python.Tuple{}, kwargs); err != nil {
		t.Errorf("set_lazy_imports(mode=normal) failed: %v", err)
	}

	// set_lazy_imports_filter validation, getter and return value.
	checkSysErr("set_lazy_imports_filter", python.Tuple{python.True}, python.StringDict{},
		"ValueError", "filter provided but is not callable")
	checkSysErr("set_lazy_imports_filter", python.Tuple{}, python.StringDict{},
		"TypeError", "set_lazy_imports_filter() missing required argument 'filter' (pos 1)")

	filter := &lazyTestCallable{allow: true}
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports_filter", python.Tuple{filter}, python.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports_filter(callable) failed: %v", err)
	}
	if got != python.Object(python.None) {
		t.Errorf("set_lazy_imports_filter returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", python.Tuple{}, python.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != python.Object(filter) {
		t.Errorf("get_lazy_imports_filter() = %v, want the installed callable", got)
	}
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports_filter", python.Tuple{python.None}, python.StringDict{}); err != nil {
		t.Fatalf("clearing filter failed: %v", err)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", python.Tuple{}, python.StringDict{})
	if err != nil || got != python.Object(python.None) {
		t.Errorf("get_lazy_imports_filter after clear = %v, %v", got, err)
	}

	// Zero-argument getters reject any argument with CPython's texts.
	checkSysErr("get_lazy_imports", python.Tuple{python.Int(1)}, python.StringDict{},
		"TypeError", "sys.get_lazy_imports() takes no arguments (1 given)")
	badKwargs := python.NewStringDict()
	badKwargs.Set("x", python.Int(1))
	checkSysErr("get_lazy_imports_filter", python.Tuple{}, badKwargs,
		"TypeError", "sys.get_lazy_imports_filter() takes no keyword arguments")
}

// TestLazyImportFilter checks that the filter callback receives CPython 3.15's
// three arguments, that True keeps the import lazy, and that False forces the
// eager path.
func TestLazyImportFilter(t *testing.T) {
	dir := t.TempDir()
	writeImportTestFile(t, dir, "fmod.py", "VALUE = 7\n")
	ctx := newImportTestContext(t, dir)
	if err := ctx.Store().SetLazyImportsMode("all"); err != nil {
		t.Fatalf("SetLazyImportsMode(all) failed: %v", err)
	}
	globals := python.NewStringDict()
	globals.Set("__name__", python.String("__main__"))
	globals.Set("__package__", python.String(""))

	allow := &lazyTestCallable{allow: true}
	if err := ctx.Store().SetLazyImportsFilter(allow); err != nil {
		t.Fatalf("SetLazyImportsFilter failed: %v", err)
	}
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "fmod", globals, globals, python.None, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy with allowing filter failed: %v", err)
	}
	if !isLazy {
		t.Fatal("allowing filter did not keep the import lazy")
	}
	if _, ok := obj.(*importbootstrap.LazyImport); !ok {
		t.Fatalf("proxy is %T, want *importbootstrap.LazyImport", obj)
	}
	if allow.calls != 1 || len(allow.callArgs) != 3 {
		t.Fatalf("filter calls = %d args = %d, want 1 call with 3 args", allow.calls, len(allow.callArgs))
	}
	if allow.callArgs[0] != python.Object(python.String("__main__")) ||
		allow.callArgs[1] != python.Object(python.String("fmod")) ||
		allow.callArgs[2] != python.Object(python.None) {
		t.Errorf("filter args = %v, want (__main__, fmod, None)", allow.callArgs)
	}

	deny := &lazyTestCallable{allow: false}
	if err := ctx.Store().SetLazyImportsFilter(deny); err != nil {
		t.Fatalf("SetLazyImportsFilter(deny) failed: %v", err)
	}
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "fmod", globals, globals, python.Tuple{python.String("VALUE")}, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy with denying filter failed: %v", err)
	}
	if isLazy || obj != nil {
		t.Errorf("denying filter: (obj=%v, lazy=%v), want eager sentinel", obj, isLazy)
	}
	if deny.calls != 1 || len(deny.callArgs) != 3 {
		t.Fatalf("deny filter calls = %d args = %d", deny.calls, len(deny.callArgs))
	}
	fl, ok := deny.callArgs[2].(python.Tuple)
	if !ok || len(fl) != 1 || fl[0] != python.Object(python.String("VALUE")) {
		t.Errorf("fromlist filter arg = %v, want ('VALUE',)", deny.callArgs[2])
	}
}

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

	globals := python.NewStringDict()
	globals.Set("__name__", python.String("__main__"))
	globals.Set("__package__", python.String(""))

	// IMPORT_NAME in lazy mode with a fromlist creates a proxy but does not
	// import; IMPORT_FROM resolves it and looks up the attribute.
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "lmod", globals, globals,
		python.Tuple{python.String("VALUE")}, 0, true, true)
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
	if value != python.Object(python.Int(42)) {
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
		python.Tuple{python.String("X")}, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy(nosuch) failed: %v", err)
	}
	if _, err := importbootstrap.ImportFrom(ctx, missing.(*importbootstrap.LazyImport), "X"); err == nil {
		t.Fatal("ImportFrom on a missing lazy module did not fail")
	} else if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("missing lazy module error type = %s, want ModuleNotFoundError", typeName)
	}

	// ReifyLazyImport resolves and replaces the proxy in the namespace.
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "lmod2", globals, globals, python.None, 0, true, true)
	if err != nil || !isLazy {
		t.Fatalf("ImportNameLazy(lmod2) failed: isLazy=%v err=%v", isLazy, err)
	}
	proxy2 := obj.(*importbootstrap.LazyImport)
	globals.Set("lmod2", proxy2)
	resolved, err := importbootstrap.ReifyLazyImport(ctx, proxy2, "lmod2", globals)
	if err != nil {
		t.Fatalf("ReifyLazyImport failed: %v", err)
	}
	mod2, ok := resolved.(*python.Module)
	if !ok {
		t.Fatalf("resolved lmod2 is %T, want *python.Module", resolved)
	}
	bound, ok := globals.Get("lmod2")
	if !ok || bound != python.Object(mod2) {
		t.Errorf("globals[lmod2] = %v, want the resolved module", bound)
	}
	if sysEntry, ok := sysMods.Get("lmod2"); !ok || sysEntry != python.Object(mod2) {
		t.Errorf("sys.modules[lmod2] = %v, want the resolved module", sysEntry)
	}
	again, err := importbootstrap.ResolveLazyImport(ctx, proxy2)
	if err != nil {
		t.Fatalf("second ResolveLazyImport failed: %v", err)
	}
	if again != python.Object(mod2) {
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
	code, err := python.Compile("bound = lmod3\n", "<lazy_import_test>", python.ExecMode, 0, true)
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
	mod3, ok := raw.(*python.Module)
	if !ok {
		t.Fatalf("globals[lmod3] after name load is %T, want *python.Module", raw)
	}
	boundObj, ok := mod.Globals.Get("bound")
	if !ok || boundObj != python.Object(mod3) {
		t.Errorf("bound = %v, want the resolved lmod3 module", boundObj)
	}
	sysMods2 := sysModulesDict(t, ctx2)
	if entry, ok := sysMods2.Get("lmod3"); !ok || entry != python.Object(mod3) {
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
	pkg, ok := resolved.(*python.Module)
	if !ok {
		t.Fatalf("resolved pkg is %T, want *python.Module", resolved)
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
	childObj, err := python.GetAttrString(pkg, "sub")
	if err != nil {
		t.Fatalf("GetAttrString(pkg, sub) failed: %v", err)
	}
	sub, ok := childObj.(*python.Module)
	if !ok {
		t.Fatalf("pkg.sub is %T, want *python.Module", childObj)
	}
	if entry, ok := sysMods.Get("pkg.sub"); !ok || entry != python.Object(sub) {
		t.Errorf("sys.modules[pkg.sub] = %v, want %v", entry, sub)
	}
	if dictEntry, ok := pkg.Globals.Get("sub"); !ok || dictEntry != python.Object(sub) {
		t.Errorf("pkg dictionary sub = %v, want %v", dictEntry, sub)
	}
	if ctx.Store().IsLazyModule("pkg.sub") {
		t.Error("pkg.sub remained in lazy_modules after binding")
	}
	again, err := python.GetAttrString(pkg, "sub")
	if err != nil || again != python.Object(sub) {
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
	if err := importbootstrap.SetLazyAttributes(ctx2, python.None, "pkg.sub"); err != nil {
		t.Fatalf("SetLazyAttributes failed: %v", err)
	}
	if ctx2.Store().IsLazyModule("pkg.sub") {
		t.Error("SetLazyAttributes did not discard pkg.sub from lazy_modules")
	}
	pkgObj, err := ctx2.GetModule("pkg")
	if err != nil {
		t.Fatalf("GetModule(pkg) failed: %v", err)
	}
	if _, err := python.GetAttrString(pkgObj, "sub"); err == nil {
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
	_, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.missing", python.StringDict{}, python.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of pkg.missing did not fail")
	}
	if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("normal import error = %s, want ModuleNotFoundError", typeName)
	}
	_, err = importbootstrap.ImportModuleLevelObject(ctx, "plain.child", python.StringDict{}, python.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of plain.child did not fail")
	}
	typeName, text := lazyTestErrParts(t, err)
	if typeName != "ModuleNotFoundError" || !strings.Contains(text, "is not a package") {
		t.Errorf("non-package import error = %s %q", typeName, text)
	}

	// An existing child loads normally through the lazy_submodule path too.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.StringDict{}, python.StringDict{}, nil, 0); err != nil {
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
