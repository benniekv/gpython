// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// List objects

package pytypes

import (
	"sort"
)

var ListType = ObjectType.NewType("list", "list() -> new empty list\nlist(iterable) -> new list initialized from iterable's items", ListNew, nil)

// FIXME lists are mutable so this should probably be struct { Tuple } then can use the sub methods on Tuple
type List struct {
	Items []Object
}

func init() {
	// FIXME: all methods should be callable using list.method([], *args, **kwargs) or [].method(*args, **kwargs)
	ListType.Dict.Set("append", MustNewMethod("append", func(self Object, args Tuple) (Object, error) {
		listSelf := self.(*List)
		if len(args) != 1 {
			return nil, ExceptionNewf(TypeError, "append() takes exactly one argument (%d given)", len(args))
		}
		listSelf.Items = append(listSelf.Items, args[0])
		return NoneType{}, nil
	}, 0, "append(item)"))

	ListType.Dict.Set("extend", MustNewMethod("extend", func(self Object, args Tuple) (Object, error) {
		listSelf := self.(*List)
		if len(args) != 1 {
			return nil, ExceptionNewf(TypeError, "append() takes exactly one argument (%d given)", len(args))
		}
		if oList, ok := args[0].(*List); ok {
			listSelf.Items = append(listSelf.Items, oList.Items...)
		}
		return NoneType{}, nil
	}, 0, "extend([item])"))

	// The list surface added in phase 8. CPython 3.15's dir(list) has 8
	// members gpython lacked: clear, copy, count, index, insert, pop, remove
	// and reverse; append, extend and sort already existed.
	//
	// Every member accepts both the bound call ([1, 2].copy()) and the
	// unbound call through the type (list.copy([1, 2])), like CPython's
	// method descriptor; see listReceiver.
	//
	// Deviation from CPython 3.15: a keyword argument to any of these members
	// is rejected with the shared Method wording "<name>() takes no keyword
	// arguments" instead of "list.<name>() takes no keyword arguments".
	ListType.Dict.Set("clear", MustNewMethod("clear", listClear, 0,
		"Remove all items from list."))

	ListType.Dict.Set("copy", MustNewMethod("copy", listCopy, 0,
		"Return a shallow copy of the list."))

	ListType.Dict.Set("count", MustNewMethod("count", listCount, 0,
		"Return number of occurrences of value."))

	ListType.Dict.Set("index", MustNewMethod("index", listIndex, 0,
		"Return first index of value.\n\nRaises ValueError if the value is not present."))

	ListType.Dict.Set("insert", MustNewMethod("insert", listInsert, 0,
		"Insert object before index."))

	ListType.Dict.Set("pop", MustNewMethod("pop", listPop, 0,
		"Remove and return item at index (default last).\n\nRaises IndexError if list is empty or index is out of range."))

	ListType.Dict.Set("remove", MustNewMethod("remove", listRemove, 0,
		"Remove first occurrence of value.\n\nRaises ValueError if the value is not present."))

	ListType.Dict.Set("reverse", MustNewMethod("reverse", listReverse, 0,
		"Reverse *IN PLACE*."))

	ListType.Dict.Set("sort", MustNewMethod("sort", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		const funcName = "sort"
		l, isList := self.(*List)
		if !isList {
			// method called using `list.sort([], **kwargs)`
			var o Object
			err := UnpackTuple(args, StringDict{}, funcName, 1, 1, &o)
			if err != nil {
				return nil, err
			}
			var ok bool
			l, ok = o.(*List)
			if !ok {
				return nil, ExceptionNewf(TypeError, "descriptor 'sort' requires a 'list' object but received a '%s'", o.Type())
			}
		} else {
			// method called using `[].sort(**kargs)`
			err := UnpackTuple(args, StringDict{}, funcName, 0, 0)
			if err != nil {
				return nil, err
			}
		}
		err := SortInPlace(l, kwargs, funcName)
		if err != nil {
			return nil, err
		}
		return NoneType{}, nil
	}, 0, "sort(key=None, reverse=False)"))

}

// Type of this List object
func (o *List) Type() *Type {
	return ListType
}

