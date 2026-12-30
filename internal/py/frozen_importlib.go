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
// (ModuleType et al) and typing (TypeAliasType, TypeVar, ParamSpec,
// TypeVarTuple and NoDefault; the full typing module is phase 57).
//
// Recorded deviations from CPython 3.15:
//   - _frozen_importlib and _frozen_importlib_external are Go builtins, not
//     frozen modules; they report origin "built-in" instead of "frozen".
//   - _frozen_importlib implements only the entry points the 3.15 importlib
//     source calls: __import__, _gcd_import, _find_spec, _resolve_name,
//     module_from_spec, spec_from_loader and _exec. The rest of
//     _bootstrap.py's internals are bypassed because the Go import pipeline
//     in internal/py/import.go performs find/load/exec.
//   - _frozen_importlib_external exposes the constants, loader/finder class
//     objects and helper functions machinery.py, util.py and abc.py import.
//     PathFinder is resolved dynamically to the context's sys.meta_path entry,
//     matching CPython's PathFinder identity. The extension-module loader
//     classes are documented placeholders: gpython cannot load C extensions.
//   - module_from_spec constructs a plain py.Module and does not call a
//     loader's create_module for Go loaders; reload and the Go pipeline use
//     _exec and internal/py/import.go instead.
//   - abc is a minimal builtin shim with ABCMeta aliased to type and a
//     no-op register method; CPython's abc is a full source module. This is
//     enough for importlib.abc's class statements and abstractmethod markers.
//   - types is a minimal builtin shim exposing ModuleType, FunctionType,
//     CodeType, MethodType, NoneType, GenericAlias (phase 27) and UnionType
//     (phase 27, CPython 3.15's typing.Union type object).
//   - typing is a minimal builtin shim exposing the PEP 695 runtime objects
//     phase 28 creates: TypeAliasType, TypeVar, ParamSpec, TypeVarTuple and
//     NoDefault. It shadows Lib/typing.py until the full typing module is
//     phase 57; Generic, is_typevar and the rest of typing are not provided
//     here.
//   - The shim modules are added to sys.builtin_module_names by
//     BuiltinModuleNames; CPython's frozen modules are not in that tuple.
//   - importlib.abc.InspectLoader.source_to_code calls
//     compile(data, path, 'exec', dont_inherit=True, module=fullname);
//     gpython's builtin compile() does not accept the module keyword yet.
//   - _LoaderBasics is a Go class object with is_package, create_module and
//     exec_module; abc.py copies exec_module from it. Its exec_module runs a
//     gpython Code object through a Context-bound py.Module (see the method
//     doc comment).
package py

import (
	"encoding/binary"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// shimImportlibContext returns the context owning the shim module self.
func shimImportlibContext(self Object) (Context, error) {
	return moduleContextOf(self)
}

// shimGcdImport implements _frozen_importlib._gcd_import.
func shimGcdImport(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj, packageObj Object = nil, None
	var levelObj Object = Int(0)
	if err := ParseTupleAndKeywords(args, kwargs, "U|OO:_gcd_import",
		[]string{"name", "package", "level"}, &nameObj, &packageObj, &levelObj); err != nil {
		return nil, err
	}
	level, err := MakeGoInt(levelObj)
	if err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", levelObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	return gcdImport(ctx, string(nameObj.(String)), packageObj, level, importOptions{})
}

// shimBuiltinImport implements importlib.__import__ (the __import__ exported
// by _frozen_importlib).
func shimBuiltinImport(self Object, args Tuple, kwargs StringDict) (Object, error) {
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	return BuiltinImport(ctx, self, args, kwargs, NewStringDict())
}

// shimResolveName implements _frozen_importlib._resolve_name.
func shimResolveName(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj, packageObj, levelObj Object
	if err := UnpackTuple(args, kwargs, "_resolve_name", 3, 3, &nameObj, &packageObj, &levelObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "module name must be str, not %s", nameObj.Type().Name)
	}
	pkg, ok := packageObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__package__ not set to a string")
	}
	level, err := MakeGoInt(levelObj)
	if err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", levelObj.Type().Name)
	}
	resolved, err := resolveName(string(name), string(pkg), level)
	if err != nil {
		return nil, err
	}
	return String(resolved), nil
}

// shimFindSpec implements _frozen_importlib._find_spec(name, path,
// target=None).
func shimFindSpec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj, pathObj Object = nil, nil
	var targetObj Object = None
	if err := ParseTupleAndKeywords(args, kwargs, "UO|O:_find_spec",
		[]string{"name", "path", "target"}, &nameObj, &pathObj, &targetObj); err != nil {
		return nil, err
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	var path Object
	if !isNoneObject(pathObj) {
		path = pathObj
	}
	spec, err := findSpec(ctx, string(nameObj.(String)), path, targetObj, importOptions{})
	if err != nil {
		return nil, err
	}
	if spec == nil {
		return None, nil
	}
	return spec, nil
}

