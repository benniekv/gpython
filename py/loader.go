// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Loader objects used by the module object model and the file finder.
//
// CPython's loader classes live in importlib.machinery
// (_frozen_importlib and _frozen_importlib_external). gpython has no
// importlib.machinery package yet (phase 51), so these Go types reproduce
// the observable shape of the loaders a module spec carries: the class
// names, the reprs, the GetDoc(spec) hook the spec's _init_module_attrs
// table uses for __doc__, and the handful of loader methods the finder
// phase needs. The Go import pipeline still drives loading itself.

package py

import (
	"fmt"
	"os"
	"path/filepath"
)

// BuiltinImporter is the singleton loader class for builtin modules.
//
// In CPython sys.__loader__ is the class _frozen_importlib.BuiltinImporter
// itself, not an instance, so type(sys.__loader__).__name__ is "type" and
// sys.__loader__.__name__ is "BuiltinImporter". Modelling it as a *Type
// reproduces both without printing a memory address in the spec repr:
// repr(BuiltinImporter) is "<class '_frozen_importlib.BuiltinImporter'>",
// exactly as CPython 3.15 prints it.
var BuiltinImporter = newImporterClass("BuiltinImporter",
	"<class '_frozen_importlib.BuiltinImporter'>")

// FrozenImporter is the singleton loader class for frozen modules.
//
// Like BuiltinImporter it is a class object, matching CPython's
// _frozen_importlib.FrozenImporter: type(loader).__name__ is "type" and the
// repr is "<class '_frozen_importlib.FrozenImporter'>".
var FrozenImporter = newImporterClass("FrozenImporter",
	"<class '_frozen_importlib.FrozenImporter'>")

// newImporterClass builds a loader class object whose repr prints reprText.
//
// CPython's loader classes carry the defining package in their repr
// (<class '_frozen_importlib.BuiltinImporter'>) while type.__name__ is the
// bare class name. gpython's Type has a single Name, so the bare name is
// used for Name (giving the __name__ property) and a __repr__ method gives
// the qualified form CPython prints.
func newImporterClass(name, reprText string) *Type {
	t := NewType(name, "")
	t.Dict.Set("__repr__", MustNewMethod("__repr__",
		func(self Object, args Tuple) (Object, error) {
			return String(reprText), nil
		}, 0, ""))
	return t
}

// SourceFileLoader loads a module from a Python source file.
//
// CPython's SourceFileLoader is a class in _frozen_importlib_external and a
// module's __loader__ is an instance of it, so
// type(modx.__loader__).__name__ is "SourceFileLoader". The real class,
// with create_module/exec_module/get_source and the rest of the loader API,
// is phase 13; this type only carries the full name and path and the
// GetDoc(spec) hook.
type SourceFileLoader struct {
	// Name is the full dotted module name.
	Name string
	// Path is the source file path, also the spec origin.
	Path string
}

// SourceFileLoaderType is the type of a SourceFileLoader instance.
var SourceFileLoaderType = NewType("SourceFileLoader", "Loader for Python source files.")

// NewSourceFileLoader makes a loader for the named module at path.
func NewSourceFileLoader(name, path string) *SourceFileLoader {
	return &SourceFileLoader{Name: name, Path: path}
}

// Type of this object.
func (l *SourceFileLoader) Type() *Type {
	return SourceFileLoaderType
}

// M__repr__ matches CPython's default object repr for a loader instance.
//
// CPython prints <_frozen_importlib_external.SourceFileLoader object at
// 0x...>. The address differs per process, so tests compare type names and
// attribute values, never this repr across interpreters.
func (l *SourceFileLoader) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<_frozen_importlib_external.SourceFileLoader object at %p>", l)), nil
}

// M__str__ falls back to the repr, as CPython's object.__str__ does.
func (l *SourceFileLoader) M__str__() (Object, error) {
	return l.M__repr__()
}

// GetDoc returns the docstring a source loader supplies for spec.
//
// CPython's source loader has no get_doc; executing the module body stores
// the docstring in __doc__. Returning None here means _init_module_attrs
// starts __doc__ at None and the compiled module's docstring assignment
// replaces it, which matches what CPython 3.15 leaves on a source module
// with no docstring.
func (l *SourceFileLoader) GetDoc(spec *ModuleSpec) (Object, error) {
	return None, nil
}

// M__getattr__ exposes the loader's name and path attributes.
//
// CPython's SourceFileLoader has both attributes. The rest of the loader
// surface is phase 13.
func (l *SourceFileLoader) M__getattr__(name string) (Object, error) {
	switch name {
	case "name":
		return String(l.Name), nil
	case "path":
		return String(l.Path), nil
	}
	return nil, ExceptionNewf(AttributeError, "'SourceFileLoader' object has no attribute '%s'", name)
}

// SourcelessFileLoader loads a module from a compiled .pyc file.
//
// CPython's SourcelessFileLoader is an instance type in
// _frozen_importlib_external. It carries the same Name/Path attributes and
// GetDoc hook as SourceFileLoader; the .pyc reading itself is done by the
// Go import pipeline through Context.ResolveAndCompile.
type SourcelessFileLoader struct {
	// Name is the full dotted module name.
	Name string
	// Path is the .pyc file path, also the spec origin.
	Path string
}

