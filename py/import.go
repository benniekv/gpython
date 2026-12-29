// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The import pipeline.
//
// The orchestration follows CPython 3.15's Lib/importlib/_bootstrap.py:
//
//	__import__
//	  -> _gcd_import
//	       -> _sanity_check
//	       -> _resolve_name (level > 0 only)
//	       -> _find_and_load
//	            -> parent import
//	            -> _find_spec (frozen table, builtin inittab, files)
//	            -> _load_unlocked (module_from_spec, sys.modules insert,
//	                               exec, remove on failure, move to end)
//	            -> setattr(parent, child, module)
//	  -> top-level truncation or _handle_fromlist
//
// Recorded deviations from CPython 3.15 (all measured against python3.15
// 3.15.3):
//   - The per-module import locking model (per-module locks, the
//     _resolve_parents ancestor lock order and _DeadlockError tolerance)
//     is not implemented: gpython contexts are single-threaded. A module
//     already in sys.modules is returned even while initializing, which
//     gives circular imports the same visible partially-initialized
//     module. FIXME at findAndLoad when a threading model exists.
//   - The "import" audit event (sys.audit("import", name, None, sys.path,
//     sys.meta_path, sys.path_hooks)) is not emitted because gpython has
//     no sys.audit yet. FIXME at findAndLoad.
//   - A frozen module has no __file__ in gpython (phase 10 recorded this),
//     so the IMPORT_FROM error for a gpython frozen module says
//     "(unknown location)" where CPython 3.15, which sets __file__ on
//     frozen modules, prints the source path.
//   - The TypeError wording for a bad package/name uses the C fast-path
//     texts measured from python3.15 3.15.3 ("package must be a string",
//     "__name__ must be a string") rather than the spec's quoted
//     _sanity_check text ("__package__ not set to a string").
//   - The DeprecationWarning for __package__ != __spec__.parent and the
//     ImportWarning for a __package__ fallback are not emitted: warnings
//     and the warnings module are not implemented in gpython yet.
//   - The ImportWarning for an empty sys.meta_path and the warning for a
//     child attribute that cannot be set on its parent are not emitted.
//   - The standard-library-shadowing variant of the IMPORT_FROM ImportError
//     is not implemented: CPython gates it on sys.stdlib_module_names, which
//     gpython does not define (phase 14 recorded this); the non-stdlib
//     "consider renaming" variant also depends on CPython's
//     _PyModule_IsPossiblyShadowing check and is not implemented. The three
//     ordinary error shapes (unknown location, partially initialized, and
//     fully initialized with an origin) match CPython 3.15 character for
//     character.
//   - fromlist is converted eagerly by BuiltinImport, so a non-iterable
//     fromlist raises TypeError even for a non-package module, where
//     CPython 3.15's C builtin only iterates it for a package. This keeps
//     the existing stdlib/builtin test contract.
//   - _imp._set_lazy_attributes is not exposed because gpython has no _imp
//     module; the loader calls py.SetLazyAttributes directly at the end of
//     findAndLoadUnlocked, which is the same discard-from-sys.lazy_modules
//     and clear-pending-submodule behaviour as CPython 3.15.3.
//   - The PEP 810 lazy runtime (phase 15) implements sys.set_lazy_imports
//     "all" and __lazy_modules__ at module scope and IMPORT_NAME mode 1
//     proxies. CPython 3.15.3 defers `from a import b` through a projection
//     lazy object; gpython resolves the proxy at IMPORT_FROM as the phase 15
//     task specifies, so final results match but intermediate sys.modules and
//     sys.lazy_modules state differs. CPython's "import" declaration-location
//     exception cause and ImportCycleError class are not implemented: a
//     cycle raises ImportError with the cycle message. There is no -X
//     lazy_imports option or PYTHON_LAZY_IMPORTS handling yet.
//   - sys.modules is a StringDict, so its keys are strings only; a
//     non-Module value in a sys.modules entry is refused with TypeError
//     rather than returned as CPython's import machinery would.
//   - For embedded callers gpython keeps the calling module's __file__
//     directory as a fallback search path after the meta path, so py/tests
//     can import libtest without putting its directory on sys.path.
//     CPython searches only sys.path. The script driver puts the script
//     directory in sys.path[0], so command-line parity holds.
//   - importlib.import_module and importlib.invalidate_caches are temporary
//     Go methods on the frozen 3.4 importlib blob; phase 16 replaces them
//     with the 3.15 importlib bootstrap.
//   - The meta path finders, path hooks, FileFinder and .pth processing
//     live in py/finder.go, whose header lists their deviations.
package py

import (
	"path/filepath"
	"strings"
)

// Import imports the named modules into ctx, raising the pipeline's normal
// Python exception on failure.
func Import(ctx Context, names ...string) error {
	for _, name := range names {
		_, err := ImportModuleLevelObject(ctx, name, StringDict{}, StringDict{}, nil, 0)
		if err != nil {
			return err
		}
	}
	return nil
}

// importOptions carries the calling frame's directory for the filesystem
// search. CPython gets this from sys.path[0]; gpython adds the calling
// module's __file__ directory as the compatibility search base.
type importOptions struct {
	curDir string
}

// optionsForGlobals derives the caller directory from globals["__file__"].
// Only a string __file__ is used; anything else is ignored as before.
func optionsForGlobals(globals StringDict) importOptions {
	var opts importOptions
	if fromFile, ok := globals.Get("__file__"); ok {
		if fromFileStr, ok := fromFile.(String); ok {
			opts.curDir = filepath.Dir(string(fromFileStr))
		}
	}
	return opts
}

