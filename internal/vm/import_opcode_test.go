// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 14 on the VM side: the IMPORT_NAME packed-argument
// decoding, the IMPORT_FROM fallback and CPython 3.15 error texts,
// IMPORT_STAR with and without __all__, and the __spec__ difference between
// import_module and __import__.
//
// File-module probes use a temp directory so the module names, origins and
// error paths are under the test's control.

package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
	"github.com/go-python/gpython/internal/vm"
)

// newImportOpcodeContext creates a context whose sys.path is dirs.
func newImportOpcodeContext(t *testing.T, dirs ...string) pytypes.Context {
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

// writeImportOpcodeFile writes a file (creating parent dirs) under dir.
func writeImportOpcodeFile(t *testing.T, dir, name, content string) string {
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

// importOpcodeModuleCounter gives each runVMSource module a unique name so
// repeated runs in one context do not reuse a sys.modules entry.
var importOpcodeModuleCounter int

// runImportOpcodeSource compiles and executes src in a fresh module of ctx
// and returns the module's globals and the run error.
func runImportOpcodeSource(t *testing.T, ctx pytypes.Context, src string) (pytypes.StringDict, error) {
	t.Helper()
	code, err := compile.Compile(src, "<vmtest>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile %q failed: %v", src, err)
	}
	importOpcodeModuleCounter++
	name := fmt.Sprintf("vmtest_import_mod_%d", importOpcodeModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "/tmp/" + name + ".py"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return mod.Globals, err
}

// sysModulesOf returns the context's Python-visible sys.modules dict.
func sysModulesOf(t *testing.T, ctx pytypes.Context) pytypes.StringDict {
	t.Helper()
	sysMod, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	obj, ok := sysMod.Globals.Get("modules")
	if !ok {
		t.Fatal("sys has no modules attribute")
	}
	dict, ok := obj.(pytypes.StringDict)
	if !ok {
		t.Fatalf("sys.modules is %T, want StringDict", obj)
	}
	return dict
}

// importOpcodeError parts returns the exception type name, str() text and
// the .name, .path and .name_from attributes.
func importOpcodeErrorParts(t *testing.T, err error) (typeName, text string, name, path, nameFrom pytypes.Object) {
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
	var strErr error
	text, strErr = pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	name = pytypes.None
	if obj, err := pytypes.GetAttrString(exc, "name"); err == nil {
		name = obj
	}
	path = pytypes.None
	if obj, err := pytypes.GetAttrString(exc, "path"); err == nil {
		path = obj
	}
	nameFrom = pytypes.None
	if obj, err := pytypes.GetAttrString(exc, "name_from"); err == nil {
		nameFrom = obj
	}
	return typeName, text, name, path, nameFrom
}

// TestImportNamePacking checks the IMPORT_NAME argument helpers and that the
// VM decodes a second co_names index (packed as 1<<2) correctly.
func TestImportNamePacking(t *testing.T) {
	for _, test := range []struct {
		index uint32
		mode  uint32
		want  uint32
	}{
		{0, vm.ImportModeEager, 0},
		{1, vm.ImportModeEager, 4},
		{2, vm.ImportModeForcedEager, 10},
		{5, vm.ImportModeLazy, 21},
		{3, vm.ImportModeReserved, 15},
	} {
		arg := vm.ImportNameArg(test.index, test.mode)
		if arg != test.want {
			t.Errorf("ImportNameArg(%d, %d) = %d, want %d", test.index, test.mode, arg, test.want)
		}
		if got := uint32(vm.ImportNameIndex(int32(arg))); got != test.index {
			t.Errorf("ImportNameIndex(%d) = %d, want %d", arg, got, test.index)
		}
		if got := vm.ImportNameMode(int32(arg)); got != test.mode {
			t.Errorf("ImportNameMode(%d) = %d, want %d", arg, got, test.mode)
		}
	}

	ctx := newImportOpcodeContext(t)
	// Importing two modules makes the second IMPORT_NAME's raw argument 4
	// (name index 1 << 2). An undecoded argument would read names[4].
	if _, err := runImportOpcodeSource(t, ctx,
		"import sys, math\n"+
			"import math as maths\n"+
			"assert maths is math\n"+
			"assert __import__('math') is math\n"); err != nil {
		t.Fatalf("run failed: %v", err)
	}
}

// TestImportFromFallbackAndErrors checks the sys.modules fallback (including
// None and non-module entries) and CPython 3.15's IMPORT_FROM error texts.
func TestImportFromFallbackAndErrors(t *testing.T) {
	dir := t.TempDir()
	modxPath := writeImportOpcodeFile(t, dir, "modx.py", "x = 1\n")
	writeImportOpcodeFile(t, dir, "pkg/__init__.py", "existing = 'attr'\n")
	writeImportOpcodeFile(t, dir, "pkg/sub.py", "subval = 2\n")
	circulA := writeImportOpcodeFile(t, dir, "circ_a.py", "from circ_b import thing\n")
	writeImportOpcodeFile(t, dir, "circ_b.py", "from circ_a import missing\n")

	t.Run("attribute exists", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		if _, err := runImportOpcodeSource(t, ctx,
			"from pkg import existing as e\nassert e == 'attr'\n"); err != nil {
			t.Fatalf("from pkg import existing failed: %v", err)
		}
	})

	t.Run("sys.modules fallback", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		if _, err := runImportOpcodeSource(t, ctx, "import modx\n"); err != nil {
			t.Fatalf("import modx failed: %v", err)
		}
		sysMod, err := ctx.GetModule("sys")
		if err != nil {
			t.Fatalf("GetModule(sys) failed: %v", err)
		}
		mods := sysModulesOf(t, ctx)
		mods.Set("modx.ghost", sysMod)
		if _, err := runImportOpcodeSource(t, ctx,
			"from modx import ghost\nassert ghost is __import__('sys')\n"); err != nil {
			t.Fatalf("fallback to module failed: %v", err)
		}
		mods.Set("modx.halted", pytypes.None)
		if _, err := runImportOpcodeSource(t, ctx,
			"from modx import halted\nassert halted is None\n"); err != nil {
			t.Fatalf("fallback to None failed: %v", err)
		}
		mods.Set("modx.answer", pytypes.Int(42))
		if _, err := runImportOpcodeSource(t, ctx,
			"from modx import answer\nassert answer == 42\n"); err != nil {
			t.Fatalf("fallback to non-module failed: %v", err)
		}
	})

	t.Run("file module error", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		if _, err := runImportOpcodeSource(t, ctx, "import modx\n"); err != nil {
			t.Fatalf("import modx failed: %v", err)
		}
		_, err := runImportOpcodeSource(t, ctx, "from modx import nosuch\n")
		typeName, text, name, path, nameFrom := importOpcodeErrorParts(t, err)
		wantText := "cannot import name 'nosuch' from 'modx' (" + modxPath + ")"
		if typeName != "ImportError" || text != wantText {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, wantText)
		}
		if name != pytypes.Object(pytypes.String("modx")) {
			t.Errorf("name = %v, want modx", name)
		}
		if path != pytypes.Object(pytypes.String(modxPath)) {
			t.Errorf("path = %v, want %q", path, modxPath)
		}
		if nameFrom != pytypes.Object(pytypes.String("nosuch")) {
			t.Errorf("name_from = %v, want nosuch", nameFrom)
		}
	})

	t.Run("builtin module error", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		_, err := runImportOpcodeSource(t, ctx, "from sys import nosuchattr\n")
		typeName, text, name, path, nameFrom := importOpcodeErrorParts(t, err)
		want := "cannot import name 'nosuchattr' from 'sys' (unknown location)"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, want)
		}
		if name != pytypes.Object(pytypes.String("sys")) || path != pytypes.Object(pytypes.None) ||
			nameFrom != pytypes.Object(pytypes.String("nosuchattr")) {
			t.Errorf("attributes name=%v path=%v name_from=%v", name, path, nameFrom)
		}
	})

	t.Run("missing __spec__ uses unknown location", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		if _, err := runImportOpcodeSource(t, ctx, "import modx\n"); err != nil {
			t.Fatalf("import modx failed: %v", err)
		}
		modObj, ok := sysModulesOf(t, ctx).Get("modx")
		if !ok {
			t.Fatal("modx not in sys.modules")
		}
		mod := modObj.(*pytypes.Module)
		mod.Globals.Delete("__spec__")
		_, err := importbootstrap.ImportFrom(ctx, mod, "nosuch")
		typeName, text, _, path, _ := importOpcodeErrorParts(t, err)
		want := "cannot import name 'nosuch' from 'modx' (unknown location)"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, want)
		}
		if path != pytypes.Object(pytypes.None) {
			t.Errorf("path = %v, want None despite __file__", path)
		}
	})

	t.Run("initializing without origin", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		spec := importbootstrap.NewModuleSpec("init_noorigin", nil, nil, nil, nil)
		spec.Initializing = true
		mod := &pytypes.Module{
			ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "init_noorigin"}},
			Globals:    pytypes.NewStringDict(),
			Context:    ctx,
		}
		mod.Globals.Set("__name__", pytypes.String("init_noorigin"))
		mod.Globals.Set("__spec__", spec)
		_, err := importbootstrap.ImportFrom(ctx, mod, "missing")
		typeName, text, name, path, _ := importOpcodeErrorParts(t, err)
		want := "cannot import name 'missing' from partially initialized module 'init_noorigin'" +
			" (most likely due to a circular import)"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, want)
		}
		if name != pytypes.Object(pytypes.String("init_noorigin")) || path != pytypes.Object(pytypes.None) {
			t.Errorf("name=%v path=%v", name, path)
		}
	})

	t.Run("initializing with origin", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		origin := "/tmp/init_with_origin.py"
		spec := importbootstrap.NewModuleSpec("init_origin", nil, pytypes.String(origin), nil, nil)
		spec.SetFileattr = true
		spec.Initializing = true
		mod := &pytypes.Module{
			ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "init_origin"}},
			Globals:    pytypes.NewStringDict(),
			Context:    ctx,
		}
		mod.Globals.Set("__name__", pytypes.String("init_origin"))
		mod.Globals.Set("__spec__", spec)
		_, err := importbootstrap.ImportFrom(ctx, mod, "missing")
		_, text, _, path, _ := importOpcodeErrorParts(t, err)
		want := "cannot import name 'missing' from partially initialized module 'init_origin'" +
			" (most likely due to a circular import) (" + origin + ")"
		if text != want {
			t.Errorf("got %q, want %q", text, want)
		}
		if path != pytypes.Object(pytypes.String(origin)) {
			t.Errorf("path = %v, want %q", path, origin)
		}
	})

	t.Run("circular import", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		_, err := runImportOpcodeSource(t, ctx, "import circ_a\n")
		typeName, text, name, path, _ := importOpcodeErrorParts(t, err)
		want := "cannot import name 'missing' from partially initialized module 'circ_a'" +
			" (most likely due to a circular import) (" + circulA + ")"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, want)
		}
		if name != pytypes.Object(pytypes.String("circ_a")) || path != pytypes.Object(pytypes.String(circulA)) {
			t.Errorf("name=%v path=%v", name, path)
		}
	})

	t.Run("unknown module name", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		mod := &pytypes.Module{
			ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "anon"}},
			Globals:    pytypes.NewStringDict(),
			Context:    ctx,
		}
		_, err := importbootstrap.ImportFrom(ctx, mod, "nope")
		_, text, name, path, nameFrom := importOpcodeErrorParts(t, err)
		want := "cannot import name 'nope' from '<unknown module name>' (unknown location)"
		if text != want {
			t.Errorf("got %q, want %q", text, want)
		}
		if name != pytypes.Object(pytypes.None) || path != pytypes.Object(pytypes.None) ||
			nameFrom != pytypes.Object(pytypes.String("nope")) {
			t.Errorf("name=%v path=%v name_from=%v", name, path, nameFrom)
		}
	})
}

