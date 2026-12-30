// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _LoaderBasics shim, shimFunction, the shim module registrations and the
// shared context/type helpers.
package frozenimportlib

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
)

// isNoneObject reports whether o is absent or Python's None. The package
// keeps its own unexported copy.
func isNoneObject(o python.Object) bool {
	return o == nil || o == python.None
}

// nonNilOrNone turns a nil Go object field into Python's None.
func nonNilOrNone(o python.Object) python.Object {
	if o == nil {
		return python.None
	}
	return o
}

// moduleContextOf returns the Context that owns a module object.
func moduleContextOf(self python.Object) (python.Context, error) {
	if m, ok := self.(*python.Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, python.ExceptionNewf(python.SystemError, "import machine has no context")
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

// newImporterClass builds a loader class object whose repr prints reprText.
func newImporterClass(name, reprText string) *python.Type {
	t := python.NewType(name, "")
	t.Dict.Set("__repr__", python.MustNewMethod("__repr__",
		func(self python.Object, args python.Tuple) (python.Object, error) {
			return python.String(reprText), nil
		}, 0, ""))
	return t
}

// loaderBasicsIsPackage implements _LoaderBasics.is_package(fullname).
//
// Deviation from CPython 3.15: CPython splits the filename on the last dot
// only; gpython uses filepath.Ext, so a filename with no extension behaves
// the same and a dotted directory component is not treated as a suffix.
func loaderBasicsIsPackage(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var fullnameObj python.Object
	if err := python.UnpackTuple(args, kwargs, "is_package", 1, 1, &fullnameObj); err != nil {
		return nil, err
	}
	fullname, ok := fullnameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "is_package() argument must be str, not %s", fullnameObj.Type().Name)
	}
	getFilename, err := python.GetAttrString(self, "get_filename")
	if err != nil {
		return nil, err
	}
	filenameObj, err := python.Call(getFilename, python.Tuple{fullnameObj}, python.StringDict{})
	if err != nil {
		return nil, err
	}
	filename, ok := filenameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "get_filename() must return str, not %s", filenameObj.Type().Name)
	}
	base := filepath.Base(string(filename))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	tail := string(fullname)
	if i := strings.LastIndex(tail, "."); i >= 0 {
		tail = tail[i+1:]
	}
	return python.NewBool(stem == "__init__" && tail != "__init__"), nil
}

// loaderBasicsCreateModule implements _LoaderBasics.create_module(spec).
// CPython's implementation returns python.None to request default module creation.
func loaderBasicsCreateModule(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var spec python.Object
	if err := python.UnpackTuple(args, kwargs, "create_module", 1, 1, &spec); err != nil {
		return nil, err
	}
	return python.None, nil
}

// loaderBasicsExecModule implements _LoaderBasics.exec_module(module).
//
// It calls self.get_code(module.__name__) and runs the returned code object
// in the module's globals, raising python.ImportError when get_code returns python.None
// like CPython 3.15. Deviation from CPython 3.15: the code is executed
// through gpython's module python.Context rather than builtins.exec, and only a
// *py.Module bound to a context can be executed into; CPython accepts any
// module object and also works without a gpython context.
func loaderBasicsExecModule(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var moduleObj python.Object
	if err := python.UnpackTuple(args, kwargs, "exec_module", 1, 1, &moduleObj); err != nil {
		return nil, err
	}
	nameObj, err := python.GetAttrString(moduleObj, "__name__")
	if err != nil {
		return nil, err
	}
	getCode, err := python.GetAttrString(self, "get_code")
	if err != nil {
		return nil, err
	}
	codeObj, err := python.Call(getCode, python.Tuple{nameObj}, python.StringDict{})
	if err != nil {
		return nil, err
	}
	if isNoneObject(codeObj) {
		nameRepr, err := python.ReprAsString(nameObj)
		if err != nil {
			return nil, err
		}
		return nil, python.ExceptionNewf(python.ImportError, "cannot load module %s when get_code() returns None", nameRepr)
	}
	code, ok := codeObj.(*python.Code)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "get_code() must return a code object, not %s", codeObj.Type().Name)
	}
	module, ok := moduleObj.(*python.Module)
	if !ok || module.Context == nil {
		return nil, python.ExceptionNewf(python.TypeError, "exec_module() requires a module bound to a context")
	}
	if _, err := module.Context.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		return nil, err
	}
	return python.None, nil
}

