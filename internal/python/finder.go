// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The meta path finders, path hooks, path importer cache and .pth
// processing (phase 13).
//
// CPython 3.15 puts the finders in Lib/importlib/_bootstrap.py
// (BuiltinImporter, FrozenImporter, PathFinder) and the path hook and
// FileFinder in Lib/importlib/_bootstrap_external.py. This file implements
// their observable behaviour in Go.
//
// Recorded deviations from CPython 3.15 (measured against python3.15
// 3.15.3):
//   - sys.path_hooks has only the FileFinder hook. CPython also puts the
//     zipimport.zipimporter class first; gpython has no zipimport module.
//   - FileFinder recognises .py and .pyc files only. CPython also has
//     ExtensionFileLoader for shared libraries; gpython has no C extension
//     loader.
//   - Namespace packages get a plain list for __path__ and a None loader.
//     CPython uses a _NamespacePath object and a NamespaceLoader.
//   - invalidate_caches() does not bump a NamespacePath epoch because
//     gpython has no _NamespacePath type yet.
//   - There is no site module (phase 74 owns it). The .pth processing
//     site.py performs runs in Go during context creation for site
//     directories (entries named site-packages or dist-packages) via
//     AddSiteDir. Its warnings (a missing path line, a failing import
//     line) are not printed, .start files are not processed, and
//     sitecustomize/usercustomize are not imported.
//   - A .pth path line that does not exist is skipped, matching CPython
//     3.15's site.py; the warning is not printed.
//   - The import pipeline does not call the Python-level loader
//     create_module() when a non-gpython loader is used; a loader that
//     implements only exec_module() is called, while a custom module
//     returned by create_module() is ignored.
//   - A filesystem mount registered with RegisterEmbeddedPath (phase 94)
//     is presented as an ordinary FileFinder over its virtual path, for
//     example /lib/python3.15. The FS-backed finder recognises .py source
//     only: the embedded carried tree has no .pyc files, and no bytecode
//     cache is written into a read-only mount.
package python

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// FileFinderType is the type of a FileFinder object.
var FileFinderType = NewType("FileFinder", "FileFinder(path) -> FileFinder for a directory on sys.path.")

// fileFinderSuffixes is the suffix order FileFinder tries inside a
// package directory and for a plain module. CPython's full list is
// extension suffixes, then .py, then .pyc.
var fileFinderSuffixes = []string{".py", ".pyc"}

// pathHookType is the type of the FileFinder path hook callable.
//
// CPython's sys.path_hooks entry is a Python function, so its type name is
// "function"; a separate Go type with the same observable name avoids
// modelling closures in gpython's type system.
var pathHookType = NewType("function", "function object")

// FileFinder searches one directory for modules and packages.
//
// It mirrors importlib._bootstrap_external.FileFinder: Path is the
// absolute directory, and the directory listing is cached keyed on the
// directory's mtime so invalidate_caches() can force a refill. For a mount
// registered with RegisterEmbeddedPath, Path is the virtual directory and
// the listing and files come from the embedded fs.FS instead of the disk.
type FileFinder struct {
	// Path is the absolute directory searched.
	Path string
	// pathMtime is the mtime the cached listing was read at.
	pathMtime int64
	// pathCache holds the directory entry names from the last fill.
	pathCache map[string]bool
	// fsys is non-nil when the finder is backed by a registered embedded
	// filesystem mount instead of the on-disk directory Path.
	fsys fs.FS
	// fsPath is Path's slash-separated path inside fsys ("." for the root).
	fsPath string
	// fsRoot is the virtual mount root that fsys is mounted at.
	fsRoot string
}

// NewFileFinder builds a FileFinder for path (a directory that exists).
//
// An empty path or "." becomes the current working directory, and any
// other relative path is made absolute, matching CPython's FileFinder
// constructor.
func NewFileFinder(path string) *FileFinder {
	p := path
	if p == "" || p == "." {
		if cwd, err := os.Getwd(); err == nil {
			p = cwd
		}
	} else if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return &FileFinder{Path: p, pathMtime: -2}
}

// Type of this object.
func (f *FileFinder) Type() *Type {
	return FileFinderType
}

// M__repr__ matches CPython's FileFinder repr: FileFinder('/path').
func (f *FileFinder) M__repr__() (Object, error) {
	pathRepr, err := ReprAsString(String(f.Path))
	if err != nil {
		return nil, err
	}
	return String("FileFinder(" + pathRepr + ")"), nil
}

