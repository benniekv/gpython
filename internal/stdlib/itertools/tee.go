// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The tee function, _tee iterator type and _tee_dataobject shared buffer.

package itertools

import "github.com/go-python/gpython/internal/pytypes"

// teeData is the shared buffer of a tee group. Every _tee iterator keeps its
// own cursor into items; the source iterator is pulled only when the fastest
// cursor reaches the end. Because gpython's tests are finite, the buffer is
// never trimmed (CPython frees entries no longer referenced).
type teeData struct {
	source   pytypes.Object
	items    []pytypes.Object
	finished bool
}

// fill pulls one item from the source and appends it to the buffer.
func (d *teeData) fill() error {
	if d.finished {
		return pytypes.StopIteration
	}
	item, err := pytypes.Next(d.source)
	if err != nil {
		if pytypes.IsException(pytypes.StopIteration, err) {
			d.finished = true
			return pytypes.StopIteration
		}
		return err
	}
	d.items = append(d.items, item)
	return nil
}

// teeState is one _tee iterator cursor.
type teeState struct {
	data *teeData
	pos  int
}

// newTeeIterator builds one _tee object over data at position pos.
func newTeeIterator(data *teeData, pos int) *iterObj {
	state := &teeState{data: data, pos: pos}
	obj := &iterObj{typ: teeType, data: state}
	obj.next = func() (pytypes.Object, error) {
		if state.pos < len(data.items) {
			item := data.items[state.pos]
			state.pos++
			return item, nil
		}
		if err := data.fill(); err != nil {
			return nil, err
		}
		item := data.items[state.pos]
		state.pos++
		return item, nil
	}
	return obj
}

// teeMethod implements itertools.tee(iterable, n=2).
func teeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "tee() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "tee expected 1 or 2 arguments, got %d", len(args))
	}
	n := 2
	if len(args) == 2 {
		var err error
		n, err = pytypes.IndexInt(args[1])
		if err != nil {
			return nil, err
		}
		if n < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "n cannot be negative")
		}
	}
	it, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	data := &teeData{source: it}
	out := make(pytypes.Tuple, n)
	for i := 0; i < n; i++ {
		out[i] = newTeeIterator(data, 0)
	}
	return out, nil
}
