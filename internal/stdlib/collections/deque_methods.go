// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The deque method wrappers and type setup.

package collections

import "github.com/go-python/gpython/internal/pytypes"

// The deque method wrappers.

// dequeSelf resolves the receiver of a deque method.
func dequeSelf(self pytypes.Object, args pytypes.Tuple, name string) (*Deque, pytypes.Tuple, error) {
	if d, ok := self.(*Deque); ok {
		return d, args, nil
	}
	if len(args) == 0 {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "unbound method deque.%s() needs an argument", name)
	}
	if d, ok := args[0].(*Deque); ok {
		return d, args[1:], nil
	}
	return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"descriptor '%s' for 'deque' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// dequeNoArgs checks that a deque method got no arguments.
func dequeNoArgs(name string, kwargs pytypes.StringDict, rest pytypes.Tuple) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "deque.%s() takes no keyword arguments", name)
	}
	if len(rest) != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "deque.%s() takes no arguments (%d given)", name, len(rest))
	}
	return nil
}

// appendMethod implements deque.append(x).
func appendMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "append")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "append() takes exactly one argument (%d given)", len(rest))
	}
	d.appendItem(rest[0])
	return pytypes.None, nil
}

// appendleftMethod implements deque.appendleft(x).
func appendleftMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "appendleft")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "appendleft() takes exactly one argument (%d given)", len(rest))
	}
	d.appendleftItem(rest[0])
	return pytypes.None, nil
}

// popMethod implements deque.pop().
func popMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "pop")
	if err != nil {
		return nil, err
	}
	if err := dequeNoArgs("pop", kwargs, rest); err != nil {
		return nil, err
	}
	if len(d.items) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "pop from an empty deque")
	}
	item := d.items[len(d.items)-1]
	d.items = d.items[:len(d.items)-1]
	return item, nil
}

// popleftMethod implements deque.popleft().
func popleftMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "popleft")
	if err != nil {
		return nil, err
	}
	if err := dequeNoArgs("popleft", kwargs, rest); err != nil {
		return nil, err
	}
	if len(d.items) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "pop from an empty deque")
	}
	item := d.items[0]
	d.items = d.items[1:]
	return item, nil
}

// extendIterable feeds every item of an iterable to add.
func extendIterable(iterable pytypes.Object, add func(pytypes.Object)) error {
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return err
	}
	for {
		item, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return nil
			}
			return err
		}
		add(item)
	}
}

// extendMethod implements deque.extend(iterable).
func extendMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "extend")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "extend() takes exactly one argument (%d given)", len(rest))
	}
	return pytypes.None, extendIterable(rest[0], d.appendItem)
}

// extendleftMethod implements deque.extendleft(iterable).
func extendleftMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "extendleft")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "extendleft() takes exactly one argument (%d given)", len(rest))
	}
	return pytypes.None, extendIterable(rest[0], d.appendleftItem)
}

// clearMethod implements deque.clear().
func clearMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "clear")
	if err != nil {
		return nil, err
	}
	if err := dequeNoArgs("clear", kwargs, rest); err != nil {
		return nil, err
	}
	d.items = nil
	return pytypes.None, nil
}

// copyMethod implements deque.copy().
func copyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "copy")
	if err != nil {
		return nil, err
	}
	if err := dequeNoArgs("copy", kwargs, rest); err != nil {
		return nil, err
	}
	out := &Deque{maxlen: d.maxlen}
	out.items = append(out.items, d.items...)
	return out, nil
}

// countMethod implements deque.count(x).
func countMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "count")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "count() takes exactly one argument (%d given)", len(rest))
	}
	count := 0
	for _, item := range d.items {
		eq, err := pytypes.Eq(item, rest[0])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			count++
		}
	}
	return pytypes.Int(count), nil
}

// indexMethod implements deque.index(x[, start[, stop]]).
func indexMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "index")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) < 1 || len(rest) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "index expected 1 to 3 arguments, got %d", len(rest))
	}
	start, stop := 0, len(d.items)
	if len(rest) >= 2 {
		start, err = pytypes.IndexInt(rest[1])
		if err != nil {
			return nil, err
		}
		if start < 0 {
			start += len(d.items)
		}
	}
	if len(rest) == 3 {
		stop, err = pytypes.IndexInt(rest[2])
		if err != nil {
			return nil, err
		}
		if stop < 0 {
			stop += len(d.items)
		}
	}
	if start < 0 {
		start = 0
	}
	if stop > len(d.items) {
		stop = len(d.items)
	}
	idx, err := d.findIndex(rest[0], start, stop)
	if err != nil {
		return nil, err
	}
	if idx < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "deque.index(x): x not in deque")
	}
	return pytypes.Int(idx), nil
}

// insertMethod implements deque.insert(i, x).
func insertMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "insert")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "insert() takes exactly 2 arguments (%d given)", len(rest))
	}
	idx, err := pytypes.IndexInt(rest[0])
	if err != nil {
		return nil, err
	}
	if d.maxlen >= 0 && len(d.items) >= d.maxlen {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "deque already at its maximum size")
	}
	if idx < 0 {
		idx += len(d.items)
		if idx < 0 {
			idx = 0
		}
	}
	if idx > len(d.items) {
		idx = len(d.items)
	}
	d.items = append(d.items, nil)
	copy(d.items[idx+1:], d.items[idx:])
	d.items[idx] = rest[1]
	return pytypes.None, nil
}

