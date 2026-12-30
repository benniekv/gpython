// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _imp frozen-module and builtin-module helpers.
package imp

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// impFindFrozen implements _imp.find_frozen(name, *, withdata=False).
func impFindFrozen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj pytypes.Object
	var withdataObj pytypes.Object = pytypes.False
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|$p:find_frozen",
		[]string{"name", "withdata"}, &nameObj, &withdataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(pytypes.String))
	entry, ok := pytypes.LookupFrozenModule(name)
	if !ok {
		return pytypes.None, nil
	}
	data := pytypes.Object(pytypes.None)
	if b, _ := withdataObj.(pytypes.Bool); bool(b) {
		data = pytypes.Bytes(append([]byte(nil), entry.Code...))
	}
	return pytypes.Tuple{data, pytypes.NewBool(entry.IsPackage), pytypes.String(name)}, nil
}

// impGetFrozenObject implements _imp.get_frozen_object(name, data=None).
func impGetFrozenObject(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj pytypes.Object
	var dataObj pytypes.Object = pytypes.None
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "U|O:get_frozen_object",
		[]string{"name", "data"}, &nameObj, &dataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(pytypes.String))
	var data []byte
	if !isNoneObject(dataObj) {
		b, ok := dataObj.(pytypes.Bytes)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
		}
		data = append([]byte(nil), []byte(b)...)
	} else {
		entry, ok := pytypes.LookupFrozenModule(name)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No such frozen object named '%s'", name)
		}
		data = append([]byte(nil), entry.Code...)
	}
	if len(data) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No such frozen object named '%s'", name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	impl := &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: name}, CodeBuf: data}
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*pytypes.ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return nil, err
		}
	}
	if impl.Code == nil {
		return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No such frozen object named '%s'", name)
	}
	return impl.Code, nil
}

// impIsFrozenPackage implements _imp.is_frozen_package(name).
func impIsFrozenPackage(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "is_frozen_package", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_frozen_package() argument must be str, not %s", nameObj.Type().Name)
	}
	entry, found := pytypes.LookupFrozenModule(string(name))
	if !found {
		return nil, pytypes.ExceptionNewf(pytypes.ImportError, "No such frozen object named '%s'", string(name))
	}
	return pytypes.NewBool(entry.IsPackage), nil
}

// impCreateBuiltin implements _imp.create_builtin(spec).
func impCreateBuiltin(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var spec pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "create_builtin", 1, 1, &spec); err != nil {
		return nil, err
	}
	nameObj, err := pytypes.GetAttrString(spec, "name")
	if err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "name must be string, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if name == "" {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "%s", "name must not be empty")
	}
	impl := pytypes.LookupInittabImpl(name)
	if impl == nil {
		return nil, importbootstrap.NewImportError(pytypes.ModuleNotFoundError, name+" module not found", name, nil)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	// CPython's create_builtin runs the module init function and returns an
	// independent module object; it is the caller that later puts it in
	// sys.modules. Do the same without registering it in the store.
	m := pytypes.NewBareModule(ctx, impl)
	m.Globals.Set("__name__", pytypes.String(name))
	if store := ctx.Store(); store != nil && store.Builtins != nil && store.Builtins != m {
		m.Globals.Set("__builtins__", store.Builtins.Globals)
	}
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*pytypes.ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return nil, err
		}
	}
	if impl.Code != nil {
		if _, err := ctx.RunCode(impl.Code, m.Globals, m.Globals, nil); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// impInitFrozen implements _imp.init_frozen(name) for the frozen table.
func impInitFrozen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var nameObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "init_frozen", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "init_frozen() argument must be str, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if _, ok := pytypes.LookupFrozenModule(name); !ok {
		return pytypes.None, nil
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	return importbootstrap.ImportModuleLevelObject(ctx, name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
}
