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
//   - The meta path, path finders and loaders are phase 13. findSpec only
//     consults the frozen module table, the builtin inittab, and a
//     filesystem search through Context.ResolveAndCompile. There is no
//     sys.meta_path, no namespace package support and no .pth processing.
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
//   - The stdlib-shadowing variants of the IMPORT_FROM ImportError (which
//     need sys.stdlib_module_names) are not implemented.
//   - fromlist is converted eagerly by BuiltinImport, so a non-iterable
//     fromlist raises TypeError even for a non-package module, where
//     CPython 3.15's C builtin only iterates it for a package. This keeps
//     the existing stdlib/builtin test contract.
//   - Module locking (per-module locks, _resolve_parents ordering and
//     _DeadlockError tolerance) is not implemented; gpython's contexts are
//     single-threaded. A module already in sys.modules is returned even
//     while initializing, which gives circular imports the same visible
//     partially-initialized module.
//   - The audit event and _imp._set_lazy_attributes are not emitted
//     (lazy imports are phase 15, audit is phase 13).
//   - sys.modules is a StringDict, so its keys are strings only; a
//     non-Module value in a sys.modules entry is refused with TypeError
//     rather than returned as CPython's import machinery would.
//   - Namespace packages (directories without __init__.py) are not found;
//     that is the path-finder work of phase 13.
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
func findAndLoad(ctx Context, name string, opts importOptions) (*Module, error) {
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
	return findAndLoadUnlocked(ctx, name, opts)
}