// M__getattr__ exposes the finder's path attribute.
func (f *FileFinder) M__getattr__(name string) (Object, error) {
	if name == "path" {
		return String(f.Path), nil
	}
	return nil, ExceptionNewf(AttributeError, "'FileFinder' object has no attribute '%s'", name)
}

// fillCache reads Path's directory listing into pathCache.
//
// For an embedded mount the listing comes from fsys at fsPath; since the
// mount is immutable the cache is filled once. A missing or unreadable
// directory behaves like an empty one, as CPython's _fill_cache does for
// FileNotFoundError and PermissionError.
func (f *FileFinder) fillCache() {
	cache := make(map[string]bool)
	if f.fsys != nil {
		if entries, err := fs.ReadDir(f.fsys, f.fsPath); err == nil {
			for _, entry := range entries {
				cache[entry.Name()] = true
			}
		}
	} else if entries, err := os.ReadDir(f.Path); err == nil {
		for _, entry := range entries {
			cache[entry.Name()] = true
		}
	}
	f.pathCache = cache
}

// invalidateCaches forgets the cached directory mtime so the next
// find_spec reads the directory again.
func (f *FileFinder) invalidateCaches() {
	f.pathMtime = -1
}

// findSpecFor implements FileFinder.find_spec for fullname.
//
// It checks for a package directory with __init__, then a plain module
// with a supported suffix, then a namespace package directory. A nil spec
// means nothing matched.
func (f *FileFinder) findSpecFor(fullname string, target Object) (*ModuleSpec, error) {
	if f.fsys != nil {
		return f.findSpecForFS(fullname)
	}
	mtime := int64(-1)
	if info, err := os.Stat(f.Path); err == nil {
		mtime = info.ModTime().UnixNano()
	}
	if mtime != f.pathMtime || f.pathCache == nil {
		f.fillCache()
		f.pathMtime = mtime
	}
	tail := leafName(fullname)
	basePath := filepath.Join(f.Path, tail)
	isNamespace := false
	if f.pathCache[tail] {
		if info, err := os.Stat(basePath); err == nil && info.IsDir() {
			for _, suffix := range fileFinderSuffixes {
				initFile := filepath.Join(basePath, "__init__"+suffix)
				if isRegularFile(initFile) {
					return newFileModuleSpec(fullname, initFile, []string{basePath}, suffix), nil
				}
			}
			isNamespace = true
		}
	}
	for _, suffix := range fileFinderSuffixes {
		fullPath := filepath.Join(f.Path, tail+suffix)
		if f.pathCache[tail+suffix] && isRegularFile(fullPath) {
			return newFileModuleSpec(fullname, fullPath, nil, suffix), nil
		}
	}
	if isNamespace {
		spec := NewModuleSpec(fullname, nil, nil, nil, True)
		spec.SubmoduleSearchLocations = NewListFromStrings([]string{basePath})
		return spec, nil
	}
	return nil, nil
}

// findSpecForFS implements FileFinder.find_spec against the finder's
// embedded fs.FS.
//
// It mirrors findSpecFor's package, plain-module and namespace-directory
// order using slash paths. Only .py source is recognised: the embedded
// carried tree contains no .pyc files and the mount is read-only.
func (f *FileFinder) findSpecForFS(fullname string) (*ModuleSpec, error) {
	if f.pathCache == nil {
		f.fillCache()
	}
	tail := leafName(fullname)
	baseRel := path.Join(f.fsPath, tail)
	baseVirtual := path.Join(f.Path, tail)
	isNamespace := false
	if f.pathCache[tail] {
		if info, err := fs.Stat(f.fsys, baseRel); err == nil && info.IsDir() {
			initRel := path.Join(baseRel, "__init__.py")
			if fsRegularFile(f.fsys, initRel) {
				return newFSFileModuleSpec(fullname,
					path.Join(baseVirtual, "__init__.py"),
					[]string{baseVirtual}, f.fsys, f.fsRoot, initRel), nil
			}
			isNamespace = true
		}
	}
	fileRel := path.Join(f.fsPath, tail+".py")
	if f.pathCache[tail+".py"] && fsRegularFile(f.fsys, fileRel) {
		return newFSFileModuleSpec(fullname,
			path.Join(f.Path, tail+".py"),
			nil, f.fsys, f.fsRoot, fileRel), nil
	}
	if isNamespace {
		spec := NewModuleSpec(fullname, nil, nil, nil, True)
		spec.SubmoduleSearchLocations = NewListFromStrings([]string{baseVirtual})
		return spec, nil
	}
	return nil, nil
}

