// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Finding and loading modules: _find_spec, module_from_spec's
// ModuleImpl selection, _load_unlocked and the lazy-submodule entry point.
package importbootstrap

import "github.com/go-python/gpython/internal/pytypes"

// FindAndLoadLazySubmodule is the exported Go entry point for CPython 3.15's
// _find_and_load(name, import_, lazy_submodule=pytypes.True). A missing specifier or
// a non-package parent returns (nil, nil) instead of raising
// pytypes.ModuleNotFoundError.
func FindAndLoadLazySubmodule(ctx pytypes.Context, name string) (*pytypes.Module, error) {
	return findAndLoadLazySubmodule(ctx, name, importOptions{})
}

// findSpec is CPython's _find_spec: it walks sys.meta_path in order and
// uses the first non-pytypes.None spec a finder returns. When sys.meta_path does
// not exist yet (during the bootstrap import of builtins and sys) it uses
// the default BuiltinImporter, FrozenImporter and PathFinder classes.
//
// The finder is called with find_spec(name, path, target), where path is
// pytypes.None for a top-level module and the parent package's __path__ object for
// a child, matching CPython 3.15. A finder without a find_spec attribute
// is skipped when the lookup raises pytypes.AttributeError.
//
// Deviation from CPython 3.15: for embedded callers gpython falls back to
// the calling module's directory (opts.curDir) when no finder finds the
// name, because gpytest runs internal/pytypes/tests files without putting that directory
// on sys.path. The script driver sets sys.path[0] so command-line parity
// is preserved.
func findSpec(ctx pytypes.Context, name string, parentPath, target pytypes.Object, opts importOptions) (*ModuleSpec, error) {
	finders, err := metaPathFinders(ctx)
	if err != nil {
		return nil, err
	}
	pathArg := nonNilOrNone(parentPath)
	targetArg := nonNilOrNone(target)
	for _, finder := range finders {
		findSpecAttr, err := pytypes.GetAttrString(finder, "find_spec")
		if err != nil {
			if pytypes.IsException(pytypes.AttributeError, err) {
				continue
			}
			return nil, err
		}
		specObj, err := pytypes.Call(findSpecAttr, pytypes.Tuple{pytypes.String(name), pathArg, targetArg}, pytypes.StringDict{})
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
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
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
func pathEntries(pathObj pytypes.Object) ([]string, error) {
	var out []string
	switch p := pathObj.(type) {
	case *pytypes.List:
		for _, item := range p.Items {
			if s, ok := item.(pytypes.String); ok {
				out = append(out, string(s))
			}
		}
	case pytypes.Tuple:
		for _, item := range p {
			if s, ok := item.(pytypes.String); ok {
				out = append(out, string(s))
			}
		}
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"__path__ must be a list of strings, not %s", pathObj.Type().Name)
	}
	return out, nil
}

// moduleImplForSpec builds the pytypes.ModuleImpl the Go runtime uses to execute
// the module described by spec.
//
// Builtins and frozen modules resolve their registered pytypes.ModuleImpl, file
// loaders get an implementation carrying the loader's path (the code is
// compiled or unmarshalled during loadUnlocked), and a namespace package
// (loader pytypes.None with submodule_search_locations) gets a bodyless module.
// Any other loader gets a bodyless implementation and its Python
// exec_module() is called by loadUnlocked.
func moduleImplForSpec(spec *ModuleSpec) (*pytypes.ModuleImpl, error) {
	switch {
	case spec.Loader == BuiltinImporter:
		if impl := pytypes.LookupInittabImpl(spec.Name); impl != nil {
			return impl, nil
		}
		if impl := pytypes.GetModuleImpl(spec.Name); impl != nil {
			return impl, nil
		}
		return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No module named %s", reprName(spec.Name))
	case spec.Loader == FrozenImporter:
		if impl := pytypes.GetModuleImpl(spec.Name); impl != nil {
			return impl, nil
		}
		entry, ok := pytypes.LookupFrozenModule(spec.Name)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No module named %s", reprName(spec.Name))
		}
		return &pytypes.ModuleImpl{
			Info:    pytypes.ModuleInfo{Name: spec.Name},
			CodeBuf: append([]byte(nil), entry.Code...),
		}, nil
	case isSourceLoader(spec.Loader):
		loader := spec.Loader.(*SourceFileLoader)
		if impl := pytypes.LookupEmbeddedSourceImpl(spec.Name); impl != nil && impl.Info.FileDesc == loader.Path {
			return impl, nil
		}
		return &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name, FileDesc: loader.Path}}, nil
	case isSourcelessLoader(spec.Loader):
		loader := spec.Loader.(*SourcelessFileLoader)
		return &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name, FileDesc: loader.Path}}, nil
	case isNoneObject(spec.Loader):
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "%s", "missing loader")
		}
		return &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name}}, nil
	default:
		return &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name}}, nil
	}
}