// ImportModuleLevelObject implements the __import__ builtin and the import
// statement's pipeline.
//
// name is the module name; globals and locals are the calling frame's
// mappings; fromlist is the tuple of names from a `from X import ...`
// statement (nil or empty for a plain import); level is the relative import
// level. locals is ignored, and globals is only consulted when level > 0,
// matching CPython 3.15.
//
// The return value follows CPython's rule: an empty fromlist returns the
// top-level package (the name up to the first dot), and a non-empty
// fromlist returns the named module itself after _handle_fromlist.
func ImportModuleLevelObject(ctx Context, name string, globals, locals StringDict, fromlist Tuple, level int) (Object, error) {
	if level < 0 {
		return nil, ExceptionNewf(ValueError, "level must be >= 0")
	}
	opts := optionsForGlobals(globals)
	var module *Module
	var err error
	if level == 0 {
		// globals is ignored entirely for an absolute import.
		module, err = gcdImport(ctx, name, nil, 0, opts)
	} else {
		package_, calcErr := calcPackage(globals)
		if calcErr != nil {
			return nil, calcErr
		}
		module, err = gcdImport(ctx, name, package_, level, opts)
	}
	if err != nil {
		return nil, err
	}
	if len(fromlist) == 0 {
		if level == 0 {
			// Return up to the first dot in name.
			return gcdImport(ctx, partitionFirst(name), nil, 0, opts)
		}
		if name == "" {
			return module, nil
		}
		// Slice the resolved module's name up to the first dot in name.
		cutOff := len(name) - len(partitionFirst(name))
		modName, _ := moduleNameOf(module)
		end := len(modName) - cutOff
		if end < 0 {
			end = 0
		}
		target := modName[:end]
		if obj, ok := ctx.Store().lookupSysModule(target); ok && !isNoneObject(obj) {
			return obj, nil
		}
		return nil, ExceptionNewf(KeyError, "%s", target)
	}
	hasPath, err := moduleHasPath(module)
	if err != nil {
		return nil, err
	}
	if hasPath {
		return handleFromList(ctx, module, fromlist, false, importOptions{})
	}
	return module, nil
}

// XImportModuleLevelObject is the legacy object-argument entry point.
//
// It converts the Python objects in CPython's __import__ argument order and
// delegates to ImportModuleLevelObject so both paths share one pipeline.
// It is kept for Go callers of the old name.
func XImportModuleLevelObject(ctx Context, nameObj, given_globals, locals, given_fromlist Object, level int) (Object, error) {
	if nameObj == nil {
		return nil, ExceptionNewf(ValueError, "Empty module name")
	}
	nameStr, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "module name must be a string")
	}
	globals := NewStringDict()
	if given_globals != nil && given_globals != None {
		d, ok := given_globals.(StringDict)
		if !ok {
			if level > 0 {
				return nil, ExceptionNewf(TypeError, "globals must be a dict")
			}
		} else {
			globals = d
		}
	}
	fromlist := Tuple{}
	if given_fromlist != nil && given_fromlist != None {
		var err error
		fromlist, err = SequenceTuple(given_fromlist)
		if err != nil {
			return nil, err
		}
	}
	return ImportModuleLevelObject(ctx, string(nameStr), globals, StringDict{}, fromlist, level)
}

// gcdImport is CPython's _gcd_import: sanity check, resolve a relative name,
// then find and load it.
func gcdImport(ctx Context, name string, package_ Object, level int, opts importOptions) (*Module, error) {
	if err := sanityCheck(name, package_, level); err != nil {
		return nil, err
	}
	absName := name
	if level > 0 {
		pkg, _ := package_.(String)
		resolved, err := resolveName(name, string(pkg), level)
		if err != nil {
			return nil, err
		}
		absName = resolved
	}
	return findAndLoad(ctx, absName, opts)
}

// sanityCheck is CPython's _sanity_check, in its order: negative level,
// non-string/empty package for a relative import, empty name at level 0.
func sanityCheck(name string, package_ Object, level int) error {
	if level < 0 {
		return ExceptionNewf(ValueError, "level must be >= 0")
	}
	if level > 0 {
		pkg, ok := package_.(String)
		if !ok {
			return ExceptionNewf(TypeError, "package must be a string")
		}
		if pkg == "" {
			return ExceptionNewf(ImportError, "attempted relative import with no known parent package")
		}
	}
	if name == "" && level == 0 {
		return ExceptionNewf(ValueError, "Empty module name")
	}
	return nil
}

// resolveName is CPython's _resolve_name: walk up level-1 dots from package
// and append name. A level past the top-level package is an ImportError.
func resolveName(name, package_ string, level int) (string, error) {
	parts := strings.Split(package_, ".")
	if len(parts) < level {
		return "", ExceptionNewf(ImportError, "attempted relative import beyond top-level package")
	}
	base := strings.Join(parts[:len(parts)-level+1], ".")
	if name != "" {
		return base + "." + name, nil
	}
	return base, nil
}