// ListNew
func ListNew(metatype *Type, args Tuple, kwargs StringDict) (res Object, err error) {
	var iterable Object
	err = UnpackTuple(args, kwargs, "list", 0, 1, &iterable)
	if err != nil {
		return nil, err
	}
	if iterable != nil {
		return SequenceList(iterable)
	}
	return NewList(), nil
}

// Make a new empty list
func NewList() *List {
	return &List{}
}

// Make a new empty list with given capacity
func NewListWithCapacity(n int) *List {
	l := &List{}
	if n != 0 {
		l.Items = make([]Object, 0, n)
	}
	return l
}

// Make a list with n nil elements
func NewListSized(n int) *List {
	l := &List{}
	if n != 0 {
		l.Items = make([]Object, n)
	}
	return l
}

// Make a new list from an []Object
//
// The []Object is copied into the list
func NewListFromItems(items []Object) *List {
	l := NewListSized(len(items))
	copy(l.Items, items)
	return l
}

// Makes an argv into a tuple
func NewListFromStrings(items []string) *List {
	l := NewListSized(len(items))
	for i, v := range items {
		l.Items[i] = String(v)
	}
	return l
}

// Copy a list object
func (l *List) Copy() *List {
	return NewListFromItems(l.Items)
}

// Append an item
func (l *List) Append(item Object) {
	l.Items = append(l.Items, item)
}

// Resize the list
func (l *List) Resize(newSize int) {
	l.Items = l.Items[:newSize]
}

// Extend the list with items
func (l *List) Extend(items []Object) {
	l.Items = append(l.Items, items...)
}

// Extend the list with strings
func (l *List) ExtendWithStrings(items []string) {
	for _, item := range items {
		l.Items = append(l.Items, Object(String(item)))
	}
}

// Extends the list with the sequence passed in
func (l *List) ExtendSequence(seq Object) error {
	return Iterate(seq, func(item Object) bool {
		l.Append(item)
		return false
	})
}

// Len of list
func (l *List) Len() int {
	return len(l.Items)
}

func (l *List) M__str__() (Object, error) {
	return l.M__repr__()
}

func (l *List) M__repr__() (Object, error) {
	return Tuple(l.Items).repr("[", "]")
}

func (l *List) M__len__() (Object, error) {
	return Int(len(l.Items)), nil
}

func (l *List) M__bool__() (Object, error) {
	return NewBool(len(l.Items) > 0), nil
}

func (l *List) M__iter__() (Object, error) {
	return NewIterator(Tuple(l.Items)), nil
}

func (l *List) M__getitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, _, step, slicelength, err := slice.GetIndices(len(l.Items))
		if err != nil {
			return nil, err
		}
		newList := NewListSized(slicelength)
		for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
			newList.Items[j] = l.Items[i]
		}
		return newList, nil
	}
	i, err := IndexIntCheck(key, len(l.Items))
	if err != nil {
		return nil, err
	}
	return l.Items[i], nil
}

func (l *List) M__setitem__(key, value Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, slicelength, err := slice.GetIndices(len(l.Items))
		if err != nil {
			return nil, err
		}
		if step == 1 {
			// Make a copy of the tail
			tailSlice := l.Items[stop:]
			tail := make([]Object, len(tailSlice))
			copy(tail, tailSlice)
			l.Items = l.Items[:start]
			err = l.ExtendSequence(value)
			if err != nil {
				return nil, err
			}
			l.Items = append(l.Items, tail...)
		} else {
			newItems, err := SequenceTuple(value)
			if err != nil {
				return nil, err
			}
			if len(newItems) != slicelength {
				return nil, ExceptionNewf(ValueError, "attempt to assign sequence of size %d to extended slice of size %d", len(newItems), slicelength)
			}
			j := 0
			for i := start; i < stop; i += step {
				l.Items[i] = newItems[j]
				j++
			}
		}
	} else {
		i, err := IndexIntCheck(key, len(l.Items))
		if err != nil {
			return nil, err
		}
		l.Items[i] = value
	}
	return None, nil
}

// Removes the item at i
func (a *List) DelItem(i int) {
	a.Items = append(a.Items[:i], a.Items[i+1:]...)
}

// Removes items from a list
func (a *List) M__delitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, _, err := slice.GetIndices(len(a.Items))
		if err != nil {
			return nil, err
		}
		if step == 1 {
			a.Items = append(a.Items[:start], a.Items[stop:]...)
		} else {
			j := 0
			for i := start; i < stop; i += step {
				a.DelItem(i - j)
				j++
			}
		}
	} else {
		i, err := IndexIntCheck(key, len(a.Items))
		if err != nil {
			return nil, err
		}
		a.DelItem(i)
	}
	return None, nil
}

