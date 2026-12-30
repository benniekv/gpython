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
//   - Namespace packages get a plain list for __path__ and a pytypes.None loader.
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
package importbootstrap

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

// FileFinderType is the type of a FileFinder object.
var FileFinderType = pytypes.NewType("FileFinder", "FileFinder(path) -> FileFinder for a directory on sys.path.")

// fileFinderSuffixes is the suffix order FileFinder tries inside a
// package directory and for a plain module. CPython's full list is
// extension suffixes, then .py, then .pyc.
var fileFinderSuffixes = []string{".py", ".pyc"}

// pathHookType is the type of the FileFinder path hook callable.
//
// CPython's sys.path_hooks entry is a Python function, so its type name is
// "function"; a separate Go type with the same observable name avoids
// modelling closures in gpython's type system.
var pathHookType = pytypes.NewType("function", "function object")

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

// pytypes.Type of this object.
func (f *FileFinder) Type() *pytypes.Type {
	return FileFinderType
}

// M__repr__ matches CPython's FileFinder repr: FileFinder('/path').
func (f *FileFinder) M__repr__() (pytypes.Object, error) {
	pathRepr, err := pytypes.ReprAsString(pytypes.String(f.Path))
	if err != nil {
		return nil, err
	}
	return pytypes.String("FileFinder(" + pathRepr + ")"), nil
}

// M__getattr__ exposes the finder's path attribute.
func (f *FileFinder) M__getattr__(name string) (pytypes.Object, error) {
	if name == "path" {
		return pytypes.String(f.Path), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'FileFinder' object has no attribute '%s'", name)
}

// fillCache reads Path's directory listing into pathCache.
//
// For an embedded mount the listing comes from fsys at fsPath; since the
// mount is immutable the cache is filled once. A missing or unreadable
// directory behaves like an empty one, as CPython's _fill_cache does for
// pytypes.FileNotFoundError and PermissionError.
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
func (f *FileFinder) findSpecFor(fullname string, target pytypes.Object) (*ModuleSpec, error) {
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
		spec := NewModuleSpec(fullname, nil, nil, nil, pytypes.True)
		spec.SubmoduleSearchLocations = pytypes.NewListFromStrings([]string{basePath})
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
		spec := NewModuleSpec(fullname, nil, nil, nil, pytypes.True)
		spec.SubmoduleSearchLocations = pytypes.NewListFromStrings([]string{baseVirtual})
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
// leaves cached pytypes.None until the bytecode cache work (phase 10 recorded
// this deviation).
func newFileModuleSpec(fullname, path string, smsl []string, suffix string) *ModuleSpec {
	var loader pytypes.Object
	if suffix == ".pyc" {
		loader = NewSourcelessFileLoader(fullname, path)
	} else {
		loader = NewSourceFileLoader(fullname, path)
	}
	isPackage := pytypes.Object(nil)
	if smsl != nil {
		isPackage = pytypes.True
	}
	spec := NewModuleSpec(fullname, loader, pytypes.String(path), nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = pytypes.NewListFromStrings(smsl)
	}
	spec.SetFileattr = true
	return spec
}

// newFSFileModuleSpec builds the ModuleSpec for a .py source file read from
// an embedded fs.FS. virtualPath is the virtual __file__ and origin; fsRoot
// is the virtual mount root and fsRel the path inside fsys. smsl is the
// virtual submodule_search_locations list for a package.
//
// Cached stays pytypes.None, so an embedded module has no __cached__: the mount is
// read-only and carries no .pyc files.
func newFSFileModuleSpec(fullname, virtualPath string, smsl []string, fsys fs.FS, fsRoot, fsRel string) *ModuleSpec {
	loader := newFSFileLoader(fullname, virtualPath, fsys, fsRoot, fsRel)
	isPackage := pytypes.Object(nil)
	if smsl != nil {
		isPackage = pytypes.True
	}
	spec := NewModuleSpec(fullname, loader, pytypes.String(virtualPath), nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = pytypes.NewListFromStrings(smsl)
	}
	spec.SetFileattr = true
	return spec
}

// fileFinderFindSpec is the Python-visible FileFinder.find_spec method.
func fileFinderFindSpec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	finder, ok := self.(*FileFinder)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "descriptor 'find_spec' for 'FileFinder' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	var fullname pytypes.Object
	var target pytypes.Object = pytypes.None
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|O:find_spec",
		[]string{"fullname", "target"}, &fullname, &target)
	if err != nil {
		return nil, err
	}
	spec, err := finder.findSpecFor(string(fullname.(pytypes.String)), target)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		return pytypes.None, nil
	}
	return spec, nil
}

