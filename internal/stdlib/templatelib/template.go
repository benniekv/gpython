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
	"github.com/go-python/gpython/internal/pytypes"
	"reflect"
	"strings"
)

// TemplateType is string.templatelib.Template.
var TemplateType = pytypes.NewTypeInModule("Template", "string.templatelib", "Template object")

// InterpolationType is string.templatelib.Interpolation.
var InterpolationType = pytypes.NewTypeInModule("Interpolation", "string.templatelib", "Interpolation object")

// TemplateIterType is string.templatelib.TemplateIter, the iterator a Template
// returns from iter().
var TemplateIterType = pytypes.NewTypeInModule("TemplateIter", "string.templatelib", "Template iterator object")

// Template is a t-string template: its strings tuple always has one more item
// than its interpolations tuple.
type Template struct {
	// Strings holds the literal pieces in source order.
	Strings pytypes.Tuple
	// Interpolations holds the *Interpolation values in source order.
	Interpolations pytypes.Tuple
}

// Interpolation is one replacement field of a Template.  Value is the
// evaluated expression, Expression the source text of that expression,
// Conversion None or one of the strings "s", "r" or "a", and FormatSpec the
// format specification string (empty when the field has no spec).
type Interpolation struct {
	// Value is the evaluated expression inside the braces.
	Value pytypes.Object
	// Expression is the expression source text the scanner recorded.
	Expression pytypes.Object
	// Conversion is None or the single-character conversion str.
	Conversion pytypes.Object
	// FormatSpec is the format specification str ("" when absent).
	FormatSpec pytypes.Object
}

// Type returns the Python type object of the Template.
func (t *Template) Type() *pytypes.Type { return TemplateType }

// Type returns the Python type object of the Interpolation.
func (i *Interpolation) Type() *pytypes.Type { return InterpolationType }

// init installs the t-string constructors, attributes and special methods that
// are not discovered by Go method reflection (the read-only members and the
// generic alias support).
func init() {
	TemplateType.New = templateNew
	InterpolationType.New = interpolationNew
	TemplateIterType.New = templateIterNew

	TemplateType.Dict.Set("strings", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Template).Strings, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	TemplateType.Dict.Set("interpolations", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Template).Interpolations, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	TemplateType.Dict.Set("values", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return templateValues(self.(*Template)) },
		Fset: pytypes.ReadOnlyAttrSetter("values", templateOwnerName),
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "attribute 'values' of '%s' objects is not writable",
				templateOwnerName(self))
		},
	})
	TemplateType.Dict.Set("__class_getitem__",
		pytypes.MustNewMethod("__class_getitem__", pytypes.GenericAliasClassGetItem, pytypes.METH_CLASS,
			"Template supports [] for generic usage"))

	InterpolationType.Dict.Set("value", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Interpolation).Value, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("expression", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Interpolation).Expression, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("conversion", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Interpolation).Conversion, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	InterpolationType.Dict.Set("format_spec", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Interpolation).FormatSpec, nil },
		Fset: templateReadonlyMember,
		Fdel: templateReadonlyMemberDelete,
	})
	// CPython gives Interpolation a __match_args__ tuple; Template has none.
	InterpolationType.Dict.Set("__match_args__", pytypes.Tuple{
		pytypes.String("value"), pytypes.String("expression"), pytypes.String("conversion"), pytypes.String("format_spec"),
	})
	InterpolationType.Dict.Set("__class_getitem__",
		pytypes.MustNewMethod("__class_getitem__", pytypes.GenericAliasClassGetItem, pytypes.METH_CLASS,
			"Interpolations are generic over the types of their values"))

}

// isNoneObject reports whether o is absent or Python's None, matching the
// core helper of the same name.
func isNoneObject(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// templateOwnerName is the type name CPython puts in Template's read-only
// property errors, which uses the module-qualified tp_name.
func templateOwnerName(self pytypes.Object) string {
	return "string.templatelib.Template"
}

// templateReadonlyMember is the setter of the read-only member attributes
// strings, interpolations, value, expression, conversion and format_spec,
// which CPython implements as Py_T_OBJECT_EX members and reports as
// "readonly attribute".
func templateReadonlyMember(self, value pytypes.Object) error {
	return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
}

// templateReadonlyMemberDelete is the deleter of the same member attributes.
func templateReadonlyMemberDelete(self pytypes.Object) error {
	return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
}

// templateValues returns the tuple of interpolation values Template.values
// builds on every access.
func templateValues(t *Template) (pytypes.Object, error) {
	values := make(pytypes.Tuple, len(t.Interpolations))
	for i, item := range t.Interpolations {
		interp, ok := item.(*Interpolation)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Template interpolations item is not an Interpolation")
		}
		values[i] = interp.Value
	}
	return values, nil
}