// shimFunction is a Python-visible function backed by a Go implementation.
//
// gpython does not run the descriptor protocol for an attribute read on a
// class object: python.GetAttrString returns the raw class-dictionary entry. A
// *python.Method therefore only works when accessed on an instance. shimFunction
// implements both forms the way a Python function does: accessed on an
// instance it returns a bound callable that prepends the instance, and
// accessed on the class it is itself the callable that takes self as its
// first argument. It exists for the _LoaderBasics methods that importlib.abc
// copies into InspectLoader (exec_module = _LoaderBasics.exec_module).
type shimFunction struct {
	name string
	fn   func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error)
}

// python.Type returns python.FunctionType for a shimFunction, matching a Python function.
func (f *shimFunction) Type() *python.Type {
	return python.FunctionType
}

// M__call__ calls the function unbound: the first positional argument is self.
func (f *shimFunction) M__call__(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if len(args) < 1 {
		return nil, python.ExceptionNewf(python.TypeError, "%s() missing 1 required positional argument: 'self'", f.name)
	}
	return f.fn(args[0], args[1:], kwargs)
}

// M__get__ binds the function to instance when accessed on an object.
func (f *shimFunction) M__get__(instance, owner python.Object) (python.Object, error) {
	if instance == python.None || instance == nil {
		return f, nil
	}
	return &shimBoundFunction{self: instance, fn: f.fn}, nil
}

// shimBoundFunction is a shimFunction bound to an instance.
type shimBoundFunction struct {
	self python.Object
	fn   func(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error)
}

// python.Type returns python.MethodType, matching the bound method a Python function
// produces.
func (b *shimBoundFunction) Type() *python.Type {
	return python.MethodType
}

// M__call__ calls the bound function with self prepended.
func (b *shimBoundFunction) M__call__(args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return b.fn(b.self, args, kwargs)
}

