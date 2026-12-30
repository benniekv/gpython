// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package python

import (
	"os"
	"path/filepath"
)

type CompileMode string

const (
	ExecMode   CompileMode = "exec"   // Compile a module
	EvalMode   CompileMode = "eval"   // Compile an expression
	SingleMode CompileMode = "single" // Compile a single (interactive) statement
)

// Context is a gpython environment instance container, providing a high-level mechanism
// for multiple python interpreters to run concurrently without restriction.
//
// Context instances maintain completely independent environments, namely the modules that
// have been imported and their state.  Modules imported into a Context are instanced
// from a parent ModuleImpl.  For example, since Contexts each have their
// own sys module instance, each can set sys.path differently and independently.
//
// If you access a Context from multiple groutines, you are responsible that access is not concurrent,
// with the exception of Close() and Done().
//
// See examples/multi-context and examples/embedding.
type Context interface {

	// Resolves then compiles (if applicable) the given file system pathname into a py.Code ready to be executed.
	ResolveAndCompile(pathname string, opts CompileOpts) (CompileOut, error)

	// Creates a new py.Module instance and initializes ModuleImpl's code in the new module (if applicable).
	ModuleInit(impl *ModuleImpl) (*Module, error)

	// RunCode is a lower-level invocation to execute the given py.Code.
	// Blocks until execution is complete.
	RunCode(code *Code, globals, locals StringDict, closure Tuple) (result Object, err error)

	// Returns the named module for this context (or an error if not found)
	GetModule(moduleName string) (*Module, error)

	// Gereric access to this context's modules / state.
	Store() *ModuleStore

	// Close signals this context is about to go out of scope and any internal resources should be released.
	// Code execution on a py.Context that has been closed will result in an error.
	Close() error

	// Done returns a signal that can be used to detect when this Context has fully closed / completed.
	// If Close() is called while execution in progress, Done() will not signal until execution is complete.
	Done() <-chan struct{}
}

// CompileOpts specifies options for high-level compilation.
type CompileOpts struct {
	UseSysPaths bool   // If set, sys.path will be used to resolve relative pathnames
	CurDir      string // If non-empty, this is the path of the current working directory.  If empty, os.Getwd() is used.
}

// CompileOut the output of high-level compilation -- e.g. ResolveAndCompile()
type CompileOut struct {
	SrcPathname string // Resolved pathname the .py file that was compiled (if applicable)
	PycPathname string // Pathname of the .pyc file read and/or written (if applicable)
	FileDesc    string // Pathname to be used for a a module's "__file__" attrib
	Code        *Code  // Read/Output code object ready for execution
}

// CarriedLibEnv is the environment variable that overrides the discovered
// carried CPython Lib directory used for sys.path. Its value is the path of
// the Lib directory itself (the directory holding MANIFEST.md), not of a
// parent checkout. When the variable is set but names no directory, no
// carried Lib directory is added; discovery is not retried.
const CarriedLibEnv = "GPYTHON_LIB"

// EmbeddedLibPath is the virtual sys.path entry that names a filesystem
// mount registered with RegisterEmbeddedPath for the carried Lib tree. The
// root package's LibFS is mounted here by cmd/gpython through fs.Sub, so
// /lib/python3.15/argparse.py maps to argparse.py inside the embedded tree.
// It reuses the virtual prefix internal/importlib already reports for the
// carried importlib sources.
const EmbeddedLibPath = "/lib/python3.15"

// EmbeddedLibMarker is the sys.path entry that names the internal embedded
// standard library. When a mount is registered at EmbeddedLibPath,
// DefaultContextOpts puts this marker first on sys.path instead of the
// virtual mount path. The embedded file finder resolves the marker to the
// mount at EmbeddedLibPath, and a module loaded through it keeps
// EmbeddedLibPath as __file__ and __spec__.origin (for example
// /lib/python3.15/colorsys.py). The literal is the three dots CPython uses
// to mean "the rest of the path" only as a marker here; it is not an
// environment variable entry and there is no GPYTHONPATH.
const EmbeddedLibMarker = "..."

// PythonPathEnv is the standard environment variable that adds directories
// to sys.path, split with os.PathListSeparator (filepath.SplitList).
const PythonPathEnv = "PYTHONPATH"

