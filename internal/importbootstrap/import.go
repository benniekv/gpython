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
//   - The "import" audit event (sys.audit("import", name, python.None, sys.path,
//     sys.meta_path, sys.path_hooks)) is not emitted because gpython has
//     no sys.audit yet. FIXME at findAndLoad.
//   - A frozen module has no __file__ in gpython (phase 10 recorded this),
//     so the IMPORT_FROM error for a gpython frozen module says
//     "(unknown location)" where CPython 3.15, which sets __file__ on
//     frozen modules, prints the source path.
//   - The python.TypeError wording for a bad package/name uses the C fast-path
//     texts measured from python3.15 3.15.3 ("package must be a string",
//     "__name__ must be a string") rather than the spec's quoted
//     _sanity_check text ("__package__ not set to a string").
//   - The DeprecationWarning for __package__ != __spec__.parent and the
//     ImportWarning for a __package__ fallback are not emitted: warnings
//     and the warnings module are not implemented in gpython yet.
//   - The ImportWarning for an empty sys.meta_path and the warning for a
//     child attribute that cannot be set on its parent are not emitted.
//   - The standard-library-shadowing variant of the IMPORT_FROM python.ImportError
//     is not implemented: CPython gates it on sys.stdlib_module_names, which
//     gpython does not define (phase 14 recorded this); the non-stdlib
//     "consider renaming" variant also depends on CPython's
//     _PyModule_IsPossiblyShadowing check and is not implemented. The three
//     ordinary error shapes (unknown location, partially initialized, and
//     fully initialized with an origin) match CPython 3.15 character for
//     character.
//   - fromlist is converted eagerly by BuiltinImport, so a non-iterable
//     fromlist raises python.TypeError even for a non-package module, where
//     CPython 3.15's C builtin only iterates it for a package. This keeps
//     the existing internal/stdlib/builtin test contract.
//   - _imp is provided by internal/python/imp.go, including _set_lazy_attributes, but the
//     loader still calls py.SetLazyAttributes directly at the end of
//     findAndLoadUnlocked, which has the same discard-from-sys.lazy_modules
//     and clear-pending-submodule behaviour as CPython 3.15.3.
//   - The PEP 810 lazy runtime (phase 15) implements sys.set_lazy_imports
//     "all" and __lazy_modules__ at module scope and IMPORT_NAME mode 1
//     proxies. CPython 3.15.3 defers `from a import b` through a projection
//     lazy object; gpython resolves the proxy at IMPORT_FROM as the phase 15
//     task specifies, so final results match but intermediate sys.modules and
//     sys.lazy_modules state differs. CPython's "import" declaration-location
//     exception cause and ImportCycleError class are not implemented: a
//     cycle raises python.ImportError with the cycle message. There is no -X
//     lazy_imports option or PYTHON_LAZY_IMPORTS handling yet.
//   - sys.modules is a python.StringDict, so its keys are strings only; a
//     non-python.Module value in a sys.modules entry is refused with python.TypeError
//     rather than returned as CPython's import machinery would.
//   - For embedded callers gpython keeps the calling module's __file__
//     directory as a fallback search path after the meta path, so internal/python/tests
//     can import libtest without putting its directory on sys.path.
//     CPython searches only sys.path. The script driver puts the script
//     directory in sys.path[0], so command-line parity holds.
//   - importlib is carried as CPython 3.15 source (internal/importlib/sources.go) and
//     loaded through an embedded-source python.ModuleImpl whose virtual __file__ is
//     /lib/python3.15/importlib/__init__.py, so its spec has a SourceFileLoader
//     and a real __file__; the shipped package no longer uses the frozen 3.4
//     blob.
//   - The meta path finders, path hooks, FileFinder and .pth processing
//     live in internal/python/finder.go, whose header lists their deviations.
//   - A source module from a filesystem mount registered with
//     RegisterEmbeddedPath reads its source through the FS-backed
//     SourceFileLoader into python.ModuleImpl.CodeSrc and compiles with the virtual
//     path as the code filename; disk-backed modules keep using
//     python.Context.ResolveAndCompile unchanged.
package importbootstrap

import (
	"path/filepath"
	"strings"

	"github.com/go-python/gpython/internal/python"
)

