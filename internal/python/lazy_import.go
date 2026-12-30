// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The PEP 810 lazy import runtime (CPython 3.15).
//
// Recorded deviations from CPython 3.15 (measured against the python3.15
// 3.15.3 binary on this host):
//   - gpython has no types module, so LazyImportType is only reachable as the
//     Go identifier py.LazyImportType. CPython exposes it as
//     types.LazyImportType (type.__name__ "lazy_import"); the type is not in
//     builtins on either interpreter.
//   - gpython has no -X lazy_imports option or PYTHON_LAZY_IMPORTS handling,
//     so the mode always starts as "normal". sys.set_lazy_imports("all") and
//     the __lazy_modules__ compatibility check are implemented.
//   - There is no `_imp` module (only the Go import pipeline), so
//     _imp._set_lazy_attributes is implemented as the Go function
//     SetLazyAttributes and called at the end of the load; it discards the
//     name from sys.lazy_modules and clears the pending submodule entry,
//     matching CPython 3.15.3's implementation.
//   - CPython 3.15.3 defers `from a import b` through a second LazyImport
//     "projection" object created by _PyEval_LazyImportFrom; gpython follows
//     the phase 15 task/spec snippet and resolves the proxy at IMPORT_FROM,
//     performs the attribute lookup, and binds the resolved module over any
//     matching globals entry. Final results match; the intermediate
//     sys.modules/lazy_modules state between the from statement and first use
//     of the bound name differs from CPython.
//   - CPython's lazy resolver wraps a resolution failure with an ImportError
//     cause carrying the declaration location and raises ImportCycleError for
//     a cycle. gpython has no ImportCycleError type yet (phase 24/exceptions
//     work) and no exception cause chaining here; a cycle raises ImportError
//     with CPython's cycle message and the original failure propagates as-is.
//   - The per-thread resolving set and per-module lazy locks are not
//     implemented because gpython contexts are single-threaded.
//   - A raw LazyImport proxy attribute access in CPython raises
//     AttributeError ("cannot access attribute ... on unresolved lazy
//     import"); gpython's LazyImport resolves and delegates on first
//     attribute access as the phase 15 task requires. Name loads and module
//     dictionary lookups reify the proxy in its namespace as CPython does.
package python

import "strings"

// LazyImportType is the type of LazyImport proxy objects.
//
// CPython 3.15 names its tp_name "lazy_import" and exposes the type only as
// types.LazyImportType. gpython has no types module yet, so the type is not
// reachable from Python; its Go identifier is LazyImportType. Like CPython's
// type it cannot be instantiated directly, and it has a no-argument resolve()
// method.
var LazyImportType = NewType("lazy_import", "Represents a lazy import that will be resolved on first use.\n\nInstances of this object accessed from the global scope will be\nautomatically imported based upon their name and then replaced with\nthe imported value.")

// init registers the resolve method on LazyImportType.
func init() {
	LazyImportType.Dict.Set("resolve", MustNewMethod("resolve", lazyImportResolve, 0,
		"Resolve the lazy import and return the imported object."))
}

// LazyImport is a Python lazy import proxy (CPython's PyLazyImportObject).
//
// A root proxy is created by IMPORT_NAME in lazy mode and records the module
// name, the relative-import level, the absolute module name computed from the
// importing frame, the fromlist and the declaring frame's namespaces. A
// projection proxy (From non-nil) records a single attribute lookup on a root
// proxy; ImportFromLazy currently resolves root proxies eagerly rather than
// creating projections, but the fields are kept for CPython parity and future
// uses.
type LazyImport struct {
	// Name is the module name as written in the import statement.
	Name string
	// Level is the relative-import level as written.
	Level int
	// AbsName is the absolute module name resolved from Name, Level and
	// Globals when the proxy was created.
	AbsName string
	// Fromlist is the tuple from IMPORT_NAME, or nil when there is none.
	Fromlist Tuple
	// From is the root proxy of a projection, nil for a root proxy.
	From *LazyImport
	// Attr is the attribute name of a projection.
	Attr string
	// Context is the interpreter context that created the proxy.
	Context Context
	// Globals and Locals are the declaring frame's namespaces.
	Globals StringDict
	Locals  StringDict
	// active records that the root has been accessed and a submodule
	// declaration on its parent is still pending.
	active bool
}

