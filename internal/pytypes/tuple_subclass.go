// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Python-defined __new__ and tuple subclass instances.
//
// Carried CPython modules subclass tuple (Lib/codecs.py's CodecInfo is the
// first that the standard library needs). gpython represents every heap class
// instance as a *Type whose ObjectType is the class, so a tuple subclass
// carries its tuple payload in Type.TupleVal and gets the tuple protocol from
// the __len__, __getitem__, __iter__ and __repr__ methods registered on
// TupleType here. Type.M__call__ consults a class's __new__ (walking the MRO
// but skipping object.__new__, which t.New already stands in for) before
// falling back to the type's Go constructor.

package pytypes

import "fmt"

// tupleNewMethodObj and objectNewMethodObj are the shared method objects for
// tuple.__new__ and object.__new__. callTypeNew compares by identity so it can
// dispatch them without invoking the generic method call path.
var (
	tupleNewMethodObj  *Method
	objectNewMethodObj *Method
)

// init installs object.__new__, tuple.__new__ and the tuple protocol members
// that tuple subclass instances inherit.
func init() {
	tupleNewMethodObj = MustNewMethod("__new__", tupleNewMethod, 0,
		"Create and return a new object.  See help(type) for accurate signature.")
	objectNewMethodObj = MustNewMethod("__new__", objectNewMethod, 0,
		"Create and return a new object.  See help(type) for accurate signature.")
	ObjectType.Dict.Set("__new__", objectNewMethodObj)
	TupleType.Dict.Set("__new__", tupleNewMethodObj)
	TupleType.Dict.Set("__len__", MustNewMethod("__len__", tupleDunderLen, 0, "Return len(self)."))
	TupleType.Dict.Set("__getitem__", MustNewMethod("__getitem__", tupleDunderGetitem, 0, "Return self[key]."))
	TupleType.Dict.Set("__iter__", MustNewMethod("__iter__", tupleDunderIter, 0, "Implement iter(self)."))
	TupleType.Dict.Set("__repr__", MustNewMethod("__repr__", tupleDunderRepr, 0, "Return repr(self)."))
	TupleType.Dict.Set("__eq__", MustNewMethod("__eq__", tupleDunderEq, 0, "Return self==value."))
	TupleType.Dict.Set("__ne__", MustNewMethod("__ne__", tupleDunderNe, 0, "Return self!=value."))
	TupleType.Dict.Set("__lt__", MustNewMethod("__lt__", tupleDunderLt, 0, "Return self<value."))
	TupleType.Dict.Set("__le__", MustNewMethod("__le__", tupleDunderLe, 0, "Return self<=value."))
	TupleType.Dict.Set("__gt__", MustNewMethod("__gt__", tupleDunderGt, 0, "Return self>value."))
	TupleType.Dict.Set("__ge__", MustNewMethod("__ge__", tupleDunderGe, 0, "Return self>=value."))
}

// callTypeNew is the __new__ step of type.__call__. A builtin type uses its Go
// constructor. A heap class calls the first __new__ found in its MRO before
// object.__new__; object.__new__ itself is skipped because t.New already
// allocates heap instances (and exception subclasses use exceptionClassNew).
func (t *Type) callTypeNew(args Tuple, kwargs StringDict) (Object, error) {
	if t.Flags&TPFLAGS_HEAPTYPE == 0 {
		return t.New(t, args, kwargs)
	}
	for _, baseObj := range t.Mro {
		base := baseObj.(*Type)
		if base == ObjectType {
			continue
		}
		fn, ok := base.Dict.Get("__new__")
		if !ok {
			continue
		}
		if fn == Object(tupleNewMethodObj) {
			return tupleNewImpl(t, args, kwargs)
		}
		if fn == Object(dictNewMethodObj) {
			return dictNewImpl(t, args, kwargs)
		}
		return callDunderNew(fn, t, args, kwargs)
	}
	return t.New(t, args, kwargs)
}