// isRegularFile reports whether path exists and is a regular file (or a
// symlink to one), matching os.path.isfile.
func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// fsRegularFile reports whether name exists in fsys and is not a directory.
// The name must be a valid fs.FS path; an invalid path never matches.
func fsRegularFile(fsys fs.FS, name string) bool {
	if !fs.ValidPath(name) {
		return false
	}
	info, err := fs.Stat(fsys, name)
	return err == nil && !info.IsDir()
}

// newFileModuleSpec builds the ModuleSpec for a .py or .pyc file.
//
// smsl is the submodule_search_locations list for a package and nil for a
// plain module. CPython also computes spec.cached from origin; gpython
// leaves cached None until the bytecode cache work (phase 10 recorded
// this deviation).
func newFileModuleSpec(fullname, path string, smsl []string, suffix string) *ModuleSpec {
	var loader Object
	if suffix == ".pyc" {
		loader = NewSourcelessFileLoader(fullname, path)
	} else {
		loader = NewSourceFileLoader(fullname, path)
	}
	isPackage := Object(nil)
	if smsl != nil {
		isPackage = True
	}
	spec := NewModuleSpec(fullname, loader, String(path), nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = NewListFromStrings(smsl)
	}
	spec.SetFileattr = true
	return spec
}

// newFSFileModuleSpec builds the ModuleSpec for a .py source file read from
// an embedded fs.FS. virtualPath is the virtual __file__ and origin; fsRoot
// is the virtual mount root and fsRel the path inside fsys. smsl is the
// virtual submodule_search_locations list for a package.
//
// Cached stays None, so an embedded module has no __cached__: the mount is
// read-only and carries no .pyc files.
func newFSFileModuleSpec(fullname, virtualPath string, smsl []string, fsys fs.FS, fsRoot, fsRel string) *ModuleSpec {
	loader := newFSFileLoader(fullname, virtualPath, fsys, fsRoot, fsRel)
	isPackage := Object(nil)
	if smsl != nil {
		isPackage = True
	}
	spec := NewModuleSpec(fullname, loader, String(virtualPath), nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = NewListFromStrings(smsl)
	}
	spec.SetFileattr = true
	return spec
}

// fileFinderFindSpec is the Python-visible FileFinder.find_spec method.
func fileFinderFindSpec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	finder, ok := self.(*FileFinder)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'find_spec' for 'FileFinder' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	var fullname Object
	var target Object = None
	err := ParseTupleAndKeywords(args, kwargs, "U|O:find_spec",
		[]string{"fullname", "target"}, &fullname, &target)
	if err != nil {
		return nil, err
	}
	spec, err := finder.findSpecFor(string(fullname.(String)), target)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		return None, nil
	}
	return spec, nil
}

// fileFinderInvalidateCaches is the Python-visible FileFinder.invalidate_caches.
func fileFinderInvalidateCaches(self Object, args Tuple) (Object, error) {
	finder, ok := self.(*FileFinder)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'invalidate_caches' for 'FileFinder' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 0 {
		return nil, ExceptionNewf(TypeError, "invalidate_caches() takes no arguments (%d given)", len(args))
	}
	finder.invalidateCaches()
	return None, nil
}

// fileFinderPathHookMethod is the Python-visible FileFinder.path_hook.
//
// CPython's classmethod takes *loader_details and returns a closure;
// gpython's FileFinder only supports the default source and sourceless
// loaders, so the arguments are accepted and ignored.
func fileFinderPathHookMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "path_hook() takes no keyword arguments")
	}
	return &fileFinderPathHook{}, nil
}

// fileFinderPathHook is the callable stored in sys.path_hooks.
type fileFinderPathHook struct{}

// Type of this object.
func (h *fileFinderPathHook) Type() *Type {
	return pathHookType
}

// M__repr__ matches the shape of CPython's closure repr.
func (h *fileFinderPathHook) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<function FileFinder.path_hook.<locals>.path_hook_for_FileFinder at %p>", h)), nil
}