// shimSpecFromLoader implements _frozen_importlib.spec_from_loader.
func shimSpecFromLoader(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj, loaderObj, originObj, isPackageObj Object
	var origin, isPackage Object = nil, nil
	if err := ParseTupleAndKeywords(args, kwargs, "UO|$OO:spec_from_loader",
		[]string{"name", "loader", "origin", "is_package"},
		&nameObj, &loaderObj, &originObj, &isPackageObj); err != nil {
		return nil, err
	}
	origin = originObj
	isPackage = isPackageObj
	name := string(nameObj.(String))
	if origin == nil {
		if v, err := GetAttrString(loaderObj, "_ORIGIN"); err == nil {
			origin = v
		}
	}
	// A loader that reports a filename gets a spec whose origin is that
	// filename, matching CPython's spec_from_loader fallback.
	if origin == nil || isNoneObject(origin) {
		if getFilename, err := GetAttrString(loaderObj, "get_filename"); err == nil {
			filename, err := Call(getFilename, Tuple{String(name)}, StringDict{})
			if err != nil {
				return nil, err
			}
			return specFromFileLocationArgs(name, filename, loaderObj, isPackage)
		}
		origin = None
	}
	return NewModuleSpec(name, loaderObj, nonNilOrNone(origin), nil, isPackage), nil
}

// shimSpecFromFileLocation implements
// _frozen_importlib_external.spec_from_file_location.
//
// It builds a ModuleSpec with a SourceFileLoader when no loader is supplied,
// sets origin to location when location is a string, and sets
// submodule_search_locations from the argument or from the loader's
// is_package result.
func shimSpecFromFileLocation(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj, locationObj, loaderObj, smslObj Object
	var loader, smsl Object = nil, nil
	if err := ParseTupleAndKeywords(args, kwargs, "U|O$OO:spec_from_file_location",
		[]string{"name", "location", "loader", "submodule_search_locations"},
		&nameObj, &locationObj, &loaderObj, &smslObj); err != nil {
		return nil, err
	}
	loader = loaderObj
	smsl = smslObj
	return specFromFileLocationArgs(string(nameObj.(String)), locationObj, loader, smsl)
}

// specFromFileLocationArgs builds the spec for spec_from_file_location.
func specFromFileLocationArgs(name string, locationObj, loader, smsl Object) (*ModuleSpec, error) {
	origin := Object(None)
	path := ""
	if locationObj != nil && !isNoneObject(locationObj) {
		loc, ok := locationObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "location must be a str, not %s", locationObj.Type().Name)
		}
		path = string(loc)
		origin = loc
	}
	if loader == nil || isNoneObject(loader) {
		if path == "" {
			loader = None
		} else {
			loader = NewSourceFileLoader(name, path)
		}
	}
	isPackage := Object(nil)
	if smsl != nil && !isNoneObject(smsl) {
		isPackage = True
	}
	spec := NewModuleSpec(name, loader, origin, nil, isPackage)
	if smsl != nil {
		spec.SubmoduleSearchLocations = nonNilOrNone(smsl)
	} else if path != "" {
		if ispkg, err := shimLoaderIsPackage(loader, name); err == nil && ispkg {
			spec.SubmoduleSearchLocations = NewListFromStrings([]string{filepath.Dir(path)})
		}
	}
	if path != "" {
		spec.SetFileattr = true
	}
	return spec, nil
}

// shimLoaderIsPackage asks loader.is_package(name) when the loader has that
// method; a Go SourceFileLoader answers from __init__.py.
func shimLoaderIsPackage(loader Object, name string) (bool, error) {
	if l, ok := loader.(*SourceFileLoader); ok {
		return filepath.Base(l.Path) == "__init__.py", nil
	}
	if l, ok := loader.(*SourcelessFileLoader); ok {
		return filepath.Base(l.Path) == "__init__.py", nil
	}
	attr, err := GetAttrString(loader, "is_package")
	if err != nil {
		return false, err
	}
	res, err := Call(attr, Tuple{String(name)}, StringDict{})
	if err != nil {
		return false, err
	}
	b, ok := res.(Bool)
	return ok && bool(b), nil
}

