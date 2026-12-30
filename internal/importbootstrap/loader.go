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
//
// A SourceFileLoader may be backed by an embedded fs.FS mount registered
// with RegisterEmbeddedPath. Its Path remains the virtual path, and
// get_source, get_data and the load-time source read take bytes from the FS.
// Recorded deviations from CPython 3.15 for an embedded loader:
//   - get_source returns python.None on a read failure (as the disk loader in
//     gpython already does); CPython raises python.ImportError.
//   - get_data maps a virtual path under the mount into fsys and rejects a
//     path outside the mount with python.FileNotFoundError; CPython reads any host
//     path through the loader's FileLoader.get_data.
//   - there is no set_data or write operation because the mount is read-only.

package importbootstrap

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/go-python/gpython/internal/python"
)

// BuiltinImporter is the singleton loader class for builtin modules.
//
// In CPython sys.__loader__ is the class _frozen_importlib.BuiltinImporter
// itself, not an instance, so type(sys.__loader__).__name__ is "type" and
// sys.__loader__.__name__ is "BuiltinImporter". Modelling it as a *python.Type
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
// bare class name. gpython's python.Type has a single Name, so the bare name is
// used for Name (giving the __name__ property) and a __repr__ method gives
// the qualified form CPython prints.
func newImporterClass(name, reprText string) *python.Type {
	t := python.NewType(name, "")
	t.Dict.Set("__repr__", python.MustNewMethod("__repr__",
		func(self python.Object, args python.Tuple) (python.Object, error) {
			return python.String(reprText), nil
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
	// Path is the source file path, also the spec origin. For an embedded
	// mount it is the virtual path (for example /lib/python3.15/x.py).
	Path string
	// fsys, fsRoot and fsPath are set for a loader backed by an embedded
	// read-only filesystem mount; fsys is nil for an on-disk file.
	fsys   fs.FS
	fsRoot string
	fsPath string
}

// SourceFileLoaderType is the type of a SourceFileLoader instance.
var SourceFileLoaderType = python.NewType("SourceFileLoader", "Loader for Python source files.")

// NewSourceFileLoader makes a loader for the named module at path.
func NewSourceFileLoader(name, path string) *SourceFileLoader {
	return &SourceFileLoader{Name: name, Path: path}
}

// newFSFileLoader makes a loader for name whose source is fsPath inside
// fsys, mounted at virtual root fsRoot. virtualPath is the virtual __file__
// and spec origin reported to Python.
func newFSFileLoader(name, virtualPath string, fsys fs.FS, fsRoot, fsPath string) *SourceFileLoader {
	return &SourceFileLoader{
		Name:   name,
		Path:   virtualPath,
		fsys:   fsys,
		fsRoot: fsRoot,
		fsPath: fsPath,
	}
}

// python.Type of this object.
func (l *SourceFileLoader) Type() *python.Type {
	return SourceFileLoaderType
}

// M__repr__ matches CPython's default object repr for a loader instance.
//
// CPython prints <_frozen_importlib_external.SourceFileLoader object at
// 0x...>. The address differs per process, so tests compare type names and
// attribute values, never this repr across interpreters.
func (l *SourceFileLoader) M__repr__() (python.Object, error) {
	return python.String(fmt.Sprintf("<_frozen_importlib_external.SourceFileLoader object at %p>", l)), nil
}

// M__str__ falls back to the repr, as CPython's object.__str__ does.
func (l *SourceFileLoader) M__str__() (python.Object, error) {
	return l.M__repr__()
}

// M__eq__ compares a SourceFileLoader by identity, matching CPython's default
// object equality. linecache._bless_my_loader compares a module's __loader__
// with __spec__.loader, which must be equal for the module's own loader.
func (l *SourceFileLoader) M__eq__(other python.Object) (python.Object, error) {
	o, ok := other.(*SourceFileLoader)
	return python.NewBool(ok && o == l), nil
}

// M__ne__ is the negation of M__eq__.
func (l *SourceFileLoader) M__ne__(other python.Object) (python.Object, error) {
	o, ok := other.(*SourceFileLoader)
	return python.NewBool(!ok || o != l), nil
}

// GetDoc returns the docstring a source loader supplies for spec.
//
// CPython's source loader has no get_doc; executing the module body stores
// the docstring in __doc__. Returning python.None here means _init_module_attrs
// starts __doc__ at python.None and the compiled module's docstring assignment
// replaces it, which matches what CPython 3.15 leaves on a source module
// with no docstring.
func (l *SourceFileLoader) GetDoc(spec *ModuleSpec) (python.Object, error) {
	return python.None, nil
}

// M__getattr__ exposes the loader's name and path attributes.
//
// CPython's SourceFileLoader has both attributes. The rest of the loader
// surface is phase 13.
func (l *SourceFileLoader) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "name":
		return python.String(l.Name), nil
	case "path":
		return python.String(l.Path), nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'SourceFileLoader' object has no attribute '%s'", name)
}

// SourcelessFileLoader loads a module from a compiled .pyc file.
//
// CPython's SourcelessFileLoader is an instance type in
// _frozen_importlib_external. It carries the same Name/Path attributes and
// GetDoc hook as SourceFileLoader; the .pyc reading itself is done by the
// Go import pipeline through python.Context.ResolveAndCompile.
type SourcelessFileLoader struct {
	// Name is the full dotted module name.
	Name string
	// Path is the .pyc file path, also the spec origin.
	Path string
}

// SourcelessFileLoaderType is the type of a SourcelessFileLoader instance.
var SourcelessFileLoaderType = python.NewType("SourcelessFileLoader", "Loader for Python bytecode files.")

// NewSourcelessFileLoader makes a loader for the named module at path.
func NewSourcelessFileLoader(name, path string) *SourcelessFileLoader {
	return &SourcelessFileLoader{Name: name, Path: path}
}

// python.Type of this object.
func (l *SourcelessFileLoader) Type() *python.Type {
	return SourcelessFileLoaderType
}

// M__repr__ matches CPython's default object repr for a loader instance.
func (l *SourcelessFileLoader) M__repr__() (python.Object, error) {
	return python.String(fmt.Sprintf("<_frozen_importlib_external.SourcelessFileLoader object at %p>", l)), nil
}

// M__str__ falls back to the repr.
func (l *SourcelessFileLoader) M__str__() (python.Object, error) {
	return l.M__repr__()
}

// GetDoc returns python.None: a sourceless loader has no source docstring to
// supply before the module body runs.
func (l *SourcelessFileLoader) GetDoc(spec *ModuleSpec) (python.Object, error) {
	return python.None, nil
}

// M__getattr__ exposes the loader's name and path attributes.
func (l *SourcelessFileLoader) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "name":
		return python.String(l.Name), nil
	case "path":
		return python.String(l.Path), nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'SourcelessFileLoader' object has no attribute '%s'", name)
}

// sourceLoaderGetFilename implements SourceFileLoader.get_filename.
func sourceLoaderGetFilename(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'get_filename' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) > 1 {
		return nil, python.ExceptionNewf(python.TypeError, "get_filename() takes at most 1 argument (%d given)", len(args))
	}
	return python.String(loader.Path), nil
}