// M__call__ implements the path hook: a directory returns a FileFinder,
// anything else raises ImportError('only directories are supported').
//
// A path equal to or beneath a registered embedded mount is accepted when
// the corresponding directory exists in the mounted fs.FS, returning an
// FS-backed FileFinder for the same virtual path. The marker
// EmbeddedLibMarker ("...") is accepted as an alias for the mount at
// EmbeddedLibPath; the finder reports the canonical mount path, so a module
// loaded through the marker keeps /lib/python3.15/... as __file__.
func (h *fileFinderPathHook) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "path_hook_for_FileFinder() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "path_hook_for_FileFinder() takes exactly 1 argument (%d given)", len(args))
	}
	pathObj, ok := args[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "path must be str, not %s", args[0].Type().Name)
	}
	entryPath := string(pathObj)
	lookupPath := entryPath
	if entryPath == EmbeddedLibMarker && embeddedPathMounted(EmbeddedLibPath) {
		// The marker names the internal embedded standard library; the
		// finder and the module origins keep the canonical mount path.
		lookupPath = EmbeddedLibPath
	}
	if mount, rel, found := lookupEmbeddedMount(lookupPath); found {
		if info, err := fs.Stat(mount.fsys, rel); err == nil && info.IsDir() {
			return newEmbeddedFileFinder(cleanVirtualPath(lookupPath), mount, rel), nil
		}
		e := ExceptionNewf(ImportError, "only directories are supported")
		e.Dict.Set("path", String(entryPath))
		return nil, e
	}
	info, err := os.Stat(entryPath)
	if err != nil || !info.IsDir() {
		e := ExceptionNewf(ImportError, "only directories are supported")
		e.Dict.Set("path", String(entryPath))
		return nil, e
	}
	return NewFileFinder(entryPath), nil
}

// builtinImporterFindSpec is BuiltinImporter.find_spec(fullname, path=None,
// target=None). It returns a built-in spec when the name is in the
// builtin inittab and None otherwise.
func builtinImporterFindSpec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var fullname Object
	var path, target Object = None, None
	err := ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(String))
	if lookupInittabImpl(name) == nil {
		return None, nil
	}
	return NewModuleSpec(name, BuiltinImporter, String("built-in"), nil, nil), nil
}

// frozenImporterFindSpec is FrozenImporter.find_spec(fullname, path=None,
// target=None). It returns a frozen spec when name is in the frozen module
// table and None otherwise.
func frozenImporterFindSpec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var fullname Object
	var path, target Object = None, None
	err := ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	name := string(fullname.(String))
	entry, ok := lookupFrozenModule(name)
	if !ok {
		return None, nil
	}
	isPackage := Object(nil)
	if entry.IsPackage {
		isPackage = True
	}
	spec := NewModuleSpec(name, FrozenImporter, String("frozen"), nil, isPackage)
	if entry.IsPackage {
		spec.SubmoduleSearchLocations = NewList()
	}
	return spec, nil
}

// pathFinderState carries the per-context state the PathFinder class needs.
type pathFinderState struct {
	ctx Context
	// namespaceEpoch is incremented by invalidate_caches for the future
	// _NamespacePath implementation; see the file comment.
	namespaceEpoch int
}

// newPathFinderClass builds the per-context PathFinder class object.
//
// CPython's PathFinder is a process-wide class reading the global sys
// module. gpython has one sys module per Context, so each context gets its
// own class object of the same shape (type name "type", repr
// <class '_frozen_importlib_external.PathFinder'>, __name__ PathFinder)
// with methods closing over that context's sys module.
func newPathFinderClass(ctx Context) (*Type, error) {
	state := &pathFinderState{ctx: ctx}
	t := &Type{
		ObjectType: TypeType,
		Name:       "PathFinder",
		Doc:        "PathFinder implements the default module search on sys.path.",
		Dict:       NewStringDict(),
	}
	t.Dict.Set("__repr__", MustNewMethod("__repr__",
		func(self Object, args Tuple) (Object, error) {
			return String("<class '_frozen_importlib_external.PathFinder'>"), nil
		}, 0, ""))
	t.Dict.Set("find_spec", MustNewMethod("find_spec", state.findSpecMethod, 0,
		"Try to find a spec for fullname on sys.path or path."))
	t.Dict.Set("invalidate_caches", MustNewMethod("invalidate_caches", state.invalidateCachesMethod, 0,
		"Call invalidate_caches() on all path entry finders in sys.path_importer_cache."))
	if err := t.Ready(); err != nil {
		return nil, err
	}
	return t, nil
}

