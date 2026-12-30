// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go bootstrap shims for CPython 3.15's importlib.
//
// CPython 3.15 imports _frozen_importlib and _frozen_importlib_external at
// the top of importlib/__init__.py; they are the frozen C/bytecode halves of
// the import system, and the Python package then renames them to
// importlib._bootstrap and importlib._bootstrap_external. gpython cannot use
// CPython's frozen 3.15 bytecode (its marshal reads 3.4 only), so these two
// modules are provided in Go with the surface the 3.15 pure-Python importlib
// files use. The 3.15 importlib source itself (__init__.py, util.py,
// machinery.py, abc.py, _abc.py, readers.py, simple.py, resources/*) is
// compiled by gpython's own parser and compiler from embedded CodeSrc.
//
// The shims also register the minimal stdlib modules the 3.15 importlib and
// the PEP 695 runtime objects need: abc (ABCMeta, abstractmethod), types
// (pytypes.ModuleType et al) and typing (TypeAliasType, TypeVar, ParamSpec,
// TypeVarTuple and pytypes.NoDefault; the full typing module is phase 57).
//
// Recorded deviations from CPython 3.15:
//   - _frozen_importlib and _frozen_importlib_external are Go builtins, not
//     frozen modules; they report origin "built-in" instead of "frozen".
//   - _frozen_importlib implements only the entry points the 3.15 importlib
//     source calls: __import__, _gcd_import, _find_spec, _resolve_name,
//     module_from_spec, spec_from_loader and _exec. The rest of
//     _bootstrap.py's internals are bypassed because the Go import pipeline
//     in internal/importbootstrap/import.go performs find/load/exec.
//   - _frozen_importlib_external exposes the constants, loader/finder class
//     objects and helper functions machinery.py, util.py and abc.py import.
//     PathFinder is resolved dynamically to the context's sys.meta_path entry,
//     matching CPython's PathFinder identity. The extension-module loader
//     classes are documented placeholders: gpython cannot load C extensions.
//   - module_from_spec constructs a plain py.Module and does not call a
//     loader's create_module for Go loaders; reload and the Go pipeline use
//     _exec and internal/importbootstrap/import.go instead.
//   - abc is a minimal builtin shim with ABCMeta aliased to type and a
//     no-op register method; CPython's abc is a full source module. This is
//     enough for importlib.abc's class statements and abstractmethod markers.
//   - types is a minimal builtin shim exposing pytypes.ModuleType, pytypes.FunctionType,
//     pytypes.CodeType, pytypes.MethodType, NoneType, GenericAlias (phase 27) and UnionType
//     (phase 27, CPython 3.15's typing.Union type object).
//   - typing is a minimal builtin shim exposing the PEP 695 runtime objects
//     phase 28 creates: TypeAliasType, TypeVar, ParamSpec, TypeVarTuple and
//     pytypes.NoDefault. It shadows Lib/typing.py until the full typing module is
//     phase 57; Generic, is_typevar and the rest of typing are not provided
//     here.
//   - The shim modules are added to sys.builtin_module_names by
//     BuiltinModuleNames; CPython's frozen modules are not in that tuple.
//   - importlib.abc.InspectLoader.source_to_code calls
//     compile(data, path, 'exec', dont_inherit=pytypes.True, module=fullname);
//     gpython's builtin compile() does not accept the module keyword yet.
//   - _LoaderBasics is a Go class object with is_package, create_module and
//     exec_module; abc.py copies exec_module from it. Its exec_module runs a
//     gpython pytypes.Code object through a pytypes.Context-bound py.Module (see the method
//     doc comment).
package frozenimportlib

