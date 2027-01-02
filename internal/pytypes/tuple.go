// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tuple objects

package pytypes

import "bytes"

var TupleType = ObjectType.NewType("tuple", "tuple() -> empty tuple\ntuple(iterable) -> tuple initialized from iterable's items\n\nIf the argument is a tuple, the return value is the same object.", TupleNew, nil)

type Tuple []Object

// The tuple surface added in phase 8. CPython 3.15's dir(tuple) has 2
// members gpython lacked: count and index. Like listReceiver, tupleReceiver
// accepts both the bound call ((1, 2).count(1)) and the unbound call through
// the type (tuple.count((1, 2), 1)).
//
// Deviation from CPython 3.15: a keyword argument is rejected with the shared
// Method wording "<name>() takes no keyword arguments" instead of
// "tuple.<name>() takes no keyword arguments".
func init() {
	TupleType.Dict.Set("__contains__", MustNewMethod("__contains__", tupleContains, 0,
		"Return key in self."))

	TupleType.Dict.Set("count", MustNewMethod("count", tupleCount, 0,
		"Return number of occurrences of value."))

	TupleType.Dict.Set("index", MustNewMethod("index", tupleIndex, 0,
		"Return first index of value.\n\nRaises ValueError if the value is not present."))
}

// tupleReceiver resolves the receiver of a tuple member and returns it with
// the remaining arguments. A member read from a tuple receives the Tuple as
// self; a member read from the type, as in tuple.count((1, 2), 1), arrives as
// a Method whose first positional argument is the tuple, like CPython's
// unbound method descriptor, and reports CPython 3.15's "unbound method"
// TypeError when no argument is given.
func tupleReceiver(name string, self Object, args Tuple) (Tuple, Tuple, error) {
	if t, ok := self.(Tuple); ok {
		return t, args, nil
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "unbound method tuple.%s() needs an argument", name)
	}
	if t, ok := args[0].(Tuple); ok {
		return t, args[1:], nil
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'tuple' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// tupleCount implements tuple.count(value): the number of items equal to
// value under Python ==, with CPython 3.15's TypeError text for a wrong
// argument count.
func tupleCount(self Object, args Tuple) (Object, error) {
	t, rest, err := tupleReceiver("count", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "tuple.count() takes exactly one argument (%d given)", len(rest))
	}
	n, err := sequenceCount(t, rest[0])
	if err != nil {
		return nil, err
	}
	return Int(n), nil
}

// tupleIndex implements tuple.index(value, start=0, stop=sys.maxsize): the
// first index of value within the slice bounds, or ValueError
// "tuple.index(x): x not in tuple" when absent, as CPython 3.15 words it. It
// shares the bounds handling with list.index through sequenceIndex.
func tupleIndex(self Object, args Tuple) (Object, error) {
	t, rest, err := tupleReceiver("index", self, args)
	if err != nil {
		return nil, err
	}
	return sequenceIndex(t, rest, "tuple.index(x): x not in tuple")
}

// Type of this Tuple object
func (o Tuple) Type() *Type {
	return TupleType
}

// TupleNew
func TupleNew(metatype *Type, args Tuple, kwargs StringDict) (res Object, err error) {
	var iterable Object
	err = UnpackTuple(args, kwargs, "tuple", 0, 1, &iterable)
	if err != nil {
		return nil, err
	}
	if iterable != nil {
		return SequenceTuple(iterable)
	}
	return Tuple{}, nil
}

// Copy a tuple object
func (t Tuple) Copy() Tuple {
	newT := make(Tuple, len(t))
	copy(newT, t)
	return newT
}

// Reverses a tuple (in-place)
func (t Tuple) Reverse() {
	for i, j := 0, len(t)-1; i < j; i, j = i+1, j-1 {
		t[i], t[j] = t[j], t[i]
	}
}

// repr formats the tuple with start and end delimiters. List repr reuses it
// with "[" and "]".
//
// Deviation from CPython 3.15: a one-element tuple is rendered "(1)" instead
// of "(1,)". The phase 18 PEP 448 probe exposed it when repr() of a call's
// single-argument tuple result was compared (f(x=1, *[2], y=3)); the tuple
// value itself is correct. Left unchanged with the other 3.4 repr
// differences; needs its own fix and test.
func (t Tuple) repr(start, end string) (Object, error) {
	var out bytes.Buffer
	out.WriteString(start)
	for i, obj := range t {
		if i != 0 {
			out.WriteString(", ")
		}
		str, err := ReprAsString(obj)
		if err != nil {
			return nil, err
		}
		out.WriteString(str)
	}
	// CPython reprs a one-element tuple with a trailing comma: (1,). The
	// phase 24 exception-group work exposed the missing comma through the
	// wrapped naked exception repr ExceptionGroup('', (ValueError(5),))
	// produced by CHECK_EG_MATCH; the smoke probe printed (ValueError(5))
	// instead. Lists use "[" so they are unaffected.
	if len(t) == 1 && start == "(" {
		out.WriteString(",")
	}
	out.WriteString(end)
	return String(out.String()), nil
}

