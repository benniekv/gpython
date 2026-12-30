// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// python.Module specifications (CPython's ModuleSpec).
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/python"
)

// ModuleSpecType is the type of a ModuleSpec object.
//
// The type exists so type(mod.__spec__).__name__ is "ModuleSpec" as it is in
// CPython 3.15. ModuleSpec's constructor is NOT reachable from Python yet:
// CPython exposes it as importlib.machinery.ModuleSpec, which lands with
// the finders and loaders in phase 13 and the importlib submodules in
// phase 51. ModuleSpecType.New stays nil until then (calling the type raises
// python.TypeError: cannot create 'ModuleSpec' instances), and Go code builds
// specs with NewModuleSpec.
var ModuleSpecType = python.NewType("ModuleSpec", "The specification for a module, used for loading.")

// ModuleSpec is the specification for a module, used for loading.
//
// The fields mirror CPython 3.15's importlib._bootstrap.ModuleSpec. origin,
// submodule_search_locations, loader_state and cached are Python objects
// (python.None when unset) so the attribute values are directly assignable from
// Python.
type ModuleSpec struct {
	// Name is the fully-qualified module name.
	Name string
	// Loader is the loader object, or python.None for namespace packages.
	Loader python.Object
	// Origin is the file path or "built-in"/"frozen", or python.None.
	Origin python.Object
	// SubmoduleSearchLocations is the __path__ list, or python.None for non-packages.
	SubmoduleSearchLocations python.Object
	// LoaderState is arbitrary state passed from create_module to exec_module.
	LoaderState python.Object
	// Cached is the bytecode cache path, or python.None.
	//
	// CPython 3.15 computes this lazily from origin through
	// _bootstrap_external._get_cached. That computation lands with the
	// loader work in phase 13/51; until then Cached stays python.None unless a
	// caller assigns it, so a source-file module has no __cached__ (which
	// is what CPython 3.15's module object has too).
	Cached python.Object
	// Initializing is python.True while the module body is executing.
	//
	// Deviation from CPython 3.15: the spec table lists _initializing, so
	// the attribute exists here. CPython 3.15.3's ModuleSpec has no
	// _initializing attribute at all (its importlib stores the state
	// elsewhere); probing the oracle raises python.AttributeError.
	Initializing bool
	// SetFileattr says whether __file__ and __cached__ should be set.
	SetFileattr bool
	// UninitializedSubmodules is the list of children being imported.
	UninitializedSubmodules *python.List
}

// NewModuleSpec constructs a ModuleSpec in CPython's argument order:
//
//	ModuleSpec(name, loader, *, origin=python.None, loader_state=python.None,
//	           is_package=python.None)
//
// Go has no keyword arguments, so passing nil for origin, loaderState or
// isPackage means CPython's python.None default. A truthy isPackage allocates the
// empty submodule_search_locations list; python.False and python.None leave it python.None, so
// the Parent method and the __path__ rule match CPython.
//
// The constructor is not reachable from Python: see ModuleSpecType.
func NewModuleSpec(name string, loader, origin, loaderState, isPackage python.Object) *ModuleSpec {
	if loader == nil {
		loader = python.None
	}
	if origin == nil {
		origin = python.None
	}
	if loaderState == nil {
		loaderState = python.None
	}
	s := &ModuleSpec{
		Name:                     name,
		Loader:                   loader,
		Origin:                   origin,
		LoaderState:              loaderState,
		SubmoduleSearchLocations: python.None,
		Cached:                   python.None,
		UninitializedSubmodules:  python.NewList(),
	}
	if isPackage != nil && isPackage != python.None {
		if truth, ok := isPackage.(python.Bool); ok && bool(truth) {
			s.SubmoduleSearchLocations = python.NewList()
		}
	}
	return s
}

// python.Type of this object.
func (s *ModuleSpec) Type() *python.Type {
	return ModuleSpecType
}

// Parent returns the parent package name derived from Name.
//
// CPython's ModuleSpec.parent property is overridden by the package rule:
// for a package (submodule_search_locations is not python.None) the parent is the
// module's own name, so a package's __package__ is itself; for a non-package
// it is the name up to the last dot ('a.b.c' -> 'a.b', 'a' -> ”). The
// brief's "derived from name" rule is the non-package branch.
func (s *ModuleSpec) Parent() string {
	if !isNoneObject(s.SubmoduleSearchLocations) {
		return s.Name
	}
	if i := strings.LastIndex(s.Name, "."); i >= 0 {
		return s.Name[:i]
	}
	return ""
}

// isNoneObject reports whether o is absent or Python's python.None.
func isNoneObject(o python.Object) bool {
	return o == nil || o == python.None
}

