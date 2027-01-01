// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package typing implements Python's _typing accelerator and registers it
// under the Python module name _typing.
//
// CPython 3.15's _typing C module (Modules/_typingmodule.c) supplies the
// runtime primitives of Lib/typing.py: TypeVar, ParamSpec, ParamSpecArgs,
// ParamSpecKwargs, TypeVarTuple, TypeAliasType, Generic, Union, NoDefault and
// _idfunc. The PEP 695 type objects live in internal/pytypes (phases 28 and
// 30); this package exposes them with CPython 3.15's measured names and
// module, defines Generic, and adds the method surface Lib/typing.py calls.
//
// The Python module typing itself is the carried Lib/typing.py, which loads
// unchanged on this accelerator. The phase 28 minimal typing shim in
// internal/stdlib/frozenimportlib is removed in the same phase.
//
// CPython 3.15's _typing also imports annotationlib lazily through typing.py;
// this package imports the Go annotationlib shim during its module body so
// typing.Union string members have a ForwardRef factory available.
package typing

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// typingModule is the _typing ModuleImpl registered at package init.
var typingModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_typing",
		Doc:  "Primitives and accelerators for the typing module.\n",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Generic", Value: pytypes.None},
		pytypes.DictItem{Key: "NoDefault", Value: pytypes.NoDefault},
		pytypes.DictItem{Key: "ParamSpec", Value: pytypes.ParamSpecType},
		pytypes.DictItem{Key: "ParamSpecArgs", Value: pytypes.ParamSpecArgsType},
		pytypes.DictItem{Key: "ParamSpecKwargs", Value: pytypes.ParamSpecKwargsType},
		pytypes.DictItem{Key: "TypeAliasType", Value: pytypes.TypeAliasTypeType},
		pytypes.DictItem{Key: "TypeVar", Value: pytypes.TypeVarType},
		pytypes.DictItem{Key: "TypeVarTuple", Value: pytypes.TypeVarTupleType},
		pytypes.DictItem{Key: "Union", Value: pytypes.UnionTypeType},
		pytypes.DictItem{Key: "_idfunc", Value: pytypes.MustNewMethod(
			"_idfunc", idFuncMethod, 0, "")},
		pytypes.DictItem{Key: "_register_typing_hooks", Value: pytypes.MustNewMethod(
			"_register_typing_hooks", registerTypingHooksMethod, 0,
			"Register the typing helper callables with the Go type parameters.")},
	),
	CodeSrc: typingSource,
}

// idFuncMethod implements _typing._idfunc: a one-argument identity function.
func idFuncMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_typing._idfunc() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_typing._idfunc() takes exactly one argument (%d given)", len(args))
	}
	return args[0], nil
}

// registerTypingHooksMethod receives the Python helpers defined by the
// _typing module body and installs them as pytypes.TypingHooks closures.
func registerTypingHooksMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var tvSubst, psSubst, psPrep, tvtPrep, unpack, classGetItem pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_register_typing_hooks", 6, 6,
		&tvSubst, &psSubst, &psPrep, &tvtPrep, &unpack, &classGetItem); err != nil {
		return nil, err
	}
	callHook := func(fn pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.Call(fn, args, pytypes.NewStringDict())
	}
	pytypes.RegisterTypingHooks(pytypes.TypingHooks{
		TypeVarSubst: func(self, arg pytypes.Object) (pytypes.Object, error) {
			return callHook(tvSubst, pytypes.Tuple{self, arg})
		},
		ParamSpecSubst: func(self, arg pytypes.Object) (pytypes.Object, error) {
			return callHook(psSubst, pytypes.Tuple{self, arg})
		},
		ParamSpecPrepareSubst: func(self, alias, substArgs pytypes.Object) (pytypes.Object, error) {
			return callHook(psPrep, pytypes.Tuple{self, alias, substArgs})
		},
		TypeVarTuplePrepareSubst: func(self, alias, substArgs pytypes.Object) (pytypes.Object, error) {
			return callHook(tvtPrep, pytypes.Tuple{self, alias, substArgs})
		},
		Unpack: func(obj pytypes.Object) (pytypes.Object, error) {
			return callHook(unpack, pytypes.Tuple{obj})
		},
		GenericClassGetItem: func(cls, sub pytypes.Object) (pytypes.Object, error) {
			return callHook(classGetItem, pytypes.Tuple{cls, sub})
		},
	})
	return pytypes.None, nil
}

// typingSource defines Generic, the only name in _typing whose behaviour is
// written in Python: CPython's C Generic type delegates __class_getitem__ and
// __init_subclass__ to typing._generic_class_getitem and
// typing._generic_init_subclass, which are looked up at call time because
// typing.py has not finished importing when Generic is created.
//
// The module body also imports annotationlib so the pytypes ForwardRef
// factory used by typing.Union["Name", ...] is installed.
const typingSource = `class Generic:
    @classmethod
    def __class_getitem__(cls, args):
        import sys
        return sys.modules["typing"]._generic_class_getitem(cls, args)

    def __init_subclass__(cls, *args, **kwargs):
        import sys
        sys.modules["typing"]._generic_init_subclass(cls, *args, **kwargs)


Generic.__module__ = "typing"
__import__("annotationlib")


def _install_typing_hooks():
    import sys

    def typing_module():
        return sys.modules["typing"]

    def typevar_subst(self, arg):
        return typing_module()._typevar_subst(self, arg)

    def paramspec_subst(self, arg):
        return typing_module()._paramspec_subst(self, arg)

    def paramspec_prepare_subst(self, alias, args):
        return typing_module()._paramspec_prepare_subst(self, alias, args)

    def typevartuple_prepare_subst(self, alias, args):
        return typing_module()._typevartuple_prepare_subst(self, alias, args)

    def unpack(obj):
        return typing_module().Unpack[obj]

    def generic_class_getitem(cls, args):
        return typing_module()._generic_class_getitem(cls, args)

    _register_typing_hooks(
        typevar_subst,
        paramspec_subst,
        paramspec_prepare_subst,
        typevartuple_prepare_subst,
        unpack,
        generic_class_getitem,
    )


_install_typing_hooks()
del _install_typing_hooks, _register_typing_hooks
`

// init registers the _typing module.
func init() {
	pytypes.RegisterModule(typingModule)
}