// vmTestStarObject is a minimal Python object backed by an attribute map,
// used to exercise IMPORT_STAR on non-module objects (the intrinsic accepts
// any object with __all__ or __dict__).
type vmTestStarObject struct {
	attrs map[string]pytypes.Object
}

// Type reports ObjectType for the test object.
func (o *vmTestStarObject) Type() *pytypes.Type { return pytypes.ObjectType }

// M__getattr__ implements pytypes.I__getattr__ for the attribute map.
func (o *vmTestStarObject) M__getattr__(name string) (pytypes.Object, error) {
	if value, ok := o.attrs[name]; ok {
		return value, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'testobject' object has no attribute '%s'", name)
}

// vmTestMappingObject is a non-StringDict mapping for the IMPORT_STAR
// __dict__ fallback: only keys() is provided, returning a tuple of names.
type vmTestMappingObject struct {
	keys pytypes.Tuple
}

// Type reports ObjectType for the test mapping.
func (m *vmTestMappingObject) Type() *pytypes.Type { return pytypes.ObjectType }

// M__getattr__ implements pytypes.I__getattr__: keys() returns the key tuple.
func (m *vmTestMappingObject) M__getattr__(name string) (pytypes.Object, error) {
	if name == "keys" {
		return pytypes.MustNewMethod("keys", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
			return m.keys, nil
		}, 0, ""), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'testmapping' object has no attribute '%s'", name)
}

// withFakeImport replaces builtins.__import__ for the test and restores it
// when the test ends.
func withFakeImport(t *testing.T, ctx pytypes.Context, result pytypes.Object) {
	t.Helper()
	builtins, err := ctx.GetModule("builtins")
	if err != nil {
		t.Fatalf("GetModule(builtins) failed: %v", err)
	}
	orig, hadOrig := builtins.Globals.Get("__import__")
	fake := pytypes.MustNewMethod("__import__",
		func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			return result, nil
		}, 0, "")
	builtins.Globals.Set("__import__", fake)
	t.Cleanup(func() {
		if hadOrig {
			builtins.Globals.Set("__import__", orig)
		} else {
			builtins.Globals.Delete("__import__")
		}
	})
}

