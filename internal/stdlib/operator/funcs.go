// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The operator functions of Modules/_operator.c.

package operator

import (
	"reflect"

	"github.com/go-python/gpython/internal/pytypes"
)

// unaryMethod builds a module method for a one-argument operator function.
func unaryMethod(fn func(pytypes.Object) (pytypes.Object, error)) func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if kwargs.Len() != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "operator function takes no keyword arguments")
		}
		if len(args) != 1 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected 1 argument, got %d", len(args))
		}
		return fn(args[0])
	}
}

// binaryMethod builds a module method for a two-argument operator function.
func binaryMethod(fn func(a, b pytypes.Object) (pytypes.Object, error)) func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if kwargs.Len() != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "operator function takes no keyword arguments")
		}
		if len(args) != 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected 2 arguments, got %d", len(args))
		}
		return fn(args[0], args[1])
	}
}

// powMethod builds a module method for pow(a, b, c=None).
func powMethod(fn func(a, b, c pytypes.Object) (pytypes.Object, error)) func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if kwargs.Len() != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pow() takes no keyword arguments")
		}
		var c pytypes.Object = pytypes.None
		if len(args) < 2 || len(args) > 3 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "pow expected 2 or 3 arguments, got %d", len(args))
		}
		if len(args) == 3 {
			c = args[2]
		}
		return fn(args[0], args[1], c)
	}
}

// callMethod implements operator.call(obj, /, *args, **kwargs).
func callMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "call() takes at least 1 argument (0 given)")
	}
	return pytypes.Call(args[0], args[1:], kwargs)
}

// concatMethod implements operator.concat(a, b, /): a + b for sequences.
func concatMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "concat() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "concat expected 2 arguments, got %d", len(args))
	}
	switch args[0].(type) {
	case pytypes.String, pytypes.Bytes, *pytypes.ByteArray, *pytypes.List, pytypes.Tuple:
		return pytypes.Add(args[0], args[1])
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object can't be concatenated", args[0].Type().Name)
}

// containsMethod implements operator.contains(a, b, /): b in a.
func containsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "contains() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "contains expected 2 arguments, got %d", len(args))
	}
	if c, ok := args[0].(pytypes.I__contains__); ok {
		return c.M__contains__(args[1])
	}
	it, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return pytypes.False, nil
			}
			return nil, err
		}
		eq, err := pytypes.Eq(item, args[1])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			return pytypes.True, nil
		}
	}
}

// sequenceItems returns the items of an iterable or sequence as a tuple.
func sequenceItems(a pytypes.Object) (pytypes.Tuple, error) {
	it, err := pytypes.Iter(a)
	if err != nil {
		return nil, err
	}
	var items pytypes.Tuple
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return items, nil
			}
			return nil, err
		}
		items = append(items, item)
	}
}

// countOfMethod implements operator.countOf(a, b, /).
func countOfMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "countOf() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "countOf expected 2 arguments, got %d", len(args))
	}
	items, err := sequenceItems(args[0])
	if err != nil {
		return nil, err
	}
	count := 0
	for _, item := range items {
		eq, err := pytypes.Eq(item, args[1])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			count++
		}
	}
	return pytypes.Int(count), nil
}

// indexOfMethod implements operator.indexOf(a, b, /).
func indexOfMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "indexOf() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "indexOf expected 2 arguments, got %d", len(args))
	}
	items, err := sequenceItems(args[0])
	if err != nil {
		return nil, err
	}
	for i, item := range items {
		eq, err := pytypes.Eq(item, args[1])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			return pytypes.Int(i), nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "sequence.index(x): x not in sequence")
}

// delitemMethod implements operator.delitem(a, b, /).
func delitemMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "delitem() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "delitem expected 2 arguments, got %d", len(args))
	}
	return pytypes.DelItem(args[0], args[1])
}

// getitemMethod implements operator.getitem(a, b, /).
func getitemMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getitem() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "getitem expected 2 arguments, got %d", len(args))
	}
	return pytypes.GetItem(args[0], args[1])
}