// calcPackage is CPython's _calc___package__: globals["__package__"] wins
// when it is not None, else globals["__spec__"].parent, else __name__ with
// the last component removed unless globals has a __path__ key.
func calcPackage(globals StringDict) (Object, error) {
	if package_, ok := globals.Get("__package__"); ok && !isNoneObject(package_) {
		// The __package__ != __spec__.parent DeprecationWarning is not
		// emitted; see the file comment.
		return package_, nil
	}
	if spec, ok := globals.Get("__spec__"); ok && !isNoneObject(spec) {
		return GetAttrString(spec, "parent")
	}
	if nameObj, ok := globals.Get("__name__"); ok {
		name, ok := nameObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "__name__ must be a string")
		}
		s := string(name)
		if _, ok := globals.Get("__path__"); !ok {
			if i := strings.LastIndex(s, "."); i >= 0 {
				s = s[:i]
			} else {
				s = ""
			}
		}
		return String(s), nil
	}
	return nil, ExceptionNewf(KeyError, "%s", "'__name__' not in globals")
}

// findAndLoad is CPython's _find_and_load: the sys.modules cache lookup
// followed by the unlocked find/load path. A None entry in sys.modules is
// the "import halted" error.
//
// Deviation from CPython 3.15: _resolve_parents, the per-module lock and
// the _DeadlockError tolerance are not implemented. gpython contexts are
// single-threaded, so there is no lock ordering to obey and a partially
// initialized module is accepted directly (the circular-import rule).
// FIXME(phase 13): implement the locking model if gpython ever gains a
// threading model; do not invent one before then.
//
// Deviation from CPython 3.15: CPython emits the "import" audit event
// (sys.audit("import", name, None, sys.path, sys.meta_path,
// sys.path_hooks)) for a first-time import. gpython has no sys.audit yet.
// FIXME(phase 13): emit the event here once sys.audit exists.
func findAndLoad(ctx Context, name string, opts importOptions) (*Module, error) {
	return findAndLoadWithLazySubmodule(ctx, name, opts, false)
}

// findAndLoadLazySubmodule is CPython 3.15's _find_and_load with
// lazy_submodule=True: a missing specifier (or a parent that is not a
// package) returns nil with no error instead of raising ModuleNotFoundError.
// It is also the Go entry point behind the frozen bootstrap's
// _find_and_load_lazy_submodule.
func findAndLoadLazySubmodule(ctx Context, name string, opts importOptions) (*Module, error) {
	return findAndLoadWithLazySubmodule(ctx, name, opts, true)
}

// findAndLoadWithLazySubmodule is _find_and_load with the lazy_submodule
// keyword. The sys.modules cache lookup is the same in both modes; only the
// unlocked find/load path treats a missing specifier as nil.
func findAndLoadWithLazySubmodule(ctx Context, name string, opts importOptions, lazySubmodule bool) (*Module, error) {
	if obj, ok := ctx.Store().lookupSysModule(name); ok {
		if isNoneObject(obj) {
			return nil, newImportError(ModuleNotFoundError,
				"import of "+name+" halted; None in sys.modules", name, nil)
		}
		if m, ok := obj.(*Module); ok {
			// A module already present, including one that is still
			// initializing, is returned: this is the circular-import
			// visible partially-initialized module rule.
			return m, nil
		}
		return nil, ExceptionNewf(TypeError,
			"sys.modules[%s] is not a module", reprName(name))
	}
	return findAndLoadUnlocked(ctx, name, opts, lazySubmodule)
}

// findAndLoadUnlocked is CPython's _find_and_load_unlocked. With
// lazySubmodule true it mirrors _find_and_load_unlocked(name, import_,
// lazy_submodule=True): a parent without __path__ or a missing spec returns
// nil with no error instead of raising ModuleNotFoundError.
func findAndLoadUnlocked(ctx Context, name string, opts importOptions, lazySubmodule bool) (*Module, error) {
	store := ctx.Store()
	parent := parentName(name)
	var parentModule *Module
	var parentSpec *ModuleSpec
	var child string
	var pathObj Object

	if parent != "" {
		if _, ok := store.lookupSysModule(parent); !ok {
			if _, err := findAndLoad(ctx, parent, opts); err != nil {
				return nil, err
			}
		}
		// Crazy side-effects: the parent import may have loaded name.
		if obj, ok := store.lookupSysModule(name); ok {
			if isNoneObject(obj) {
				return nil, newImportError(ModuleNotFoundError,
					"import of "+name+" halted; None in sys.modules", name, nil)
			}
			if m, ok := obj.(*Module); ok {
				return m, nil
			}
		}
		pobj, ok := store.lookupSysModule(parent)
		if !ok || isNoneObject(pobj) {
			return nil, newImportError(ModuleNotFoundError,
				"No module named "+reprName(parent), parent, nil)
		}
		parentModule, ok = pobj.(*Module)
		if !ok {
			return nil, newImportError(ModuleNotFoundError,
				"No module named "+reprName(name)+"; "+reprName(parent)+" is not a package",
				name, nil)
		}
		pathAttr, err := GetAttrString(parentModule, "__path__")
		if err != nil {
			if IsException(AttributeError, err) {
				if lazySubmodule {
					return nil, nil
				}
				return nil, newImportError(ModuleNotFoundError,
					"No module named "+reprName(name)+"; "+reprName(parent)+" is not a package",
					name, nil)
			}
			return nil, err
		}
		pathObj = pathAttr
		if specObj, ok := parentModule.Globals.Get("__spec__"); ok {
			if sp, ok := specObj.(*ModuleSpec); ok {
				parentSpec = sp
			}
		}
		if parentSpec != nil && parentSpec.Initializing {
			// CPython calls import_(parent) again here; in one thread that
			// sees the partially initialized parent in sys.modules.
			if _, err := findAndLoad(ctx, parent, opts); err != nil {
				return nil, err
			}
		}
		if obj, ok := store.lookupSysModule(name); ok {
			if m, ok := obj.(*Module); ok {
				return m, nil
			}
			if isNoneObject(obj) {
				return nil, newImportError(ModuleNotFoundError,
					"import of "+name+" halted; None in sys.modules", name, nil)
			}
		}
		child = leafName(name)
	}

	spec, err := findSpec(ctx, name, pathObj, None, opts)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		if lazySubmodule {
			return nil, nil
		}
		return nil, newImportError(ModuleNotFoundError,
			"No module named "+reprName(name), name, nil)
	}
	if parentSpec != nil && child != "" && parentSpec.UninitializedSubmodules != nil {
		parentSpec.UninitializedSubmodules.Items = append(parentSpec.UninitializedSubmodules.Items, String(child))
		defer func() {
			items := parentSpec.UninitializedSubmodules.Items
			if len(items) > 0 {
				parentSpec.UninitializedSubmodules.Items = items[:len(items)-1]
			}
		}()
	}
	module, err := loadUnlocked(ctx, spec)
	if err != nil {
		return nil, err
	}
	if parent != "" {
		if parentModule == nil {
			if pobj, ok := store.lookupSysModule(parent); ok {
				parentModule, _ = pobj.(*Module)
			}
		}
		if parentModule != nil {
			// ImportWarning for an attribute that cannot be set is not
			// emitted; a module's dictionary always accepts it here.
			_, _ = SetAttrString(parentModule, child, module)
		}
	}
	// CPython's _find_and_load_unlocked calls
	// _imp._set_lazy_attributes(module, name) here; gpython calls the Go
	// equivalent directly (no _imp module yet).
	_ = SetLazyAttributes(ctx, module, name)
	return module, nil
}

