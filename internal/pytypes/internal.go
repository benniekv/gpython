// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Internal interface for use from Go
//
// See arithmetic.go for the auto generated stuff

package pytypes

import (
	"fmt"
	"reflect"
	"strings"
)

// AttributeName converts an Object to a string, raising a TypeError
// if it wasn't a String
func AttributeName(keyObj Object) (string, error) {
	if key, ok := keyObj.(String); ok {
		return string(key), nil
	}
	return "", ExceptionNewf(TypeError, "attribute name must be string, not '%s'", keyObj.Type().Name)
}

// Bool is called to implement truth value testing and the built-in
// operation bool(); should return False or True. When this method is
// not defined, __len__() is called, if it is defined, and the object
// is considered true if its result is nonzero. If a class defines
// neither __len__() nor __bool__(), all its instances are considered
// true.
func MakeBool(a Object) (Object, error) {
	if _, ok := a.(Bool); ok {
		return a, nil
	}

	if A, ok := a.(I__bool__); ok {
		res, err := A.M__bool__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}

	if B, ok := a.(I__len__); ok {
		res, err := B.M__len__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return MakeBool(res)
		}
	}

	return True, nil
}

// Turns a into a go int if possible
func MakeGoInt(a Object) (int, error) {
	a, err := MakeInt(a)
	if err != nil {
		return 0, err
	}
	A, ok := a.(IGoInt)
	if ok {
		return A.GoInt()
	}
	return 0, ExceptionNewf(TypeError, "'%v' object cannot be interpreted as a go integer", a.Type().Name)
}

// Turns a into a go int64 if possible
func MakeGoInt64(a Object) (int64, error) {
	a, err := MakeInt(a)
	if err != nil {
		return 0, err
	}
	A, ok := a.(IGoInt64)
	if ok {
		return A.GoInt64()
	}
	return 0, ExceptionNewf(TypeError, "'%v' object cannot be interpreted as a go int64", a.Type().Name)
}

// Index the python Object returning an Int
//
// Will raise TypeError if Index can't be run on this object
func Index(a Object) (Int, error) {
	if A, ok := a.(I__index__); ok {
		return A.M__index__()
	}

	if A, ok, err := TypeCall0(a, "__index__"); ok {
		if err != nil {
			return 0, err
		}

		if res, ok := A.(Int); ok {
			return res, nil
		}

		return 0, ExceptionNewf(TypeError, "__index__ returned non-int: (type %s)", A.Type().Name)
	}

	return 0, ExceptionNewf(TypeError, "unsupported operand type(s) for index: '%s'", a.Type().Name)
}

// Index the python Object returning an int
//
// Will raise TypeError if Index can't be run on this object
//
// or IndexError if the Int won't fit!
func IndexInt(a Object) (int, error) {
	i, err := Index(a)
	if err != nil {
		return 0, err
	}
	intI := int(i)

	// Int might not fit in an int
	if Int(intI) != i {
		return 0, ExceptionNewf(IndexError, "cannot fit %d into an index-sized integer", i)
	}

	return intI, nil
}

// As IndexInt but if index is -ve addresses it from the end
//
// If index is out of range throws IndexError
func IndexIntCheck(a Object, max int) (int, error) {
	i, err := IndexInt(a)
	if err != nil {
		return 0, err
	}
	if i < 0 {
		i += max
	}
	if i < 0 || i >= max {
		return 0, ExceptionNewf(IndexError, "index out of range")
	}
	return i, nil
}

// Returns the number of items of a sequence or mapping
func Len(self Object) (Object, error) {
	if I, ok := self.(I__len__); ok {
		return I.M__len__()
	} else if res, ok, err := TypeCall0(self, "__len__"); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "object of type '%s' has no len()", self.Type().Name)
}

// Return the result of not a
func Not(a Object) (Object, error) {
	b, err := MakeBool(a)
	if err != nil {
		return nil, err
	}
	switch b {
	case False:
		return True, nil
	case True:
		return False, nil
	}
	return nil, ExceptionNewf(TypeError, "bool() didn't return True or False")
}