// SourcelessFileLoaderType is the type of a SourcelessFileLoader instance.
var SourcelessFileLoaderType = NewType("SourcelessFileLoader", "Loader for Python bytecode files.")

// NewSourcelessFileLoader makes a loader for the named module at path.
func NewSourcelessFileLoader(name, path string) *SourcelessFileLoader {
	return &SourcelessFileLoader{Name: name, Path: path}
}

// Type of this object.
func (l *SourcelessFileLoader) Type() *Type {
	return SourcelessFileLoaderType
}

// M__repr__ matches CPython's default object repr for a loader instance.
func (l *SourcelessFileLoader) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<_frozen_importlib_external.SourcelessFileLoader object at %p>", l)), nil
}

// M__str__ falls back to the repr.
func (l *SourcelessFileLoader) M__str__() (Object, error) {
	return l.M__repr__()
}

// GetDoc returns None: a sourceless loader has no source docstring to
// supply before the module body runs.
func (l *SourcelessFileLoader) GetDoc(spec *ModuleSpec) (Object, error) {
	return None, nil
}

// M__getattr__ exposes the loader's name and path attributes.
func (l *SourcelessFileLoader) M__getattr__(name string) (Object, error) {
	switch name {
	case "name":
		return String(l.Name), nil
	case "path":
		return String(l.Path), nil
	}
	return nil, ExceptionNewf(AttributeError, "'SourcelessFileLoader' object has no attribute '%s'", name)
}

// sourceLoaderGetFilename implements SourceFileLoader.get_filename.
func sourceLoaderGetFilename(self Object, args Tuple) (Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'get_filename' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "get_filename() takes at most 1 argument (%d given)", len(args))
	}
	return String(loader.Path), nil
}

// sourceLoaderGetSource implements SourceFileLoader.get_source: the file's
// text as a str. A read failure returns None rather than CPython's
// ImportError so the method can be used from Go without a context.
func sourceLoaderGetSource(self Object, args Tuple) (Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'get_source' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "get_source() takes exactly 1 argument (%d given)", len(args))
	}
	data, err := os.ReadFile(loader.Path)
	if err != nil {
		return None, nil
	}
	return String(data), nil
}

// sourceLoaderIsPackage implements SourceFileLoader.is_package: True when
// the loader's path is an __init__.py file.
func sourceLoaderIsPackage(self Object, args Tuple) (Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'is_package' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "is_package() takes exactly 1 argument (%d given)", len(args))
	}
	return NewBool(filepath.Base(loader.Path) == "__init__.py"), nil
}

// sourcelessLoaderGetFilename implements SourcelessFileLoader.get_filename.
func sourcelessLoaderGetFilename(self Object, args Tuple) (Object, error) {
	loader, ok := self.(*SourcelessFileLoader)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'get_filename' for 'SourcelessFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "get_filename() takes at most 1 argument (%d given)", len(args))
	}
	return String(loader.Path), nil
}

// sourcelessLoaderIsPackage implements SourcelessFileLoader.is_package.
func sourcelessLoaderIsPackage(self Object, args Tuple) (Object, error) {
	loader, ok := self.(*SourcelessFileLoader)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'is_package' for 'SourcelessFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "is_package() takes exactly 1 argument (%d given)", len(args))
	}
	return NewBool(filepath.Base(loader.Path) == "__init__.py"), nil
}

// loaderGetDoc returns the docstring spec's loader supplies for __doc__.
//
// It is the GetDoc(spec) step of the spec's _init_module_attrs table.
// SourceFileLoader implements GetDoc as a Go method. BuiltinImporter and
// FrozenImporter are *Type class objects (Go cannot add a method to one
// *Type value), so their doc source is dispatched here: a builtin module's
// doc comes from its registered ModuleImpl, and a frozen module supplies
// None because its docstring is stored by executing its code.
func loaderGetDoc(loader Object, spec *ModuleSpec) (Object, error) {
	if loader == nil || loader == None {
		return None, nil
	}
	if l, ok := loader.(interface {
		GetDoc(*ModuleSpec) (Object, error)
	}); ok {
		return l.GetDoc(spec)
	}
	if loader == BuiltinImporter {
		if impl := GetModuleImpl(spec.Name); impl != nil && impl.Info.Doc != "" {
			return String(impl.Info.Doc), nil
		}
		return None, nil
	}
	if loader == FrozenImporter {
		return None, nil
	}
	return None, nil
}

// Interface checks.
var _ Object = (*SourceFileLoader)(nil)
var _ I__repr__ = (*SourceFileLoader)(nil)
var _ I__str__ = (*SourceFileLoader)(nil)
var _ I__getattr__ = (*SourceFileLoader)(nil)
var _ Object = (*SourcelessFileLoader)(nil)
var _ I__repr__ = (*SourcelessFileLoader)(nil)
var _ I__str__ = (*SourcelessFileLoader)(nil)
var _ I__getattr__ = (*SourcelessFileLoader)(nil)