// findSpecMethod is the Python-visible PathFinder.find_spec.
func (state *pathFinderState) findSpecMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var fullname Object
	var path, target Object = None, None
	err := ParseTupleAndKeywords(args, kwargs, "U|OO:find_spec",
		[]string{"fullname", "path", "target"}, &fullname, &path, &target)
	if err != nil {
		return nil, err
	}
	return state.findSpec(string(fullname.(String)), path, target)
}

// findSpec implements PathFinder._get_spec followed by find_spec's
// namespace-package branch.
func (state *pathFinderState) findSpec(fullname string, pathObj, target Object) (Object, error) {
	// Embedded source modules (CPython's importlib carried as source) have
	// virtual paths, not files on sys.path. They take precedence over the
	// path search, matching CPython where the finder for importlib is the
	// standard path finder over the stdlib directory.
	if impl := lookupEmbeddedSourceImpl(fullname); impl != nil {
		spec := newSourceSpecForPath(fullname, impl.Info.FileDesc)
		return spec, nil
	}
	entries := []string(nil)
	if isNoneObject(pathObj) {
		sysMod := sysModuleOf(state.ctx)
		if sysMod == nil {
			return None, nil
		}
		sysPathObj, ok := sysMod.Globals.Get("path")
		if !ok {
			return None, nil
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
		findSpecAttr, err := GetAttrString(finder, "find_spec")
		if err != nil {
			return nil, err
		}
		specObj, err := Call(findSpecAttr, Tuple{String(fullname), nonNilOrNone(target)}, StringDict{})
		if err != nil {
			return nil, err
		}
		if specObj == nil || isNoneObject(specObj) {
			continue
		}
		spec, ok := specObj.(*ModuleSpec)
		if !ok {
			return nil, ExceptionNewf(TypeError,
				"path entry finder returned %s, not a ModuleSpec", specObj.Type().Name)
		}
		if !isNoneObject(spec.Loader) {
			return spec, nil
		}
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, ExceptionNewf(ImportError, "%s", "spec missing loader")
		}
		portions, err := pathEntries(spec.SubmoduleSearchLocations)
		if err != nil {
			return nil, err
		}
		namespace = append(namespace, portions...)
	}
	if len(namespace) == 0 {
		return None, nil
	}
	nsSpec := NewModuleSpec(fullname, nil, nil, nil, True)
	nsSpec.SubmoduleSearchLocations = NewListFromStrings(namespace)
	return nsSpec, nil
}

// pathImporterCache implements PathFinder._path_importer_cache: the cached
// finder for entry, asking sys.path_hooks on a miss and caching the result
// (None when no hook accepted the path). An empty entry is looked up as the
// current working directory, matching CPython.
func (state *pathFinderState) pathImporterCache(entry string) (Object, error) {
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
	cache, ok := cacheObj.(StringDict)
	if !ok {
		return nil, ExceptionNewf(TypeError, "sys.path_importer_cache must be a dict")
	}
	if cached, ok := cache.Get(key); ok {
		if isNoneObject(cached) {
			return nil, nil
		}
		return cached, nil
	}
	var hooks []Object
	if hooksObj, ok := sysMod.Globals.Get("path_hooks"); ok && !isNoneObject(hooksObj) {
		list, ok := hooksObj.(*List)
		if !ok {
			return nil, ExceptionNewf(TypeError, "sys.path_hooks must be a list")
		}
		hooks = list.Items
	}
	var finder Object
	for _, hook := range hooks {
		res, err := Call(hook, Tuple{String(key)}, StringDict{})
		if err != nil {
			if IsException(ImportError, err) {
				continue
			}
			return nil, err
		}
		finder = res
		break
	}
	if finder == nil {
		finder = None
	}
	cache.Set(key, finder)
	if isNoneObject(finder) {
		return nil, nil
	}
	return finder, nil
}

// invalidateCachesMethod is the Python-visible PathFinder.invalidate_caches.
func (state *pathFinderState) invalidateCachesMethod(self Object, args Tuple) (Object, error) {
	if len(args) != 0 {
		return nil, ExceptionNewf(TypeError, "invalidate_caches() takes no arguments (%d given)", len(args))
	}
	if err := state.invalidateCaches(); err != nil {
		return nil, err
	}
	return None, nil
}