// TestImportStar checks IMPORT_STAR's __all__ handling, its absent-__all__
// fallback and CPython 3.15's error texts.
func TestImportStar(t *testing.T) {
	dir := t.TempDir()
	writeImportOpcodeFile(t, dir, "modall.py",
		"__all__ = ['exported', 'renamed']\n"+
			"exported = 1\n"+
			"hidden = 2\n"+
			"_private = 3\n"+
			"renamed = 4\n")
	writeImportOpcodeFile(t, dir, "modplain.py",
		"public = 5\n_private = 6\n")
	writeImportOpcodeFile(t, dir, "modbadall.py",
		"__all__ = [1]\nx = 7\n")
	writeImportOpcodeFile(t, dir, "modmissing.py",
		"__all__ = ['missing']\n")

	t.Run("with __all__", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx, "from modall import *\n")
		if err != nil {
			t.Fatalf("from modall import * failed: %v", err)
		}
		for _, want := range []struct {
			name string
			val  pytypes.Object
		}{{"exported", pytypes.Int(1)}, {"renamed", pytypes.Int(4)}} {
			got, ok := globals.Get(want.name)
			if !ok || got != want.val {
				t.Errorf("%s = %v (present %v), want %v", want.name, got, ok, want.val)
			}
		}
		for _, absent := range []string{"hidden", "_private"} {
			if _, ok := globals.Get(absent); ok {
				t.Errorf("%s was imported although not in __all__", absent)
			}
		}
	})

	t.Run("without __all__", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx, "from modplain import *\n")
		if err != nil {
			t.Fatalf("from modplain import * failed: %v", err)
		}
		if got, ok := globals.Get("public"); !ok || got != pytypes.Object(pytypes.Int(5)) {
			t.Errorf("public = %v (present %v), want 5", got, ok)
		}
		if _, ok := globals.Get("_private"); ok {
			t.Error("_private was imported without __all__")
		}
	})

	t.Run("non-string __all__ item", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		_, err := runImportOpcodeSource(t, ctx, "from modbadall import *\n")
		typeName, text, _, _, _ := importOpcodeErrorParts(t, err)
		want := "Item in modbadall.__all__ must be str, not int"
		if typeName != "TypeError" || text != want {
			t.Errorf("got %s %q, want TypeError %q", typeName, text, want)
		}
	})

	t.Run("__all__ name missing", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		_, err := runImportOpcodeSource(t, ctx, "from modmissing import *\n")
		typeName, text, _, _, _ := importOpcodeErrorParts(t, err)
		want := "module 'modmissing' has no attribute 'missing'"
		if typeName != "AttributeError" || text != want {
			t.Errorf("got %s %q, want AttributeError %q", typeName, text, want)
		}
	})

	t.Run("object without __all__ or __dict__", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		withFakeImport(t, ctx, &vmTestStarObject{attrs: map[string]pytypes.Object{
			"__name__": pytypes.String("fake"),
		}})
		_, err := runImportOpcodeSource(t, ctx, "from fake import *\n")
		typeName, text, _, _, _ := importOpcodeErrorParts(t, err)
		want := "from-import-* object has no __dict__ and no __all__"
		if typeName != "ImportError" || text != want {
			t.Errorf("got %s %q, want ImportError %q", typeName, text, want)
		}
	})

	t.Run("object __dict__ mapping fallback", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		withFakeImport(t, ctx, &vmTestStarObject{attrs: map[string]pytypes.Object{
			"__name__": pytypes.String("fakedict"),
			"__dict__": &vmTestMappingObject{keys: pytypes.Tuple{
				pytypes.String("exported"), pytypes.String("_hidden"),
			}},
			"exported": pytypes.Int(9),
			"_hidden":  pytypes.Int(10),
		}})
		globals, err := runImportOpcodeSource(t, ctx, "from fakedict import *\n")
		if err != nil {
			t.Fatalf("star import over keys() mapping failed: %v", err)
		}
		if got, ok := globals.Get("exported"); !ok || got != pytypes.Object(pytypes.Int(9)) {
			t.Errorf("exported = %v (present %v), want 9", got, ok)
		}
		if _, ok := globals.Get("_hidden"); ok {
			t.Error("_hidden imported through __dict__ mapping")
		}
	})

	t.Run("object without __name__ and non-string __all__ item", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		withFakeImport(t, ctx, &vmTestStarObject{attrs: map[string]pytypes.Object{
			"__all__": pytypes.Tuple{pytypes.Int(1)},
		}})
		_, err := runImportOpcodeSource(t, ctx, "from fake import *\n")
		typeName, text, _, _, _ := importOpcodeErrorParts(t, err)
		if typeName != "AttributeError" {
			t.Errorf("got %s %q, want AttributeError for missing __name__", typeName, text)
		}
	})
}