// FindAndLoadLazySubmodule is the exported Go entry point for CPython 3.15's
// _find_and_load(name, import_, lazy_submodule=True). A missing specifier or
// a non-package parent returns (nil, nil) instead of raising
// ModuleNotFoundError.
func FindAndLoadLazySubmodule(ctx Context, name string) (*Module, error) {
	return findAndLoadLazySubmodule(ctx, name, importOptions{})
}

// findSpec is CPython's _find_spec: it walks sys.meta_path in order and
// uses the first non-None spec a finder returns. When sys.meta_path does
// not exist yet (during the bootstrap import of builtins and sys) it uses
// the default BuiltinImporter, FrozenImporter and PathFinder classes.
//
// The finder is called with find_spec(name, path, target), where path is
// None for a top-level module and the parent package's __path__ object for
// a child, matching CPython 3.15. A finder without a find_spec attribute
// is skipped when the lookup raises AttributeError.
//
// Deviation from CPython 3.15: for embedded callers gpython falls back to
// the calling module's directory (opts.curDir) when no finder finds the
// name, because pytest runs py/tests files without putting that directory
// on sys.path. The script driver sets sys.path[0] so command-line parity
// is preserved.
func findSpec(ctx Context, name string, parentPath, target Object, opts importOptions) (*ModuleSpec, error) {
	finders, err := metaPathFinders(ctx)
	if err != nil {
		return nil, err
	}
	pathArg := nonNilOrNone(parentPath)
	targetArg := nonNilOrNone(target)
	for _, finder := range finders {
		findSpecAttr, err := GetAttrString(finder, "find_spec")
		if err != nil {
			if IsException(AttributeError, err) {
				continue
			}
			return nil, err
		}
		specObj, err := Call(findSpecAttr, Tuple{String(name), pathArg, targetArg}, StringDict{})
		if err != nil {
			return nil, err
		}
		if specObj == nil || isNoneObject(specObj) {
			continue
		}
		spec, ok := specObj.(*ModuleSpec)
		if !ok {
			// CPython accepts any object with the spec attributes; gpython
			// only constructs ModuleSpec in Go until importlib.machinery
			// is available (phase 51).
			return nil, ExceptionNewf(TypeError,
				"finder returned %s, not a ModuleSpec", specObj.Type().Name)
		}
		return spec, nil
	}
	if parentPath == nil && opts.curDir != "" {
		fileFinder := NewFileFinder(opts.curDir)
		spec, err := fileFinder.findSpecFor(name, targetArg)
		if err != nil {
			return nil, err
		}
		if spec != nil {
			return spec, nil
		}
	}
	return nil, nil
}

// pathEntries converts a package __path__ or sys.path object to its string
// entries. Non-string entries are skipped, as CPython's PathFinder does
// for a sys.path entry that is not a str.
func pathEntries(pathObj Object) ([]string, error) {
	var out []string
	switch p := pathObj.(type) {
	case *List:
		for _, item := range p.Items {
			if s, ok := item.(String); ok {
				out = append(out, string(s))
			}
		}
	case Tuple:
		for _, item := range p {
			if s, ok := item.(String); ok {
				out = append(out, string(s))
			}
		}
	default:
		return nil, ExceptionNewf(TypeError,
			"__path__ must be a list of strings, not %s", pathObj.Type().Name)
	}
	return out, nil
}