// shimModuleFromSpec implements _frozen_importlib.module_from_spec.
func shimModuleFromSpec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var specObj Object
	if err := UnpackTuple(args, kwargs, "module_from_spec", 1, 1, &specObj); err != nil {
		return nil, err
	}
	spec, ok := specObj.(*ModuleSpec)
	if !ok {
		return nil, ExceptionNewf(TypeError, "module_from_spec() argument must be a ModuleSpec, not %s", specObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	// A loader's create_module() is only called when it exists; Go loaders
	// do not implement it, so the default module object is created.
	impl := &ModuleImpl{Info: ModuleInfo{Name: spec.Name}}
	if spec.SetFileattr {
		if origin, ok := spec.Origin.(String); ok {
			impl.Info.FileDesc = string(origin)
		}
	}
	m := &Module{ModuleImpl: impl, Globals: impl.Globals.Copy(), Context: ctx}
	var builtins *Module
	if store := ctx.Store(); store != nil {
		builtins = store.Builtins
	}
	if err := initModuleAttrs(spec, m, builtins, false); err != nil {
		return nil, err
	}
	return m, nil
}

// shimExec implements _frozen_importlib._exec(spec, module), the reload
// entry point. It re-initialises the module attributes and runs the loader's
// body into the existing module dictionary, then moves sys.modules[name] to
// the end as CPython does.
func shimExec(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var specObj, moduleObj Object
	if err := UnpackTuple(args, kwargs, "_exec", 2, 2, &specObj, &moduleObj); err != nil {
		return nil, err
	}
	spec, ok := specObj.(*ModuleSpec)
	if !ok {
		return nil, ExceptionNewf(TypeError, "_exec() argument 1 must be ModuleSpec, not %s", specObj.Type().Name)
	}
	module, ok := moduleObj.(*Module)
	if !ok {
		return nil, ExceptionNewf(TypeError, "_exec() argument 2 must be module, not %s", moduleObj.Type().Name)
	}
	ctx, err := shimImportlibContext(self)
	if err != nil {
		return nil, err
	}
	store := ctx.Store()
	if obj, ok := store.lookupSysModule(spec.Name); !ok || obj != Object(module) {
		return nil, newImportError(ImportError, "module '"+spec.Name+"' not in sys.modules", spec.Name, nil)
	}
	if err := initModuleAttrs(spec, module, store.Builtins, true); err != nil {
		return nil, err
	}
	if isNoneObject(spec.Loader) {
		if isNoneObject(spec.SubmoduleSearchLocations) {
			return nil, ExceptionNewf(ImportError, "%s", "missing loader")
		}
	} else if err := shimExecWithLoader(ctx, spec, module); err != nil {
		return nil, err
	}
	store.moveSysModuleToEnd(spec.Name)
	store.modules[spec.Name] = module
	return module, nil
}

// shimExecWithLoader runs the body described by spec into module.
//
// A SourceFileLoader backed by an embedded fs.FS mount reads its source from
// the FS and compiles it with the virtual path as the code filename; the
// disk-backed loader keeps using Context.ResolveAndCompile.
func shimExecWithLoader(ctx Context, spec *ModuleSpec, module *Module) error {
	switch loader := spec.Loader.(type) {
	case *SourceFileLoader:
		if impl := lookupEmbeddedSourceImpl(spec.Name); impl != nil && impl.Info.FileDesc == loader.Path {
			return shimRunImplCode(ctx, impl, module)
		}
		if loader.fsys != nil {
			src, err := loader.readSourceBytes()
			if err != nil {
				return sourceReadError(loader.Path, err)
			}
			impl := &ModuleImpl{
				Info:    ModuleInfo{Name: spec.Name, FileDesc: loader.Path},
				CodeSrc: string(src),
			}
			return shimRunImplCode(ctx, impl, module)
		}
		out, err := ctx.ResolveAndCompile(loader.Path, CompileOpts{})
		if err != nil {
			return err
		}
		_, err = ctx.RunCode(out.Code, module.Globals, module.Globals, nil)
		return err
	case *SourcelessFileLoader:
		out, err := ctx.ResolveAndCompile(loader.Path, CompileOpts{})
		if err != nil {
			return err
		}
		_, err = ctx.RunCode(out.Code, module.Globals, module.Globals, nil)
		return err
	}
	switch spec.Loader {
	case BuiltinImporter:
		var impl *ModuleImpl
		if impl = lookupInittabImpl(spec.Name); impl == nil {
			impl = GetModuleImpl(spec.Name)
		}
		if impl == nil {
			return ExceptionNewf(ImportError, "No module named %s", reprName(spec.Name))
		}
		return shimRunImplCode(ctx, impl, module)
	case FrozenImporter:
		entry, ok := lookupFrozenModule(spec.Name)
		if !ok {
			return ExceptionNewf(ImportError, "No module named %s", reprName(spec.Name))
		}
		impl := &ModuleImpl{Info: ModuleInfo{Name: spec.Name}, CodeBuf: append([]byte(nil), entry.Code...)}
		return shimRunImplCode(ctx, impl, module)
	}
	execModule, err := GetAttrString(spec.Loader, "exec_module")
	if err != nil {
		return err
	}
	_, err = Call(execModule, Tuple{module}, StringDict{})
	return err
}

// shimRunImplCode prepares and runs moduleImpl's code in module's globals.
func shimRunImplCode(ctx Context, impl *ModuleImpl, module *Module) error {
	if preparer, ok := ctx.(interface{ PrepareModuleImpl(*ModuleImpl) error }); ok {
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

// shimPackUint32 implements _frozen_importlib_external._pack_uint32.
func shimPackUint32(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var xObj Object
	if err := UnpackTuple(args, kwargs, "_pack_uint32", 1, 1, &xObj); err != nil {
		return nil, err
	}
	x, err := MakeGoInt64(xObj)
	if err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", xObj.Type().Name)
	}
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(x&0xffffffff))
	return Bytes(b[:]), nil
}

// shimUnpackUint32 implements _frozen_importlib_external._unpack_uint32.
func shimUnpackUint32(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var dataObj Object
	if err := UnpackTuple(args, kwargs, "_unpack_uint32", 1, 1, &dataObj); err != nil {
		return nil, err
	}
	data, ok := dataObj.(Bytes)
	if !ok {
		return nil, ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
	}
	if len(data) != 4 {
		return nil, ExceptionNewf(ValueError, "data must be exactly 4 bytes long")
	}
	return Int(binary.LittleEndian.Uint32([]byte(data))), nil
}

// shimCacheFromSource implements
// _frozen_importlib_external.cache_from_source(path, *, optimization=None).
func shimCacheFromSource(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var pathObj Object
	var optObj Object = None
	if err := ParseTupleAndKeywords(args, kwargs, "U|$O:cache_from_source",
		[]string{"path", "optimization"}, &pathObj, &optObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(String))
	if !strings.HasSuffix(p, ".py") {
		return nil, ExceptionNewf(ValueError, "%s is not a source file path", p)
	}
	tag := "cpython-315"
	if !isNoneObject(optObj) {
		opt, ok := optObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "optimization must be a str or None, not %s", optObj.Type().Name)
		}
		if string(opt) == "" {
			return nil, ExceptionNewf(ValueError, "optimization must be None or a non-empty string")
		}
		for _, r := range string(opt) {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return nil, ExceptionNewf(ValueError, "%s is not alphanumeric", string(opt))
			}
		}
		tag += ".opt-" + string(opt)
	}
	dir, base := filepath.Split(p)
	stem := strings.TrimSuffix(base, ".py")
	cacheDir := filepath.Join(dir, "__pycache__")
	return String(filepath.Join(cacheDir, stem+"."+tag+".pyc")), nil
}

