// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The heap algorithms of Modules/_heapqmodule.c.
//
// All comparisons go through pytypes.Lt (or Gt for the max-heap variants),
// so Python-level comparison dunders on the heap items behave as in CPython.

package heapq

import "github.com/go-python/gpython/internal/pytypes"

// heapList extracts the list argument of a _heapq function, raising CPython
// 3.15's "argument N must be list, not T" TypeError otherwise.
func heapList(name string, args pytypes.Tuple, n int) (*pytypes.List, error) {
	if len(args) <= n {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly %d arguments (%d given)", name, n+1, len(args))
	}
	list, ok := args[n].(*pytypes.List)
	if !ok {
		return nil, argTypeError(name, n+1, args[n], "list")
	}
	return list, nil
}

// argTypeError builds CPython's "argName() argument N must be TYPE, not T".
func argTypeError(name string, n int, arg pytypes.Object, want string) error {
	return pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() argument %d must be %s, not %s", name, n, want, arg.Type().Name)
}

// less compares a < b.
func less(a, b pytypes.Object) (bool, error) {
	res, err := pytypes.Lt(a, b)
	if err != nil {
		return false, err
	}
	return res == pytypes.True, nil
}

// greater compares a > b.
func greater(a, b pytypes.Object) (bool, error) {
	res, err := pytypes.Gt(a, b)
	if err != nil {
		return false, err
	}
	return res == pytypes.True, nil
}

// siftDown moves the item at pos up toward startpos, the heapq.py siftdown.
func siftDown(heap *pytypes.List, startpos, pos int, maxHeap bool) error {
	newitem := heap.Items[pos]
	for pos > startpos {
		parentpos := (pos - 1) >> 1
		parent := heap.Items[parentpos]
		var move bool
		var err error
		if maxHeap {
			move, err = greater(newitem, parent)
		} else {
			move, err = less(newitem, parent)
		}
		if err != nil {
			return err
		}
		if !move {
			break
		}
		heap.Items[pos] = parent
		pos = parentpos
	}
	heap.Items[pos] = newitem
	return nil
}

// siftUp moves the item at pos down to a leaf, the heapq.py siftup.
func siftUp(heap *pytypes.List, pos int, maxHeap bool) error {
	endpos := heap.Len()
	startpos := pos
	newitem := heap.Items[pos]
	childpos := 2*pos + 1
	for childpos < endpos {
		rightpos := childpos + 1
		if rightpos < endpos {
			var rightWins bool
			var err error
			if maxHeap {
				rightWins, err = greater(heap.Items[rightpos], heap.Items[childpos])
			} else {
				rightWins, err = less(heap.Items[rightpos], heap.Items[childpos])
			}
			if err != nil {
				return err
			}
			if rightWins {
				childpos = rightpos
			}
		}
		heap.Items[pos] = heap.Items[childpos]
		pos = childpos
		childpos = 2*pos + 1
	}
	heap.Items[pos] = newitem
	return siftDown(heap, startpos, pos, maxHeap)
}

// heapPush pushes item onto heap.
func heapPush(heap *pytypes.List, item pytypes.Object, maxHeap bool) error {
	heap.Append(item)
	return siftDown(heap, 0, heap.Len()-1, maxHeap)
}

// heapPop pops and returns the top of heap.
func heapPop(heap *pytypes.List, maxHeap bool) (pytypes.Object, error) {
	lastelt, err := listPop(heap)
	if err != nil {
		return nil, err
	}
	if heap.Len() > 0 {
		returnitem := heap.Items[0]
		heap.Items[0] = lastelt
		if err := siftUp(heap, 0, maxHeap); err != nil {
			return nil, err
		}
		return returnitem, nil
	}
	return lastelt, nil
}

// listPop removes and returns the last item, raising IndexError "index out of
// range" on an empty list like CPython's list.pop().
func listPop(heap *pytypes.List) (pytypes.Object, error) {
	if heap.Len() == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "index out of range")
	}
	last := heap.Items[heap.Len()-1]
	heap.Items = heap.Items[:heap.Len()-1]
	return last, nil
}