// moduleImplForSpec builds the ModuleImpl the Go runtime uses to execute
// the module described by spec.
//
// Builtins and frozen modules resolve their registered ModuleImpl, file
// loaders get an implementation carrying the loader's path (the code is
// compiled or unmarshalled during loadUnlocked), and a namespace package
// (loader None with submodule_search_locations) gets a bodyless module.
// Any other loader gets a bodyless implementation and its Python
// exec_module() is called by loadUnlocked.
func moduleImplForSpec(spec *ModuleSpec) (*ModuleImpl, error) {
	switch {
	case spec.Loader == BuiltinImporter:
		if impl := lookupInittabImpl(spec.Name); impl != nil {
			return impl, nil
		}
		if impl := GetModuleImpl(spec.Name); impl != nil {
			return impl, nil
		}
		return nil, ExceptionNewf(ImportError, "No module named %s", reprName(spec.Name))
	case spec.Loader == FrozenImporter:
		if impl := GetModuleImpl(spec.Name); impl != nil {
			return impl, nil
		}
		entry, ok := lookupFrozenModule(spec.Name)
		if !ok {
			return nil, ExceptionNewf(ImportError, "No module named %s", reprName(spec.Name))
		}
		return &ModuleImpl{
			Info:    ModuleInfo{Name: spec.Name},
			CodeBuf: append([]byte(nil), entry.Code...),
		}, nil
	case isSourceLoader(spec.Loader):
		loader := spec.Loader.(*SourceFileLoader)
		return &ModuleImpl{Info: ModuleInfo{Name: spec.Name, FileDesc: loader.Path}}, nil
	case isSourcelessLoader(spec.Loader):
		loader := spec.Loader.(*SourcelessFileLoader)
		return &ModuleImpl{Info: ModuleInfo{Name: spec.Name, FileDesc: loader.Path}}, nil
	case isNoneObject(spec.Loader):
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, ExceptionNewf(ImportError, "%s", "missing loader")
		}
		return &ModuleImpl{Info: ModuleInfo{Name: spec.Name}}, nil
	default:
		return &ModuleImpl{Info: ModuleInfo{Name: spec.Name}}, nil
	}
}

// isSourceLoader reports whether loader is a SourceFileLoader instance.
func isSourceLoader(loader Object) bool {
	_, ok := loader.(*SourceFileLoader)
	return ok
}

// isSourcelessLoader reports whether loader is a SourcelessFileLoader instance.
func isSourcelessLoader(loader Object) bool {
	_, ok := loader.(*SourcelessFileLoader)
	return ok
}

// loadUnlocked is CPython's _load_unlocked: mark the spec initializing,
// create the module, insert it into sys.modules, execute its body, remove it
// on failure, and move it to the end of sys.modules on success.
//
// Source files are compiled and .pyc files unmarshalled through
// Context.ResolveAndCompile; builtin and frozen modules use their
// registered ModuleImpl. For a loader that is not one of gpython's Go
// loaders, exec_module(module) is called after the module enters
// sys.modules. Deviation from CPython 3.15: create_module() is not called
// for such a loader, so a custom module object returned by it is ignored.
func loadUnlocked(ctx Context, spec *ModuleSpec) (*Module, error) {
	store := ctx.Store()
	// _initializing is set before the module enters sys.modules.
	spec.Initializing = true
	impl, err := moduleImplForSpec(spec)
	if err != nil {
		spec.Initializing = false
		return nil, err
	}
	module, err := store.newModuleWithSpec(ctx, impl, spec)
	if err != nil {
		spec.Initializing = false
		return nil, err
	}
	// Any failure after the module enters sys.modules removes it so a later
	// import retries, matching CPython's _load_unlocked.
	fail := func(err error) (*Module, error) {
		spec.Initializing = false
		store.removeModule(spec.Name)
		return nil, err
	}
	switch loader := spec.Loader.(type) {
	case *SourceFileLoader:
		out, compileErr := ctx.ResolveAndCompile(loader.Path, CompileOpts{})
		if compileErr != nil {
			return fail(compileErr)
		}
		impl.Code = out.Code
	case *SourcelessFileLoader:
		out, compileErr := ctx.ResolveAndCompile(loader.Path, CompileOpts{})
		if compileErr != nil {
			return fail(compileErr)
		}
		impl.Code = out.Code
	}
	// Compiling CodeSrc / unmarshalling CodeBuf happens in the context
	// (stdlib owns the parser/marshal packages); gpython's test contexts
	// have no preparer and either have Code ready or no body.
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return fail(err)
		}
	}
	if impl.Code != nil {
		if _, err := ctx.RunCode(impl.Code, module.Globals, module.Globals, nil); err != nil {
			return fail(err)
		}
	}
	if !isNoneObject(spec.Loader) && spec.Loader != BuiltinImporter &&
		spec.Loader != FrozenImporter && !isSourceLoader(spec.Loader) &&
		!isSourcelessLoader(spec.Loader) {
		execModule, err := GetAttrString(spec.Loader, "exec_module")
		if err != nil {
			return fail(err)
		}
		if _, err := Call(execModule, Tuple{module}, StringDict{}); err != nil {
			return fail(err)
		}
	}
	spec.Initializing = false
	// The module body may have replaced sys.modules[name]; take what is
	// there now, then pop and reinsert to move it to the end.
	final := module
	if obj, ok := store.lookupSysModule(spec.Name); ok {
		if m, ok := obj.(*Module); ok {
			final = m
		}
	}
	store.moveSysModuleToEnd(spec.Name)
	store.modules[spec.Name] = final
	return final, nil
}