// Interface checks for the shim function objects.
var (
	_ python.Object    = (*shimFunction)(nil)
	_ python.I__call__ = (*shimFunction)(nil)
	_ python.I__get__  = (*shimFunction)(nil)
	_ python.Object    = (*shimBoundFunction)(nil)
	_ python.I__call__ = (*shimBoundFunction)(nil)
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
var frozenImportlibModule = &python.ModuleImpl{
	Info: python.ModuleInfo{
		Name: "_frozen_importlib",
		Doc:  "Core implementation of import.",
	},
	Globals: python.NewStringDictFromItems(
		python.DictItem{Key: "ModuleSpec", Value: importbootstrap.ModuleSpecType},
		python.DictItem{Key: "BuiltinImporter", Value: importbootstrap.BuiltinImporter},
		python.DictItem{Key: "FrozenImporter", Value: importbootstrap.FrozenImporter},
		python.DictItem{Key: "_bootstrap_external", Value: python.None},
	),
	Methods: []*python.Method{
		python.MustNewMethod("__import__", shimBuiltinImport, 0, "__import__ builtin for importlib."),
		python.MustNewMethod("_gcd_import", shimGcdImport, 0, "Import and return the named module."),
		python.MustNewMethod("_find_spec", shimFindSpec, 0, "Find a module spec on sys.meta_path."),
		python.MustNewMethod("_resolve_name", shimResolveName, 0, "Resolve a relative module name."),
		python.MustNewMethod("_exec", shimExec, 0, "Execute a spec in an existing module namespace."),
		python.MustNewMethod("module_from_spec", shimModuleFromSpec, 0, "Create a module from a spec."),
		python.MustNewMethod("spec_from_loader", shimSpecFromLoader, 0, "Return a spec for a loader."),
	},
}

// frozenExternalModule is the _frozen_importlib_external shim module.
var frozenExternalModule = &python.ModuleImpl{
	Info: python.ModuleInfo{
		Name: "_frozen_importlib_external",
		Doc:  "Core implementation of path-based import.",
	},
	Globals: python.NewStringDictFromItems(
		python.DictItem{Key: "SOURCE_SUFFIXES", Value: python.NewListFromStrings([]string{".py"})},
		python.DictItem{Key: "BYTECODE_SUFFIXES", Value: python.NewListFromStrings([]string{".pyc"})},
		python.DictItem{Key: "EXTENSION_SUFFIXES", Value: python.NewList()},
		python.DictItem{Key: "DEBUG_BYTECODE_SUFFIXES", Value: python.NewListFromStrings([]string{".pyc"})},
		python.DictItem{Key: "OPTIMIZED_BYTECODE_SUFFIXES", Value: python.NewListFromStrings([]string{".pyc"})},
		python.DictItem{Key: "MAGIC_NUMBER", Value: python.Bytes{0x52, 0x0e, 0x0d, 0x0a}},
		python.DictItem{Key: "WindowsRegistryFinder", Value: WindowsRegistryFinderType},
		python.DictItem{Key: "FileFinder", Value: importbootstrap.FileFinderType},
		python.DictItem{Key: "SourceFileLoader", Value: importbootstrap.SourceFileLoaderType},
		python.DictItem{Key: "SourcelessFileLoader", Value: importbootstrap.SourcelessFileLoaderType},
		python.DictItem{Key: "ExtensionFileLoader", Value: ExtensionFileLoaderType},
		python.DictItem{Key: "AppleFrameworkLoader", Value: AppleFrameworkLoaderType},
		python.DictItem{Key: "NamespaceLoader", Value: NamespaceLoaderType},
		python.DictItem{Key: "NamespacePath", Value: NamespacePathType},
		python.DictItem{Key: "FileLoader", Value: FileLoaderType},
		python.DictItem{Key: "SourceLoader", Value: SourceLoaderType},
		python.DictItem{Key: "_LoaderBasics", Value: LoaderBasicsType},
		python.DictItem{Key: "_bootstrap", Value: python.None},
	),
	Methods: []*python.Method{
		// __getattr__ is a module-level hook (PEP 562): moduleGetattr in
		// internal/python/module.go calls it with the attribute name and the python.Method's
		// python.Module supplies self.
		python.MustNewMethod("__getattr__", shimExternalGetattr, 0,
			"Resolve PathFinder dynamically."),
		python.MustNewMethod("_pack_uint32", shimPackUint32, 0, "Convert a 32-bit integer to little-endian bytes."),
		python.MustNewMethod("_unpack_uint32", shimUnpackUint32, 0, "Convert 4 little-endian bytes to an integer."),
		python.MustNewMethod("cache_from_source", shimCacheFromSource, 0, "Return the bytecode cache path for a source path."),
		python.MustNewMethod("source_from_cache", shimSourceFromCache, 0, "Return the source path for a bytecode cache path."),
		python.MustNewMethod("decode_source", shimDecodeSource, 0, "Decode source bytes to text."),
		python.MustNewMethod("spec_from_file_location", shimSpecFromFileLocation, 0, "Return a spec for a file location."),
		python.MustNewMethod("_get_cached", shimGetCached, 0, "Return the bytecode cache path for path."),
		python.MustNewMethod("_set_bootstrap_module", shimSetBootstrapModule, 0, "Record the _bootstrap module."),
		python.MustNewMethod("_install", shimExternalInstall, 0, "Install external importers (no-op in gpython)."),
		python.MustNewMethod("_get_supported_file_loaders", shimGetSupportedFileLoaders, 0,
			"Return the supported file loader classes and suffixes."),
	},
}

// abcRegister implements the no-op ABCMeta.register on all class objects.
func abcRegister(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var subclass python.Object
	if err := python.UnpackTuple(args, kwargs, "register", 1, 1, &subclass); err != nil {
		return nil, err
	}
	return subclass, nil
}

// abcAbstractmethod implements the abc.abstractmethod decorator.
//
// Deviation from CPython 3.15: gpython does not enforce abstract methods; the
// marker __isabstractmethod__ is set when the object has a dictionary.
func abcAbstractmethod(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var fn python.Object
	if err := python.UnpackTuple(args, kwargs, "abstractmethod", 1, 1, &fn); err != nil {
		return nil, err
	}
	if d, ok := fn.(python.IGetDict); ok {
		dict := d.GetDict()
		dict.Set("__isabstractmethod__", python.True)
	}
	return fn, nil
}

// abcGetCacheToken implements abc.get_cache_token.
func abcGetCacheToken(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "get_cache_token", 0, 0); err != nil {
		return nil, err
	}
	return python.Int(0), nil
}

