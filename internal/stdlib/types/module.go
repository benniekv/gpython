// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _types and types module definitions.

package types

import (
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/pytypes"
)

// Placeholder type objects for the CPython concrete types gpython does not
// have yet. They give the names in types and _types the measured CPython
// spelling and module.
var (
	builtinFunctionType       = pytypes.NewTypeInModule("builtin_function_or_method", "builtins", "built-in function or method")
	classMethodDescriptorType = pytypes.NewTypeInModule("classmethod_descriptor", "builtins", "classmethod descriptor")
	getSetDescriptorType      = pytypes.NewTypeInModule("getset_descriptor", "builtins", "getset descriptor")
	memberDescriptorType      = pytypes.NewTypeInModule("member_descriptor", "builtins", "member descriptor")
	methodDescriptorType      = pytypes.NewTypeInModule("method_descriptor", "builtins", "method descriptor")
	methodWrapperType         = pytypes.NewTypeInModule("method-wrapper", "builtins", "method-wrapper")
	wrapperDescriptorType     = pytypes.NewTypeInModule("wrapper_descriptor", "builtins", "wrapper descriptor")
	capsuleType               = pytypes.NewTypeInModule("PyCapsule", "builtins", "Capsule objects let you wrap a C void * pointer.")
	lazyImportType            = pytypes.NewTypeInModule("lazy_import", "builtins", "lazy import proxy")
	notImplementedType        = pytypes.NewTypeInModule("NotImplementedType", "builtins", "The type of NotImplemented.")
)

// typesAccelerator is the _types module: type objects plus SimpleNamespace
// (defined in typesSource).
var typesAccelerator = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_types",
		Doc:  "Define names for built-in types that aren't directly accessible as a builtin.",
	},
	CodeSrc: typesAcceleratorSource,
	Globals: typesAcceleratorGlobals(),
}

// typesAcceleratorGlobals builds the type object globals for _types.
func typesAcceleratorGlobals() pytypes.StringDict {
	return pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "AsyncGeneratorType", Value: pyexec.AsyncGeneratorType},
		pytypes.DictItem{Key: "BuiltinFunctionType", Value: builtinFunctionType},
		pytypes.DictItem{Key: "BuiltinMethodType", Value: builtinFunctionType},
		pytypes.DictItem{Key: "CapsuleType", Value: capsuleType},
		pytypes.DictItem{Key: "CellType", Value: pytypes.CellType},
		pytypes.DictItem{Key: "ClassMethodDescriptorType", Value: classMethodDescriptorType},
		pytypes.DictItem{Key: "CodeType", Value: pytypes.CodeType},
		pytypes.DictItem{Key: "CoroutineType", Value: pyexec.CoroutineType},
		pytypes.DictItem{Key: "EllipsisType", Value: pytypes.EllipsisTypeType},
		pytypes.DictItem{Key: "FrameLocalsProxyType", Value: pytypes.FrameLocalsProxyType},
		pytypes.DictItem{Key: "FrameType", Value: pytypes.FrameType},
		pytypes.DictItem{Key: "FunctionType", Value: pytypes.FunctionType},
		pytypes.DictItem{Key: "GeneratorType", Value: pyexec.GeneratorType},
		pytypes.DictItem{Key: "GenericAlias", Value: pytypes.GenericAliasType},
		pytypes.DictItem{Key: "GetSetDescriptorType", Value: getSetDescriptorType},
		pytypes.DictItem{Key: "LambdaType", Value: pytypes.FunctionType},
		pytypes.DictItem{Key: "LazyImportType", Value: lazyImportType},
		pytypes.DictItem{Key: "MappingProxyType", Value: pytypes.MappingProxyType},
		pytypes.DictItem{Key: "MemberDescriptorType", Value: memberDescriptorType},
		pytypes.DictItem{Key: "MethodDescriptorType", Value: methodDescriptorType},
		pytypes.DictItem{Key: "MethodType", Value: pytypes.MethodType},
		pytypes.DictItem{Key: "MethodWrapperType", Value: methodWrapperType},
		pytypes.DictItem{Key: "ModuleType", Value: pytypes.ModuleType},
		pytypes.DictItem{Key: "NoneType", Value: pytypes.NoneTypeType},
		pytypes.DictItem{Key: "NotImplementedType", Value: notImplementedType},
		pytypes.DictItem{Key: "TracebackType", Value: pytypes.TracebackType},
		pytypes.DictItem{Key: "UnionType", Value: pytypes.UnionTypeType},
		pytypes.DictItem{Key: "WrapperDescriptorType", Value: wrapperDescriptorType},
	)
}

// typesAcceleratorSource defines SimpleNamespace, which CPython 3.15's C
// _types module provides and whose module is types.
const typesAcceleratorSource = `class SimpleNamespace:
    """A simple attribute-based namespace."""

    def __init__(self, /, **kwargs):
        self.__dict__.update(kwargs)

    def __repr__(self):
        items = [f"{k}={v!r}" for k, v in self.__dict__.items()]
        return "namespace(" + ", ".join(items) + ")"

    def __eq__(self, other):
        if type(other) is not type(self):
            return NotImplemented
        return self.__dict__ == other.__dict__

    def __ne__(self, other):
        result = self.__eq__(other)
        if result is NotImplemented:
            return result
        return not result

    def __lt__(self, other):
        return NotImplemented

    def __le__(self, other):
        return NotImplemented

    def __gt__(self, other):
        return NotImplemented

    def __ge__(self, other):
        return NotImplemented

    def __hash__(self):
        raise TypeError("unhashable type: 'types.SimpleNamespace'")

    def __reduce__(self):
        return type(self), (), dict(self.__dict__)

    def __replace__(self, /, **kwargs):
        new = type(self)(**self.__dict__)
        new.__dict__.update(kwargs)
        return new


SimpleNamespace.__module__ = "types"
del __builtins__
`