// handleFromList is CPython's _handle_fromlist: for each name in fromlist,
// reject non-strings, expand '*' through __all__ once, skip a name the
// module already has as an attribute, and otherwise import module.name,
// swallowing the ModuleNotFoundError when it is for that exact submodule.
func handleFromList(ctx Context, module *Module, fromlist Tuple, recursive bool, opts importOptions) (Object, error) {
	modName, _ := moduleNameOf(module)
	for _, item := range fromlist {
		x, ok := item.(String)
		if !ok {
			where := "``from list''"
			if recursive {
				where = modName + ".__all__"
			}
			return nil, ExceptionNewf(TypeError, "Item in %s must be str, not %s",
				where, item.Type().Name)
		}
		name := string(x)
		if name == "*" {
			if !recursive {
				all, err := GetAttrString(module, "__all__")
				if err == nil {
					seq, err := SequenceTuple(all)
					if err != nil {
						return nil, err
					}
					if _, err := handleFromList(ctx, module, seq, true, opts); err != nil {
						return nil, err
					}
				} else if !IsException(AttributeError, err) {
					return nil, err
				}
			}
			continue
		}
		exists, err := moduleHasAttr(module, name)
		if err != nil {
			return nil, err
		}
		if exists {
			// An existing attribute wins: the submodule is not imported.
			continue
		}
		fromName := modName + "." + name
		if _, err := gcdImport(ctx, fromName, nil, 0, opts); err != nil {
			if IsException(ModuleNotFoundError, err) && importErrorName(err) == fromName &&
				sysModulesNotExplicitNone(ctx, fromName) {
				continue
			}
			return nil, err
		}
	}
	return module, nil
}

// sysModulesNotExplicitNone implements the sys.modules.get(from_name,
// _NEEDS_LOADING) is not None test of _handle_fromlist: an absent entry
// returns the non-None sentinel and so lets the error be swallowed, while an
// explicit None entry re-raises it.
func sysModulesNotExplicitNone(ctx Context, name string) bool {
	obj, ok := ctx.Store().lookupSysModule(name)
	if !ok {
		return true
	}
	return !isNoneObject(obj)
}

// ImportFrom implements the IMPORT_FROM opcode's lookup.
//
// It tries getattr(module, name) first, then falls back to
// sys.modules[module.__name__ + "." + name] (the circular relative import
// fix), and finally raises ImportError with CPython 3.15's state-dependent
// message and the .name, .path and .name_from attributes.
//
// The fallback uses the sys.modules entry as it is, including None and
// non-module values, matching CPython 3.15's PyImport_GetModule; a missing
// entry proceeds to the ImportError. A missing or non-string __name__ skips
// the fallback and reports "<unknown module name>". A non-AttributeError
// raised while reading __name__ is propagated.
func ImportFrom(ctx Context, module Object, name string) (Object, error) {
	// The PEP 810 lazy proxy check sits at the top of IMPORT_FROM: resolve
	// the proxy, then perform the ordinary attribute lookup on the module.
	if lz, ok := module.(*LazyImport); ok {
		attr, _, err := LazyImportFrom(ctx, lz, name)
		return attr, err
	}
	value, err := GetAttrString(module, name)
	if err == nil {
		return value, nil
	}
	if !IsException(AttributeError, err) {
		return nil, err
	}
	modName, hasModName, err := objectModuleName(module)
	if err != nil {
		return nil, err
	}
	if hasModName {
		fullName := modName + "." + name
		if obj, ok := ctx.Store().lookupSysModule(fullName); ok {
			return obj, nil
		}
	}
	return nil, importFromError(module, name, modName, hasModName)
}

// importFromError builds CPython 3.15's IMPORT_FROM ImportError for module.
//
// The message follows ceval.c's _PyEval_ImportFrom: an absent __spec__
// gives "(unknown location)" without consulting __file__; a spec with
// has_location true and a string origin supplies the origin; otherwise a
// gpython module's __file__ is the origin when present. An initializing
// module produces the "partially initialized module ... (most likely due
// to a circular import)" text with the origin in parentheses when known.
// The ImportError carries CPython 3.15's .name (the module name, or None
// when unknown), .path (the origin, or None) and .name_from (the attribute
// name).
//
// Deviation from CPython 3.15: the two "consider renaming" shadowing
// variants are not emitted (see the file comment); the standard-library
// variant needs sys.stdlib_module_names, which does not exist in gpython,
// and the non-stdlib variant needs _PyModule_IsPossiblyShadowing, which is
// not implemented.
func importFromError(module Object, attr, modName string, hasModName bool) error {
	origin, hasOrigin, specAbsent, err := importFromErrorOrigin(module)
	if err != nil {
		return err
	}
	initializing := moduleIsInitializing(module)
	quotedAttr := reprName(attr)
	displayName := modName
	if !hasModName {
		displayName = "<unknown module name>"
	}
	quotedMod := reprName(displayName)
	var msg string
	if specAbsent {
		// _PyEval_ImportFrom's spec == NULL path goes straight to the
		// unknown-location message.
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (unknown location)"
	} else if initializing {
		if hasOrigin {
			msg = "cannot import name " + quotedAttr +
				" from partially initialized module " + quotedMod +
				" (most likely due to a circular import) (" + origin + ")"
		} else {
			msg = "cannot import name " + quotedAttr +
				" from partially initialized module " + quotedMod +
				" (most likely due to a circular import)"
		}
	} else if hasOrigin {
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (" + origin + ")"
	} else {
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (unknown location)"
	}
	e := ExceptionNewf(ImportError, "%s", msg)
	if hasModName {
		e.Dict.Set("name", String(modName))
	} else {
		e.Dict.Set("name", None)
	}
	if hasOrigin {
		e.Dict.Set("path", String(origin))
	} else {
		e.Dict.Set("path", None)
	}
	e.Dict.Set("name_from", String(attr))
	return e
}