func (a *List) M__add__(other Object) (Object, error) {
	if b, ok := other.(*List); ok {
		newList := NewListSized(len(a.Items) + len(b.Items))
		copy(newList.Items, a.Items)
		copy(newList.Items[len(a.Items):], b.Items)
		return newList, nil
	}
	return NotImplemented, nil
}

func (a *List) M__radd__(other Object) (Object, error) {
	if b, ok := other.(*List); ok {
		return b.M__add__(a)
	}
	return NotImplemented, nil
}

func (a *List) M__iadd__(other Object) (Object, error) {
	if b, ok := other.(*List); ok {
		a.Extend(b.Items)
		return a, nil
	}
	return NotImplemented, nil
}

func (l *List) M__mul__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		m := len(l.Items)
		n := int(b) * m
		if n < 0 {
			n = 0
		}
		newList := NewListSized(n)
		for i := 0; i < n; i += m {
			copy(newList.Items[i:i+m], l.Items)
		}
		return newList, nil
	}
	return NotImplemented, nil
}

func (a *List) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a *List) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

// Check interface is satisfied
var _ sequenceArithmetic = (*List)(nil)
var _ I__str__ = (*List)(nil)
var _ I__repr__ = (*List)(nil)
var _ I__len__ = (*List)(nil)
var _ I__len__ = (*List)(nil)
var _ I__bool__ = (*List)(nil)
var _ I__iter__ = (*List)(nil)
var _ I__getitem__ = (*List)(nil)
var _ I__setitem__ = (*List)(nil)

// var _ richComparison = (*List)(nil)

func (a *List) M__eq__(other Object) (Object, error) {
	b, ok := other.(*List)
	if !ok {
		return NotImplemented, nil
	}
	if len(a.Items) != len(b.Items) {
		return False, nil
	}
	for i := range a.Items {
		eq, err := Eq(a.Items[i], b.Items[i])
		if err != nil {
			return nil, err
		}
		if eq == False {
			return False, nil
		}
	}
	return True, nil
}

func (a *List) M__ne__(other Object) (Object, error) {
	b, ok := other.(*List)
	if !ok {
		return NotImplemented, nil
	}
	if len(a.Items) != len(b.Items) {
		return True, nil
	}
	for i := range a.Items {
		eq, err := Eq(a.Items[i], b.Items[i])
		if err != nil {
			return nil, err
		}
		if eq == False {
			return True, nil
		}
	}
	return False, nil
}

type sortable struct {
	l        *List
	keyFunc  Object
	reverse  bool
	firstErr error
}

type ptrSortable struct {
	s *sortable
}

func (s ptrSortable) Len() int {
	return s.s.l.Len()
}

func (s ptrSortable) Swap(i, j int) {
	itemI, err := s.s.l.M__getitem__(Int(i))
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
		return
	}
	itemJ, err := s.s.l.M__getitem__(Int(j))
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
		return
	}
	_, err = s.s.l.M__setitem__(Int(i), itemJ)
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
	}
	_, err = s.s.l.M__setitem__(Int(j), itemI)
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
	}
}

func (s ptrSortable) Less(i, j int) bool {
	itemI, err := s.s.l.M__getitem__(Int(i))
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
		return false
	}
	itemJ, err := s.s.l.M__getitem__(Int(j))
	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
		return false
	}

	if s.s.keyFunc != None {
		itemI, err = Call(s.s.keyFunc, Tuple{itemI}, StringDict{})
		if err != nil {
			if s.s.firstErr == nil {
				s.s.firstErr = err
			}
			return false
		}
		itemJ, err = Call(s.s.keyFunc, Tuple{itemJ}, StringDict{})
		if err != nil {
			if s.s.firstErr == nil {
				s.s.firstErr = err
			}
			return false
		}
	}

	var cmpResult Object
	if s.s.reverse {
		cmpResult, err = Lt(itemJ, itemI)
	} else {
		cmpResult, err = Lt(itemI, itemJ)
	}

	if err != nil {
		if s.s.firstErr == nil {
			s.s.firstErr = err
		}
		return false
	}

	if boolResult, ok := cmpResult.(Bool); ok {
		return bool(boolResult)
	}

	return false
}