// DefaultCoreSysPaths specify default search paths for module sys
// This can be changed during runtime and plays nice with others using DefaultContextOpts()
var DefaultCoreSysPaths = []string{
	".",
	"lib",
}

// DefaultAuxSysPaths are secondary default search paths for module sys.
// This can be changed during runtime and plays nice with others using DefaultContextOpts()
//
// CPython 3.15 computes these from its install prefix and site.py; gpython
// embeds into Go applications, so the defaults are fixed. Deviation from
// CPython 3.15: they name the 3.15 library layout rather than the old
// hard-coded 3.4 paths. The context processes .pth files only for entries
// that exist and are named site-packages or dist-packages; a missing
// directory in sys.path is harmless.
var DefaultAuxSysPaths = []string{
	"/usr/lib/python3.15",
	"/usr/local/lib/python3.15/dist-packages",
	"/usr/lib/python3/dist-packages",
}

// FindCarriedLib returns the absolute path of the carried CPython Lib tree
// for this process, or "" when none is found. It never assumes a fixed user
// home path; every candidate is derived from the environment, the executable
// or the working directory.
//
// Resolution order:
//  1. GPYTHON_LIB, when set: it must name the Lib directory itself. If it
//     names no directory the result is "", without further discovery.
//  2. A development checkout relative to the executable (and its symlink
//     target): walking up from the executable's directory, the first
//     directory holding both go.mod and Lib/MANIFEST.md contributes its
//     Lib subdirectory.
//  3. An installed layout relative to the executable: the prefix's
//     lib/python3.15 directory (executable in <prefix>/bin), when it exists.
//  4. A development checkout relative to the current working directory, by
//     the same go.mod + Lib/MANIFEST.md marker rule as step 2.
//
// The returned path is absolute and cleaned. Each check only calls os.Stat
// and os.Getwd/os.Executable, so the cost is a few metadata reads; the
// development walk stops at the first marked root or the filesystem root.
func FindCarriedLib() string {
	if env := os.Getenv(CarriedLibEnv); env != "" {
		if dir, ok := dirPath(env); ok {
			return dir
		}
		return ""
	}
	exeDirs := executableDirs()
	for _, dir := range exeDirs {
		if lib := devLibFromDir(dir); lib != "" {
			return lib
		}
	}
	for _, dir := range exeDirs {
		if lib := installedLibDir(dir); lib != "" {
			return lib
		}
	}
	if cwd, err := os.Getwd(); err == nil {
		if lib := devLibFromDir(cwd); lib != "" {
			return lib
		}
	}
	return ""
}

// dirPath returns path as an absolute cleaned path when it names an existing
// directory, and ("", false) otherwise.
func dirPath(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path), true
	}
	return abs, true
}

// executableDirs returns the directories that may hold the running
// executable: the path reported by os.Executable and, when different, its
// symlink target. An installed gpython is often reached through a symlink in
// bin/, so both directories are candidates.
func executableDirs() []string {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return nil
	}
	return executableDirsFor(exe)
}

