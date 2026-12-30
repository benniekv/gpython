// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 750 template strings: the runtime Template and Interpolation objects of
// string.templatelib, the TemplateIter iterator and the module's convert
// helper.
//
// CPython 3.15.2 and 3.15.3 define these objects in Objects/templateobject.c
// and Objects/interpolationobject.c with the module name string.templatelib,
// identity equality and hashing, read-only attributes and a TemplateIter that
// interleaves the strings tuple with the interpolations tuple skipping empty
// strings.  This file implements the same measured surface in Go; the small
// string.templatelib module shim that exposes them is registered in this
// package's init until the full string package carry (phase 59).
// Package templatelib implements the PEP 750 string.templatelib runtime
// objects: Template, Interpolation, TemplateIter and convert.
package templatelib

import (
	"github.com/go-python/gpython/internal/python"
	"reflect"
	"strings"
)

// TemplateType is string.templatelib.Template.
var TemplateType = python.NewTypeInModule("Template", "string.templatelib", "Template object")

// InterpolationType is string.templatelib.Interpolation.
var InterpolationType = python.NewTypeInModule("Interpolation", "string.templatelib", "Interpolation object")

// TemplateIterType is string.templatelib.TemplateIter, the iterator a Template
// returns from iter().
var TemplateIterType = python.NewTypeInModule("TemplateIter", "string.templatelib", "Template iterator object")

// Template is a t-string template: its strings tuple always has one more item
// than its interpolations tuple.
type Template struct {
	// Strings holds the literal pieces in source order.
	Strings python.Tuple
	// Interpolations holds the *Interpolation values in source order.
	Interpolations python.Tuple
}

// Interpolation is one replacement field of a Template.  Value is the
// evaluated expression, Expression the source text of that expression,
// Conversion None or one of the strings "s", "r" or "a", and FormatSpec the
// format specification string (empty when the field has no spec).
type Interpolation struct {
	// Value is the evaluated expression inside the braces.
	Value python.Object
	// Expression is the expression source text the scanner recorded.
	Expression python.Object
	// Conversion is None or the single-character conversion str.
	Conversion python.Object
	// FormatSpec is the format specification str ("" when absent).
	FormatSpec python.Object
}

// Type returns the Python type object of the Template.
func (t *Template) Type() *python.Type { return TemplateType }

// Type returns the Python type object of the Interpolation.
func (i *Interpolation) Type() *python.Type { return InterpolationType }

