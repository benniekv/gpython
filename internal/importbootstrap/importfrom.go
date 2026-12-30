// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// fromlist handling, IMPORT_FROM, the import error helpers and the
// builtins.__import__ entry point.
package importbootstrap

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// handleFromList is CPython's _handle_fromlist: for each name in fromlist,
// reject non-strings, expand '*' through __all__ once, skip a name the
// module already has as an attribute, and otherwise import module.name,
// swallowing the pytypes.ModuleNotFoundError when it is for that exact submodule.
func handleFromList(ctx pytypes.Context, module *pytypes.Module, fromlist pytypes.Tuple, recursive bool, opts importOptions) (pytypes.Object, error) {
	modName, _ := moduleNameOf(module)
	for _, item := range fromlist {
		x, ok := item.(pytypes.String)
		if !ok {
			where := "``from list''"
			if recursive {
				where = modName + ".__all__"
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Item in %s must be str, not %s",
				where, item.Type().Name)
		}
		name := string(x)
		if name == "*" {
			if !recursive {
				all, err := pytypes.GetAttrString(module, "__all__")
				if err == nil {
					seq, err := pytypes.SequenceTuple(all)
					if err != nil {
						return nil, err
					}
					if _, err := handleFromList(ctx, module, seq, true, opts); err != nil {
						return nil, err
					}
				} else if !pytypes.IsException(pytypes.AttributeError, err) {
					return nil, err
				}
			}
			continue
		}
		exists, err := moduleHasAttr(module, name)
		if err != nil {
			return nil, err
		}
		if exists {
			// An existing attribute wins: the submodule is not imported.
			continue
		}
		fromName := modName + "." + name
		if _, err := gcdImport(ctx, fromName, nil, 0, opts); err != nil {
			if pytypes.IsException(pytypes.ModuleNotFoundError, err) && importErrorName(err) == fromName &&
				sysModulesNotExplicitNone(ctx, fromName) {
				continue
			}
			return nil, err
		}
	}
	return module, nil
}

// sysModulesNotExplicitNone implements the sys.modules.get(from_name,
// _NEEDS_LOADING) is not pytypes.None test of _handle_fromlist: an absent entry
// returns the non-pytypes.None sentinel and so lets the error be swallowed, while an
// explicit pytypes.None entry re-raises it.
func sysModulesNotExplicitNone(ctx pytypes.Context, name string) bool {
	obj, ok := ctx.Store().LookupSysModule(name)
	if !ok {
		return true
	}
	return !isNoneObject(obj)
}

// ImportFrom implements the IMPORT_FROM opcode's lookup.
//
// It tries getattr(module, name) first, then falls back to
// sys.modules[module.__name__ + "." + name] (the circular relative import
// fix), and finally raises pytypes.ImportError with CPython 3.15's state-dependent
// message and the .name, .path and .name_from attributes.
//
// The fallback uses the sys.modules entry as it is, including pytypes.None and
// non-module values, matching CPython 3.15's PyImport_GetModule; a missing
// entry proceeds to the pytypes.ImportError. A missing or non-string __name__ skips
// the fallback and reports "<unknown module name>". A non-pytypes.AttributeError
// raised while reading __name__ is propagated.
func ImportFrom(ctx pytypes.Context, module pytypes.Object, name string) (pytypes.Object, error) {
	// The PEP 810 lazy proxy check sits at the top of IMPORT_FROM: resolve
	// the proxy, then perform the ordinary attribute lookup on the module.
	if lz, ok := module.(*LazyImport); ok {
		attr, _, err := LazyImportFrom(ctx, lz, name)
		return attr, err
	}
	value, err := pytypes.GetAttrString(module, name)
	if err == nil {
		return value, nil
	}
	if !pytypes.IsException(pytypes.AttributeError, err) {
		return nil, err
	}
	modName, hasModName, err := objectModuleName(module)
	if err != nil {
		return nil, err
	}
	if hasModName {
		fullName := modName + "." + name
		if obj, ok := ctx.Store().LookupSysModule(fullName); ok {
			return obj, nil
		}
	}
	return nil, importFromError(module, name, modName, hasModName)
}