// shimSourceFromCache implements _frozen_importlib_external.source_from_cache.
func shimSourceFromCache(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var pathObj Object
	if err := UnpackTuple(args, kwargs, "source_from_cache", 1, 1, &pathObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(String))
	dir, base := filepath.Split(p)
	if filepath.Base(strings.TrimSuffix(dir, string(filepath.Separator))) != "__pycache__" || !strings.HasSuffix(base, ".pyc") {
		return nil, ExceptionNewf(ValueError, "%s doesn't match %s", p, "__pycache__/*.pyc")
	}
	dot := strings.Index(base, ".")
	if dot < 0 {
		return nil, ExceptionNewf(ValueError, "%s doesn't match %s", p, "__pycache__/*.pyc")
	}
	stem := base[:dot]
	return String(filepath.Join(filepath.Dir(strings.TrimSuffix(dir, string(filepath.Separator))), stem+".py")), nil
}

// shimDecodeSource implements
// _frozen_importlib_external.decode_source(source_bytes).
//
// Deviation from CPython 3.15: gpython has no tokenize module, so only UTF-8
// (with an optional UTF-8 BOM) is decoded; coding cookies are not honoured.
func shimDecodeSource(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var dataObj Object
	if err := UnpackTuple(args, kwargs, "decode_source", 1, 1, &dataObj); err != nil {
		return nil, err
	}
	data, ok := dataObj.(Bytes)
	if !ok {
		return nil, ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
	}
	b := []byte(data)
	if len(b) >= 3 && b[0] == 0xef && b[1] == 0xbb && b[2] == 0xbf {
		b = b[3:]
	}
	if !utf8.Valid(b) {
		return nil, ExceptionNewf(UnicodeDecodeError, "'utf-8' codec can't decode bytes")
	}
	return String(b), nil
}

// shimGetCached implements _frozen_importlib_external._get_cached(path).
func shimGetCached(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var pathObj Object
	if err := UnpackTuple(args, kwargs, "_get_cached", 1, 1, &pathObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(String))
	if strings.HasSuffix(p, ".py") {
		return shimCacheFromSource(self, Tuple{String(p)}, StringDict{})
	}
	return None, nil
}

// shimSetBootstrapModule implements
// _frozen_importlib_external._set_bootstrap_module(bootstrap).
func shimSetBootstrapModule(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var bootstrap Object
	if err := UnpackTuple(args, kwargs, "_set_bootstrap_module", 1, 1, &bootstrap); err != nil {
		return nil, err
	}
	if m, ok := self.(*Module); ok {
		m.Globals.Set("_bootstrap", bootstrap)
	}
	return None, nil
}

// shimExternalInstall implements _frozen_importlib_external._install.
//
// Deviation from CPython 3.15: the Go import pipeline already installed
// sys.meta_path, sys.path_hooks and sys.path_importer_cache when the sys
// module was created, so this is a no-op kept for API compatibility.
func shimExternalInstall(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var bootstrap Object
	if err := UnpackTuple(args, kwargs, "_install", 1, 1, &bootstrap); err != nil {
		return nil, err
	}
	return None, nil
}

