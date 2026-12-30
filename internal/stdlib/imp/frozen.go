// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _imp frozen-module and builtin-module helpers.
package imp

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
)

// impFindFrozen implements _imp.find_frozen(name, *, withdata=False).
func impFindFrozen(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var nameObj python.Object
	var withdataObj python.Object = python.False
	if err := python.ParseTupleAndKeywords(args, kwargs, "U|$p:find_frozen",
		[]string{"name", "withdata"}, &nameObj, &withdataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(python.String))
	entry, ok := python.LookupFrozenModule(name)
	if !ok {
		return python.None, nil
	}
	data := python.Object(python.None)
	if b, _ := withdataObj.(python.Bool); bool(b) {
		data = python.Bytes(append([]byte(nil), entry.Code...))
	}
	return python.Tuple{data, python.NewBool(entry.IsPackage), python.String(name)}, nil
}

// impGetFrozenObject implements _imp.get_frozen_object(name, data=None).
func impGetFrozenObject(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var nameObj python.Object
	var dataObj python.Object = python.None
	if err := python.ParseTupleAndKeywords(args, kwargs, "U|O:get_frozen_object",
		[]string{"name", "data"}, &nameObj, &dataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(python.String))
	var data []byte
	if !isNoneObject(dataObj) {
		b, ok := dataObj.(python.Bytes)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
		}
		data = append([]byte(nil), []byte(b)...)
	} else {
		entry, ok := python.LookupFrozenModule(name)
		if !ok {
			return nil, python.ExceptionNewf(python.ImportError, "No such frozen object named '%s'", name)
		}
		data = append([]byte(nil), entry.Code...)
	}
	if len(data) == 0 {
		return nil, python.ExceptionNewf(python.ImportError, "No such frozen object named '%s'", name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	impl := &python.ModuleImpl{Info: python.ModuleInfo{Name: name}, CodeBuf: data}
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*python.ModuleImpl) error
	}); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return nil, err
		}
	}
	if impl.Code == nil {
		return nil, python.ExceptionNewf(python.ImportError, "No such frozen object named '%s'", name)
	}
	return impl.Code, nil
}

// impIsFrozenPackage implements _imp.is_frozen_package(name).
func impIsFrozenPackage(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var nameObj python.Object
	if err := python.UnpackTuple(args, kwargs, "is_frozen_package", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "is_frozen_package() argument must be str, not %s", nameObj.Type().Name)
	}
	entry, found := python.LookupFrozenModule(string(name))
	if !found {
		return nil, python.ExceptionNewf(python.ImportError, "No such frozen object named '%s'", string(name))
	}
	return python.NewBool(entry.IsPackage), nil
}

// impCreateBuiltin implements _imp.create_builtin(spec).
func impCreateBuiltin(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var spec python.Object
	if err := python.UnpackTuple(args, kwargs, "create_builtin", 1, 1, &spec); err != nil {
		return nil, err
	}
	nameObj, err := python.GetAttrString(spec, "name")
	if err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "name must be string, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if name == "" {
		return nil, python.ExceptionNewf(python.ValueError, "%s", "name must not be empty")
	}
	impl := python.LookupInittabImpl(name)
	if impl == nil {
		return nil, importbootstrap.NewImportError(python.ModuleNotFoundError, name+" module not found", name, nil)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	// CPython's create_builtin runs the module init function and returns an
	// independent module object; it is the caller that later puts it in
	// sys.modules. Do the same without registering it in the store.
	m := python.NewBareModule(ctx, impl)
	m.Globals.Set("__name__", python.String(name))
	if store := ctx.Store(); store != nil && store.Builtins != nil && store.Builtins != m {
		m.Globals.Set("__builtins__", store.Builtins.Globals)
	}
	if preparer, ok := ctx.(interface {
		PrepareModuleImpl(*python.ModuleImpl) error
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
func impInitFrozen(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var nameObj python.Object
	if err := python.UnpackTuple(args, kwargs, "init_frozen", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "init_frozen() argument must be str, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if _, ok := python.LookupFrozenModule(name); !ok {
		return python.None, nil
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	return importbootstrap.ImportModuleLevelObject(ctx, name, python.NewStringDict(), python.NewStringDict(), nil, 0)
}
