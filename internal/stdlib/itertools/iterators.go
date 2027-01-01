// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package itertools implements CPython's itertools accelerator
// (Modules/itertoolsmodule.c) and registers the Python module itertools.
//
// CPython implements itertools entirely in C; there is no carried
// Lib/itertools.py source. Each iterator type is a Go struct holding a next
// closure and its CPython type name, wrapped by the shared iterObj object so
// the module surface matches dir(itertools) on CPython 3.15.
package itertools

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// iterObj is the shared iterator object: typ selects the Python type name and
// next implements __next__. repr is optional and returns the CPython repr for
// the types that have one (count and repeat).
type iterObj struct {
	typ  *pytypes.Type
	next func() (pytypes.Object, error)
	repr func() (pytypes.Object, error)
	data any
}

// Type returns the iterator's Python type.
func (o *iterObj) Type() *pytypes.Type { return o.typ }

// M__iter__ returns the iterator itself.
func (o *iterObj) M__iter__() (pytypes.Object, error) { return o, nil }

// M__next__ advances the iterator.
func (o *iterObj) M__next__() (pytypes.Object, error) { return o.next() }

// M__repr__ returns the iterator's repr.
func (o *iterObj) M__repr__() (pytypes.Object, error) {
	if o.repr != nil {
		return o.repr()
	}
	return pytypes.String(fmt.Sprintf("<itertools.%s object at %p>", o.typ.Name, o)), nil
}

// Interface checks for iterObj.
var (
	_ pytypes.I__iter__ = (*iterObj)(nil)
	_ pytypes.I__next__ = (*iterObj)(nil)
	_ pytypes.I__repr__ = (*iterObj)(nil)
)

// The Python types. They are created after pytypes' TypeMakeReady pass, so
// setup() calls Ready on each before the module is registered.
var (
	countType         = pytypes.NewTypeInModule("count", "itertools", "Return a count object whose .__next__() method returns consecutive values.")
	cycleType         = pytypes.NewTypeInModule("cycle", "itertools", "Return elements from the iterable until it is exhausted. Then repeat the sequence indefinitely.")
	repeatType        = pytypes.NewTypeInModule("repeat", "itertools", "repeat(object [,times]) -> create an iterator which returns the object for the specified number of times.")
	accumulateType    = pytypes.NewTypeInModule("accumulate", "itertools", "Return series of accumulated sums (or other binary function results).")
	batchedType       = pytypes.NewTypeInModule("batched", "itertools", "Batch data into tuples of length n. The last batch may be shorter.")
	chainType         = pytypes.NewTypeInModule("chain", "itertools", "Return a chain object whose .__next__() method returns elements from the first iterable until it is exhausted, then proceeds to the next iterable, until all of the iterables are exhausted.")
	combinationsType  = pytypes.NewTypeInModule("combinations", "itertools", "Return successive r-length combinations of elements in the iterable.")
	cwrType           = pytypes.NewTypeInModule("combinations_with_replacement", "itertools", "Return successive r-length combinations of elements in the iterable allowing individual elements to be repeated more than once.")
	compressType      = pytypes.NewTypeInModule("compress", "itertools", "Return data elements corresponding to true selector elements.")
	dropwhileType     = pytypes.NewTypeInModule("dropwhile", "itertools", "Drop items from the iterable while predicate(item) is true.")
	filterfalseType   = pytypes.NewTypeInModule("filterfalse", "itertools", "Return those items of iterable for which function(item) is false.")
	groupbyType       = pytypes.NewTypeInModule("groupby", "itertools", "make an iterator that returns consecutive keys and groups from the iterable")
	grouperType       = pytypes.NewTypeInModule("_grouper", "itertools", "Internal groupby sub-iterator type.")
	isliceType        = pytypes.NewTypeInModule("islice", "itertools", "islice(iterable, stop) --> islice object")
	pairwiseType      = pytypes.NewTypeInModule("pairwise", "itertools", "Return an iterator of overlapping pairs taken from the input iterator.")
	permutationsType  = pytypes.NewTypeInModule("permutations", "itertools", "Return successive r-length permutations of elements in the iterable.")
	productType       = pytypes.NewTypeInModule("product", "itertools", "Cartesian product of input iterables.")
	starmapType       = pytypes.NewTypeInModule("starmap", "itertools", "Return an iterator whose values are returned from the function evaluated with an argument tuple taken from the given sequence.")
	takewhileType     = pytypes.NewTypeInModule("takewhile", "itertools", "Return successive entries from an iterable as long as the predicate evaluates to true for each entry.")
	teeType           = pytypes.NewTypeInModule("_tee", "itertools", "Internal tee iterator type.")
	teeDataobjectType = pytypes.NewTypeInModule("_tee_dataobject", "itertools", "Internal tee shared buffer type.")
	zipLongestType    = pytypes.NewTypeInModule("zip_longest", "itertools", "Return a zip_longest object whose .__next__() method returns a tuple where the i-th element comes from the i-th iterable argument.")
)