func (t Tuple) M__str__() (Object, error) {
	return t.M__repr__()
}

func (t Tuple) M__repr__() (Object, error) {
	return t.repr("(", ")")
}

func (t Tuple) M__len__() (Object, error) {
	return Int(len(t)), nil
}

func (t Tuple) M__bool__() (Object, error) {
	return NewBool(len(t) > 0), nil
}

func (t Tuple) M__iter__() (Object, error) {
	return NewIterator(t), nil
}

func (t Tuple) M__getitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, slicelength, err := slice.GetIndices(len(t))
		if err != nil {
			return nil, err
		}
		if step == 1 {
			// Return a subslice since tuples are immutable
			return t[start:stop], nil
		}
		newTuple := make(Tuple, slicelength)
		for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
			newTuple[j] = t[i]
		}
		return newTuple, nil
	}
	i, err := IndexIntCheck(key, len(t))
	if err != nil {
		return nil, err
	}
	return t[i], nil
}

func (a Tuple) M__add__(other Object) (Object, error) {
	if b, ok := other.(Tuple); ok {
		newTuple := make(Tuple, len(a)+len(b))
		copy(newTuple, a)
		// SMOKE-FIX: the destination slice started at len(b), leaving the
		// first len(b) slots of the appended part nil when len(a) != len(b)
		// (typing.Callable[[int, str], bool] built (int, str) + (bool,) and
		// iterated a nil element). Copy b after a.
		copy(newTuple[len(a):], b)
		return newTuple, nil
	}

	return NotImplemented, nil
}

func (a Tuple) M__radd__(other Object) (Object, error) {
	if b, ok := other.(Tuple); ok {
		return b.M__add__(a)
	}
	return NotImplemented, nil
}

func (a Tuple) M__iadd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (l Tuple) M__mul__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		m := len(l)
		n := int(b) * m
		if n < 0 {
			n = 0
		}
		newTuple := make(Tuple, n)
		for i := 0; i < n; i += m {
			copy(newTuple[i:i+m], l)
		}
		return newTuple, nil
	}
	return NotImplemented, nil
}

func (a Tuple) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Tuple) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Tuple) M__eq__(other Object) (Object, error) {
	b, ok := other.(Tuple)
	if !ok {
		return NotImplemented, nil
	}
	if len(a) != len(b) {
		return False, nil
	}
	for i := range a {
		eq, err := Eq(a[i], b[i])
		if err != nil {
			return nil, err
		}
		if eq == False {
			return False, nil
		}
	}
	return True, nil
}

func (a Tuple) M__ne__(other Object) (Object, error) {
	b, ok := other.(Tuple)
	if !ok {
		return NotImplemented, nil
	}
	if len(a) != len(b) {
		return True, nil
	}
	for i := range a {
		eq, err := Eq(a[i], b[i])
		if err != nil {
			return nil, err
		}
		if eq == False {
			return True, nil
		}
	}
	return False, nil
}

// Check interface is satisfied
var _ sequenceArithmetic = Tuple(nil)
var _ I__str__ = Tuple(nil)
var _ I__repr__ = Tuple(nil)
var _ I__len__ = Tuple(nil)
var _ I__bool__ = Tuple(nil)
var _ I__iter__ = Tuple(nil)
var _ I__getitem__ = Tuple(nil)
var _ I__eq__ = Tuple(nil)
var _ I__ne__ = Tuple(nil)

// var _ richComparison = Tuple(nil)

// tupleContains implements tuple.__contains__(value), bound or unbound.
func tupleContains(self Object, args Tuple) (Object, error) {
	t, rest, err := tupleReceiver("__contains__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError,
			"tuple.__contains__() takes exactly one argument (%d given)", len(rest))
	}
	for _, item := range t {
		eq, err := Eq(item, rest[0])
		if err != nil {
			return nil, err
		}
		if eq == True {
			return True, nil
		}
	}
	return False, nil
}