// shimGetSupportedFileLoaders implements
// _frozen_importlib_external._get_supported_file_loaders.
func shimGetSupportedFileLoaders(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "_get_supported_file_loaders", 0, 0); err != nil {
		return nil, err
	}
	src := Tuple{SourceFileLoaderType, NewListFromStrings([]string{".py"})}
	sourceless := Tuple{SourcelessFileLoaderType, NewListFromStrings([]string{".pyc"})}
	return NewListFromItems([]Object{Tuple{src, sourceless}}), nil
}

// shimExternalGetattr is the module-level __getattr__ of
// _frozen_importlib_external. It resolves PathFinder to this context's
// sys.meta_path PathFinder class so machinery.PathFinder is the same object
// as sys.meta_path[2], and raises AttributeError for anything else.
func shimExternalGetattr(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	if err := UnpackTuple(args, kwargs, "__getattr__", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "attribute name must be string, not %s", nameObj.Type().Name)
	}
	if string(name) == "PathFinder" {
		ctx, err := shimImportlibContext(self)
		if err != nil {
			return nil, err
		}
		if finder, ok := pathFinderFromSys(ctx); ok {
			return finder, nil
		}
	}
	modName := "_frozen_importlib_external"
	if m, ok := self.(*Module); ok {
		if v, ok := m.Globals.Get("__name__"); ok {
			if s, ok := v.(String); ok {
				modName = string(s)
			}
		}
	}
	return nil, ExceptionNewf(AttributeError, "module '%s' has no attribute '%s'", modName, string(name))
}

// pathFinderFromSys returns the PathFinder class object in sys.meta_path.
func pathFinderFromSys(ctx Context) (Object, bool) {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return nil, false
	}
	metaObj, ok := sysMod.Globals.Get("meta_path")
	if !ok {
		return nil, false
	}
	list, ok := metaObj.(*List)
	if !ok {
		return nil, false
	}
	for _, finder := range list.Items {
		if t, ok := finder.(*Type); ok && t.Name == "PathFinder" {
			return finder, true
		}
	}
	return nil, false
}

// shimPlaceholderType makes a class object for a CPython external loader
// class gpython does not implement. The class is subclassable so importlib.abc
// can name it in a base list, but instantiating/using it is not supported.
func shimPlaceholderType(name, moduleName string) *Type {
	t := newImporterClass(name, "<class '"+moduleName+"."+name+"'>")
	t.Flags |= TPFLAGS_BASETYPE
	return t
}

// Placeholder class objects exposed by _frozen_importlib_external.
var (
	WindowsRegistryFinderType = shimPlaceholderType("WindowsRegistryFinder", "_frozen_importlib_external")
	ExtensionFileLoaderType   = shimPlaceholderType("ExtensionFileLoader", "_frozen_importlib_external")
	AppleFrameworkLoaderType  = shimPlaceholderType("AppleFrameworkLoader", "_frozen_importlib_external")
	NamespaceLoaderType       = shimPlaceholderType("NamespaceLoader", "_frozen_importlib_external")
	NamespacePathType         = shimPlaceholderType("NamespacePath", "_frozen_importlib_external")
	FileLoaderType            = shimPlaceholderType("FileLoader", "_frozen_importlib_external")
	SourceLoaderType          = shimPlaceholderType("SourceLoader", "_frozen_importlib_external")
	// LoaderBasicsType is CPython's _bootstrap_external._LoaderBasics, the
	// base class whose exec_module importlib.abc.InspectLoader copies into its
	// own class dictionary. It is a Go class object with the three methods
	// abc.py and a loader subclass can call; the rest of its Go behaviour is
	// documented on each method.
	LoaderBasicsType = shimPlaceholderType("_LoaderBasics", "_frozen_importlib_external")
)

// loaderBasicsIsPackage implements _LoaderBasics.is_package(fullname).
//
// Deviation from CPython 3.15: CPython splits the filename on the last dot
// only; gpython uses filepath.Ext, so a filename with no extension behaves
// the same and a dotted directory component is not treated as a suffix.
func loaderBasicsIsPackage(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var fullnameObj Object
	if err := UnpackTuple(args, kwargs, "is_package", 1, 1, &fullnameObj); err != nil {
		return nil, err
	}
	fullname, ok := fullnameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "is_package() argument must be str, not %s", fullnameObj.Type().Name)
	}
	getFilename, err := GetAttrString(self, "get_filename")
	if err != nil {
		return nil, err
	}
	filenameObj, err := Call(getFilename, Tuple{fullnameObj}, StringDict{})
	if err != nil {
		return nil, err
	}
	filename, ok := filenameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "get_filename() must return str, not %s", filenameObj.Type().Name)
	}
	base := filepath.Base(string(filename))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	tail := string(fullname)
	if i := strings.LastIndex(tail, "."); i >= 0 {
		tail = tail[i+1:]
	}
	return NewBool(stem == "__init__" && tail != "__init__"), nil
}

// loaderBasicsCreateModule implements _LoaderBasics.create_module(spec).
// CPython's implementation returns None to request default module creation.
func loaderBasicsCreateModule(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var spec Object
	if err := UnpackTuple(args, kwargs, "create_module", 1, 1, &spec); err != nil {
		return nil, err
	}
	return None, nil
}

