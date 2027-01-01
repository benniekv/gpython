// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The BuiltinImporter and FrozenImporter finders, PathFinder, the meta path
// snapshot and sys import state installation.
package importbootstrap

import (
	"os"
	"path/filepath"

	"github.com/go-python/gpython/internal/pytypes"
)

// builtinImporterFindSpec is BuiltinImporter.find_spec(fullname, path=pytypes.None,
// target=pytypes.None). It returns a built-in spec when the name is in the
// builtin inittab and pytypes.None otherwise.
func builtinImporterFindSpec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fullname pytypes.Object
	var path, target pytypes.Object = pytypes.None, pytypes.None
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(pytypes.String))
	if pytypes.LookupInittabImpl(name) == nil {
		return pytypes.None, nil
	}
	return NewModuleSpec(name, BuiltinImporter, pytypes.String("built-in"), nil, nil), nil
}

// frozenImporterFindSpec is FrozenImporter.find_spec(fullname, path=pytypes.None,
// target=pytypes.None). It returns a frozen spec when name is in the frozen module
// table and pytypes.None otherwise.
func frozenImporterFindSpec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fullname pytypes.Object
	var path, target pytypes.Object = pytypes.None, pytypes.None
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(pytypes.String))
	entry, ok := pytypes.LookupFrozenModule(name)
	if !ok {
		return pytypes.None, nil
	}
	isPackage := pytypes.Object(nil)
	if entry.IsPackage {
		isPackage = pytypes.True
	}
	spec := NewModuleSpec(name, FrozenImporter, pytypes.String("frozen"), nil, isPackage)
	if entry.IsPackage {
		spec.SubmoduleSearchLocations = pytypes.NewList()
	}
	return spec, nil
}

// pathFinderState carries the per-context state the PathFinder class needs.
type pathFinderState struct {
	ctx pytypes.Context
	// namespaceEpoch is incremented by invalidate_caches for the future
	// _NamespacePath implementation; see the file comment.
	namespaceEpoch int
}

// newPathFinderClass builds the per-context PathFinder class object.
//
// CPython's PathFinder is a process-wide class reading the global sys
// module. gpython has one sys module per pytypes.Context, so each context gets its
// own class object of the same shape (type name "type", repr
// <class '_frozen_importlib_external.PathFinder'>, __name__ PathFinder)
// with methods closing over that context's sys module.
func newPathFinderClass(ctx pytypes.Context) (*pytypes.Type, error) {
	state := &pathFinderState{ctx: ctx}
	t := &pytypes.Type{
		ObjectType: pytypes.TypeType,
		Name:       "PathFinder",
		Doc:        "PathFinder implements the default module search on sys.path.",
		Dict:       pytypes.NewStringDict(),
	}
	// SMOKE-FIX: the static class repr binds only METH_CLASS methods, so
	// PathFinder's class-level __repr__ must carry METH_CLASS (same fix as
	// loader.newImporterClass for module_spec.py's BuiltinImporter repr).
	t.Dict.Set("__repr__", pytypes.MustNewMethod("__repr__",
		func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
			return pytypes.String("<class '_frozen_importlib_external.PathFinder'>"), nil
		}, pytypes.METH_CLASS, ""))
	t.Dict.Set("find_spec", pytypes.MustNewMethod("find_spec", state.findSpecMethod, 0,
		"Try to find a spec for fullname on sys.path or path."))
	t.Dict.Set("invalidate_caches", pytypes.MustNewMethod("invalidate_caches", state.invalidateCachesMethod, 0,
		"Call invalidate_caches() on all path entry finders in sys.path_importer_cache."))
	if err := t.Ready(); err != nil {
		return nil, err
	}
	return t, nil
}

// findSpecMethod is the Python-visible PathFinder.find_spec.
func (state *pathFinderState) findSpecMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fullname pytypes.Object
	var path, target pytypes.Object = pytypes.None, pytypes.None
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	return state.findSpec(string(fullname.(pytypes.String)), path, target)
}

// findSpec implements PathFinder._get_spec followed by find_spec's
// namespace-package branch.
func (state *pathFinderState) findSpec(fullname string, pathObj, target pytypes.Object) (pytypes.Object, error) {
	// Embedded source modules (CPython's importlib carried as source) have
	// virtual paths, not files on sys.path. They take precedence over the
	// path search, matching CPython where the finder for importlib is the
	// standard path finder over the stdlib directory.
	if impl := pytypes.LookupEmbeddedSourceImpl(fullname); impl != nil {
		spec := newSourceSpecForPath(fullname, impl.Info.FileDesc)
		return spec, nil
	}
	entries := []string(nil)
	if isNoneObject(pathObj) {
		sysMod := sysModuleOf(state.ctx)
		if sysMod == nil {
			return pytypes.None, nil
		}
		sysPathObj, ok := sysMod.Globals.Get("path")
		if !ok {
			return pytypes.None, nil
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
		findSpecAttr, err := pytypes.GetAttrString(finder, "find_spec")
		if err != nil {
			return nil, err
		}
		specObj, err := pytypes.Call(findSpecAttr, pytypes.Tuple{pytypes.String(fullname), nonNilOrNone(target)}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
		if specObj == nil || isNoneObject(specObj) {
			continue
		}
		spec, ok := specObj.(*ModuleSpec)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"path entry finder returned %s, not a ModuleSpec", specObj.Type().Name)
		}
		if !isNoneObject(spec.Loader) {
			return spec, nil
		}
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "%s", "spec missing loader")
		}
		portions, err := pathEntries(spec.SubmoduleSearchLocations)
		if err != nil {
			return nil, err
		}
		namespace = append(namespace, portions...)
	}
	if len(namespace) == 0 {
		return pytypes.None, nil
	}
	nsSpec := NewModuleSpec(fullname, nil, nil, nil, pytypes.True)
	nsSpec.SubmoduleSearchLocations = pytypes.NewListFromStrings(namespace)
	return nsSpec, nil
}