// fileFinderInvalidateCaches is the Python-visible FileFinder.invalidate_caches.
func fileFinderInvalidateCaches(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	finder, ok := self.(*FileFinder)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "descriptor 'invalidate_caches' for 'FileFinder' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "invalidate_caches() takes no arguments (%d given)", len(args))
	}
	finder.invalidateCaches()
	return pytypes.None, nil
}

// fileFinderPathHookMethod is the Python-visible FileFinder.path_hook.
//
// CPython's classmethod takes *loader_details and returns a closure;
// gpython's FileFinder only supports the default source and sourceless
// loaders, so the arguments are accepted and ignored.
func fileFinderPathHookMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "path_hook() takes no keyword arguments")
	}
	return &fileFinderPathHook{}, nil
}

// fileFinderPathHook is the callable stored in sys.path_hooks.
type fileFinderPathHook struct{}

// pytypes.Type of this object.
func (h *fileFinderPathHook) Type() *pytypes.Type {
	return pathHookType
}

// M__repr__ matches the shape of CPython's closure repr.
func (h *fileFinderPathHook) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf("<function FileFinder.path_hook.<locals>.path_hook_for_FileFinder at %p>", h)), nil
}

// M__call__ implements the path hook: a directory returns a FileFinder,
// anything else raises pytypes.ImportError('only directories are supported').
//
// A path equal to or beneath a registered embedded mount is accepted when
// the corresponding directory exists in the mounted fs.FS, returning an
// FS-backed FileFinder for the same virtual path. The marker
// python.EmbeddedLibMarker ("...") is accepted as an alias for the mount at
// python.EmbeddedLibPath; the finder reports the canonical mount path, so a module
// loaded through the marker keeps /lib/python3.15/... as __file__.
func (h *fileFinderPathHook) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "path_hook_for_FileFinder() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "path_hook_for_FileFinder() takes exactly 1 argument (%d given)", len(args))
	}
	pathObj, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "path must be str, not %s", args[0].Type().Name)
	}
	entryPath := string(pathObj)
	lookupPath := entryPath
	if entryPath == python.EmbeddedLibMarker && python.EmbeddedPathMounted(python.EmbeddedLibPath) {
		// The marker names the internal embedded standard library; the
		// finder and the module origins keep the canonical mount path.
		lookupPath = python.EmbeddedLibPath
	}
	if fsys, mountRoot, rel, found := python.LookupEmbeddedMount(lookupPath); found {
		if info, err := fs.Stat(fsys, rel); err == nil && info.IsDir() {
			return newEmbeddedFileFinder(python.CleanVirtualPath(lookupPath), fsys, mountRoot, rel), nil
		}
		e := pytypes.ExceptionNewf(pytypes.ImportError, "only directories are supported")
		e.Dict.Set("path", pytypes.String(entryPath))
		return nil, e
	}
	info, err := os.Stat(entryPath)
	if err != nil || !info.IsDir() {
		e := pytypes.ExceptionNewf(pytypes.ImportError, "only directories are supported")
		e.Dict.Set("path", pytypes.String(entryPath))
		return nil, e
	}
	return NewFileFinder(entryPath), nil
}
