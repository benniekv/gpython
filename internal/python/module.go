// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module objects

package python

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type ModuleFlags int32

const (
	// ShareModule signals that an embedded module is threadsafe and read-only, meaninging it could be shared across multiple py.Context instances (for efficiency).
	// Otherwise, ModuleImpl will create a separate py.Module instance for each py.Context that imports it.
	// This should be used with extreme caution since any module mutation (write) means possible cross-context data corruption.
	ShareModule ModuleFlags = 0x01

	MainModuleName = "__main__"
)

// ModuleInfo contains info and about a module and can specify flags that affect how it is imported into a py.Context
type ModuleInfo struct {
	Name     string // __name__ (if nil, "__main__" is used)
	Doc      string // __doc__
	FileDesc string // __file__
	Flags    ModuleFlags
}

// ModuleImpl is used for modules that are ready to be imported into a py.Context.
// The model is that a ModuleImpl is read-only and instantiates a Module into a py.Context when imported.
//
// By convention, .Code is executed when a module instance is initialized. If nil,
// then .CodeBuf or .CodeSrc will be auto-compiled to set .Code.
type ModuleImpl struct {
	Info            ModuleInfo
	Methods         []*Method     // Module-bound global method functions
	Globals         StringDict    // Module-bound global variables
	CodeSrc         string        // Module code body (source code to be compiled)
	CodeBuf         []byte        // Module code body (serialized py.Code object)
	Code            *Code         // Module code body
	OnContextClosed func(*Module) // Callback for when a py.Context is closing to release resources
	// embeddedSource marks a ModuleImpl registered by RegisterSourceModule.
	// It is excluded from the builtin inittab and located by the path finder
	// from its virtual file path instead.
	embeddedSource bool
}

// FrozenModuleEntry is one entry of the frozen module table.
//
// It mirrors CPython's struct _frozen (Include/cpython/import.h) without the
// size field, which a Go slice carries. Code is the marshalled bytecode of
// the module, not source, and IsPackage marks a frozen package so its module
// gets __path__.
type FrozenModuleEntry struct {
	Name      string
	Code      []byte
	IsPackage bool
}

// InittabEntry is one entry of the builtin module inittab.
//
// It mirrors CPython's struct _inittab (Include/cpython/import.h): a module
// name and its init function. Init returns a fresh module object; it is the
// create step, so gpython's context-bound initialization (Context.ModuleInit)
// still executes the module body. The import pipeline resolves a builtin
// module from the inittab and executes its registered ModuleImpl directly;
// Init remains the narrow create-only view of the same table.
type InittabEntry struct {
	Name string
	Init func() (*Module, error)
}

// ModuleStore is a container of Module imported into an owning py.Context.
type ModuleStore struct {
	// Registry of installed modules
	modules map[string]*Module
	// sysModules is the Python-visible sys.modules dictionary. It is kept
	// in step with modules: it is the authoritative cache the import
	// pipeline consults, so Python code that edits sys.modules is honoured.
	sysModules StringDict
	// Builtin module
	Builtins *Module
	// this should be the frozen module importlib/_bootstrap.py generated
	// by Modules/_freeze_importlib.c into Python/importlib.h
	Importlib *Module
	// lazyMode is the PEP 810 mode, "normal" (default) or "all".
	lazyMode string
	// lazyFilter is the callable installed by sys.set_lazy_imports_filter,
	// or nil when no filter is set.
	lazyFilter Object
	// lazyModules is the Python-visible sys.lazy_modules set of module names
	// whose import is currently deferred.
	lazyModules *Set
	// lazyPending records pending lazy submodule declarations: parent module
	// name -> child attribute name -> root LazyImport source (nil for a
	// from-import alias registered only for lazy_modules).
	lazyPending map[string]map[string]Object
	// lazyResolving tracks LazyImport proxies being resolved so a cycle
	// raises an ImportError instead of recursing forever.
	lazyResolving map[*LazyImport]bool
}

// RegisterModule records a builtin module implementation in the inittab.
func RegisterModule(module *ModuleImpl) {
	gRuntime.RegisterModule(module)
}