// importFromErrorOrigin returns the origin text used by the IMPORT_FROM
// error, whether one exists, whether __spec__ was absent, and any error from
// the attribute lookups.
//
// The order follows CPython 3.15's _PyEval_ImportFrom: an absent __spec__
// returns specAbsent with no origin; otherwise _PyModuleSpec_GetFileOrigin
// uses spec.origin only when spec.has_location is true and origin is a
// string; if that yields no origin, a *Module falls back to its __file__
// string (PyModule_Check plus PyModule_GetFilenameObject). A non-module
// object never uses a __file__ fallback, matching CPython.
func importFromErrorOrigin(module Object) (origin string, hasOrigin, specAbsent bool, err error) {
	specObj, err := GetAttrString(module, "__spec__")
	if err != nil {
		if IsException(AttributeError, err) {
			return "", false, true, nil
		}
		return "", false, false, err
	}
	if !isNoneObject(specObj) {
		hasLocation, locErr := GetAttrString(specObj, "has_location")
		if locErr == nil {
			located, truthErr := ObjectIsTrue(hasLocation)
			if truthErr != nil {
				return "", false, false, truthErr
			}
			if located {
				originObj, originErr := GetAttrString(specObj, "origin")
				if originErr == nil {
					if s, ok := originObj.(String); ok {
						return string(s), true, false, nil
					}
				} else if !IsException(AttributeError, originErr) {
					return "", false, false, originErr
				}
			}
		} else if !IsException(AttributeError, locErr) {
			return "", false, false, locErr
		}
	}
	if _, isModule := module.(*Module); isModule {
		if fileObj, fileErr := GetAttrString(module, "__file__"); fileErr == nil {
			if s, ok := fileObj.(String); ok {
				return string(s), true, false, nil
			}
		} else if !IsException(AttributeError, fileErr) {
			return "", false, false, fileErr
		}
	}
	return "", false, false, nil
}

// moduleIsInitializing reports whether module.__spec__._initializing is true.
func moduleIsInitializing(module Object) bool {
	specObj, err := GetAttrString(module, "__spec__")
	if err != nil || isNoneObject(specObj) {
		return false
	}
	if spec, ok := specObj.(*ModuleSpec); ok {
		return spec.Initializing
	}
	initObj, err := GetAttrString(specObj, "_initializing")
	if err != nil {
		return false
	}
	truth, err := ObjectIsTrue(initObj)
	return err == nil && truth
}

// moduleHasPath reports whether module has a __path__ attribute, catching
// only AttributeError.
func moduleHasPath(module *Module) (bool, error) {
	_, err := GetAttrString(module, "__path__")
	if err == nil {
		return true, nil
	}
	if IsException(AttributeError, err) {
		return false, nil
	}
	return false, err
}

// moduleHasAttr reports whether module has attr, catching only AttributeError.
func moduleHasAttr(module Object, attr string) (bool, error) {
	_, err := GetAttrString(module, attr)
	if err == nil {
		return true, nil
	}
	if IsException(AttributeError, err) {
		return false, nil
	}
	return false, err
}

// moduleNameOf returns module's __name__ string when present.
func moduleNameOf(module *Module) (string, bool) {
	if module == nil {
		return "", false
	}
	obj, ok := module.Globals.Get("__name__")
	if !ok {
		return "", false
	}
	s, ok := obj.(String)
	if !ok {
		return "", false
	}
	return string(s), true
}

// objectModuleName reads __name__ from an arbitrary module object.
//
// A missing __name__ or a non-string __name__ returns hasName false; a
// non-AttributeError raised by the lookup is returned so ImportFrom can
// propagate it, matching CPython 3.15's PyObject_GetOptionalAttr call.
func objectModuleName(module Object) (name string, hasName bool, err error) {
	obj, err := GetAttrString(module, "__name__")
	if err != nil {
		if IsException(AttributeError, err) {
			return "", false, nil
		}
		return "", false, err
	}
	s, ok := obj.(String)
	if !ok {
		return "", false, nil
	}
	return string(s), true, nil
}

// importErrorName extracts the .name attribute from an import exception
// (which may be a *Exception or an ExceptionInfo wrapper).
func importErrorName(err error) string {
	e := exceptionObjectOf(err)
	if e == nil {
		return ""
	}
	if v, ok := e.Dict.Get("name"); ok {
		if s, ok := v.(String); ok {
			return string(s)
		}
	}
	return ""
}

// exceptionObjectOf unwraps an error produced by the import pipeline.
func exceptionObjectOf(err error) *Exception {
	switch e := err.(type) {
	case *Exception:
		return e
	case ExceptionInfo:
		if exc, ok := e.Value.(*Exception); ok {
			return exc
		}
	}
	return nil
}