import (
	"path/filepath"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// shimImportlibContext returns the context owning the shim module self.
func shimImportlibContext(self pytypes.Object) (pytypes.Context, error) {
	return moduleContextOf(self)
}

// shimGcdImport implements _frozen_importlib._gcd_import.
func shimGcdImport(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj, packageObj pytypes.Object = nil, pytypes.None
	var levelObj pytypes.Object = pytypes.Int(0)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|OO:_gcd_import",
		[]string{"name", "package", "level"}, &nameObj, &packageObj, &levelObj); err != nil {
		return nil, err
	}
	level, err := pytypes.MakeGoInt(levelObj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", levelObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	return importbootstrap.GcdImport(ctx, string(nameObj.(pytypes.String)), packageObj, level)
}

// shimBuiltinImport implements importlib.__import__ (the __import__ exported
// by _frozen_importlib).
func shimBuiltinImport(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	return importbootstrap.BuiltinImport(ctx, self, args, kwargs, pytypes.NewStringDict())
}

// shimResolveName implements _frozen_importlib._resolve_name.
func shimResolveName(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj, packageObj, levelObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_resolve_name", 3, 3, &nameObj, &packageObj, &levelObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "module name must be str, not %s", nameObj.Type().Name)
	}
	pkg, ok := packageObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__package__ not set to a string")
	}
	level, err := pytypes.MakeGoInt(levelObj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", levelObj.Type().Name)
	}
	resolved, err := importbootstrap.ResolveName(string(name), string(pkg), level)
	if err != nil {
		return nil, err
	}
	return pytypes.String(resolved), nil
}

// shimFindSpec implements _frozen_importlib._find_spec(name, path,
// target=pytypes.None).
func shimFindSpec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj, pathObj pytypes.Object = nil, nil
	var targetObj pytypes.Object = pytypes.None
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "UO|O:_find_spec",
		[]string{"name", "path", "target"}, &nameObj, &pathObj, &targetObj); err != nil {
		return nil, err
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	var path pytypes.Object
	if !isNoneObject(pathObj) {
		path = pathObj
	}
	spec, err := importbootstrap.FindSpec(ctx, string(nameObj.(pytypes.String)), path, targetObj)
	if err != nil {
		return nil, err
	}
	if spec == nil {
		return pytypes.None, nil
	}
	return spec, nil
}

// shimSpecFromLoader implements _frozen_importlib.spec_from_loader.
func shimSpecFromLoader(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj, loaderObj, originObj, isPackageObj pytypes.Object
	var origin, isPackage pytypes.Object = nil, nil
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "UO|$OO:spec_from_loader",
		[]string{"name", "loader", "origin", "is_package"},
		&nameObj, &loaderObj, &originObj, &isPackageObj); err != nil {
		return nil, err
	}
	origin = originObj
	isPackage = isPackageObj
	name := string(nameObj.(pytypes.String))
	if origin == nil {
		if v, err := pytypes.GetAttrString(loaderObj, "_ORIGIN"); err == nil {
			origin = v
		}
	}
	// A loader that reports a filename gets a spec whose origin is that
	// filename, matching CPython's spec_from_loader fallback.
	if origin == nil || isNoneObject(origin) {
		if getFilename, err := pytypes.GetAttrString(loaderObj, "get_filename"); err == nil {
			filename, err := pytypes.Call(getFilename, pytypes.Tuple{pytypes.String(name)}, pytypes.StringDict{})
			if err != nil {
				return nil, err
			}
			return specFromFileLocationArgs(name, filename, loaderObj, isPackage)
		}
		origin = pytypes.None
	}
	return importbootstrap.NewModuleSpec(name, loaderObj, nonNilOrNone(origin), nil, isPackage), nil
}

// shimSpecFromFileLocation implements
// _frozen_importlib_external.spec_from_file_location.
//
// It builds a importbootstrap.ModuleSpec with a importbootstrap.SourceFileLoader when no loader is supplied,
// sets origin to location when location is a string, and sets
// submodule_search_locations from the argument or from the loader's
// is_package result.
func shimSpecFromFileLocation(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj, locationObj, loaderObj, smslObj pytypes.Object
	var loader, smsl pytypes.Object = nil, nil
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|O$OO:spec_from_file_location",
		[]string{"name", "location", "loader", "submodule_search_locations"},
		&nameObj, &locationObj, &loaderObj, &smslObj); err != nil {
		return nil, err
	}
	loader = loaderObj
	smsl = smslObj
	return specFromFileLocationArgs(string(nameObj.(pytypes.String)), locationObj, loader, smsl)
}

