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
	"github.com/go-python/gpython/internal/pytypes"
)

// isNoneObject reports whether o is absent or Python's None. The package
// keeps its own unexported copy.
func isNoneObject(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// nonNilOrNone turns a nil Go object field into Python's None.
func nonNilOrNone(o pytypes.Object) pytypes.Object {
	if o == nil {
		return pytypes.None
	}
	return o
}

// moduleContextOf returns the Context that owns a module object.
func moduleContextOf(self pytypes.Object) (pytypes.Context, error) {
	if m, ok := self.(*pytypes.Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.SystemError, "import machine has no context")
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

// newImporterClass builds a loader class object whose repr prints reprText.
func newImporterClass(name, reprText string) *pytypes.Type {
	t := pytypes.NewType(name, "")
	t.Dict.Set("__repr__", pytypes.MustNewMethod("__repr__",
		func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
			return pytypes.String(reprText), nil
		}, 0, ""))
	return t
}

// loaderBasicsIsPackage implements _LoaderBasics.is_package(fullname).
//
// Deviation from CPython 3.15: CPython splits the filename on the last dot
// only; gpython uses filepath.Ext, so a filename with no extension behaves
// the same and a dotted directory component is not treated as a suffix.
func loaderBasicsIsPackage(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fullnameObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "is_package", 1, 1, &fullnameObj); err != nil {
		return nil, err
	}
	fullname, ok := fullnameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_package() argument must be str, not %s", fullnameObj.Type().Name)
	}
	getFilename, err := pytypes.GetAttrString(self, "get_filename")
	if err != nil {
		return nil, err
	}
	filenameObj, err := pytypes.Call(getFilename, pytypes.Tuple{fullnameObj}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	filename, ok := filenameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get_filename() must return str, not %s", filenameObj.Type().Name)
	}
	base := filepath.Base(string(filename))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	tail := string(fullname)
	if i := strings.LastIndex(tail, "."); i >= 0 {
		tail = tail[i+1:]
	}
	return pytypes.NewBool(stem == "__init__" && tail != "__init__"), nil
}

// loaderBasicsCreateModule implements _LoaderBasics.create_module(spec).
// CPython's implementation returns pytypes.None to request default module creation.
func loaderBasicsCreateModule(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var spec pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "create_module", 1, 1, &spec); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// loaderBasicsExecModule implements _LoaderBasics.exec_module(module).
//
// It calls self.get_code(module.__name__) and runs the returned code object
// in the module's globals, raising pytypes.ImportError when get_code returns pytypes.None
// like CPython 3.15. Deviation from CPython 3.15: the code is executed
// through gpython's module pytypes.Context rather than builtins.exec, and only a
// *py.Module bound to a context can be executed into; CPython accepts any
// module object and also works without a gpython context.
func loaderBasicsExecModule(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var moduleObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "exec_module", 1, 1, &moduleObj); err != nil {
		return nil, err
	}
	nameObj, err := pytypes.GetAttrString(moduleObj, "__name__")
	if err != nil {
		return nil, err
	}
	getCode, err := pytypes.GetAttrString(self, "get_code")
	if err != nil {
		return nil, err
	}
	codeObj, err := pytypes.Call(getCode, pytypes.Tuple{nameObj}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	if isNoneObject(codeObj) {
		nameRepr, err := pytypes.ReprAsString(nameObj)
		if err != nil {
			return nil, err
		}
		return nil, pytypes.ExceptionNewf(pytypes.ImportError, "cannot load module %s when get_code() returns None", nameRepr)
	}
	code, ok := codeObj.(*pytypes.Code)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get_code() must return a code object, not %s", codeObj.Type().Name)
	}
	module, ok := moduleObj.(*pytypes.Module)
	if !ok || module.Context == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "exec_module() requires a module bound to a context")
	}
	if _, err := module.Context.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// shimFunction is a Python-visible function backed by a Go implementation.
//
// gpython does not run the descriptor protocol for an attribute read on a
// class object: pytypes.GetAttrString returns the raw class-dictionary entry. A
// *pytypes.Method therefore only works when accessed on an instance. shimFunction
// implements both forms the way a Python function does: accessed on an
// instance it returns a bound callable that prepends the instance, and
// accessed on the class it is itself the callable that takes self as its
// first argument. It exists for the _LoaderBasics methods that importlib.abc
// copies into InspectLoader (exec_module = _LoaderBasics.exec_module).
type shimFunction struct {
	name string
	fn   func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error)
}

