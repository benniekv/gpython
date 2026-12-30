// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 94 runtime integration: modules loaded from an
// embedded fs.FS mount with virtual __file__/origin, FS-backed
// SourceFileLoader, get_source/get_data, package __path__, namespace
// directories, syntax-error filenames, on-disk precedence, and concurrent
// contexts sharing one mount.

package importbootstrap_test

import (
	"testing"
	"testing/fstest"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// embedTestContext creates a context with the given sys.path and closes it
// when the test finishes.
func embedTestContext(t *testing.T, sysPaths ...string) python.Context {
	t.Helper()
	ctx := python.NewContext(python.ContextOpts{SysPaths: sysPaths})
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	return ctx
}

// embedTestExcText returns the str() text of err when it is a Python
// exception, or err.Error() otherwise.
func embedTestExcText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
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
		return err.Error()
	}
	text, strErr := python.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return text
}

// embedTestAttrString reads a string attribute from obj, failing when it is
// absent or not a string.
func embedTestAttrString(t *testing.T, obj python.Object, name string) string {
	t.Helper()
	attr, err := python.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%s) failed: %v", name, err)
	}
	s, ok := attr.(python.String)
	if !ok {
		t.Fatalf("%s is %T, want python.String", name, attr)
	}
	return string(s)
}

// embedTestListStrings converts a Python list of strings to Go strings.
func embedTestListStrings(t *testing.T, obj python.Object) []string {
	t.Helper()
	list, ok := obj.(*python.List)
	if !ok {
		t.Fatalf("value is %T, want *python.List", obj)
	}
	out := make([]string, 0, list.Len())
	for _, item := range list.Items {
		s, ok := item.(python.String)
		if !ok {
			t.Fatalf("list item is %T, want python.String", item)
		}
		out = append(out, string(s))
	}
	return out
}

// embedTestCallLoader calls a Python-visible method on loader.
func embedTestCallLoader(t *testing.T, loader python.Object, method string, args ...python.Object) (python.Object, error) {
	t.Helper()
	attr, err := python.GetAttrString(loader, method)
	if err != nil {
		t.Fatalf("GetAttrString(loader, %s) failed: %v", method, err)
	}
	return python.Call(attr, python.Tuple(args), python.StringDict{})
}

