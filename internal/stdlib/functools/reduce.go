// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// reduce and cmp_to_key of Modules/_functoolsmodule.c.

package functools

import "github.com/go-python/gpython/internal/pytypes"

// reduceMethod implements _functools.reduce(function, iterable[, initial]).
func reduceMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var function, iterable, initial pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "OO|O:reduce",
		[]string{"function", "sequence", "initial"}, &function, &iterable, &initial); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	var value pytypes.Object
	if initial != nil {
		value = initial
	} else {
		first, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "reduce() of empty iterable with no initial value")
			}
			return nil, err
		}
		value = first
	}
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return value, nil
			}
			return nil, err
		}
		value, err = pytypes.Call(function, pytypes.Tuple{value, item}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
	}
}

// cmpKeyFactory is the callable returned by cmp_to_key(cmp).
type cmpKeyFactory struct {
	cmp pytypes.Object
}

// Type returns the cmp_to_key factory type.
func (f *cmpKeyFactory) Type() *pytypes.Type { return cmpKeyFactoryType }

// M__call__ wraps one object in a comparison key.
func (f *cmpKeyFactory) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 || len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cmp_to_key key takes exactly one argument (%d given)", len(args))
	}
	return &cmpKey{cmp: f.cmp, obj: args[0]}, nil
}

// cmpKey is one comparison key: it compares its wrapped object through cmp.
type cmpKey struct {
	cmp pytypes.Object
	obj pytypes.Object
}

// cmpKeyType is the type of a cmpKey object.
var cmpKeyType = pytypes.NewTypeInModule("KeyWrapper", "functools", "Comparison key wrapper.")

// Type returns KeyWrapper.
func (k *cmpKey) Type() *pytypes.Type { return cmpKeyType }

// compare runs cmp(k.obj, other.obj) for another cmpKey and returns its sign.
func (k *cmpKey) compare(other pytypes.Object, op string) (pytypes.Object, error) {
	o, ok := other.(*cmpKey)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	res, err := pytypes.Call(k.cmp, pytypes.Tuple{k.obj, o.obj}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	n, err := pytypes.MakeGoInt64(res)
	if err != nil {
		return nil, err
	}
	switch op {
	case "<":
		return pytypes.NewBool(n < 0), nil
	case "<=":
		return pytypes.NewBool(n <= 0), nil
	case ">":
		return pytypes.NewBool(n > 0), nil
	case ">=":
		return pytypes.NewBool(n >= 0), nil
	case "==":
		return pytypes.NewBool(n == 0), nil
	case "!=":
		return pytypes.NewBool(n != 0), nil
	}
	return pytypes.NotImplemented, nil
}

// M__lt__ implements <.
func (k *cmpKey) M__lt__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, "<") }

// M__le__ implements <=.
func (k *cmpKey) M__le__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, "<=") }

// M__gt__ implements >.
func (k *cmpKey) M__gt__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, ">") }

// M__ge__ implements >=.
func (k *cmpKey) M__ge__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, ">=") }

// M__eq__ implements ==.
func (k *cmpKey) M__eq__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, "==") }

// M__ne__ implements !=.
func (k *cmpKey) M__ne__(other pytypes.Object) (pytypes.Object, error) { return k.compare(other, "!=") }

// M__call__ returns the wrapped object, like CPython's KeyWrapper.
func (k *cmpKey) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return k.obj, nil
}

// cmpToKeyMethod implements _functools.cmp_to_key(mycmp).
func cmpToKeyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cmp_to_key() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cmp_to_key expected 1 argument, got %d", len(args))
	}
	return &cmpKeyFactory{cmp: args[0]}, nil
}

// setupCmpToKey readies cmpKeyType.
func setupCmpToKey() {
	if err := cmpKeyType.Ready(); err != nil {
		panic(err)
	}
}

// Interface checks for cmp_to_key objects.
var (
	_ pytypes.I__call__ = (*cmpKeyFactory)(nil)
	_ pytypes.I__call__ = (*cmpKey)(nil)
	_ pytypes.I__lt__   = (*cmpKey)(nil)
	_ pytypes.I__le__   = (*cmpKey)(nil)
	_ pytypes.I__gt__   = (*cmpKey)(nil)
	_ pytypes.I__ge__   = (*cmpKey)(nil)
	_ pytypes.I__eq__   = (*cmpKey)(nil)
	_ pytypes.I__ne__   = (*cmpKey)(nil)
)
