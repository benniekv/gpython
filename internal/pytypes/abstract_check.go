// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Abstract class instantiation guard.
//
// CPython's type_call refuses to instantiate a class whose __abstractmethods__
// is non-empty with "Can't instantiate abstract class C without an
// implementation for abstract method 'm'". The abc module's ABCMeta fills the
// frozenset; this check enforces it in the shared constructor path.

package pytypes

import (
	"fmt"
	"sort"
	"strings"
)

// checkAbstract raises TypeError when cls names unimplemented abstract
// methods in its __abstractmethods__ frozenset.
func checkAbstract(cls *Type) error {
	if cls == nil || cls.Dict.data == nil {
		return nil
	}
	obj, ok := cls.Dict.Get("__abstractmethods__")
	if !ok {
		return nil
	}
	methods := abstractMethodNames(obj)
	if len(methods) == 0 {
		return nil
	}
	sort.Strings(methods)
	quoted := make([]string, len(methods))
	for i, name := range methods {
		quoted[i] = "'" + name + "'"
	}
	noun := "methods"
	if len(methods) == 1 {
		noun = "method"
	}
	return ExceptionNewf(TypeError, "Can't instantiate abstract class %s without an implementation for abstract %s %s",
		cls.Name, noun, strings.Join(quoted, ", "))
}

// abstractMethodNames extracts the method names from the frozenset or set
// stored in __abstractmethods__.
func abstractMethodNames(obj Object) []string {
	var items []Object
	switch s := obj.(type) {
	case *FrozenSet:
		items = setItems(&s.Set)
	case *Set:
		items = setItems(s)
	default:
		return nil
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		if name, ok := item.(String); ok {
			names = append(names, string(name))
		}
	}
	return names
}

// FormatAbstractMethods renders __abstractmethods__ in CPython's sorted form.
// It exists for tests and error reporting outside type_call.
func FormatAbstractMethods(obj Object) string {
	names := abstractMethodNames(obj)
	sort.Strings(names)
	return fmt.Sprintf("%v", names)
}
