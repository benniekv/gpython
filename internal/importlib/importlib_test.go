// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 16: the CPython 3.15 importlib package carried as source.
//
// The tests cover the _imp builtin module the 3.15 package calls, the loading
// of importlib and its abc, machinery and util submodules, import_module,
// invalidate_caches and reload, the ModuleSpec origin and __file__ of the
// importlib package, and that the generated sources match the generator output
// for the CPython 3.15 interpreter's importlib files.
package importlib_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// newImportlibTestContext creates a fresh context for an importlib test.
func newImportlibTestContext(t *testing.T) pytypes.Context {
	t.Helper()
	ctx := python.NewContext(python.DefaultContextOpts())
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	return ctx
}

// runImportlibSource compiles and runs source in a fresh context.
func runImportlibSource(t *testing.T, ctx pytypes.Context, source string) {
	t.Helper()
	code, err := compile.Compile(source, "<importlib_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{FileDesc: "<importlib_test>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatalf("running source failed: %v", err)
	}
}

// TestImpModule checks the _imp functions the 3.15 importlib source calls.
func TestImpModule(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, `
import _imp
import importlib.util

assert _imp.extension_suffixes() == []
assert _imp.lock_held() is False
_imp.acquire_lock()
assert _imp.lock_held() is True
_imp.acquire_lock()
_imp.release_lock()
assert _imp.lock_held() is True
_imp.release_lock()
assert _imp.lock_held() is False
try:
    _imp.release_lock()
except RuntimeError as e:
    assert str(e) == "not holding the import lock"
else:
    assert False

assert _imp.is_builtin("sys") != 0
assert _imp.is_builtin("importlib") == 0
assert _imp.is_frozen("importlib") is False
assert _imp.find_frozen("importlib") is None
assert _imp.init_frozen("nosuch") is None
assert _imp.exec_builtin(None) == 0
assert _imp.exec_dynamic(None) == 0
assert _imp.pyc_magic_number_token == 0xa0d0e52
assert _imp.check_hash_based_pycs == "default"
assert _imp.source_hash(0, b"abc") == _imp.source_hash(0, b"abc")
assert _imp.source_hash(0, b"abc") != _imp.source_hash(0, b"abd")

assert _imp._set_lazy_attributes(None, "nosuch") is None
_imp._override_frozen_modules_for_tests(0)

try:
    _imp.create_dynamic(importlib.util.find_spec('sys'))
except ImportError:
    pass
else:
    assert False
try:
    _imp.get_frozen_object("nosuch")
except ImportError:
    pass
else:
    assert False
try:
    _imp.is_frozen_package("nosuch")
except ImportError:
    pass
else:
    assert False
try:
    _imp._override_multi_interp_extensions_check(1)
except RuntimeError:
    pass
else:
    assert False
`)
}

// TestImportlib315PackageLoads checks that importlib and its abc, machinery
// and util submodules load from the carried CPython 3.15 source with their
// 3.15 API surface.
func TestImportlib315PackageLoads(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, `
import importlib
import importlib.abc
import importlib.machinery
import importlib.util
import sys

assert importlib.__all__ == ['__import__', 'import_module', 'invalidate_caches', 'reload']
assert importlib.__name__ == 'importlib'
assert importlib.__package__ == 'importlib'
assert importlib.__path__ == ['/lib/python3.15/importlib']

assert importlib.abc.__all__ == [
    'Loader', 'MetaPathFinder', 'PathEntryFinder',
    'ResourceLoader', 'InspectLoader', 'ExecutionLoader',
    'FileLoader', 'SourceLoader',
]
assert importlib.abc.__file__ == '/lib/python3.15/importlib/abc.py'
assert importlib.abc.InspectLoader.__name__ == 'InspectLoader'
assert importlib.abc.SourceLoader.__name__ == 'SourceLoader'

assert importlib.machinery.__file__ == '/lib/python3.15/importlib/machinery.py'
assert importlib.machinery.SOURCE_SUFFIXES == ['.py']
assert importlib.machinery.BYTECODE_SUFFIXES == ['.pyc']
assert importlib.machinery.EXTENSION_SUFFIXES == []
assert importlib.machinery.all_suffixes() == ['.py', '.pyc']
assert importlib.machinery.PathFinder is sys.meta_path[2]
assert importlib.machinery.BuiltinImporter is sys.meta_path[0]
assert importlib.machinery.FrozenImporter is sys.meta_path[1]
assert importlib.machinery.SourceFileLoader.__name__ == 'SourceFileLoader'
assert importlib.machinery.FileFinder.__name__ == 'FileFinder'

assert importlib.util.__file__ == '/lib/python3.15/importlib/util.py'
assert importlib.util.MAGIC_NUMBER == b'R\x0e\r\n'
assert importlib.util.resolve_name('.b', 'a') == 'a.b'
assert importlib.util.cache_from_source('/tmp/x.py') == '/tmp/__pycache__/x.cpython-315.pyc'
assert importlib.util.source_from_cache('/tmp/__pycache__/x.cpython-315.pyc') == '/tmp/x.py'
assert importlib.util.decode_source(b'x=1\n') == 'x=1\n'
assert importlib.util.find_spec('sys').name == 'sys'
assert importlib.util.spec_from_file_location('x', '/tmp/x.py').name == 'x'
`)
}

