// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The BuiltinImporter and FrozenImporter finders, PathFinder, the meta path
// snapshot and sys import state installation.
package importbootstrap

import (
	"os"
	"path/filepath"

	"github.com/go-python/gpython/internal/python"
)

// builtinImporterFindSpec is BuiltinImporter.find_spec(fullname, path=python.None,
// target=python.None). It returns a built-in spec when the name is in the
// builtin inittab and python.None otherwise.
func builtinImporterFindSpec(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var fullname python.Object
	var path, target python.Object = python.None, python.None
	err := python.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(python.String))
	if python.LookupInittabImpl(name) == nil {
		return python.None, nil
	}
	return NewModuleSpec(name, BuiltinImporter, python.String("built-in"), nil, nil), nil
}

// frozenImporterFindSpec is FrozenImporter.find_spec(fullname, path=python.None,
// target=python.None). It returns a frozen spec when name is in the frozen module
// table and python.None otherwise.
func frozenImporterFindSpec(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var fullname python.Object
	var path, target python.Object = python.None, python.None
	err := python.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(python.String))
	entry, ok := python.LookupFrozenModule(name)
	if !ok {
		return python.None, nil
	}
	isPackage := python.Object(nil)
	if entry.IsPackage {
		isPackage = python.True
	}
	spec := NewModuleSpec(name, FrozenImporter, python.String("frozen"), nil, isPackage)
	if entry.IsPackage {
		spec.SubmoduleSearchLocations = python.NewList()
	}
	return spec, nil
}

// pathFinderState carries the per-context state the PathFinder class needs.
type pathFinderState struct {
	ctx python.Context
	// namespaceEpoch is incremented by invalidate_caches for the future
	// _NamespacePath implementation; see the file comment.
	namespaceEpoch int
}

// newPathFinderClass builds the per-context PathFinder class object.
//
// CPython's PathFinder is a process-wide class reading the global sys
// module. gpython has one sys module per python.Context, so each context gets its
// own class object of the same shape (type name "type", repr
// <class '_frozen_importlib_external.PathFinder'>, __name__ PathFinder)
// with methods closing over that context's sys module.
func newPathFinderClass(ctx python.Context) (*python.Type, error) {
	state := &pathFinderState{ctx: ctx}
	t := &python.Type{
		ObjectType: python.TypeType,
		Name:       "PathFinder",
		Doc:        "PathFinder implements the default module search on sys.path.",
		Dict:       python.NewStringDict(),
	}
	t.Dict.Set("__repr__", python.MustNewMethod("__repr__",
		func(self python.Object, args python.Tuple) (python.Object, error) {
			return python.String("<class '_frozen_importlib_external.PathFinder'>"), nil
		}, 0, ""))
	t.Dict.Set("find_spec", python.MustNewMethod("find_spec", state.findSpecMethod, 0,
		"Try to find a spec for fullname on sys.path or path."))
	t.Dict.Set("invalidate_caches", python.MustNewMethod("invalidate_caches", state.invalidateCachesMethod, 0,
		"Call invalidate_caches() on all path entry finders in sys.path_importer_cache."))
	if err := t.Ready(); err != nil {
		return nil, err
	}
	return t, nil
}

// findSpecMethod is the Python-visible PathFinder.find_spec.
func (state *pathFinderState) findSpecMethod(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var fullname python.Object
	var path, target python.Object = python.None, python.None
	err := python.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	return state.findSpec(string(fullname.(python.String)), path, target)
}

