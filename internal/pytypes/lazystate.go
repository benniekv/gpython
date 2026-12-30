// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The core-side accessors for the PEP 810 lazy import state that the import
// pipeline owns. The fields live in ModuleStore.Import (ImportState); these
// methods keep the sys module and the pipeline tests working without the
// core importing internal/importbootstrap.
package pytypes

// importState returns the store's ImportState, creating one when a store was
// built without NewModuleStore.
func (store *ModuleStore) importState() *ImportState {
	if store.Import == nil {
		store.Import = NewImportState()
	}
	return store.Import
}

// LazyImportsMode returns the current lazy import mode ("normal" or "all").
func (store *ModuleStore) LazyImportsMode() string {
	mode := store.importState().LazyMode
	if mode == "" {
		return "normal"
	}
	return mode
}

// SetLazyImportsMode sets the lazy import mode. It accepts only "normal" and
// "all", raising CPython 3.15's ValueError text for anything else. The sys
// module function performs the separate TypeError check for a non-string
// argument before calling this.
func (store *ModuleStore) SetLazyImportsMode(mode string) error {
	switch mode {
	case "normal", "all":
		store.importState().LazyMode = mode
		return nil
	default:
		return ExceptionNewf(ValueError, "mode must be 'normal' or 'all'")
	}
}

// LazyImportsFilter returns the installed lazy imports filter callback, or
// None when no filter is set.
func (store *ModuleStore) LazyImportsFilter() Object {
	filter := store.importState().LazyFilter
	if filter == nil {
		return None
	}
	return filter
}

// SetLazyImportsFilter installs filter, or clears it when filter is None.
// A non-None filter must be callable; otherwise it raises CPython 3.15's
// ValueError text.
func (store *ModuleStore) SetLazyImportsFilter(filter Object) error {
	state := store.importState()
	if isNoneObject(filter) {
		state.LazyFilter = nil
		return nil
	}
	if _, ok := filter.(I__call__); !ok {
		return ExceptionNewf(ValueError, "filter provided but is not callable")
	}
	state.LazyFilter = filter
	return nil
}

// LazyModules returns the per-context sys.lazy_modules set.
func (store *ModuleStore) LazyModules() *Set {
	state := store.importState()
	if state.LazyModules == nil {
		state.LazyModules = NewSet()
	}
	return state.LazyModules
}

// IsLazyModule reports whether name is registered in sys.lazy_modules.
func (store *ModuleStore) IsLazyModule(name string) bool {
	state := store.importState()
	if state.LazyModules == nil {
		return false
	}
	return state.LazyModules.Contains(String(name))
}