// pytypes.Type returns pytypes.FunctionType for a shimFunction, matching a Python function.
func (f *shimFunction) Type() *pytypes.Type {
	return pytypes.FunctionType
}

// M__call__ calls the function unbound: the first positional argument is self.
func (f *shimFunction) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() missing 1 required positional argument: 'self'", f.name)
	}
	return f.fn(args[0], args[1:], kwargs)
}

// M__get__ binds the function to instance when accessed on an object.
func (f *shimFunction) M__get__(instance, owner pytypes.Object) (pytypes.Object, error) {
	if instance == pytypes.None || instance == nil {
		return f, nil
	}
	return &shimBoundFunction{self: instance, fn: f.fn}, nil
}

// shimBoundFunction is a shimFunction bound to an instance.
type shimBoundFunction struct {
	self pytypes.Object
	fn   func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error)
}

// pytypes.Type returns pytypes.MethodType, matching the bound method a Python function
// produces.
func (b *shimBoundFunction) Type() *pytypes.Type {
	return pytypes.MethodType
}

// M__call__ calls the bound function with self prepended.
func (b *shimBoundFunction) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return b.fn(b.self, args, kwargs)
}

// Interface checks for the shim function objects.
var (
	_ pytypes.Object    = (*shimFunction)(nil)
	_ pytypes.I__call__ = (*shimFunction)(nil)
	_ pytypes.I__get__  = (*shimFunction)(nil)
	_ pytypes.Object    = (*shimBoundFunction)(nil)
	_ pytypes.I__call__ = (*shimBoundFunction)(nil)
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
var frozenImportlibModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_frozen_importlib",
		Doc:  "Core implementation of import.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "ModuleSpec", Value: importbootstrap.ModuleSpecType},
		pytypes.DictItem{Key: "BuiltinImporter", Value: importbootstrap.BuiltinImporter},
		pytypes.DictItem{Key: "FrozenImporter", Value: importbootstrap.FrozenImporter},
		pytypes.DictItem{Key: "_bootstrap_external", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("__import__", shimBuiltinImport, 0, "__import__ builtin for importlib."),
		pytypes.MustNewMethod("_gcd_import", shimGcdImport, 0, "Import and return the named module."),
		pytypes.MustNewMethod("_find_spec", shimFindSpec, 0, "Find a module spec on sys.meta_path."),
		pytypes.MustNewMethod("_resolve_name", shimResolveName, 0, "Resolve a relative module name."),
		pytypes.MustNewMethod("_exec", shimExec, 0, "Execute a spec in an existing module namespace."),
		pytypes.MustNewMethod("module_from_spec", shimModuleFromSpec, 0, "Create a module from a spec."),
		pytypes.MustNewMethod("spec_from_loader", shimSpecFromLoader, 0, "Return a spec for a loader."),
	},
}

