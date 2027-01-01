// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module objects

package pytypes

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
	// Import is the per-context state the Go import pipeline owns: the PEP
	// 810 lazy import mode, filter, sys.lazy_modules set and pending and
	// resolving maps. It is created by NewModuleStore; internal/python stores
	// it and internal/importbootstrap reads and updates it.
	Import *ImportState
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

// IsEmbeddedSource reports whether impl was registered by RegisterSourceModule
// rather than as a builtin, frozen or file module.
func (impl *ModuleImpl) IsEmbeddedSource() bool {
	return impl.embeddedSource
}

// LookupEmbeddedSourceImpl returns the registered embedded-source
// implementation for name, or nil.
func LookupEmbeddedSourceImpl(name string) *ModuleImpl {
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
				m := NewBareModule(nil, impl)
				m.Globals.Set("__name__", String(name))
				if impl.Info.Doc != "" {
					m.Globals.Set("__doc__", String(impl.Info.Doc))
				}
				return m, nil
			},
		})
	}
	gRuntime.mu.RUnlock()
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

// LookupFrozenModule returns the frozen table entry for name, if any.
func LookupFrozenModule(name string) (FrozenModuleEntry, bool) {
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

// LookupInittabImpl returns the built-in inittab implementation for name.
//
// It is the inittab half of the import pipeline's finder: a name in the
// frozen module table is not a builtin, so it returns nil there. Frozen
// modules are resolved from the frozen table itself, matching CPython's
// separate BuiltinImporter and FrozenImporter finders.
func LookupInittabImpl(name string) *ModuleImpl {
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
		modules:    make(map[string]*Module),
		sysModules: NewStringDict(),
		Import:     NewImportState(),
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
	// CPython modules expose their namespace dictionary as __dict__. warnings
	// reads sys.__dict__ when it cannot pick a stack frame; returning the
	// module's Globals mapping matches module.__dict__.
	if name == "__dict__" {
		return m.Globals, nil
	}
	// __annotations__ and __annotate__ are ModuleType data descriptors since
	// phase 30 (PEP 649); GetAttrString resolves them before this fallback,
	// so a PEP 562 __getattr__ hook is not called for either name.
	// Check the lazy submodule declarations before the PEP 562 fallback,
	// following module_getattro: a pending child is imported and bound into
	// the module dictionary on first attribute access. The pipeline installs
	// LazyResolve; when it is nil the core behaves as a context with no lazy
	// resolution.
	if m.Context != nil && LazyResolve != nil {
		if res, handled, err := LazyResolve.TryLoadLazySubmodule(m.Context, m, name); handled || err != nil {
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