// templateArgTypeName is CPython's %T for the Template constructor's TypeError
// text: the argument's type name, which for None is NoneType.
func templateArgTypeName(obj pytypes.Object) string {
	return obj.Type().DisplayName()
}

// interpolationArgTypeName is CPython's _PyArg_BadArgument type text for the
// Interpolation constructor and convert: "None" for None and the type name
// otherwise.
func interpolationArgTypeName(obj pytypes.Object) string {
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
func templateNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() > 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Template.__new__ only accepts *args arguments")
	}
	lastWasStr := false
	stringsLen := 0
	interpLen := 0
	for _, item := range args {
		switch item.(type) {
		case pytypes.String:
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
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"Template.__new__ *args need to be of type 'str' or 'Interpolation', got %s",
				templateArgTypeName(item))
		}
	}
	if !lastWasStr {
		stringsLen++
	}
	stringsTuple := make(pytypes.Tuple, stringsLen)
	interpolations := make(pytypes.Tuple, interpLen)
	stringsIdx, interpIdx := 0, 0
	lastWasStr = false
	for _, item := range args {
		switch v := item.(type) {
		case pytypes.String:
			if lastWasStr {
				prev := stringsTuple[stringsIdx-1].(pytypes.String)
				stringsTuple[stringsIdx-1] = prev + v
			} else {
				stringsTuple[stringsIdx] = v
				stringsIdx++
			}
			lastWasStr = true
		case *Interpolation:
			if !lastWasStr {
				stringsTuple[stringsIdx] = pytypes.String("")
				stringsIdx++
			}
			interpolations[interpIdx] = v
			interpIdx++
			lastWasStr = false
		}
	}
	if !lastWasStr {
		stringsTuple[stringsIdx] = pytypes.String("")
	}
	return &Template{Strings: stringsTuple, Interpolations: interpolations}, nil
}

// interpolationNew implements Interpolation(value, expression=”,
// conversion=None, format_spec=”).  The argument binding and validation
// reproduce CPython 3.15's clinic-generated argument parser: value is
// required, the other three accept keywords, expression and format_spec must
// be str, and conversion is None or one of 's', 'a' or 'r'.
func interpolationNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	names := [4]string{"value", "expression", "conversion", "format_spec"}
	if len(args) > len(names) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() takes at most 4 arguments (%d given)", len(args))
	}
	var vals [4]pytypes.Object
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
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() got an unexpected keyword argument '%s'", item.Key)
		}
		if set[idx] {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"argument for Interpolation() given by name ('%s') and position (%d)", item.Key, idx+1)
		}
		vals[idx] = item.Value
		set[idx] = true
	}
	if !set[0] {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() missing required argument 'value' (pos 1)")
	}
	expression := pytypes.Object(pytypes.String(""))
	if set[1] {
		s, ok := vals[1].(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() argument 'expression' must be str, not %s",
				interpolationArgTypeName(vals[1]))
		}
		expression = s
	}
	conversion := pytypes.Object(pytypes.None)
	if set[2] {
		switch v := vals[2].(type) {
		case pytypes.NoneType:
			conversion = pytypes.None
		case pytypes.String:
			if len(v) != 1 || !strings.ContainsRune("sar", rune(v[0])) {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError,
					"Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'")
			}
			conversion = v
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() argument 'conversion' must be str, not %s",
				interpolationArgTypeName(vals[2]))
		}
	}
	formatSpec := pytypes.Object(pytypes.String(""))
	if set[3] {
		s, ok := vals[3].(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Interpolation() argument 'format_spec' must be str, not %s",
				interpolationArgTypeName(vals[3]))
		}
		formatSpec = s
	}
	return &Interpolation{Value: vals[0], Expression: expression, Conversion: conversion, FormatSpec: formatSpec}, nil
}

// templateIterNew rejects direct construction of TemplateIter, matching
// CPython 3.15's "cannot create 'string.templatelib.TemplateIter' instances".
func templateIterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create 'string.templatelib.TemplateIter' instances")
}

// BuildInterpolation builds the Interpolation a BUILD_INTERPOLATION
// instruction pushes.  conversion is CPython's conversion code: 0 for none,
// 1 for 's', 2 for 'r' and 3 for 'a'; expression and formatSpec are the
// expression source string and the format specification string.
func BuildInterpolation(value, expression pytypes.Object, conversion int, formatSpec pytypes.Object) (pytypes.Object, error) {
	var conv pytypes.Object
	switch conversion {
	case 0:
		conv = pytypes.None
	case 1:
		conv = pytypes.String("s")
	case 2:
		conv = pytypes.String("r")
	case 3:
		conv = pytypes.String("a")
	default:
		return nil, pytypes.ExceptionNewf(pytypes.SystemError,
			"Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'")
	}
	return &Interpolation{Value: value, Expression: expression, Conversion: conv, FormatSpec: formatSpec}, nil
}