// SortInPlace sorts the given List in place using a stable sort.
// kwargs can have the keys "key" and "reverse".
func SortInPlace(l *List, kwargs StringDict, funcName string) error {
	var keyFunc Object
	var reverse Object
	err := ParseTupleAndKeywords(nil, kwargs, "|$OO:"+funcName, []string{"key", "reverse"}, &keyFunc, &reverse)
	if err != nil {
		return err
	}
	if keyFunc == nil {
		keyFunc = None
	}
	if reverse == nil {
		reverse = False
	}
	// FIXME: requires the same bool-check like CPython (or better "|$Op" that doesn't panic on nil).
	ok, err := ObjectIsTrue(reverse)
	if err != nil {
		return err
	}
	s := ptrSortable{&sortable{l, keyFunc, ok, nil}}
	sort.Stable(s)
	return s.s.firstErr
}

// listReceiver resolves the receiver of a list member and returns it with the
// remaining arguments. A member read from an instance receives the *List as
// self. A member read from the type, as in list.copy([1, 2]), arrives as a
// Method whose self is the module object and whose first positional argument
// is the list, which reproduces CPython's unbound method descriptor. A call
// with no argument at all reports CPython 3.15's "unbound method" TypeError,
// and a first argument that is not a list reports the descriptor TypeError.
func listReceiver(name string, self Object, args Tuple) (*List, Tuple, error) {
	if l, ok := self.(*List); ok {
		return l, args, nil
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "unbound method list.%s() needs an argument", name)
	}
	if l, ok := args[0].(*List); ok {
		return l, args[1:], nil
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'list' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// listClear implements list.clear(): removes every item in place and returns
// None, matching CPython 3.15.
func listClear(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("clear", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("list.clear", rest); err != nil {
		return nil, err
	}
	l.Items = nil
	return None, nil
}

// listCopy implements list.copy(): a shallow copy in a new list, so mutating
// the copy leaves the original alone. CPython 3.15 returns a plain list even
// for a subclass; gpython has no builtin subclasses.
func listCopy(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("copy", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("list.copy", rest); err != nil {
		return nil, err
	}
	return l.Copy(), nil
}

// sequenceCount returns how many items compare equal to target with Python
// ==, propagating a comparison error. It backs list.count and tuple.count.
func sequenceCount(items []Object, target Object) (int, error) {
	n := 0
	for _, item := range items {
		eq, err := Eq(item, target)
		if err != nil {
			return 0, err
		}
		if eq == True {
			n++
		}
	}
	return n, nil
}

// listCount implements list.count(value): the number of items equal to value
// under Python ==, with CPython 3.15's TypeError text for a wrong argument
// count.
func listCount(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("count", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "list.count() takes exactly one argument (%d given)", len(rest))
	}
	n, err := sequenceCount(l.Items, rest[0])
	if err != nil {
		return nil, err
	}
	return Int(n), nil
}

// sequenceIndexArg converts the start or stop argument of list.index and
// tuple.index to a Go int. CPython 3.15 reports a value that has no __index__
// with the slice wording "slice indices must be integers or have an __index__
// method" instead of the single-index wording list.pop uses.
func sequenceIndexArg(obj Object) (int, error) {
	i, err := Index(obj)
	if err != nil {
		if IsException(TypeError, err) {
			return 0, ExceptionNewf(TypeError, "slice indices must be integers or have an __index__ method")
		}
		return 0, err
	}
	value, err := i.GoInt()
	if err != nil {
		return 0, ExceptionNewf(IndexError, "cannot fit %d into an index-sized integer", i)
	}
	return value, nil
}

// sequenceIndex implements the shared body of list.index and tuple.index:
// the first position of args[0] in items between the optional start and stop
// bounds args[1] and args[2]. The bounds follow slice rules - a negative
// bound counts from the end and an out-of-range bound is clamped - a value
// not found raises ValueError with the notFound text, and a wrong argument
// count raises CPython 3.15's "index expected at least/at most N argument"
// TypeError.
func sequenceIndex(items []Object, args Tuple, notFound string) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "index expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 3 {
		return nil, ExceptionNewf(TypeError, "index expected at most 3 arguments, got %d", len(args))
	}
	n := len(items)
	start, stop := 0, n
	if len(args) >= 2 {
		value, err := sequenceIndexArg(args[1])
		if err != nil {
			return nil, err
		}
		if value < 0 {
			value += n
		}
		if value < 0 {
			value = 0
		}
		if value > n {
			value = n
		}
		start = value
	}
	if len(args) == 3 {
		value, err := sequenceIndexArg(args[2])
		if err != nil {
			return nil, err
		}
		if value < 0 {
			value += n
		}
		if value < 0 {
			value = 0
		}
		if value > n {
			value = n
		}
		stop = value
	}
	for i := start; i < stop; i++ {
		eq, err := Eq(items[i], args[0])
		if err != nil {
			return nil, err
		}
		if eq == True {
			return Int(i), nil
		}
	}
	return nil, ExceptionNewf(ValueError, "%s", notFound)
}

