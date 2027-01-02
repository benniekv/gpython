// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sys.getrecursionlimit and sys.setrecursionlimit. The carried
// Lib/tomllib/_parser.py calls sys.getrecursionlimit() at import time.

package sys

import (
	"sync/atomic"

	"github.com/go-python/gpython/internal/pytypes"
)

// setrecursionlimit_doc is the docstring of sys.setrecursionlimit.
const setrecursionlimit_doc = `setrecursionlimit(n)

Set the maximum depth of the Python interpreter stack to n.  This
limit prevents infinite recursion from causing an overflow of the C
stack and crashing Python.  The highest possible limit is platform-
dependent.`

// getrecursionlimit_doc is the docstring of sys.getrecursionlimit.
const getrecursionlimit_doc = `getrecursionlimit()

Return the current value of the recursion limit, the maximum depth
of the Python interpreter stack.  This limit prevents infinite
recursion from causing an overflow of the C stack and crashing Python.`

// recursionLimit is the process-wide depth limit returned by
// sys.getrecursionlimit.
//
// FIXME phase 74: the limit is stored and reported but the VM does not yet
// enforce it when frames recurse.
var recursionLimit int64 = 1000

// sys_getrecursionlimit implements sys.getrecursionlimit().
func sys_getrecursionlimit(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.Int(atomic.LoadInt64(&recursionLimit)), nil
}

// sys_setrecursionlimit implements sys.setrecursionlimit(n).
func sys_setrecursionlimit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var limit pytypes.Object
	if err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "setrecursionlimit", 1, 1, &limit); err != nil {
		return nil, err
	}
	n, err := pytypes.MakeGoInt64(limit)
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "recursion limit must be positive")
	}
	atomic.StoreInt64(&recursionLimit, n)
	return pytypes.None, nil
}