// init installs the t-string constructors, attributes and special methods that
// are not discovered by Go method reflection (the read-only members and the
// generic alias support).
func init() {
	TemplateType.New = templateNew
	InterpolationType.New = interpolationNew
	TemplateIterType.New = templateIterNew

	TemplateType.Dict.Set("strings", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Template).Strings, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	TemplateType.Dict.Set("interpolations", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Template).Interpolations, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	TemplateType.Dict.Set("values", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return templateValues(self.(*Template)) },
		Fset: python.ReadOnlyAttrSetter("values", templateOwnerName),
		Fdel: func(self python.Object) error {
			return python.ExceptionNewf(python.AttributeError, "attribute 'values' of '%s' objects is not writable",
				templateOwnerName(self))
		},
	})
	TemplateType.Dict.Set("__class_getitem__",
		python.MustNewMethod("__class_getitem__", python.GenericAliasClassGetItem, python.METH_CLASS,
			"Template supports [] for generic usage"))

	InterpolationType.Dict.Set("value", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Interpolation).Value, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("expression", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Interpolation).Expression, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("conversion", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Interpolation).Conversion, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("format_spec", &python.Property{
		Fget: func(self python.Object) (python.Object, error) { return self.(*Interpolation).FormatSpec, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	// CPython gives Interpolation a __match_args__ tuple; Template has none.
	InterpolationType.Dict.Set("__match_args__", python.Tuple{
		python.String("value"), python.String("expression"), python.String("conversion"), python.String("format_spec"),
	})
	InterpolationType.Dict.Set("__class_getitem__",
		python.MustNewMethod("__class_getitem__", python.GenericAliasClassGetItem, python.METH_CLASS,
			"Interpolations are generic over the types of their values"))

}

// isNoneObject reports whether o is absent or Python's None, matching the
// core helper of the same name.
func isNoneObject(o python.Object) bool {
	return o == nil || o == python.None
}

// templateOwnerName is the type name CPython puts in Template's read-only
// property errors, which uses the module-qualified tp_name.
func templateOwnerName(self python.Object) string {
	return "string.templatelib.Template"
}

// templateReadonlyMember is the setter of the read-only member attributes
// strings, interpolations, value, expression, conversion and format_spec,
// which CPython implements as Py_T_OBJECT_EX members and reports as
// "readonly attribute".
func templateReadonlyMember(self, value python.Object) error {
	return python.ExceptionNewf(python.AttributeError, "readonly attribute")
}

// templateReadonlyMemberDelete is the deleter of the same member attributes.
func templateReadonlyMemberDelete(self python.Object) error {
	return python.ExceptionNewf(python.AttributeError, "readonly attribute")
}

// templateValues returns the tuple of interpolation values Template.values
// builds on every access.
func templateValues(t *Template) (python.Object, error) {
	values := make(python.Tuple, len(t.Interpolations))
	for i, item := range t.Interpolations {
		interp, ok := item.(*Interpolation)
		if !ok {
			return nil, python.ExceptionNewf(python.SystemError, "Template interpolations item is not an Interpolation")
		}
		values[i] = interp.Value
	}
	return values, nil
}

// templateArgTypeName is CPython's %T for the Template constructor's TypeError
// text: the argument's type name, which for None is NoneType.
func templateArgTypeName(obj python.Object) string {
	return obj.Type().DisplayName()
}

// interpolationArgTypeName is CPython's _PyArg_BadArgument type text for the
// Interpolation constructor and convert: "None" for None and the type name
// otherwise.
func interpolationArgTypeName(obj python.Object) string {
	if isNoneObject(obj) {
		return "None"
	}
	return obj.Type().DisplayName()
}

// templateNew implements Template(*args).  Only positional str and
// Interpolation arguments are accepted; adjacent strings concatenate, every
// interpolation is surrounded by a string (an empty one is inserted when
// needed) and the constructor rejects every other argument type with
// CPython's measured message.
func templateNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if kwargs.Len() > 0 {
		return nil, python.ExceptionNewf(python.TypeError, "Template.__new__ only accepts *args arguments")
	}
	lastWasStr := false
	stringsLen := 0
	interpLen := 0
	for _, item := range args {
		switch item.(type) {
		case python.String:
			if !lastWasStr {
				stringsLen++
			}
			lastWasStr = true
		case *Interpolation:
			if !lastWasStr {
				stringsLen++
			}
			interpLen++
			lastWasStr = false
		default:
			return nil, python.ExceptionNewf(python.TypeError,
				"Template.__new__ *args need to be of type 'str' or 'Interpolation', got %s",
				templateArgTypeName(item))
		}
	}
	if !lastWasStr {
		stringsLen++
	}
	stringsTuple := make(python.Tuple, stringsLen)
	interpolations := make(python.Tuple, interpLen)
	stringsIdx, interpIdx := 0, 0
	lastWasStr = false
	for _, item := range args {
		switch v := item.(type) {
		case python.String:
			if lastWasStr {
				prev := stringsTuple[stringsIdx-1].(python.String)
				stringsTuple[stringsIdx-1] = prev + v
			} else {
				stringsTuple[stringsIdx] = v
				stringsIdx++
			}
			lastWasStr = true
		case *Interpolation:
			if !lastWasStr {
				stringsTuple[stringsIdx] = python.String("")
				stringsIdx++
			}
			interpolations[interpIdx] = v
			interpIdx++
			lastWasStr = false
		}
	}
	if !lastWasStr {
		stringsTuple[stringsIdx] = python.String("")
	}
	return &Template{Strings: stringsTuple, Interpolations: interpolations}, nil
}

// interpolationNew implements Interpolation(value, expression=”,
// conversion=None, format_spec=”).  The argument binding and validation
// reproduce CPython 3.15's clinic-generated argument parser: value is
// required, the other three accept keywords, expression and format_spec must
// be str, and conversion is None or one of 's', 'a' or 'r'.
func interpolationNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	names := [4]string{"value", "expression", "conversion", "format_spec"}
	if len(args) > len(names) {
		return nil, python.ExceptionNewf(python.TypeError, "Interpolation() takes at most 4 arguments (%d given)", len(args))
	}
	var vals [4]python.Object
	var set [4]bool
	for i, arg := range args {
		vals[i] = arg
		set[i] = true
	}
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range names {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, python.ExceptionNewf(python.TypeError, "Interpolation() got an unexpected keyword argument '%s'", item.Key)
		}
		if set[idx] {
			return nil, python.ExceptionNewf(python.TypeError,
				"argument for Interpolation() given by name ('%s') and position (%d)", item.Key, idx+1)
		}
		vals[idx] = item.Value
		set[idx] = true
	}
	if !set[0] {
		return nil, python.ExceptionNewf(python.TypeError, "Interpolation() missing required argument 'value' (pos 1)")
	}
	expression := python.Object(python.String(""))
	if set[1] {
		s, ok := vals[1].(python.String)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "Interpolation() argument 'expression' must be str, not %s",
				interpolationArgTypeName(vals[1]))
		}
		expression = s
	}
	conversion := python.Object(python.None)
	if set[2] {
		switch v := vals[2].(type) {
		case python.NoneType:
			conversion = python.None
		case python.String:
			if len(v) != 1 || !strings.ContainsRune("sar", rune(v[0])) {
				return nil, python.ExceptionNewf(python.ValueError,
					"Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'")
			}
			conversion = v
		default:
			return nil, python.ExceptionNewf(python.TypeError, "Interpolation() argument 'conversion' must be str, not %s",
				interpolationArgTypeName(vals[2]))
		}
	}
	formatSpec := python.Object(python.String(""))
	if set[3] {
		s, ok := vals[3].(python.String)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "Interpolation() argument 'format_spec' must be str, not %s",
				interpolationArgTypeName(vals[3]))
		}
		formatSpec = s
	}
	return &Interpolation{Value: vals[0], Expression: expression, Conversion: conversion, FormatSpec: formatSpec}, nil
}

