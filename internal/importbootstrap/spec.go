// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// pytypes.Module specifications (CPython's ModuleSpec).
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// ModuleSpecType is the type of a ModuleSpec object.
//
// The type exists so type(mod.__spec__).__name__ is "ModuleSpec" as it is in
// CPython 3.15. ModuleSpec's constructor is NOT reachable from Python yet:
// CPython exposes it as importlib.machinery.ModuleSpec, which lands with
// the finders and loaders in phase 13 and the importlib submodules in
// phase 51. ModuleSpecType.New stays nil until then (calling the type raises
// pytypes.TypeError: cannot create 'ModuleSpec' instances), and Go code builds
// specs with NewModuleSpec.
var ModuleSpecType = pytypes.NewType("ModuleSpec", "The specification for a module, used for loading.")

// ModuleSpec is the specification for a module, used for loading.
//
// The fields mirror CPython 3.15's importlib._bootstrap.ModuleSpec. origin,
// submodule_search_locations, loader_state and cached are Python objects
// (pytypes.None when unset) so the attribute values are directly assignable from
// Python.
type ModuleSpec struct {
	// Name is the fully-qualified module name.
	Name string
	// Loader is the loader object, or pytypes.None for namespace packages.
	Loader pytypes.Object
	// Origin is the file path or "built-in"/"frozen", or pytypes.None.
	Origin pytypes.Object
	// SubmoduleSearchLocations is the __path__ list, or pytypes.None for non-packages.
	SubmoduleSearchLocations pytypes.Object
	// LoaderState is arbitrary state passed from create_module to exec_module.
	LoaderState pytypes.Object
	// Cached is the bytecode cache path, or pytypes.None.
	//
	// CPython 3.15 computes this lazily from origin through
	// _bootstrap_external._get_cached. That computation lands with the
	// loader work in phase 13/51; until then Cached stays pytypes.None unless a
	// caller assigns it, so a source-file module has no __cached__ (which
	// is what CPython 3.15's module object has too).
	Cached pytypes.Object
	// Initializing is pytypes.True while the module body is executing.
	//
	// Deviation from CPython 3.15: the spec table lists _initializing, so
	// the attribute exists here. CPython 3.15.3's ModuleSpec has no
	// _initializing attribute at all (its importlib stores the state
	// elsewhere); probing the oracle raises pytypes.AttributeError.
	Initializing bool
	// SetFileattr says whether __file__ and __cached__ should be set.
	SetFileattr bool
	// UninitializedSubmodules is the list of children being imported.
	UninitializedSubmodules *pytypes.List
}

// NewModuleSpec constructs a ModuleSpec in CPython's argument order:
//
//	ModuleSpec(name, loader, *, origin=pytypes.None, loader_state=pytypes.None,
//	           is_package=pytypes.None)
//
// Go has no keyword arguments, so passing nil for origin, loaderState or
// isPackage means CPython's pytypes.None default. A truthy isPackage allocates the
// empty submodule_search_locations list; pytypes.False and pytypes.None leave it pytypes.None, so
// the Parent method and the __path__ rule match CPython.
//
// The constructor is not reachable from Python: see ModuleSpecType.
func NewModuleSpec(name string, loader, origin, loaderState, isPackage pytypes.Object) *ModuleSpec {
	if loader == nil {
		loader = pytypes.None
	}
	if origin == nil {
		origin = pytypes.None
	}
	if loaderState == nil {
		loaderState = pytypes.None
	}
	s := &ModuleSpec{
		Name:                     name,
		Loader:                   loader,
		Origin:                   origin,
		LoaderState:              loaderState,
		SubmoduleSearchLocations: pytypes.None,
		Cached:                   pytypes.None,
		UninitializedSubmodules:  pytypes.NewList(),
	}
	if isPackage != nil && isPackage != pytypes.None {
		if truth, ok := isPackage.(pytypes.Bool); ok && bool(truth) {
			s.SubmoduleSearchLocations = pytypes.NewList()
		}
	}
	return s
}

// pytypes.Type of this object.
func (s *ModuleSpec) Type() *pytypes.Type {
	return ModuleSpecType
}