// findSpec implements PathFinder._get_spec followed by find_spec's
// namespace-package branch.
func (state *pathFinderState) findSpec(fullname string, pathObj, target python.Object) (python.Object, error) {
	// Embedded source modules (CPython's importlib carried as source) have
	// virtual paths, not files on sys.path. They take precedence over the
	// path search, matching CPython where the finder for importlib is the
	// standard path finder over the stdlib directory.
	if impl := python.LookupEmbeddedSourceImpl(fullname); impl != nil {
		spec := newSourceSpecForPath(fullname, impl.Info.FileDesc)
		return spec, nil
	}
	entries := []string(nil)
	if isNoneObject(pathObj) {
		sysMod := sysModuleOf(state.ctx)
		if sysMod == nil {
			return python.None, nil
		}
		sysPathObj, ok := sysMod.Globals.Get("path")
		if !ok {
			return python.None, nil
		}
		var err error
		entries, err = pathEntries(sysPathObj)
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		entries, err = pathEntries(pathObj)
		if err != nil {
			return nil, err
		}
	}
	namespace := []string(nil)
	for _, entry := range entries {
		finder, err := state.pathImporterCache(entry)
		if err != nil {
			return nil, err
		}
		if finder == nil {
			continue
		}
		findSpecAttr, err := python.GetAttrString(finder, "find_spec")
		if err != nil {
			return nil, err
		}
		specObj, err := python.Call(findSpecAttr, python.Tuple{python.String(fullname), nonNilOrNone(target)}, python.StringDict{})
		if err != nil {
			return nil, err
		}
		if specObj == nil || isNoneObject(specObj) {
			continue
		}
		spec, ok := specObj.(*ModuleSpec)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError,
				"path entry finder returned %s, not a ModuleSpec", specObj.Type().Name)
		}
		if !isNoneObject(spec.Loader) {
			return spec, nil
		}
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, python.ExceptionNewf(python.ImportError, "%s", "spec missing loader")
		}
		portions, err := pathEntries(spec.SubmoduleSearchLocations)
		if err != nil {
			return nil, err
		}
		namespace = append(namespace, portions...)
	}
	if len(namespace) == 0 {
		return python.None, nil
	}
	nsSpec := NewModuleSpec(fullname, nil, nil, nil, python.True)
	nsSpec.SubmoduleSearchLocations = python.NewListFromStrings(namespace)
	return nsSpec, nil
}

// pathImporterCache implements PathFinder._path_importer_cache: the cached
// finder for entry, asking sys.path_hooks on a miss and caching the result
// (python.None when no hook accepted the path). An empty entry is looked up as the
// current working directory, matching CPython.
func (state *pathFinderState) pathImporterCache(entry string) (python.Object, error) {
	key := entry
	if key == "" {
		cwd, err := os.Getwd()
		if err != nil {
			// CPython does not cache the failure because the cwd may
			// become valid later; no finder is returned either.
			return nil, nil
		}
		key = cwd
	}
	sysMod := sysModuleOf(state.ctx)
	if sysMod == nil {
		return nil, nil
	}
	cacheObj, ok := sysMod.Globals.Get("path_importer_cache")
	if !ok || isNoneObject(cacheObj) {
		return nil, nil
	}
	cache, ok := cacheObj.(python.StringDict)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "sys.path_importer_cache must be a dict")
	}
	if cached, ok := cache.Get(key); ok {
		if isNoneObject(cached) {
			return nil, nil
		}
		return cached, nil
	}
	var hooks []python.Object
	if hooksObj, ok := sysMod.Globals.Get("path_hooks"); ok && !isNoneObject(hooksObj) {
		list, ok := hooksObj.(*python.List)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "sys.path_hooks must be a list")
		}
		hooks = list.Items
	}
	var finder python.Object
	for _, hook := range hooks {
		res, err := python.Call(hook, python.Tuple{python.String(key)}, python.StringDict{})
		if err != nil {
			if python.IsException(python.ImportError, err) {
				continue
			}
			return nil, err
		}
		finder = res
		break
	}
	if finder == nil {
		finder = python.None
	}
	cache.Set(key, finder)
	if isNoneObject(finder) {
		return nil, nil
	}
	return finder, nil
}

// invalidateCachesMethod is the Python-visible PathFinder.invalidate_caches.
func (state *pathFinderState) invalidateCachesMethod(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) != 0 {
		return nil, python.ExceptionNewf(python.TypeError, "invalidate_caches() takes no arguments (%d given)", len(args))
	}
	if err := state.invalidateCaches(); err != nil {
		return nil, err
	}
	return python.None, nil
}