// templateIterNew rejects direct construction of TemplateIter, matching
// CPython 3.15's "cannot create 'string.templatelib.TemplateIter' instances".
func templateIterNew(metatype *python.Type, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return nil, python.ExceptionNewf(python.TypeError, "cannot create 'string.templatelib.TemplateIter' instances")
}

// BuildInterpolation builds the Interpolation a BUILD_INTERPOLATION
// instruction pushes.  conversion is CPython's conversion code: 0 for none,
// 1 for 's', 2 for 'r' and 3 for 'a'; expression and formatSpec are the
// expression source string and the format specification string.
func BuildInterpolation(value, expression python.Object, conversion int, formatSpec python.Object) (python.Object, error) {
	var conv python.Object
	switch conversion {
	case 0:
		conv = python.None
	case 1:
		conv = python.String("s")
	case 2:
		conv = python.String("r")
	case 3:
		conv = python.String("a")
	default:
		return nil, python.ExceptionNewf(python.SystemError,
			"Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'")
	}
	return &Interpolation{Value: value, Expression: expression, Conversion: conv, FormatSpec: formatSpec}, nil
}

// BuildTemplate builds the Template a BUILD_TEMPLATE instruction pushes from
// its strings and interpolations tuples.
func BuildTemplate(strings, interpolations python.Tuple) *Template {
	return &Template{Strings: strings, Interpolations: interpolations}
}

// M__repr__ returns CPython 3.15's Template repr.
func (t *Template) M__repr__() (python.Object, error) {
	stringsRepr, err := python.ReprAsString(t.Strings)
	if err != nil {
		return nil, err
	}
	interpsRepr, err := python.ReprAsString(t.Interpolations)
	if err != nil {
		return nil, err
	}
	return python.String("Template(strings=" + stringsRepr + ", interpolations=" + interpsRepr + ")"), nil
}

// M__iter__ returns a TemplateIter over the strings and interpolations.
func (t *Template) M__iter__() (python.Object, error) {
	return &TemplateIter{Strings: t.Strings, Interpolations: t.Interpolations, fromStrings: true}, nil
}