// TestEmbeddedMountPlainModule imports a plain module from a registered FS
// mount and checks its virtual origin, loader, get_source, get_data and the
// absence of __cached__.
func TestEmbeddedMountPlainModule(t *testing.T) {
	const mountPath = "/gp94/plain"
	const source = "VALUE = 42\n\ndef get():\n    return VALUE\n"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"mod.py": &fstest.MapFile{Data: []byte(source)},
	})
	ctx := embedTestContext(t, mountPath)

	obj, err := importbootstrap.ImportModuleLevelObject(ctx, "mod", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import mod failed: %v", err)
	}
	mod, err := ctx.GetModule("mod")
	if err != nil {
		t.Fatalf("GetModule(mod) failed: %v", err)
	}
	if v, _ := mod.Globals.Get("VALUE"); v != python.Object(python.Int(42)) {
		t.Errorf("mod.VALUE = %v, want 42", v)
	}
	if got := embedTestAttrString(t, obj, "__file__"); got != mountPath+"/mod.py" {
		t.Errorf("mod.__file__ = %q, want %q", got, mountPath+"/mod.py")
	}
	if _, ok := mod.Globals.Get("__cached__"); ok {
		t.Error("mod has __cached__, want it absent for an embedded module")
	}
	specObj, ok := mod.Globals.Get("__spec__")
	if !ok {
		t.Fatal("mod has no __spec__")
	}
	spec, ok := specObj.(*importbootstrap.ModuleSpec)
	if !ok {
		t.Fatalf("mod.__spec__ is %T, want *importbootstrap.ModuleSpec", specObj)
	}
	if origin := embedTestAttrString(t, spec, "origin"); origin != mountPath+"/mod.py" {
		t.Errorf("spec.origin = %q, want %q", origin, mountPath+"/mod.py")
	}
	if cached, err := python.GetAttrString(spec, "cached"); err != nil || cached != python.Object(python.None) {
		t.Errorf("spec.cached = %v, %v; want None", cached, err)
	}
	hasLocation, err := python.GetAttrString(spec, "has_location")
	if err != nil {
		t.Fatalf("spec.has_location lookup failed: %v", err)
	}
	if truth, err := python.ObjectIsTrue(hasLocation); err != nil || !truth {
		t.Errorf("spec.has_location = %v, %v; want True", hasLocation, err)
	}
	loaderObj, ok := mod.Globals.Get("__loader__")
	if !ok {
		t.Fatal("mod has no __loader__")
	}
	loader, ok := loaderObj.(*importbootstrap.SourceFileLoader)
	if !ok {
		t.Fatalf("mod.__loader__ is %T, want *importbootstrap.SourceFileLoader", loaderObj)
	}
	if loaderObj.Type().Name != "SourceFileLoader" {
		t.Errorf("loader type name = %q, want SourceFileLoader", loaderObj.Type().Name)
	}
	if spec.Loader != python.Object(loader) {
		t.Error("spec.loader is not the module's __loader__")
	}
	// CPython's default object equality is identity; linecache compares a
	// module's __loader__ with __spec__.loader.
	if eq, err := python.Eq(loaderObj, loaderObj); err != nil || eq != python.Object(python.True) {
		t.Errorf("loader == loader = %v, %v; want True", eq, err)
	}
	if ne, err := python.Ne(loaderObj, loaderObj); err != nil || ne != python.Object(python.False) {
		t.Errorf("loader != loader = %v, %v; want False", ne, err)
	}
	if name := embedTestAttrString(t, loader, "name"); name != "mod" {
		t.Errorf("loader.name = %q, want mod", name)
	}
	if path := embedTestAttrString(t, loader, "path"); path != mountPath+"/mod.py" {
		t.Errorf("loader.path = %q, want %q", path, mountPath+"/mod.py")
	}
	filename, err := embedTestCallLoader(t, loader, "get_filename", python.String("mod"))
	if err != nil || filename != python.Object(python.String(mountPath+"/mod.py")) {
		t.Errorf("loader.get_filename() = %v, %v; want %q", filename, err, mountPath+"/mod.py")
	}
	gotSource, err := embedTestCallLoader(t, loader, "get_source", python.String("mod"))
	if err != nil {
		t.Fatalf("loader.get_source() failed: %v", err)
	}
	if gotSource != python.Object(python.String(source)) {
		t.Errorf("loader.get_source() = %q, want source", gotSource)
	}
	isPkg, err := embedTestCallLoader(t, loader, "is_package", python.String("mod"))
	if err != nil || isPkg != python.Object(python.False) {
		t.Errorf("loader.is_package(mod) = %v, %v; want False", isPkg, err)
	}
	gotData, err := embedTestCallLoader(t, loader, "get_data", python.String(mountPath+"/mod.py"))
	if err != nil {
		t.Fatalf("loader.get_data(mod.py) failed: %v", err)
	}
	if bytes, ok := gotData.(python.Bytes); !ok || string(bytes) != source {
		t.Errorf("loader.get_data(mod.py) = %v, want source bytes", gotData)
	}
	// get_data error cases: missing, directory, outside the mount, bad type.
	if _, err := embedTestCallLoader(t, loader, "get_data", python.String(mountPath+"/missing.py")); !python.IsException(python.FileNotFoundError, err) {
		t.Errorf("get_data(missing) error = %v, want FileNotFoundError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", python.String(mountPath)); !python.IsException(python.IsADirectoryError, err) {
		t.Errorf("get_data(mount root) error = %v, want IsADirectoryError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", python.String("/etc/passwd")); !python.IsException(python.FileNotFoundError, err) {
		t.Errorf("get_data(outside mount) error = %v, want FileNotFoundError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", python.Int(1)); !python.IsException(python.TypeError, err) {
		t.Errorf("get_data(non-str) error = %v, want TypeError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_source"); !python.IsException(python.TypeError, err) {
		t.Errorf("get_source() with no args error = %v, want TypeError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data"); !python.IsException(python.TypeError, err) {
		t.Errorf("get_data() with no args error = %v, want TypeError", err)
	}
	if err := importbootstrap.InvalidateCaches(ctx); err != nil {
		t.Errorf("InvalidateCaches with an embedded mount failed: %v", err)
	}
	// Reloading an embedded module goes through importlib.reload and the
	// _bootstrap._exec shim, which reads the source from the FS again.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", python.NewStringDict(), python.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	importlib, err := ctx.GetModule("importlib")
	if err != nil {
		t.Fatalf("GetModule(importlib) failed: %v", err)
	}
	reloadAttr, err := python.GetAttrString(importlib, "reload")
	if err != nil {
		t.Fatalf("importlib.reload lookup failed: %v", err)
	}
	mod.Globals.Set("VALUE", python.Int(0))
	if _, err := python.Call(reloadAttr, python.Tuple{mod}, python.StringDict{}); err != nil {
		t.Fatalf("importlib.reload(mod) failed: %v", err)
	}
	if v, _ := mod.Globals.Get("VALUE"); v != python.Object(python.Int(42)) {
		t.Errorf("mod.VALUE after reload = %v, want 42", v)
	}
}

// TestEmbeddedMountPackageAndNamespace imports a package, its child, and a
// namespace directory without __init__.py from one FS mount.
func TestEmbeddedMountPackageAndNamespace(t *testing.T) {
	const mountPath = "/gp94/pkg"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"pkg/__init__.py": &fstest.MapFile{Data: []byte("PKG = 'p'\n")},
		"pkg/sub.py":      &fstest.MapFile{Data: []byte("SUB = 7\n")},
		"ns/child.py":     &fstest.MapFile{Data: []byte("CHILD = 9\n")},
	})
	ctx := embedTestContext(t, mountPath)

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", python.NewStringDict(), python.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import pkg failed: %v", err)
	}
	pkg, err := ctx.GetModule("pkg")
	if err != nil {
		t.Fatalf("GetModule(pkg) failed: %v", err)
	}
	if got := embedTestAttrString(t, pkg, "__file__"); got != mountPath+"/pkg/__init__.py" {
		t.Errorf("pkg.__file__ = %q, want %q", got, mountPath+"/pkg/__init__.py")
	}
	pathObj, ok := pkg.Globals.Get("__path__")
	if !ok {
		t.Fatal("pkg has no __path__")
	}
	if paths := embedTestListStrings(t, pathObj); len(paths) != 1 || paths[0] != mountPath+"/pkg" {
		t.Errorf("pkg.__path__ = %v, want [%s]", paths, mountPath+"/pkg")
	}
	loaderObj, _ := pkg.Globals.Get("__loader__")
	loader, ok := loaderObj.(*importbootstrap.SourceFileLoader)
	if !ok {
		t.Fatalf("pkg.__loader__ is %T, want *importbootstrap.SourceFileLoader", loaderObj)
	}
	isPkg, err := embedTestCallLoader(t, loader, "is_package", python.String("pkg"))
	if err != nil || isPkg != python.Object(python.True) {
		t.Errorf("loader.is_package(pkg) = %v, %v; want True", isPkg, err)
	}
	if origin := embedTestAttrString(t, loader, "path"); origin != mountPath+"/pkg/__init__.py" {
		t.Errorf("loader.path = %q, want %q", origin, mountPath+"/pkg/__init__.py")
	}
	if _, ok := pkg.Globals.Get("__cached__"); ok {
		t.Error("pkg has __cached__, want it absent")
	}

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", python.NewStringDict(), python.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import pkg.sub failed: %v", err)
	}
	sub, err := ctx.GetModule("pkg.sub")
	if err != nil {
		t.Fatalf("GetModule(pkg.sub) failed: %v", err)
	}
	if got := embedTestAttrString(t, sub, "__file__"); got != mountPath+"/pkg/sub.py" {
		t.Errorf("pkg.sub.__file__ = %q, want %q", got, mountPath+"/pkg/sub.py")
	}
	if v, _ := sub.Globals.Get("SUB"); v != python.Object(python.Int(7)) {
		t.Errorf("pkg.sub.SUB = %v, want 7", v)
	}

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "ns.child", python.NewStringDict(), python.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import ns.child failed: %v", err)
	}
	ns, err := ctx.GetModule("ns")
	if err != nil {
		t.Fatalf("GetModule(ns) failed: %v", err)
	}
	if _, ok := ns.Globals.Get("__file__"); ok {
		t.Error("namespace package ns has __file__, want it absent")
	}
	nsPathObj, ok := ns.Globals.Get("__path__")
	if !ok {
		t.Fatal("namespace package ns has no __path__")
	}
	if paths := embedTestListStrings(t, nsPathObj); len(paths) != 1 || paths[0] != mountPath+"/ns" {
		t.Errorf("ns.__path__ = %v, want [%s]", paths, mountPath+"/ns")
	}
	if loaderObj, ok := ns.Globals.Get("__loader__"); !ok || loaderObj != python.Object(python.None) {
		t.Errorf("ns.__loader__ = %v (ok=%v), want None", loaderObj, ok)
	}
	child, err := ctx.GetModule("ns.child")
	if err != nil {
		t.Fatalf("GetModule(ns.child) failed: %v", err)
	}
	if got := embedTestAttrString(t, child, "__file__"); got != mountPath+"/ns/child.py" {
		t.Errorf("ns.child.__file__ = %q, want %q", got, mountPath+"/ns/child.py")
	}
	if v, _ := child.Globals.Get("CHILD"); v != python.Object(python.Int(9)) {
		t.Errorf("ns.child.CHILD = %v, want 9", v)
	}
}

// TestEmbeddedMountSyntaxErrorFilename checks that a syntax error in an
// embedded module reports the virtual path and removes the failed module from
// sys.modules.
func TestEmbeddedMountSyntaxErrorFilename(t *testing.T) {
	const mountPath = "/gp94/syntax"
	const virtualPath = mountPath + "/bad.py"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"bad.py": &fstest.MapFile{Data: []byte("def broken(:\n    pass\n")},
	})
	ctx := embedTestContext(t, mountPath)

	_, err := importbootstrap.ImportModuleLevelObject(ctx, "bad", python.NewStringDict(), python.NewStringDict(), nil, 0)
	if err == nil {
		t.Fatal("import bad succeeded, want SyntaxError")
	}
	if !python.IsException(python.SyntaxError, err) {
		t.Fatalf("import bad error = %v (%s), want SyntaxError", err, embedTestExcText(t, err))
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
	}
	filename, ok := exc.Dict.Get("filename")
	if !ok || filename != python.Object(python.String(virtualPath)) {
		t.Errorf("SyntaxError.filename = %v (ok=%v), want %q", filename, ok, virtualPath)
	}
	if _, err := ctx.GetModule("bad"); err == nil {
		t.Error("failed embedded module bad is still in sys.modules")
	}
}