// heapReplace pops the top and pushes item.
func heapReplace(heap *pytypes.List, item pytypes.Object, maxHeap bool) (pytypes.Object, error) {
	if heap.Len() == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "index out of range")
	}
	returnitem := heap.Items[0]
	heap.Items[0] = item
	if err := siftUp(heap, 0, maxHeap); err != nil {
		return nil, err
	}
	return returnitem, nil
}

// heapPushPop pushes item, then pops and returns the top, in one step.
func heapPushPop(heap *pytypes.List, item pytypes.Object, maxHeap bool) (pytypes.Object, error) {
	if heap.Len() > 0 {
		top := heap.Items[0]
		var replace bool
		var err error
		if maxHeap {
			replace, err = greater(top, item)
		} else {
			replace, err = less(top, item)
		}
		if err != nil {
			return nil, err
		}
		if replace {
			heap.Items[0] = item
			if err := siftUp(heap, 0, maxHeap); err != nil {
				return nil, err
			}
			return top, nil
		}
	}
	return item, nil
}

// heapify transforms list into a heap in place.
func heapify(heap *pytypes.List, maxHeap bool) error {
	for i := heap.Len()/2 - 1; i >= 0; i-- {
		if err := siftUp(heap, i, maxHeap); err != nil {
			return err
		}
	}
	return nil
}

// The module method wrappers.

// heappushMethod implements _heapq.heappush(heap, item, /).
func heappushMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappush() takes no keyword arguments")
	}
	heap, err := heapList("heappush", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappush expected 2 arguments, got %d", len(args))
	}
	return pytypes.None, heapPush(heap, args[1], false)
}

// heappopMethod implements _heapq.heappop(heap, /).
func heappopMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappop() takes no keyword arguments")
	}
	heap, err := heapList("heappop", args, 0)
	if err != nil {
		return nil, err
	}
	return heapPop(heap, false)
}

// heapreplaceMethod implements _heapq.heapreplace(heap, item, /).
func heapreplaceMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapreplace() takes no keyword arguments")
	}
	heap, err := heapList("heapreplace", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapreplace expected 2 arguments, got %d", len(args))
	}
	return heapReplace(heap, args[1], false)
}

// heappushpopMethod implements _heapq.heappushpop(heap, item, /).
func heappushpopMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappushpop() takes no keyword arguments")
	}
	heap, err := heapList("heappushpop", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappushpop expected 2 arguments, got %d", len(args))
	}
	return heapPushPop(heap, args[1], false)
}

// heapifyMethod implements _heapq.heapify(heap, /).
func heapifyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapify() takes no keyword arguments")
	}
	heap, err := heapList("heapify", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapify expected 1 argument, got %d", len(args))
	}
	return pytypes.None, heapify(heap, false)
}

// heapifyMaxMethod implements _heapq.heapify_max(heap, /).
func heapifyMaxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapify_max() takes no keyword arguments")
	}
	heap, err := heapList("heapify_max", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapify_max expected 1 argument, got %d", len(args))
	}
	return pytypes.None, heapify(heap, true)
}

// heappopMaxMethod implements _heapq.heappop_max(heap, /).
func heappopMaxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappop_max() takes no keyword arguments")
	}
	heap, err := heapList("heappop_max", args, 0)
	if err != nil {
		return nil, err
	}
	return heapPop(heap, true)
}

// heappushMaxMethod implements _heapq.heappush_max(heap, item, /).
func heappushMaxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappush_max() takes no keyword arguments")
	}
	heap, err := heapList("heappush_max", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappush_max expected 2 arguments, got %d", len(args))
	}
	return pytypes.None, heapPush(heap, args[1], true)
}

// heapreplaceMaxMethod implements _heapq.heapreplace_max(heap, item, /).
func heapreplaceMaxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapreplace_max() takes no keyword arguments")
	}
	heap, err := heapList("heapreplace_max", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heapreplace_max expected 2 arguments, got %d", len(args))
	}
	return heapReplace(heap, args[1], true)
}

// heappushpopMaxMethod implements _heapq.heappushpop_max(heap, item, /).
func heappushpopMaxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappushpop_max() takes no keyword arguments")
	}
	heap, err := heapList("heappushpop_max", args, 0)
	if err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "heappushpop_max expected 2 arguments, got %d", len(args))
	}
	return heapPushPop(heap, args[1], true)
}