// RegisterFrozenModule records a frozen module in the frozen module table
// and registers its ModuleImpl so the import pipeline finds it.
//
// The import pipeline reads the frozen table directly and gives the module a
// FrozenImporter spec with origin "frozen"; the ModuleImpl carries the
// marshalled code and methods.
func RegisterFrozenModule(name string, code []byte, isPackage bool) {
	gRuntime.mu.Lock()
	if gRuntime.FrozenModules == nil {
		gRuntime.FrozenModules = make(map[string]FrozenModuleEntry)
	}
	gRuntime.FrozenModules[name] = FrozenModuleEntry{
		Name:      name,
		Code:      code,
		IsPackage: isPackage,
	}
	gRuntime.mu.Unlock()
	RegisterModule(&ModuleImpl{
		Info:    ModuleInfo{Name: name},
		CodeBuf: code,
	})
}

// RegisterSourceModule registers a module whose body is Python source carried
// inside the binary (CPython 3.15's importlib package, carried as source by
// the generator in internal/importlib/).
//
// The module is deliberately not a builtin: it is excluded from the inittab
// and reported as not built-in by _imp.is_builtin, matching CPython where
// importlib is a source package. The path finder synthesises a source-file
// spec whose origin is path (an absolute virtual path) and whose loader is a
// SourceFileLoader, so the module has an absolute origin, __file__ and
// __path__ for a package. The body is compiled by gpython's own parser and
// compiler from CodeSrc on first import.
//
// Deviation from CPython 3.15: path is a virtual path inside this binary,
// not a file on disk under the CPython installation prefix.
func RegisterSourceModule(name, path, source string, isPackage bool) {
	if isPackage && !strings.HasSuffix(path, "__init__.py") {
		path = filepath.Join(path, "__init__.py")
	}
	impl := &ModuleImpl{
		Info:           ModuleInfo{Name: name, FileDesc: path},
		CodeSrc:        source,
		embeddedSource: true,
	}
	gRuntime.RegisterModule(impl)
}

// lookupEmbeddedSourceImpl returns the registered embedded-source
// implementation for name, or nil.
func lookupEmbeddedSourceImpl(name string) *ModuleImpl {
	gRuntime.mu.RLock()
	defer gRuntime.mu.RUnlock()
	impl := gRuntime.ModuleImpls[name]
	if impl == nil || !impl.embeddedSource {
		return nil
	}
	return impl
}

