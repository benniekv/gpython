// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Metaclass support: type.__new__, type.__setattr__, type.__delattr__, and
// the __mro__/__bases__/__base__/mro() class attributes.
//
// Phase 56 needs these for the Python-defined metaclasses in Lib/enum.py and
// the abc.ABCMeta implementation. A class whose metaclass is a heap subclass
// of type has ObjectType set to that metaclass; IsClass tells the two kinds
// of *Type (class objects versus heap instances) apart.

package pytypes

// IsClass reports whether t is a class object, that is its metatype is type
// or a subclass of type. A heap class instance is a *Type whose ObjectType is
// a class that does not derive from type, so it returns false for instances.
func (t *Type) IsClass() bool {
	if t == nil || t.ObjectType == nil {
		return false
	}
	return t.ObjectType == TypeType || t.ObjectType.IsSubtype(TypeType)
}

// typeReceiver resolves the receiver of a type method call for both the bound
// call (self is the class) and the unbound call through type.__new__ (the
// class is the first positional argument).
func typeReceiver(name string, self Object, args Tuple) (*Type, Tuple, error) {
	if t, ok := self.(*Type); ok {
		return t, args, nil
	}
	if len(args) > 0 {
		if t, ok := args[0].(*Type); ok {
			return t, args[1:], nil
		}
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' requires a 'type' object", name)
}

// typeNewMethod implements type.__new__(metacls, name, bases, namespace, **kw).
func typeNewMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) < 4 {
		return nil, ExceptionNewf(TypeError, "type.__new__() takes exactly 3 arguments (%d given)", len(args))
	}
	metacls, ok := args[0].(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "type.__new__(X): X is not a type object (%s)", args[0].Type().Name)
	}
	return TypeNew(metacls, args[1:], kwargs)
}

// typeSetattrMethod implements type.__setattr__(cls, name, value).
func typeSetattrMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest, err := typeReceiver("__setattr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 2 || kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "type.__setattr__() takes exactly 2 arguments")
	}
	nameObj, value := rest[0], rest[1]
	name, err := AttributeName(nameObj)
	if err != nil {
		return nil, err
	}
	if cls.Flags&TPFLAGS_HEAPTYPE == 0 {
		return nil, typeAttrError(name, cls)
	}
	if cls.Dict.data == nil {
		return nil, ExceptionNewf(SystemError, "nil Dict in %s", cls.Type().Name)
	}
	if name == "__name__" || name == "__qualname__" {
		text, isString := value.(String)
		if !isString {
			return nil, ExceptionNewf(TypeError, "can only assign string to %s.%s, not '%s'", cls.Name, name, value.Type().Name)
		}
		if name == "__name__" {
			cls.Name = string(text)
		} else {
			cls.Qualname = string(text)
		}
	}
	cls.Dict.Set(name, value)
	return None, nil
}

// typeDelattrMethod implements type.__delattr__(cls, name).
func typeDelattrMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest, err := typeReceiver("__delattr__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 || kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "type.__delattr__() takes exactly 1 argument")
	}
	name, err := AttributeName(rest[0])
	if err != nil {
		return nil, err
	}
	if cls.Flags&TPFLAGS_HEAPTYPE == 0 {
		if err := immutableTypeAttrError(cls, name); err != nil {
			return nil, err
		}
		return nil, ExceptionNewf(TypeError, "cannot delete '%s' attribute of immutable type '%s'", name, cls.Name)
	}
	if cls.Dict.data != nil && cls.Dict.Delete(name) {
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "'%s' has no attribute '%s'", cls.Type().Name, name)
}

// typeMroMethod implements type.mro(cls), returning the method resolution
// order as a list.
func typeMroMethod(self Object, args Tuple, kwargs StringDict) (Object, error) {
	cls, rest, err := typeReceiver("mro", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 || kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "mro() takes no arguments")
	}
	out := make([]Object, len(cls.Mro))
	copy(out, cls.Mro)
	return &List{Items: out}, nil
}

// metaclassNewFunc returns the first custom __new__ in a metaclass's MRO. The
// builtin type.__new__ StaticMethod and object.__new__ are not custom, so a
// metaclass without its own __new__ lets TypeNew create the class itself.
func metaclassNewFunc(metaclass *Type) (bool, Object) {
	for _, baseObj := range metaclass.Mro {
		base := baseObj.(*Type)
		fn, ok := base.Dict.Get("__new__")
		if !ok {
			continue
		}
		if sm, ok := fn.(*StaticMethod); ok {
			if m, ok := sm.Callable.(*Method); ok && m.Name == "__new__" && m.Module == nil {
				return false, nil
			}
		}
		if fn == Object(objectNewMethodObj) {
			return false, nil
		}
		return true, fn
	}
	return false, nil
}