// init registers the _frozen_importlib and _frozen_importlib_external shims
// plus the minimal abc, types and typing modules.
func init() {
	registerImportlibShims()
}

// registerImportlibShims registers the bootstrap shims and the minimal abc
// and types modules the 3.15 importlib source imports.
func registerImportlibShims() {
	initLoaderBasics()
	python.RegisterModule(frozenImportlibModule)
	python.RegisterModule(frozenExternalModule)

	// ABCMeta is aliased to type; make type.register accept the virtual
	// subclass registrations importlib.abc performs.
	python.TypeType.Dict.Set("register", python.MustNewMethod("register", abcRegister, 0,
		"Register a virtual subclass (no-op shim for abc.ABCMeta.register)."))
	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "abc",
			Doc:  "Minimal abstract base class shim needed by CPython 3.15 importlib.",
		},
		Globals: python.NewStringDictFromItems(
			python.DictItem{Key: "ABCMeta", Value: python.TypeType},
			python.DictItem{Key: "ABC", Value: python.ObjectType},
		),
		Methods: []*python.Method{
			python.MustNewMethod("abstractmethod", abcAbstractmethod, 0, "A decorator indicating abstract methods."),
			python.MustNewMethod("get_cache_token", abcGetCacheToken, 0, "Return the current abstract base class cache token."),
		},
	})

	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "types",
			Doc:  "Minimal types shim needed by CPython 3.15 importlib.",
		},
		Globals: python.NewStringDictFromItems(
			python.DictItem{Key: "ModuleType", Value: python.ModuleType},
			python.DictItem{Key: "FunctionType", Value: python.FunctionType},
			python.DictItem{Key: "CodeType", Value: python.CodeType},
			python.DictItem{Key: "MethodType", Value: python.MethodType},
			python.DictItem{Key: "NoneType", Value: python.None.Type()},
			python.DictItem{Key: "GenericAlias", Value: python.GenericAliasType},
			python.DictItem{Key: "UnionType", Value: python.UnionTypeType},
		),
	})

	// Minimal typing shim for the PEP 695 runtime objects phase 28 creates.
	// The full typing module is phase 57; this shim only exposes the four
	// runtime classes and python.NoDefault so Python code can inspect and construct
	// them under their measured typing names and module.
	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "typing",
			Doc:  "Minimal typing shim exposing the PEP 695 runtime objects; the full module is phase 57.",
		},
		Globals: python.NewStringDictFromItems(
			python.DictItem{Key: "TypeAliasType", Value: python.TypeAliasTypeType},
			python.DictItem{Key: "TypeVar", Value: python.TypeVarType},
			python.DictItem{Key: "ParamSpec", Value: python.ParamSpecType},
			python.DictItem{Key: "TypeVarTuple", Value: python.TypeVarTupleType},
			python.DictItem{Key: "NoDefault", Value: python.NoDefault},
		),
	})

}

// BuiltinModuleNames returns the sorted names of the builtin modules in the
// inittab, the tuple exposed as sys.builtin_module_names.
//
// Source-registered modules (the 3.15 importlib package) and frozen-table
// entries are excluded, as CPython's builtin_module_names does not list them.
func BuiltinModuleNames() []string {
	entries := python.Inittab()
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	sort.Strings(names)
	return names
}