// typesModule is the Python types module built on _types.
var typesModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "types",
		Doc:  "Define names for built-in types that aren't directly accessible as a builtin.",
	},
	// The type object names are present in the module dictionary before the
	// source runs, so GetModuleImpl("types").Globals is populated the same
	// way the carried source leaves it.
	Globals: typesAcceleratorGlobals(),
	CodeSrc: typesSource,
}

// typesSource mirrors CPython 3.15's Lib/types.py after the _types import.
const typesSource = `__file__ = "/lib/python3.15/types.py"

from _types import *


def new_class(name, bases=(), kwds=None, exec_body=None):
    """Create a class object dynamically using the appropriate metaclass."""
    resolved_bases = resolve_bases(bases)
    meta, ns, kwds = prepare_class(name, resolved_bases, kwds)
    if exec_body is not None:
        exec_body(ns)
    if resolved_bases is not bases:
        ns.setdefault('__orig_bases__', bases)
    ns.setdefault('__module__', __name__)
    return meta(name, resolved_bases, ns, **kwds)


def resolve_bases(bases):
    """Resolve MRO entries dynamically as specified by PEP 560."""
    new_bases = list(bases)
    updated = False
    shift = 0
    for i, base in enumerate(bases):
        if isinstance(base, type):
            continue
        if not hasattr(base, "__mro_entries__"):
            continue
        new_base = base.__mro_entries__(bases)
        updated = True
        if not isinstance(new_base, tuple):
            raise TypeError("__mro_entries__ must return a tuple")
        else:
            new_bases[i+shift:i+shift+1] = new_base
            shift += len(new_base) - 1
    if not updated:
        return bases
    return tuple(new_bases)


def prepare_class(name, bases=(), kwds=None):
    """Call the __prepare__ method of the appropriate metaclass."""
    if kwds is None:
        kwds = {}
    else:
        kwds = dict(kwds)
    if 'metaclass' in kwds:
        meta = kwds.pop('metaclass')
    else:
        if bases:
            meta = type(bases[0])
        else:
            meta = type
    if isinstance(meta, type):
        meta = _calculate_meta(meta, bases)
    if hasattr(meta, '__prepare__'):
        ns = meta.__prepare__(name, bases, **kwds)
    else:
        ns = {}
    return meta, ns, kwds


def _calculate_meta(meta, bases):
    """Calculate the most derived metaclass."""
    winner = meta
    for base in bases:
        base_meta = type(base)
        if issubclass(winner, base_meta):
            continue
        if issubclass(base_meta, winner):
            winner = base_meta
            continue
        raise TypeError("metaclass conflict: "
                        "the metaclass of a derived class "
                        "must be a (non-strict) subclass "
                        "of the metaclasses of all its bases")
    return winner


def get_original_bases(cls, /):
    """Return the class's original bases passed in the class statement."""
    try:
        return cls.__dict__.get("__orig_bases__", cls.__bases__)
    except AttributeError:
        raise TypeError(
            f"Expected an instance of type, not {type(cls).__name__!r}"
        ) from None


class DynamicClassAttribute:
    """Route attribute access on a class to __getattr__."""

    def __init__(self, fget=None, fset=None, fdel=None, doc=None):
        self.fget = fget
        self.fset = fset
        self.fdel = fdel
        self.__doc__ = doc or fget.__doc__
        self.overwrite_doc = doc is None
        self.__isabstractmethod__ = bool(getattr(fget, '__isabstractmethod__', False))

    def __get__(self, instance, ownerclass=None):
        if instance is None:
            if self.__isabstractmethod__:
                return self
            raise AttributeError()
        elif self.fget is None:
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
        fdoc = fget.__doc__ if self.overwrite_doc else None
        result = type(self)(fget, self.fset, self.fdel, fdoc or self.__doc__)
        result.overwrite_doc = self.overwrite_doc
        return result

    def setter(self, fset):
        result = type(self)(self.fget, fset, self.fdel, self.__doc__)
        result.overwrite_doc = self.overwrite_doc
        return result

    def deleter(self, fdel):
        result = type(self)(self.fget, self.fset, fdel, self.__doc__)
        result.overwrite_doc = self.overwrite_doc
        return result


class _GeneratorWrapper:
    def __init__(self, gen):
        self.__wrapped = gen
        self.__isgen = gen.__class__ is GeneratorType
        self.__name__ = getattr(gen, '__name__', None)
        self.__qualname__ = getattr(gen, '__qualname__', None)

    def send(self, val):
        return self.__wrapped.send(val)

    def throw(self, tp, *rest):
        return self.__wrapped.throw(tp, *rest)

    def close(self):
        return self.__wrapped.close()

    def __next__(self):
        return next(self.__wrapped)

    def __iter__(self):
        if self.__isgen:
            return self.__wrapped
        return self

    __await__ = __iter__


def coroutine(func):
    """Convert regular generator function to a coroutine."""
    if not callable(func):
        raise TypeError('types.coroutine() expects a callable')
    return func


__all__ = [n for n in globals() if not n.startswith('_')]
`

// init registers _types and types.
func init() {
	pytypes.RegisterModule(typesAccelerator)
	pytypes.RegisterModule(typesModule)
}
