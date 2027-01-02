// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package stdlib provides the bootstrap code to wire in all the stdlib
// (python) modules into a gpython context and VM.
package stdlib

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/marshal"
	"github.com/go-python/gpython/internal/vm"

	_ "github.com/go-python/gpython/internal/stdlib/abc"
	_ "github.com/go-python/gpython/internal/stdlib/annotationlib"
	_ "github.com/go-python/gpython/internal/stdlib/array"
	_ "github.com/go-python/gpython/internal/stdlib/atexit"
	_ "github.com/go-python/gpython/internal/stdlib/binascii"
	_ "github.com/go-python/gpython/internal/stdlib/bisect"
	_ "github.com/go-python/gpython/internal/stdlib/blake2"
	_ "github.com/go-python/gpython/internal/stdlib/builtin"
	_ "github.com/go-python/gpython/internal/stdlib/cmath"
	_ "github.com/go-python/gpython/internal/stdlib/codecs"
	_ "github.com/go-python/gpython/internal/stdlib/collections"
	_ "github.com/go-python/gpython/internal/stdlib/contextvars"
	_ "github.com/go-python/gpython/internal/stdlib/csv"
	_ "github.com/go-python/gpython/internal/stdlib/datetime"
	_ "github.com/go-python/gpython/internal/stdlib/decimal"
	_ "github.com/go-python/gpython/internal/stdlib/errno"
	_ "github.com/go-python/gpython/internal/stdlib/fcntl"
	_ "github.com/go-python/gpython/internal/stdlib/functools"
	_ "github.com/go-python/gpython/internal/stdlib/grp"
	_ "github.com/go-python/gpython/internal/stdlib/hashlib"
	_ "github.com/go-python/gpython/internal/stdlib/heapq"
	_ "github.com/go-python/gpython/internal/stdlib/hmac"
	_ "github.com/go-python/gpython/internal/stdlib/inspect"
	_ "github.com/go-python/gpython/internal/stdlib/itertools"
	_ "github.com/go-python/gpython/internal/stdlib/json"
	_ "github.com/go-python/gpython/internal/stdlib/locale"
	_ "github.com/go-python/gpython/internal/stdlib/math"
	_ "github.com/go-python/gpython/internal/stdlib/mathint"
	_ "github.com/go-python/gpython/internal/stdlib/md5"
	_ "github.com/go-python/gpython/internal/stdlib/mmap"
	_ "github.com/go-python/gpython/internal/stdlib/operator"
	_ "github.com/go-python/gpython/internal/stdlib/os"
	_ "github.com/go-python/gpython/internal/stdlib/posixsubprocess"
	_ "github.com/go-python/gpython/internal/stdlib/pwd"
	_ "github.com/go-python/gpython/internal/stdlib/random"
	_ "github.com/go-python/gpython/internal/stdlib/resource"
	_ "github.com/go-python/gpython/internal/stdlib/select"
	_ "github.com/go-python/gpython/internal/stdlib/sha1"
	_ "github.com/go-python/gpython/internal/stdlib/sha2"
	_ "github.com/go-python/gpython/internal/stdlib/sha3"
	_ "github.com/go-python/gpython/internal/stdlib/sre"
	_ "github.com/go-python/gpython/internal/stdlib/stat"
	_ "github.com/go-python/gpython/internal/stdlib/statistics"
	_ "github.com/go-python/gpython/internal/stdlib/stdio"
	_ "github.com/go-python/gpython/internal/stdlib/string"
	_ "github.com/go-python/gpython/internal/stdlib/struct"
	_ "github.com/go-python/gpython/internal/stdlib/sys"
	_ "github.com/go-python/gpython/internal/stdlib/sysconfig"
	_ "github.com/go-python/gpython/internal/stdlib/syslog"
	_ "github.com/go-python/gpython/internal/stdlib/termios"
	_ "github.com/go-python/gpython/internal/stdlib/thread"
	_ "github.com/go-python/gpython/internal/stdlib/time"
	_ "github.com/go-python/gpython/internal/stdlib/tokenize"
	_ "github.com/go-python/gpython/internal/stdlib/types"
	_ "github.com/go-python/gpython/internal/stdlib/typing"
	_ "github.com/go-python/gpython/internal/stdlib/unicodedata"
	_ "github.com/go-python/gpython/internal/stdlib/warnings"
	_ "github.com/go-python/gpython/internal/stdlib/weakref"
	_ "github.com/go-python/gpython/internal/stdlib/zoneinfo"

	// The Go bootstrap shims for _imp/_frozen_importlib, registered at
	// stdlib init.
	_ "github.com/go-python/gpython/internal/stdlib/frozenimportlib"
	_ "github.com/go-python/gpython/internal/stdlib/imp"

	// The frozen importlib bootstrap. It registers itself with
	// pytypes.RegisterModule in its init() and is not imported by any other
	// package, so without this blank import `import importlib` falls
	// through to the filesystem search and fails with FileNotFoundError.
	_ "github.com/go-python/gpython/internal/importlib"
)

