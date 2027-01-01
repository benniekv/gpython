// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The groupby iterator and its _grouper sub-iterators.
//
// Deviation from CPython 3.15: each group is materialised into a slice when
// groupby.__next__ returns (key, grouper), so the source iterator advances
// one item into the following group eagerly. The yielded keys and items are
// identical to CPython's lazy shared-state implementation for every finite
// iterable; only side effects of an infinite source would differ. Recorded as
// FIXME phase 55 at groupbyNew.

package itertools

import "github.com/go-python/gpython/internal/pytypes"

// groupbyState is the state of a groupby object.
type groupbyState struct {
	it       pytypes.Object
	keyFunc  pytypes.Object // nil or None means identity
	pending  pytypes.Object
	pendKey  pytypes.Object
	hasPend  bool
	finished bool
}

// keyOfValue computes the group key for item.
func (s *groupbyState) keyOfValue(item pytypes.Object) (pytypes.Object, error) {
	if s.keyFunc == nil || isNone(s.keyFunc) {
		return item, nil
	}
	return pytypes.Call(s.keyFunc, pytypes.Tuple{item}, pytypes.StringDict{})
}

// grouperState is the state of one _grouper sub-iterator: the buffered items
// of a single group.
type grouperState struct {
	items []pytypes.Object
	pos   int
}

// groupbyNew implements itertools.groupby(iterable, key=None).
func groupbyNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var iterable, keyFunc pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|O:groupby",
		[]string{"iterable", "key"}, &iterable, &keyFunc); err != nil {
		return nil, err
	}
	it, err := pytypes.Iter(iterable)
	if err != nil {
		return nil, err
	}
	state := &groupbyState{it: it, keyFunc: keyFunc}
	obj := &iterObj{typ: groupbyType, data: state}
	obj.next = func() (pytypes.Object, error) {
		// FIXME phase 55: eager group buffering, see the file comment.
		var currValue, currKey pytypes.Object
		if state.hasPend {
			currValue, currKey = state.pending, state.pendKey
			state.hasPend = false
		} else {
			if state.finished {
				return nil, pytypes.StopIteration
			}
			item, err := pytypes.Next(state.it)
			if err != nil {
				if pytypes.IsException(pytypes.StopIteration, err) {
					state.finished = true
					return nil, pytypes.StopIteration
				}
				return nil, err
			}
			currValue = item
			currKey, err = state.keyOfValue(item)
			if err != nil {
				return nil, err
			}
		}
		items := []pytypes.Object{currValue}
		for {
			item, err := pytypes.Next(state.it)
			if err != nil {
				if pytypes.IsException(pytypes.StopIteration, err) {
					state.finished = true
					break
				}
				return nil, err
			}
			key, err := state.keyOfValue(item)
			if err != nil {
				return nil, err
			}
			eq, err := pytypes.Eq(key, currKey)
			if err != nil {
				return nil, err
			}
			if eq == pytypes.True {
				items = append(items, item)
				continue
			}
			state.pending = item
			state.pendKey = key
			state.hasPend = true
			break
		}
		grouper := &iterObj{typ: grouperType}
		grouper.next = func() (pytypes.Object, error) {
			return groupbyGrouperNext(grouper)
		}
		grouper.data = &grouperState{items: items}
		return pytypes.Tuple{currKey, grouper}, nil
	}
	return obj, nil
}

// groupbyGrouperNext advances a _grouper iterator.
func groupbyGrouperNext(o *iterObj) (pytypes.Object, error) {
	data, ok := o.data.(*grouperState)
	if !ok || data.pos >= len(data.items) {
		return nil, pytypes.StopIteration
	}
	item := data.items[data.pos]
	data.pos++
	return item, nil
}