// frozenExternalModule is the _frozen_importlib_external shim module.
var frozenExternalModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_frozen_importlib_external",
		Doc:  "Core implementation of path-based import.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "SOURCE_SUFFIXES", Value: pytypes.NewListFromStrings([]string{".py"})},
		pytypes.DictItem{Key: "BYTECODE_SUFFIXES", Value: pytypes.NewListFromStrings([]string{".pyc"})},
		pytypes.DictItem{Key: "EXTENSION_SUFFIXES", Value: pytypes.NewList()},
		pytypes.DictItem{Key: "DEBUG_BYTECODE_SUFFIXES", Value: pytypes.NewListFromStrings([]string{".pyc"})},
		pytypes.DictItem{Key: "OPTIMIZED_BYTECODE_SUFFIXES", Value: pytypes.NewListFromStrings([]string{".pyc"})},
		pytypes.DictItem{Key: "MAGIC_NUMBER", Value: pytypes.Bytes{0x52, 0x0e, 0x0d, 0x0a}},
		pytypes.DictItem{Key: "WindowsRegistryFinder", Value: WindowsRegistryFinderType},
		pytypes.DictItem{Key: "FileFinder", Value: importbootstrap.FileFinderType},
		pytypes.DictItem{Key: "SourceFileLoader", Value: importbootstrap.SourceFileLoaderType},
		pytypes.DictItem{Key: "SourcelessFileLoader", Value: importbootstrap.SourcelessFileLoaderType},
		pytypes.DictItem{Key: "ExtensionFileLoader", Value: ExtensionFileLoaderType},
		pytypes.DictItem{Key: "AppleFrameworkLoader", Value: AppleFrameworkLoaderType},
		pytypes.DictItem{Key: "NamespaceLoader", Value: NamespaceLoaderType},
		pytypes.DictItem{Key: "NamespacePath", Value: NamespacePathType},
		pytypes.DictItem{Key: "FileLoader", Value: FileLoaderType},
		pytypes.DictItem{Key: "SourceLoader", Value: SourceLoaderType},
		pytypes.DictItem{Key: "_LoaderBasics", Value: LoaderBasicsType},
		pytypes.DictItem{Key: "_bootstrap", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		// __getattr__ is a module-level hook (PEP 562): moduleGetattr in
		// internal/pytypes/module.go calls it with the attribute name and the pytypes.Method's
		// pytypes.Module supplies self.
		pytypes.MustNewMethod("__getattr__", shimExternalGetattr, 0,
			"Resolve PathFinder dynamically."),
		pytypes.MustNewMethod("_pack_uint32", shimPackUint32, 0, "Convert a 32-bit integer to little-endian bytes."),
		pytypes.MustNewMethod("_unpack_uint32", shimUnpackUint32, 0, "Convert 4 little-endian bytes to an integer."),
		pytypes.MustNewMethod("cache_from_source", shimCacheFromSource, 0, "Return the bytecode cache path for a source path."),
		pytypes.MustNewMethod("source_from_cache", shimSourceFromCache, 0, "Return the source path for a bytecode cache path."),
		pytypes.MustNewMethod("decode_source", shimDecodeSource, 0, "Decode source bytes to text."),
		pytypes.MustNewMethod("spec_from_file_location", shimSpecFromFileLocation, 0, "Return a spec for a file location."),
		pytypes.MustNewMethod("_get_cached", shimGetCached, 0, "Return the bytecode cache path for path."),
		pytypes.MustNewMethod("_set_bootstrap_module", shimSetBootstrapModule, 0, "Record the _bootstrap module."),
		pytypes.MustNewMethod("_install", shimExternalInstall, 0, "Install external importers (no-op in gpython)."),
		pytypes.MustNewMethod("_get_supported_file_loaders", shimGetSupportedFileLoaders, 0,
			"Return the supported file loader classes and suffixes."),
	},
}

// abcRegister implements ABCMeta.register on all class objects. The relation
// is recorded in the pytypes virtual-subclass registry so issubclass and
// isinstance see it (phase 52 added the registry for the _io ABCs); gpython
// still does not enforce abstract methods or subclass hooks.
func abcRegister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var subclass pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "register", 1, 1, &subclass); err != nil {
		return nil, err
	}
	if base, ok := self.(*pytypes.Type); ok {
		if sub, ok := subclass.(*pytypes.Type); ok {
			pytypes.RegisterVirtualSubclass(base, sub)
		}
	}
	return subclass, nil
}

// abcAbstractmethod implements the abc.abstractmethod decorator.
//
// Deviation from CPython 3.15: gpython does not enforce abstract methods; the
// marker __isabstractmethod__ is set when the object has a dictionary.
func abcAbstractmethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var fn pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "abstractmethod", 1, 1, &fn); err != nil {
		return nil, err
	}
	if d, ok := fn.(pytypes.IGetDict); ok {
		dict := d.GetDict()
		dict.Set("__isabstractmethod__", pytypes.True)
	}
	return fn, nil
}