// specFromFileLocationArgs builds the spec for spec_from_file_location.
func specFromFileLocationArgs(name string, locationObj, loader, smsl pytypes.Object) (*importbootstrap.ModuleSpec, error) {
	origin := pytypes.Object(pytypes.None)
	path := ""
	if locationObj != nil && !isNoneObject(locationObj) {
		loc, ok := locationObj.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "location must be a str, not %s", locationObj.Type().Name)
		}
		path = string(loc)
		origin = loc
	}
	if loader == nil || isNoneObject(loader) {
		if path == "" {
			loader = pytypes.None
		} else {
			loader = importbootstrap.NewSourceFileLoader(name, path)
		}
	}
	isPackage := pytypes.Object(nil)
	if smsl != nil && !isNoneObject(smsl) {
		isPackage = pytypes.True
	}
	spec := importbootstrap.NewModuleSpec(name, loader, origin, nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = nonNilOrNone(smsl)
	} else if path != "" {
		if ispkg, err := shimLoaderIsPackage(loader, name); err == nil && ispkg {
			spec.SubmoduleSearchLocations = pytypes.NewListFromStrings([]string{filepath.Dir(path)})
		}
	}
	if path != "" {
		spec.SetFileattr = true
	}
	return spec, nil
}

// shimLoaderIsPackage asks loader.is_package(name) when the loader has that
// method; a Go importbootstrap.SourceFileLoader answers from __init__.py.
func shimLoaderIsPackage(loader pytypes.Object, name string) (bool, error) {
	if l, ok := loader.(*importbootstrap.SourceFileLoader); ok {
		return filepath.Base(l.Path) == "__init__.py", nil
	}
	if l, ok := loader.(*importbootstrap.SourcelessFileLoader); ok {
		return filepath.Base(l.Path) == "__init__.py", nil
	}
	attr, err := pytypes.GetAttrString(loader, "is_package")
	if err != nil {
		return false, err
	}
	res, err := pytypes.Call(attr, pytypes.Tuple{pytypes.String(name)}, pytypes.StringDict{})
	if err != nil {
		return false, err
	}
	b, ok := res.(pytypes.Bool)
	return ok && bool(b), nil
}

// shimModuleFromSpec implements _frozen_importlib.module_from_spec.
func shimModuleFromSpec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var specObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "module_from_spec", 1, 1, &specObj); err != nil {
		return nil, err
	}
	spec, ok := specObj.(*importbootstrap.ModuleSpec)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "module_from_spec() argument must be a ModuleSpec, not %s", specObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	// A loader's create_module() is only called when it exists; Go loaders
	// do not implement it, so the default module object is created.
	impl := &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name}}
	if spec.SetFileattr {
		if origin, ok := spec.Origin.(pytypes.String); ok {
			impl.Info.FileDesc = string(origin)
		}
	}
	m := &pytypes.Module{ModuleImpl: impl, Globals: impl.Globals.Copy(), Context: ctx}
	var builtins *pytypes.Module
	if store := ctx.Store(); store != nil {
		builtins = store.Builtins
	}
	if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
		return nil, err
	}
	return m, nil
}

