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
//   - CPython's lazy resolver wraps a resolution failure with an pytypes.ImportError
//     cause carrying the declaration location and raises ImportCycleError for
//     a cycle. gpython has no ImportCycleError type yet (phase 24/exceptions
//     work) and no exception cause chaining here; a cycle raises pytypes.ImportError
//     with CPython's cycle message and the original failure propagates as-is.
//   - The per-thread resolving set and per-module lazy locks are not
//     implemented because gpython contexts are single-threaded.
//   - A raw LazyImport proxy attribute access in CPython raises
//     pytypes.AttributeError ("cannot access attribute ... on unresolved lazy
//     import"); gpython's LazyImport resolves and delegates on first
//     attribute access as the phase 15 task requires. Name loads and module
//     dictionary lookups reify the proxy in its namespace as CPython does.
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// LazyImportType is the type of LazyImport proxy objects.
//
// CPython 3.15 names its tp_name "lazy_import" and exposes the type only as
// types.LazyImportType. gpython has no types module yet, so the type is not
// reachable from Python; its Go identifier is LazyImportType. Like CPython's
// type it cannot be instantiated directly, and it has a no-argument resolve()
// method.
var LazyImportType = pytypes.NewType("lazy_import", "Represents a lazy import that will be resolved on first use.\n\nInstances of this object accessed from the global scope will be\nautomatically imported based upon their name and then replaced with\nthe imported value.")

// init registers the resolve method on LazyImportType.
func init() {
	LazyImportType.Dict.Set("resolve", pytypes.MustNewMethod("resolve", lazyImportResolve, 0,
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
	Fromlist pytypes.Tuple
	// From is the root proxy of a projection, nil for a root proxy.
	From *LazyImport
	// Attr is the attribute name of a projection.
	Attr string
	// pytypes.Context is the interpreter context that created the proxy.
	Context pytypes.Context
	// Globals and Locals are the declaring frame's namespaces.
	Globals pytypes.StringDict
	Locals  pytypes.StringDict
	// active records that the root has been accessed and a submodule
	// declaration on its parent is still pending.
	active bool
}

// pytypes.Type returns the LazyImportType of a proxy.
func (lz *LazyImport) Type() *pytypes.Type {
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
func (lz *LazyImport) M__repr__() (pytypes.Object, error) {
	nameRepr, err := pytypes.ReprAsString(pytypes.String(lz.lazyImportDisplayName()))
	if err != nil {
		return nil, err
	}
	return pytypes.String("<lazy_import " + nameRepr + ">"), nil
}

// M__call__ resolves the proxy on the first call and forwards the call.
// A lazy from-import projection created by IMPORT_FROM resolves to the
// imported attribute, then calls it.
func (lz *LazyImport) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	value, err := ResolveLazyImport(lz.Context, lz)
	if err != nil {
		return nil, err
	}
	return pytypes.Call(value, args, kwargs)
}

// M__getattr__ resolves the proxy on first attribute access and delegates the
// attribute lookup to the imported object.
//
// Deviation from CPython 3.15: a raw proxy attribute access in CPython raises
// pytypes.AttributeError instead of resolving; see the file comment.
func (lz *LazyImport) M__getattr__(name string) (pytypes.Object, error) {
	value, err := ResolveLazyImport(lz.Context, lz)
	if err != nil {
		return nil, err
	}
	return pytypes.GetAttrString(value, name)
}

// lazyImportResolve implements lazy_import.resolve().
func lazyImportResolve(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	lz, ok := self.(*LazyImport)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'resolve' requires a 'lazy_import' object but received a '%s'", self.Type().Name)
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "resolve() takes no arguments (%d given)", len(args))
	}
	return ResolveLazyImport(lz.Context, lz)
}

