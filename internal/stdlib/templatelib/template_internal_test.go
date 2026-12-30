// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Internal tests for the defensive SystemError paths of the PEP 750 template
// objects that a well-formed Python program cannot reach: a Template or
// TemplateIter built by Go code with malformed tuple members.  Everything
// reachable from Python is covered by internal/python/template_test.go.

package templatelib

import (
	"github.com/go-python/gpython/internal/pytypes"
	"testing"
)

// TestTemplateMalformedValuesAndAdd checks templateValues and M__add__ reject
// malformed Template members with SystemError instead of panicking.
func TestTemplateMalformedValuesAndAdd(t *testing.T) {
	bad := &Template{Strings: pytypes.Tuple{pytypes.String("")}, Interpolations: pytypes.Tuple{pytypes.String("not an interpolation")}}
	if _, err := templateValues(bad); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("templateValues malformed = %v, want SystemError", err)
	}
	good := &Template{Strings: pytypes.Tuple{pytypes.String("a")}, Interpolations: pytypes.Tuple{}}

	empty := &Template{Strings: pytypes.Tuple{}, Interpolations: pytypes.Tuple{}}
	if _, err := good.M__add__(empty); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("M__add__ empty left = %v, want SystemError", err)
	}
	if _, err := empty.M__add__(good); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("M__add__ empty right = %v, want SystemError", err)
	}
	badLeft := &Template{Strings: pytypes.Tuple{pytypes.Int(1)}, Interpolations: pytypes.Tuple{}}
	if _, err := (badLeft).M__add__(good); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("M__add__ non-str left last = %v, want SystemError", err)
	}
	badRight := &Template{Strings: pytypes.Tuple{pytypes.Int(1)}, Interpolations: pytypes.Tuple{}}
	if _, err := good.M__add__(badRight); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("M__add__ non-str right first = %v, want SystemError", err)
	}
	// A non-Template operand is the measured TypeError.
	if _, err := good.M__add__(pytypes.Int(1)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("M__add__ int = %v, want TypeError", err)
	}
	// The valid path merges the boundary strings.
	joined, err := good.M__add__(&Template{Strings: pytypes.Tuple{pytypes.String("b")}, Interpolations: pytypes.Tuple{}})
	if err != nil {
		t.Fatalf("M__add__ valid failed: %v", err)
	}
	if got := joined.(*Template).Strings[0]; got != pytypes.String("ab") {
		t.Errorf("M__add__ merged = %v, want ab", got)
	}
}

// TestTemplateIterMalformedStrings checks TemplateIter reports SystemError
// when its strings tuple holds a non-str item.
func TestTemplateIterMalformedStrings(t *testing.T) {
	it := &TemplateIter{Strings: pytypes.Tuple{pytypes.Int(1)}, Interpolations: pytypes.Tuple{}, fromStrings: true}
	if _, err := it.M__next__(); !pytypes.IsException(pytypes.SystemError, err) {
		t.Errorf("TemplateIter malformed next = %v, want SystemError", err)
	}
	it2 := &TemplateIter{Strings: pytypes.Tuple{}, Interpolations: pytypes.Tuple{}, fromStrings: true}
	if _, err := it2.M__next__(); err != pytypes.StopIteration {
		t.Errorf("TemplateIter exhausted = %v, want StopIteration", err)
	}
	it3 := &TemplateIter{Strings: pytypes.Tuple{pytypes.String("")}, Interpolations: pytypes.Tuple{}, fromStrings: true}
	if _, err := it3.M__next__(); err != pytypes.StopIteration {
		t.Errorf("TemplateIter empty string = %v, want StopIteration", err)
	}
}

// TestTemplateTypeFlags checks Template, Interpolation and TemplateIter are
// not subclassable base types and Interpolation carries __match_args__.
func TestTemplateTypeFlags(t *testing.T) {
	for _, ty := range []*pytypes.Type{TemplateType, InterpolationType, TemplateIterType} {
		if ty.Flags&pytypes.TPFLAGS_BASETYPE != 0 {
			t.Errorf("%s has TPFLAGS_BASETYPE; want a final type", ty.Name)
		}
	}
	if _, ok := InterpolationType.Dict.Get("__match_args__"); !ok {
		t.Error("InterpolationType lacks __match_args__")
	}
	if _, ok := TemplateType.Dict.Get("__match_args__"); ok {
		t.Error("TemplateType unexpectedly has __match_args__")
	}
}

// TestTemplateReprErrors checks the Template and Interpolation repr error
// paths when a member's repr cannot be rendered.
func TestTemplateReprErrors(t *testing.T) {
	bad := badReprObject{}
	tpl := &Template{Strings: pytypes.Tuple{bad}, Interpolations: pytypes.Tuple{}}
	if _, err := tpl.M__repr__(); err == nil {
		t.Error("Template.M__repr__ with a bad string member succeeded, want an error")
	}
	tpl2 := &Template{Strings: pytypes.Tuple{pytypes.String("a")}, Interpolations: pytypes.Tuple{bad}}
	if _, err := tpl2.M__repr__(); err == nil {
		t.Error("Template.M__repr__ with a bad interpolation member succeeded, want an error")
	}
	interp := &Interpolation{Value: bad, Expression: pytypes.String("x"), Conversion: pytypes.None, FormatSpec: pytypes.String("")}
	if _, err := interp.M__repr__(); err == nil {
		t.Error("Interpolation.M__repr__ with a bad value succeeded, want an error")
	}
}

// TestTemplateConvertNonStringRepr checks convert's 'a' path reports CPython's
// "__repr__ returned non-string" error when __repr__ returns a non-str.
func TestTemplateConvertNonStringRepr(t *testing.T) {
	// A Go object whose M__repr__ returns an Int stands in for a Python
	// class with a broken __repr__.
	bad := badReprObject{}
	_, err := templatelibConvert(nil, pytypes.Tuple{bad, pytypes.String("a")}, pytypes.StringDict{})
	if !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("convert('a') with non-string repr = %v, want TypeError", err)
	}
	if got, strErr := pytypes.StrAsString(err.(*pytypes.Exception)); strErr != nil || got != "__repr__ returned non-string (type int)" {
		t.Errorf("error text = %q (%v), want __repr__ returned non-string (type int)", got, strErr)
	}
}

// badReprObject is an Object whose repr is an Int rather than a String.
type badReprObject struct{}

// Type returns ObjectType for badReprObject.
func (badReprObject) Type() *pytypes.Type { return pytypes.ObjectType }

// M__repr__ returns an Int, which CPython rejects as a non-string repr.
func (badReprObject) M__repr__() (pytypes.Object, error) { return pytypes.Int(1), nil }