// setitemMethod implements operator.setitem(a, b, c, /).
func setitemMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setitem() takes no keyword arguments")
	}
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "setitem expected 3 arguments, got %d", len(args))
	}
	return pytypes.SetItem(args[0], args[1], args[2])
}

// indexMethod implements operator.index(a, /).
func indexMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "index() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "index expected 1 argument, got %d", len(args))
	}
	index, err := pytypes.Index(args[0])
	if err != nil {
		return nil, err
	}
	return index, nil
}

// notMethod implements operator.not_(a, /).
func notMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "not_() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "not_ expected 1 argument, got %d", len(args))
	}
	return pytypes.Not(args[0])
}

// truthMethod implements operator.truth(a, /).
func truthMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "truth() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "truth expected 1 argument, got %d", len(args))
	}
	truth, err := pytypes.ObjectIsTrue(args[0])
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(truth), nil
}

// isSame reports object identity for operator.is_.
//
// Go interface equality panics for uncomparable dynamic types (tuple, bytes),
// so comparable values use == and slice-backed values compare their data
// pointer plus length.
func isSame(a, b pytypes.Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false
	}
	if ta.Comparable() {
		return a == b
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	if va.Kind() == reflect.Slice && vb.Kind() == reflect.Slice {
		return va.Len() == vb.Len() && va.Pointer() == vb.Pointer()
	}
	return false
}

// isMethod implements operator.is_(a, b, /).
func isMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_ expected 2 arguments")
	}
	return pytypes.NewBool(isSame(args[0], args[1])), nil
}

// isNotMethod implements operator.is_not(a, b, /).
func isNotMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_not expected 2 arguments")
	}
	return pytypes.NewBool(!isSame(args[0], args[1])), nil
}

// isNoneMethod implements operator.is_none(a, /).
func isNoneMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_none expected 1 argument")
	}
	return pytypes.NewBool(args[0] == pytypes.None), nil
}

// isNotNoneMethod implements operator.is_not_none(a, /).
func isNotNoneMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "is_not_none expected 1 argument")
	}
	return pytypes.NewBool(args[0] != pytypes.None), nil
}

// lengthHintMethod implements operator.length_hint(obj, default=0, /).
func lengthHintMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "length_hint() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "length_hint expected 1 or 2 arguments, got %d", len(args))
	}
	defaultHint := pytypes.Object(pytypes.Int(0))
	if len(args) == 2 {
		defaultHint = args[1]
	}
	if lenObj, err := pytypes.Len(args[0]); err == nil {
		return lenObj, nil
	}
	if hint, err := pytypes.GetAttrString(args[0], "__length_hint__"); err == nil {
		res, err := pytypes.Call(hint, pytypes.Tuple{}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
		n, err := pytypes.Index(res)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "__length_hint__() should return >= 0")
		}
		return n, nil
	}
	return defaultHint, nil
}

// compareDigestMethod implements operator._compare_digest(a, b, /).
//
// Only str and bytes-like objects are accepted. The comparison is a plain
// equality; gpython does not promise constant-time behaviour.
func compareDigestMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_compare_digest() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_compare_digest expected 2 arguments, got %d", len(args))
	}
	var aBytes, bBytes []byte
	var ok bool
	if aBytes, ok = digestBytes(args[0]); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "unsupported operand types(s) or combination of types: '%s' and '%s'", args[0].Type().Name, args[1].Type().Name)
	}
	if bBytes, ok = digestBytes(args[1]); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "unsupported operand types(s) or combination of types: '%s' and '%s'", args[0].Type().Name, args[1].Type().Name)
	}
	if len(aBytes) != len(bBytes) {
		return pytypes.False, nil
	}
	diff := byte(0)
	for i := range aBytes {
		diff |= aBytes[i] ^ bBytes[i]
	}
	return pytypes.NewBool(diff == 0), nil
}

// digestBytes extracts the bytes of a str or bytes-like argument for
// _compare_digest.
func digestBytes(o pytypes.Object) ([]byte, bool) {
	switch v := o.(type) {
	case pytypes.String:
		return []byte(v), true
	case pytypes.Bytes:
		return []byte(v), true
	case *pytypes.ByteArray:
		return v.SreBuffer(), true
	}
	return nil, false
}
