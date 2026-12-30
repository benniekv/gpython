// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Per-context lazy import state helpers: sys.lazy_modules bookkeeping,
// pending submodule registration and _set_lazy_attributes.
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/python"
)

// importStateOf returns store's ImportState, creating one when the store was
// built without python.NewModuleStore.
func importStateOf(store *python.ModuleStore) *python.ImportState {
	if store.Import == nil {
		store.Import = python.NewImportState()
	}
	return store.Import
}

// discardLazyModule removes name from sys.lazy_modules.
func discardLazyModule(store *python.ModuleStore, name string) {
	state := importStateOf(store)
	if state.LazyModules == nil {
		return
	}
	state.LazyModules.Discard(python.String(name))
}

// lazyModuleLoaded reports whether name is already in sys.modules as a fully
// initialized module, which is lazy_modules_add's condition for skipping the
// registration.
func lazyModuleLoaded(store *python.ModuleStore, name string) bool {
	obj, ok := store.LookupSysModule(name)
	if !ok || isNoneObject(obj) {
		return false
	}
	m, ok := obj.(*python.Module)
	if !ok {
		return false
	}
	specObj, ok := m.Globals.Get("__spec__")
	if !ok || isNoneObject(specObj) {
		return true
	}
	if spec, ok := specObj.(*ModuleSpec); ok {
		return !spec.Initializing
	}
	return true
}

// lazyModulesAdd adds name to sys.lazy_modules unless it is already fully
// imported, matching CPython 3.15's lazy_modules_add.
func lazyModulesAdd(store *python.ModuleStore, name string) {
	if lazyModuleLoaded(store, name) {
		return
	}
	store.LazyModules().Add(python.String(name))
}

// registerLazyOnParent records the parent/child pending relationship for a
// lazy import name. source is the root proxy for a plain import, or nil for a
// from-import alias (CPython's Py_None source). The loop walks every dotted
// prefix from the last dot outward, recording the immediate child component.
func registerLazyOnParent(store *python.ModuleStore, name string, source python.Object) {
	state := importStateOf(store)
	if state.LazyPending == nil {
		state.LazyPending = make(map[string]map[string]python.Object)
	}
	end := len(name)
	for {
		dot := strings.LastIndexByte(name[:end], '.')
		if dot < 0 {
			return
		}
		parent := name[:dot]
		child := name[dot+1 : end]
		sub := state.LazyPending[parent]
		if sub == nil {
			sub = make(map[string]python.Object)
			state.LazyPending[parent] = sub
		}
		if source != nil {
			sub[child] = source
		} else if _, exists := sub[child]; !exists {
			sub[child] = nil
		}
		end = dot
	}
}

// registerFromLazyOnParent is CPython's register_from_lazy_on_parent: it
// registers a from-import name "absName.from" in sys.lazy_modules and its
// parent pending map, unless the already imported module has the attribute in
// its dictionary.
func registerFromLazyOnParent(store *python.ModuleStore, existing *python.Module, absName, from string) {
	if existing != nil {
		if _, ok := existing.Globals.Get(from); ok {
			return
		}
	}
	fromname := absName + "." + from
	lazyModulesAdd(store, fromname)
	registerLazyOnParent(store, fromname, nil)
}

// registerLazyOnParentForNewProxy registers the root proxy's pending
// submodule declarations and its own sys.lazy_modules entry.
func registerLazyProxy(store *python.ModuleStore, lz *LazyImport) {
	lazyModulesAdd(store, lz.AbsName)
	if len(lz.Fromlist) > 0 {
		var existing *python.Module
		if obj, ok := store.LookupSysModule(lz.AbsName); ok {
			existing, _ = obj.(*python.Module)
		}
		for _, item := range lz.Fromlist {
			attr, ok := item.(python.String)
			if !ok {
				continue
			}
			registerFromLazyOnParent(store, existing, lz.AbsName, string(attr))
		}
		return
	}
	registerLazyOnParent(store, lz.AbsName, lz)
}

// tryLoadLazySubmodule implements CPython's _PyImport_TryLoadLazySubmodule
// for a module attribute lookup. It returns the loaded child and handled true
// when a pending declaration was resolved and bound into module.Globals. A
// missing child found through a python.None source stays pending and returns
// handled false so the module falls through to __getattr__/python.AttributeError; a
// missing child declared from a root proxy propagates the import error, as
// CPython does.
func tryLoadLazySubmodule(store *python.ModuleStore, ctx python.Context, m *python.Module, attr string) (python.Object, bool, error) {
	state := importStateOf(store)
	modName, ok := moduleNameOf(m)
	if !ok {
		return nil, false, nil
	}
	sub, ok := state.LazyPending[modName]
	if !ok {
		return nil, false, nil
	}
	source, pending := sub[attr]
	if !pending {
		return nil, false, nil
	}
	if ctx == nil {
		ctx = m.Context
	}
	if ctx == nil {
		return nil, false, nil
	}
	fullName := modName + "." + attr
	opts := optionsForGlobals(m.Globals)
	var mod *python.Module
	var err error
	if source != nil {
		mod, err = findAndLoad(ctx, fullName, opts)
	} else {
		mod, err = findAndLoadLazySubmodule(ctx, fullName, opts)
	}
	if err != nil {
		return nil, true, err
	}
	if mod == nil {
		// Keep a missing declaration pending: a finder may provide it later.
		return nil, false, nil
	}
	if moduleIsInitializing(mod) {
		// Match CPython: accept a partial module in an import cycle only
		// through the root proxy path; otherwise keep the pending entry.
		return nil, false, nil
	}
	m.Globals.Set(attr, mod)
	delete(sub, attr)
	if len(sub) == 0 {
		delete(state.LazyPending, modName)
	}
	discardLazyModule(store, fullName)
	return mod, true, nil
}

// clearLazySubmodule is CPython's _PyImport_ClearLazySubmodule with bind
// false: remove a completed parent/child pending declaration unless the child
// module is still initializing.
func clearLazySubmodule(store *python.ModuleStore, name string) {
	state := importStateOf(store)
	if len(state.LazyPending) == 0 {
		return
	}
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return
	}
	parent := name[:dot]
	child := name[dot+1:]
	sub, ok := state.LazyPending[parent]
	if !ok {
		return
	}
	if _, ok := sub[child]; !ok {
		return
	}
	if obj, ok := store.LookupSysModule(name); ok {
		if m, ok := obj.(*python.Module); ok && moduleIsInitializing(m) {
			return
		}
	}
	delete(sub, child)
	if len(sub) == 0 {
		delete(state.LazyPending, parent)
	}
}

// SetLazyAttributes is the Go equivalent of CPython 3.15's
// _imp._set_lazy_attributes(module, name), called at the end of the import
// pipeline's load. It discards name from sys.lazy_modules and clears the
// pending lazy submodule entry for a completed load.
//
// Deviation from CPython 3.15: gpython has no _imp module, so the Go import
// pipeline calls this directly. The module argument is kept for signature
// parity with _imp._set_lazy_attributes; CPython's implementation also only
// uses the name.
func SetLazyAttributes(ctx python.Context, module python.Object, name string) error {
	// CPython's _imp._set_lazy_attributes implementation ignores the module
	// object beyond signature checking; gpython has no Python-visible _imp to
	// validate it, so module is intentionally unused after this note.
	_ = module
	if ctx == nil {
		return nil
	}
	store := ctx.Store()
	if store == nil {
		return nil
	}
	discardLazyModule(store, name)
	clearLazySubmodule(store, name)
	return nil
}