func init() {
	// Assign the base-level pytypes.Context creation function while also preventing an import cycle.
	python.NewContext = NewContext
}

// context implements interface pytypes.Context
type context struct {
	store     *pytypes.ModuleStore
	opts      python.ContextOpts
	closeOnce sync.Once
	closing   bool
	closed    bool
	running   sync.WaitGroup
	done      chan struct{}
}

// NewContext creates a new gpython interpreter instance context.
//
// See interface pytypes.Context defined in internal/pytypes/context.go
func NewContext(opts python.ContextOpts) pytypes.Context {
	ctx := &context{
		opts:    opts,
		done:    make(chan struct{}),
		closing: false,
		closed:  false,
	}

	ctx.store = pytypes.NewModuleStore()

	importbootstrap.Import(ctx, "builtins", "sys")

	sys_mod := ctx.Store().MustGetModule("sys")
	sys_mod.Globals.Set("argv", pytypes.NewListFromStrings(opts.SysArgs))
	sys_mod.Globals.Set("path", pytypes.NewListFromStrings(opts.SysPaths))
	// sys.builtin_module_names is the inittab name tuple. Phase 74 owns the
	// rebuilt sys module; this minimal pull-forward lets Lib/os.py's
	// `'posix' in sys.builtin_module_names` check run.
	setSysBuiltinModuleNames(sys_mod)

	// Process the .pth files in each site directory of sys.path, the work
	// CPython 3.15's site.py does during startup. gpython has no site
	// module yet (phase 74), so this Go step stands in for it. A site
	// directory is an entry named site-packages or dist-packages; errors
	// are ignored so a broken .pth cannot abort interpreter creation, as
	// site.py only warns and continues.
	for _, entry := range opts.SysPaths {
		base := filepath.Base(entry)
		if base != "site-packages" && base != "dist-packages" {
			continue
		}
		if info, err := os.Stat(entry); err != nil || !info.IsDir() {
			continue
		}
		// The error is deliberately ignored: site.py prints a warning and
		// continues when a .pth file cannot be read.
		_ = importbootstrap.AddSiteDir(ctx, entry)
	}

	return ctx
}

// PrepareModuleImpl compiles a ModuleImpl's CodeSrc or unmarshals its
// CodeBuf into impl.Code, mirroring the code-preparation step CPython's
// loaders perform before exec_module.
//
// The import pipeline calls this through the PrepareModuleImpl optional
// interface on a pytypes.Context after the module has entered sys.modules and
// before running its body, so a syntax or marshal failure removes the failed
// entry from sys.modules.
func (ctx *context) PrepareModuleImpl(impl *pytypes.ModuleImpl) error {
	var err error
	if impl.Code == nil && len(impl.CodeSrc) > 0 {
		impl.Code, err = python.Compile(string(impl.CodeSrc), impl.Info.FileDesc, pytypes.ExecMode, 0, true)
		if err != nil {
			return err
		}
	}

	if impl.Code == nil && len(impl.CodeBuf) > 0 {
		codeBuf := bytes.NewBuffer(impl.CodeBuf)
		obj, err := marshal.ReadObject(codeBuf)
		if err != nil {
			return err
		}
		impl.Code, _ = obj.(*pytypes.Code)
		if impl.Code == nil {
			return pytypes.ExceptionNewf(pytypes.AssertionError, "Embedded code did not produce a pytypes.Code object")
		}
	}
	return nil
}