// lazyImportAbsName is CPython's _PyImport_GetAbsName for the lazy path.
func lazyImportAbsName(name string, globals pytypes.StringDict, level int) (string, error) {
	if level < 0 {
		return "", pytypes.ExceptionNewf(pytypes.ValueError, "level must be >= 0")
	}
	if level > 0 {
		package_, err := calcPackage(globals)
		if err != nil {
			return "", err
		}
		pkg, ok := package_.(pytypes.String)
		if !ok {
			return "", pytypes.ExceptionNewf(pytypes.TypeError, "package must be a string")
		}
		return resolveName(name, string(pkg), level)
	}
	if name == "" {
		return "", pytypes.ExceptionNewf(pytypes.ValueError, "Empty module name")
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
// outside module scope with pytypes.SyntaxError.
//
// fromlist is the Python object from the bytecode stack: pytypes.None (or nil) for a
// plain import, or the fromlist tuple for `from a import b`.
func ImportNameLazy(ctx pytypes.Context, name string, globals, locals pytypes.StringDict, fromlist pytypes.Object, level int, lazy bool, moduleLevel bool) (pytypes.Object, bool, error) {
	if ctx == nil {
		return nil, false, pytypes.ExceptionNewf(pytypes.SystemError, "lazy import has no context")
	}
	store := ctx.Store()
	if store == nil {
		return nil, false, pytypes.ExceptionNewf(pytypes.SystemError, "lazy import has no module store")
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
				contains, containsErr := pytypes.SequenceContains(lazyModulesObj, pytypes.String(absName))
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
		return nil, false, pytypes.ExceptionNewf(pytypes.SyntaxError, "%s", "'lazy import' is only allowed at module level")
	}
	if importStateOf(store).LazyFilter != nil {
		moduleNameObj := pytypes.Object(pytypes.None)
		if modName, ok := globals.Get("__name__"); ok {
			if _, isStr := modName.(pytypes.String); isStr {
				moduleNameObj = modName
			}
		}
		filterFromlist := fromlistObj
		if filterFromlist == nil {
			filterFromlist = pytypes.None
		}
		decision, callErr := pytypes.Call(importStateOf(store).LazyFilter,
			pytypes.Tuple{moduleNameObj, pytypes.String(absName), filterFromlist}, pytypes.StringDict{})
		if callErr != nil {
			return nil, false, callErr
		}
		allow, truthErr := pytypes.ObjectIsTrue(decision)
		if truthErr != nil {
			return nil, false, truthErr
		}
		if !allow {
			return nil, false, nil
		}
	}
	for _, item := range fromlistTuple {
		if _, ok := item.(pytypes.String); !ok {
			return nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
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
	registerLazyProxy(store, lz)
	return lz, true, nil
}

// normalizeLazyFromlist converts IMPORT_NAME's fromlist object to a pytypes.Tuple for
// storage and validation plus the original object for the filter callback.
// A string fromlist is packed into a one-tuple, matching CPython's
// _PyImport_LazyImportModuleLevelObject.
func normalizeLazyFromlist(fromlist pytypes.Object) (pytypes.Tuple, pytypes.Object) {
	if fromlist == nil {
		return nil, pytypes.None
	}
	if isNoneObject(fromlist) {
		return nil, pytypes.None
	}
	if t, ok := fromlist.(pytypes.Tuple); ok {
		if len(t) == 0 {
			return nil, fromlist
		}
		return t, fromlist
	}
	if s, ok := fromlist.(pytypes.String); ok {
		return pytypes.Tuple{s}, pytypes.Tuple{s}
	}
	// IMPORT_NAME always pushes pytypes.None or a tuple; keep an unexpected object as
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
func resolveLazyRoot(ctx pytypes.Context, root *LazyImport, override pytypes.Tuple, hasOverride bool) (pytypes.Object, error) {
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
			if m, ok := modObj.(*pytypes.Module); ok {
				if _, pathErr := pytypes.GetAttrString(m, "__path__"); pathErr != nil {
					if pytypes.IsException(pytypes.AttributeError, pathErr) {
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
// cycle raises pytypes.ImportError with CPython 3.15's ImportCycleError message (the
// exception class is a recorded deviation; see the file comment).
func ResolveLazyImport(ctx pytypes.Context, lz *LazyImport) (pytypes.Object, error) {
	return resolveLazyImport(ctx, lz, nil, false)
}

// resolveLazyImport is ResolveLazyImport with an optional fromlist override
// used when IMPORT_FROM resolves only the requested attribute of a fromlist.
func resolveLazyImport(ctx pytypes.Context, lz *LazyImport, override pytypes.Tuple, hasOverride bool) (pytypes.Object, error) {
	if lz == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s", "expected a lazy_import object")
	}
	if ctx == nil {
		ctx = lz.Context
	}
	if ctx == nil {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "lazy import has no context")
	}
	store := ctx.Store()
	if store == nil {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "lazy import has no module store")
	}
	state := importStateOf(store)
	if state.LazyResolving == nil {
		state.LazyResolving = make(map[pytypes.Object]bool)
	}
	if state.LazyResolving[pytypes.Object(lz)] {
		return nil, newImportError(pytypes.ImportError,
			"cannot import name "+reprName(lz.lazyImportDisplayName())+
				" (most likely due to a circular import)",
			lz.root().AbsName, nil)
	}
	state.LazyResolving[pytypes.Object(lz)] = true
	defer delete(state.LazyResolving, pytypes.Object(lz))

	if lz.From != nil {
		root := lz.root()
		// Collect projection attributes from root to leaf.
		var attrs []string
		for cur := lz; cur.From != nil; cur = cur.From {
			attrs = append([]string{cur.Attr}, attrs...)
		}
		firstFromlist := pytypes.Tuple{pytypes.String(attrs[0])}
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
		discardLazyModule(store, lazyImportPath(lz))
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
	discardLazyModule(store, lazyImportPath(lz))
	return value, nil
}

// ReifyLazyImport resolves lz and replaces it in namespace under name when
// namespace still holds that exact proxy, matching CPython's
// _PyLazyImport_Reify. A namespace that holds a different value is left
// untouched.
func ReifyLazyImport(ctx pytypes.Context, lz *LazyImport, name string, namespace pytypes.StringDict) (pytypes.Object, error) {
	value, err := ResolveLazyImport(ctx, lz)
	if err != nil {
		return nil, err
	}
	if !namespace.IsZero() {
		if current, ok := namespace.Get(name); ok && current == pytypes.Object(lz) {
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
func LazyImportFrom(ctx pytypes.Context, lz *LazyImport, name string) (pytypes.Object, pytypes.Object, error) {
	if lz == nil {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s", "expected a lazy_import object")
	}
	if ctx == nil {
		ctx = lz.Context
	}
	var resolved pytypes.Object
	var err error
	if lz.From == nil && len(lz.Fromlist) > 0 {
		resolved, err = resolveLazyImport(ctx, lz, pytypes.Tuple{pytypes.String(name)}, true)
	} else {
		resolved, err = ResolveLazyImport(ctx, lz)
	}
	if err != nil {
		return nil, nil, err
	}
	if store := ctx.Store(); store != nil {
		discardLazyModule(store, lz.AbsName+"."+name)
	}
	attr, err := ImportFrom(ctx, resolved, name)
	if err != nil {
		return nil, nil, err
	}
	return attr, resolved, nil
}