// newImportError builds an ImportError/ModuleNotFoundError with .name and
// .path set. The message is passed as a formatting argument, not the format.
func newImportError(metatype *Type, msg, name string, path Object) *Exception {
	e := ExceptionNewf(metatype, "%s", msg)
	if name != "" {
		e.Dict.Set("name", String(name))
	} else {
		e.Dict.Set("name", None)
	}
	e.Dict.Set("path", nonNilOrNone(path))
	return e
}

// reprName returns the Python repr of a module or attribute name.
func reprName(name string) string {
	if s, err := ReprAsString(String(name)); err == nil {
		return s
	}
	return "'" + strings.ReplaceAll(name, "'", "\\'") + "'"
}

// partitionFirst returns s up to (not including) the first dot.
func partitionFirst(s string) string {
	if i := strings.Index(s, "."); i >= 0 {
		return s[:i]
	}
	return s
}

// parentName returns name's parent package (empty for a top-level name).
func parentName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i]
	}
	return ""
}

// leafName returns the last component of a dotted module name.
func leafName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// The workings of __import__
//
// __import__(name, globals=None, locals=None, fromlist=(), level=0)
//
// This function is invoked by the import statement. The fromlist gives the
// names of objects or submodules that should be imported from the module
// given by name. The locals argument is ignored, and globals is used only to
// determine the package context of a relative import (level > 0).
//
// When name is of the form package.module, the top-level package is returned
// unless a non-empty fromlist is given, in which case the named module is
// returned.
//
// Deviation from CPython 3.15: fromlist is converted eagerly to a tuple, so
// a non-iterable fromlist raises TypeError even when the imported module is
// not a package; see the file comment.
func BuiltinImport(ctx Context, self Object, args Tuple, kwargs StringDict, currentGlobal StringDict) (Object, error) {
	kwlist := []string{"name", "globals", "locals", "fromlist", "level"}
	var name Object
	var globals Object = currentGlobal
	var locals Object = NewStringDict()
	var fromlist Object = Tuple{}
	var level Object = Int(0)

	err := ParseTupleAndKeywords(args, kwargs, "O|OOOi:__import__", kwlist, &name, &globals, &locals, &fromlist, &level)
	if err != nil {
		return nil, err
	}
	nameStr, ok := name.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "module name must be a string")
	}
	levelObj, ok := level.(Int)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__import__() argument 5 must be int, not %s", level.Type().Name)
	}
	levelInt, err := levelObj.GoInt()
	if err != nil {
		return nil, err
	}

	globalsDict := NewStringDict()
	if globals != nil && globals != None {
		if d, ok := globals.(StringDict); ok {
			globalsDict = d
		} else if levelInt > 0 {
			return nil, ExceptionNewf(TypeError, "globals must be a dict")
		}
	}
	// locals is ignored.

	fromlistTuple := Tuple{}
	if fromlist != nil && fromlist != None {
		fromlistTuple, err = SequenceTuple(fromlist)
		if err != nil {
			return nil, err
		}
	}

	return ImportModuleLevelObject(ctx, string(nameStr), globalsDict, NewStringDict(), fromlistTuple, levelInt)
}

const importModuleDoc = `import_module(name, package=None)

Import a module.

The 'package' argument is required when performing a relative import. It
specifies the package to use as the anchor point from which to resolve the
relative import to an absolute import.`

const invalidateCachesDoc = `invalidate_caches()

Invalidate the caches of all finders on sys.meta_path.`

// builtinInvalidateCaches is the Go implementation of
// importlib.invalidate_caches installed on the frozen importlib module.
//
// It calls invalidate_caches() on every finder in sys.meta_path that has
// one, which includes PathFinder.invalidate_caches and therefore the path
// importer cache cleanup, matching CPython 3.15. Deviation from CPython
// 3.15: CPython defines this in importlib/__init__.py; phase 16 replaces
// gpython's frozen 3.4 importlib blob with the 3.15 source package.
func builtinInvalidateCaches(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "invalidate_caches", 0, 0); err != nil {
		return nil, err
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	if err := InvalidateCaches(ctx); err != nil {
		return nil, err
	}
	return None, nil
}

// builtinImportModule is the Go implementation of importlib.import_module
// installed on the frozen importlib module.
//
// It resolves a leading-dot relative name against package and calls the same
// gcdImport pipeline __import__ uses, returning the named module itself.
// Deviation from CPython 3.15: CPython defines this in
// importlib/__init__.py calling _bootstrap._gcd_import; phase 16 replaces
// gpython's frozen 3.4 importlib blob with the 3.15 source package.
func builtinImportModule(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	var packageObj Object = None
	err := ParseTupleAndKeywords(args, kwargs, "U|O:import_module",
		[]string{"name", "package"}, &nameObj, &packageObj)
	if err != nil {
		return nil, err
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	name := string(nameObj.(String))
	level := 0
	if strings.HasPrefix(name, ".") {
		pkg, ok := packageObj.(String)
		if !ok || pkg == "" {
			return nil, ExceptionNewf(TypeError,
				"the 'package' argument is required to perform a relative import for %s",
				reprName(name))
		}
		for level < len(name) && name[level] == '.' {
			level++
		}
		name = name[level:]
	}
	module, err := gcdImport(ctx, name, packageObj, level, importOptions{})
	if err != nil {
		return nil, err
	}
	return module, nil
}

// moduleContextOf returns the py.Context that owns a module object.
func moduleContextOf(self Object) (Context, error) {
	if m, ok := self.(*Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, ExceptionNewf(SystemError, "import machine has no context")
}
