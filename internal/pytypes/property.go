// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Property object

package pytypes

// A python Property object
//
// Fget/Fset/Fdel are Go accessors used by the runtime and the builtin types.
// PyFget/PyFset/PyFdel hold Python callables supplied through the property()
// builtin (used by CPython's 3.15 importlib source, for example
// ModuleSpec.cached). Doc is the doc string of a Go property; PyDoc is the
// Python-visible __doc__ value supplied to property().
type Property struct {
	Fget   func(self Object) (Object, error)
	Fset   func(self, value Object) error
	Fdel   func(self Object) error
	Doc    string
	PyFget Object
	PyFset Object
	PyFdel Object
	PyDoc  Object
}

var PropertyType = NewType("property", "property object")

// Type of this object
func (o *Property) Type() *Type {
	return PropertyType
}

// M__get__ invokes the getter.
//
// Accessing a property on the owning class returns the property object
// itself, as CPython does. On an instance it calls the Go accessor or the
// Python fget callable with the instance as its only argument.
func (p *Property) M__get__(instance, owner Object) (Object, error) {
	if isNoneObject(instance) {
		return p, nil
	}
	if p.Fget != nil {
		return p.Fget(instance)
	}
	if !isNoneObject(p.PyFget) {
		return Call(p.PyFget, Tuple{instance}, StringDict{})
	}
	return nil, ExceptionNewf(AttributeError, "property has no getter")
}

// M__set__ invokes the setter.
func (p *Property) M__set__(instance, value Object) (Object, error) {
	if p.Fset != nil {
		return None, p.Fset(instance, value)
	}
	if !isNoneObject(p.PyFset) {
		if _, err := Call(p.PyFset, Tuple{instance, value}, StringDict{}); err != nil {
			return nil, err
		}
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "can't set attribute")
}

// M__delete__ invokes the deleter.
func (p *Property) M__delete__(instance Object) (Object, error) {
	if p.Fdel != nil {
		return None, p.Fdel(instance)
	}
	if !isNoneObject(p.PyFdel) {
		if _, err := Call(p.PyFdel, Tuple{instance}, StringDict{}); err != nil {
			return nil, err
		}
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "can't delete attribute")
}

// M__getattr__ exposes the property's Python attributes.
//
// property.fget/fset/fdel return the callable (or None) and __doc__ returns
// the doc value. These are what importlib.util and ModuleSpec inspect on the
// property objects created by their class bodies.
func (p *Property) M__getattr__(name string) (Object, error) {
	switch name {
	case "fget":
		return propertyCallable(p.PyFget, p.Fget != nil), nil
	case "fset":
		return propertyCallable(p.PyFset, p.Fset != nil), nil
	case "fdel":
		return propertyCallable(p.PyFdel, p.Fdel != nil), nil
	case "__doc__":
		if !isNoneObject(p.PyDoc) {
			return p.PyDoc, nil
		}
		if p.Doc != "" {
			return String(p.Doc), nil
		}
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "'property' object has no attribute '%s'", name)
}

// propertyCallable returns the Python callable or None; a Go-only property
// has no Python callable to expose.
//
// Deviation from CPython 3.15: a Go-only property reports fget/fset/fdel as
// None rather than a bound builtin function, because the Go accessor is not a
// Python object.
func propertyCallable(pyObj Object, hasGo bool) Object {
	if !isNoneObject(pyObj) {
		return pyObj
	}
	_ = hasGo
	return None
}

// propertyNew implements the property(fget=None, fset=None, fdel=None,
// doc=None) constructor.
func propertyNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var fget, fset, fdel, doc Object = None, None, None, None
	err := ParseTupleAndKeywords(args, kwargs, "|OOOO:property",
		[]string{"fget", "fset", "fdel", "doc"}, &fget, &fset, &fdel, &doc)
	if err != nil {
		return nil, err
	}
	p := &Property{}
	if !isNoneObject(fget) {
		p.PyFget = fget
	}
	if !isNoneObject(fset) {
		p.PyFset = fset
	}
	if !isNoneObject(fdel) {
		p.PyFdel = fdel
	}
	if !isNoneObject(doc) {
		p.PyDoc = doc
		if str, ok := doc.(String); ok {
			p.Doc = string(str)
		}
	} else if !isNoneObject(p.PyFget) {
		// CPython inherits fget.__doc__ when doc is omitted.
		if fdoc, err := GetAttrString(p.PyFget, "__doc__"); err == nil {
			if str, ok := fdoc.(String); ok {
				p.PyDoc = str
				p.Doc = string(str)
			}
		}
	}
	return p, nil
}

// propertyWith returns a copy of p with one accessor replaced; it backs the
// getter/setter/deleter decorator methods.
func propertyWith(p *Property, which string, fn Object) (*Property, error) {
	clone := *p
	switch which {
	case "fget":
		clone.PyFget = fn
		clone.Fget = nil
	case "fset":
		clone.PyFset = fn
		clone.Fset = nil
	case "fdel":
		clone.PyFdel = fn
		clone.Fdel = nil
	}
	return &clone, nil
}

// propertyAccessorMethod builds a getter/setter/deleter method.
func propertyAccessorMethod(name, which string) func(self Object, args Tuple, kwargs StringDict) (Object, error) {
	return func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		var fn Object
		if err := UnpackTuple(args, kwargs, "property."+name, 1, 1, &fn); err != nil {
			return nil, err
		}
		p, ok := self.(*Property)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' for 'property' objects doesn't apply to a '%s' object", name, self.Type().Name)
		}
		return propertyWith(p, which, fn)
	}
}

// init installs the property constructor and decorator methods.
func init() {
	PropertyType.New = propertyNew
	PropertyType.Dict.Set("getter", MustNewMethod("getter", propertyAccessorMethod("getter", "fget"), 0,
		"Return a new property object with fget as the getter."))
	PropertyType.Dict.Set("setter", MustNewMethod("setter", propertyAccessorMethod("setter", "fset"), 0,
		"Return a new property object with fset as the setter."))
	PropertyType.Dict.Set("deleter", MustNewMethod("deleter", propertyAccessorMethod("deleter", "fdel"), 0,
		"Return a new property object with fdel as the deleter."))
}

// Interfaces
var _ I__get__ = (*Property)(nil)
var _ I__set__ = (*Property)(nil)
var _ I__delete__ = (*Property)(nil)
var _ I__getattr__ = (*Property)(nil)
