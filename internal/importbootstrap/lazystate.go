// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Per-context lazy import state helpers: sys.lazy_modules bookkeeping,
// pending submodule registration and _set_lazy_attributes.
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// importStateOf returns store's ImportState, creating one when the store was
// built without pytypes.NewModuleStore.
func importStateOf(store *pytypes.ModuleStore) *pytypes.ImportState {
	if store.Import == nil {
		store.Import = pytypes.NewImportState()
	}
	return store.Import
}

// discardLazyModule removes name from sys.lazy_modules.
func discardLazyModule(store *pytypes.ModuleStore, name string) {
	state := importStateOf(store)
	if state.LazyModules == nil {
		return
	}
	state.LazyModules.Discard(pytypes.String(name))
}

// lazyModuleLoaded reports whether name is already in sys.modules as a fully
// initialized module, which is lazy_modules_add's condition for skipping the
// registration.
func lazyModuleLoaded(store *pytypes.ModuleStore, name string) bool {
	obj, ok := store.LookupSysModule(name)
	if !ok || isNoneObject(obj) {
		return false
	}
	m, ok := obj.(*pytypes.Module)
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
func lazyModulesAdd(store *pytypes.ModuleStore, name string) {
	if lazyModuleLoaded(store, name) {
		return
	}
	store.LazyModules().Add(pytypes.String(name))
}

// registerLazyOnParent records the parent/child pending relationship for a
// lazy import name. source is the root proxy for a plain import, or nil for a
// from-import alias (CPython's Py_None source). The loop walks every dotted
// prefix from the last dot outward, recording the immediate child component.
func registerLazyOnParent(store *pytypes.ModuleStore, name string, source pytypes.Object) {
	state := importStateOf(store)
	if state.LazyPending == nil {
		state.LazyPending = make(map[string]map[string]pytypes.Object)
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
			sub = make(map[string]pytypes.Object)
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
func registerFromLazyOnParent(store *pytypes.ModuleStore, existing *pytypes.Module, absName, from string) {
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
func registerLazyProxy(store *pytypes.ModuleStore, lz *LazyImport) {
	lazyModulesAdd(store, lz.AbsName)
	if len(lz.Fromlist) > 0 {
		var existing *pytypes.Module
		if obj, ok := store.LookupSysModule(lz.AbsName); ok {
			existing, _ = obj.(*pytypes.Module)
		}
		for _, item := range lz.Fromlist {
			attr, ok := item.(pytypes.String)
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
// missing child found through a pytypes.None source stays pending and returns
// handled false so the module falls through to __getattr__/pytypes.AttributeError; a
// missing child declared from a root proxy propagates the import error, as
// CPython does.
func tryLoadLazySubmodule(store *pytypes.ModuleStore, ctx pytypes.Context, m *pytypes.Module, attr string) (pytypes.Object, bool, error) {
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
	var mod *pytypes.Module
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
func clearLazySubmodule(store *pytypes.ModuleStore, name string) {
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
		if m, ok := obj.(*pytypes.Module); ok && moduleIsInitializing(m) {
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
func SetLazyAttributes(ctx pytypes.Context, module pytypes.Object, name string) error {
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