// TestImportlibSpecOriginAndFile checks the ModuleSpec of the carried
// importlib package at the Go level: a source package with a virtual absolute
// origin and __file__.
func TestImportlibSpecOriginAndFile(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, "import importlib\n")
	mod, err := ctx.GetModule("importlib")
	if err != nil {
		t.Fatalf("GetModule(importlib) failed: %v", err)
	}
	const wantOrigin = "/lib/python3.15/importlib/__init__.py"

	specObj, ok := mod.Globals.Get("__spec__")
	if !ok {
		t.Fatal("importlib has no __spec__")
	}
	spec, ok := specObj.(*importbootstrap.ModuleSpec)
	if !ok {
		t.Fatalf("__spec__ is %T, want *importbootstrap.ModuleSpec", specObj)
	}
	if spec.Name != "importlib" {
		t.Errorf("spec.Name = %q, want importlib", spec.Name)
	}
	if spec.Origin != pytypes.Object(pytypes.String(wantOrigin)) {
		t.Errorf("spec.Origin = %v, want %q", spec.Origin, wantOrigin)
	}
	if !spec.SetFileattr {
		t.Error("spec.SetFileattr = false, want true")
	}
	if _, ok := spec.Loader.(*importbootstrap.SourceFileLoader); !ok {
		t.Errorf("spec.Loader is %T, want *importbootstrap.SourceFileLoader", spec.Loader)
	}
	fileObj, ok := mod.Globals.Get("__file__")
	if !ok {
		t.Fatal("importlib has no __file__")
	}
	if fileObj != pytypes.Object(pytypes.String(wantOrigin)) {
		t.Errorf("__file__ = %v, want %q", fileObj, wantOrigin)
	}
	pkgObj, ok := mod.Globals.Get("__package__")
	if !ok || pkgObj != pytypes.Object(pytypes.String("importlib")) {
		t.Errorf("__package__ = %v, want importlib", pkgObj)
	}
}

// TestImportModuleInvalidateCachesReload checks the public functions the 3.15
// importlib/__init__.py defines over the _frozen_importlib shim.
func TestImportModuleInvalidateCachesReload(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, `
import importlib
import importlib.util
import sys

assert importlib.import_module('sys') is sys
assert importlib.import_module('.util', 'importlib') is importlib.util
assert importlib.invalidate_caches() is None
assert importlib.reload(sys) is sys
assert importlib.reload(importlib.util).__name__ == 'importlib.util'

try:
    importlib.import_module('nosuchmod_xyz')
except ModuleNotFoundError as e:
    assert e.name == 'nosuchmod_xyz'
else:
    assert False
`)
}