// loaderBasicsExecModule implements _LoaderBasics.exec_module(module).
//
// It calls self.get_code(module.__name__) and runs the returned code object
// in the module's globals, raising ImportError when get_code returns None
// like CPython 3.15. Deviation from CPython 3.15: the code is executed
// through gpython's module Context rather than builtins.exec, and only a
// *py.Module bound to a context can be executed into; CPython accepts any
// module object and also works without a gpython context.
func loaderBasicsExecModule(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var moduleObj Object
	if err := UnpackTuple(args, kwargs, "exec_module", 1, 1, &moduleObj); err != nil {
		return nil, err
	}
	nameObj, err := GetAttrString(moduleObj, "__name__")
	if err != nil {
		return nil, err
	}
	getCode, err := GetAttrString(self, "get_code")
	if err != nil {
		return nil, err
	}
	codeObj, err := Call(getCode, Tuple{nameObj}, StringDict{})
	if err != nil {
		return nil, err
	}
	if isNoneObject(codeObj) {
		nameRepr, err := ReprAsString(nameObj)
		if err != nil {
			return nil, err
		}
		return nil, ExceptionNewf(ImportError, "cannot load module %s when get_code() returns None", nameRepr)
	}
	code, ok := codeObj.(*Code)
	if !ok {
		return nil, ExceptionNewf(TypeError, "get_code() must return a code object, not %s", codeObj.Type().Name)
	}
	module, ok := moduleObj.(*Module)
	if !ok || module.Context == nil {
		return nil, ExceptionNewf(TypeError, "exec_module() requires a module bound to a context")
	}
	if _, err := module.Context.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		return nil, err
	}
	return None, nil
}

// shimFunction is a Python-visible function backed by a Go implementation.
//
// gpython does not run the descriptor protocol for an attribute read on a
// class object: GetAttrString returns the raw class-dictionary entry. A
// *Method therefore only works when accessed on an instance. shimFunction
// implements both forms the way a Python function does: accessed on an
// instance it returns a bound callable that prepends the instance, and
// accessed on the class it is itself the callable that takes self as its
// first argument. It exists for the _LoaderBasics methods that importlib.abc
// copies into InspectLoader (exec_module = _LoaderBasics.exec_module).
type shimFunction struct {
	name string
	fn   func(self Object, args Tuple, kwargs StringDict) (Object, error)
}

// Type returns FunctionType for a shimFunction, matching a Python function.
func (f *shimFunction) Type() *Type {
	return FunctionType
}

// M__call__ calls the function unbound: the first positional argument is self.
func (f *shimFunction) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "%s() missing 1 required positional argument: 'self'", f.name)
	}
	return f.fn(args[0], args[1:], kwargs)
}

// M__get__ binds the function to instance when accessed on an object.
func (f *shimFunction) M__get__(instance, owner Object) (Object, error) {
	if instance == None || instance == nil {
		return f, nil
	}
	return &shimBoundFunction{self: instance, fn: f.fn}, nil
}

// shimBoundFunction is a shimFunction bound to an instance.
type shimBoundFunction struct {
	self Object
	fn   func(self Object, args Tuple, kwargs StringDict) (Object, error)
}

// Type returns MethodType, matching the bound method a Python function
// produces.
func (b *shimBoundFunction) Type() *Type {
	return MethodType
}

// M__call__ calls the bound function with self prepended.
func (b *shimBoundFunction) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	return b.fn(b.self, args, kwargs)
}

// Interface checks for the shim function objects.
var (
	_ Object    = (*shimFunction)(nil)
	_ I__call__ = (*shimFunction)(nil)
	_ I__get__  = (*shimFunction)(nil)
	_ Object    = (*shimBoundFunction)(nil)
	_ I__call__ = (*shimBoundFunction)(nil)
)

// initLoaderBasics installs the _LoaderBasics methods on its class object.
// Called from registerImportlibShims so the class is complete before the
// shim module exposes it.
func initLoaderBasics() {
	LoaderBasicsType.Dict.Set("is_package", &shimFunction{
		name: "is_package",
		fn:   loaderBasicsIsPackage,
	})
	LoaderBasicsType.Dict.Set("create_module", &shimFunction{
		name: "create_module",
		fn:   loaderBasicsCreateModule,
	})
	LoaderBasicsType.Dict.Set("exec_module", &shimFunction{
		name: "exec_module",
		fn:   loaderBasicsExecModule,
	})
}