// importFromError builds CPython 3.15's IMPORT_FROM pytypes.ImportError for module.
//
// The message follows ceval.c's _PyEval_ImportFrom: an absent __spec__
// gives "(unknown location)" without consulting __file__; a spec with
// has_location true and a string origin supplies the origin; otherwise a
// gpython module's __file__ is the origin when present. An initializing
// module produces the "partially initialized module ... (most likely due
// to a circular import)" text with the origin in parentheses when known.
// The pytypes.ImportError carries CPython 3.15's .name (the module name, or pytypes.None
// when unknown), .path (the origin, or pytypes.None) and .name_from (the attribute
// name).
//
// Deviation from CPython 3.15: the two "consider renaming" shadowing
// variants are not emitted (see the file comment); the standard-library
// variant needs sys.stdlib_module_names, which does not exist in gpython,
// and the non-stdlib variant needs _PyModule_IsPossiblyShadowing, which is
// not implemented.
func importFromError(module pytypes.Object, attr, modName string, hasModName bool) error {
	origin, hasOrigin, specAbsent, err := importFromErrorOrigin(module)
	if err != nil {
		return err
	}
	initializing := moduleIsInitializing(module)
	quotedAttr := reprName(attr)
	DisplayName := modName
	if !hasModName {
		DisplayName = "<unknown module name>"
	}
	quotedMod := reprName(DisplayName)
	var msg string
	if specAbsent {
		// _PyEval_ImportFrom's spec == NULL path goes straight to the
		// unknown-location message.
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (unknown location)"
	} else if initializing {
		if hasOrigin {
			msg = "cannot import name " + quotedAttr +
				" from partially initialized module " + quotedMod +
				" (most likely due to a circular import) (" + origin + ")"
		} else {
			msg = "cannot import name " + quotedAttr +
				" from partially initialized module " + quotedMod +
				" (most likely due to a circular import)"
		}
	} else if hasOrigin {
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (" + origin + ")"
	} else {
		msg = "cannot import name " + quotedAttr + " from " + quotedMod + " (unknown location)"
	}
	e := pytypes.ExceptionNewf(pytypes.ImportError, "%s", msg)
	if hasModName {
		e.Dict.Set("name", pytypes.String(modName))
	} else {
		e.Dict.Set("name", pytypes.None)
	}
	if hasOrigin {
		e.Dict.Set("path", pytypes.String(origin))
	} else {
		e.Dict.Set("path", pytypes.None)
	}
	e.Dict.Set("name_from", pytypes.String(attr))
	return e
}

// importFromErrorOrigin returns the origin text used by the IMPORT_FROM
// error, whether one exists, whether __spec__ was absent, and any error from
// the attribute lookups.
//
// The order follows CPython 3.15's _PyEval_ImportFrom: an absent __spec__
// returns specAbsent with no origin; otherwise _PyModuleSpec_GetFileOrigin
// uses spec.origin only when spec.has_location is true and origin is a
// string; if that yields no origin, a *pytypes.Module falls back to its __file__
// string (PyModule_Check plus PyModule_GetFilenameObject). A non-module
// object never uses a __file__ fallback, matching CPython.
func importFromErrorOrigin(module pytypes.Object) (origin string, hasOrigin, specAbsent bool, err error) {
	specObj, err := pytypes.GetAttrString(module, "__spec__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return "", false, true, nil
		}
		return "", false, false, err
	}
	if !isNoneObject(specObj) {
		hasLocation, locErr := pytypes.GetAttrString(specObj, "has_location")
		if locErr == nil {
			located, truthErr := pytypes.ObjectIsTrue(hasLocation)
			if truthErr != nil {
				return "", false, false, truthErr
			}
			if located {
				originObj, originErr := pytypes.GetAttrString(specObj, "origin")
				if originErr == nil {
					if s, ok := originObj.(pytypes.String); ok {
						return string(s), true, false, nil
					}
				} else if !pytypes.IsException(pytypes.AttributeError, originErr) {
					return "", false, false, originErr
				}
			}
		} else if !pytypes.IsException(pytypes.AttributeError, locErr) {
			return "", false, false, locErr
		}
	}
	if _, isModule := module.(*pytypes.Module); isModule {
		if fileObj, fileErr := pytypes.GetAttrString(module, "__file__"); fileErr == nil {
			if s, ok := fileObj.(pytypes.String); ok {
				return string(s), true, false, nil
			}
		} else if !pytypes.IsException(pytypes.AttributeError, fileErr) {
			return "", false, false, fileErr
		}
	}
	return "", false, false, nil
}

// moduleIsInitializing reports whether module.__spec__._initializing is true.
func moduleIsInitializing(module pytypes.Object) bool {
	specObj, err := pytypes.GetAttrString(module, "__spec__")
	if err != nil || isNoneObject(specObj) {
		return false
	}
	if spec, ok := specObj.(*ModuleSpec); ok {
		return spec.Initializing
	}
	initObj, err := pytypes.GetAttrString(specObj, "_initializing")
	if err != nil {
		return false
	}
	truth, err := pytypes.ObjectIsTrue(initObj)
	return err == nil && truth
}

// moduleHasPath reports whether module has a __path__ attribute, catching
// only pytypes.AttributeError.
func moduleHasPath(module *pytypes.Module) (bool, error) {
	_, err := pytypes.GetAttrString(module, "__path__")
	if err == nil {
		return true, nil
	}
	if pytypes.IsException(pytypes.AttributeError, err) {
		return false, nil
	}
	return false, err
}

// moduleHasAttr reports whether module has attr, catching only pytypes.AttributeError.
func moduleHasAttr(module pytypes.Object, attr string) (bool, error) {
	_, err := pytypes.GetAttrString(module, attr)
	if err == nil {
		return true, nil
	}
	if pytypes.IsException(pytypes.AttributeError, err) {
		return false, nil
	}
	return false, err
}

