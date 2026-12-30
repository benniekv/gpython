// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package importbootstrap is gpython's Go import pipeline.
//
// It is the Go counterpart of CPython 3.15's frozen bootstrap modules:
// Lib/importlib/_bootstrap.py, Lib/importlib/_bootstrap_external.py and the
// import algorithm in Python/import.c and Objects/lazyimportobject.c. It owns
// the __import__ entry points, _gcd_import, _find_and_load, _find_spec, the
// meta path finders and path hooks, FileFinder, the source and sourceless
// loaders, ModuleSpec construction and _init_module_attrs, sys.path
// initialization and .pth processing, and the PEP 810 lazy import runtime.
//
// internal/pytypes is the object model this package builds on: Module,
// ModuleStore, ModuleImpl, Context, the module registries and the exported
// import state. This package imports internal/pytypes for the object model
// and internal/python only for the startup symbols it needs (Compile and the
// embedded mount registry). Because internal/pytypes cannot import this
// package, the core reaches back through two narrow hooks installed by this
// package's init: pytypes.LazyResolve for resolving PEP 810 lazy proxies and
// pending submodules, and the exported pytypes.ImportState plain data on
// ModuleStore.
//
// The Python-level modules stay modules: _imp lives in internal/stdlib/imp
// and _frozen_importlib, _frozen_importlib_external and the minimal abc,
// types and typing shims live in internal/stdlib/frozenimportlib. Both import
// this package, internal/pytypes and internal/python only.
package importbootstrap

import "github.com/go-python/gpython/internal/pytypes"

// GcdImport is CPython 3.15's _gcd_import: it sanity checks the name, resolves
// a relative name against package_ when level > 0, then finds and loads the
// module. It is the entry point the _frozen_importlib shim uses for
// _gcd_import.
func GcdImport(ctx pytypes.Context, name string, package_ pytypes.Object, level int) (*pytypes.Module, error) {
	return gcdImport(ctx, name, package_, level, importOptions{})
}

// ResolveName is CPython 3.15's _resolve_name: walk up level-1 dots from
// package_ and append name. It is the entry point the _frozen_importlib
// shim uses for _resolve_name.
func ResolveName(name, package_ string, level int) (string, error) {
	return resolveName(name, package_, level)
}

// FindSpec is CPython 3.15's _find_spec over sys.meta_path with no calling
// frame directory fallback. It is the entry point the _frozen_importlib shim
// uses for _find_spec.
func FindSpec(ctx pytypes.Context, name string, parentPath, target pytypes.Object) (*ModuleSpec, error) {
	return findSpec(ctx, name, parentPath, target, importOptions{})
}

// InitModuleAttrs is CPython 3.15's _init_module_attrs(spec, module, override)
// with the gpython spec table conditions documented on the implementation. It
// is exported for the _frozen_importlib shim's module_from_spec and _exec.
func InitModuleAttrs(spec *ModuleSpec, m *pytypes.Module, builtins *pytypes.Module, override bool) error {
	return initModuleAttrs(spec, m, builtins, override)
}

// LoaderGetDoc returns the docstring spec's loader supplies for __doc__, the
// GetDoc(spec) step of _init_module_attrs. It is exported for the pipeline
// tests and the frozen shim.
func LoaderGetDoc(loader pytypes.Object, spec *ModuleSpec) (pytypes.Object, error) {
	return loaderGetDoc(loader, spec)
}

// NewImportError builds an ImportError or ModuleNotFoundError carrying .name
// and .path, with msg passed as a formatting argument. It is exported for the
// _imp and _frozen_importlib shims.
func NewImportError(metatype *pytypes.Type, msg, name string, path pytypes.Object) *pytypes.Exception {
	return newImportError(metatype, msg, name, path)
}

// ReprName returns the Python repr of a module or attribute name. It is
// exported for the _frozen_importlib shim's error messages.
func ReprName(name string) string {
	return reprName(name)
}

// SourceReadError converts a source-read failure during import into the
// Python exception loadUnlocked raises: FileNotFoundError for a missing file
// and OSError for any other embedded FS read failure. It is exported for the
// _frozen_importlib shim's _exec.
func SourceReadError(virtualPath string, err error) error {
	return sourceReadError(virtualPath, err)
}