// invalidateCaches mirrors CPython 3.15's PathFinder.invalidate_caches:
// a python.None finder or a relative path key is dropped from
// sys.path_importer_cache, an absolute entry's finder has its own
// invalidate_caches() called when it has one, and the namespace epoch is
// bumped.
func (state *pathFinderState) invalidateCaches() error {
	sysMod := sysModuleOf(state.ctx)
	if sysMod == nil {
		return nil
	}
	cacheObj, ok := sysMod.Globals.Get("path_importer_cache")
	if ok && !isNoneObject(cacheObj) {
		if cache, ok := cacheObj.(python.StringDict); ok {
			for _, item := range cache.Items() {
				if isNoneObject(item.Value) || !filepath.IsAbs(item.Key) {
					cache.Delete(item.Key)
					continue
				}
				invalidate, err := python.GetAttrString(item.Value, "invalidate_caches")
				if err != nil {
					if python.IsException(python.AttributeError, err) {
						continue
					}
					return err
				}
				if _, err := python.Call(invalidate, python.Tuple{}, python.StringDict{}); err != nil {
					return err
				}
			}
		}
	}
	state.namespaceEpoch++
	return nil
}

// InvalidateCaches implements importlib.invalidate_caches(): it calls
// invalidate_caches() on every finder in sys.meta_path that has one.
//
// The path importer cache cleanup CPython 3.15 performs lives in
// PathFinder.invalidate_caches, which is one of the meta path finders, so
// calling the meta path finders covers both effects.
func InvalidateCaches(ctx python.Context) error {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return nil
	}
	metaPathObj, ok := sysMod.Globals.Get("meta_path")
	if !ok || isNoneObject(metaPathObj) {
		return nil
	}
	list, ok := metaPathObj.(*python.List)
	if !ok {
		return python.ExceptionNewf(python.TypeError, "sys.meta_path must be a list")
	}
	// Copy the finders first: invalidate_caches may mutate sys.meta_path.
	finders := make([]python.Object, len(list.Items))
	copy(finders, list.Items)
	for _, finder := range finders {
		invalidate, err := python.GetAttrString(finder, "invalidate_caches")
		if err != nil {
			if python.IsException(python.AttributeError, err) {
				continue
			}
			return err
		}
		if _, err := python.Call(invalidate, python.Tuple{}, python.StringDict{}); err != nil {
			return err
		}
	}
	return nil
}

// sysModuleOf returns the context's sys module, or nil when it is not
// imported yet (during the bootstrap import of builtins and sys itself).
func sysModuleOf(ctx python.Context) *python.Module {
	obj, ok := ctx.Store().LookupSysModule("sys")
	if !ok {
		return nil
	}
	m, _ := obj.(*python.Module)
	return m
}

// metaPathFinders returns a snapshot of sys.meta_path, or the default
// BuiltinImporter/FrozenImporter/PathFinder list while sys itself is being
// created.
func metaPathFinders(ctx python.Context) ([]python.Object, error) {
	sysMod := sysModuleOf(ctx)
	if sysMod != nil {
		if obj, ok := sysMod.Globals.Get("meta_path"); ok {
			if isNoneObject(obj) {
				return nil, python.ExceptionNewf(python.ImportError,
					"%s", "sys.meta_path is None, Python is likely shutting down")
			}
			list, ok := obj.(*python.List)
			if !ok {
				return nil, python.ExceptionNewf(python.TypeError, "sys.meta_path must be a list")
			}
			finders := make([]python.Object, len(list.Items))
			copy(finders, list.Items)
			return finders, nil
		}
	}
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return nil, err
	}
	return []python.Object{BuiltinImporter, FrozenImporter, pathFinder}, nil
}

// initSysImportState installs the default import attributes on a newly
// created sys module: meta_path, path_hooks and path_importer_cache.
//
// CPython installs these from _bootstrap._install() at interpreter
// startup. Doing it as the sys module is created keeps every gpython
// context independent.
func initSysImportState(ctx python.Context, m *python.Module) error {
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return err
	}
	m.Globals.Set("meta_path", python.NewListFromItems([]python.Object{
		BuiltinImporter,
		FrozenImporter,
		pathFinder,
	}))
	m.Globals.Set("path_hooks", python.NewListFromItems([]python.Object{&fileFinderPathHook{}}))
	m.Globals.Set("path_importer_cache", python.NewStringDict())
	return nil
}