// TestImportSpecDifference checks that sys.modules["a.b"].__spec__ is the
// same fully formed spec after import a.b, importlib.import_module('a.b')
// and __import__('a.b', fromlist=['x']), while __import__('a.b') returns the
// top-level package a and leaves a.b's spec in sys.modules.
func TestImportSpecDifference(t *testing.T) {
	dir := t.TempDir()
	writeImportOpcodeFile(t, dir, "a/__init__.py", "")
	aBPath := writeImportOpcodeFile(t, dir, "a/b.py", "x = 1\n")

	checkABSpec := func(t *testing.T, ctx pytypes.Context, modObj pytypes.Object, wantParent string) {
		t.Helper()
		mod, ok := modObj.(*pytypes.Module)
		if !ok {
			t.Fatalf("module is %T, want *pytypes.Module", modObj)
		}
		specObj, ok := mod.Globals.Get("__spec__")
		if !ok {
			t.Fatal("module has no __spec__")
		}
		spec, ok := specObj.(*importbootstrap.ModuleSpec)
		if !ok {
			t.Fatalf("__spec__ is %T, want *importbootstrap.ModuleSpec", specObj)
		}
		if spec.Name != "a.b" {
			t.Errorf("spec.Name = %q, want a.b", spec.Name)
		}
		if spec.Parent() != wantParent {
			t.Errorf("spec.Parent() = %q, want %q", spec.Parent(), wantParent)
		}
		if spec.Origin != pytypes.Object(pytypes.String(aBPath)) {
			t.Errorf("spec.Origin = %v, want %q", spec.Origin, aBPath)
		}
		if !spec.SetFileattr {
			t.Error("spec.SetFileattr = false, want true")
		}
	}

	t.Run("import a.b", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx, "import a.b\n")
		if err != nil {
			t.Fatalf("import a.b failed: %v", err)
		}
		mods := sysModulesOf(t, ctx)
		if _, ok := mods.Get("a.b"); !ok {
			t.Fatal("a.b not in sys.modules")
		}
		checkABSpec(t, ctx, mustGet(t, mods, "a.b"), "a")
		topObj, ok := globals.Get("a")
		if !ok {
			t.Fatal("top-level a not bound")
		}
		if _, ok := topObj.(*pytypes.Module).Globals.Get("__spec__"); !ok {
			t.Error("top-level a has no __spec__")
		}
	})

	t.Run("importlib.import_module", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx,
			"import sys, importlib\n"+
				"m = importlib.import_module('a.b')\n"+
				"assert m is sys.modules['a.b']\n")
		if err != nil {
			t.Fatalf("import_module failed: %v", err)
		}
		mods := sysModulesOf(t, ctx)
		checkABSpec(t, ctx, mustGet(t, globals, "m"), "a")
		checkABSpec(t, ctx, mustGet(t, mods, "a.b"), "a")
	})

	t.Run("__import__ with fromlist", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx,
			"import sys\n"+
				"m = __import__('a.b', fromlist=['x'])\n"+
				"assert m is sys.modules['a.b']\n")
		if err != nil {
			t.Fatalf("__import__ with fromlist failed: %v", err)
		}
		checkABSpec(t, ctx, mustGet(t, globals, "m"), "a")
	})

	t.Run("__import__ without fromlist", func(t *testing.T) {
		ctx := newImportOpcodeContext(t, dir)
		globals, err := runImportOpcodeSource(t, ctx,
			"import sys\n"+
				"top = __import__('a.b')\n"+
				"assert top is sys.modules['a']\n"+
				"assert sys.modules['a.b'].__spec__.name == 'a.b'\n")
		if err != nil {
			t.Fatalf("__import__ without fromlist failed: %v", err)
		}
		top := mustGet(t, globals, "top").(*pytypes.Module)
		specObj, _ := top.Globals.Get("__spec__")
		spec, ok := specObj.(*importbootstrap.ModuleSpec)
		if !ok || spec.Name != "a" {
			t.Errorf("top-level spec = %v, want name a", specObj)
		}
		mods := sysModulesOf(t, ctx)
		checkABSpec(t, ctx, mustGet(t, mods, "a.b"), "a")
	})
}

// mustGet looks up key in dict or fails the test.
func mustGet(t *testing.T, dict pytypes.StringDict, key string) pytypes.Object {
	t.Helper()
	obj, ok := dict.Get(key)
	if !ok {
		t.Fatalf("%q not present", key)
	}
	return obj
}