// frozenImportlibModule is the _frozen_importlib shim module.
var frozenImportlibModule = &ModuleImpl{
	Info: ModuleInfo{
		Name: "_frozen_importlib",
		Doc:  "Core implementation of import.",
	},
	Globals: NewStringDictFromItems(
		DictItem{Key: "ModuleSpec", Value: ModuleSpecType},
		DictItem{Key: "BuiltinImporter", Value: BuiltinImporter},
		DictItem{Key: "FrozenImporter", Value: FrozenImporter},
		DictItem{Key: "_bootstrap_external", Value: None},
	),
	Methods: []*Method{
		MustNewMethod("__import__", shimBuiltinImport, 0, "__import__ builtin for importlib."),
		MustNewMethod("_gcd_import", shimGcdImport, 0, "Import and return the named module."),
		MustNewMethod("_find_spec", shimFindSpec, 0, "Find a module spec on sys.meta_path."),
		MustNewMethod("_resolve_name", shimResolveName, 0, "Resolve a relative module name."),
		MustNewMethod("_exec", shimExec, 0, "Execute a spec in an existing module namespace."),
		MustNewMethod("module_from_spec", shimModuleFromSpec, 0, "Create a module from a spec."),
		MustNewMethod("spec_from_loader", shimSpecFromLoader, 0, "Return a spec for a loader."),
	},
}

// frozenExternalModule is the _frozen_importlib_external shim module.
var frozenExternalModule = &ModuleImpl{
	Info: ModuleInfo{
		Name: "_frozen_importlib_external",
		Doc:  "Core implementation of path-based import.",
	},
	Globals: NewStringDictFromItems(
		DictItem{Key: "SOURCE_SUFFIXES", Value: NewListFromStrings([]string{".py"})},
		DictItem{Key: "BYTECODE_SUFFIXES", Value: NewListFromStrings([]string{".pyc"})},
		DictItem{Key: "EXTENSION_SUFFIXES", Value: NewList()},
		DictItem{Key: "DEBUG_BYTECODE_SUFFIXES", Value: NewListFromStrings([]string{".pyc"})},
		DictItem{Key: "OPTIMIZED_BYTECODE_SUFFIXES", Value: NewListFromStrings([]string{".pyc"})},
		DictItem{Key: "MAGIC_NUMBER", Value: Bytes{0x52, 0x0e, 0x0d, 0x0a}},
		DictItem{Key: "WindowsRegistryFinder", Value: WindowsRegistryFinderType},
		DictItem{Key: "FileFinder", Value: FileFinderType},
		DictItem{Key: "SourceFileLoader", Value: SourceFileLoaderType},
		DictItem{Key: "SourcelessFileLoader", Value: SourcelessFileLoaderType},
		DictItem{Key: "ExtensionFileLoader", Value: ExtensionFileLoaderType},
		DictItem{Key: "AppleFrameworkLoader", Value: AppleFrameworkLoaderType},
		DictItem{Key: "NamespaceLoader", Value: NamespaceLoaderType},
		DictItem{Key: "NamespacePath", Value: NamespacePathType},
		DictItem{Key: "FileLoader", Value: FileLoaderType},
		DictItem{Key: "SourceLoader", Value: SourceLoaderType},
		DictItem{Key: "_LoaderBasics", Value: LoaderBasicsType},
		DictItem{Key: "_bootstrap", Value: None},
	),
	Methods: []*Method{
		// __getattr__ is a module-level hook (PEP 562): moduleGetattr in
		// internal/py/module.go calls it with the attribute name and the Method's
		// Module supplies self.
		MustNewMethod("__getattr__", shimExternalGetattr, 0,
			"Resolve PathFinder dynamically."),
		MustNewMethod("_pack_uint32", shimPackUint32, 0, "Convert a 32-bit integer to little-endian bytes."),
		MustNewMethod("_unpack_uint32", shimUnpackUint32, 0, "Convert 4 little-endian bytes to an integer."),
		MustNewMethod("cache_from_source", shimCacheFromSource, 0, "Return the bytecode cache path for a source path."),
		MustNewMethod("source_from_cache", shimSourceFromCache, 0, "Return the source path for a bytecode cache path."),
		MustNewMethod("decode_source", shimDecodeSource, 0, "Decode source bytes to text."),
		MustNewMethod("spec_from_file_location", shimSpecFromFileLocation, 0, "Return a spec for a file location."),
		MustNewMethod("_get_cached", shimGetCached, 0, "Return the bytecode cache path for path."),
		MustNewMethod("_set_bootstrap_module", shimSetBootstrapModule, 0, "Record the _bootstrap module."),
		MustNewMethod("_install", shimExternalInstall, 0, "Install external importers (no-op in gpython)."),
		MustNewMethod("_get_supported_file_loaders", shimGetSupportedFileLoaders, 0,
			"Return the supported file loader classes and suffixes."),
	},
}

// abcRegister implements the no-op ABCMeta.register on all class objects.
func abcRegister(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var subclass Object
	if err := UnpackTuple(args, kwargs, "register", 1, 1, &subclass); err != nil {
		return nil, err
	}
	return subclass, nil
}

// abcAbstractmethod implements the abc.abstractmethod decorator.
//
// Deviation from CPython 3.15: gpython does not enforce abstract methods; the
// marker __isabstractmethod__ is set when the object has a dictionary.
func abcAbstractmethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var fn Object
	if err := UnpackTuple(args, kwargs, "abstractmethod", 1, 1, &fn); err != nil {
		return nil, err
	}
	if d, ok := fn.(IGetDict); ok {
		dict := d.GetDict()
		dict.Set("__isabstractmethod__", True)
	}
	return fn, nil
}