// shimExec implements _frozen_importlib._exec(spec, module), the reload
// entry point. It re-initialises the module attributes and runs the loader's
// body into the existing module dictionary, then moves sys.modules[name] to
// the end as CPython does.
func shimExec(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var specObj, moduleObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_exec", 2, 2, &specObj, &moduleObj); err != nil {
		return nil, err
	}
	spec, ok := specObj.(*importbootstrap.ModuleSpec)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_exec() argument 1 must be ModuleSpec, not %s", specObj.Type().Name)
	}
	module, ok := moduleObj.(*pytypes.Module)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_exec() argument 2 must be module, not %s", moduleObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	store := ctx.Store()
	if obj, ok := store.LookupSysModule(spec.Name); !ok || obj != pytypes.Object(module) {
		return nil, importbootstrap.NewImportError(pytypes.ImportError, "module '"+spec.Name+"' not in sys.modules", spec.Name, nil)
	}
	if err := importbootstrap.InitModuleAttrs(spec, module, store.Builtins, true); err != nil {
		return nil, err
	}
	if isNoneObject(spec.Loader) {
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "%s", "missing loader")
		}
	} else if err := shimExecWithLoader(ctx, spec, module); err != nil {
		return nil, err
	}
	store.MoveSysModuleToEnd(spec.Name)
	store.SetModule(spec.Name, module)
	return module, nil
}

// shimExecWithLoader runs the body described by spec into module.
//
// A importbootstrap.SourceFileLoader backed by an embedded fs.FS mount reads its source from
// the FS and compiles it with the virtual path as the code filename; the
// disk-backed loader keeps using pytypes.Context.ResolveAndCompile.
func shimExecWithLoader(ctx pytypes.Context, spec *importbootstrap.ModuleSpec, module *pytypes.Module) error {
	switch loader := spec.Loader.(type) {
	case *importbootstrap.SourceFileLoader:
		if impl := pytypes.LookupEmbeddedSourceImpl(spec.Name); impl != nil && impl.Info.FileDesc == loader.Path {
			return shimRunImplCode(ctx, impl, module)
		}
		if loader.IsEmbedded() {
			src, err := loader.ReadSourceBytes()
			if err != nil {
				return importbootstrap.SourceReadError(loader.Path, err)
			}
			impl := &pytypes.ModuleImpl{
				Info:    pytypes.ModuleInfo{Name: spec.Name, FileDesc: loader.Path},
				CodeSrc: string(src),
			}
			return shimRunImplCode(ctx, impl, module)
		}
		out, err := ctx.ResolveAndCompile(loader.Path, pytypes.CompileOpts{})
		if err != nil {
			return err
		}
		_, err = ctx.RunCode(out.Code, module.Globals, module.Globals, nil)
		return err
	case *importbootstrap.SourcelessFileLoader:
		out, err := ctx.ResolveAndCompile(loader.Path, pytypes.CompileOpts{})
		if err != nil {
			return err
		}
		_, err = ctx.RunCode(out.Code, module.Globals, module.Globals, nil)
		return err
	}
	switch spec.Loader {
	case importbootstrap.BuiltinImporter:
		var impl *pytypes.ModuleImpl
		if impl = pytypes.LookupInittabImpl(spec.Name); impl == nil {
			impl = pytypes.GetModuleImpl(spec.Name)
		}
		if impl == nil {
			return pytypes.ExceptionNewf(pytypes.ImportError, "No module named %s", importbootstrap.ReprName(spec.Name))
		}
		return shimRunImplCode(ctx, impl, module)
	case importbootstrap.FrozenImporter:
		entry, ok := pytypes.LookupFrozenModule(spec.Name)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.ImportError, "No module named %s", importbootstrap.ReprName(spec.Name))
		}
		impl := &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: spec.Name}, CodeBuf: append([]byte(nil), entry.Code...)}
		return shimRunImplCode(ctx, impl, module)
	}
	execModule, err := pytypes.GetAttrString(spec.Loader, "exec_module")
	if err != nil {
		return err
	}
	_, err = pytypes.Call(execModule, pytypes.Tuple{module}, pytypes.StringDict{})
	return err
}

// shimRunImplCode prepares and runs moduleImpl's code in module's globals.
func shimRunImplCode(ctx pytypes.Context, impl *pytypes.ModuleImpl, module *pytypes.Module) error {
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*pytypes.ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return err
		}
	}
	if impl.Code == nil {
		return nil
	}
	_, err := ctx.RunCode(impl.Code, module.Globals, module.Globals, nil)
	return err
}

// shimCodeFilename implements _imp._fix_co_filename's counterpart not needed
// here; impFixCoFilename lives in imp.go.