// Parent returns the parent package name derived from Name.
//
// CPython's ModuleSpec.parent property is overridden by the package rule:
// for a package (submodule_search_locations is not pytypes.None) the parent is the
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

// isNoneObject reports whether o is absent or Python's pytypes.None.
func isNoneObject(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// M__repr__ prints the CPython 3.15 ModuleSpec repr:
//
//	ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')
//
// name and loader are always printed; origin and
// submodule_search_locations only when they are not pytypes.None. The oracle's
// __repr__ uses the class __name__ rather than a qualified class name.
func (s *ModuleSpec) M__repr__() (pytypes.Object, error) {
	var b strings.Builder
	b.WriteString("ModuleSpec(name=")
	nameRepr, err := pytypes.ReprAsString(pytypes.String(s.Name))
	if err != nil {
		return nil, err
	}
	b.WriteString(nameRepr)
	b.WriteString(", loader=")
	loaderRepr, err := pytypes.ReprAsString(nonNilOrNone(s.Loader))
	if err != nil {
		return nil, err
	}
	b.WriteString(loaderRepr)
	if !isNoneObject(s.Origin) {
		originRepr, err := pytypes.ReprAsString(s.Origin)
		if err != nil {
			return nil, err
		}
		b.WriteString(", origin=")
		b.WriteString(originRepr)
	}
	if !isNoneObject(s.SubmoduleSearchLocations) {
		locationsRepr, err := pytypes.ReprAsString(s.SubmoduleSearchLocations)
		if err != nil {
			return nil, err
		}
		b.WriteString(", submodule_search_locations=")
		b.WriteString(locationsRepr)
	}
	b.WriteString(")")
	return pytypes.String(b.String()), nil
}

// nonNilOrNone turns a nil Go object field into Python's pytypes.None.
func nonNilOrNone(o pytypes.Object) pytypes.Object {
	if o == nil {
		return pytypes.None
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
func (s *ModuleSpec) M__getattr__(name string) (pytypes.Object, error) {
	switch name {
	case "name":
		return pytypes.String(s.Name), nil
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
		return pytypes.String(s.Parent()), nil
	case "_initializing":
		return pytypes.NewBool(s.Initializing), nil
	case "_set_fileattr":
		return pytypes.NewBool(s.SetFileattr), nil
	case "has_location":
		return pytypes.NewBool(s.SetFileattr), nil
	case "_uninitialized_submodules":
		if s.UninitializedSubmodules == nil {
			return pytypes.NewList(), nil
		}
		return s.UninitializedSubmodules, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'ModuleSpec' object has no attribute '%s'", name)
}

// M__setattr__ assigns the ModuleSpec fields from Python attributes.
//
// Only the real ModuleSpec attributes are accepted. CPython's class has no
// __slots__, so it also permits arbitrary attributes; that is left to
// phase 51, where ModuleSpec becomes a normal Python class.
func (s *ModuleSpec) M__setattr__(name string, value pytypes.Object) (pytypes.Object, error) {
	switch name {
	case "name":
		str, ok := value.(pytypes.String)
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
		list, ok := value.(*pytypes.List)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "must assign list (not \"%s\") to _uninitialized_submodules", value.Type().Name)
		}
		s.UninitializedSubmodules = list
	case "parent":
		return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "attribute 'parent' of 'ModuleSpec' objects is not writable")
	default:
		return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'ModuleSpec' object has no attribute '%s'", name)
	}
	return pytypes.None, nil
}

// specAttrError builds the pytypes.TypeError for assigning a non-string module name.
func specAttrError(name string, value pytypes.Object) error {
	return pytypes.ExceptionNewf(pytypes.TypeError, "module.__name__ must be set to a string object")
}

// boolAttr converts a Python value to a Go bool for a boolean ModuleSpec
// attribute.
func boolAttr(name string, value pytypes.Object) (bool, error) {
	truth, err := pytypes.ObjectIsTrue(value)
	if err != nil {
		return false, err
	}
	return truth, nil
}

// Interface checks.
var _ pytypes.Object = (*ModuleSpec)(nil)
var _ pytypes.I__repr__ = (*ModuleSpec)(nil)
var _ pytypes.I__getattr__ = (*ModuleSpec)(nil)
var _ pytypes.I__setattr__ = (*ModuleSpec)(nil)