// Type returns the LazyImportType of a proxy.
func (lz *LazyImport) Type() *Type {
	return LazyImportType
}

// root returns the root proxy of a projection chain.
func (lz *LazyImport) root() *LazyImport {
	for lz.From != nil {
		lz = lz.From
	}
	return lz
}

// lazyImportPath is CPython's lazy_import_path: the module path used to
// remove an entry from sys.lazy_modules. A projection appends its attribute;
// a root with a non-empty fromlist is the full absolute name; a plain root
// contributes its top-level package.
func lazyImportPath(lz *LazyImport) string {
	if lz.From != nil {
		return lazyImportPath(lz.From) + "." + lz.Attr
	}
	if len(lz.Fromlist) > 0 {
		return lz.AbsName
	}
	return partitionFirst(lz.AbsName)
}

// lazyImportDisplayName is CPython's lazy_import_name used by repr.
func (lz *LazyImport) lazyImportDisplayName() string {
	if lz.From != nil {
		return lazyImportPath(lz)
	}
	if len(lz.Fromlist) > 0 {
		return lz.AbsName + "..."
	}
	return lz.AbsName
}

// M__repr__ matches CPython's lazy_import_repr: <lazy_import 'name'>.
func (lz *LazyImport) M__repr__() (Object, error) {
	nameRepr, err := ReprAsString(String(lz.lazyImportDisplayName()))
	if err != nil {
		return nil, err
	}
	return String("<lazy_import " + nameRepr + ">"), nil
}

// M__getattr__ resolves the proxy on first attribute access and delegates the
// attribute lookup to the imported object.
//
// Deviation from CPython 3.15: a raw proxy attribute access in CPython raises
// AttributeError instead of resolving; see the file comment.
func (lz *LazyImport) M__getattr__(name string) (Object, error) {
	value, err := ResolveLazyImport(lz.Context, lz)
	if err != nil {
		return nil, err
	}
	return GetAttrString(value, name)
}

// lazyImportResolve implements lazy_import.resolve().
func lazyImportResolve(self Object, args Tuple) (Object, error) {
	lz, ok := self.(*LazyImport)
	if !ok {
		return nil, ExceptionNewf(TypeError,
			"descriptor 'resolve' requires a 'lazy_import' object but received a '%s'", self.Type().Name)
	}
	if len(args) != 0 {
		return nil, ExceptionNewf(TypeError, "resolve() takes no arguments (%d given)", len(args))
	}
	return ResolveLazyImport(lz.Context, lz)
}

// LazyImportsMode returns the current lazy import mode ("normal" or "all").
func (store *ModuleStore) LazyImportsMode() string {
	if store.lazyMode == "" {
		return "normal"
	}
	return store.lazyMode
}

// SetLazyImportsMode sets the lazy import mode. It accepts only "normal" and
// "all", raising CPython 3.15's ValueError text for anything else. The sys
// module function performs the separate TypeError check for a non-string
// argument before calling this.
func (store *ModuleStore) SetLazyImportsMode(mode string) error {
	switch mode {
	case "normal", "all":
		store.lazyMode = mode
		return nil
	default:
		return ExceptionNewf(ValueError, "mode must be 'normal' or 'all'")
	}
}

// LazyImportsFilter returns the installed lazy imports filter callback, or
// None when no filter is set.
func (store *ModuleStore) LazyImportsFilter() Object {
	if store.lazyFilter == nil {
		return None
	}
	return store.lazyFilter
}

// SetLazyImportsFilter installs filter, or clears it when filter is None.
// A non-None filter must be callable; otherwise it raises CPython 3.15's
// ValueError text.
func (store *ModuleStore) SetLazyImportsFilter(filter Object) error {
	if isNoneObject(filter) {
		store.lazyFilter = nil
		return nil
	}
	if _, ok := filter.(I__call__); !ok {
		return ExceptionNewf(ValueError, "filter provided but is not callable")
	}
	store.lazyFilter = filter
	return nil
}