// isSourceLoader reports whether loader is a SourceFileLoader instance.
func isSourceLoader(loader pytypes.Object) bool {
	_, ok := loader.(*SourceFileLoader)
	return ok
}

// isSourcelessLoader reports whether loader is a SourcelessFileLoader instance.
func isSourcelessLoader(loader pytypes.Object) bool {
	_, ok := loader.(*SourcelessFileLoader)
	return ok
}

// loadUnlocked is CPython's _load_unlocked: mark the spec initializing,
// create the module, insert it into sys.modules, execute its body, remove it
// on failure, and move it to the end of sys.modules on success.
//
// Source files are compiled and .pyc files unmarshalled through
// pytypes.Context.ResolveAndCompile; builtin and frozen modules use their
// registered pytypes.ModuleImpl. A source file from an embedded fs.FS mount is read
// from the loader into impl.CodeSrc instead, so PrepareModuleImpl compiles it
// with the virtual path (loader.Path) as the code filename and a syntax-error
// or traceback filename shows that path. For a loader that is not one of
// gpython's Go loaders, exec_module(module) is called after the module enters
// sys.modules. Deviation from CPython 3.15: create_module() is not called
// for such a loader, so a custom module object returned by it is ignored.
func loadUnlocked(ctx pytypes.Context, spec *ModuleSpec) (*pytypes.Module, error) {
	store := ctx.Store()
	// _initializing is set before the module enters sys.modules.
	spec.Initializing = true
	impl, err := moduleImplForSpec(spec)
	if err != nil {
		spec.Initializing = false
		return nil, err
	}
	module, err := NewModuleWithSpec(store, ctx, impl, spec)
	if err != nil {
		spec.Initializing = false
		return nil, err
	}
	// Any failure after the module enters sys.modules removes it so a later
	// import retries, matching CPython's _load_unlocked.
	fail := func(err error) (*pytypes.Module, error) {
		spec.Initializing = false
		store.RemoveModule(spec.Name)
		return nil, err
	}
	switch loader := spec.Loader.(type) {
	case *SourceFileLoader:
		// An embedded source module compiles from its carried CodeSrc in
		// PrepareModuleImpl below; there is no file on disk to resolve.
		if impl.IsEmbeddedSource() {
			break
		}
		// A loader backed by an embedded fs.FS mount reads its source from
		// the FS and compiles it through CodeSrc with the virtual filename.
		if loader.fsys != nil {
			src, readErr := loader.readSourceBytes()
			if readErr != nil {
				return fail(sourceReadError(loader.Path, readErr))
			}
			impl.CodeSrc = string(src)
			break
		}
		out, compileErr := ctx.ResolveAndCompile(loader.Path, pytypes.CompileOpts{})
		if compileErr != nil {
			return fail(compileErr)
		}
		impl.Code = out.Code
	case *SourcelessFileLoader:
		out, compileErr := ctx.ResolveAndCompile(loader.Path, pytypes.CompileOpts{})
		if compileErr != nil {
			return fail(compileErr)
		}
		impl.Code = out.Code
	}
	// Compiling CodeSrc / unmarshalling CodeBuf happens in the context
	// (internal/stdlib owns the parser/marshal packages); gpython's test contexts
	// have no preparer and either have pytypes.Code ready or no body.
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*pytypes.ModuleImpl) error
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
		execModule, err := pytypes.GetAttrString(spec.Loader, "exec_module")
		if err != nil {
			return fail(err)
		}
		if _, err := pytypes.Call(execModule, pytypes.Tuple{module}, pytypes.StringDict{}); err != nil {
			return fail(err)
		}
	}
	spec.Initializing = false
	// The module body may have replaced sys.modules[name]; take what is
	// there now, then pop and reinsert to move it to the end.
	final := module
	if obj, ok := store.LookupSysModule(spec.Name); ok {
		if m, ok := obj.(*pytypes.Module); ok {
			final = m
		}
	}
	store.MoveSysModuleToEnd(spec.Name)
	store.SetModule(spec.Name, final)
	return final, nil
}