// Import imports the named modules into ctx, raising the pipeline's normal
// Python exception on failure.
func Import(ctx python.Context, names ...string) error {
	for _, name := range names {
		_, err := ImportModuleLevelObject(ctx, name, python.StringDict{}, python.StringDict{}, nil, 0)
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
func optionsForGlobals(globals python.StringDict) importOptions {
	var opts importOptions
	if fromFile, ok := globals.Get("__file__"); ok {
		if fromFileStr, ok := fromFile.(python.String); ok {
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
func ImportModuleLevelObject(ctx python.Context, name string, globals, locals python.StringDict, fromlist python.Tuple, level int) (python.Object, error) {
	if level < 0 {
		return nil, python.ExceptionNewf(python.ValueError, "level must be >= 0")
	}
	opts := optionsForGlobals(globals)
	var module *python.Module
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
		if obj, ok := ctx.Store().LookupSysModule(target); ok && !isNoneObject(obj) {
			return obj, nil
		}
		return nil, python.ExceptionNewf(python.KeyError, "%s", target)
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
func XImportModuleLevelObject(ctx python.Context, nameObj, given_globals, locals, given_fromlist python.Object, level int) (python.Object, error) {
	if nameObj == nil {
		return nil, python.ExceptionNewf(python.ValueError, "Empty module name")
	}
	nameStr, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "module name must be a string")
	}
	globals := python.NewStringDict()
	if given_globals != nil && given_globals != python.None {
		d, ok := given_globals.(python.StringDict)
		if !ok {
			if level > 0 {
				return nil, python.ExceptionNewf(python.TypeError, "globals must be a dict")
			}
		} else {
			globals = d
		}
	}
	fromlist := python.Tuple{}
	if given_fromlist != nil && given_fromlist != python.None {
		var err error
		fromlist, err = python.SequenceTuple(given_fromlist)
		if err != nil {
			return nil, err
		}
	}
	return ImportModuleLevelObject(ctx, string(nameStr), globals, python.StringDict{}, fromlist, level)
}

// gcdImport is CPython's _gcd_import: sanity check, resolve a relative name,
// then find and load it.
func gcdImport(ctx python.Context, name string, package_ python.Object, level int, opts importOptions) (*python.Module, error) {
	if err := sanityCheck(name, package_, level); err != nil {
		return nil, err
	}
	absName := name
	if level > 0 {
		pkg, _ := package_.(python.String)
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
func sanityCheck(name string, package_ python.Object, level int) error {
	if level < 0 {
		return python.ExceptionNewf(python.ValueError, "level must be >= 0")
	}
	if level > 0 {
		pkg, ok := package_.(python.String)
		if !ok {
			return python.ExceptionNewf(python.TypeError, "package must be a string")
		}
		if pkg == "" {
			return python.ExceptionNewf(python.ImportError, "attempted relative import with no known parent package")
		}
	}
	if name == "" && level == 0 {
		return python.ExceptionNewf(python.ValueError, "Empty module name")
	}
	return nil
}

// resolveName is CPython's _resolve_name: walk up level-1 dots from package
// and append name. A level past the top-level package is an python.ImportError.
func resolveName(name, package_ string, level int) (string, error) {
	parts := strings.Split(package_, ".")
	if len(parts) < level {
		return "", python.ExceptionNewf(python.ImportError, "attempted relative import beyond top-level package")
	}
	base := strings.Join(parts[:len(parts)-level+1], ".")
	if name != "" {
		return base + "." + name, nil
	}
	return base, nil
}

// calcPackage is CPython's _calc___package__: globals["__package__"] wins
// when it is not python.None, else globals["__spec__"].parent, else __name__ with
// the last component removed unless globals has a __path__ key.
func calcPackage(globals python.StringDict) (python.Object, error) {
	if package_, ok := globals.Get("__package__"); ok && !isNoneObject(package_) {
		// The __package__ != __spec__.parent DeprecationWarning is not
		// emitted; see the file comment.
		return package_, nil
	}
	if spec, ok := globals.Get("__spec__"); ok && !isNoneObject(spec) {
		return python.GetAttrString(spec, "parent")
	}
	if nameObj, ok := globals.Get("__name__"); ok {
		name, ok := nameObj.(python.String)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "__name__ must be a string")
		}
		s := string(name)
		if _, ok := globals.Get("__path__"); !ok {
			if i := strings.LastIndex(s, "."); i >= 0 {
				s = s[:i]
			} else {
				s = ""
			}
		}
		return python.String(s), nil
	}
	return nil, python.ExceptionNewf(python.KeyError, "%s", "'__name__' not in globals")
}

// findAndLoad is CPython's _find_and_load: the sys.modules cache lookup
// followed by the unlocked find/load path. A python.None entry in sys.modules is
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
// (sys.audit("import", name, python.None, sys.path, sys.meta_path,
// sys.path_hooks)) for a first-time import. gpython has no sys.audit yet.
// FIXME(phase 13): emit the event here once sys.audit exists.
func findAndLoad(ctx python.Context, name string, opts importOptions) (*python.Module, error) {
	return findAndLoadWithLazySubmodule(ctx, name, opts, false)
}

// findAndLoadLazySubmodule is CPython 3.15's _find_and_load with
// lazy_submodule=python.True: a missing specifier (or a parent that is not a
// package) returns nil with no error instead of raising python.ModuleNotFoundError.
// It is also the Go entry point behind the frozen bootstrap's
// _find_and_load_lazy_submodule.
func findAndLoadLazySubmodule(ctx python.Context, name string, opts importOptions) (*python.Module, error) {
	return findAndLoadWithLazySubmodule(ctx, name, opts, true)
}

// findAndLoadWithLazySubmodule is _find_and_load with the lazy_submodule
// keyword. The sys.modules cache lookup is the same in both modes; only the
// unlocked find/load path treats a missing specifier as nil.
func findAndLoadWithLazySubmodule(ctx python.Context, name string, opts importOptions, lazySubmodule bool) (*python.Module, error) {
	if obj, ok := ctx.Store().LookupSysModule(name); ok {
		if isNoneObject(obj) {
			return nil, newImportError(python.ModuleNotFoundError,
				"import of "+name+" halted; None in sys.modules", name, nil)
		}
		if m, ok := obj.(*python.Module); ok {
			// A module already present, including one that is still
			// initializing, is returned: this is the circular-import
			// visible partially-initialized module rule.
			return m, nil
		}
		return nil, python.ExceptionNewf(python.TypeError,
			"sys.modules[%s] is not a module", reprName(name))
	}
	return findAndLoadUnlocked(ctx, name, opts, lazySubmodule)
}

// findAndLoadUnlocked is CPython's _find_and_load_unlocked. With
// lazySubmodule true it mirrors _find_and_load_unlocked(name, import_,
// lazy_submodule=python.True): a parent without __path__ or a missing spec returns
// nil with no error instead of raising python.ModuleNotFoundError.
func findAndLoadUnlocked(ctx python.Context, name string, opts importOptions, lazySubmodule bool) (*python.Module, error) {
	store := ctx.Store()
	parent := parentName(name)
	var parentModule *python.Module
	var parentSpec *ModuleSpec
	var child string
	var pathObj python.Object

	if parent != "" {
		if _, ok := store.LookupSysModule(parent); !ok {
			if _, err := findAndLoad(ctx, parent, opts); err != nil {
				return nil, err
			}
		}
		// Crazy side-effects: the parent import may have loaded name.
		if obj, ok := store.LookupSysModule(name); ok {
			if isNoneObject(obj) {
				return nil, newImportError(python.ModuleNotFoundError,
					"import of "+name+" halted; None in sys.modules", name, nil)
			}
			if m, ok := obj.(*python.Module); ok {
				return m, nil
			}
		}
		pobj, ok := store.LookupSysModule(parent)
		if !ok || isNoneObject(pobj) {
			return nil, newImportError(python.ModuleNotFoundError,
				"No module named "+reprName(parent), parent, nil)
		}
		parentModule, ok = pobj.(*python.Module)
		if !ok {
			return nil, newImportError(python.ModuleNotFoundError,
				"No module named "+reprName(name)+"; "+reprName(parent)+" is not a package",
				name, nil)
		}
		pathAttr, err := python.GetAttrString(parentModule, "__path__")
		if err != nil {
			if python.IsException(python.AttributeError, err) {
				if lazySubmodule {
					return nil, nil
				}
				return nil, newImportError(python.ModuleNotFoundError,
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
		if obj, ok := store.LookupSysModule(name); ok {
			if m, ok := obj.(*python.Module); ok {
				return m, nil
			}
			if isNoneObject(obj) {
				return nil, newImportError(python.ModuleNotFoundError,
					"import of "+name+" halted; None in sys.modules", name, nil)
			}
		}
		child = leafName(name)
	}

	spec, err := findSpec(ctx, name, pathObj, python.None, opts)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		if lazySubmodule {
			return nil, nil
		}
		return nil, newImportError(python.ModuleNotFoundError,
			"No module named "+reprName(name), name, nil)
	}
	if parentSpec != nil && child != "" && parentSpec.UninitializedSubmodules != nil {
		parentSpec.UninitializedSubmodules.Items = append(parentSpec.UninitializedSubmodules.Items, python.String(child))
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
			if pobj, ok := store.LookupSysModule(parent); ok {
				parentModule, _ = pobj.(*python.Module)
			}
		}
		if parentModule != nil {
			// ImportWarning for an attribute that cannot be set is not
			// emitted; a module's dictionary always accepts it here.
			_, _ = python.SetAttrString(parentModule, child, module)
		}
	}
	// CPython's _find_and_load_unlocked calls
	// _imp._set_lazy_attributes(module, name) here; gpython calls the Go
	// equivalent directly (no _imp module yet).
	_ = SetLazyAttributes(ctx, module, name)
	return module, nil
}