// sourceLoaderGetSource implements SourceFileLoader.get_source: the file's
// text as a str. A read failure returns python.None rather than CPython's
// python.ImportError so the method can be used from Go without a context. For an
// embedded mount the source bytes come from the mounted fs.FS.
func sourceLoaderGetSource(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'get_source' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "get_source() takes exactly 1 argument (%d given)", len(args))
	}
	data, err := loader.readSourceBytes()
	if err != nil {
		return python.None, nil
	}
	return python.String(data), nil
}

// ReadSourceBytes returns the loader's source bytes from the embedded FS when
// backed, or from disk otherwise. It is exported for the _frozen_importlib
// shim's _exec.
func (l *SourceFileLoader) ReadSourceBytes() ([]byte, error) {
	return l.readSourceBytes()
}

// IsEmbedded reports whether the loader is backed by an embedded read-only
// filesystem mount rather than an on-disk file.
func (l *SourceFileLoader) IsEmbedded() bool {
	return l.fsys != nil
}

// readSourceBytes returns the loader's source bytes from the embedded FS when
// backed, or from disk otherwise.
func (l *SourceFileLoader) readSourceBytes() ([]byte, error) {
	if l.fsys != nil {
		return fs.ReadFile(l.fsys, l.fsPath)
	}
	return os.ReadFile(l.Path)
}

// sourceReadError converts a source-read failure during import into the
// Python exception loadUnlocked raises: python.FileNotFoundError for a missing file
// and python.OSError for any other embedded FS read failure.
func sourceReadError(virtualPath string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return python.ExceptionNewf(python.FileNotFoundError, "No such file or directory: '%s'", virtualPath)
	}
	return python.ExceptionNewf(python.OSError, "%s", err.Error())
}

// sourceLoaderGetData implements SourceFileLoader.get_data(path): the raw
// bytes of path. For an embedded loader path is mapped from the virtual mount
// into fsys; a path outside the mount, a directory or a missing file raises
// python.FileNotFoundError/python.IsADirectoryError/python.OSError. For a disk loader path is read
// directly with the same error mapping.
func sourceLoaderGetData(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'get_data' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "get_data() takes exactly 1 argument (%d given)", len(args))
	}
	pathObj, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "get_data() argument must be str, not %s", args[0].Type().Name)
	}
	data, err := loader.readData(string(pathObj))
	if err != nil {
		return nil, err
	}
	return python.Bytes(data), nil
}