// pathImporterCache implements PathFinder._path_importer_cache: the cached
// finder for entry, asking sys.path_hooks on a miss and caching the result
// (pytypes.None when no hook accepted the path). An empty entry is looked up as the
// current working directory, matching CPython.
func (state *pathFinderState) pathImporterCache(entry string) (pytypes.Object, error) {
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
	cache, ok := cacheObj.(pytypes.StringDict)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sys.path_importer_cache must be a dict")
	}
	if cached, ok := cache.Get(key); ok {
		if isNoneObject(cached) {
			return nil, nil
		}
		return cached, nil
	}
	var hooks []pytypes.Object
	if hooksObj, ok := sysMod.Globals.Get("path_hooks"); ok && !isNoneObject(hooksObj) {
		list, ok := hooksObj.(*pytypes.List)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sys.path_hooks must be a list")
		}
		hooks = list.Items
	}
	var finder pytypes.Object
	for _, hook := range hooks {
		res, err := pytypes.Call(hook, pytypes.Tuple{pytypes.String(key)}, pytypes.StringDict{})
		if err != nil {
			if pytypes.IsException(pytypes.ImportError, err) {
				continue
			}
			return nil, err
		}
		finder = res
		break
	}
	if finder == nil {
		finder = pytypes.None
	}
	cache.Set(key, finder)
	if isNoneObject(finder) {
		return nil, nil
	}
	return finder, nil
}

// invalidateCachesMethod is the Python-visible PathFinder.invalidate_caches.
func (state *pathFinderState) invalidateCachesMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "invalidate_caches() takes no arguments (%d given)", len(args))
	}
	if err := state.invalidateCaches(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// invalidateCaches mirrors CPython 3.15's PathFinder.invalidate_caches:
// a pytypes.None finder or a relative path key is dropped from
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
		if cache, ok := cacheObj.(pytypes.StringDict); ok {
			for _, item := range cache.Items() {
				if isNoneObject(item.Value) || !filepath.IsAbs(item.Key) {
					cache.Delete(item.Key)
					continue
				}
				invalidate, err := pytypes.GetAttrString(item.Value, "invalidate_caches")
				if err != nil {
					if pytypes.IsException(pytypes.AttributeError, err) {
						continue
					}
					return err
				}
				if _, err := pytypes.Call(invalidate, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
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
func InvalidateCaches(ctx pytypes.Context) error {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return nil
	}
	metaPathObj, ok := sysMod.Globals.Get("meta_path")
	if !ok || isNoneObject(metaPathObj) {
		return nil
	}
	list, ok := metaPathObj.(*pytypes.List)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError, "sys.meta_path must be a list")
	}
	// Copy the finders first: invalidate_caches may mutate sys.meta_path.
	finders := make([]pytypes.Object, len(list.Items))
	copy(finders, list.Items)
	for _, finder := range finders {
		invalidate, err := pytypes.GetAttrString(finder, "invalidate_caches")
		if err != nil {
			if pytypes.IsException(pytypes.AttributeError, err) {
				continue
			}
			return err
		}
		if _, err := pytypes.Call(invalidate, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
			return err
		}
	}
	return nil
}

// sysModuleOf returns the context's sys module, or nil when it is not
// imported yet (during the bootstrap import of builtins and sys itself).
func sysModuleOf(ctx pytypes.Context) *pytypes.Module {
	obj, ok := ctx.Store().LookupSysModule("sys")
	if !ok {
		return nil
	}
	m, _ := obj.(*pytypes.Module)
	return m
}

// metaPathFinders returns a snapshot of sys.meta_path, or the default
// BuiltinImporter/FrozenImporter/PathFinder list while sys itself is being
// created.
func metaPathFinders(ctx pytypes.Context) ([]pytypes.Object, error) {
	sysMod := sysModuleOf(ctx)
	if sysMod != nil {
		if obj, ok := sysMod.Globals.Get("meta_path"); ok {
			if isNoneObject(obj) {
				return nil, pytypes.ExceptionNewf(pytypes.ImportError,
					"%s", "sys.meta_path is None, Python is likely shutting down")
			}
			list, ok := obj.(*pytypes.List)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sys.meta_path must be a list")
			}
			finders := make([]pytypes.Object, len(list.Items))
			copy(finders, list.Items)
			return finders, nil
		}
	}
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return nil, err
	}
	return []pytypes.Object{BuiltinImporter, FrozenImporter, pathFinder}, nil
}

// initSysImportState installs the default import attributes on a newly
// created sys module: meta_path, path_hooks and path_importer_cache.
//
// CPython installs these from _bootstrap._install() at interpreter
// startup. Doing it as the sys module is created keeps every gpython
// context independent.
func initSysImportState(ctx pytypes.Context, m *pytypes.Module) error {
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return err
	}
	m.Globals.Set("meta_path", pytypes.NewListFromItems([]pytypes.Object{
		BuiltinImporter,
		FrozenImporter,
		pathFinder,
	}))
	m.Globals.Set("path_hooks", pytypes.NewListFromItems([]pytypes.Object{&fileFinderPathHook{}}))
	m.Globals.Set("path_importer_cache", pytypes.NewStringDict())
	return nil
}
