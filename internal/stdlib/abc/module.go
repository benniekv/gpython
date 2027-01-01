// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Module registration for _abc and abc.

package abc

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// abcAccelerator is the _abc module: the accelerator functions CPython
// exposes from Modules/_abc.c.
var abcAccelerator = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_abc",
		Doc:  "_abc accelerator module for abc.",
	},
	// The C accelerator has no __builtins__ global; deleting the one
	// initModuleAttrs installs keeps dir(_abc) matching CPython 3.15.
	CodeSrc: "del __builtins__\n",
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("_abc_init", abcInitMethod, 0,
			"Initialize an ABC class: compute __abstractmethods__ and _abc_impl."),
		pytypes.MustNewMethod("_abc_register", abcRegisterMethod, 0,
			"Register a virtual subclass."),
		pytypes.MustNewMethod("_abc_instancecheck", abcInstanceCheckMethod, 0,
			"Check whether an instance is an instance of the ABC."),
		pytypes.MustNewMethod("_abc_subclasscheck", abcSubclassCheckMethod, 0,
			"Check whether a class is a subclass of the ABC."),
		pytypes.MustNewMethod("_get_dump", abcGetDumpMethod, 0,
			"Return the registry, caches and token of an ABC."),
		pytypes.MustNewMethod("_reset_registry", abcResetRegistryMethod, 0,
			"Clear an ABC registry."),
		pytypes.MustNewMethod("_reset_caches", abcResetCachesMethod, 0,
			"Clear an ABC cache."),
		pytypes.MustNewMethod("get_cache_token", abcGetCacheTokenMethod, 0,
			"Return the current ABC cache token."),
	},
}

// abcGetCacheTokenMethod implements _abc.get_cache_token().
func abcGetCacheTokenMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "get_cache_token", 0, 0); err != nil {
		return nil, err
	}
	return pytypes.Int(cacheToken), nil
}

// classArg extracts a class argument for the _abc helpers.
func classArg(name string, arg pytypes.Object) (*pytypes.Type, error) {
	cls, ok := arg.(*pytypes.Type)
	if !ok || !cls.IsClass() {
		return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'%s' object has no attribute '__dict__'", arg.Type().Name)
	}
	return cls, nil
}

// abcInitMethod implements _abc._abc_init(cls).
func abcInitMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var arg pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_abc_init", 1, 1, &arg); err != nil {
		return nil, err
	}
	cls, err := classArg("_abc_init", arg)
	if err != nil {
		return nil, err
	}
	if err := initClass(cls); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// abcRegisterMethod implements _abc._abc_register(cls, subclass).
func abcRegisterMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg, subArg pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_abc_register", 2, 2, &clsArg, &subArg); err != nil {
		return nil, err
	}
	cls, err := classArg("_abc_register", clsArg)
	if err != nil {
		return nil, err
	}
	return registerClass(cls, subArg)
}

// abcInstanceCheckMethod implements _abc._abc_instancecheck(cls, instance).
func abcInstanceCheckMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg, instance pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_abc_instancecheck", 2, 2, &clsArg, &instance); err != nil {
		return nil, err
	}
	cls, err := classArg("_abc_instancecheck", clsArg)
	if err != nil {
		return nil, err
	}
	ok, err := instanceCheck(cls, instance)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(ok), nil
}

// abcSubclassCheckMethod implements _abc._abc_subclasscheck(cls, subclass).
func abcSubclassCheckMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg, sub pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_abc_subclasscheck", 2, 2, &clsArg, &sub); err != nil {
		return nil, err
	}
	cls, err := classArg("_abc_subclasscheck", clsArg)
	if err != nil {
		return nil, err
	}
	ok, err := subclassCheck(cls, sub)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(ok), nil
}

// abcGetDumpMethod implements _abc._get_dump(cls).
func abcGetDumpMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_get_dump", 1, 1, &clsArg); err != nil {
		return nil, err
	}
	cls, err := classArg("_get_dump", clsArg)
	if err != nil {
		return nil, err
	}
	return dump(cls), nil
}