// moduleNameOf returns module's __name__ string when present.
func moduleNameOf(module *pytypes.Module) (string, bool) {
	if module == nil {
		return "", false
	}
	obj, ok := module.Globals.Get("__name__")
	if !ok {
		return "", false
	}
	s, ok := obj.(pytypes.String)
	if !ok {
		return "", false
	}
	return string(s), true
}

// objectModuleName reads __name__ from an arbitrary module object.
//
// A missing __name__ or a non-string __name__ returns hasName false; a
// non-pytypes.AttributeError raised by the lookup is returned so ImportFrom can
// propagate it, matching CPython 3.15's PyObject_GetOptionalAttr call.
func objectModuleName(module pytypes.Object) (name string, hasName bool, err error) {
	obj, err := pytypes.GetAttrString(module, "__name__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return "", false, nil
		}
		return "", false, err
	}
	s, ok := obj.(pytypes.String)
	if !ok {
		return "", false, nil
	}
	return string(s), true, nil
}

// importErrorName extracts the .name attribute from an import exception
// (which may be a *pytypes.Exception or an pytypes.ExceptionInfo wrapper).
func importErrorName(err error) string {
	e := exceptionObjectOf(err)
	if e == nil {
		return ""
	}
	if v, ok := e.Dict.Get("name"); ok {
		if s, ok := v.(pytypes.String); ok {
			return string(s)
		}
	}
	return ""
}

// exceptionObjectOf unwraps an error produced by the import pipeline.
func exceptionObjectOf(err error) *pytypes.Exception {
	switch e := err.(type) {
	case *pytypes.Exception:
		return e
	case pytypes.ExceptionInfo:
		if exc, ok := e.Value.(*pytypes.Exception); ok {
			return exc
		}
	}
	return nil
}

// newImportError builds an pytypes.ImportError/pytypes.ModuleNotFoundError with .name and
// .path set. The message is passed as a formatting argument, not the format.
func newImportError(metatype *pytypes.Type, msg, name string, path pytypes.Object) *pytypes.Exception {
	e := pytypes.ExceptionNewf(metatype, "%s", msg)
	if name != "" {
		e.Dict.Set("name", pytypes.String(name))
	} else {
		e.Dict.Set("name", pytypes.None)
	}
	e.Dict.Set("path", nonNilOrNone(path))
	return e
}

// reprName returns the Python repr of a module or attribute name.
func reprName(name string) string {
	if s, err := pytypes.ReprAsString(pytypes.String(name)); err == nil {
		return s
	}
	return "'" + strings.ReplaceAll(name, "'", "\\'") + "'"
}

// partitionFirst returns s up to (not including) the first dot.
func partitionFirst(s string) string {
	if i := strings.Index(s, "."); i >= 0 {
		return s[:i]
	}
	return s
}

// parentName returns name's parent package (empty for a top-level name).
func parentName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i]
	}
	return ""
}

// leafName returns the last component of a dotted module name.
func leafName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// The workings of __import__
//
// __import__(name, globals=pytypes.None, locals=pytypes.None, fromlist=(), level=0)
//
// This function is invoked by the import statement. The fromlist gives the
// names of objects or submodules that should be imported from the module
// given by name. The locals argument is ignored, and globals is used only to
// determine the package context of a relative import (level > 0).
//
// When name is of the form package.module, the top-level package is returned
// unless a non-empty fromlist is given, in which case the named module is
// returned.
//
// Deviation from CPython 3.15: fromlist is converted eagerly to a tuple, so
// a non-iterable fromlist raises pytypes.TypeError even when the imported module is
// not a package; see the file comment.
func BuiltinImport(ctx pytypes.Context, self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict, currentGlobal pytypes.StringDict) (pytypes.Object, error) {
	kwlist := []string{"name", "globals", "locals", "fromlist", "level"}
	var name pytypes.Object
	var globals pytypes.Object = currentGlobal
	var locals pytypes.Object = pytypes.NewStringDict()
	var fromlist pytypes.Object = pytypes.Tuple{}
	var level pytypes.Object = pytypes.Int(0)

	err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|OOOi:__import__", kwlist, &name, &globals, &locals, &fromlist, &level)
	if err != nil {
		return nil, err
	}
	nameStr, ok := name.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "module name must be a string")
	}
	levelObj, ok := level.(pytypes.Int)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__import__() argument 5 must be int, not %s", level.Type().Name)
	}
	levelInt, err := levelObj.GoInt()
	if err != nil {
		return nil, err
	}

	globalsDict := pytypes.NewStringDict()
	if globals != nil && globals != pytypes.None {
		if d, ok := globals.(pytypes.StringDict); ok {
			globalsDict = d
		} else if levelInt > 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "globals must be a dict")
		}
	}
	// locals is ignored.

	fromlistTuple := pytypes.Tuple{}
	if fromlist != nil && fromlist != pytypes.None {
		fromlistTuple, err = pytypes.SequenceTuple(fromlist)
		if err != nil {
			return nil, err
		}
	}

	return ImportModuleLevelObject(ctx, string(nameStr), globalsDict, pytypes.NewStringDict(), fromlistTuple, levelInt)
}
