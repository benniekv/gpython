// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

// moduleFile is one Python source file collected by the import-closure walk.
type moduleFile struct {
	// Module is the dotted module name; the entry script is "__main__".
	Module string
	// Root is "app" or "lib", the staging directory the file belongs to.
	Root string
	// Rel is the slash-separated path under Root.
	Rel string
	// Origin is the source path used in diagnostics: a disk path or a
	// virtual path under /lib/python3.15.
	Origin string
	// Data is the exact source file content.
	Data []byte
}

// excludedModule is one module the walk did not collect and why.
type excludedModule struct {
	// Module is the dotted module name that was skipped.
	Module string
	// Reason explains why the module was not collected.
	Reason string
}

// closure is the result of walking a script's static import graph.
type closure struct {
	// Entry is the absolute path of the entry script.
	Entry string
	// EntryRel is the slash path of the entry script inside app/.
	EntryRel string
	// AppFiles are the application files, sorted by Rel.
	AppFiles []moduleFile
	// LibFiles are the carried Lib files, sorted by Rel.
	LibFiles []moduleFile
	// Excluded records modules skipped by -x or the Lib/test rule.
	Excluded []excludedModule
	// Unresolved records optional or carried-Lib imports that did not
	// resolve to a file and were recorded instead of rejected.
	Unresolved []string
	// Warnings records constructs such as dynamic imports that the walk
	// cannot follow statically.
	Warnings []string
}

// walkOptions configures one import-closure walk.
type walkOptions struct {
	// Script is the entry script path.
	Script string
	// ExtraModules are modules to include regardless of static imports.
	ExtraModules []string
	// Exclude are module names (or package prefixes) not to collect.
	Exclude []string
	// LibDir is the on-disk carried Lib directory; when empty LibFS is used.
	LibDir string
	// LibFS is an embedded filesystem rooted at Lib/ (with paths such as
	// colorsys.py) used when LibDir is empty.
	LibFS fs.FS
}

// sourceTree is one tree of Python source files that resolves dotted names.
type sourceTree struct {
	// name is the staging root, "app" or "lib".
	name string
	// dir is the absolute disk root; empty when fsys is used.
	dir string
	// fsys is the embedded filesystem root when dir is empty.
	fsys fs.FS
	// prefix is the virtual path prefix used in diagnostics for an fs.FS.
	prefix string
	// carried marks the carried Lib tree, where test/ is never collected.
	carried bool
}

// newDiskTree builds a sourceTree rooted at an on-disk directory.
func newDiskTree(name, dir, prefix string, carried bool) *sourceTree {
	return &sourceTree{name: name, dir: dir, prefix: prefix, carried: carried}
}

// newFSTree builds a sourceTree rooted at an embedded filesystem.
func newFSTree(name string, fsys fs.FS, prefix string, carried bool) *sourceTree {
	return &sourceTree{name: name, fsys: fsys, prefix: prefix, carried: carried}
}

// location identifies one resolved Python source file.
type location struct {
	tree      *sourceTree
	rel       string
	isPackage bool
}

// origin returns the path used for this file in diagnostics.
func (loc location) origin() string {
	if loc.tree.fsys != nil {
		if loc.tree.prefix != "" {
			return loc.tree.prefix + "/" + loc.rel
		}
		return loc.rel
	}
	return filepath.Join(loc.tree.dir, filepath.FromSlash(loc.rel))
}

// read returns the file content from the tree.
func (loc location) read() ([]byte, error) {
	if loc.tree.fsys != nil {
		return fs.ReadFile(loc.tree.fsys, loc.rel)
	}
	return os.ReadFile(loc.origin())
}

// existsFile reports whether rel names a regular file in the tree.
func (t *sourceTree) existsFile(rel string) bool {
	if t.fsys != nil {
		info, err := fs.Stat(t.fsys, rel)
		return err == nil && !info.IsDir()
	}
	info, err := os.Stat(filepath.Join(t.dir, filepath.FromSlash(rel)))
	return err == nil && !info.IsDir()
}