// readData returns the raw bytes at name for get_data, mapping virtual paths
// into an embedded mount and returning the Python I/O exceptions CPython's
// FileLoader.get_data raises.
func (l *SourceFileLoader) readData(name string) ([]byte, error) {
	if l.fsys == nil {
		info, err := os.Stat(name)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, python.ExceptionNewf(python.FileNotFoundError, "No such file or directory: '%s'", name)
			}
			return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
		}
		if info.IsDir() {
			return nil, python.ExceptionNewf(python.IsADirectoryError, "Is a directory: '%s'", name)
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
		}
		return data, nil
	}
	rel, ok := python.RelativeToVirtualRoot(l.fsRoot, name)
	if !ok {
		return nil, python.ExceptionNewf(python.FileNotFoundError, "No such file or directory: '%s'", name)
	}
	if rel == "." || !fs.ValidPath(rel) {
		return nil, python.ExceptionNewf(python.IsADirectoryError, "Is a directory: '%s'", name)
	}
	info, err := fs.Stat(l.fsys, rel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, python.ExceptionNewf(python.FileNotFoundError, "No such file or directory: '%s'", name)
		}
		return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
	}
	if info.IsDir() {
		return nil, python.ExceptionNewf(python.IsADirectoryError, "Is a directory: '%s'", name)
	}
	data, err := fs.ReadFile(l.fsys, rel)
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
	}
	return data, nil
}

// pathBase returns the base name of l.Path with slash semantics for an
// embedded loader and the host separator for a disk loader.
func (l *SourceFileLoader) pathBase() string {
	if l.fsys != nil {
		return path.Base(l.Path)
	}
	return filepath.Base(l.Path)
}

// sourceLoaderIsPackage implements SourceFileLoader.is_package: python.True when
// the loader's path is an __init__.py file.
func sourceLoaderIsPackage(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourceFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'is_package' for 'SourceFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "is_package() takes exactly 1 argument (%d given)", len(args))
	}
	return python.NewBool(loader.pathBase() == "__init__.py"), nil
}

// sourcelessLoaderGetFilename implements SourcelessFileLoader.get_filename.
func sourcelessLoaderGetFilename(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourcelessFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'get_filename' for 'SourcelessFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) > 1 {
		return nil, python.ExceptionNewf(python.TypeError, "get_filename() takes at most 1 argument (%d given)", len(args))
	}
	return python.String(loader.Path), nil
}

// sourcelessLoaderIsPackage implements SourcelessFileLoader.is_package.
func sourcelessLoaderIsPackage(self python.Object, args python.Tuple) (python.Object, error) {
	loader, ok := self.(*SourcelessFileLoader)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "descriptor 'is_package' for 'SourcelessFileLoader' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "is_package() takes exactly 1 argument (%d given)", len(args))
	}
	return python.NewBool(filepath.Base(loader.Path) == "__init__.py"), nil
}

// loaderGetDoc returns the docstring spec's loader supplies for __doc__.
//
// It is the GetDoc(spec) step of the spec's _init_module_attrs table.
// SourceFileLoader implements GetDoc as a Go method. BuiltinImporter and
// FrozenImporter are *python.Type class objects (Go cannot add a method to one
// *python.Type value), so their doc source is dispatched here: a builtin module's
// doc comes from its registered python.ModuleImpl, and a frozen module supplies
// python.None because its docstring is stored by executing its code.
func loaderGetDoc(loader python.Object, spec *ModuleSpec) (python.Object, error) {
	if loader == nil || loader == python.None {
		return python.None, nil
	}
	if l, ok := loader.(interface {
		GetDoc(*ModuleSpec) (python.Object, error)
	}); ok {
		return l.GetDoc(spec)
	}
	if loader == BuiltinImporter {
		if impl := python.GetModuleImpl(spec.Name); impl != nil && impl.Info.Doc != "" {
			return python.String(impl.Info.Doc), nil
		}
		return python.None, nil
	}
	if loader == FrozenImporter {
		return python.None, nil
	}
	return python.None, nil
}

// Interface checks.
var _ python.Object = (*SourceFileLoader)(nil)
var _ python.I__repr__ = (*SourceFileLoader)(nil)
var _ python.I__str__ = (*SourceFileLoader)(nil)
var _ python.I__getattr__ = (*SourceFileLoader)(nil)
var _ python.I__eq__ = (*SourceFileLoader)(nil)
var _ python.I__ne__ = (*SourceFileLoader)(nil)
var _ python.Object = (*SourcelessFileLoader)(nil)
var _ python.I__repr__ = (*SourcelessFileLoader)(nil)
var _ python.I__str__ = (*SourcelessFileLoader)(nil)
var _ python.I__getattr__ = (*SourcelessFileLoader)(nil)