// Calls function fnObj with args and kwargs in a new vm (or directly
// if Go code)
//
// kwargs should be nil if not required
//
// fnObj must be a callable type such as *py.Method or *py.Function
//
// The result is returned
func Call(fn Object, args Tuple, kwargs StringDict) (Object, error) {
	if I, ok := fn.(I__call__); ok {
		return I.M__call__(args, kwargs)
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not callable", fn.Type().Name)
}

// GetItem
func GetItem(self Object, key Object) (Object, error) {
	// Subscripting a class object looks up __class_getitem__ (or, for type
	// itself, constructs a GenericAlias directly), matching CPython 3.15's
	// PyObject_GetItem. This must come before the interface check because a
	// *Type never has an instance __getitem__ of its own. A Python instance is
	// also a *Type in gpython, with ObjectType set to its class rather than
	// TypeType, so only class objects take this path; instances fall through
	// to their class's Python __getitem__.
	if ty, ok := self.(*Type); ok && ty.IsClass() {
		if ty.ObjectType != TypeType && ty.ObjectType.Lookup("__getitem__") != nil {
			if res, ok, err := TypeCall1(self, "__getitem__", key); ok {
				return res, err
			}
		}
		return typeGetItem(ty, key)
	}
	if I, ok := self.(I__getitem__); ok {
		return I.M__getitem__(key)
	} else if res, ok, err := TypeCall1(self, "__getitem__", key); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not subscriptable", self.Type().Name)
}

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

// SetItem
func SetItem(self Object, key Object, value Object) (Object, error) {
	if I, ok := self.(I__setitem__); ok {
		return I.M__setitem__(key, value)
	} else if res, ok, err := TypeCall2(self, "__setitem__", key, value); ok {
		return res, err
	}

	return nil, ExceptionNewf(TypeError, "'%s' object does not support item assignment", self.Type().Name)
}

// Delitem
func DelItem(self Object, key Object) (Object, error) {
	if I, ok := self.(I__delitem__); ok {
		return I.M__delitem__(key)
	} else if res, ok, err := TypeCall1(self, "__delitem__", key); ok {
		return res, err
	}
	return nil, ExceptionNewf(TypeError, "'%s' object does not support item deletion", self.Type().Name)
}

// GetAttrString - returns the result or an err to be raised if not found
//
// If not found err will be an AttributeError
func GetAttrString(self Object, key string) (res Object, err error) {
	// A class object's __dict__ is a read-only mappingproxy of its type
	// dictionary (CPython's type.__dict__ getset); a heap instance's
	// __dict__ is the instance dictionary itself, which Python code such as
	// functools.cached_property mutates. The type object itself is
	// excluded because its instance dictionary is also its type dictionary.
	if ty, ok := self.(*Type); ok && key == "__dict__" {
		if ty.IsClass() {
			return NewMappingProxy(ty.Dict), nil
		}
		return ty.Dict, nil
	}
	// Exported __class__ answers the object's type directly. The shared
	// object.__class__ property treats a Python None instance as its class
	// access sentinel (the descriptor layer passes None for class lookup),
	// which made None.__class__, type(len) and type.__dict__ return a
	// property object (found while importing types in phase 56).
	if key == "__class__" {
		if t := self.Type(); t != nil {
			return t, nil
		}
		return None, nil
	}

	// Call __getattribute__ unconditionally if it exists
	if I, ok := self.(I__getattribute__); ok {
		return I.M__getattribute__(key)
	} else if res, ok, err = TypeCall1(self, "__getattribute__", Object(String(key))); ok {
		return res, err
	}

	// type.__or__ and type.__ror__ are the slot wrappers of the type class
	// itself, not methods bound to type: type.__or__(int, str) takes the
	// operand type as its first argument. Go method reflection below would
	// bind M__or__ to TypeType and reject the two arguments, so build the
	// unbound descriptor here. Other type objects (list.__or__(int)) keep the
	// bound form CPython's method-wrapper provides.
	if self == Object(TypeType) && (key == "__or__" || key == "__ror__") {
		operatorName := key
		return MustNewMethod(operatorName, func(_ Object, args Tuple) (Object, error) {
			if len(args) != 2 {
				got := len(args) - 1
				if got < 0 {
					got = 0
				}
				return nil, ExceptionNewf(TypeError, "expected 1 argument, got %d", got)
			}
			if _, ok := args[0].(*Type); !ok {
				return nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'type' object but received a '%s'", operatorName, args[0].Type().DisplayName())
			}
			if operatorName == "__or__" {
				return unionTypeOr(args[0], args[1])
			}
			return unionTypeRor(args[0], args[1])
		}, 0, "Return self|value."), nil
	}

	// __str__ and __repr__ on a *Type must resolve through its Python class
	// or metaclass (Enum.__str__, int.__str__); reflecting Type.M__str__ and
	// Type.M__repr__ here shadowed them in phase 56.
	if len(key) >= 5 && strings.HasPrefix(key, "__") && strings.HasSuffix(key, "__") {
		skipReflect := false
		if ty, isType := self.(*Type); isType {
			// A Python class that defines or inherits the special method
			// in its own MRO uses that method; Go reflection would shadow it
			// with Type.M__or__, Type.M__str__ and friends. list.__or__ has
			// no entry in list's MRO, so it still falls through to the
			// Type.M__or__ method-wrapper.
			if key == "__str__" || key == "__repr__" {
				skipReflect = true
			} else if ty.IsClass() && ty.Lookup(key) != nil {
				skipReflect = true
			}
		}
		if !skipReflect {
			objectValue := reflect.ValueOf(self)
			methodValue := objectValue.MethodByName("M" + key)
			if methodValue.IsValid() {
				return newBoundMethod(key, methodValue.Interface())
			}
		}
	}

	// Look in the instance dictionary if it exists
	//
	// FIXME: for a StringDict (a plain Python dict) this looks up a key by
	// the attribute name before the dict's own methods, so a dict key named
	// "keys" shadows dict.keys(): a module global `keys = [...]` makes
	// `globals().keys()` raise `TypeError: 'list' object is not callable`.
	// Found while writing the phase 2 test internal/pytypes/tests/dict_order.py. The phase 8
	// smoke test confirmed the same shadowing for the phase 8 methods:
	// {'copy': 1}.copy() and {'pop': 5}.pop('a', 9) raise the same TypeError.
	// It is recorded here for the dict attribute-model phase: excluding
	// StringDictType from this read would fix it, but that changes the
	// attribute behaviour the phase 5 test
	// TestStringFormatFields/attr-on-dict relies on ({0.x} on a dict returns
	// the key's value, which CPython 3.15 rejects with AttributeError), so
	// the stale test and the attribute model must be settled together.
	//
	// The type object itself (TypeType) is skipped. Its instance dictionary is
	// also its type dictionary, so the raw read below returned the Property
	// objects registered for __name__ and __qualname__ instead of invoking
	// them: `type(int).__name__` printed "<property instance at ...>".
	// Falling through to the type-dictionary lookup invokes the properties as
	// it does for every other type object, and type.__doc__ still resolves to
	// the doc string stored in TypeType.Dict.
	if I, ok := self.(IGetDict); ok && self != Object(TypeType) {
		dict := I.GetDict()
		res, ok = dict.Get(key)
		if ok {
			// A module dictionary may hold a PEP 810 LazyImport proxy (for
			// example a lazily imported submodule or a plain import binding).
			// CPython's module_getattro reifies it on access and replaces
			// the dictionary entry; do the same through the pipeline hook.
			if LazyResolve != nil && LazyResolve.IsLazyProxy(res) {
				if m, isModule := self.(*Module); isModule {
					return LazyResolve.ReifyLazyImport(m.Context, res, key, dict)
				}
			}
			// A classmethod or METH_CLASS builtin method read from a class
			// object binds to that class. Without this list.__class_getitem__
			// came back unbound and could not see the class it belongs to.
			if ty, isType := self.(*Type); isType && ty.IsClass() {
				switch m := res.(type) {
				case *Method:
					if m.Flags&METH_CLASS != 0 {
						return NewBoundMethod(ty, m), nil
					}
				case *ClassMethod:
					return m.M__get__(nil, ty)
				}
				// Any other Go descriptor in a class dictionary (a Python
				// function, staticmethod, property or getset) is bound for
				// class access: functions and methods stay unbound, a
				// staticmethod yields its callable, a classmethod binds the
				// class and a property returns itself.
				if getter, isGoDescriptor := res.(I__get__); isGoDescriptor {
					return getter.M__get__(None, ty)
				}
				if out, isDescriptor, descrErr := pythonDescriptor(res, "__get__", Tuple{None, ty}); isDescriptor {
					return out, descrErr
				}
			}
			return res, err
		}
	}

	// A class object's own MRO is searched before its metaclass MRO. Without
	// this an inherited class attribute or method (Color._missing_ inherited
	// from Enum) raised AttributeError. Attributes that belong to the type
	// metaclass protocol (__name__, __qualname__, __bases__, __mro__,
	// __base__, __subclasses__, __module__) must resolve through the
	// metaclass so the descriptor binds the class object as its instance.
	if ty, ok := self.(*Type); ok && ty.IsClass() && self != Object(TypeType) && !isMetaProtocolAttr(key) {
		if res := ty.Lookup(key); res != nil {
			if getter, ok := res.(I__get__); ok {
				out, err := getter.M__get__(None, ty)
				if err != nil {
					return nil, err
				}
				res = out
			} else if out, isDescriptor, err := pythonDescriptor(res, "__get__", Tuple{None, ty}); isDescriptor {
				return out, err
			}
			return res, nil
		}
	}

	// Now look in type's dictionary etc
	t := self.Type()
	res = t.NativeGetAttrOrNil(key)
	if res != nil {
		// Call __get__ which creates bound methods, reads properties etc
		if I, ok := res.(I__get__); ok {
			res, err = I.M__get__(self, t)
		} else if out, isDescriptor, descrErr := pythonDescriptor(res, "__get__", Tuple{self, t}); isDescriptor {
			return out, descrErr
		}
		return res, err
	}

	// PEP 562: a module's module-level __getattr__ is consulted after the
	// module's dictionary and its type did not provide the attribute. The
	// module type's own attributes are resolved before it, matching
	// CPython's module_getattro which uses generic attribute lookup before
	// checking the dictionary's __getattr__.
	if m, ok := self.(*Module); ok {
		return m.moduleGetattr(key)
	}

	// And now only if not found call __getattr__
	if I, ok := self.(I__getattr__); ok {
		return I.M__getattr__(key)
	} else if res, ok, err = TypeCall1(self, "__getattr__", Object(String(key))); ok {
		return res, err
	}

	// A PEP 695 generic class is subscriptable through the implicit Generic
	// base CPython gives it; gpython records the type parameters in the class
	// dictionary instead, so synthesize the inherited __class_getitem__ here
	// (the subscription itself is handled in typeGetItem).
	if key == "__class_getitem__" {
		if ty, ok := self.(*Type); ok && ty.ObjectType == TypeType {
			if tp, ok := ty.Dict.Get("__type_params__"); ok {
				if tuple, isTuple := tp.(Tuple); isTuple && len(tuple) > 0 {
					return newBoundMethod("__class_getitem__", func(args Tuple) (Object, error) {
						if len(args) != 1 {
							return nil, ExceptionNewf(TypeError, "__class_getitem__() takes exactly one argument (%d given)", len(args))
						}
						return NewGenericAlias(ty, args[0]), nil
					})
				}
			}
		}
	}

	// Not found - return nil
	return nil, ExceptionNewf(AttributeError, "'%s' has no attribute '%s'", self.Type().Name, key)
}

// GetAttrErr - returns the result or an err to be raised if not found
//
// If not found an AttributeError will be returned
func GetAttr(self Object, keyObj Object) (res Object, err error) {
	key, err := AttributeName(keyObj)
	if err != nil {
		return nil, err
	}
	return GetAttrString(self, key)
}

// SetAttrString
func SetAttrString(self Object, key string, value Object) (Object, error) {
	// First look in type's dictionary etc for a property that could
	// be set - do this before looking in the instance dictionary
	setter := self.Type().NativeGetAttrOrNil(key)
	if setter != nil {
		// Call __set__ which writes properties etc
		if I, ok := setter.(I__set__); ok {
			return I.M__set__(self, value)
		}
		if out, isDescriptor, err := pythonDescriptor(setter, "__set__", Tuple{self, value}); isDescriptor {
			return out, err
		}
	}

	// If we have __setattr__ then use that
	if I, ok := self.(I__setattr__); ok {
		return I.M__setattr__(key, value)
	} else if res, ok, err := TypeCall2(self, "__setattr__", String(key), value); ok {
		return res, err
	}

	// Otherwise set the attribute in the instance dictionary if
	// possible
	if I, ok := self.(IGetDict); ok {
		if err := immutableTypeAttrError(self, key); err != nil {
			return nil, err
		}
		dict := I.GetDict()
		if dict.data == nil {
			return nil, ExceptionNewf(SystemError, "nil Dict in %s", self.Type().Name)
		}
		dict.Set(key, value)
		return None, nil
	}

	// If not blow up
	return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", self.Type().Name, key)
}

// SetAttr
func SetAttr(self Object, keyObj Object, value Object) (Object, error) {
	key, err := AttributeName(keyObj)
	if err != nil {
		return nil, err
	}
	return SetAttrString(self, key, value)
}

// DeleteAttrString
func DeleteAttrString(self Object, key string) error {
	// First look in type's dictionary etc for a property that could
	// be set - do this before looking in the instance dictionary
	deleter := self.Type().NativeGetAttrOrNil(key)
	if deleter != nil {
		// Call __delete__ which writes properties etc
		if I, ok := deleter.(I__delete__); ok {
			_, err := I.M__delete__(self)
			return err
		}
		if _, isDescriptor, err := pythonDescriptor(deleter, "__delete__", Tuple{self}); isDescriptor {
			return err
		}
	}

	// If we have __delattr__ then use that
	if I, ok := self.(I__delattr__); ok {
		_, err := I.M__delattr__(key)
		return err
	} else if _, ok, err := TypeCall1(self, "__delattr__", String(key)); ok {
		return err
	}

	// Otherwise delete the attribute from the instance dictionary
	// if possible
	if I, ok := self.(IGetDict); ok {
		if err := immutableTypeAttrError(self, key); err != nil {
			return err
		}
		dict := I.GetDict()
		if dict.data == nil {
			return ExceptionNewf(SystemError, "nil Dict in %s", self.Type().Name)
		}
		if _, ok := dict.Get(key); ok {
			dict.Delete(key)
			return nil
		}
	}

	// If not blow up
	return ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", self.Type().Name, key)
}

// DeleteAttr
func DeleteAttr(self Object, keyObj Object) error {
	key, err := AttributeName(keyObj)
	if err != nil {
		return err
	}
	return DeleteAttrString(self, key)
}

// Calls __str__ on the object
//
// Calls __repr__ on the object or returns a sensible default
func Repr(self Object) (Object, error) {
	if I, ok := self.(I__repr__); ok {
		return I.M__repr__()
	} else if res, ok, err := TypeCall0(self, "__repr__"); ok {
		return res, err
	}
	return String(fmt.Sprintf("<%s instance at %p>", self.Type().Name, self)), nil
}

// DebugRepr - see Repr but returns the repr or error as a string
func DebugRepr(self Object) string {
	res, err := Repr(self)
	if err != nil {
		return fmt.Sprintf("Repr(%s) returned %v", self.Type().Name, err)
	}
	str, ok := res.(String)
	if !ok {
		return fmt.Sprintf("Repr(%s) didn't return a string", self.Type().Name)
	}
	return string(str)
}

// Calls __str__ on the object and if not found calls __repr__
func Str(self Object) (Object, error) {
	if I, ok := self.(I__str__); ok {
		return I.M__str__()
	} else if res, ok, err := TypeCall0(self, "__str__"); ok {
		return res, err
	}
	return Repr(self)
}

// Returns object as a string
//
// Calls Str then makes sure the output is a string
func StrAsString(self Object) (string, error) {
	res, err := Str(self)
	if err != nil {
		return "", err
	}
	str, ok := res.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "result of __str__ must be string, not '%s'", res.Type().Name)
	}
	return string(str), nil
}

// Returns object as a string
//
// Calls Repr then makes sure the output is a string
func ReprAsString(self Object) (string, error) {
	res, err := Repr(self)
	if err != nil {
		return "", err
	}
	str, ok := res.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "result of __repr__ must be string, not '%s'", res.Type().Name)
	}
	return string(str), nil
}

// Returns an iterator object
//
// Call __Iter__ Returns an iterator object
//
// If object is sequence object, create an iterator
func Iter(self Object) (res Object, err error) {
	if I, ok := self.(I__iter__); ok {
		return I.M__iter__()
	} else if res, ok, err = TypeCall0(self, "__iter__"); ok {
		return res, err
	}
	if ObjectIsSequence(self) {
		return NewIterator(self), nil
	}
	return nil, ExceptionNewf(TypeError, "'%s' object is not iterable", self.Type().Name)
}