// ModuleInit digests a ModuleImpl, compiling and marshalling as needed, creating a new Module instance in this Context.
func (ctx *context) ModuleInit(impl *pytypes.ModuleImpl) (*pytypes.Module, error) {
	err := ctx.pushBusy()
	defer ctx.popBusy()
	if err != nil {
		return nil, err
	}

	if err := ctx.PrepareModuleImpl(impl); err != nil {
		return nil, err
	}

	module, err := importbootstrap.NewModule(ctx.Store(), ctx, impl)
	if err != nil {
		return nil, err
	}

	if impl.Code != nil {
		_, err = ctx.RunCode(impl.Code, module.Globals, module.Globals, nil)
		if err != nil {
			return nil, err
		}
	}

	return module, nil
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) ResolveAndCompile(pathname string, opts pytypes.CompileOpts) (pytypes.CompileOut, error) {
	err := ctx.pushBusy()
	defer ctx.popBusy()
	if err != nil {
		return pytypes.CompileOut{}, err
	}

	tryPaths := defaultPaths
	if opts.UseSysPaths {
		sysPath, _ := ctx.Store().MustGetModule("sys").Globals.Get("path")
		tryPaths = sysPath.(*pytypes.List).Items
	}

	out := pytypes.CompileOut{}

	err = resolveRunPath(pathname, opts, tryPaths, func(fpath string) (bool, error) {

		stat, err := os.Stat(fpath)
		if err == nil && stat.IsDir() {
			// FIXME this is a massive simplification!
			fpath = path.Join(fpath, "__init__.py")
			_, err = os.Stat(fpath)
		}

		ext := strings.ToLower(filepath.Ext(fpath))
		if ext == "" && os.IsNotExist(err) {
			fpath += ".py"
			ext = ".py"
			_, err = os.Stat(fpath)
		}

		// Keep searching while we get FNFs, stop on an error
		if err != nil {
			if os.IsNotExist(err) {
				return true, nil
			}
			err = pytypes.ExceptionNewf(pytypes.OSError, "Error accessing %q: %v", fpath, err)
			return false, err
		}

		switch ext {
		case ".py":
			var pySrc []byte
			pySrc, err = os.ReadFile(fpath)
			if err != nil {
				return false, pytypes.ExceptionNewf(pytypes.OSError, "Error reading %q: %v", fpath, err)
			}

			out.Code, err = python.Compile(string(pySrc), fpath, pytypes.ExecMode, 0, true)
			if err != nil {
				return false, err
			}
			out.SrcPathname = fpath
		case ".pyc":
			file, err := os.Open(fpath)
			if err != nil {
				return false, pytypes.ExceptionNewf(pytypes.OSError, "Error opening %q: %v", fpath, err)
			}
			defer file.Close()
			codeObj, err := marshal.ReadPyc(file)
			if err != nil {
				return false, pytypes.ExceptionNewf(pytypes.ImportError, "Failed to marshal %q: %v", fpath, err)
			}
			out.Code, _ = codeObj.(*pytypes.Code)
			out.PycPathname = fpath
		}

		out.FileDesc = fpath
		return false, nil
	})

	if out.Code == nil && err == nil {
		err = pytypes.ExceptionNewf(pytypes.AssertionError, "Missing code object")
	}

	if err != nil {
		return pytypes.CompileOut{}, err
	}

	return out, nil
}

func (ctx *context) pushBusy() error {
	if ctx.closed {
		return pytypes.ExceptionNewf(pytypes.RuntimeError, "Context closed")
	}
	ctx.running.Add(1)
	return nil
}

func (ctx *context) popBusy() {
	ctx.running.Done()
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) Close() error {
	ctx.closeOnce.Do(func() {
		ctx.closing = true
		ctx.running.Wait()
		ctx.closed = true

		// Give each module a chance to release resources
		ctx.store.OnContextClosed()
		close(ctx.done)
	})
	return nil
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) Done() <-chan struct{} {
	return ctx.done
}

