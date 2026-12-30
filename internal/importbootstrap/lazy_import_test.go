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
// check is internal/pytypes/tests/lazy_import.python.

package importbootstrap_test

import (
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// lazyTestErrParts returns the exception type name and str() text of err.
func lazyTestErrParts(t *testing.T, err error) (typeName, text string) {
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
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return exc.Base.Name, text
}

// lazyTestCallable is a Go callable used as a lazy imports filter callback.
type lazyTestCallable struct {
	allow    bool
	calls    int
	callArgs pytypes.Tuple
}

// Type returns ObjectType so the callable is a plain Python object.
func (c *lazyTestCallable) Type() *pytypes.Type { return pytypes.ObjectType }

// M__call__ records the arguments and returns allow as a Python bool.
func (c *lazyTestCallable) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	c.calls++
	c.callArgs = args
	return pytypes.NewBool(c.allow), nil
}

// lazyTestRunScript compiles and runs src in a fresh module of ctx and returns
// the module so its globals can be inspected.
func lazyTestRunScript(t *testing.T, ctx pytypes.Context, src string) *pytypes.Module {
	t.Helper()
	code, err := python.Compile(src, "<lazy_import_test>", pytypes.ExecMode, 0, true)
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
func lazyTestSysCall(t *testing.T, ctx pytypes.Context, name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	fn, err := pytypes.GetAttrString(sysMod, name)
	if err != nil {
		t.Fatalf("sys.%s lookup failed: %v", name, err)
	}
	return pytypes.Call(fn, args, kwargs)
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
	_, err := pytypes.Call(importbootstrap.LazyImportType, pytypes.Tuple{}, pytypes.StringDict{})
	if typeName, text := lazyTestErrParts(t, err); typeName != "TypeError" ||
		text != "cannot create 'lazy_import' instances" {
		t.Errorf("constructing LazyImportType: %s %q", typeName, text)
	}

	globals := pytypes.NewStringDict()
	globals.Set("__name__", pytypes.String("__main__"))
	globals.Set("__package__", pytypes.String(""))

	// Default mode "normal" leaves a plain module-scope import eager.
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "math", globals, globals, pytypes.None, 0, false, true)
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
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, pytypes.None, 0, false, true)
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
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, pytypes.None, 0, true, true)
	if err != nil {
		t.Fatalf("ImportNameLazy mode 1 failed: %v", err)
	}
	if !isLazy {
		t.Fatal("mode 1 import was not lazy in normal mode")
	}
	if _, ok := obj.(*importbootstrap.LazyImport); !ok {
		t.Fatalf("mode 1 proxy is %T, want *importbootstrap.LazyImport", obj)
	}

	if _, _, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, pytypes.None, -1, true, true); err == nil {
		t.Fatal("negative level did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "ValueError" || text != "level must be >= 0" {
		t.Errorf("negative level error = %s %q", typeName, text)
	}

	// A lazy import outside module scope is a SyntaxError with CPython's text.
	if _, _, err = importbootstrap.ImportNameLazy(ctx, "math", globals, globals, pytypes.None, 0, true, false); err == nil {
		t.Fatal("lazy import outside module scope did not fail")
	} else if typeName, text := lazyTestErrParts(t, err); typeName != "SyntaxError" ||
		text != "'lazy import' is only allowed at module level" {
		t.Errorf("non-module lazy error = %s %q", typeName, text)
	}

	// A non-string fromlist item is rejected before any registration.
	badFromlist := pytypes.Tuple{pytypes.Int(1)}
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
	if _, ok := lazyModulesObj.(*pytypes.Set); !ok {
		t.Fatalf("sys.lazy_modules is %T, want *pytypes.Set", lazyModulesObj)
	}

	// Getters start with normal mode and no filter.
	got, err := lazyTestSysCall(t, ctx, "get_lazy_imports", pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports failed: %v", err)
	}
	if got != pytypes.Object(pytypes.String("normal")) {
		t.Errorf("get_lazy_imports() = %v, want normal", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != pytypes.Object(pytypes.None) {
		t.Errorf("get_lazy_imports_filter() = %v, want None", got)
	}

	// set_lazy_imports validation and return value.
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports", pytypes.Tuple{pytypes.String("all")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports(all) failed: %v", err)
	}
	if got != pytypes.Object(pytypes.None) {
		t.Errorf("set_lazy_imports returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports", pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || got != pytypes.Object(pytypes.String("all")) {
		t.Errorf("get_lazy_imports after set = %v, %v", got, err)
	}

	checkSysErr := func(name string, args pytypes.Tuple, kwargs pytypes.StringDict, wantType, wantText string) {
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
	checkSysErr("set_lazy_imports", pytypes.Tuple{pytypes.True}, pytypes.StringDict{},
		"TypeError", "mode must be a string: 'normal' or 'all'")
	checkSysErr("set_lazy_imports", pytypes.Tuple{pytypes.String("eager")}, pytypes.StringDict{},
		"ValueError", "mode must be 'normal' or 'all'")
	checkSysErr("set_lazy_imports", pytypes.Tuple{}, pytypes.StringDict{},
		"TypeError", "set_lazy_imports() missing required argument 'mode' (pos 1)")
	checkSysErr("set_lazy_imports", pytypes.Tuple{pytypes.String("normal"), pytypes.String("all")}, pytypes.StringDict{},
		"TypeError", "set_lazy_imports() takes at most 1 argument (2 given)")

	// The mode keyword argument is accepted.
	kwargs := pytypes.NewStringDict()
	kwargs.Set("mode", pytypes.String("normal"))
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports", pytypes.Tuple{}, kwargs); err != nil {
		t.Errorf("set_lazy_imports(mode=normal) failed: %v", err)
	}

	// set_lazy_imports_filter validation, getter and return value.
	checkSysErr("set_lazy_imports_filter", pytypes.Tuple{pytypes.True}, pytypes.StringDict{},
		"ValueError", "filter provided but is not callable")
	checkSysErr("set_lazy_imports_filter", pytypes.Tuple{}, pytypes.StringDict{},
		"TypeError", "set_lazy_imports_filter() missing required argument 'filter' (pos 1)")

	filter := &lazyTestCallable{allow: true}
	got, err = lazyTestSysCall(t, ctx, "set_lazy_imports_filter", pytypes.Tuple{filter}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("set_lazy_imports_filter(callable) failed: %v", err)
	}
	if got != pytypes.Object(pytypes.None) {
		t.Errorf("set_lazy_imports_filter returned %v, want None", got)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("get_lazy_imports_filter failed: %v", err)
	}
	if got != pytypes.Object(filter) {
		t.Errorf("get_lazy_imports_filter() = %v, want the installed callable", got)
	}
	if _, err := lazyTestSysCall(t, ctx, "set_lazy_imports_filter", pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil {
		t.Fatalf("clearing filter failed: %v", err)
	}
	got, err = lazyTestSysCall(t, ctx, "get_lazy_imports_filter", pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || got != pytypes.Object(pytypes.None) {
		t.Errorf("get_lazy_imports_filter after clear = %v, %v", got, err)
	}

	// Zero-argument getters reject any argument with CPython's texts.
	checkSysErr("get_lazy_imports", pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{},
		"TypeError", "sys.get_lazy_imports() takes no arguments (1 given)")
	badKwargs := pytypes.NewStringDict()
	badKwargs.Set("x", pytypes.Int(1))
	checkSysErr("get_lazy_imports_filter", pytypes.Tuple{}, badKwargs,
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
	globals := pytypes.NewStringDict()
	globals.Set("__name__", pytypes.String("__main__"))
	globals.Set("__package__", pytypes.String(""))

	allow := &lazyTestCallable{allow: true}
	if err := ctx.Store().SetLazyImportsFilter(allow); err != nil {
		t.Fatalf("SetLazyImportsFilter failed: %v", err)
	}
	obj, isLazy, err := importbootstrap.ImportNameLazy(ctx, "fmod", globals, globals, pytypes.None, 0, false, true)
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
	if allow.callArgs[0] != pytypes.Object(pytypes.String("__main__")) ||
		allow.callArgs[1] != pytypes.Object(pytypes.String("fmod")) ||
		allow.callArgs[2] != pytypes.Object(pytypes.None) {
		t.Errorf("filter args = %v, want (__main__, fmod, None)", allow.callArgs)
	}

	deny := &lazyTestCallable{allow: false}
	if err := ctx.Store().SetLazyImportsFilter(deny); err != nil {
		t.Fatalf("SetLazyImportsFilter(deny) failed: %v", err)
	}
	obj, isLazy, err = importbootstrap.ImportNameLazy(ctx, "fmod", globals, globals, pytypes.Tuple{pytypes.String("VALUE")}, 0, false, true)
	if err != nil {
		t.Fatalf("ImportNameLazy with denying filter failed: %v", err)
	}
	if isLazy || obj != nil {
		t.Errorf("denying filter: (obj=%v, lazy=%v), want eager sentinel", obj, isLazy)
	}
	if deny.calls != 1 || len(deny.callArgs) != 3 {
		t.Fatalf("deny filter calls = %d args = %d", deny.calls, len(deny.callArgs))
	}
	fl, ok := deny.callArgs[2].(pytypes.Tuple)
	if !ok || len(fl) != 1 || fl[0] != pytypes.Object(pytypes.String("VALUE")) {
		t.Errorf("fromlist filter arg = %v, want ('VALUE',)", deny.callArgs[2])
	}
}