// M__repr__ prints the CPython 3.15 ModuleSpec repr:
//
//	ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')
//
// name and loader are always printed; origin and
// submodule_search_locations only when they are not python.None. The oracle's
// __repr__ uses the class __name__ rather than a qualified class name.
func (s *ModuleSpec) M__repr__() (python.Object, error) {
	var b strings.Builder
	b.WriteString("ModuleSpec(name=")
	nameRepr, err := python.ReprAsString(python.String(s.Name))
	if err != nil {
		return nil, err
	}
	b.WriteString(nameRepr)
	b.WriteString(", loader=")
	loaderRepr, err := python.ReprAsString(nonNilOrNone(s.Loader))
	if err != nil {
		return nil, err
	}
	b.WriteString(loaderRepr)
	if !isNoneObject(s.Origin) {
		originRepr, err := python.ReprAsString(s.Origin)
		if err != nil {
			return nil, err
		}
		b.WriteString(", origin=")
		b.WriteString(originRepr)
	}
	if !isNoneObject(s.SubmoduleSearchLocations) {
		locationsRepr, err := python.ReprAsString(s.SubmoduleSearchLocations)
		if err != nil {
			return nil, err
		}
		b.WriteString(", submodule_search_locations=")
		b.WriteString(locationsRepr)
	}
	b.WriteString(")")
	return python.String(b.String()), nil
}

// nonNilOrNone turns a nil Go object field into Python's python.None.
func nonNilOrNone(o python.Object) python.Object {
	if o == nil {
		return python.None
	}
	return o
}

// M__getattr__ exposes the ModuleSpec fields as Python attributes.
//
// CPython's ModuleSpec has no custom attribute machinery: name, loader,
// origin, loader_state, submodule_search_locations and _set_fileattr are
// instance attributes, _uninitialized_submodules is an instance list, and
// cached, parent and has_location are properties. gpython maps all of them
// to Go fields here so the values read back identically.
func (s *ModuleSpec) M__getattr__(name string) (python.Object, error) {
	switch name {
	case "name":
		return python.String(s.Name), nil
	case "loader":
		return nonNilOrNone(s.Loader), nil
	case "origin":
		return nonNilOrNone(s.Origin), nil
	case "submodule_search_locations":
		return nonNilOrNone(s.SubmoduleSearchLocations), nil
	case "loader_state":
		return nonNilOrNone(s.LoaderState), nil
	case "cached":
		return nonNilOrNone(s.Cached), nil
	case "parent":
		return python.String(s.Parent()), nil
	case "_initializing":
		return python.NewBool(s.Initializing), nil
	case "_set_fileattr":
		return python.NewBool(s.SetFileattr), nil
	case "has_location":
		return python.NewBool(s.SetFileattr), nil
	case "_uninitialized_submodules":
		if s.UninitializedSubmodules == nil {
			return python.NewList(), nil
		}
		return s.UninitializedSubmodules, nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'ModuleSpec' object has no attribute '%s'", name)
}

// M__setattr__ assigns the ModuleSpec fields from Python attributes.
//
// Only the real ModuleSpec attributes are accepted. CPython's class has no
// __slots__, so it also permits arbitrary attributes; that is left to
// phase 51, where ModuleSpec becomes a normal Python class.
func (s *ModuleSpec) M__setattr__(name string, value python.Object) (python.Object, error) {
	switch name {
	case "name":
		str, ok := value.(python.String)
		if !ok {
			return nil, specAttrError(name, value)
		}
		s.Name = string(str)
	case "loader":
		s.Loader = nonNilOrNone(value)
	case "origin":
		s.Origin = nonNilOrNone(value)
	case "submodule_search_locations":
		s.SubmoduleSearchLocations = nonNilOrNone(value)
	case "loader_state":
		s.LoaderState = nonNilOrNone(value)
	case "cached":
		s.Cached = nonNilOrNone(value)
	case "_initializing":
		truth, err := boolAttr(name, value)
		if err != nil {
			return nil, err
		}
		s.Initializing = truth
	case "_set_fileattr":
		truth, err := boolAttr(name, value)
		if err != nil {
			return nil, err
		}
		s.SetFileattr = truth
	case "has_location":
		truth, err := boolAttr(name, value)
		if err != nil {
			return nil, err
		}
		s.SetFileattr = truth
	case "_uninitialized_submodules":
		list, ok := value.(*python.List)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "must assign list (not \"%s\") to _uninitialized_submodules", value.Type().Name)
		}
		s.UninitializedSubmodules = list
	case "parent":
		return nil, python.ExceptionNewf(python.AttributeError, "attribute 'parent' of 'ModuleSpec' objects is not writable")
	default:
		return nil, python.ExceptionNewf(python.AttributeError, "'ModuleSpec' object has no attribute '%s'", name)
	}
	return python.None, nil
}

// specAttrError builds the python.TypeError for assigning a non-string module name.
func specAttrError(name string, value python.Object) error {
	return python.ExceptionNewf(python.TypeError, "module.__name__ must be set to a string object")
}

// boolAttr converts a Python value to a Go bool for a boolean ModuleSpec
// attribute.
func boolAttr(name string, value python.Object) (bool, error) {
	truth, err := python.ObjectIsTrue(value)
	if err != nil {
		return false, err
	}
	return truth, nil
}

// Interface checks.
var _ python.Object = (*ModuleSpec)(nil)
var _ python.I__repr__ = (*ModuleSpec)(nil)
var _ python.I__getattr__ = (*ModuleSpec)(nil)
var _ python.I__setattr__ = (*ModuleSpec)(nil)