// defaultPaths is the script-resolution search path ResolveAndCompile uses
// when CompileOpts.UseSysPaths is false. It contains only "." (the current
// directory): the carried Lib/ rule is a sys.path rule for imports, added by
// python.DefaultContextOpts, and is deliberately not a script lookup directory, so
// `gpython prog.py` never resolves prog.py from inside Lib/. When UseSysPaths
// is true, ResolveAndCompile searches the context's sys.path, which includes
// the discovered carried Lib/ directory.
var defaultPaths = []pytypes.Object{
	pytypes.String("."),
}

func resolveRunPath(runPath string, opts pytypes.CompileOpts, pathObjs []pytypes.Object, tryPath func(pyPath string) (bool, error)) error {
	runPath = strings.TrimSuffix(runPath, "/")

	var (
		err  error
		cwd  string
		cont = true
	)

	for _, pathObj := range pathObjs {
		pathStr, ok := pathObj.(pytypes.String)
		if !ok {
			continue
		}

		// If an absolute path, just try that.
		// Otherwise, check from the passed current dir then check from the current working dir.
		//
		// The absolute case must be tested on runPath itself, not on
		// path.Join(pathStr, runPath): path.Join cleans its result, so
		// joining the default "." search path with an absolute runPath
		// dropped the leading slash and `bin/gpython /abs/probe.py` failed
		// with `FileNotFoundError: 'Failed to resolve "/abs/probe.py"'`
		// although the file exists. Found by the phase 2 dict-order smoke
		// probes run from a scratch directory; the regression test is
		// TestRunAbsoluteScriptPath in internal/stdlib/stdlib_test.go.
		if filepath.IsAbs(runPath) {
			cont, err = tryPath(runPath)
			if !cont {
				break
			}
			continue
		}
		fpath := path.Join(string(pathStr), runPath)
		if filepath.IsAbs(fpath) {
			cont, err = tryPath(fpath)
		} else {
			if len(opts.CurDir) > 0 {
				subPath := path.Join(opts.CurDir, fpath)
				cont, err = tryPath(subPath)
			}
			if cont && err == nil {
				if cwd == "" {
					cwd, _ = os.Getwd()
				}
				subPath := path.Join(cwd, fpath)
				cont, err = tryPath(subPath)
			}
		}
		if !cont {
			break
		}
	}

	if err != nil {
		return err
	}

	if cont {
		return pytypes.ExceptionNewf(pytypes.FileNotFoundError, "Failed to resolve %q", runPath)
	}

	return err
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) RunCode(code *pytypes.Code, globals, locals pytypes.StringDict, closure pytypes.Tuple) (pytypes.Object, error) {
	err := ctx.pushBusy()
	defer ctx.popBusy()
	if err != nil {
		return nil, err
	}

	return vm.EvalCode(ctx, code, globals, locals, nil, pytypes.StringDict{}, nil, pytypes.StringDict{}, closure)
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) GetModule(moduleName string) (*pytypes.Module, error) {
	return ctx.store.GetModule(moduleName)
}

// See interface pytypes.Context defined in internal/pytypes/context.go
func (ctx *context) Store() *pytypes.ModuleStore {
	return ctx.store
}

// setSysBuiltinModuleNames installs sys.builtin_module_names from the builtin
// inittab, sorted, matching CPython 3.15's tuple of builtin module names.
//
// FIXME phase 74: the rebuilt sys module owns builtin_module_names.
func setSysBuiltinModuleNames(sysMod *pytypes.Module) {
	entries := pytypes.Inittab()
	names := make(pytypes.Tuple, 0, len(entries))
	for _, entry := range entries {
		names = append(names, pytypes.String(entry.Name))
	}
	// Inittab is sorted by name already, but sort defensively.
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j-1].(pytypes.String) > names[j].(pytypes.String); j-- {
			names[j-1], names[j] = names[j], names[j-1]
		}
	}
	sysMod.Globals.Set("builtin_module_names", names)
}
