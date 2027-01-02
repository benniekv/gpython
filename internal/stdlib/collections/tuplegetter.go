// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _tuplegetter descriptor used by collections.namedtuple.

package collections

import "github.com/go-python/gpython/internal/pytypes"

// TupleGetter is the descriptor returned by _tuplegetter(index, doc): reading
// the attribute named by the descriptor returns tuple[index].
type TupleGetter struct {
	index int
	doc   pytypes.Object
}

// Type returns collections._tuplegetter.
func (g *TupleGetter) Type() *pytypes.Type { return tuplegetterType }

// tupleGetterNew implements _tuplegetter(index, doc).
func tupleGetterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_tuplegetter() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_tuplegetter expected 1 or 2 arguments, got %d", len(args))
	}
	index, err := pytypes.IndexInt(args[0])
	if err != nil {
		return nil, err
	}
	doc := pytypes.Object(pytypes.None)
	if len(args) == 2 {
		doc = args[1]
	}
	return &TupleGetter{index: index, doc: doc}, nil
}

// M__get__ implements the descriptor protocol: on an instance it returns
// instance[index]; on the class it returns the descriptor itself.
func (g *TupleGetter) M__get__(instance, owner pytypes.Object) (pytypes.Object, error) {
	if instance == nil || instance == pytypes.None {
		return g, nil
	}
	return pytypes.GetItem(instance, pytypes.Int(g.index))
}

// M__repr__ returns the CPython descriptor repr.
func (g *TupleGetter) M__repr__() (pytypes.Object, error) {
	return pytypes.String("<built-in function _tuplegetter>"), nil
}

// setupTupleGetter installs the _tuplegetter constructor and __doc__.
func setupTupleGetter() {
	tuplegetterType.New = tupleGetterNew
	// SMOKE-FIX: phase 63's carried Lib/shutil.py sets
	// namedtuple_field.__doc__ = 'Total space in bytes'; the
	// collections._tuplegetter __doc__ property had no setter and raised
	// AttributeError "can't set attribute". CPython's _tuplegetter
	// exposes a writable __doc__, so install Fset.
	tuplegetterType.Dict.Set("__doc__", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*TupleGetter).doc, nil
		},
		Fset: func(self, value pytypes.Object) error {
			self.(*TupleGetter).doc = value
			return nil
		},
	})
}

// countElementsMethod implements _collections._count_elements(mapping, iterable).
func countElementsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_count_elements() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_count_elements expected 2 arguments, got %d", len(args))
	}
	mapping, iterable := args[0], args[1]
	getFn, err := pytypes.GetAttrString(mapping, "get")
	if err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	for {
		elem, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return pytypes.None, nil
			}
			return nil, err
		}
		current, err := pytypes.Call(getFn, pytypes.Tuple{elem, pytypes.Int(0)}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
		next, err := pytypes.Add(current, pytypes.Int(1))
		if err != nil {
			return nil, err
		}
		if _, err := pytypes.SetItem(mapping, elem, next); err != nil {
			return nil, err
		}
	}
}

// Interface checks for TupleGetter.
var (
	_ pytypes.I__get__  = (*TupleGetter)(nil)
	_ pytypes.I__repr__ = (*TupleGetter)(nil)
)
