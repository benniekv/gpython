// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Functions to operate on any object

package pytypes

import (
	"fmt"
)

// Gets the attribute attr from object or returns nil
func ObjectGetAttr(o Object, attr string) Object {
	// FIXME
	return nil
}

// Gets the repr for an object
func ObjectRepr(o Object) Object {
	// FIXME
	return String(fmt.Sprintf("<%s %v>", o.Type().Name, o))
}

// Return whether the object is True or not
func ObjectIsTrue(o Object) (cmp bool, err error) {
	switch o {
	case True:
		return true, nil
	case False:
		return false, nil
	case None:
		return false, nil
	}

	var res Object
	switch t := o.(type) {
	case I__bool__:
		res, err = t.M__bool__()
	case I__len__:
		res, err = t.M__len__()
	case *Type:
		// SMOKE-FIX: class objects such as int and str were looked up through
		// their own instance __bool__ method, recursing until a stack
		// overflow once MakeBool delegated to ObjectIsTrue. A class object is
		// truthy unless its metaclass defines __bool__.
		if t.IsClass() {
			return true, nil
		}
		var ok bool
		if res, ok, err = TypeCall0(o, "__bool__"); ok {
			break
		}
		if res, ok, err = TypeCall0(o, "__len__"); ok {
			break
		}
		_ = ok // pass static-check
	}
	if err != nil {
		return false, err
	}

	switch t := res.(type) {
	case Bool:
		return t == True, nil
	case Int:
		return t > 0, nil
	}
	return true, nil
}

// Return whether the object is a sequence
func ObjectIsSequence(o Object) bool {
	switch t := o.(type) {
	case I__getitem__:
		return true
	case *Type:
		if t.GetAttrOrNil("__getitem__") != nil {
			return true
		}
	}
	return false
}