// TestLoaderBasicsAndAbcClasses checks the _LoaderBasics methods that
// importlib.abc copies into InspectLoader and the defunctional Loader base,
// both through an instance and through the class.
func TestLoaderBasicsAndAbcClasses(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, `
import importlib.abc
import importlib.util
import _frozen_importlib_external


class L(importlib.abc.Loader):
    def create_module(self, spec):
        return None

    def exec_module(self, module):
        pass


spec = importlib.util.spec_from_loader('myx', L())
mod = importlib.util.module_from_spec(spec)
assert mod.__name__ == 'myx'
assert importlib.abc.Loader.create_module(None, None) is None


class I(importlib.abc.InspectLoader):
    def get_source(self, fullname):
        return 'x = 42'

    def get_code(self, fullname):
        return compile('x = 42', '<i>', 'exec')

    def get_filename(self, fullname):
        return '/tmp/myx.py'


i = I()
i.exec_module(mod)
assert mod.x == 42
importlib.abc.InspectLoader.exec_module(i, mod)


class J(_frozen_importlib_external._LoaderBasics):
    def get_filename(self, fullname):
        return '/tmp/pkg/__init__.py'


j = J()
assert j.is_package('pkg') is True
assert j.is_package('__init__') is False
assert _frozen_importlib_external._LoaderBasics.is_package(j, 'pkg') is True
assert j.create_module(None) is None
`)
}

// TestSourcesInStepWithGenerator checks that every generated file of
// internal/importlib (sources.go and the sources_*.go part files) is the
// generator's output for the CPython 3.15 interpreter's importlib files.
//
// The comparison needs a CPython 3.15 interpreter to read the oracle's
// importlib directory from, so it is skipped when none is on PATH. CI with a
// python3.15 binary runs the full check.
func TestSourcesInStepWithGenerator(t *testing.T) {
	python, ok := findPython315()
	if !ok {
		t.Skip("no python3.15 interpreter on PATH; cannot regenerate internal/importlib/sources.go")
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "sources.go")
	cmd := exec.Command("go", "run", "gen_importlib.go", "-python", python, "-o", out)
	cmd.Dir = "."
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("generator failed: %v\n%s", err, stderr.String())
	}
	generated, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%q) failed: %v", dir, err)
	}
	committed, err := filepath.Glob("sources*.go")
	if err != nil {
		t.Fatalf("Glob(sources*.go) failed: %v", err)
	}
	if len(committed) != len(generated) {
		t.Errorf("internal/importlib has %d sources*.go files, the generator writes %d: %v",
			len(committed), len(generated), committed)
	}
	for _, entry := range generated {
		name := entry.Name()
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("ReadFile(%q) failed: %v", name, err)
		}
		want, err := os.ReadFile(name)
		if err != nil {
			t.Errorf("generated file %s is missing from internal/importlib: %v; run make generate-importlib", name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("internal/importlib/%s is out of step with the generator output for %s; run make generate-importlib\n%s", name, python, firstLineDiff(got, want))
		}
	}
}

// findPython315 returns the path of a CPython 3.15 interpreter on PATH. It
// prefers python3.15 and falls back to a python3 whose version is 3.15.x.
func findPython315() (string, bool) {
	if path, err := exec.LookPath("python3.15"); err == nil {
		return path, true
	}
	path, err := exec.LookPath("python3")
	if err != nil {
		return "", false
	}
	out, err := exec.Command(path, "-c", "import sys; print(sys.version.split()[0])").Output()
	if err != nil {
		return "", false
	}
	if !strings.HasPrefix(strings.TrimSpace(string(out)), "3.15.") {
		return "", false
	}
	return path, true
}

// firstLineDiff returns the first line where a and b differ, for a test
// failure message.
func firstLineDiff(a, b []byte) string {
	aLines := strings.Split(string(a), "\n")
	bLines := strings.Split(string(b), "\n")
	for i := 0; i < len(aLines) || i < len(bLines); i++ {
		var al, bl string
		if i < len(aLines) {
			al = aLines[i]
		}
		if i < len(bLines) {
			bl = bLines[i]
		}
		if al != bl {
			return "first difference at line " + strconv.Itoa(i+1)
		}
	}
	return "files differ"
}