// executableDirsFor returns the directory of exe and, when exe is a symlink
// whose target lives elsewhere, the target's directory as a second candidate.
func executableDirsFor(exe string) []string {
	dirs := []string{filepath.Dir(exe)}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != exe {
		dir := filepath.Dir(resolved)
		if dir != dirs[0] {
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// devLibFromDir walks up from start looking for a directory that holds both
// go.mod and Lib/MANIFEST.md (the layout of a gpython development checkout)
// and returns its Lib directory as an absolute path, or "".
func devLibFromDir(start string) string {
	dir, err := filepath.Abs(start)
	if err != nil {
		dir = filepath.Clean(start)
	}
	for {
		if hasGoMod(dir) && isRegular(dir, filepath.Join("Lib", "MANIFEST.md")) {
			lib := filepath.Join(dir, "Lib")
			if info, err := os.Stat(lib); err == nil && info.IsDir() {
				return lib
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// hasGoMod reports whether dir holds a go.mod file.
func hasGoMod(dir string) bool {
	return isRegular(dir, "go.mod")
}

// isRegular reports whether dir/relative is an existing non-directory file.
func isRegular(dir, relative string) bool {
	info, err := os.Stat(filepath.Join(dir, relative))
	return err == nil && !info.IsDir()
}

// installedLibDir returns <exeDir>/../lib/python3.15 when it is an existing
// directory, or "". That is the library layout installed under a prefix
// whose binary lives in <prefix>/bin.
func installedLibDir(exeDir string) string {
	candidate := filepath.Join(exeDir, "..", "lib", "python3.15")
	if dir, ok := dirPath(candidate); ok {
		return dir
	}
	return ""
}

// pythonPathEntries returns the non-empty entries of PYTHONPATH in order.
func pythonPathEntries() []string {
	raw := os.Getenv(PythonPathEnv)
	if raw == "" {
		return nil
	}
	var entries []string
	for _, entry := range filepath.SplitList(raw) {
		if entry == "" {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

// appendUniquePath appends entry to paths unless entry is empty or already
// present, returning the new slice.
func appendUniquePath(paths []string, entry string) []string {
	if entry == "" {
		return paths
	}
	for _, existing := range paths {
		if existing == entry {
			return paths
		}
	}
	return append(paths, entry)
}

// UserSitePackages returns the user site-packages directory for the
// running OS, ~/.local/lib/python3.15/site-packages on POSIX, or "" when
// it cannot be determined.
func UserSitePackages() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".local", "lib", "python3.15", "site-packages")
}

// ContextOpts specifies fundamental environment and input settings for creating a new py.Context
type ContextOpts struct {
	SysArgs  []string // sys.argv initializer
	SysPaths []string // sys.path initializer
}

var (
	// DefaultContextOpts should be the default opts created for py.NewContext.
	// Calling this ensure that you future proof you code for suggested/default settings.
	//
	// sys.path is built in this order:
	//  1. EmbeddedLibMarker ("...") when a filesystem mount is registered at
	//     EmbeddedLibPath with RegisterEmbeddedPath. The internal embedded
	//     standard library is the first entry on the path; the marker
	//     resolves to the mount, so the embedded tree wins over a checkout's
	//     Lib/, PYTHONPATH and a host installation.
	//  2. DefaultCoreSysPaths (".", "lib"); sys.path stays "." at the core
	//     entry for the embedded/REPL default and the script driver replaces
	//     that entry with the absolute script directory.
	//  3. Non-empty PYTHONPATH entries, in the order given. There is no
	//     GPYTHONPATH variable.
	//  4. The carried Lib directory returned by FindCarriedLib when found
	//     (GPYTHON_LIB, a development checkout's Lib/, or the installed
	//     prefix's lib/python3.15), except when the embedded mount is
	//     registered and GPYTHON_LIB is unset: the mount already supplies
	//     that carried tree, so the on-disk copy is not put on the module
	//     path a second time. GPYTHON_LIB stays authoritative and is added
	//     as given. Without a mount (embedless host, go test binary) the
	//     discovered directory is added as before, so it precedes
	//     DefaultAuxSysPaths and the carried v3.15.2 tree wins over a host
	//     /usr/lib/python3.15.
	//  5. DefaultAuxSysPaths.
	//  6. The user site-packages directory when it exists, matching CPython
	//     3.15's site.py (which adds ~/.local/lib/python3.15/site-packages).
	//
	// Duplicate entries are skipped, so the embedded marker appears at most
	// once even when PYTHONPATH or DefaultCoreSysPaths names "...". The
	// embedded marker and the carried Lib directory are included only when
	// present; a missing DefaultAuxSysPaths entry is harmless.
	DefaultContextOpts = func() ContextOpts {
		var opts ContextOpts
		mountRegistered := embeddedPathMounted(EmbeddedLibPath)
		if mountRegistered {
			opts.SysPaths = appendUniquePath(opts.SysPaths, EmbeddedLibMarker)
		}
		for _, entry := range DefaultCoreSysPaths {
			opts.SysPaths = appendUniquePath(opts.SysPaths, entry)
		}
		for _, entry := range pythonPathEntries() {
			opts.SysPaths = appendUniquePath(opts.SysPaths, entry)
		}
		if libDir := FindCarriedLib(); libDir != "" && (!mountRegistered || os.Getenv(CarriedLibEnv) != "") {
			opts.SysPaths = appendUniquePath(opts.SysPaths, libDir)
		}
		for _, entry := range DefaultAuxSysPaths {
			opts.SysPaths = appendUniquePath(opts.SysPaths, entry)
		}
		if userSite := UserSitePackages(); userSite != "" {
			if info, err := os.Stat(userSite); err == nil && info.IsDir() {
				opts.SysPaths = appendUniquePath(opts.SysPaths, userSite)
			}
		}
		return opts
	}

	// DefaultContextOptsForScript returns the context options for running
	// script as the main program: sys.path[0] is the script's directory,
	// made absolute, as CPython 3.15 does for `python script.py` (measured
	// with python3.15 3.15.3: both `python sub/pp.py` and
	// `python pp.py` put the absolute directory of the script in
	// sys.path[0]). The core "." entry is dropped as before; the embedded
	// marker, the carried Lib and the other default entries follow, so
	// script mode yields [scriptDir, "...", "lib", ...] when a mount is
	// registered and [scriptDir, "lib", ...] otherwise.
	DefaultContextOptsForScript = func(script string) ContextOpts {
		opts := DefaultContextOpts()
		dir, err := filepath.Abs(filepath.Dir(script))
		if err != nil {
			dir = filepath.Dir(script)
		}
		paths := make([]string, 0, len(opts.SysPaths)+1)
		paths = append(paths, dir)
		dropped := false
		for _, entry := range opts.SysPaths {
			if !dropped && entry == "." {
				dropped = true
				continue
			}
			paths = appendUniquePath(paths, entry)
		}
		opts.SysPaths = paths
		return opts
	}

	// NewContext is a high-level call to create a new gpython interpreter context.
	// See type Context interface.
	NewContext func(opts ContextOpts) Context

	// Compiles a python buffer into a py.Code object.
	// Returns a py.Code object or otherwise an error.
	Compile func(src, srcDesc string, mode CompileMode, flags int, dont_inherit bool) (*Code, error)

	// InputHook is an optional function that can be set to provide a custom input
	// mechanism for the input() builtin. If nil, input() reads from sys.stdin.
	// This is used by the REPL to integrate with the liner library.
	InputHook func(prompt string) (string, error)
)

// RunFile resolves the given pathname, compiles as needed, executes the code in the given module, and returns the Module to indicate success.
//
// See RunCode() for description of inModule.
func RunFile(ctx Context, pathname string, opts CompileOpts, inModule interface{}) (*Module, error) {
	out, err := ctx.ResolveAndCompile(pathname, opts)
	if err != nil {
		return nil, err
	}

	return RunCode(ctx, out.Code, out.FileDesc, inModule)
}

// RunSrc compiles the given python buffer and executes it within the given module and returns the Module to indicate success.
//
// See RunCode() for description of inModule.
func RunSrc(ctx Context, pySrc string, pySrcDesc string, inModule interface{}) (*Module, error) {
	if pySrcDesc == "" {
		pySrcDesc = "<run>"
	}
	code, err := Compile(pySrc+"\n", pySrcDesc, SingleMode, 0, true)
	if err != nil {
		return nil, err
	}

	return RunCode(ctx, code, pySrcDesc, inModule)
}

// RunCode executes the given code object within the given module and returns the Module to indicate success.
//
// If inModule is a *Module, then the code is run in that module.
//
// If inModule is nil, the code is run in a new __main__ module (and the new Module is returned).
//
// If inModule is a string, the code is run in a new module with the given name (and the new Module is returned).
func RunCode(ctx Context, code *Code, codeDesc string, inModule interface{}) (*Module, error) {
	var (
		module     *Module
		moduleName string
		err        error
	)

	createNew := false
	switch mod := inModule.(type) {

	case string:
		moduleName = mod
		createNew = true
	case nil:
		createNew = true
	case *Module:
		_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
		module = mod
	default:
		err = ExceptionNewf(TypeError, "unsupported module type: %v", inModule)
	}

	if err == nil && createNew {
		moduleImpl := ModuleImpl{
			Info: ModuleInfo{
				Name:     moduleName,
				FileDesc: codeDesc,
			},
			Code: code,
		}
		module, err = ctx.ModuleInit(&moduleImpl)
	}

	if err != nil {
		return nil, err
	}

	return module, nil
}