// removeMethod implements deque.remove(x).
func removeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "remove")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "remove() takes exactly one argument (%d given)", len(rest))
	}
	idx, err := d.findIndex(rest[0], 0, len(d.items))
	if err != nil {
		return nil, err
	}
	if idx < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "deque.remove(x): x not in deque")
	}
	d.items = append(d.items[:idx], d.items[idx+1:]...)
	return pytypes.None, nil
}

// reverseMethod implements deque.reverse().
func reverseMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "reverse")
	if err != nil {
		return nil, err
	}
	if err := dequeNoArgs("reverse", kwargs, rest); err != nil {
		return nil, err
	}
	for i, j := 0, len(d.items)-1; i < j; i, j = i+1, j-1 {
		d.items[i], d.items[j] = d.items[j], d.items[i]
	}
	return pytypes.None, nil
}

// rotateMethod implements deque.rotate(n=1).
func rotateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	d, rest, err := dequeSelf(self, args, "rotate")
	if err != nil {
		return nil, err
	}
	if kwargs.Len() != 0 || len(rest) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "rotate expected at most 1 argument, got %d", len(rest))
	}
	n := 1
	if len(rest) == 1 {
		n, err = pytypes.IndexInt(rest[0])
		if err != nil {
			return nil, err
		}
	}
	if len(d.items) > 1 {
		n = n % len(d.items)
		if n < 0 {
			n += len(d.items)
		}
		if n != 0 {
			d.items = append(d.items[len(d.items)-n:], d.items[:len(d.items)-n]...)
		}
	}
	return pytypes.None, nil
}

// setupDeque installs the deque constructor and methods.
func setupDeque() {
	dequeType.New = dequeNew
	dequeType.Dict.Set("append", pytypes.MustNewMethod("append", appendMethod, 0, "Add an element to the right side of the deque."))
	dequeType.Dict.Set("appendleft", pytypes.MustNewMethod("appendleft", appendleftMethod, 0, "Add an element to the left side of the deque."))
	dequeType.Dict.Set("pop", pytypes.MustNewMethod("pop", popMethod, 0, "Remove and return the rightmost element."))
	dequeType.Dict.Set("popleft", pytypes.MustNewMethod("popleft", popleftMethod, 0, "Remove and return the leftmost element."))
	dequeType.Dict.Set("extend", pytypes.MustNewMethod("extend", extendMethod, 0, "Extend the right side of the deque with elements from the iterable."))
	dequeType.Dict.Set("extendleft", pytypes.MustNewMethod("extendleft", extendleftMethod, 0, "Extend the left side of the deque with elements from the iterable."))
	dequeType.Dict.Set("clear", pytypes.MustNewMethod("clear", clearMethod, 0, "Remove all elements from the deque."))
	dequeType.Dict.Set("copy", pytypes.MustNewMethod("copy", copyMethod, 0, "Return a shallow copy of a deque."))
	dequeType.Dict.Set("count", pytypes.MustNewMethod("count", countMethod, 0, "Return number of occurrences of value."))
	dequeType.Dict.Set("index", pytypes.MustNewMethod("index", indexMethod, 0, "Return first index of value."))
	dequeType.Dict.Set("insert", pytypes.MustNewMethod("insert", insertMethod, 0, "Insert value at the given position."))
	dequeType.Dict.Set("remove", pytypes.MustNewMethod("remove", removeMethod, 0, "Remove first occurrence of value."))
	dequeType.Dict.Set("reverse", pytypes.MustNewMethod("reverse", reverseMethod, 0, "Reverse *IN PLACE*."))
	dequeType.Dict.Set("rotate", pytypes.MustNewMethod("rotate", rotateMethod, 0, "Rotate the deque n steps to the right (default n=1)."))
	dequeType.Dict.Set("maxlen", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			d := self.(*Deque)
			if d.maxlen < 0 {
				return pytypes.None, nil
			}
			return pytypes.Int(d.maxlen), nil
		},
	})
}

// Interface checks for Deque and dequeIter.
var (
	_ pytypes.I__len__      = (*Deque)(nil)
	_ pytypes.I__iter__     = (*Deque)(nil)
	_ pytypes.I__getitem__  = (*Deque)(nil)
	_ pytypes.I__setitem__  = (*Deque)(nil)
	_ pytypes.I__delitem__  = (*Deque)(nil)
	_ pytypes.I__contains__ = (*Deque)(nil)
	_ pytypes.I__repr__     = (*Deque)(nil)
	_ pytypes.I__eq__       = (*Deque)(nil)
	_ pytypes.I__ne__       = (*Deque)(nil)
	_ pytypes.I__iter__     = (*dequeIter)(nil)
	_ pytypes.I__next__     = (*dequeIter)(nil)
)