// abcGetCacheToken implements abc.get_cache_token.
func abcGetCacheToken(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "get_cache_token", 0, 0); err != nil {
		return nil, err
	}
	return pytypes.Int(0), nil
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
	pytypes.RegisterModule(frozenImportlibModule)
	pytypes.RegisterModule(frozenExternalModule)

	// ABCMeta is aliased to type; make type.register accept the virtual
	// subclass registrations importlib.abc performs.
	pytypes.TypeType.Dict.Set("register", pytypes.MustNewMethod("register", abcRegister, 0,
		"Register a virtual subclass (abc.ABCMeta.register shim)."))
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "abc",
			Doc:  "Minimal abstract base class shim needed by CPython 3.15 importlib.",
		},
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "ABCMeta", Value: pytypes.TypeType},
			pytypes.DictItem{Key: "ABC", Value: pytypes.ObjectType},
		),
		Methods: []*pytypes.Method{
			pytypes.MustNewMethod("abstractmethod", abcAbstractmethod, 0, "A decorator indicating abstract methods."),
			pytypes.MustNewMethod("get_cache_token", abcGetCacheToken, 0, "Return the current abstract base class cache token."),
		},
	})

	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "types",
			Doc:  "Minimal types shim needed by CPython 3.15 importlib, enum and re.",
		},
		// DynamicClassAttribute is the Python descriptor enum.property derives
		// from; MappingProxyType is the Go mappingproxy pulled forward with
		// pytypes.MappingProxy for phase 54 (re.Pattern.groupindex) and phase 56.
		CodeSrc: typesDynamicClassAttributeSrc,
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "ModuleType", Value: pytypes.ModuleType},
			pytypes.DictItem{Key: "FunctionType", Value: pytypes.FunctionType},
			pytypes.DictItem{Key: "CodeType", Value: pytypes.CodeType},
			pytypes.DictItem{Key: "MethodType", Value: pytypes.MethodType},
			pytypes.DictItem{Key: "NoneType", Value: pytypes.None.Type()},
			pytypes.DictItem{Key: "GenericAlias", Value: pytypes.GenericAliasType},
			pytypes.DictItem{Key: "UnionType", Value: pytypes.UnionTypeType},
			pytypes.DictItem{Key: "MappingProxyType", Value: pytypes.MappingProxyType},
		),
	})

	// Minimal typing shim for the PEP 695 runtime objects phase 28 creates.
	// The full typing module is phase 57; this shim only exposes the four
	// runtime classes and pytypes.NoDefault so Python code can inspect and construct
	// them under their measured typing names and module.
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "typing",
			Doc:  "Minimal typing shim exposing the PEP 695 runtime objects; the full module is phase 57.",
		},
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "TypeAliasType", Value: pytypes.TypeAliasTypeType},
			pytypes.DictItem{Key: "TypeVar", Value: pytypes.TypeVarType},
			pytypes.DictItem{Key: "ParamSpec", Value: pytypes.ParamSpecType},
			pytypes.DictItem{Key: "TypeVarTuple", Value: pytypes.TypeVarTupleType},
			pytypes.DictItem{Key: "NoDefault", Value: pytypes.NoDefault},
		),
	})

}

// typesDynamicClassAttributeSrc defines types.DynamicClassAttribute in
// Python, matching CPython 3.15's Lib/types.py descriptor surface as far as
// enum.property needs it (fget/fset/fdel, __get__, __set__, __delete__,
// getter/setter/deleter). The full types module is phase 56.
const typesDynamicClassAttributeSrc = `__doc__ = "Minimal types shim needed by CPython 3.15 importlib, enum and re."

class DynamicClassAttribute:
    def __init__(self, fget=None, fset=None, fdel=None, doc=None):
        self.fget = fget
        self.fset = fset
        self.fdel = fdel
        self.__doc__ = doc or getattr(fget, "__doc__", None)
        self.__isabstractmethod__ = getattr(fget, "__isabstractmethod__", False)

    def __get__(self, instance, ownerclass=None):
        if instance is None:
            return self
        if self.fget is None:
            raise AttributeError("unreadable attribute")
        return self.fget(instance)

    def __set__(self, instance, value):
        if self.fset is None:
            raise AttributeError("can't set attribute")
        self.fset(instance, value)

    def __delete__(self, instance):
        if self.fdel is None:
            raise AttributeError("can't delete attribute")
        self.fdel(instance)

    def getter(self, fget):
        return type(self)(fget, self.fset, self.fdel, self.__doc__)

    def setter(self, fset):
        return type(self)(self.fget, fset, self.fdel, self.__doc__)

    def deleter(self, fdel):
        return type(self)(self.fget, self.fset, fdel, self.__doc__)
`

// BuiltinModuleNames returns the sorted names of the builtin modules in the
// inittab, the tuple exposed as sys.builtin_module_names.
//
// Source-registered modules (the 3.15 importlib package) and frozen-table
// entries are excluded, as CPython's builtin_module_names does not list them.
func BuiltinModuleNames() []string {
	entries := pytypes.Inittab()
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name)
	}
	sort.Strings(names)
	return names
}
