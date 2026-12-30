// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module creation primitives and ModuleStore registry operations.
package pytypes

// NewBareModule creates the bare runtime representation of impl bound to
// ctx: it allocates the Module, copies impl.Globals and binds each of
// impl.Methods to it. It sets no ModuleSpec, runs no attribute
// initialization and registers the module nowhere. internal/importbootstrap
// builds the spec and module attributes around it, and Inittab's Init
// closure uses it as the create-only step matching CPython's
// PyObject *(*)(void) init function.
func NewBareModule(ctx Context, impl *ModuleImpl) *Module {
	m := &Module{
		ModuleImpl: impl,
		Globals:    impl.Globals.Copy(),
		Context:    ctx,
	}
	// Insert the methods into the module dictionary. Copy each method and
	// insert each "live" with a pointer back to the module (which can also
	// lead us to the host Context).
	for _, method := range impl.Methods {
		methodInst := new(Method)
		*methodInst = *method
		methodInst.Module = m
		m.Globals.Set(method.Name, methodInst)
	}
	return m
}

// SetModule records a module in both the Go registry and sys.modules.
func (store *ModuleStore) SetModule(name string, m *Module) {
	store.modules[name] = m
	store.sysModules.Set(name, m)
}

// RemoveModule deletes a module from both the Go registry and sys.modules.
// Used when a module body fails: CPython removes the failed module from
// sys.modules so a later import retries it.
func (store *ModuleStore) RemoveModule(name string) {
	delete(store.modules, name)
	store.sysModules.Delete(name)
}

// MoveSysModuleToEnd pops and reinserts name in sys.modules so the entry
// reflects completion order, as CPython's _load_unlocked does.
func (store *ModuleStore) MoveSysModuleToEnd(name string) {
	value, ok := store.sysModules.Get(name)
	if !ok {
		return
	}
	store.sysModules.Delete(name)
	store.sysModules.Set(name, value)
}

// LookupSysModule reads an entry from the Python-visible sys.modules dict.
// It is the authoritative lookup the import pipeline uses, so assignments
// and deletions Python code makes to sys.modules are seen.
func (store *ModuleStore) LookupSysModule(name string) (Object, bool) {
	return store.sysModules.Get(name)
}

// SysModules returns the Python-visible sys.modules dictionary the store
// keeps in step with its module registry. The import pipeline installs it as
// the sys module's modules global when it creates that module.
func (store *ModuleStore) SysModules() StringDict {
	return store.sysModules
}

// Gets a module
func (store *ModuleStore) GetModule(name string) (*Module, error) {
	m, ok := store.modules[name]
	if !ok {
		return nil, ExceptionNewf(ImportError, "Module '%s' not found", name)
	}
	return m, nil
}

// Gets a module or panics
func (store *ModuleStore) MustGetModule(name string) *Module {
	m, err := store.GetModule(name)
	if err != nil {
		panic(err)
	}
	return m
}

// OnContextClosed signals all module instances that the parent py.Context has closed
func (store *ModuleStore) OnContextClosed() {
	for _, m := range store.modules {
		if m.ModuleImpl.OnContextClosed != nil {
			m.ModuleImpl.OnContextClosed(m)
		}
	}
}