// M__eq__ compares Templates by identity, matching CPython's default object
// equality (the Template type has no tp_richcompare).
func (t *Template) M__eq__(other python.Object) (python.Object, error) {
	o, ok := other.(*Template)
	return python.NewBool(ok && o == t), nil
}

// M__ne__ is the negation of M__eq__.
func (t *Template) M__ne__(other python.Object) (python.Object, error) {
	o, ok := other.(*Template)
	return python.NewBool(!ok || o != t), nil
}

// M__hash__ returns the identity hash of the Template, matching CPython's
// default object hash slot.
func (t *Template) M__hash__() (python.Object, error) {
	return python.Int(int64(reflect.ValueOf(t).Pointer())), nil
}

// M__add__ concatenates two Templates: the last string of the left template
// and the first string of the right template merge, and the interpolations
// tuples concatenate.  A non-Template operand raises CPython's measured
// "can only concatenate" TypeError.
func (t *Template) M__add__(other python.Object) (python.Object, error) {
	o, ok := other.(*Template)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError,
			"can only concatenate string.templatelib.Template (not %q) to string.templatelib.Template",
			other.Type().DisplayName())
	}
	if len(t.Strings) == 0 || len(o.Strings) == 0 {
		return nil, python.ExceptionNewf(python.SystemError, "Template strings tuple is empty")
	}
	leftLast, ok := t.Strings[len(t.Strings)-1].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.SystemError, "Template strings item is not a str")
	}
	rightFirst, ok := o.Strings[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.SystemError, "Template strings item is not a str")
	}
	newStrings := make(python.Tuple, 0, len(t.Strings)+len(o.Strings)-1)
	newStrings = append(newStrings, t.Strings[:len(t.Strings)-1]...)
	newStrings = append(newStrings, leftLast+rightFirst)
	newStrings = append(newStrings, o.Strings[1:]...)
	newInterps := make(python.Tuple, 0, len(t.Interpolations)+len(o.Interpolations))
	newInterps = append(newInterps, t.Interpolations...)
	newInterps = append(newInterps, o.Interpolations...)
	return &Template{Strings: newStrings, Interpolations: newInterps}, nil
}

// M__repr__ returns CPython 3.15's Interpolation repr.
func (i *Interpolation) M__repr__() (python.Object, error) {
	parts := make([]string, 4)
	fields := [4]python.Object{i.Value, i.Expression, i.Conversion, i.FormatSpec}
	for n, field := range fields {
		text, err := python.ReprAsString(field)
		if err != nil {
			return nil, err
		}
		parts[n] = text
	}
	return python.String("Interpolation(" + strings.Join(parts, ", ") + ")"), nil
}

// M__eq__ compares Interpolations by identity, matching CPython's default
// object equality.
func (i *Interpolation) M__eq__(other python.Object) (python.Object, error) {
	o, ok := other.(*Interpolation)
	return python.NewBool(ok && o == i), nil
}

// M__ne__ is the negation of M__eq__.
func (i *Interpolation) M__ne__(other python.Object) (python.Object, error) {
	o, ok := other.(*Interpolation)
	return python.NewBool(!ok || o != i), nil
}

// M__hash__ returns the identity hash of the Interpolation.
func (i *Interpolation) M__hash__() (python.Object, error) {
	return python.Int(int64(reflect.ValueOf(i).Pointer())), nil
}

// Interfaces the t-string objects satisfy.
var (
	_ python.I__repr__ = (*Template)(nil)
	_ python.I__iter__ = (*Template)(nil)
	_ python.I__add__  = (*Template)(nil)
	_ python.I__eq__   = (*Template)(nil)
	_ python.I__ne__   = (*Template)(nil)
	_ python.I__hash__ = (*Template)(nil)
	_ python.I__repr__ = (*Interpolation)(nil)
	_ python.I__eq__   = (*Interpolation)(nil)
	_ python.I__ne__   = (*Interpolation)(nil)
	_ python.I__hash__ = (*Interpolation)(nil)
	_ python.I__iter__ = (*TemplateIter)(nil)
	_ python.I__next__ = (*TemplateIter)(nil)
)