// FrozenModules returns the frozen module table, sorted by name.
//
// The returned Code slices are copies so a caller cannot mutate the table.
func FrozenModules() []FrozenModuleEntry {
	gRuntime.mu.RLock()
	entries := make([]FrozenModuleEntry, 0, len(gRuntime.FrozenModules))
	for _, entry := range gRuntime.FrozenModules {
		entry.Code = append([]byte(nil), entry.Code...)
		entries = append(entries, entry)
	}
	gRuntime.mu.RUnlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// Inittab returns the builtin module inittab derived from the module
// implementations registered with RegisterModule, sorted by name.
//
// Frozen modules are excluded: they live in the frozen module table, not the
// builtin inittab. Each Init creates a new module instance with a nil
// Context, matching CPython's PyObject *(*)(void) init function (the create
// step only); Context.ModuleInit is the path that also runs the body.
func Inittab() []InittabEntry {
	gRuntime.mu.RLock()
	entries := make([]InittabEntry, 0, len(gRuntime.ModuleImpls))
	for name, impl := range gRuntime.ModuleImpls {
		if _, frozen := gRuntime.FrozenModules[name]; frozen {
			continue
		}
		if impl.embeddedSource {
			continue
		}
		impl := impl
		entries = append(entries, InittabEntry{
			Name: name,
			Init: func() (*Module, error) {
				return NewModuleStore().NewModule(nil, impl)
			},
		})
	}
	gRuntime.mu.RUnlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// lookupFrozenModule returns the frozen table entry for name, if any.
func lookupFrozenModule(name string) (FrozenModuleEntry, bool) {
	gRuntime.mu.RLock()
	defer gRuntime.mu.RUnlock()
	entry, ok := gRuntime.FrozenModules[name]
	return entry, ok
}

// GetModuleImpl returns the registered module implementation for moduleName.
func GetModuleImpl(moduleName string) *ModuleImpl {
	gRuntime.mu.RLock()
	defer gRuntime.mu.RUnlock()
	impl := gRuntime.ModuleImpls[moduleName]
	return impl
}

// lookupInittabImpl returns the built-in inittab implementation for name.
//
// It is the inittab half of the import pipeline's finder: a name in the
// frozen module table is not a builtin, so it returns nil there. Frozen
// modules are resolved from the frozen table itself, matching CPython's
// separate BuiltinImporter and FrozenImporter finders.
func lookupInittabImpl(name string) *ModuleImpl {
	gRuntime.mu.RLock()
	defer gRuntime.mu.RUnlock()
	if _, frozen := gRuntime.FrozenModules[name]; frozen {
		return nil
	}
	impl := gRuntime.ModuleImpls[name]
	if impl != nil && impl.embeddedSource {
		return nil
	}
	return impl
}

type Runtime struct {
	mu            sync.RWMutex
	ModuleImpls   map[string]*ModuleImpl
	FrozenModules map[string]FrozenModuleEntry
}

var gRuntime = Runtime{
	ModuleImpls:   make(map[string]*ModuleImpl),
	FrozenModules: make(map[string]FrozenModuleEntry),
}

func (rt *Runtime) RegisterModule(impl *ModuleImpl) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.ModuleImpls[impl.Info.Name] = impl
}

func NewModuleStore() *ModuleStore {
	return &ModuleStore{
		modules:       make(map[string]*Module),
		sysModules:    NewStringDict(),
		lazyMode:      "normal",
		lazyModules:   NewSet(),
		lazyPending:   make(map[string]map[string]Object),
		lazyResolving: make(map[*LazyImport]bool),
	}
}

// Module is a runtime instance of a ModuleImpl bound to the py.Context that imported it.
type Module struct {
	ModuleImpl *ModuleImpl // Parent implementation of this Module instance
	Globals    StringDict  // Initialized from ModuleImpl.Globals
	Context    Context     // Parent context that "owns" this Module instance
}

var ModuleType = NewType("module", "module object")

// init makes the module type subclassable, as CPython's module type is.
// CPython's importlib.util declares _LazyModule(types.ModuleType); without
// TPFLAGS_BASETYPE that class statement fails with "type 'module' is not an
// acceptable base type".
func init() {
	ModuleType.Flags |= TPFLAGS_BASETYPE
	// __annotations__ is a data descriptor on module (PEP 649). Measured
	// from CPython 3.15.2/3.15.3: a module's globals hold __annotate__ when
	// the compiler generated one and __annotations__ once cached; reading
	// __annotations__ returns the cached value when present, otherwise calls
	// __annotate__(1) and stores the validated dict, or stores an empty dict.
	// Setting __annotations__ accepts any value and deletes __annotate__;
	// deleting requires the __annotations__ key and also clears __annotate__
	// (PEP 749), otherwise AttributeError("__annotations__").
	ModuleType.Dict.Set("__annotations__", &Property{
		Fget: func(self Object) (Object, error) {
			m := self.(*Module)
			if v, ok := m.Globals.Get("__annotations__"); ok {
				return v, nil
			}
			if af, ok := m.Globals.Get("__annotate__"); ok && !isNoneObject(af) && af != nil {
				dict, err := callAnnotate(af)
				if err != nil {
					return nil, err
				}
				m.Globals.Set("__annotations__", dict)
				return dict, nil
			}
			dict := NewStringDict()
			m.Globals.Set("__annotations__", dict)
			return dict, nil
		},
		Fset: func(self, value Object) error {
			m := self.(*Module)
			m.Globals.Set("__annotations__", value)
			m.Globals.Delete("__annotate__")
			return nil
		},
		Fdel: func(self Object) error {
			m := self.(*Module)
			if _, ok := m.Globals.Get("__annotations__"); !ok {
				return ExceptionNewf(AttributeError, "__annotations__")
			}
			m.Globals.Delete("__annotations__")
			m.Globals.Delete("__annotate__")
			return nil
		},
	})
	// __annotate__ is the PEP 649 annotation function on a module. Reading
	// inserts __annotate__ = None when the key is absent (measured CPython
	// 3.15); setting accepts only a callable or None, and a callable clears
	// the cached __annotations__ global (None keeps it); deletion always
	// raises TypeError "cannot delete __annotate__ attribute".
	ModuleType.Dict.Set("__annotate__", &Property{
		Fget: func(self Object) (Object, error) {
			m := self.(*Module)
			if v, ok := m.Globals.Get("__annotate__"); ok {
				return v, nil
			}
			m.Globals.Set("__annotate__", None)
			return None, nil
		},
		Fset: func(self, value Object) error {
			m := self.(*Module)
			v, err := validateAnnotateValue(value)
			if err != nil {
				return err
			}
			m.Globals.Set("__annotate__", v)
			if !isNoneObject(v) {
				m.Globals.Delete("__annotations__")
			}
			return nil
		},
		Fdel: func(self Object) error {
			return ExceptionNewf(TypeError, "cannot delete __annotate__ attribute")
		},
	})
}

// Type of this object
func (o *Module) Type() *Type {
	return ModuleType
}

func (m *Module) M__repr__() (Object, error) {
	nameObj, ok := m.Globals.Get("__name__")
	name, isStr := nameObj.(String)
	ok = ok && isStr
	if !ok {
		name = "???"
	}
	return String(fmt.Sprintf("<module %s>", string(name))), nil
}

// Get the Dict
func (m *Module) GetDict() StringDict {
	return m.Globals
}

// Calls a named method of a module
func (m *Module) Call(name string, args Tuple, kwargs StringDict) (Object, error) {
	attr, err := GetAttrString(m, name)
	if err != nil {
		return nil, err
	}
	return Call(attr, args, kwargs)
}

// moduleGetattr implements the PEP 562 module attribute fallback.
//
// GetAttrString calls it after the module's Globals dictionary and the
// module type did not provide the attribute. If Globals contains a
// "__getattr__" entry, it is called with the attribute name and its result
// (or error) is returned; a non-callable entry raises the same TypeError
// an ordinary call does. Without an entry the AttributeError matches
// CPython 3.15's module_getattro: "module '<name>' has no attribute
// '<name>'", dropping the quoted module name when __name__ is absent or
// not a string (measured with python3.15 3.15.3).
//
// This is deliberately not an I__getattr__ implementation: GetAttrString
// resolves reflected M__special__ Go methods before the instance
// dictionary, so a Module.M__getattr__ would make `mod.__getattr__`
// return a Go bound method instead of the module's own function in its
// dictionary, unlike CPython.
func (m *Module) moduleGetattr(name string) (Object, error) {
	// __annotations__ and __annotate__ are ModuleType data descriptors since
	// phase 30 (PEP 649); GetAttrString resolves them before this fallback,
	// so a PEP 562 __getattr__ hook is not called for either name.
	// Check the lazy submodule declarations before the PEP 562 fallback,
	// following module_getattro: a pending child is imported and bound into
	// the module dictionary on first attribute access.
	if m.Context != nil {
		if res, handled, err := m.Context.Store().tryLoadLazySubmodule(m.Context, m, name); handled || err != nil {
			return res, err
		}
	}
	if hook, ok := m.Globals.Get("__getattr__"); ok {
		return Call(hook, Tuple{String(name)}, StringDict{})
	}
	if nameObj, ok := m.Globals.Get("__name__"); ok {
		if modname, ok := nameObj.(String); ok {
			return nil, ExceptionNewf(AttributeError, "module '%s' has no attribute '%s'", string(modname), name)
		}
	}
	return nil, ExceptionNewf(AttributeError, "module has no attribute '%s'", name)
}

// Interfaces
var _ IGetDict = (*Module)(nil)

// newModuleSpecForImpl builds the ModuleSpec for a module implementation.
//
// The kind is decided in the order CPython's import system discovers it:
// a name in the frozen module table is frozen (origin "frozen",
// FrozenImporter); a ModuleImpl with a FileDesc is a file module (origin the
// path, SourceFileLoader) and is a package when its file is __init__.py;
// anything else is a builtin (origin "built-in", BuiltinImporter).
//
// The attribute values these branches produce were measured against
// python3.15 (3.15.3) for the phase 10 exit probe:
//
//   - builtin sys: __name__ 'sys', __package__ ”, loader type "type"
//     (BuiltinImporter class, repr <class '_frozen_importlib.BuiltinImporter'>),
//     __spec__ type ModuleSpec, spec.origin 'built-in', spec.parent ”,
//     spec.has_location False, spec.cached/loader_state/submodule_search_locations
//     None, no __file__/__path__/__cached__, __doc__ str (CPython's sys has no
//     __builtins__; the spec table makes gpython set it, see initModuleAttrs).
//   - file modx from a temp dir: loader type "SourceFileLoader", spec.origin
//     the absolute modx.py path, __package__ ”, spec.parent ”,
//     spec.has_location True, __file__ the path, no __path__/__cached__,
//     __doc__ None when the file has no docstring.
//   - frozen module: CPython 3.15's own importlib is NOT frozen (it is a
//     source package with SourceFileLoader, an absolute __init__.py origin,
//     has_location True and __file__ set), so the phase 10 probe cannot match
//     CPython's importlib on loader/origin/__file__. CPython's real frozen
//     modules (importlib._bootstrap, zipimport, __phello__) report origin
//     'frozen', loader type "type" (FrozenImporter class),
//     has_location False, spec.parent ” for a non-package and the package
//     name for a package, and CPython still sets __file__ from the frozen
//     code's filename. The frozen 3.4 importlib blob registered through
//     RegisterFrozenModule had __name__/__package__/spec.parent 'importlib',
//     origin 'frozen', loader type "type", __path__ [] (IsPackage), no __file__
//     (the spec table's fileattr rule) and no __cached__. Since phase 16 the
//     shipped importlib is the 3.15 source package registered with
//     RegisterSourceModule, so it follows the file-module branch with a virtual
//     __file__; the frozen branch remains for other frozen modules.
func newModuleSpecForImpl(name string, impl *ModuleImpl) *ModuleSpec {
	if entry, ok := lookupFrozenModule(name); ok {
		isPackage := Object(None)
		if entry.IsPackage {
			isPackage = True
		}
		spec := NewModuleSpec(name, FrozenImporter, String("frozen"), nil, isPackage)
		if entry.IsPackage {
			spec.SubmoduleSearchLocations = NewList()
		}
		return spec
	}
	if impl.Info.FileDesc != "" {
		return newSourceSpecForPath(name, impl.Info.FileDesc)
	}
	return NewModuleSpec(name, BuiltinImporter, String("built-in"), nil, nil)
}

// newSourceSpecForPath builds a source-file ModuleSpec for name at path.
//
// A file whose base name is __init__.py is a package: its
// submodule_search_locations is the containing directory. SetFileattr is
// true, so __file__ is set from origin, matching CPython's SourceFileLoader.
func newSourceSpecForPath(name, path string) *ModuleSpec {
	isPackage := filepath.Base(path) == "__init__.py"
	isPackageObj := Object(None)
	if isPackage {
		isPackageObj = True
	}
	spec := NewModuleSpec(name,
		NewSourceFileLoader(name, path),
		String(path), nil, isPackageObj)
	if isPackage {
		spec.SubmoduleSearchLocations = NewListFromStrings([]string{
			filepath.Dir(path),
		})
	}
	spec.SetFileattr = true
	return spec
}

// moduleAttrIsNone reports whether the module's attribute name is absent or
// None, which is the "if None" condition of _init_module_attrs.
func moduleAttrIsNone(m *Module, name string) bool {
	v, ok := m.Globals.Get(name)
	return !ok || isNoneObject(v)
}

// initModuleAttrs implements CPython's _init_module_attrs(spec, module,
// override=False) from Lib/importlib/_bootstrap.py, in the attribute order
// and with the conditions of the spec's table
// (specs/01-module-system/02-module-object-model.md):
//
//	__name__      always
//	__loader__    always
//	__package__   when currently None (or override)
//	__spec__      always
//	__path__      when submodule_search_locations is not None
//	__file__      when _set_fileattr and origin is not None
//	__cached__    when _set_fileattr and cached is not None
//	__builtins__  when currently None (or override)
//	__doc__       when currently None (or override), from loader.get_doc(spec)
//
// The builtins module itself never receives __builtins__: it is where the
// builtins dict comes from and CPython 3.15 does not set it on builtins
// either. builtins may be nil when a module is created outside a context.
//
// __name__ and __loader__ are overwritten unconditionally here per the spec
// table; CPython 3.15's Python _init_module_attrs only writes them when they
// are None or override is true, but module_from_spec always calls it on a
// fresh module whose attributes are None, so the observable result for a new
// module is the same.
//
// Other recorded deviations from CPython 3.15's shipped _init_module_attrs:
//   - CPython's function does not set __builtins__ or __doc__ at all: the
//     module's executing code stores __builtins__ and the docstring (which is
//     why CPython's sys and builtins have no __builtins__). This follows the
//     spec table, so a builtin module created here has __builtins__ and a
//     bound-doc builtin has __doc__ from its loader before any code runs.
//   - CPython's _init_module_attrs does not set __cached__; it also only
//     sets __file__ when the attribute is currently None. The spec table's
//     _set_fileattr + origin and _set_fileattr + cached conditions are used
//     here, and cached stays None until phase 13/51 computes _get_cached.
//   - CPython sets __file__ on a frozen module from the frozen code's
//     filename even though the spec has has_location False; the spec table
//     leaves it absent here.
func initModuleAttrs(spec *ModuleSpec, m *Module, builtins *Module, override bool) error {
	// __name__ is always set.
	m.Globals.Set("__name__", String(spec.Name))
	// __loader__ is always set.
	m.Globals.Set("__loader__", nonNilOrNone(spec.Loader))
	// __package__ is only set when the module does not have one yet.
	if override || moduleAttrIsNone(m, "__package__") {
		m.Globals.Set("__package__", String(spec.Parent()))
	}
	// __spec__ is always set.
	m.Globals.Set("__spec__", spec)
	// __path__ exists only for packages.
	if !isNoneObject(spec.SubmoduleSearchLocations) {
		m.Globals.Set("__path__", spec.SubmoduleSearchLocations)
	}
	// __file__ needs both a location sensitive spec and an origin.
	if spec.SetFileattr && !isNoneObject(spec.Origin) {
		m.Globals.Set("__file__", spec.Origin)
	}
	// __cached__ needs both a location sensitive spec and a cached path.
	if spec.SetFileattr && !isNoneObject(spec.Cached) {
		m.Globals.Set("__cached__", spec.Cached)
	}
	// __builtins__ is set when the module has none yet.
	if (override || moduleAttrIsNone(m, "__builtins__")) &&
		builtins != nil && builtins != m {
		m.Globals.Set("__builtins__", builtins.Globals)
	}
	// __doc__ is filled from the loader's GetDoc when it is still None.
	if override || moduleAttrIsNone(m, "__doc__") {
		doc, err := loaderGetDoc(nonNilOrNone(spec.Loader), spec)
		if err != nil {
			return err
		}
		m.Globals.Set("__doc__", nonNilOrNone(doc))
	}
	return nil
}

// NewModule adds a new Module instance to this ModuleStore.
// Each given Method prototype is used to create a new "live" Method bound this the newly created Module.
// This func also sets appropriate module global attribs based on the given ModuleInfo (e.g. __name__).
//
// The special module attributes are set by initModuleAttrs from a fresh
// ModuleSpec, so every module has __spec__, __loader__, __name__ and
// __package__, a package has __path__, and a source file module has __file__.
// Each context gets its own Module, its own Globals and its own ModuleSpec.
//
// A module created as __main__ from a script or the REPL has __spec__ None
// and __package__ None, as CPython 3.15's script __main__ does (measured:
// __loader__ SourceFileLoader, __file__ the script path, __spec__ None,
// __package__ None). Deviation from CPython 3.15: CPython's `python -m`
// gives __main__ a real spec and __package__, but gpython has no -m mode, so
// every __main__ created here is the script/REPL form.
func (store *ModuleStore) NewModule(ctx Context, impl *ModuleImpl) (*Module, error) {
	name := impl.Info.Name
	if name == "" {
		name = MainModuleName
	}
	spec := newModuleSpecForImpl(name, impl)
	return store.newModuleWithSpec(ctx, impl, spec)
}

// newModuleWithSpec creates and registers a Module from impl using spec.
//
// It follows module_from_spec followed by sys.modules insertion: the
// attributes are initialised first, then the module is placed in both the
// store's map and the Python-visible sys.modules. The import pipeline sets
// spec.Initializing before calling so _initializing is True before the
// module becomes visible in sys.modules, as the spec requires. When the
// module is sys, initSysImportState installs its default meta_path,
// path_hooks and path_importer_cache.
func (store *ModuleStore) newModuleWithSpec(ctx Context, impl *ModuleImpl, spec *ModuleSpec) (*Module, error) {
	name := spec.Name
	m := &Module{
		ModuleImpl: impl,
		Globals:    impl.Globals.Copy(),
		Context:    ctx,
	}
	// Insert the methods into the module dictionary. Copy each method and
	// insert each "live" with a pointer back to the module (which can also
	// lead us to the host Context).
	for _, method := range impl.Methods {
		methodInst := new(Method)
		*methodInst = *method
		methodInst.Module = m
		m.Globals.Set(method.Name, methodInst)
	}
	// Make a note of some modules before initialising the attributes so
	// the builtins module is known when its own __builtins__ is considered.
	switch name {
	case "builtins":
		store.Builtins = m
	case "importlib":
		store.Importlib = m
	}
	// A builtin module's docstring belongs to its ModuleImpl (CPython's
	// PyModuleDef.m_doc). loaderGetDoc finds it through the registry; an
	// unregistered ModuleImpl (a test or harness module created directly)
	// has no registry entry, so seed __doc__ from the impl in that case.
	if spec.Loader == BuiltinImporter && impl.Info.Doc != "" && GetModuleImpl(name) != impl {
		m.Globals.Set("__doc__", String(impl.Info.Doc))
	}
	if err := initModuleAttrs(spec, m, store.Builtins, false); err != nil {
		return nil, err
	}
	// CPython's script __main__ has no spec and no package.
	if name == MainModuleName {
		m.Globals.Set("__spec__", None)
		m.Globals.Set("__package__", None)
	}
	// sys.modules is a live dict shared with every sys module instance.
	if name == "sys" {
		m.Globals.Set("modules", store.sysModules)
		// sys.lazy_modules is the per-interpreter set of deferred module
		// names, created with the sys module in CPython's _PySys_Create.
		m.Globals.Set("lazy_modules", store.LazyModules())
		// Install the default import attributes (meta_path, path_hooks and
		// path_importer_cache) as the sys module is created, the way
		// CPython's _bootstrap._install() does at startup.
		if err := initSysImportState(ctx, m); err != nil {
			return nil, err
		}
	}
	store.setModule(name, m)
	return m, nil
}

// setModule records a module in both the Go registry and sys.modules.
func (store *ModuleStore) setModule(name string, m *Module) {
	store.modules[name] = m
	store.sysModules.Set(name, m)
}

// removeModule deletes a module from both the Go registry and sys.modules.
// Used when a module body fails: CPython removes the failed module from
// sys.modules so a later import retries it.
func (store *ModuleStore) removeModule(name string) {
	delete(store.modules, name)
	store.sysModules.Delete(name)
}

// moveSysModuleToEnd pops and reinserts name in sys.modules so the entry
// reflects completion order, as CPython's _load_unlocked does.
func (store *ModuleStore) moveSysModuleToEnd(name string) {
	value, ok := store.sysModules.Get(name)
	if !ok {
		return
	}
	store.sysModules.Delete(name)
	store.sysModules.Set(name, value)
}

// lookupSysModule reads an entry from the Python-visible sys.modules dict.
// It is the authoritative lookup the import pipeline uses, so assignments
// and deletions Python code makes to sys.modules are seen.
func (store *ModuleStore) lookupSysModule(name string) (Object, bool) {
	return store.sysModules.Get(name)
}

// Gets a module
func (store *ModuleStore) GetModule(name string) (*Module, error) {
	m, ok := store.modules[name]
	if !ok {
		return nil, ExceptionNewf(ImportError, "Module '%s' not found", name)
	}
	return m, nil
}

// Gets a module or panics
func (store *ModuleStore) MustGetModule(name string) *Module {
	m, err := store.GetModule(name)
	if err != nil {
		panic(err)
	}
	return m
}

// OnContextClosed signals all module instances that the parent py.Context has closed
func (store *ModuleStore) OnContextClosed() {
	for _, m := range store.modules {
		if m.ModuleImpl.OnContextClosed != nil {
			m.ModuleImpl.OnContextClosed(m)
		}
	}
}