// LazyModules returns the per-context sys.lazy_modules set.
func (store *ModuleStore) LazyModules() *Set {
	if store.lazyModules == nil {
		store.lazyModules = NewSet()
	}
	return store.lazyModules
}

// IsLazyModule reports whether name is registered in sys.lazy_modules.
func (store *ModuleStore) IsLazyModule(name string) bool {
	if store.lazyModules == nil {
		return false
	}
	_, ok := store.lazyModules.items[Object(String(name))]
	return ok
}

// discardLazyModule removes name from sys.lazy_modules.
func (store *ModuleStore) discardLazyModule(name string) {
	if store.lazyModules == nil {
		return
	}
	delete(store.lazyModules.items, Object(String(name)))
}

// lazyModuleLoaded reports whether name is already in sys.modules as a fully
// initialized module, which is lazy_modules_add's condition for skipping the
// registration.
func (store *ModuleStore) lazyModuleLoaded(name string) bool {
	obj, ok := store.lookupSysModule(name)
	if !ok || isNoneObject(obj) {
		return false
	}
	m, ok := obj.(*Module)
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
func (store *ModuleStore) lazyModulesAdd(name string) {
	if store.lazyModuleLoaded(name) {
		return
	}
	store.LazyModules().Add(String(name))
}

// registerLazyOnParent records the parent/child pending relationship for a
// lazy import name. source is the root proxy for a plain import, or nil for a
// from-import alias (CPython's Py_None source). The loop walks every dotted
// prefix from the last dot outward, recording the immediate child component.
func (store *ModuleStore) registerLazyOnParent(name string, source Object) {
	if store.lazyPending == nil {
		store.lazyPending = make(map[string]map[string]Object)
	}
	end := len(name)
	for {
		dot := strings.LastIndexByte(name[:end], '.')
		if dot < 0 {
			return
		}
		parent := name[:dot]
		child := name[dot+1 : end]
		sub := store.lazyPending[parent]
		if sub == nil {
			sub = make(map[string]Object)
			store.lazyPending[parent] = sub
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
func (store *ModuleStore) registerFromLazyOnParent(existing *Module, absName, from string) {
	if existing != nil {
		if _, ok := existing.Globals.Get(from); ok {
			return
		}
	}
	fromname := absName + "." + from
	store.lazyModulesAdd(fromname)
	store.registerLazyOnParent(fromname, nil)
}

// registerLazyOnParentForNewProxy registers the root proxy's pending
// submodule declarations and its own sys.lazy_modules entry.
func (store *ModuleStore) registerLazyProxy(lz *LazyImport) {
	store.lazyModulesAdd(lz.AbsName)
	if len(lz.Fromlist) > 0 {
		var existing *Module
		if obj, ok := store.lookupSysModule(lz.AbsName); ok {
			existing, _ = obj.(*Module)
		}
		for _, item := range lz.Fromlist {
			attr, ok := item.(String)
			if !ok {
				continue
			}
			store.registerFromLazyOnParent(existing, lz.AbsName, string(attr))
		}
		return
	}
	store.registerLazyOnParent(lz.AbsName, lz)
}

// tryLoadLazySubmodule implements CPython's _PyImport_TryLoadLazySubmodule
// for a module attribute lookup. It returns the loaded child and handled true
// when a pending declaration was resolved and bound into module.Globals. A
// missing child found through a None source stays pending and returns
// handled false so the module falls through to __getattr__/AttributeError; a
// missing child declared from a root proxy propagates the import error, as
// CPython does.
func (store *ModuleStore) tryLoadLazySubmodule(ctx Context, m *Module, attr string) (Object, bool, error) {
	modName, ok := moduleNameOf(m)
	if !ok {
		return nil, false, nil
	}
	sub, ok := store.lazyPending[modName]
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
	var mod *Module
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
		delete(store.lazyPending, modName)
	}
	store.discardLazyModule(fullName)
	return mod, true, nil
}

// clearLazySubmodule is CPython's _PyImport_ClearLazySubmodule with bind
// false: remove a completed parent/child pending declaration unless the child
// module is still initializing.
func (store *ModuleStore) clearLazySubmodule(name string) {
	if len(store.lazyPending) == 0 {
		return
	}
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return
	}
	parent := name[:dot]
	child := name[dot+1:]
	sub, ok := store.lazyPending[parent]
	if !ok {
		return
	}
	if _, ok := sub[child]; !ok {
		return
	}
	if obj, ok := store.lookupSysModule(name); ok {
		if m, ok := obj.(*Module); ok && moduleIsInitializing(m) {
			return
		}
	}
	delete(sub, child)
	if len(sub) == 0 {
		delete(store.lazyPending, parent)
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
func SetLazyAttributes(ctx Context, module Object, name string) error {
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
	store.discardLazyModule(name)
	store.clearLazySubmodule(name)
	return nil
}

// lazyImportAbsName is CPython's _PyImport_GetAbsName for the lazy path.
func lazyImportAbsName(name string, globals StringDict, level int) (string, error) {
	if level < 0 {
		return "", ExceptionNewf(ValueError, "level must be >= 0")
	}
	if level > 0 {
		package_, err := calcPackage(globals)
		if err != nil {
			return "", err
		}
		pkg, ok := package_.(String)
		if !ok {
			return "", ExceptionNewf(TypeError, "package must be a string")
		}
		return resolveName(name, string(pkg), level)
	}
	if name == "" {
		return "", ExceptionNewf(ValueError, "Empty module name")
	}
	return name, nil
}

// ImportNameLazy implements the decision and creation side of CPython 3.15's
// _PyEval_LazyImportName and _PyImport_LazyImportModuleLevelObject.
//
// It returns (proxy, true, nil) when the import is deferred into a LazyImport
// object, (nil, false, nil) when the caller must run the ordinary eager
// import, or an error from validation or the lazy-imports filter callback.
//
// lazy is true for IMPORT_NAME mode 1 (the `lazy` keyword, phase 32 grammar);
// mode 0 passes lazy=false and the mode policy ("all" at module level) and
// __lazy_modules__ compatibility list can still turn it into a lazy import,
// matching CPython 3.15. moduleLevel must be true when the declaring frame is
// a module frame (f_globals == f_locals); CPython rejects a lazy import
// outside module scope with SyntaxError.
//
// fromlist is the Python object from the bytecode stack: None (or nil) for a
// plain import, or the fromlist tuple for `from a import b`.
func ImportNameLazy(ctx Context, name string, globals, locals StringDict, fromlist Object, level int, lazy bool, moduleLevel bool) (Object, bool, error) {
	if ctx == nil {
		return nil, false, ExceptionNewf(SystemError, "lazy import has no context")
	}
	store := ctx.Store()
	if store == nil {
		return nil, false, ExceptionNewf(SystemError, "lazy import has no module store")
	}
	fromlistTuple, fromlistObj := normalizeLazyFromlist(fromlist)
	absName, err := lazyImportAbsName(name, globals, level)
	if err != nil {
		return nil, false, err
	}
	if !lazy {
		if store.LazyImportsMode() == "all" && moduleLevel {
			lazy = true
		} else if moduleLevel {
			if lazyModulesObj, ok := globals.Get("__lazy_modules__"); ok && !isNoneObject(lazyModulesObj) {
				contains, containsErr := SequenceContains(lazyModulesObj, String(absName))
				if containsErr != nil {
					return nil, false, containsErr
				}
				lazy = contains
			}
		}
	}
	if !lazy {
		return nil, false, nil
	}
	if !moduleLevel {
		return nil, false, ExceptionNewf(SyntaxError, "%s", "'lazy import' is only allowed at module level")
	}
	if store.lazyFilter != nil {
		moduleNameObj := Object(None)
		if modName, ok := globals.Get("__name__"); ok {
			if _, isStr := modName.(String); isStr {
				moduleNameObj = modName
			}
		}
		filterFromlist := fromlistObj
		if filterFromlist == nil {
			filterFromlist = None
		}
		decision, callErr := Call(store.lazyFilter,
			Tuple{moduleNameObj, String(absName), filterFromlist}, StringDict{})
		if callErr != nil {
			return nil, false, callErr
		}
		allow, truthErr := ObjectIsTrue(decision)
		if truthErr != nil {
			return nil, false, truthErr
		}
		if !allow {
			return nil, false, nil
		}
	}
	for _, item := range fromlistTuple {
		if _, ok := item.(String); !ok {
			return nil, false, ExceptionNewf(TypeError,
				"Item in ``from list'' must be str, not %s", item.Type().Name)
		}
	}
	lz := &LazyImport{
		Name:     name,
		Level:    level,
		AbsName:  absName,
		Fromlist: fromlistTuple,
		Context:  ctx,
		Globals:  globals,
		Locals:   locals,
	}
	store.registerLazyProxy(lz)
	return lz, true, nil
}

// normalizeLazyFromlist converts IMPORT_NAME's fromlist object to a Tuple for
// storage and validation plus the original object for the filter callback.
// A string fromlist is packed into a one-tuple, matching CPython's
// _PyImport_LazyImportModuleLevelObject.
func normalizeLazyFromlist(fromlist Object) (Tuple, Object) {
	if fromlist == nil {
		return nil, None
	}
	if isNoneObject(fromlist) {
		return nil, None
	}
	if t, ok := fromlist.(Tuple); ok {
		if len(t) == 0 {
			return nil, fromlist
		}
		return t, fromlist
	}
	if s, ok := fromlist.(String); ok {
		return Tuple{s}, Tuple{s}
	}
	// IMPORT_NAME always pushes None or a tuple; keep an unexpected object as
	// the filter's third argument and treat it as having no fromlist.
	return nil, fromlist
}

// resolveLazyRoot performs the eager import a root proxy stands for.
//
// For a plain dotted import (`import pkg.sub`) with no fromlist, the root
// resolves to the top-level package and leaves the submodule pending on the
// parent, matching CPython 3.15's lazy resolver (pkg loads; pkg.sub loads on
// attribute access). If the top-level name is not a package the full dotted
// import runs so the ordinary "is not a package" error is raised. With a
// non-empty fromlist the full absolute module name is imported.
func resolveLazyRoot(ctx Context, root *LazyImport, override Tuple, hasOverride bool) (Object, error) {
	fromlist := root.Fromlist
	if hasOverride {
		fromlist = override
	}
	name := root.AbsName
	if len(fromlist) == 0 {
		if i := strings.IndexByte(name, '.'); i >= 0 {
			prefix := name[:i]
			modObj, err := ImportModuleLevelObject(ctx, prefix, root.Globals, root.Locals, nil, 0)
			if err != nil {
				return nil, err
			}
			if m, ok := modObj.(*Module); ok {
				if _, pathErr := GetAttrString(m, "__path__"); pathErr != nil {
					if IsException(AttributeError, pathErr) {
						return ImportModuleLevelObject(ctx, name, root.Globals, root.Locals, nil, 0)
					}
					return nil, pathErr
				}
			}
			root.active = true
			return modObj, nil
		}
	}
	obj, err := ImportModuleLevelObject(ctx, name, root.Globals, root.Locals, fromlist, 0)
	if err != nil {
		return nil, err
	}
	root.active = true
	return obj, nil
}

// ResolveLazyImport resolves a lazy import proxy to the imported object.
//
// It is idempotent: resolving an already loaded module goes through the
// ordinary import pipeline and returns the sys.modules entry. A resolution
// cycle raises ImportError with CPython 3.15's ImportCycleError message (the
// exception class is a recorded deviation; see the file comment).
func ResolveLazyImport(ctx Context, lz *LazyImport) (Object, error) {
	return resolveLazyImport(ctx, lz, nil, false)
}

// resolveLazyImport is ResolveLazyImport with an optional fromlist override
// used when IMPORT_FROM resolves only the requested attribute of a fromlist.
func resolveLazyImport(ctx Context, lz *LazyImport, override Tuple, hasOverride bool) (Object, error) {
	if lz == nil {
		return nil, ExceptionNewf(TypeError, "%s", "expected a lazy_import object")
	}
	if ctx == nil {
		ctx = lz.Context
	}
	if ctx == nil {
		return nil, ExceptionNewf(SystemError, "lazy import has no context")
	}
	store := ctx.Store()
	if store == nil {
		return nil, ExceptionNewf(SystemError, "lazy import has no module store")
	}
	if store.lazyResolving == nil {
		store.lazyResolving = make(map[*LazyImport]bool)
	}
	if store.lazyResolving[lz] {
		return nil, newImportError(ImportError,
			"cannot import name "+reprName(lz.lazyImportDisplayName())+
				" (most likely due to a circular import)",
			lz.root().AbsName, nil)
	}
	store.lazyResolving[lz] = true
	defer delete(store.lazyResolving, lz)

	if lz.From != nil {
		root := lz.root()
		// Collect projection attributes from root to leaf.
		var attrs []string
		for cur := lz; cur.From != nil; cur = cur.From {
			attrs = append([]string{cur.Attr}, attrs...)
		}
		firstFromlist := Tuple{String(attrs[0])}
		value, err := resolveLazyRoot(ctx, root, firstFromlist, true)
		if err != nil {
			return nil, err
		}
		for _, attr := range attrs {
			if inner, ok := value.(*LazyImport); ok {
				value, err = ResolveLazyImport(ctx, inner)
				if err != nil {
					return nil, err
				}
			}
			value, err = ImportFrom(ctx, value, attr)
			if err != nil {
				return nil, err
			}
		}
		if inner, ok := value.(*LazyImport); ok {
			value, err = ResolveLazyImport(ctx, inner)
			if err != nil {
				return nil, err
			}
		}
		store.discardLazyModule(lazyImportPath(lz))
		return value, nil
	}

	value, err := resolveLazyRoot(ctx, lz, override, hasOverride)
	if err != nil {
		return nil, err
	}
	if inner, ok := value.(*LazyImport); ok {
		value, err = ResolveLazyImport(ctx, inner)
		if err != nil {
			return nil, err
		}
	}
	store.discardLazyModule(lazyImportPath(lz))
	return value, nil
}

// ReifyLazyImport resolves lz and replaces it in namespace under name when
// namespace still holds that exact proxy, matching CPython's
// _PyLazyImport_Reify. A namespace that holds a different value is left
// untouched.
func ReifyLazyImport(ctx Context, lz *LazyImport, name string, namespace StringDict) (Object, error) {
	value, err := ResolveLazyImport(ctx, lz)
	if err != nil {
		return nil, err
	}
	if !namespace.IsZero() {
		if current, ok := namespace.Get(name); ok && current == Object(lz) {
			namespace.Set(name, value)
		}
	}
	return value, nil
}

// LazyImportFrom implements the lazy branch of IMPORT_FROM.
//
// It resolves the proxy, performs the attribute lookup with ImportFrom's
// normal sys.modules fallback, and returns both the attribute and the
// resolved module so the caller can bind the module over a matching globals
// entry. The fromlist lazy_modules registration for the attribute is
// discarded.
func LazyImportFrom(ctx Context, lz *LazyImport, name string) (Object, Object, error) {
	if lz == nil {
		return nil, nil, ExceptionNewf(TypeError, "%s", "expected a lazy_import object")
	}
	if ctx == nil {
		ctx = lz.Context
	}
	var resolved Object
	var err error
	if lz.From == nil && len(lz.Fromlist) > 0 {
		resolved, err = resolveLazyImport(ctx, lz, Tuple{String(name)}, true)
	} else {
		resolved, err = ResolveLazyImport(ctx, lz)
	}
	if err != nil {
		return nil, nil, err
	}
	if store := ctx.Store(); store != nil {
		store.discardLazyModule(lz.AbsName + "." + name)
	}
	attr, err := ImportFrom(ctx, resolved, name)
	if err != nil {
		return nil, nil, err
	}
	return attr, resolved, nil
}
