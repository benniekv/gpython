// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 487 __init_subclass__ class creation hook.
//
// CPython 3.15 wraps a class dictionary's __init_subclass__ function in an
// implicit classmethod and calls the nearest base's __init_subclass__(cls,
// **kwds) at the end of type.__new__, after __set_name__. gpython lacked the
// hook; phase 57 needs it because Lib/typing.py's Generic defines
// __init_subclass__ to delegate to typing._generic_init_subclass and uses
// class keywords such as _root=True (Lib/typing.py's _SpecialForm and
// _Final). This file also adds object.__init_subclass__ so the default
// behaviour rejects class keywords with CPython's measured TypeError.

package pytypes

// objectDunderInitSubclass implements object.__init_subclass__(cls, **kwds):
// the default hook rejects any class keyword arguments.
func objectDunderInitSubclass(self Object, args Tuple, kwargs StringDict) (Object, error) {
	recv := self
	if recv == nil || recv == Object(None) {
		if len(args) == 0 {
			return nil, ExceptionNewf(TypeError, "descriptor '__init_subclass__' of 'object' object needs an argument")
		}
		recv = args[0]
		args = args[1:]
	}
	if len(args) != 0 {
		return nil, ExceptionNewf(TypeError, "object.__init_subclass__() takes no positional arguments")
	}
	if kwargs.Len() != 0 {
		name := "object"
		if t, ok := recv.(*Type); ok && t.Name != "" {
			name = t.Name
		}
		return nil, ExceptionNewf(TypeError, "%s.__init_subclass__() takes no keyword arguments", name)
	}
	return None, nil
}

// callInitSubclass invokes the nearest base's __init_subclass__ hook for the
// newly created class cls with the class statement's keyword arguments.
func callInitSubclass(cls *Type, kwargs StringDict) error {
	mro := cls.Mro
	if len(mro) == 0 {
		mro = cls.Bases
	}
	var raw Object
	found := false
	for _, baseObj := range mro {
		base, ok := baseObj.(*Type)
		if !ok || base == cls {
			continue
		}
		if value, ok := base.Dict.Get("__init_subclass__"); ok {
			raw = value
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	callable := raw
	switch r := raw.(type) {
	case *ClassMethod:
		bound, err := r.M__get__(nil, cls)
		if err != nil {
			return err
		}
		callable = bound
	case *Function:
		// A function assigned after class creation is still treated as the
		// implicit classmethod CPython's type.__new__ makes of the entry.
		callable = NewBoundMethod(cls, r)
	case *Method:
		if r.Flags&METH_CLASS != 0 {
			callable = NewBoundMethod(cls, r)
		}
	default:
		if getter, ok := raw.(I__get__); ok {
			bound, err := getter.M__get__(cls, cls)
			if err != nil {
				return err
			}
			callable = bound
		}
	}
	_, err := Call(callable, Tuple{}, kwargs)
	return err
}

// init installs object.__init_subclass__.
func init() {
	ObjectType.Dict.Set("__init_subclass__", &ClassMethod{
		Callable: MustNewMethod("__init_subclass__", objectDunderInitSubclass, 0,
			"Initialize a class after it is created."),
		Dict: NewStringDict(),
	})
}