// invalidateCaches mirrors CPython 3.15's PathFinder.invalidate_caches:
// a None finder or a relative path key is dropped from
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
		if cache, ok := cacheObj.(StringDict); ok {
			for _, item := range cache.Items() {
				if isNoneObject(item.Value) || !filepath.IsAbs(item.Key) {
					cache.Delete(item.Key)
					continue
				}
				invalidate, err := GetAttrString(item.Value, "invalidate_caches")
				if err != nil {
					if IsException(AttributeError, err) {
						continue
					}
					return err
				}
				if _, err := Call(invalidate, Tuple{}, StringDict{}); err != nil {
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
func InvalidateCaches(ctx Context) error {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return nil
	}
	metaPathObj, ok := sysMod.Globals.Get("meta_path")
	if !ok || isNoneObject(metaPathObj) {
		return nil
	}
	list, ok := metaPathObj.(*List)
	if !ok {
		return ExceptionNewf(TypeError, "sys.meta_path must be a list")
	}
	// Copy the finders first: invalidate_caches may mutate sys.meta_path.
	finders := make([]Object, len(list.Items))
	copy(finders, list.Items)
	for _, finder := range finders {
		invalidate, err := GetAttrString(finder, "invalidate_caches")
		if err != nil {
			if IsException(AttributeError, err) {
				continue
			}
			return err
		}
		if _, err := Call(invalidate, Tuple{}, StringDict{}); err != nil {
			return err
		}
	}
	return nil
}

// sysModuleOf returns the context's sys module, or nil when it is not
// imported yet (during the bootstrap import of builtins and sys itself).
func sysModuleOf(ctx Context) *Module {
	obj, ok := ctx.Store().lookupSysModule("sys")
	if !ok {
		return nil
	}
	m, _ := obj.(*Module)
	return m
}

// metaPathFinders returns a snapshot of sys.meta_path, or the default
// BuiltinImporter/FrozenImporter/PathFinder list while sys itself is being
// created.
func metaPathFinders(ctx Context) ([]Object, error) {
	sysMod := sysModuleOf(ctx)
	if sysMod != nil {
		if obj, ok := sysMod.Globals.Get("meta_path"); ok {
			if isNoneObject(obj) {
				return nil, ExceptionNewf(ImportError,
					"%s", "sys.meta_path is None, Python is likely shutting down")
			}
			list, ok := obj.(*List)
			if !ok {
				return nil, ExceptionNewf(TypeError, "sys.meta_path must be a list")
			}
			finders := make([]Object, len(list.Items))
			copy(finders, list.Items)
			return finders, nil
		}
	}
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return nil, err
	}
	return []Object{BuiltinImporter, FrozenImporter, pathFinder}, nil
}

// initSysImportState installs the default import attributes on a newly
// created sys module: meta_path, path_hooks and path_importer_cache.
//
// CPython installs these from _bootstrap._install() at interpreter
// startup. Doing it as the sys module is created keeps every gpython
// context independent.
func initSysImportState(ctx Context, m *Module) error {
	pathFinder, err := newPathFinderClass(ctx)
	if err != nil {
		return err
	}
	m.Globals.Set("meta_path", NewListFromItems([]Object{
		BuiltinImporter,
		FrozenImporter,
		pathFinder,
	}))
	m.Globals.Set("path_hooks", NewListFromItems([]Object{&fileFinderPathHook{}}))
	m.Globals.Set("path_importer_cache", NewStringDict())
	return nil
}

// AddSiteDir mirrors site.addsitedir for gpython: it adds siteDir to
// sys.path when absent and processes its .pth files in alphabetical file
// order.
//
// Each line of a .pth file is trimmed. A blank line or a line starting
// with '#' is ignored. A line starting with "import " is executed as
// Python code; an error is swallowed, as site.py does, but CPython 3.15's
// stderr report is not printed. Any other line is a path resolved relative
// to siteDir; when it exists and is not already in sys.path it is appended
// to the end of sys.path.
func AddSiteDir(ctx Context, siteDir string) error {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return ExceptionNewf(ImportError, "%s", "sys module not imported")
	}
	absDir, err := filepath.Abs(siteDir)
	if err != nil {
		absDir = siteDir
	}
	pathObj, ok := sysMod.Globals.Get("path")
	if !ok {
		pathObj = NewList()
		sysMod.Globals.Set("path", pathObj)
	}
	sysPath, ok := pathObj.(*List)
	if !ok {
		return ExceptionNewf(TypeError, "sys.path must be a list")
	}
	if !listContainsString(sysPath, absDir) {
		sysPath.Append(String(absDir))
	}
	entries, err := os.ReadDir(absDir)
	if err != nil {
		if os.IsNotExist(err) {
			// A site directory that does not exist has nothing to process.
			return nil
		}
		return ExceptionNewf(OSError, "%s", err.Error())
	}
	// os.ReadDir returns entries sorted by filename, which is CPython's
	// alphabetical .pth processing order.
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pth") {
			continue
		}
		if err := processPthFile(ctx, sysMod, sysPath, absDir, filepath.Join(absDir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// processPthFile applies one .pth file's lines to sys.path / the context.
func processPthFile(ctx Context, sysMod *Module, sysPath *List, siteDir, pthPath string) error {
	data, err := os.ReadFile(pthPath)
	if err != nil {
		return ExceptionNewf(OSError, "%s", err.Error())
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "import ") {
			// A failing import line is ignored like site.py, which prints
			// the traceback and continues; gpython does not print it.
			runPthImport(ctx, sysMod, line)
			continue
		}
		path := line
		if !filepath.IsAbs(path) {
			path = filepath.Join(siteDir, path)
		}
		path = filepath.Clean(path)
		if _, err := os.Stat(path); err != nil {
			// CPython 3.15's site.py skips a path line that does not
			// exist (and warns); gpython skips it silently.
			continue
		}
		if !listContainsString(sysPath, path) {
			sysPath.Append(String(path))
		}
	}
	return nil
}

// runPthImport executes the rest of an "import ..." .pth line.
func runPthImport(ctx Context, sysMod *Module, line string) {
	if Compile == nil {
		return
	}
	code, err := Compile(line, "<pth>", ExecMode, 0, true)
	if err != nil {
		return
	}
	// site.py exec()s the line with its own module dictionary; a fresh
	// dictionary with __name__ gives the same observable effect and keeps
	// imported names out of sys.
	globals := NewStringDictFromItems(DictItem{Key: "__name__", Value: String("__pth__")})
	_, _ = ctx.RunCode(code, globals, globals, nil)
}

// listContainsString reports whether list holds a String equal to s.
func listContainsString(list *List, s string) bool {
	for _, item := range list.Items {
		if str, ok := item.(String); ok && string(str) == s {
			return true
		}
	}
	return false
}

// init installs the Python-visible methods of the importer classes, the
// FileFinder and the SourceFileLoader type.
func init() {
	BuiltinImporter.Dict.Set("find_spec", MustNewMethod("find_spec", builtinImporterFindSpec, 0,
		"Return a spec for a built-in module, or None."))
	FrozenImporter.Dict.Set("find_spec", MustNewMethod("find_spec", frozenImporterFindSpec, 0,
		"Return a spec for a frozen module, or None."))

	FileFinderType.Dict.Set("find_spec", MustNewMethod("find_spec", fileFinderFindSpec, 0,
		"Try to find a spec for the specified module in this directory."))
	FileFinderType.Dict.Set("invalidate_caches", MustNewMethod("invalidate_caches", fileFinderInvalidateCaches, 0,
		"Invalidate the directory mtime."))
	FileFinderType.Dict.Set("path_hook", MustNewMethod("path_hook", fileFinderPathHookMethod, 0,
		"Return a path hook for FileFinder."))

	SourceFileLoaderType.Dict.Set("get_filename", MustNewMethod("get_filename", sourceLoaderGetFilename, 0,
		"Return the file path for the loader."))
	SourceFileLoaderType.Dict.Set("get_source", MustNewMethod("get_source", sourceLoaderGetSource, 0,
		"Return the source text of the module."))
	SourceFileLoaderType.Dict.Set("get_data", MustNewMethod("get_data", sourceLoaderGetData, 0,
		"Return the raw bytes stored at path."))
	SourceFileLoaderType.Dict.Set("is_package", MustNewMethod("is_package", sourceLoaderIsPackage, 0,
		"Return True when the module is a package."))
	SourcelessFileLoaderType.Dict.Set("get_filename", MustNewMethod("get_filename", sourcelessLoaderGetFilename, 0,
		"Return the file path for the loader."))
	SourcelessFileLoaderType.Dict.Set("is_package", MustNewMethod("is_package", sourcelessLoaderIsPackage, 0,
		"Return True when the module is a package."))
}
