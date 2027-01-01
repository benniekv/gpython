// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// typeGetItem implements subscription of a class object, including the
// typing._generic_class_getitem hook for PEP 695 generic classes.

package pytypes

// typeGetItem implements C[x] for a class object x. CPython 3.15 special-cases
// type[int] (type has no __class_getitem__ attribute itself), then looks up
// __class_getitem__ on the class and calls it with x as the class argument. A
// builtin type's __class_getitem__ is a METH_CLASS Method, a Python class's is
// implicitly a classmethod (CPython type_new wraps it), and a @classmethod
// wrapper is unwrapped here.
func typeGetItem(ty *Type, key Object) (Object, error) {
	if ty == TypeType {
		return NewGenericAlias(ty, key), nil
	}
	attr := ty.NativeGetAttrOrNil("__class_getitem__")
	if attr == nil {
		// A PEP 695 generic class is subscriptable through the implicit
		// Generic base CPython gives it; gpython records the type parameters
		// in the class namespace instead and builds a GenericAlias here.
		if tp, ok := ty.Dict.Get("__type_params__"); ok {
			if tuple, isTuple := tp.(Tuple); isTuple && len(tuple) > 0 {
				if typingHooks.GenericClassGetItem != nil {
					return typingHooks.GenericClassGetItem(ty, key)
				}
				return NewGenericAlias(ty, key), nil
			}
		}
		// Heap classes report their plain tp_name in this error even when
		// __module__ is set ("type 'C' is not subscriptable"), while static
		// types use the module-qualified name ("types.GenericAlias").
		name := ty.DisplayName()
		if ty.Flags&TPFLAGS_HEAPTYPE != 0 {
			name = ty.Name
		}
		return nil, ExceptionNewf(TypeError, "type '%s' is not subscriptable", name)
	}
	switch m := attr.(type) {
	case *Method:
		return m.Call(ty, Tuple{key})
	case *ClassMethod:
		return Call(m.Callable, Tuple{ty, key}, NewStringDict())
	case *StaticMethod:
		return Call(m.Callable, Tuple{key}, NewStringDict())
	case *Function:
		return Call(m, Tuple{ty, key}, NewStringDict())
	}
	// Fall back to normal attribute resolution (for a descriptor such as a
	// property or a Go object implementing __get__) and call the result.
	fn, err := GetAttrString(ty, "__class_getitem__")
	if err != nil {
		return nil, err
	}
	return Call(fn, Tuple{key}, NewStringDict())
}
