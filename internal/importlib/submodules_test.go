// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 51: the importlib submodules carried from CPython 3.15.2.
//
// The tests cover the registration of every carried module with its virtual
// path, the importlib.util.find_spec specs of the four submodule imports the
// phase adds (importlib.readers, importlib.simple, importlib.resources and
// importlib.metadata), and the differential probe in tests/ whose golden is
// generated from CPython 3.15.2.
package importlib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
	"github.com/go-python/gpython/internal/pytypes"
)

// carriedImportlibModules lists every module of CPython 3.15's importlib
// package that internal/importlib carries, with the virtual __file__ path
// the module reports. The bootstrap halves are absent: gpython provides
// _frozen_importlib and _frozen_importlib_external in Go instead.
var carriedImportlibModules = []struct {
	name string
	path string
}{
	{"importlib", "/lib/python3.15/importlib/__init__.py"},
	{"importlib._abc", "/lib/python3.15/importlib/_abc.py"},
	{"importlib.abc", "/lib/python3.15/importlib/abc.py"},
	{"importlib.machinery", "/lib/python3.15/importlib/machinery.py"},
	{"importlib.util", "/lib/python3.15/importlib/util.py"},
	{"importlib.readers", "/lib/python3.15/importlib/readers.py"},
	{"importlib.simple", "/lib/python3.15/importlib/simple.py"},
	{"importlib.resources", "/lib/python3.15/importlib/resources/__init__.py"},
	{"importlib.resources._adapters", "/lib/python3.15/importlib/resources/_adapters.py"},
	{"importlib.resources._common", "/lib/python3.15/importlib/resources/_common.py"},
	{"importlib.resources._functional", "/lib/python3.15/importlib/resources/_functional.py"},
	{"importlib.resources._itertools", "/lib/python3.15/importlib/resources/_itertools.py"},
	{"importlib.resources.abc", "/lib/python3.15/importlib/resources/abc.py"},
	{"importlib.resources.readers", "/lib/python3.15/importlib/resources/readers.py"},
	{"importlib.resources.simple", "/lib/python3.15/importlib/resources/simple.py"},
	{"importlib.metadata", "/lib/python3.15/importlib/metadata/__init__.py"},
	{"importlib.metadata._adapters", "/lib/python3.15/importlib/metadata/_adapters.py"},
	{"importlib.metadata._collections", "/lib/python3.15/importlib/metadata/_collections.py"},
	{"importlib.metadata._context", "/lib/python3.15/importlib/metadata/_context.py"},
	{"importlib.metadata._functools", "/lib/python3.15/importlib/metadata/_functools.py"},
	{"importlib.metadata._itertools", "/lib/python3.15/importlib/metadata/_itertools.py"},
	{"importlib.metadata._meta", "/lib/python3.15/importlib/metadata/_meta.py"},
	{"importlib.metadata._text", "/lib/python3.15/importlib/metadata/_text.py"},
	{"importlib.metadata._typing", "/lib/python3.15/importlib/metadata/_typing.py"},
	{"importlib.metadata.diagnose", "/lib/python3.15/importlib/metadata/diagnose.py"},
}

// TestCarriedModulesRegistered checks that every module of the 3.15 importlib
// package is registered as embedded source under its dotted name and virtual
// path, with the Python source attached.
func TestCarriedModulesRegistered(t *testing.T) {
	for _, tc := range carriedImportlibModules {
		impl := pytypes.LookupEmbeddedSourceImpl(tc.name)
		if impl == nil {
			t.Errorf("module %s is not registered as embedded source", tc.name)
			continue
		}
		if !impl.IsEmbeddedSource() {
			t.Errorf("module %s: IsEmbeddedSource() = false, want true", tc.name)
		}
		if impl.Info.Name != tc.name {
			t.Errorf("module %s: Info.Name = %q", tc.name, impl.Info.Name)
		}
		if impl.Info.FileDesc != tc.path {
			t.Errorf("module %s: Info.FileDesc = %q, want %q", tc.name, impl.Info.FileDesc, tc.path)
		}
		if impl.CodeSrc == "" {
			t.Errorf("module %s: CodeSrc is empty", tc.name)
		}
	}
}

// TestImportlibSubmoduleFindSpec checks that importlib.util.find_spec
// resolves importlib.readers, importlib.simple, importlib.resources and
// importlib.metadata from the carried source without executing the module,
// with the virtual origin, the SourceFileLoader and the package
// submodule_search_locations the importlib package itself reports.
func TestImportlibSubmoduleFindSpec(t *testing.T) {
	ctx := newImportlibTestContext(t)
	runImportlibSource(t, ctx, `
import importlib.util
import sys

expected = {
    'importlib.readers': ('/lib/python3.15/importlib/readers.py', False),
    'importlib.simple': ('/lib/python3.15/importlib/simple.py', False),
    'importlib.resources': ('/lib/python3.15/importlib/resources/__init__.py', True),
    'importlib.metadata': ('/lib/python3.15/importlib/metadata/__init__.py', True),
}

for name, (origin, is_package) in expected.items():
    spec = importlib.util.find_spec(name)
    assert spec is not None, name
    assert spec.name == name, name
    assert spec.origin == origin, (name, spec.origin)
    # A package spec's parent is its own name; a module spec's is the package.
    assert spec.parent == (name if is_package else 'importlib'), (name, spec.parent)
    assert type(spec.loader).__name__ == 'SourceFileLoader', name
    # find_spec reads the carried source; it must not execute the module.
    assert name not in sys.modules, name
    if is_package:
        assert list(spec.submodule_search_locations) == [origin.rsplit('/', 1)[0]], name
    else:
        assert spec.submodule_search_locations is None, name

assert importlib.util.find_spec('importlib.missing') is None
`)
}

// TestImportlibSubmodulesScript runs the differential probe for the carried
// importlib submodules against the CPython 3.15.2 golden output.
func TestImportlibSubmodulesScript(t *testing.T) {
	gpytest.RunScript(t, "tests/importlib_submodules.py")
}
