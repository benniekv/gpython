// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package heapq implements CPython's _heapq accelerator
// (Modules/_heapqmodule.c) and registers the Python module _heapq.
//
// The carried pure-Python Lib/heapq.py defines the heap functions (including
// the max-heap variants and merge, nlargest and nsmallest) and then replaces
// the ten C functions with `from _heapq import *`. The Python module heapq is
// the carried source and is never reimplemented in Go.
package heapq

// The _heapq module surface.
//
// CPython 3.15's _heapq exposes heapify, heapify_max, heappop, heappop_max,
// heappush, heappush_max, heappushpop, heappushpop_max, heapreplace and
// heapreplace_max (measured with dir(_heapq)). nlargest, nsmallest and merge
// stay in Lib/heapq.py.

import "github.com/go-python/gpython/internal/pytypes"

// heapqModule is the _heapq ModuleImpl registered at package init.
var heapqModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_heapq"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("heappush", heappushMethod, 0,
			"Push item onto heap, maintaining the heap invariant."),
		pytypes.MustNewMethod("heappop", heappopMethod, 0,
			"Pop the smallest item off the heap, maintaining the heap invariant."),
		pytypes.MustNewMethod("heapreplace", heapreplaceMethod, 0,
			"Pop and return the current smallest value, and add the new item."),
		pytypes.MustNewMethod("heappushpop", heappushpopMethod, 0,
			"Push item on the heap, then pop and return the smallest item from the heap."),
		pytypes.MustNewMethod("heapify", heapifyMethod, 0,
			"Transform list into a heap, in-place, in O(len(heap)) time."),
		pytypes.MustNewMethod("heapify_max", heapifyMaxMethod, 0,
			"Maxheap variant of heapify."),
		pytypes.MustNewMethod("heappop_max", heappopMaxMethod, 0,
			"Maxheap variant of heappop."),
		pytypes.MustNewMethod("heappush_max", heappushMaxMethod, 0,
			"Push item onto max heap, maintaining the heap invariant."),
		pytypes.MustNewMethod("heapreplace_max", heapreplaceMaxMethod, 0,
			"Maxheap variant of heapreplace."),
		pytypes.MustNewMethod("heappushpop_max", heappushpopMaxMethod, 0,
			"Maxheap variant of heappushpop."),
	},
}

// init registers the _heapq module.
func init() {
	pytypes.RegisterModule(heapqModule)
}
