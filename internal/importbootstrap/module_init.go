// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module creation from a spec: the import pipeline half of CPython 3.15's
// module_from_spec and _init_module_attrs in Lib/importlib/_bootstrap.py.
package importbootstrap

import (
	"path/filepath"

	"github.com/go-python/gpython/internal/pytypes"
)

// newModuleSpecForImpl builds the ModuleSpec for a module implementation.
//
// The kind is decided in the order CPython's import system discovers it:
// a name in the frozen module table is frozen (origin "frozen",
// FrozenImporter); a ModuleImpl with a FileDesc is a file module (origin the
// path, SourceFileLoader) and is a package when its file is __init__.py;
// anything else is a builtin (origin "built-in", BuiltinImporter).
//
// The attribute values these branches produce were measured against
// python3.15 (3.15.3) for the phase 10 exit probe:
//
//   - builtin sys: __name__ 'sys', __package__ ”, loader type "type"
//     (BuiltinImporter class, repr <class '_frozen_importlib.BuiltinImporter'>),
//     __spec__ type ModuleSpec, spec.origin 'built-in', spec.parent ”,
//     spec.has_location False, spec.cached/loader_state/submodule_search_locations
//     None, no __file__/__path__/__cached__, __doc__ str (CPython's sys has no
//     __builtins__; the spec table makes gpython set it, see initModuleAttrs).
//   - file modx from a temp dir: loader type "SourceFileLoader", spec.origin
//     the absolute modx.py path, __package__ ”, spec.parent ”,
//     spec.has_location True, __file__ the path, no __path__/__cached__,
//     __doc__ None when the file has no docstring.
//   - frozen module: CPython 3.15's own importlib is NOT frozen (it is a
//     source package with SourceFileLoader, an absolute __init__.py origin,
//     has_location True and __file__ set), so the phase 10 probe cannot match
//     CPython's importlib on loader/origin/__file__. CPython's real frozen
//     modules (importlib._bootstrap, zipimport, __phello__) report origin
//     'frozen', loader type "type" (FrozenImporter class),
//     has_location False, spec.parent ” for a non-package and the package
//     name for a package, and CPython still sets __file__ from the frozen
//     code's filename. The frozen 3.4 importlib blob registered through
//     pytypes.RegisterFrozenModule had __name__/__package__/spec.parent
//     'importlib', origin 'frozen', loader type "type", __path__ [] (IsPackage),
//     no __file__ (the spec table's fileattr rule) and no __cached__. Since
//     phase 16 the shipped importlib is the 3.15 source package registered with
//     pytypes.RegisterSourceModule, so it follows the file-module branch with a
//     virtual __file__; the frozen branch remains for other frozen modules.
func newModuleSpecForImpl(name string, impl *pytypes.ModuleImpl) *ModuleSpec {
	if entry, ok := pytypes.LookupFrozenModule(name); ok {
		isPackage := pytypes.Object(pytypes.None)
		if entry.IsPackage {
			isPackage = pytypes.True
		}
		spec := NewModuleSpec(name, FrozenImporter, pytypes.String("frozen"), nil, isPackage)
		if entry.IsPackage {
			spec.SubmoduleSearchLocations = pytypes.NewList()
		}
		return spec
	}
	if impl.Info.FileDesc != "" {
		return newSourceSpecForPath(name, impl.Info.FileDesc)
	}
	return NewModuleSpec(name, BuiltinImporter, pytypes.String("built-in"), nil, nil)
}

// newSourceSpecForPath builds a source-file ModuleSpec for name at path.
//
// A file whose base name is __init__.py is a package: its
// submodule_search_locations is the containing directory. SetFileattr is
// true, so __file__ is set from origin, matching CPython's SourceFileLoader.
func newSourceSpecForPath(name, path string) *ModuleSpec {
	isPackage := filepath.Base(path) == "__init__.py"
	isPackageObj := pytypes.Object(pytypes.None)
	if isPackage {
		isPackageObj = pytypes.True
	}
	spec := NewModuleSpec(name,
		NewSourceFileLoader(name, path),
		pytypes.String(path), nil, isPackageObj)
	if isPackage {
		spec.SubmoduleSearchLocations = pytypes.NewListFromStrings([]string{
			filepath.Dir(path),
		})
	}
	spec.SetFileattr = true
	return spec
}

