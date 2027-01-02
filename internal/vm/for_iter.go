// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// FOR_ITER error handling.
//
// SMOKE-FIX: FOR_ITER treated every error from the iterator's __next__ as the
// end of the loop. A ValueError from string.Formatter.parse (the _string
// formatter_parser on a malformed format string) and from any user __next__
// was swallowed and the loop ended normally. Only StopIteration ends the loop;
// any other exception must propagate.

package vm

import "github.com/go-python/gpython/internal/pytypes"

// forIter implements FOR_ITER: it advances the iterator on top of the stack,
// jumps by delta and leaves the iterator for END_FOR on StopIteration, or
// pushes the next item.
func (vm *Vm) forIter(delta int32) error {
	r, err := pytypes.Next(vm.TOP())
	if err != nil {
		if pytypes.IsException(pytypes.StopIteration, err) {
			vm.frame.Lasti += delta
			return nil
		}
		return err
	}
	vm.PUSH(r)
	return nil
}