// validModuleName reports whether name is a dotted module name whose
// segments cannot escape a source tree.
func validModuleName(name string) bool {
	if name == "" {
		return false
	}
	for _, part := range strings.Split(name, ".") {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, `/\`) {
			return false
		}
	}
	return true
}

// lookup resolves a dotted module name inside the tree. A package directory
// with __init__.py wins over a plain .py file, matching FileFinder order.
func (t *sourceTree) lookup(name string) (location, bool) {
	if !validModuleName(name) {
		return location{}, false
	}
	slash := strings.ReplaceAll(name, ".", "/")
	pkgRel := slash + "/__init__.py"
	if t.existsFile(pkgRel) {
		return location{tree: t, rel: pkgRel, isPackage: true}, true
	}
	modRel := slash + ".py"
	if t.existsFile(modRel) {
		return location{tree: t, rel: modRel}, true
	}
	return location{}, false
}

// isCarriedTestRel reports whether rel is inside the carried Lib/test tree.
// Lib/test is carried in the repository but is never frozen into a binary.
func isCarriedTestRel(rel string) bool {
	return rel == "test.py" || strings.HasPrefix(rel, "test/")
}

// resolveStatus is the outcome of resolving a module name.
type resolveStatus int

const (
	resolveUnknown resolveStatus = iota
	resolveFound
	resolveTestExcluded
)

// pendingModule is a collected file waiting to be parsed for its imports.
type pendingModule struct {
	name      string
	isPackage bool
	loc       location
	data      []byte
}

// walker holds the state of one closure walk.
type walker struct {
	app     *sourceTree
	lib     *sourceTree
	exclude []string
	closure *closure
	seen    map[string]bool
	queue   []pendingModule
	index   int

	recordedExcluded   map[string]bool
	recordedUnresolved map[string]bool
	recordedWarnings   map[string]bool
}

// isProvidedModule reports whether name is supplied by the gpython engine
// itself (a Go builtin, frozen or registered source module) rather than by a
// Python file. The generated binary imports the same engine packages, so the
// registry seen by cmd/freeze matches the registry at runtime.
func isProvidedModule(name string) bool {
	return pytypes.GetModuleImpl(name) != nil
}

// isExcludedByFlag reports whether name matches a -x flag or is a submodule
// of an excluded package.
func (w *walker) isExcludedByFlag(name string) bool {
	for _, ex := range w.exclude {
		if ex == "" {
			continue
		}
		if name == ex || strings.HasPrefix(name, ex+".") {
			return true
		}
	}
	return false
}

// addExcluded records an excluded module once.
func (w *walker) addExcluded(name, reason string) {
	key := name + "\x00" + reason
	if w.recordedExcluded[key] {
		return
	}
	w.recordedExcluded[key] = true
	w.closure.Excluded = append(w.closure.Excluded, excludedModule{Module: name, Reason: reason})
}

// addUnresolved records an optional or carried-Lib import that did not
// resolve to a file, once.
func (w *walker) addUnresolved(importer, name string) {
	entry := fmt.Sprintf("%s (from %s)", name, importer)
	if w.recordedUnresolved[entry] {
		return
	}
	w.recordedUnresolved[entry] = true
	w.closure.Unresolved = append(w.closure.Unresolved, entry)
}

// addWarning records a walk warning once.
func (w *walker) addWarning(msg string) {
	if w.recordedWarnings[msg] {
		return
	}
	w.recordedWarnings[msg] = true
	w.closure.Warnings = append(w.closure.Warnings, msg)
}

// resolve looks for name in the application tree first, then the carried
// Lib tree. The order matches sys.path at runtime.
func (w *walker) resolve(name string) (location, resolveStatus) {
	if loc, ok := w.app.lookup(name); ok {
		return loc, resolveFound
	}
	if loc, ok := w.lib.lookup(name); ok {
		if w.lib.carried && isCarriedTestRel(loc.rel) {
			return loc, resolveTestExcluded
		}
		return loc, resolveFound
	}
	return location{}, resolveUnknown
}

// addModule resolves name and queues any newly collected file and its parent
// packages. required is false for a from-import candidate that may name an
// attribute of the base package rather than a submodule.
func (w *walker) addModule(importer, importerRoot, name string, required, guarded bool) error {
	if name == "" {
		return nil
	}
	if w.isExcludedByFlag(name) {
		w.addExcluded(name, "excluded by -x")
		return nil
	}
	if isProvidedModule(name) {
		return nil
	}
	loc, status := w.resolve(name)
	switch status {
	case resolveTestExcluded:
		w.addExcluded(name, "Lib/test is never frozen")
		return nil
	case resolveUnknown:
		if !required {
			return nil
		}
		if guarded || importerRoot == "lib" {
			w.addUnresolved(importer, name)
			return nil
		}
		return fmt.Errorf("cannot resolve module %q imported from %s", name, importer)
	case resolveFound:
		return w.addResolved(name, loc)
	default:
		return nil
	}
}

// addResolved collects the leaf module and every parent package that exists
// as a source file.
func (w *walker) addResolved(name string, loc location) error {
	parts := strings.Split(name, ".")
	for i := 1; i < len(parts); i++ {
		prefix := strings.Join(parts[:i], ".")
		if w.isExcludedByFlag(prefix) || isProvidedModule(prefix) {
			continue
		}
		ploc, status := w.resolve(prefix)
		switch status {
		case resolveFound:
			if !ploc.isPackage {
				return fmt.Errorf("cannot import %q: %q is not a package", name, prefix)
			}
			if err := w.collectFile(prefix, ploc, true); err != nil {
				return err
			}
		case resolveTestExcluded:
			w.addExcluded(prefix, "Lib/test is never frozen")
		case resolveUnknown:
			// A namespace package directory has no source file of its own.
		}
	}
	return w.collectFile(name, loc, loc.isPackage)
}

// collectFile reads and queues a source file once, keyed by staging path.
func (w *walker) collectFile(name string, loc location, isPackage bool) error {
	key := loc.tree.name + "\x00" + loc.rel
	if w.seen[key] {
		return nil
	}
	data, err := loc.read()
	if err != nil {
		return fmt.Errorf("read %s: %w", loc.origin(), err)
	}
	w.seen[key] = true
	file := moduleFile{
		Module: name,
		Root:   loc.tree.name,
		Rel:    loc.rel,
		Origin: loc.origin(),
		Data:   data,
	}
	if loc.tree.name == "app" {
		w.closure.AppFiles = append(w.closure.AppFiles, file)
	} else {
		w.closure.LibFiles = append(w.closure.LibFiles, file)
	}
	w.queue = append(w.queue, pendingModule{
		name:      name,
		isPackage: isPackage,
		loc:       loc,
		data:      data,
	})
	return nil
}

// relativeBase resolves a relative import's base package from the importing
// module's dotted name and package status.
func relativeBase(moduleName string, isPackage bool, level int) (string, error) {
	if level <= 0 {
		return moduleName, nil
	}
	if moduleName == "__main__" || moduleName == "" {
		return "", fmt.Errorf("attempted relative import with no known parent package")
	}
	pkg := moduleName
	if !isPackage {
		if dot := strings.LastIndexByte(pkg, '.'); dot >= 0 {
			pkg = pkg[:dot]
		} else {
			pkg = ""
		}
	}
	if pkg == "" {
		return "", fmt.Errorf("attempted relative import with no known parent package")
	}
	parts := strings.Split(pkg, ".")
	if level > len(parts) {
		return "", fmt.Errorf("attempted relative import beyond top-level package")
	}
	return strings.Join(parts[:len(parts)-level+1], "."), nil
}

// catchesImportError reports whether an except handler catches a missing
// module error, making the imports in its try body optional.
func catchesImportError(h *ast.ExceptHandler) bool {
	if h == nil {
		return false
	}
	if h.ExprType == nil {
		return true // bare except
	}
	return catchesImportErrorExpr(h.ExprType)
}

// isImportErrorName reports whether name is one of the exception names that
// a guarded optional import commonly catches.
func isImportErrorName(name string) bool {
	switch name {
	case "ImportError", "ModuleNotFoundError", "Exception", "BaseException":
		return true
	}
	return false
}

// catchesImportErrorExpr reports whether expr names or contains a caught
// import-error exception class.
func catchesImportErrorExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Name:
		return isImportErrorName(string(e.Id))
	case *ast.Attribute:
		return isImportErrorName(string(e.Attr))
	case *ast.Tuple:
		for _, elt := range e.Elts {
			if catchesImportErrorExpr(elt) {
				return true
			}
		}
	}
	return false
}

// guardedImportNodes returns the Import and ImportFrom nodes inside a try
// body whose handlers catch ImportError (or a broader exception).
func guardedImportNodes(mod ast.Mod) map[ast.Ast]bool {
	guarded := make(map[ast.Ast]bool)
	ast.Walk(mod, func(n ast.Ast) bool {
		tr, ok := n.(*ast.Try)
		if !ok {
			return true
		}
		catches := false
		for _, h := range tr.Handlers {
			if catchesImportError(h) {
				catches = true
				break
			}
		}
		if !catches {
			return true
		}
		for _, stmt := range tr.Body {
			ast.Walk(stmt, func(inner ast.Ast) bool {
				switch inner.(type) {
				case *ast.Import, *ast.ImportFrom:
					guarded[inner] = true
				}
				return true
			})
		}
		return true
	})
	return guarded
}

// dynamicImportWarning returns a warning for a call to __import__ or
// import_module with a string-literal first argument.
func dynamicImportWarning(node *ast.Call, p pendingModule) (string, bool) {
	switch fn := node.Func.(type) {
	case *ast.Name:
		if string(fn.Id) != "__import__" {
			return "", false
		}
	case *ast.Attribute:
		if string(fn.Attr) != "import_module" {
			return "", false
		}
	default:
		return "", false
	}
	if len(node.Args) == 0 {
		return "", false
	}
	str, ok := node.Args[0].(*ast.Str)
	if !ok {
		return "", false
	}
	target := string(str.S)
	return fmt.Sprintf("dynamic import of %q in %s at line %d; add -m %s if it is needed at runtime",
		target, p.loc.origin(), node.GetLineno(), target), true
}

// handleImportFrom resolves one from ... import statement.
func (w *walker) handleImportFrom(p pendingModule, node *ast.ImportFrom, guarded bool) error {
	target := string(node.Module)
	if node.Level > 0 {
		base, err := relativeBase(p.name, p.isPackage, node.Level)
		if err != nil {
			return fmt.Errorf("%s: %w", p.loc.origin(), err)
		}
		if target == "" {
			target = base
		} else {
			target = base + "." + target
		}
	}
	if target == "" {
		return fmt.Errorf("%s: empty import target", p.loc.origin())
	}
	if err := w.addModule(p.loc.origin(), p.loc.tree.name, target, true, guarded); err != nil {
		return err
	}
	for _, alias := range node.Names {
		name := string(alias.Name)
		if name == "" || name == "*" {
			continue
		}
		if err := w.addModule(p.loc.origin(), p.loc.tree.name, target+"."+name, false, guarded); err != nil {
			return err
		}
	}
	return nil
}

// walkModule parses one collected module and follows its static imports.
func (w *walker) walkModule(p pendingModule) error {
	mod, err := parser.Parse(bytes.NewReader(p.data), p.loc.origin(), pytypes.ExecMode)
	if err != nil {
		return fmt.Errorf("parse %s: %w", p.loc.origin(), err)
	}
	guarded := guardedImportNodes(mod)
	var walkErr error
	ast.Walk(mod, func(n ast.Ast) bool {
		if walkErr != nil {
			return false
		}
		switch node := n.(type) {
		case *ast.Import:
			for _, alias := range node.Names {
				if err := w.addModule(p.loc.origin(), p.loc.tree.name,
					string(alias.Name), true, guarded[node]); err != nil {
					walkErr = err
					return false
				}
			}
		case *ast.ImportFrom:
			if err := w.handleImportFrom(p, node, guarded[node]); err != nil {
				walkErr = err
				return false
			}
		case *ast.Call:
			if msg, ok := dynamicImportWarning(node, p); ok {
				w.addWarning(msg)
			}
		}
		return true
	})
	return walkErr
}

// finish sorts the closure's slices into a deterministic order.
func (w *walker) finish() {
	sort.Slice(w.closure.AppFiles, func(i, j int) bool {
		if w.closure.AppFiles[i].Rel != w.closure.AppFiles[j].Rel {
			return w.closure.AppFiles[i].Rel < w.closure.AppFiles[j].Rel
		}
		return w.closure.AppFiles[i].Module < w.closure.AppFiles[j].Module
	})
	sort.Slice(w.closure.LibFiles, func(i, j int) bool {
		if w.closure.LibFiles[i].Rel != w.closure.LibFiles[j].Rel {
			return w.closure.LibFiles[i].Rel < w.closure.LibFiles[j].Rel
		}
		return w.closure.LibFiles[i].Module < w.closure.LibFiles[j].Module
	})
	sort.Slice(w.closure.Excluded, func(i, j int) bool {
		if w.closure.Excluded[i].Module != w.closure.Excluded[j].Module {
			return w.closure.Excluded[i].Module < w.closure.Excluded[j].Module
		}
		return w.closure.Excluded[i].Reason < w.closure.Excluded[j].Reason
	})
	sort.Strings(w.closure.Unresolved)
	sort.Strings(w.closure.Warnings)
}

// walkClosure parses the entry script and follows every static import through
// the application directory and the carried Lib tree.
func walkClosure(opts walkOptions) (*closure, error) {
	scriptAbs, err := filepath.Abs(opts.Script)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(scriptAbs)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a script", scriptAbs)
	}
	app := newDiskTree("app", filepath.Dir(scriptAbs), "", false)
	var lib *sourceTree
	switch {
	case opts.LibDir != "":
		absLib, err := filepath.Abs(opts.LibDir)
		if err != nil {
			return nil, err
		}
		if libInfo, err := os.Stat(absLib); err != nil {
			return nil, fmt.Errorf("carried Lib directory %s: %w", absLib, err)
		} else if !libInfo.IsDir() {
			return nil, fmt.Errorf("carried Lib path %s is not a directory", absLib)
		}
		lib = newDiskTree("lib", absLib, "", true)
	case opts.LibFS != nil:
		lib = newFSTree("lib", opts.LibFS, python.EmbeddedLibPath, true)
	default:
		return nil, fmt.Errorf("no carried Lib tree: set LibDir or LibFS")
	}
	entryRel := filepath.ToSlash(filepath.Base(scriptAbs))
	c := &closure{Entry: scriptAbs, EntryRel: entryRel}
	w := &walker{
		app:                app,
		lib:                lib,
		exclude:            opts.Exclude,
		closure:            c,
		seen:               make(map[string]bool),
		recordedExcluded:   make(map[string]bool),
		recordedUnresolved: make(map[string]bool),
		recordedWarnings:   make(map[string]bool),
	}
	entryLoc := location{tree: app, rel: entryRel}
	if err := w.collectFile("__main__", entryLoc, false); err != nil {
		return nil, err
	}
	for _, extra := range opts.ExtraModules {
		extra = strings.TrimSpace(extra)
		if extra == "" {
			continue
		}
		if err := w.addModule("<command line>", "app", extra, true, false); err != nil {
			return nil, err
		}
	}
	for w.index < len(w.queue) {
		p := w.queue[w.index]
		w.index++
		if err := w.walkModule(p); err != nil {
			return nil, err
		}
	}
	w.finish()
	return c, nil
}