// moduleAttrIsNone reports whether the module's attribute name is absent or
// None, which is the "if None" condition of _init_module_attrs.
func moduleAttrIsNone(m *pytypes.Module, name string) bool {
	v, ok := m.Globals.Get(name)
	return !ok || isNoneObject(v)
}

// initModuleAttrs implements CPython's _init_module_attrs(spec, module,
// override=False) from Lib/importlib/_bootstrap.py, in the attribute order
// and with the conditions of the spec's table
// (specs/01-module-system/02-module-object-model.md):
//
//	__name__      always
//	__loader__    always
//	__package__   when currently None (or override)
//	__spec__      always
//	__path__      when submodule_search_locations is not None
//	__file__      when _set_fileattr and origin is not None
//	__cached__    when _set_fileattr and cached is not None
//	__builtins__  when currently None (or override)
//	__doc__       when currently None (or override), from loader.get_doc(spec)
//
// The builtins module itself never receives __builtins__: it is where the
// builtins dict comes from and CPython 3.15 does not set it on builtins
// either. builtins may be nil when a module is created outside a context.
//
// __name__ and __loader__ are overwritten unconditionally here per the spec
// table; CPython 3.15's Python _init_module_attrs only writes them when they
// are None or override is true, but module_from_spec always calls it on a
// fresh module whose attributes are None, so the observable result for a new
// module is the same.
//
// Other recorded deviations from CPython 3.15's shipped _init_module_attrs:
//   - CPython's function does not set __builtins__ or __doc__ at all: the
//     module's executing code stores __builtins__ and the docstring (which is
//     why CPython's sys and builtins have no __builtins__). This follows the
//     spec table, so a builtin module created here has __builtins__ and a
//     bound-doc builtin has __doc__ from its loader before any code runs.
//   - CPython's _init_module_attrs does not set __cached__; it also only
//     sets __file__ when the attribute is currently None. The spec table's
//     _set_fileattr + origin and _set_fileattr + cached conditions are used
//     here, and cached stays None until phase 13/51 computes _get_cached.
//   - CPython sets __file__ on a frozen module from the frozen code's
//     filename even though the spec has has_location False; the spec table
//     leaves it absent here.
func initModuleAttrs(spec *ModuleSpec, m *pytypes.Module, builtins *pytypes.Module, override bool) error {
	// __name__ is always set.
	m.Globals.Set("__name__", pytypes.String(spec.Name))
	// __loader__ is always set.
	m.Globals.Set("__loader__", nonNilOrNone(spec.Loader))
	// __package__ is only set when the module does not have one yet.
	if override || moduleAttrIsNone(m, "__package__") {
		m.Globals.Set("__package__", pytypes.String(spec.Parent()))
	}
	// __spec__ is always set.
	m.Globals.Set("__spec__", spec)
	// __path__ exists only for packages.
	if !isNoneObject(spec.SubmoduleSearchLocations) {
		m.Globals.Set("__path__", spec.SubmoduleSearchLocations)
	}
	// __file__ needs both a location sensitive spec and an origin.
	if spec.SetFileattr && !isNoneObject(spec.Origin) {
		m.Globals.Set("__file__", spec.Origin)
	}
	// __cached__ needs both a location sensitive spec and a cached path.
	if spec.SetFileattr && !isNoneObject(spec.Cached) {
		m.Globals.Set("__cached__", spec.Cached)
	}
	// __builtins__ is set when the module has none yet.
	if (override || moduleAttrIsNone(m, "__builtins__")) &&
		builtins != nil && builtins != m {
		m.Globals.Set("__builtins__", builtins.Globals)
	}
	// __doc__ is filled from the loader's GetDoc when it is still None.
	if override || moduleAttrIsNone(m, "__doc__") {
		doc, err := loaderGetDoc(nonNilOrNone(spec.Loader), spec)
		if err != nil {
			return err
		}
		m.Globals.Set("__doc__", nonNilOrNone(doc))
	}
	return nil
}