// abcResetRegistryMethod implements _abc._reset_registry(cls).
func abcResetRegistryMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_reset_registry", 1, 1, &clsArg); err != nil {
		return nil, err
	}
	cls, err := classArg("_reset_registry", clsArg)
	if err != nil {
		return nil, err
	}
	resetRegistry(cls)
	return pytypes.None, nil
}

// abcResetCachesMethod implements _abc._reset_caches(cls).
func abcResetCachesMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var clsArg pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_reset_caches", 1, 1, &clsArg); err != nil {
		return nil, err
	}
	cls, err := classArg("_reset_caches", clsArg)
	if err != nil {
		return nil, err
	}
	resetCaches(cls)
	return pytypes.None, nil
}

// abcModule is the Python abc module. Lib/abc.py is a frozen module in
// CPython and is not carried in gpython's Lib tree, so the wrapper source
// lives here.
var abcModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "abc",
		Doc:  "Abstract Base Classes (ABCs) according to PEP 3119.",
	},
	CodeSrc: abcSource,
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.String("Abstract Base Classes (ABCs) according to PEP 3119.")},
	),
}

// abcSource is the Python half of abc, mirroring CPython 3.15's Lib/abc.py.
const abcSource = `__file__ = "/lib/python3.15/abc.py"

from _abc import (
    get_cache_token,
    _abc_init,
    _abc_register,
    _abc_instancecheck,
    _abc_subclasscheck,
    _get_dump,
    _reset_registry,
    _reset_caches,
)


def abstractmethod(funcobj):
    """A decorator indicating abstract methods."""
    funcobj.__isabstractmethod__ = True
    return funcobj


class abstractclassmethod:
    """A decorator indicating abstract classmethods."""
    __isabstractmethod__ = True

    def __init__(self, callable):
        callable.__isabstractmethod__ = True
        self.__func__ = callable

    def __get__(self, instance, owner):
        return self.__func__.__get__(owner, owner)


class abstractstaticmethod:
    """A decorator indicating abstract staticmethods."""
    __isabstractmethod__ = True

    def __init__(self, callable):
        callable.__isabstractmethod__ = True
        self.__func__ = callable

    def __get__(self, instance, owner):
        return self.__func__


class abstractproperty:
    """A decorator indicating abstract properties."""
    __isabstractmethod__ = True

    def __init__(self, fget, fset=None, fdel=None, doc=None):
        self.fget = fget
        self.fset = fset
        self.fdel = fdel
        self.__doc__ = doc or getattr(fget, "__doc__", None)
        self.__isabstractmethod__ = True

    def __get__(self, instance, owner):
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


class ABCMeta(type):

    def __new__(mcls, name, bases, namespace, /, **kwargs):
        cls = super().__new__(mcls, name, bases, namespace, **kwargs)
        _abc_init(cls)
        return cls

    def register(cls, subclass):
        return _abc_register(cls, subclass)

    def __instancecheck__(cls, instance):
        return _abc_instancecheck(cls, instance)

    def __subclasscheck__(cls, subclass):
        return _abc_subclasscheck(cls, subclass)

    def _dump_registry(cls, file=None):
        """Debug helper to print the ABC registry."""
        registry, cache, negative, token = _get_dump(cls)
        print("Class:", cls.__module__, cls.__qualname__, file=file)
        print("Inv. cached:", token, file=file)
        print("Registry:", registry, file=file)
        print("Cache:", cache, file=file)
        print("Negative:", negative, file=file)

    def _abc_registry_clear(cls):
        _reset_registry(cls)

    def _abc_caches_clear(cls):
        _reset_caches(cls)


class ABC(metaclass=ABCMeta):
    """Helper class that provides a standard way to create an ABC using
    inheritance.
    """
    __slots__ = ()


def update_abstractmethods(cls):
    """Recalculate the set of abstract methods of an abstract class."""
    _abc_init(cls)
    return cls
`

// init registers both Python modules.
func init() {
	pytypes.RegisterModule(abcAccelerator)
	pytypes.RegisterModule(abcModule)
}