// BuildTemplate builds the Template a BUILD_TEMPLATE instruction pushes from
// its strings and interpolations tuples.
func BuildTemplate(strings, interpolations pytypes.Tuple) *Template {
	return &Template{Strings: strings, Interpolations: interpolations}
}

// M__repr__ returns CPython 3.15's Template repr.
func (t *Template) M__repr__() (pytypes.Object, error) {
	stringsRepr, err := pytypes.ReprAsString(t.Strings)
	if err != nil {
		return nil, err
	}
	interpsRepr, err := pytypes.ReprAsString(t.Interpolations)
	if err != nil {
		return nil, err
	}
	return pytypes.String("Template(strings=" + stringsRepr + ", interpolations=" + interpsRepr + ")"), nil
}

// M__iter__ returns a TemplateIter over the strings and interpolations.
func (t *Template) M__iter__() (pytypes.Object, error) {
	return &TemplateIter{Strings: t.Strings, Interpolations: t.Interpolations, fromStrings: true}, nil
}

// M__eq__ compares Templates by identity, matching CPython's default object
// equality (the Template type has no tp_richcompare).
func (t *Template) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Template)
	return pytypes.NewBool(ok && o == t), nil
}

// M__ne__ is the negation of M__eq__.
func (t *Template) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Template)
	return pytypes.NewBool(!ok || o != t), nil
}

// M__hash__ returns the identity hash of the Template, matching CPython's
// default object hash slot.
func (t *Template) M__hash__() (pytypes.Object, error) {
	return pytypes.Int(int64(reflect.ValueOf(t).Pointer())), nil
}

// M__add__ concatenates two Templates: the last string of the left template
// and the first string of the right template merge, and the interpolations
// tuples concatenate.  A non-Template operand raises CPython's measured
// "can only concatenate" TypeError.
func (t *Template) M__add__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Template)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"can only concatenate string.templatelib.Template (not %q) to string.templatelib.Template",
			other.Type().DisplayName())
	}
	if len(t.Strings) == 0 || len(o.Strings) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Template strings tuple is empty")
	}
	leftLast, ok := t.Strings[len(t.Strings)-1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Template strings item is not a str")
	}
	rightFirst, ok := o.Strings[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Template strings item is not a str")
	}
	newStrings := make(pytypes.Tuple, 0, len(t.Strings)+len(o.Strings)-1)
	newStrings = append(newStrings, t.Strings[:len(t.Strings)-1]...)
	newStrings = append(newStrings, leftLast+rightFirst)
	newStrings = append(newStrings, o.Strings[1:]...)
	newInterps := make(pytypes.Tuple, 0, len(t.Interpolations)+len(o.Interpolations))
	newInterps = append(newInterps, t.Interpolations...)
	newInterps = append(newInterps, o.Interpolations...)
	return &Template{Strings: newStrings, Interpolations: newInterps}, nil
}

// M__repr__ returns CPython 3.15's Interpolation repr.
func (i *Interpolation) M__repr__() (pytypes.Object, error) {
	parts := make([]string, 4)
	fields := [4]pytypes.Object{i.Value, i.Expression, i.Conversion, i.FormatSpec}
	for n, field := range fields {
		text, err := pytypes.ReprAsString(field)
		if err != nil {
			return nil, err
		}
		parts[n] = text
	}
	return pytypes.String("Interpolation(" + strings.Join(parts, ", ") + ")"), nil
}

// M__eq__ compares Interpolations by identity, matching CPython's default
// object equality.
func (i *Interpolation) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Interpolation)
	return pytypes.NewBool(ok && o == i), nil
}

// M__ne__ is the negation of M__eq__.
func (i *Interpolation) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Interpolation)
	return pytypes.NewBool(!ok || o != i), nil
}

// M__hash__ returns the identity hash of the Interpolation.
func (i *Interpolation) M__hash__() (pytypes.Object, error) {
	return pytypes.Int(int64(reflect.ValueOf(i).Pointer())), nil
}

// Interfaces the t-string objects satisfy.
var (
	_ pytypes.I__repr__ = (*Template)(nil)
	_ pytypes.I__iter__ = (*Template)(nil)
	_ pytypes.I__add__  = (*Template)(nil)
	_ pytypes.I__eq__   = (*Template)(nil)
	_ pytypes.I__ne__   = (*Template)(nil)
	_ pytypes.I__hash__ = (*Template)(nil)
	_ pytypes.I__repr__ = (*Interpolation)(nil)
	_ pytypes.I__eq__   = (*Interpolation)(nil)
	_ pytypes.I__ne__   = (*Interpolation)(nil)
	_ pytypes.I__hash__ = (*Interpolation)(nil)
	_ pytypes.I__iter__ = (*TemplateIter)(nil)
	_ pytypes.I__next__ = (*TemplateIter)(nil)
)