// typeMappingToDict copies a class namespace mapping into a StringDict. It
// is used when type.__new__ receives a dict subclass or other mapping instead
// of a plain dict, as PEP 3115's __prepare__ allows.
func typeMappingToDict(obj Object) (StringDict, error) {
	if d, ok := dictPayload(obj); ok {
		return d.Copy(), nil
	}
	keysFn, err := GetAttrString(obj, "keys")
	if err != nil {
		return StringDict{}, ExceptionNewf(TypeError, "type.__new__() argument 3 must be dict, not %s", obj.Type().Name)
	}
	keysObj, err := Call(keysFn, Tuple{}, StringDict{})
	if err != nil {
		return StringDict{}, err
	}
	out := NewStringDict()
	iter, err := Iter(keysObj)
	if err != nil {
		return StringDict{}, err
	}
	for {
		keyObj, err := Next(iter)
		if err != nil {
			if IsException(StopIteration, err) {
				break
			}
			return StringDict{}, err
		}
		value, err := GetItem(obj, keyObj)
		if err != nil {
			return StringDict{}, err
		}
		key, ok := keyObj.(String)
		if !ok {
			return StringDict{}, ExceptionNewf(TypeError, "type.__new__() keys must be strings")
		}
		out.Set(string(key), value)
	}
	return out, nil
}

// callSetName invokes __set_name__(owner, name) on every descriptor in cls's
// dictionary that defines it, as CPython's type_new does after the class is
// ready. Lib/enum.py's _proto_member relies on this to turn each class-body
// placeholder into an enum member.
func callSetName(cls *Type) error {
	for _, item := range cls.Dict.Items() {
		attr, err := GetAttrString(item.Value, "__set_name__")
		if err != nil {
			if IsException(AttributeError, err) {
				continue
			}
			return err
		}
		if _, err := Call(attr, Tuple{cls, String(item.Key)}, NewStringDict()); err != nil {
			return err
		}
	}
	return nil
}

// mroMethodObj is the builtin type.mro method. mro_internal skips it so the
// internal Go MRO computation is used rather than calling the Python-visible
// method with no receiver.
var mroMethodObj *Method

// init installs the type methods and the __mro__, __bases__ and __base__
// properties needed by Python-defined metaclasses and the carried enum
// module.
func init() {
	mroMethodObj = MustNewMethod("mro", typeMroMethod, 0,
		"Return a type's method resolution order.")
	TypeType.Dict.Set("__new__", &StaticMethod{Callable: MustNewMethod("__new__", typeNewMethod, 0,
		"Create and return a new object.  See help(type) for accurate signature.")})
	TypeType.Dict.Set("__setattr__", MustNewMethod("__setattr__", typeSetattrMethod, 0,
		"Implement setattr(self, name, value)."))
	TypeType.Dict.Set("__delattr__", MustNewMethod("__delattr__", typeDelattrMethod, 0,
		"Implement delattr(self, name)."))
	TypeType.Dict.Set("mro", mroMethodObj)
	TypeType.Dict.Set("__mro__", &Property{
		Fget: func(self Object) (Object, error) {
			t, ok := self.(*Type)
			if !ok || !t.IsClass() {
				return nil, ExceptionNewf(TypeError, "descriptor '__mro__' for 'type' objects doesn't apply to a '%s' object", self.Type().Name)
			}
			if t.Mro == nil {
				if err := t.Ready(); err != nil {
					return nil, err
				}
			}
			return t.Mro, nil
		},
	})
	TypeType.Dict.Set("__bases__", &Property{
		Fget: func(self Object) (Object, error) {
			t, ok := self.(*Type)
			if !ok || !t.IsClass() {
				return nil, ExceptionNewf(TypeError, "descriptor '__bases__' for 'type' objects doesn't apply to a '%s' object", self.Type().Name)
			}
			if t.Bases == nil {
				return Tuple{}, nil
			}
			return t.Bases, nil
		},
		Fset: func(self, value Object) error {
			t, ok := self.(*Type)
			if !ok || !t.IsClass() {
				return typeAttrError("__bases__", self)
			}
			bases, ok := value.(Tuple)
			if !ok {
				return ExceptionNewf(TypeError, "__bases__ must be a tuple of classes")
			}
			if len(bases) == 0 {
				bases = Tuple{Object(ObjectType)}
			}
			for _, baseObj := range bases {
				base, isClass := baseObj.(*Type)
				if !isClass || !base.IsClass() {
					return ExceptionNewf(TypeError, "__bases__ must be a tuple of classes")
				}
			}
			newBase, err := best_base(bases)
			if err != nil {
				return err
			}
			// CPython rejects an assignment that changes the instance layout.
			if newBase.solid_base() != t.solid_base() {
				return ExceptionNewf(TypeError, "__bases__ assignment: '%s' object layout differs from '%s'", newBase.Name, t.solid_base().Name)
			}
			t.Bases = bases
			t.Base = newBase
			return t.mro_internal()
		},
	})
	TypeType.Dict.Set("__base__", &Property{
		Fget: func(self Object) (Object, error) {
			t, ok := self.(*Type)
			if !ok || !t.IsClass() {
				return nil, ExceptionNewf(TypeError, "descriptor '__base__' for 'type' objects doesn't apply to a '%s' object", self.Type().Name)
			}
			if t.Base == nil {
				return None, nil
			}
			return t.Base, nil
		},
	})
}
