// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The deque type, its iterators and its methods.

package collections

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// dequeDoc is CPython 3.15's deque.__doc__ first line.
const dequeDoc = `deque([iterable[, maxlen]]) --> deque object`

// Deque is a double-ended queue, optionally bounded by maxlen.
type Deque struct {
	items  []pytypes.Object
	maxlen int // -1 means unbounded
}

// Type returns the deque type.
func (d *Deque) Type() *pytypes.Type { return dequeType }

// dequeNew implements deque([iterable[, maxlen]]).
func dequeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable pytypes.Object
	var maxlenObj pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "|OO:deque",
		[]string{"iterable", "maxlen"}, &iterable, &maxlenObj); err != nil {
		return nil, err
	}
	d := &Deque{maxlen: -1}
	if maxlenObj != nil && maxlenObj != pytypes.None {
		n, err := pytypes.IndexInt(maxlenObj)
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "maxlen must be non-negative")
		}
		d.maxlen = n
	}
	if iterable != nil {
		it, err := pytypes.Iter(iterable)
		if err != nil {
			return nil, err
		}
		for {
			item, err := pytypes.Next(it)
			if err != nil {
				if pytypes.IsException(pytypes.StopIteration, err) {
					break
				}
				return nil, err
			}
			d.appendItem(item)
		}
	}
	return d, nil
}

// appendItem appends without the public Python method's checks.
func (d *Deque) appendItem(item pytypes.Object) {
	if d.maxlen >= 0 && len(d.items) >= d.maxlen && d.maxlen > 0 {
		d.items = d.items[1:]
	}
	if d.maxlen == 0 {
		return
	}
	d.items = append(d.items, item)
}

// appendleftItem prepends, dropping the tail when full.
func (d *Deque) appendleftItem(item pytypes.Object) {
	if d.maxlen == 0 {
		return
	}
	if d.maxlen >= 0 && len(d.items) >= d.maxlen {
		d.items = d.items[:len(d.items)-1]
	}
	d.items = append([]pytypes.Object{item}, d.items...)
}

// dequeIter is the forward or reverse deque iterator.
type dequeIter struct {
	items   []pytypes.Object
	pos     int
	reverse bool
}

// Type returns the forward or reverse iterator type.
func (it *dequeIter) Type() *pytypes.Type {
	if it.reverse {
		return dequeReverseIteratorType
	}
	return dequeIteratorType
}

// M__iter__ returns the iterator itself.
func (it *dequeIter) M__iter__() (pytypes.Object, error) { return it, nil }

// M__next__ advances the iterator.
func (it *dequeIter) M__next__() (pytypes.Object, error) {
	if !it.reverse {
		if it.pos >= len(it.items) {
			return nil, pytypes.StopIteration
		}
		item := it.items[it.pos]
		it.pos++
		return item, nil
	}
	if it.pos < 0 {
		return nil, pytypes.StopIteration
	}
	item := it.items[it.pos]
	it.pos--
	return item, nil
}

// M__len__, M__iter__, M__reversed__, M__repr__, M__eq__, M__contains__ and
// M__getitem__ implement the deque protocol.
func (d *Deque) M__len__() (pytypes.Object, error) { return pytypes.Int(len(d.items)), nil }

// M__iter__ returns a forward iterator over the deque.
func (d *Deque) M__iter__() (pytypes.Object, error) {
	out := make([]pytypes.Object, len(d.items))
	copy(out, d.items)
	return &dequeIter{items: out}, nil
}

// M__reversed__ returns a reverse iterator over the deque.
func (d *Deque) M__reversed__() (pytypes.Object, error) {
	out := make([]pytypes.Object, len(d.items))
	copy(out, d.items)
	return &dequeIter{items: out, pos: len(out) - 1, reverse: true}, nil
}

// M__repr__ returns deque([items]) or deque([items], maxlen=N).
func (d *Deque) M__repr__() (pytypes.Object, error) {
	parts := make([]string, len(d.items))
	for i, item := range d.items {
		s, err := pytypes.ReprAsString(item)
		if err != nil {
			return nil, err
		}
		parts[i] = s
	}
	out := "deque([" + strings.Join(parts, ", ") + "]"
	if d.maxlen >= 0 {
		out += ", maxlen=" + itoa(d.maxlen)
	}
	return pytypes.String(out + ")"), nil
}

// M__eq__ compares deques by items.
func (d *Deque) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*Deque)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	if len(d.items) != len(o.items) {
		return pytypes.False, nil
	}
	for i := range d.items {
		eq, err := pytypes.Eq(d.items[i], o.items[i])
		if err != nil {
			return nil, err
		}
		if eq != pytypes.True {
			return pytypes.False, nil
		}
	}
	return pytypes.True, nil
}

// M__ne__ is the negation of M__eq__.
func (d *Deque) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	res, err := d.M__eq__(other)
	if err != nil || res == pytypes.NotImplemented {
		return res, err
	}
	return pytypes.NewBool(res != pytypes.True), nil
}

// M__contains__ reports whether value is in the deque.
func (d *Deque) M__contains__(value pytypes.Object) (pytypes.Object, error) {
	found, err := d.findIndex(value, 0, len(d.items))
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(found >= 0), nil
}

// findIndex locates value in d.items[start:stop], returning -1 when absent.
func (d *Deque) findIndex(value pytypes.Object, start, stop int) (int, error) {
	for i := start; i < stop; i++ {
		eq, err := pytypes.Eq(d.items[i], value)
		if err != nil {
			return -1, err
		}
		if eq == pytypes.True {
			return i, nil
		}
	}
	return -1, nil
}

// dequeIndex converts a deque index, supporting negative values.
func (d *Deque) dequeIndex(key pytypes.Object) (int, error) {
	if _, ok := key.(*pytypes.Slice); ok {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "sequence index must be integer, not 'slice'")
	}
	idx, err := pytypes.IndexInt(key)
	if err != nil {
		return 0, err
	}
	if idx < 0 {
		idx += len(d.items)
	}
	if idx < 0 || idx >= len(d.items) {
		return 0, pytypes.ExceptionNewf(pytypes.IndexError, "deque index out of range")
	}
	return idx, nil
}

// M__getitem__ returns the item at an integer index.
func (d *Deque) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	idx, err := d.dequeIndex(key)
	if err != nil {
		return nil, err
	}
	return d.items[idx], nil
}

// M__setitem__ sets the item at an integer index.
func (d *Deque) M__setitem__(key, value pytypes.Object) (pytypes.Object, error) {
	idx, err := d.dequeIndex(key)
	if err != nil {
		return nil, err
	}
	d.items[idx] = value
	return pytypes.None, nil
}

// M__delitem__ deletes the item at an integer index.
func (d *Deque) M__delitem__(key pytypes.Object) (pytypes.Object, error) {
	idx, err := d.dequeIndex(key)
	if err != nil {
		return nil, err
	}
	d.items = append(d.items[:idx], d.items[idx+1:]...)
	return pytypes.None, nil
}

// itoa formats an int without importing strconv in every file.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [24]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