// findAndLoadUnlocked is CPython's _find_and_load_unlocked without lazy
// submodules: import the parent, verify the parent is a package, find the
// spec, load it, and make the child an attribute of its parent.
func findAndLoadUnlocked(ctx Context, name string, opts importOptions) (*Module, error) {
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

	spec, impl, _, fileCode, err := findSpec(ctx, name, pathObj, opts)
	if err != nil {
		return nil, err
	}
	if spec == nil {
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
	module, err := loadUnlocked(ctx, spec, impl, fileCode)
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
	return module, nil
}

// findSpec is CPython's _find_spec for the three sources gpython has:
// the frozen module table, the builtin inittab, and the filesystem.
// It returns a nil spec when nothing was found.
func findSpec(ctx Context, name string, parentPath Object, opts importOptions) (*ModuleSpec, *ModuleImpl, string, *Code, error) {
	if entry, ok := lookupFrozenModule(name); ok {
		impl := GetModuleImpl(name)
		if impl == nil {
			impl = &ModuleImpl{
				Info:    ModuleInfo{Name: name},
				CodeBuf: append([]byte(nil), entry.Code...),
			}
		}
		spec := newModuleSpecForImpl(name, impl)
		return spec, impl, "", nil, nil
	}
	if impl := lookupInittabImpl(name); impl != nil {
		spec := newModuleSpecForImpl(name, impl)
		return spec, impl, "", nil, nil
	}
	code, fileDesc, found, err := findFileModule(ctx, name, parentPath, opts)
	if err != nil {
		return nil, nil, "", nil, err
	}
	if !found {
		return nil, nil, "", nil, nil
	}
	impl := &ModuleImpl{
		Info: ModuleInfo{Name: name, FileDesc: fileDesc},
		Code: code,
	}
	spec := newModuleSpecForImpl(name, impl)
	return spec, impl, fileDesc, code, nil
}

// findFileModule resolves a source module or package through
// Context.ResolveAndCompile. For a top-level module it searches sys.path
// (plus the caller directory); for a child it searches the parent's
// __path__ entries, as CPython's PathFinder does.
func findFileModule(ctx Context, name string, parentPath Object, opts importOptions) (*Code, string, bool, error) {
	if parentPath == nil {
		out, err := ctx.ResolveAndCompile(name, CompileOpts{
			UseSysPaths: true,
			CurDir:      opts.curDir,
		})
		if err != nil {
			if IsException(FileNotFoundError, err) {
				return nil, "", false, nil
			}
			return nil, "", false, err
		}
		return out.Code, out.FileDesc, true, nil
	}
	entries, err := pathEntries(parentPath)
	if err != nil {
		return nil, "", false, err
	}
	leaf := leafName(name)
	for _, dir := range entries {
		candidate := leaf
		if dir != "" {
			candidate = filepath.Join(dir, leaf)
		}
		out, err := ctx.ResolveAndCompile(candidate, CompileOpts{})
		if err != nil {
			if IsException(FileNotFoundError, err) {
				continue
			}
			return nil, "", false, err
		}
		return out.Code, out.FileDesc, true, nil
	}
	return nil, "", false, nil
}

// pathEntries converts a package __path__ object to its string entries.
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

// loadUnlocked is CPython's _load_unlocked: mark the spec initializing,
// create the module, insert it into sys.modules, execute its body, remove it
// on failure, and move it to the end of sys.modules on success.
func loadUnlocked(ctx Context, spec *ModuleSpec, impl *ModuleImpl, fileCode *Code) (*Module, error) {
	store := ctx.Store()
	// _initializing is set before the module enters sys.modules.
	spec.Initializing = true
	if fileCode != nil {
		impl.Code = fileCode
	}
	module, err := store.newModuleWithSpec(ctx, impl, spec)
	if err != nil {
		spec.Initializing = false
		return nil, err
	}
	// Compiling CodeSrc / unmarshalling CodeBuf happens in the context
	// (stdlib owns the parser/marshal packages); gpython's test contexts
	// have no preparer and either have Code ready or no body.
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			spec.Initializing = false
			store.removeModule(spec.Name)
			return nil, err
		}
	}
	if impl.Code != nil {
		if _, err := ctx.RunCode(impl.Code, module.Globals, module.Globals, nil); err != nil {
			spec.Initializing = false
			store.removeModule(spec.Name)
			return nil, err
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
// message and the .name and .path attributes.
func ImportFrom(ctx Context, module Object, name string) (Object, error) {
	value, err := GetAttrString(module, name)
	if err == nil {
		return value, nil
	}
	if !IsException(AttributeError, err) {
		return nil, err
	}
	modName, hasModName := objectModuleName(module)
	if hasModName {
		fullName := modName + "." + name
		if obj, ok := ctx.Store().lookupSysModule(fullName); ok && !isNoneObject(obj) {
			return obj, nil
		}
	}
	return nil, importFromError(module, name, modName, hasModName)
}

// importFromError builds CPython 3.15's IMPORT_FROM ImportError for module.
//
// The origin text is the module's __file__ when it is a string, otherwise
// the spec's origin when the spec has_location (has a file location), and
// "unknown location" (or no parenthesised part while initializing) when
// neither is available. This reproduces python3.15 3.15.3's measured texts
// for a builtin (unknown location), a file module (the path) and an
// initializing module ("partially initialized module ... (most likely due
// to a circular import) (path)").
func importFromError(module Object, attr, modName string, hasModName bool) error {
	origin, hasOrigin := moduleOrigin(module)
	initializing := moduleIsInitializing(module)
	quotedAttr := reprName(attr)
	displayName := modName
	if !hasModName {
		displayName = "<unknown>"
	}
	quotedMod := reprName(displayName)
	var msg string
	if initializing {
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
	return e
}

// moduleOrigin returns the origin text used by the IMPORT_FROM error.
func moduleOrigin(module Object) (string, bool) {
	if fileObj, err := GetAttrString(module, "__file__"); err == nil {
		if s, ok := fileObj.(String); ok {
			return string(s), true
		}
	} else if !IsException(AttributeError, err) {
		return "", false
	}
	specObj, err := GetAttrString(module, "__spec__")
	if err != nil {
		if IsException(AttributeError, err) {
			return "", false
		}
		return "", false
	}
	if isNoneObject(specObj) {
		return "", false
	}
	if spec, ok := specObj.(*ModuleSpec); ok {
		if spec.SetFileattr && !isNoneObject(spec.Origin) {
			if s, ok := spec.Origin.(String); ok {
				return string(s), true
			}
		}
		return "", false
	}
	// A Python-level spec: use origin only when has_location is true.
	locObj, err := GetAttrString(specObj, "has_location")
	if err != nil {
		return "", false
	}
	loc, err := ObjectIsTrue(locObj)
	if err != nil || !loc {
		return "", false
	}
	originObj, err := GetAttrString(specObj, "origin")
	if err != nil || isNoneObject(originObj) {
		return "", false
	}
	if s, ok := originObj.(String); ok {
		return string(s), true
	}
	return "", false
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
func objectModuleName(module Object) (string, bool) {
	obj, err := GetAttrString(module, "__name__")
	if err != nil {
		return "", false
	}
	s, ok := obj.(String)
	if !ok {
		return "", false
	}
	return string(s), true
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