// abcGetCacheToken implements abc.get_cache_token.
func abcGetCacheToken(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "get_cache_token", 0, 0); err != nil {
		return nil, err
	}
	return Int(0), nil
}

// registerImportlibShims registers the bootstrap shims and the minimal abc
// and types modules the 3.15 importlib source imports.
func registerImportlibShims() {
	initLoaderBasics()
	RegisterModule(frozenImportlibModule)
	RegisterModule(frozenExternalModule)

	// ABCMeta is aliased to type; make type.register accept the virtual
	// subclass registrations importlib.abc performs.
	TypeType.Dict.Set("register", MustNewMethod("register", abcRegister, 0,
		"Register a virtual subclass (no-op shim for abc.ABCMeta.register)."))
	RegisterModule(&ModuleImpl{
		Info: ModuleInfo{
			Name: "abc",
			Doc:  "Minimal abstract base class shim needed by CPython 3.15 importlib.",
		},
		Globals: NewStringDictFromItems(
			DictItem{Key: "ABCMeta", Value: TypeType},
			DictItem{Key: "ABC", Value: ObjectType},
		),
		Methods: []*Method{
			MustNewMethod("abstractmethod", abcAbstractmethod, 0, "A decorator indicating abstract methods."),
			MustNewMethod("get_cache_token", abcGetCacheToken, 0, "Return the current abstract base class cache token."),
		},
	})

	RegisterModule(&ModuleImpl{
		Info: ModuleInfo{
			Name: "types",
			Doc:  "Minimal types shim needed by CPython 3.15 importlib.",
		},
		Globals: NewStringDictFromItems(
			DictItem{Key: "ModuleType", Value: ModuleType},
			DictItem{Key: "FunctionType", Value: FunctionType},
			DictItem{Key: "CodeType", Value: CodeType},
			DictItem{Key: "MethodType", Value: MethodType},
			DictItem{Key: "NoneType", Value: None.Type()},
			DictItem{Key: "GenericAlias", Value: GenericAliasType},
			DictItem{Key: "UnionType", Value: UnionTypeType},
		),
	})

	// Minimal typing shim for the PEP 695 runtime objects phase 28 creates.
	// The full typing module is phase 57; this shim only exposes the four
	// runtime classes and NoDefault so Python code can inspect and construct
	// them under their measured typing names and module.
	RegisterModule(&ModuleImpl{
		Info: ModuleInfo{
			Name: "typing",
			Doc:  "Minimal typing shim exposing the PEP 695 runtime objects; the full module is phase 57.",
		},
		Globals: NewStringDictFromItems(
			DictItem{Key: "TypeAliasType", Value: TypeAliasTypeType},
			DictItem{Key: "TypeVar", Value: TypeVarType},
			DictItem{Key: "ParamSpec", Value: ParamSpecType},
			DictItem{Key: "TypeVarTuple", Value: TypeVarTupleType},
			DictItem{Key: "NoDefault", Value: NoDefault},
		),
	})

	// Minimal string.templatelib shim for the PEP 750 runtime objects phase
	// 31 creates.  The full string package and string.templatelib carry from
	// Lib/ is phase 59; this shim exposes Template, Interpolation and convert
	// under their measured module name so t-strings work and
	// `from string.templatelib import Template, Interpolation` imports.  The
	// parent string module registers an empty __path__ in
	// internal/stdlib/string so this dotted builtin can be found.
	// The dotted name is registered in the frozen table first: the builtin
	// inittab and sys.builtin_module_names must not list a submodule (the
	// generate-stdlib-module-names tool rejects dotted inittab names), while
	// the frozen importer finds a dotted name whose parent package has a
	// __path__.  The ModuleImpl registered next replaces the empty frozen
	// CodeBuf entry with the shim's globals and methods.
	RegisterFrozenModule("string.templatelib", nil, false)
	RegisterModule(&ModuleImpl{
		Info: ModuleInfo{
			Name: "string.templatelib",
			Doc:  "Support for template string literals (t-strings).",
		},
		Globals: NewStringDictFromItems(
			DictItem{Key: "__doc__", Value: String("Support for template string literals (t-strings).")},
			DictItem{Key: "Template", Value: TemplateType},
			DictItem{Key: "Interpolation", Value: InterpolationType},
		),
		Methods: []*Method{
			MustNewMethod("convert", templatelibConvert, 0,
				"Convert *obj* using formatted string literal semantics."),
		},
	})
}

// BuiltinModuleNames returns the sorted names of the builtin modules in the
// inittab, the tuple exposed as sys.builtin_module_names.
//
// Source-registered modules (the 3.15 importlib package) and frozen-table
// entries are excluded, as CPython's builtin_module_names does not list them.
func BuiltinModuleNames() []string {
	entries := Inittab()
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	sort.Strings(names)
	return names
}
