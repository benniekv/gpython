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
// check is internal/py/tests/lazy_import.py.

package py_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/py"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// lazyTestErrParts returns the exception type name and str() text of err.
func lazyTestErrParts(t *testing.T, err error) (typeName, text string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var exc *py.Exception
	switch e := err.(type) {
	case *py.Exception:
		exc = e
	case py.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*py.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *py.Exception", e.Value)
		}
	default:
		t.Fatalf("error is %T, want *py.Exception or py.ExceptionInfo", err)
	}
	text, strErr := py.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return exc.Base.Name, text
}

// lazyTestCallable is a Go callable used as a lazy imports filter callback.
type lazyTestCallable struct {
	allow    bool
	calls    int
	callArgs py.Tuple
}

// Type returns ObjectType so the callable is a plain Python object.
func (c *lazyTestCallable) Type() *py.Type { return py.ObjectType }

// M__call__ records the arguments and returns allow as a Python bool.
func (c *lazyTestCallable) M__call__(args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	c.calls++
	c.callArgs = args
	return py.NewBool(c.allow), nil
}

// lazyTestRunScript compiles and runs src in a fresh module of ctx and returns
// the module so its globals can be inspected.
func lazyTestRunScript(t *testing.T, ctx py.Context, src string) *py.Module {
	t.Helper()
	code, err := py.Compile(src, "<lazy_import_test>", py.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	mod, err := py.RunCode(ctx, code, "<lazy_import_test>", nil)
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	return mod
}

// lazyTestSysCall calls a named sys module function with args and kwargs.
func lazyTestSysCall(t *testing.T, ctx py.Context, name string, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	fn, err := py.GetAttrString(sysMod, name)
	if err != nil {
		t.Fatalf("sys.%s lookup failed: %v", name, err)
	}
	return py.Call(fn, args, kwargs)
}

// TestLazyImportTypeAndDecision checks the LazyImport type and the
// ImportNameLazy decision rules: normal mode is eager, "all" makes a
// module-level import lazy, mode 1 is lazy regardless of the mode, and
// outside module scope a lazy import raises SyntaxError.
func TestLazyImportTypeAndDecision(t *testing.T) {
	ctx := newImportTestContext(t)

	if py.LazyImportType.Name != "lazy_import" {
		t.Errorf("LazyImportType.Name = %q, want lazy_import", py.LazyImportType.Name)
	}
	_, err := py.Call(py.LazyImportType, py.Tuple{}, py.StringDict{})
	if typeName, text := lazyTestErrParts(t, err); typeName != "TypeError" ||
		text != "cannot create 'lazy_import' instances" {
		t.Errorf("constructing LazyImportType: %s %q", typeName, text)
	}

	globals := py.NewStringDict()
	globals.Set("__name__", py.String("__main__"))
	globals.Set("__package__", py.String(""))

	// Default mode "normal" leaves a plain module-scope import eager.
	obj, isLazy, err := py.ImportNameLazy(ctx, "math", globals, globals, py.None, 0, false, true)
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
	obj, isLazy, err = py.ImportNameLazy(ctx, "math", globals, globals, py.None, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy all-mode failed: %v", err)
	}
	if !isLazy {
		t.Fatal("all-mode module-scope import was not lazy")
	}
	lz, ok := obj.(*py.LazyImport)
	if !ok {
		t.Fatalf("proxy is %T, want *py.LazyImport", obj)
	}
	if lz.Name != "math" || lz.Level != 0 || lz.AbsName != "math" {
		t.Errorf("proxy fields = Name %q Level %d AbsName %q, want math/0/math",
			lz.Name, lz.Level, lz.AbsName)
	}
	if lz.Type() != py.LazyImportType {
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
	obj, isLazy, err = py.ImportNameLazy(ctx, "math", globals, globals, py.None, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy mode 1 failed: %v", err)
	}
	if !isLazy {
		t.Fatal("mode 1 import was not lazy in normal mode")
	}
	if _, ok := obj.(*py.LazyImport); !ok {
		t.Fatalf("mode 1 proxy is %T, want *py.LazyImport", obj)
	}

	if _, _, err = py.ImportNameLazy(ctx, "math", globals, globals, py.None, -1, true, true); err == nil {
		t.Fatal("negative level did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "ValueError" || text != "level must be >= 0" {
		t.Errorf("negative level error = %s %q", typeName, text)
	}

	// A lazy import outside module scope is a SyntaxError with CPython's text.
	if _, _, err = py.ImportNameLazy(ctx, "math", globals, globals, py.None, 0, true, false); err == nil {
		t.Fatal("lazy import outside module scope did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "SyntaxError" ||
		text != "'lazy import' is only allowed at module level" {
		t.Errorf("non-module lazy error = %s %q", typeName, text)
	}

	// A non-string fromlist item is rejected before any registration.
	badFromlist := py.Tuple{py.Int(1)}
	if _, _, err = py.ImportNameLazy(ctx, "math", globals, globals, badFromlist, 0, true, true); err == nil {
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
	if _, ok := lazyModulesObj.(*py.Set); !ok {
		t.Fatalf("sys.lazy_modules is %T, want *py.Set", lazyModulesObj)
	}

	// Getters start with normal mode and no filter.
	got, err := lazyTestSysCall(t, ctx, "get_lazy_imports", py.Tuple{}, py.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports failed: %v", err)
	}
	if got != py.Object(py.String("normal")) {
		t.Errorf("get_lazy_imports() = %v, want normal", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", py.Tuple{}, py.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != py.Object(py.None) {
		t.Errorf("get_lazy_imports_filter() = %v, want None", got)
	}

	// set_lazy_imports validation and return value.
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports", py.Tuple{py.String("all")}, py.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports(all) failed: %v", err)
	}
	if got != py.Object(py.None) {
		t.Errorf("set_lazy_imports returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports", py.Tuple{}, py.StringDict{})
	if err != nil || got != py.Object(py.String("all")) {
		t.Errorf("get_lazy_imports after set = %v, %v", got, err)
	}

	checkSysErr := func(name string, args py.Tuple, kwargs py.StringDict, wantType, wantText string) {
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
	checkSysErr("set_lazy_imports", py.Tuple{py.True}, py.StringDict{},
		"TypeError", "mode must be a string: 'normal' or 'all'")
	checkSysErr("set_lazy_imports", py.Tuple{py.String("eager")}, py.StringDict{},
		"ValueError", "mode must be 'normal' or 'all'")
	checkSysErr("set_lazy_imports", py.Tuple{}, py.StringDict{},
		"TypeError", "set_lazy_imports() missing required argument 'mode' (pos 1)")
	checkSysErr("set_lazy_imports", py.Tuple{py.String("normal"), py.String("all")}, py.StringDict{},
		"TypeError", "set_lazy_imports() takes at most 1 argument (2 given)")

	// The mode keyword argument is accepted.
	kwargs := py.NewStringDict()
	kwargs.Set("mode", py.String("normal"))
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports", py.Tuple{}, kwargs); err != nil {
		t.Errorf("set_lazy_imports(mode=normal) failed: %v", err)
	}

	// set_lazy_imports_filter validation, getter and return value.
	checkSysErr("set_lazy_imports_filter", py.Tuple{py.True}, py.StringDict{},
		"ValueError", "filter provided but is not callable")
	checkSysErr("set_lazy_imports_filter", py.Tuple{}, py.StringDict{},
		"TypeError", "set_lazy_imports_filter() missing required argument 'filter' (pos 1)")

	filter := &lazyTestCallable{allow: true}
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports_filter", py.Tuple{filter}, py.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports_filter(callable) failed: %v", err)
	}
	if got != py.Object(py.None) {
		t.Errorf("set_lazy_imports_filter returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", py.Tuple{}, py.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != py.Object(filter) {
		t.Errorf("get_lazy_imports_filter() = %v, want the installed callable", got)
	}
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports_filter", py.Tuple{py.None}, py.StringDict{}); err != nil {
		t.Fatalf("clearing filter failed: %v", err)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", py.Tuple{}, py.StringDict{})
	if err != nil || got != py.Object(py.None) {
		t.Errorf("get_lazy_imports_filter after clear = %v, %v", got, err)
	}

	// Zero-argument getters reject any argument with CPython's texts.
	checkSysErr("get_lazy_imports", py.Tuple{py.Int(1)}, py.StringDict{},
		"TypeError", "sys.get_lazy_imports() takes no arguments (1 given)")
	badKwargs := py.NewStringDict()
	badKwargs.Set("x", py.Int(1))
	checkSysErr("get_lazy_imports_filter", py.Tuple{}, badKwargs,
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
	globals := py.NewStringDict()
	globals.Set("__name__", py.String("__main__"))
	globals.Set("__package__", py.String(""))

	allow := &lazyTestCallable{allow: true}
	if err := ctx.Store().SetLazyImportsFilter(allow); err != nil {
		t.Fatalf("SetLazyImportsFilter failed: %v", err)
	}
	obj, isLazy, err := py.ImportNameLazy(ctx, "fmod", globals, globals, py.None, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy with allowing filter failed: %v", err)
	}
	if !isLazy {
		t.Fatal("allowing filter did not keep the import lazy")
	}
	if _, ok := obj.(*py.LazyImport); !ok {
		t.Fatalf("proxy is %T, want *py.LazyImport", obj)
	}
	if allow.calls != 1 || len(allow.callArgs) != 3 {
		t.Fatalf("filter calls = %d args = %d, want 1 call with 3 args", allow.calls, len(allow.callArgs))
	}
	if allow.callArgs[0] != py.Object(py.String("__main__")) ||
		allow.callArgs[1] != py.Object(py.String("fmod")) ||
		allow.callArgs[2] != py.Object(py.None) {
		t.Errorf("filter args = %v, want (__main__, fmod, None)", allow.callArgs)
	}

	deny := &lazyTestCallable{allow: false}
	if err := ctx.Store().SetLazyImportsFilter(deny); err != nil {
		t.Fatalf("SetLazyImportsFilter(deny) failed: %v", err)
	}
	obj, isLazy, err = py.ImportNameLazy(ctx, "fmod", globals, globals, py.Tuple{py.String("VALUE")}, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy with denying filter failed: %v", err)
	}
	if isLazy || obj != nil {
		t.Errorf("denying filter: (obj=%v, lazy=%v), want eager sentinel", obj, isLazy)
	}
	if deny.calls != 1 || len(deny.callArgs) != 3 {
		t.Fatalf("deny filter calls = %d args = %d", deny.calls, len(deny.callArgs))
	}
	fl, ok := deny.callArgs[2].(py.Tuple)
	if !ok || len(fl) != 1 || fl[0] != py.Object(py.String("VALUE")) {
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

	globals := py.NewStringDict()
	globals.Set("__name__", py.String("__main__"))
	globals.Set("__package__", py.String(""))

	// IMPORT_NAME in lazy mode with a fromlist creates a proxy but does not
	// import; IMPORT_FROM resolves it and looks up the attribute.
	obj, isLazy, err := py.ImportNameLazy(ctx, "lmod", globals, globals,
		py.Tuple{py.String("VALUE")}, 0, true, true)
	if err != nil || !isLazy {
		t.Fatalf("ImportNameLazy failed: isLazy=%v err=%v", isLazy, err)
	}
	proxy, ok := obj.(*py.LazyImport)
	if !ok {
		t.Fatalf("proxy is %T, want *py.LazyImport", obj)
	}
	sysMods := sysModulesDict(t, ctx)
	if _, ok := sysMods.Get("lmod"); ok {
		t.Error("lazy IMPORT_NAME imported lmod eagerly")
	}
	value, err := py.ImportFrom(ctx, proxy, "VALUE")
	if err != nil {
		t.Fatalf("ImportFrom(proxy, VALUE) failed: %v", err)
	}
	if value != py.Object(py.Int(42)) {
		t.Errorf("ImportFrom(proxy, VALUE) = %v, want 42", value)
	}
	if _, ok := sysMods.Get("lmod"); !ok {
		t.Error("IMPORT_FROM resolution did not add lmod to sys.modules")
	}
	if ctx.Store().IsLazyModule("lmod") || ctx.Store().IsLazyModule("lmod.VALUE") {
		t.Error("lazy_modules entries remained after IMPORT_FROM resolution")
	}

	// A module that cannot be imported propagates ModuleNotFoundError.
	missing, _, err := py.ImportNameLazy(ctx, "nosuch_lazy_mod", globals, globals,
		py.Tuple{py.String("X")}, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy(nosuch) failed: %v", err)
	}
	if _, err := py.ImportFrom(ctx, missing.(*py.LazyImport), "X"); err == nil {
		t.Fatal("ImportFrom on a missing lazy module did not fail")
	} else if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("missing lazy module error type = %s, want ModuleNotFoundError", typeName)
	}

	// ReifyLazyImport resolves and replaces the proxy in the namespace.
	obj, isLazy, err = py.ImportNameLazy(ctx, "lmod2", globals, globals, py.None, 0, true, true)
	if err != nil || !isLazy {
		t.Fatalf("ImportNameLazy(lmod2) failed: isLazy=%v err=%v", isLazy, err)
	}
	proxy2 := obj.(*py.LazyImport)
	globals.Set("lmod2", proxy2)
	resolved, err := py.ReifyLazyImport(ctx, proxy2, "lmod2", globals)
	if err != nil {
		t.Fatalf("ReifyLazyImport failed: %v", err)
	}
	mod2, ok := resolved.(*py.Module)
	if !ok {
		t.Fatalf("resolved lmod2 is %T, want *py.Module", resolved)
	}
	bound, ok := globals.Get("lmod2")
	if !ok || bound != py.Object(mod2) {
		t.Errorf("globals[lmod2] = %v, want the resolved module", bound)
	}
	if sysEntry, ok := sysMods.Get("lmod2"); !ok || sysEntry != py.Object(mod2) {
		t.Errorf("sys.modules[lmod2] = %v, want the resolved module", sysEntry)
	}
	again, err := py.ResolveLazyImport(ctx, proxy2)
	if err != nil {
		t.Fatalf("second ResolveLazyImport failed: %v", err)
	}
	if again != py.Object(mod2) {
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
	if _, isProxy := raw.(*py.LazyImport); !isProxy {
		t.Fatalf("globals[lmod3] is %T, want *py.LazyImport before name load", raw)
	}
	code, err := py.Compile("bound = lmod3\n", "<lazy_import_test>", py.ExecMode, 0, true)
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
	mod3, ok := raw.(*py.Module)
	if !ok {
		t.Fatalf("globals[lmod3] after name load is %T, want *py.Module", raw)
	}
	boundObj, ok := mod.Globals.Get("bound")
	if !ok || boundObj != py.Object(mod3) {
		t.Errorf("bound = %v, want the resolved lmod3 module", boundObj)
	}
	sysMods2 := sysModulesDict(t, ctx2)
	if entry, ok := sysMods2.Get("lmod3"); !ok || entry != py.Object(mod3) {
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
	proxy, ok := raw.(*py.LazyImport)
	if !ok {
		t.Fatalf("globals[pkg] is %T, want *py.LazyImport", raw)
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
	resolved, err := py.ReifyLazyImport(ctx, proxy, "pkg", mod.Globals)
	if err != nil {
		t.Fatalf("ReifyLazyImport(pkg) failed: %v", err)
	}
	pkg, ok := resolved.(*py.Module)
	if !ok {
		t.Fatalf("resolved pkg is %T, want *py.Module", resolved)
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
	childObj, err := py.GetAttrString(pkg, "sub")
	if err != nil {
		t.Fatalf("GetAttrString(pkg, sub) failed: %v", err)
	}
	sub, ok := childObj.(*py.Module)
	if !ok {
		t.Fatalf("pkg.sub is %T, want *py.Module", childObj)
	}
	if entry, ok := sysMods.Get("pkg.sub"); !ok || entry != py.Object(sub) {
		t.Errorf("sys.modules[pkg.sub] = %v, want %v", entry, sub)
	}
	if dictEntry, ok := pkg.Globals.Get("sub"); !ok || dictEntry != py.Object(sub) {
		t.Errorf("pkg dictionary sub = %v, want %v", dictEntry, sub)
	}
	if ctx.Store().IsLazyModule("pkg.sub") {
		t.Error("pkg.sub remained in lazy_modules after binding")
	}
	again, err := py.GetAttrString(pkg, "sub")
	if err != nil || again != py.Object(sub) {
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
	proxy2 := raw2.(*py.LazyImport)
	if _, err := py.ReifyLazyImport(ctx2, proxy2, "pkg", mod2.Globals); err != nil {
		t.Fatalf("second context ReifyLazyImport failed: %v", err)
	}
	if !ctx2.Store().IsLazyModule("pkg.sub") {
		t.Error("second context did not register pkg.sub")
	}
	if err := py.SetLazyAttributes(ctx2, py.None, "pkg.sub"); err != nil {
		t.Fatalf("SetLazyAttributes failed: %v", err)
	}
	if ctx2.Store().IsLazyModule("pkg.sub") {
		t.Error("SetLazyAttributes did not discard pkg.sub from lazy_modules")
	}
	pkgObj, err := ctx2.GetModule("pkg")
	if err != nil {
		t.Fatalf("GetModule(pkg) failed: %v", err)
	}
	if _, err := py.GetAttrString(pkgObj, "sub"); err == nil {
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
		mod, err := py.FindAndLoadLazySubmodule(ctx, name)
		if err != nil {
			t.Errorf("FindAndLoadLazySubmodule(%q) error = %v, want nil", name, err)
		}
		if mod != nil {
			t.Errorf("FindAndLoadLazySubmodule(%q) = %v, want nil", name, mod)
		}
	}

	// The ordinary path raises ModuleNotFoundError for the same names.
	_, err := py.ImportModuleLevelObject(ctx, "pkg.missing", py.StringDict{}, py.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of pkg.missing did not fail")
	}
	if typeName, _ := lazyTestErrParts(t, err); typeName != "ModuleNotFoundError" {
		t.Errorf("normal import error = %s, want ModuleNotFoundError", typeName)
	}
	_, err = py.ImportModuleLevelObject(ctx, "plain.child", py.StringDict{}, py.StringDict{}, nil, 0)
	if err == nil {
		t.Fatal("normal import of plain.child did not fail")
	}
	typeName, text := lazyTestErrParts(t, err)
	if typeName != "ModuleNotFoundError" || !strings.Contains(text, "is not a package") {
		t.Errorf("non-package import error = %s %q", typeName, text)
	}

	// An existing child loads normally through the lazy_submodule path too.
	if _, err := py.ImportModuleLevelObject(ctx, "pkg", py.StringDict{}, py.StringDict{}, nil, 0); err != nil {
		t.Fatalf("import pkg failed: %v", err)
	}
	mod, err := py.FindAndLoadLazySubmodule(ctx, "pkg.sub")
	if err != nil || mod == nil {
		t.Fatalf("FindAndLoadLazySubmodule(pkg.sub) = %v, %v, want a module", mod, err)
	}
	if mod.ModuleImpl == nil || mod.ModuleImpl.Info.Name != "pkg.sub" {
		t.Errorf("loaded module name = %+v, want pkg.sub", mod.ModuleImpl)
	}
}