// callDunderNew calls a Python-level __new__ with cls prepended. CPython turns
// __new__ into a static method at class creation time, so a plain function in
// the class dictionary receives cls as its first argument.
func callDunderNew(fn Object, cls *Type, args Tuple, kwargs StringDict) (Object, error) {
	switch v := fn.(type) {
	case *StaticMethod:
		fn = v.Callable
	case *ClassMethod:
		fn = v.Callable
	}
	newArgs := make(Tuple, 0, len(args)+1)
	newArgs = append(newArgs, cls)
	newArgs = append(newArgs, args...)
	return Call(fn, newArgs, kwargs)
}

// tupleNewMethod implements tuple.__new__(cls, iterable=()).
func tupleNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "tuple.__new__(): not enough arguments")
	}
	cls, ok := args[0].(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "tuple.__new__(X): X is not a type object (%s)", args[0].Type().Name)
	}
	return tupleNewImpl(cls, args[1:], kwargs)
}

// tupleNewImpl implements the tuple.__new__ body for cls. It validates the
// iterable argument, builds the items with SequenceTuple and, for a heap
// subclass, returns a *Type instance carrying the items in TupleVal.
func tupleNewImpl(cls *Type, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "tuple() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "tuple() takes at most 1 argument (%d given)", len(args))
	}
	var items Tuple
	if len(args) == 1 {
		var err error
		items, err = SequenceTuple(args[0])
		if err != nil {
			return nil, err
		}
	}
	if cls == TupleType {
		if items == nil {
			return Tuple{}, nil
		}
		return items, nil
	}
	if !cls.IsSubtype(TupleType) {
		return nil, ExceptionNewf(TypeError, "tuple.__new__(%s): %s is not a subtype of tuple", cls.Name, cls.Name)
	}
	inst := cls.Alloc()
	inst.TupleVal = items
	return inst, nil
}

// objectNewMethod implements object.__new__(cls, *args, **kwargs).
func objectNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "object.__new__() takes exactly one argument (the type to instantiate)")
	}
	cls, ok := args[0].(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "object.__new__(X): X is not a type object (%s)", args[0].Type().Name)
	}
	if cls == ObjectType && (len(args) > 1 || kwargs.Len() != 0) {
		return nil, ExceptionNewf(TypeError, "object() takes no parameters")
	}
	return cls.Alloc(), nil
}

// tupleInstanceItems returns the tuple payload of a tuple or of a heap tuple
// subclass instance.
func tupleInstanceItems(o Object) (Tuple, bool) {
	switch v := o.(type) {
	case Tuple:
		return v, true
	case *Type:
		if v.ObjectType != nil && v.ObjectType != TypeType && v.ObjectType.IsSubtype(TupleType) {
			return v.TupleVal, true
		}
	}
	return nil, false
}

