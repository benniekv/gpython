// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// .pth processing and the embedded FS-backed FileFinder constructor.
package importbootstrap

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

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
func AddSiteDir(ctx pytypes.Context, siteDir string) error {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return pytypes.ExceptionNewf(pytypes.ImportError, "%s", "sys module not imported")
	}
	absDir, err := filepath.Abs(siteDir)
	if err != nil {
		absDir = siteDir
	}
	pathObj, ok := sysMod.Globals.Get("path")
	if !ok {
		pathObj = pytypes.NewList()
		sysMod.Globals.Set("path", pathObj)
	}
	sysPath, ok := pathObj.(*pytypes.List)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError, "sys.path must be a list")
	}
	if !listContainsString(sysPath, absDir) {
		sysPath.Append(pytypes.String(absDir))
	}
	entries, err := os.ReadDir(absDir)
	if err != nil {
		if os.IsNotExist(err) {
			// A site directory that does not exist has nothing to process.
			return nil
		}
		return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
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
func processPthFile(ctx pytypes.Context, sysMod *pytypes.Module, sysPath *pytypes.List, siteDir, pthPath string) error {
	data, err := os.ReadFile(pthPath)
	if err != nil {
		return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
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
			sysPath.Append(pytypes.String(path))
		}
	}
	return nil
}

// runPthImport executes the rest of an "import ..." .pth line.
func runPthImport(ctx pytypes.Context, sysMod *pytypes.Module, line string) {
	if python.Compile == nil {
		return
	}
	code, err := python.Compile(line, "<pth>", pytypes.ExecMode, 0, true)
	if err != nil {
		return
	}
	// site.py exec()s the line with its own module dictionary; a fresh
	// dictionary with __name__ gives the same observable effect and keeps
	// imported names out of sys.
	globals := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "__name__", Value: pytypes.String("__pth__")})
	_, _ = ctx.RunCode(code, globals, globals, nil)
}

// listContainsString reports whether list holds a pytypes.String equal to s.
func listContainsString(list *pytypes.List, s string) bool {
	for _, item := range list.Items {
		if str, ok := item.(pytypes.String); ok && string(str) == s {
			return true
		}
	}
	return false
}

// init installs the Python-visible methods of the importer classes, the
// FileFinder and the SourceFileLoader type.
func init() {
	BuiltinImporter.Dict.Set("find_spec", pytypes.MustNewMethod("find_spec", builtinImporterFindSpec, 0,
		"Return a spec for a built-in module, or None."))
	FrozenImporter.Dict.Set("find_spec", pytypes.MustNewMethod("find_spec", frozenImporterFindSpec, 0,
		"Return a spec for a frozen module, or None."))

	FileFinderType.Dict.Set("find_spec", pytypes.MustNewMethod("find_spec", fileFinderFindSpec, 0,
		"Try to find a spec for the specified module in this directory."))
	FileFinderType.Dict.Set("invalidate_caches", pytypes.MustNewMethod("invalidate_caches", fileFinderInvalidateCaches, 0,
		"Invalidate the directory mtime."))
	FileFinderType.Dict.Set("path_hook", pytypes.MustNewMethod("path_hook", fileFinderPathHookMethod, 0,
		"Return a path hook for FileFinder."))

	SourceFileLoaderType.Dict.Set("get_filename", pytypes.MustNewMethod("get_filename", sourceLoaderGetFilename, 0,
		"Return the file path for the loader."))
	SourceFileLoaderType.Dict.Set("get_source", pytypes.MustNewMethod("get_source", sourceLoaderGetSource, 0,
		"Return the source text of the module."))
	SourceFileLoaderType.Dict.Set("get_data", pytypes.MustNewMethod("get_data", sourceLoaderGetData, 0,
		"Return the raw bytes stored at path."))
	SourceFileLoaderType.Dict.Set("is_package", pytypes.MustNewMethod("is_package", sourceLoaderIsPackage, 0,
		"Return True when the module is a package."))
	SourcelessFileLoaderType.Dict.Set("get_filename", pytypes.MustNewMethod("get_filename", sourcelessLoaderGetFilename, 0,
		"Return the file path for the loader."))
	SourcelessFileLoaderType.Dict.Set("is_package", pytypes.MustNewMethod("is_package", sourcelessLoaderIsPackage, 0,
		"Return True when the module is a package."))
}

// newEmbeddedFileFinder builds a FileFinder backed by fsys for the virtual
// directory virtualPath, whose path inside the mount is rel ("." for the
// root) and whose virtual mount root is mountRoot.
func newEmbeddedFileFinder(virtualPath string, fsys fs.FS, mountRoot, rel string) *FileFinder {
	return &FileFinder{
		Path:      virtualPath,
		pathMtime: -2,
		fsys:      fsys,
		fsPath:    rel,
		fsRoot:    mountRoot,
	}
}