// setup installs the constructors, readies the types and adds the repeat
// __length_hint__ method.
func setup() {
	countType.New = countNew
	cycleType.New = cycleNew
	repeatType.New = repeatNew
	accumulateType.New = accumulateNew
	batchedType.New = batchedNew
	chainType.New = chainNew
	combinationsType.New = combinationsNew
	cwrType.New = cwrNew
	compressType.New = compressNew
	dropwhileType.New = dropwhileNew
	filterfalseType.New = filterfalseNew
	groupbyType.New = groupbyNew
	grouperType.New = notInstantiable("itertools._grouper")
	isliceType.New = isliceNew
	pairwiseType.New = pairwiseNew
	permutationsType.New = permutationsNew
	productType.New = productNew
	starmapType.New = starmapNew
	takewhileType.New = takewhileNew
	teeType.New = notInstantiable("itertools._tee")
	teeDataobjectType.New = notInstantiable("itertools._tee_dataobject")
	zipLongestType.New = zipLongestNew
	repeatType.Dict.Set("__length_hint__", pytypes.MustNewMethod("__length_hint__",
		repeatLengthHint, 0, "Return an estimated length for the number of remaining items."))
	chainType.Dict.Set("from_iterable", pytypes.MustNewMethod("from_iterable",
		chainFromIterableMethod, pytypes.METH_CLASS,
		"Return a chain object whose __next__() method returns elements from the first iterable until it is exhausted, then proceeds to the next iterable, until all of the iterables are exhausted."))
	for _, t := range []*pytypes.Type{
		countType, cycleType, repeatType, accumulateType, batchedType, chainType,
		combinationsType, cwrType, compressType, dropwhileType, filterfalseType,
		groupbyType, grouperType, isliceType, pairwiseType, permutationsType,
		productType, starmapType, takewhileType, teeType, teeDataobjectType,
		zipLongestType,
	} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
}

// notInstantiable builds a constructor that rejects direct instantiation for
// an internal type.
func notInstantiable(name string) pytypes.NewFunc {
	return func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", name)
	}
}

// itertoolsModule is the itertools ModuleImpl registered at package init.
var itertoolsModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "itertools"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "count", Value: countType},
		pytypes.DictItem{Key: "cycle", Value: cycleType},
		pytypes.DictItem{Key: "repeat", Value: repeatType},
		pytypes.DictItem{Key: "accumulate", Value: accumulateType},
		pytypes.DictItem{Key: "batched", Value: batchedType},
		pytypes.DictItem{Key: "chain", Value: chainType},
		pytypes.DictItem{Key: "combinations", Value: combinationsType},
		pytypes.DictItem{Key: "combinations_with_replacement", Value: cwrType},
		pytypes.DictItem{Key: "compress", Value: compressType},
		pytypes.DictItem{Key: "dropwhile", Value: dropwhileType},
		pytypes.DictItem{Key: "filterfalse", Value: filterfalseType},
		pytypes.DictItem{Key: "groupby", Value: groupbyType},
		pytypes.DictItem{Key: "_grouper", Value: grouperType},
		pytypes.DictItem{Key: "islice", Value: isliceType},
		pytypes.DictItem{Key: "pairwise", Value: pairwiseType},
		pytypes.DictItem{Key: "permutations", Value: permutationsType},
		pytypes.DictItem{Key: "product", Value: productType},
		pytypes.DictItem{Key: "starmap", Value: starmapType},
		pytypes.DictItem{Key: "takewhile", Value: takewhileType},
		pytypes.DictItem{Key: "_tee", Value: teeType},
		pytypes.DictItem{Key: "_tee_dataobject", Value: teeDataobjectType},
		pytypes.DictItem{Key: "zip_longest", Value: zipLongestType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("tee", teeMethod, 0,
			"Returns a tuple of n independent iterators."),
	},
}

// init sets up the types and registers the itertools module.
func init() {
	setup()
	pytypes.RegisterModule(itertoolsModule)
}

// predicateCall calls a predicate or function with one argument.
func predicateCall(fn, arg pytypes.Object) (pytypes.Object, error) {
	return pytypes.Call(fn, pytypes.Tuple{arg}, pytypes.StringDict{})
}

// truthOf evaluates fn(arg) as a Python truth value.
func truthOf(fn, arg pytypes.Object) (bool, error) {
	res, err := predicateCall(fn, arg)
	if err != nil {
		return false, err
	}
	return pytypes.ObjectIsTrue(res)
}

// objectTruth evaluates an object as a Python truth value.
func objectTruth(o pytypes.Object) (bool, error) {
	return pytypes.ObjectIsTrue(o)
}

// isNone reports whether o is Python None.
func isNone(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// listFromIterable consumes an iterable into a Go slice.
func listFromIterable(iterable pytypes.Object) ([]pytypes.Object, error) {
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	var items []pytypes.Object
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