// listIndex implements list.index(value, start=0, stop=sys.maxsize): the
// first index of value within the slice bounds, or ValueError
// "list.index(x): x not in list" when absent, as CPython 3.15 words it.
func listIndex(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("index", self, args)
	if err != nil {
		return nil, err
	}
	return sequenceIndex(l.Items, rest, "list.index(x): x not in list")
}

// listInsert implements list.insert(index, object): inserts the object
// before index and returns None. The index is clamped the way CPython 3.15
// clamps it: a negative index counts from the end and then clamps to 0, an
// index past the end appends. A wrong argument count uses CPython's
// "insert expected 2 arguments, got N" TypeError.
func listInsert(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("insert", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 2 {
		return nil, ExceptionNewf(TypeError, "insert expected 2 arguments, got %d", len(rest))
	}
	i, err := argToIndex(rest[0])
	if err != nil {
		return nil, err
	}
	if i < 0 {
		i += len(l.Items)
		if i < 0 {
			i = 0
		}
	}
	if i > len(l.Items) {
		i = len(l.Items)
	}
	l.Items = append(l.Items, nil)
	copy(l.Items[i+1:], l.Items[i:])
	l.Items[i] = rest[1]
	return None, nil
}

// listPop implements list.pop(index=-1): removes and returns the item at the
// index. CPython 3.15 raises IndexError "pop from empty list" for an empty
// list regardless of the index, "pop index out of range" for an index that is
// out of range after the negative adjustment, and the TypeError
// "'<type>' object cannot be interpreted as an integer" for a non-index
// argument.
func listPop(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("pop", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) > 1 {
		return nil, ExceptionNewf(TypeError, "pop expected at most 1 argument, got %d", len(rest))
	}
	i := -1
	if len(rest) == 1 {
		i, err = argToIndex(rest[0])
		if err != nil {
			return nil, err
		}
	}
	if len(l.Items) == 0 {
		return nil, ExceptionNewf(IndexError, "pop from empty list")
	}
	if i < 0 {
		i += len(l.Items)
	}
	if i < 0 || i >= len(l.Items) {
		return nil, ExceptionNewf(IndexError, "pop index out of range")
	}
	item := l.Items[i]
	l.DelItem(i)
	return item, nil
}

// listRemove implements list.remove(value): removes the first item equal to
// value under Python == and returns None, or raises ValueError
// "list.remove(x): x not in list" as CPython 3.15 words it. A wrong argument
// count uses CPython's "list.remove() takes exactly one argument (N given)"
// TypeError.
func listRemove(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("remove", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "list.remove() takes exactly one argument (%d given)", len(rest))
	}
	for i, item := range l.Items {
		eq, err := Eq(item, rest[0])
		if err != nil {
			return nil, err
		}
		if eq == True {
			l.DelItem(i)
			return None, nil
		}
	}
	return nil, ExceptionNewf(ValueError, "list.remove(x): x not in list")
}

// listReverse implements list.reverse(): reverses the items in place and
// returns None.
func listReverse(self Object, args Tuple) (Object, error) {
	l, rest, err := listReceiver("reverse", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("list.reverse", rest); err != nil {
		return nil, err
	}
	for i, j := 0, len(l.Items)-1; i < j; i, j = i+1, j-1 {
		l.Items[i], l.Items[j] = l.Items[j], l.Items[i]
	}
	return None, nil
}