// NewModule adds a new Module instance to store.
//
// It builds the ModuleSpec for impl and delegates to NewModuleWithSpec, so
// the module has __spec__, __loader__, __name__ and __package__, a package
// has __path__, and a source file module has __file__. Each given Method
// prototype is copied into a live Method bound to the new Module. Each
// context gets its own Module, its own Globals and its own ModuleSpec.
//
// A module created as __main__ from a script or the REPL has __spec__ None
// and __package__ None, as CPython 3.15's script __main__ does (measured:
// __loader__ SourceFileLoader, __file__ the script path, __spec__ None,
// __package__ None). Deviation from CPython 3.15: CPython's `python -m`
// gives __main__ a real spec and __package__, but gpython has no -m mode, so
// every __main__ created here is the script/REPL form.
func NewModule(store *pytypes.ModuleStore, ctx pytypes.Context, impl *pytypes.ModuleImpl) (*pytypes.Module, error) {
	name := impl.Info.Name
	if name == "" {
		name = pytypes.MainModuleName
	}
	spec := newModuleSpecForImpl(name, impl)
	return NewModuleWithSpec(store, ctx, impl, spec)
}

// NewModuleWithSpec creates and registers a Module from impl using spec.
//
// It follows module_from_spec followed by sys.modules insertion: the
// attributes are initialised first, then the module is placed in both the
// store's map and the Python-visible sys.modules. The import pipeline sets
// spec.Initializing before calling so _initializing is True before the
// module becomes visible in sys.modules, as the spec requires. When the
// module is sys, initSysImportState installs its default meta_path,
// path_hooks and path_importer_cache.
func NewModuleWithSpec(store *pytypes.ModuleStore, ctx pytypes.Context, impl *pytypes.ModuleImpl, spec *ModuleSpec) (*pytypes.Module, error) {
	name := spec.Name
	m := pytypes.NewBareModule(ctx, impl)
	// Make a note of some modules before initialising the attributes so
	// the builtins module is known when its own __builtins__ is considered.
	switch name {
	case "builtins":
		store.Builtins = m
	case "importlib":
		store.Importlib = m
	}
	// A builtin module's docstring belongs to its ModuleImpl (CPython's
	// PyModuleDef.m_doc). loaderGetDoc finds it through the registry; an
	// unregistered ModuleImpl (a test or harness module created directly)
	// has no registry entry, so seed __doc__ from the impl in that case.
	if spec.Loader == BuiltinImporter && impl.Info.Doc != "" && pytypes.GetModuleImpl(name) != impl {
		m.Globals.Set("__doc__", pytypes.String(impl.Info.Doc))
	}
	if err := initModuleAttrs(spec, m, store.Builtins, false); err != nil {
		return nil, err
	}
	// CPython's script __main__ has no spec and no package.
	if name == pytypes.MainModuleName {
		m.Globals.Set("__spec__", pytypes.None)
		m.Globals.Set("__package__", pytypes.None)
	}
	// sys.modules is a live dict shared with every sys module instance.
	if name == "sys" {
		m.Globals.Set("modules", store.SysModules())
		// sys.lazy_modules is the per-interpreter set of deferred module
		// names, created with the sys module in CPython's _PySys_Create.
		m.Globals.Set("lazy_modules", store.LazyModules())
		// Install the default import attributes (meta_path, path_hooks and
		// path_importer_cache) as the sys module is created, the way
		// CPython's _bootstrap._install() does at startup.
		if err := initSysImportState(ctx, m); err != nil {
			return nil, err
		}
	}
	store.SetModule(name, m)
	return m, nil
}
