// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hooks and per-context state the Go import pipeline owns.
//
// internal/importbootstrap implements the import pipeline and imports this
// package; this package cannot import the pipeline. These narrow extension
// points let the core resolve a PEP 810 lazy import stored in a module
// dictionary and carry the pipeline's per-context state without a cycle.
package pytypes

// ImportState holds the per-context state the import pipeline owns.
//
// CPython 3.15 keeps the same fields in PyInterpreterState.imports
// (Python/import.c:94-126): lazy_imports_mode, lazy_imports_filter,
// lazy_modules, lazy_pending_submodules and the resolving set. The core
// stores it, creates it in NewModuleStore, and exposes the sys module
// accessors; the import pipeline owns the meaning of every field and updates
// them.
type ImportState struct {
	// LazyMode is the PEP 810 mode, "normal" (default) or "all".
	LazyMode string
	// LazyFilter is the callable installed by sys.set_lazy_imports_filter,
	// or nil when no filter is set.
	LazyFilter Object
	// LazyModules is the Python-visible sys.lazy_modules set of module names
	// whose import is currently deferred.
	LazyModules *Set
	// LazyPending records pending lazy submodule declarations: parent module
	// name -> child attribute name -> root LazyImport source (nil for a
	// from-import alias registered only for lazy_modules).
	LazyPending map[string]map[string]Object
	// LazyResolving tracks LazyImport proxies being resolved so a cycle
	// raises an ImportError instead of recursing forever.
	LazyResolving map[Object]bool
}

// NewImportState makes an ImportState with CPython 3.15's defaults: mode
// "normal", an empty sys.lazy_modules set and empty pending and resolving
// maps.
func NewImportState() *ImportState {
	return &ImportState{
		LazyMode:      "normal",
		LazyModules:   NewSet(),
		LazyPending:   make(map[string]map[string]Object),
		LazyResolving: make(map[Object]bool),
	}
}

// LazyResolver is the PEP 810 hook that internal/importbootstrap installs:
// GetAttrString uses it to detect and resolve a LazyImport proxy stored in a
// module dictionary, and moduleGetattr uses it to load a pending lazy
// submodule before the PEP 562 fallback.
//
// When LazyResolve is nil the core behaves as a context with no lazy
// resolution: no reification and no pending submodule load.
type LazyResolver interface {
	// IsLazyProxy reports whether o is a PEP 810 LazyImport proxy.
	IsLazyProxy(o Object) bool
	// ReifyLazyImport resolves proxy and replaces it in namespace under name
	// when namespace still holds that exact proxy.
	ReifyLazyImport(ctx Context, proxy Object, name string, namespace StringDict) (Object, error)
	// TryLoadLazySubmodule loads a pending lazy submodule of m named attr. It
	// returns handled true when a declaration was resolved or raised an error.
	TryLoadLazySubmodule(ctx Context, m *Module, attr string) (Object, bool, error)
}

// LazyResolve is set by internal/importbootstrap's init.
var LazyResolve LazyResolver

// isNoneObject reports whether o is absent or Python's None.
func isNoneObject(o Object) bool {
	return o == nil || o == None
}
