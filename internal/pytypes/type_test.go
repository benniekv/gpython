// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import "testing"

func TestIsSubType(t *testing.T) {
	for _, test := range []struct {
		a    *Type
		b    *Type
		want bool
	}{
		{ValueError, ValueError, true},
		{ValueError, ExceptionType, true},
		{ExceptionType, ValueError, false},
	} {
		got := test.a.IsSubtype(test.b)
		if test.want != got {
			t.Errorf("%v.IsSubtype(%v) want %v got %v", test.a.Name, test.b.Name, test.want, got)
		}
	}
}

func TestMro(t *testing.T) {
	for _, test := range []struct {
		t    *Type
		want []*Type
	}{
		{ObjectType, []*Type{ObjectType}},
		{BaseException, []*Type{BaseException, ObjectType}},
		{ExceptionType, []*Type{ExceptionType, BaseException, ObjectType}},
		{ValueError, []*Type{ValueError, ExceptionType, BaseException, ObjectType}},
	} {
		got := test.t.Mro
		if len(test.want) != len(got) {
			t.Errorf("differing lengths: want %v, got %v", test.want, got)
		} else {
			for i := range got {
				baseGot := got[i].(*Type)
				baseWant := test.want[i]
				if baseGot != baseWant {
					t.Errorf("mro[%d] want %s got %s", i, baseWant.Name, baseGot.Name)
				}

			}
		}
	}
}

// TestNewTypeMetatype checks that the type of a Go-defined type is its
// metatype, TypeType.
//
// NewTypeFlags used to set the new type's ObjectType to its BASE type, so
// type(RuntimeError) reported Exception, a Python class deriving from an
// exception was built with ExceptionType as its metaclass, and
// `class E(RuntimeError): pass` bound E to an exception INSTANCE. The
// frozen importlib bootstrap failed on its first class definition. Found by
// the phase 1 smoke test (`import importlib`).
func TestNewTypeMetatype(t *testing.T) {
	for _, typ := range []*Type{ObjectType, IntType, StringType, ListType, ValueError, RuntimeError, ExceptionType} {
		got := typ.Type()
		if got == nil {
			t.Errorf("type(%s) is nil, want type", typ.Name)
			continue
		}
		if got != TypeType {
			t.Errorf("type(%s) = %s, want type", typ.Name, got.Name)
		}
	}
	if ValueError.Type() == ExceptionType {
		t.Error("type(ValueError) is its base Exception, not its metatype")
	}
}