// tupleItemsReceiver resolves the receiver of a tuple protocol member for
// both the bound call (self is the tuple) and the unbound lookup path where
// TypeCall passes the receiver as the first positional argument.
func tupleItemsReceiver(name string, self Object, args Tuple) (Tuple, Tuple, error) {
	if items, ok := tupleInstanceItems(self); ok {
		return items, args, nil
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "unbound method tuple.%s() needs an argument", name)
	}
	if items, ok := tupleInstanceItems(args[0]); ok {
		return items, args[1:], nil
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'tuple' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// tupleClassReceiver reports whether the receiver is a heap class object that
// reaches tuple's protocol members through its MRO. Type.M__repr__ calls
// __repr__ through the class MRO, so a tuple subclass's class object would
// otherwise be rendered as a tuple instance.
func tupleClassReceiver(self Object, args Tuple) (*Type, bool) {
	recv := self
	if _, ok := self.(*Type); !ok && len(args) > 0 {
		recv = args[0]
	}
	t, ok := recv.(*Type)
	if !ok || t.ObjectType != TypeType {
		return nil, false
	}
	return t, true
}

// tupleDunderLen implements tuple.__len__ for tuple subclass instances.
func tupleDunderLen(self Object, args Tuple) (Object, error) {
	if _, ok := tupleClassReceiver(self, args); ok {
		return nil, ExceptionNewf(TypeError, "object of type 'type' has no len()")
	}
	items, rest, err := tupleItemsReceiver("__len__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	return Int(len(items)), nil
}

// tupleDunderGetitem implements tuple.__getitem__ for tuple subclass
// instances.
func tupleDunderGetitem(self Object, args Tuple) (Object, error) {
	items, rest, err := tupleItemsReceiver("__getitem__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "tuple.__getitem__() takes exactly one argument (%d given)", len(rest))
	}
	return items.M__getitem__(rest[0])
}

// tupleDunderIter implements tuple.__iter__ for tuple subclass instances.
func tupleDunderIter(self Object, args Tuple) (Object, error) {
	items, rest, err := tupleItemsReceiver("__iter__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	return NewIterator(items), nil
}

// tupleDunderRepr implements tuple.__repr__ for tuple subclass instances.
func tupleDunderRepr(self Object, args Tuple) (Object, error) {
	if t, ok := tupleClassReceiver(self, args); ok {
		return String(fmt.Sprintf("<class '%s'>", t.DisplayName())), nil
	}
	items, rest, err := tupleItemsReceiver("__repr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "expected 0 arguments, got %d", len(rest))
	}
	return items.M__repr__()
}

// tupleRichReceiver resolves the receiver and the comparison operand of a
// tuple rich comparison method for tuple subclasses (namedtuple relies on
// inheriting tuple ordering, as difflib's Match does).
func tupleRichReceiver(name string, self Object, args Tuple) (Tuple, Object, error) {
	items, rest, err := tupleItemsReceiver(name, self, args)
	if err != nil {
		return nil, nil, err
	}
	if len(rest) != 1 {
		return nil, nil, ExceptionNewf(TypeError,
			"expected 1 argument, got %d", len(rest))
	}
	return items, rest[0], nil
}

// tupleCompareOther returns the items of other when it is a tuple or tuple
// subclass, so a namedtuple compares with tuples and other namedtuples.
func tupleCompareOther(other Object) (Tuple, bool) {
	return tupleInstanceItems(other)
}

// tupleDunderEq implements tuple.__eq__ for tuple subclass instances.
func tupleDunderEq(self Object, args Tuple) (Object, error) {
	items, other, err := tupleRichReceiver("__eq__", self, args)
	if err != nil {
		return nil, err
	}
	b, ok := tupleCompareOther(other)
	if !ok {
		return NotImplemented, nil
	}
	return items.M__eq__(b)
}

// tupleDunderNe implements tuple.__ne__ for tuple subclass instances.
func tupleDunderNe(self Object, args Tuple) (Object, error) {
	items, other, err := tupleRichReceiver("__ne__", self, args)
	if err != nil {
		return nil, err
	}
	b, ok := tupleCompareOther(other)
	if !ok {
		return NotImplemented, nil
	}
	return items.M__ne__(b)
}

// tupleDunderOrder compares a tuple subclass instance with another tuple.
func tupleDunderOrder(name, op string, self Object, args Tuple) (Object, error) {
	items, other, err := tupleRichReceiver(name, self, args)
	if err != nil {
		return nil, err
	}
	b, ok := tupleCompareOther(other)
	if !ok {
		return NotImplemented, nil
	}
	return tupleCompare(items, b, op)
}

// tupleDunderLt implements tuple.__lt__ for tuple subclass instances.
func tupleDunderLt(self Object, args Tuple) (Object, error) {
	return tupleDunderOrder("__lt__", "<", self, args)
}

// tupleDunderLe implements tuple.__le__ for tuple subclass instances.
func tupleDunderLe(self Object, args Tuple) (Object, error) {
	return tupleDunderOrder("__le__", "<=", self, args)
}

// tupleDunderGt implements tuple.__gt__ for tuple subclass instances.
func tupleDunderGt(self Object, args Tuple) (Object, error) {
	return tupleDunderOrder("__gt__", ">", self, args)
}

// tupleDunderGe implements tuple.__ge__ for tuple subclass instances.
func tupleDunderGe(self Object, args Tuple) (Object, error) {
	return tupleDunderOrder("__ge__", ">=", self, args)
}
