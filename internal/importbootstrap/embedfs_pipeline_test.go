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
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// embedTestContext creates a context with the given sys.path and closes it
// when the test finishes.
func embedTestContext(t *testing.T, sysPaths ...string) pytypes.Context {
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
		return err.Error()
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return text
}

// embedTestAttrString reads a string attribute from obj, failing when it is
// absent or not a string.
func embedTestAttrString(t *testing.T, obj pytypes.Object, name string) string {
	t.Helper()
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%s) failed: %v", name, err)
	}
	s, ok := attr.(pytypes.String)
	if !ok {
		t.Fatalf("%s is %T, want pytypes.String", name, attr)
	}
	return string(s)
}

// embedTestListStrings converts a Python list of strings to Go strings.
func embedTestListStrings(t *testing.T, obj pytypes.Object) []string {
	t.Helper()
	list, ok := obj.(*pytypes.List)
	if !ok {
		t.Fatalf("value is %T, want *pytypes.List", obj)
	}
	out := make([]string, 0, list.Len())
	for _, item := range list.Items {
		s, ok := item.(pytypes.String)
		if !ok {
			t.Fatalf("list item is %T, want pytypes.String", item)
		}
		out = append(out, string(s))
	}
	return out
}

// embedTestCallLoader calls a Python-visible method on loader.
func embedTestCallLoader(t *testing.T, loader pytypes.Object, method string, args ...pytypes.Object) (pytypes.Object, error) {
	t.Helper()
	attr, err := pytypes.GetAttrString(loader, method)
	if err != nil {
		t.Fatalf("GetAttrString(loader, %s) failed: %v", method, err)
	}
	return pytypes.Call(attr, pytypes.Tuple(args), pytypes.StringDict{})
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

	obj, err := importbootstrap.ImportModuleLevelObject(ctx, "mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import mod failed: %v", err)
	}
	mod, err := ctx.GetModule("mod")
	if err != nil {
		t.Fatalf("GetModule(mod) failed: %v", err)
	}
	if v, _ := mod.Globals.Get("VALUE"); v != pytypes.Object(pytypes.Int(42)) {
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
	if cached, err := pytypes.GetAttrString(spec, "cached"); err != nil || cached != pytypes.Object(pytypes.None) {
		t.Errorf("spec.cached = %v, %v; want None", cached, err)
	}
	hasLocation, err := pytypes.GetAttrString(spec, "has_location")
	if err != nil {
		t.Fatalf("spec.has_location lookup failed: %v", err)
	}
	if truth, err := pytypes.ObjectIsTrue(hasLocation); err != nil || !truth {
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
	if spec.Loader != pytypes.Object(loader) {
		t.Error("spec.loader is not the module's __loader__")
	}
	// CPython's default object equality is identity; linecache compares a
	// module's __loader__ with __spec__.loader.
	if eq, err := pytypes.Eq(loaderObj, loaderObj); err != nil || eq != pytypes.Object(pytypes.True) {
		t.Errorf("loader == loader = %v, %v; want True", eq, err)
	}
	if ne, err := pytypes.Ne(loaderObj, loaderObj); err != nil || ne != pytypes.Object(pytypes.False) {
		t.Errorf("loader != loader = %v, %v; want False", ne, err)
	}
	if name := embedTestAttrString(t, loader, "name"); name != "mod" {
		t.Errorf("loader.name = %q, want mod", name)
	}
	if path := embedTestAttrString(t, loader, "path"); path != mountPath+"/mod.py" {
		t.Errorf("loader.path = %q, want %q", path, mountPath+"/mod.py")
	}
	filename, err := embedTestCallLoader(t, loader, "get_filename", pytypes.String("mod"))
	if err != nil || filename != pytypes.Object(pytypes.String(mountPath+"/mod.py")) {
		t.Errorf("loader.get_filename() = %v, %v; want %q", filename, err, mountPath+"/mod.py")
	}
	gotSource, err := embedTestCallLoader(t, loader, "get_source", pytypes.String("mod"))
	if err != nil {
		t.Fatalf("loader.get_source() failed: %v", err)
	}
	if gotSource != pytypes.Object(pytypes.String(source)) {
		t.Errorf("loader.get_source() = %q, want source", gotSource)
	}
	isPkg, err := embedTestCallLoader(t, loader, "is_package", pytypes.String("mod"))
	if err != nil || isPkg != pytypes.Object(pytypes.False) {
		t.Errorf("loader.is_package(mod) = %v, %v; want False", isPkg, err)
	}
	gotData, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(mountPath+"/mod.py"))
	if err != nil {
		t.Fatalf("loader.get_data(mod.py) failed: %v", err)
	}
	if bytes, ok := gotData.(pytypes.Bytes); !ok || string(bytes) != source {
		t.Errorf("loader.get_data(mod.py) = %v, want source bytes", gotData)
	}
	// get_data error cases: missing, directory, outside the mount, bad type.
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(mountPath+"/missing.py")); !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("get_data(missing) error = %v, want FileNotFoundError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(mountPath)); !pytypes.IsException(pytypes.IsADirectoryError, err) {
		t.Errorf("get_data(mount root) error = %v, want IsADirectoryError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.String("/etc/passwd")); !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("get_data(outside mount) error = %v, want FileNotFoundError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.Int(1)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("get_data(non-str) error = %v, want TypeError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_source"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("get_source() with no args error = %v, want TypeError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("get_data() with no args error = %v, want TypeError", err)
	}
	if err := importbootstrap.InvalidateCaches(ctx); err != nil {
		t.Errorf("InvalidateCaches with an embedded mount failed: %v", err)
	}
	// Reloading an embedded module goes through importlib.reload and the
	// _bootstrap._exec shim, which reads the source from the FS again.
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "importlib", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	importlib, err := ctx.GetModule("importlib")
	if err != nil {
		t.Fatalf("GetModule(importlib) failed: %v", err)
	}
	reloadAttr, err := pytypes.GetAttrString(importlib, "reload")
	if err != nil {
		t.Fatalf("importlib.reload lookup failed: %v", err)
	}
	mod.Globals.Set("VALUE", pytypes.Int(0))
	if _, err := pytypes.Call(reloadAttr, pytypes.Tuple{mod}, pytypes.StringDict{}); err != nil {
		t.Fatalf("importlib.reload(mod) failed: %v", err)
	}
	if v, _ := mod.Globals.Get("VALUE"); v != pytypes.Object(pytypes.Int(42)) {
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

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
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
	isPkg, err := embedTestCallLoader(t, loader, "is_package", pytypes.String("pkg"))
	if err != nil || isPkg != pytypes.Object(pytypes.True) {
		t.Errorf("loader.is_package(pkg) = %v, %v; want True", isPkg, err)
	}
	if origin := embedTestAttrString(t, loader, "path"); origin != mountPath+"/pkg/__init__.py" {
		t.Errorf("loader.path = %q, want %q", origin, mountPath+"/pkg/__init__.py")
	}
	if _, ok := pkg.Globals.Get("__cached__"); ok {
		t.Error("pkg has __cached__, want it absent")
	}

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "pkg.sub", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import pkg.sub failed: %v", err)
	}
	sub, err := ctx.GetModule("pkg.sub")
	if err != nil {
		t.Fatalf("GetModule(pkg.sub) failed: %v", err)
	}
	if got := embedTestAttrString(t, sub, "__file__"); got != mountPath+"/pkg/sub.py" {
		t.Errorf("pkg.sub.__file__ = %q, want %q", got, mountPath+"/pkg/sub.py")
	}
	if v, _ := sub.Globals.Get("SUB"); v != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("pkg.sub.SUB = %v, want 7", v)
	}

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "ns.child", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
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
	if loaderObj, ok := ns.Globals.Get("__loader__"); !ok || loaderObj != pytypes.Object(pytypes.None) {
		t.Errorf("ns.__loader__ = %v (ok=%v), want None", loaderObj, ok)
	}
	child, err := ctx.GetModule("ns.child")
	if err != nil {
		t.Fatalf("GetModule(ns.child) failed: %v", err)
	}
	if got := embedTestAttrString(t, child, "__file__"); got != mountPath+"/ns/child.py" {
		t.Errorf("ns.child.__file__ = %q, want %q", got, mountPath+"/ns/child.py")
	}
	if v, _ := child.Globals.Get("CHILD"); v != pytypes.Object(pytypes.Int(9)) {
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

	_, err := importbootstrap.ImportModuleLevelObject(ctx, "bad", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err == nil {
		t.Fatal("import bad succeeded, want SyntaxError")
	}
	if !pytypes.IsException(pytypes.SyntaxError, err) {
		t.Fatalf("import bad error = %v (%s), want SyntaxError", err, embedTestExcText(t, err))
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
	}
	filename, ok := exc.Dict.Get("filename")
	if !ok || filename != pytypes.Object(pytypes.String(virtualPath)) {
		t.Errorf("SyntaxError.filename = %v (ok=%v), want %q", filename, ok, virtualPath)
	}
	if _, err := ctx.GetModule("bad"); err == nil {
		t.Error("failed embedded module bad is still in sys.modules")
	}
}
