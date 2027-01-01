// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// bytes sequence repetition (bytes * int and int * bytes).

package pytypes

import (
	"math"
	"math/big"
)

// M__mul__ implements bytes repetition (b'x' * n). Negative counts give empty
// bytes; a non-integer operand raises CPython's sequence-multiply TypeError,
// a huge BigInt raises OverflowError, and an oversized result raises
// MemoryError instead of overflowing the allocation size.
func (a Bytes) M__mul__(other Object) (Object, error) {
	var count int64
	switch v := other.(type) {
	case Int:
		count = int64(v)
	case Bool:
		if v {
			count = 1
		}
	case *BigInt:
		if (*big.Int)(v).Sign() < 0 {
			count = 0
		} else {
			return nil, ExceptionNewf(OverflowError, "cannot fit 'int' into an index-sized integer")
		}
	default:
		return nil, ExceptionNewf(TypeError, "can't multiply sequence by non-int of type '%s'", other.Type().Name)
	}
	if count <= 0 || len(a) == 0 {
		return Bytes{}, nil
	}
	if count > int64(math.MaxInt)/int64(len(a)) {
		return nil, ExceptionNewf(MemoryError, "")
	}
	out := make(Bytes, 0, int(count)*len(a))
	for i := int64(0); i < count; i++ {
		out = append(out, a...)
	}
	return out, nil
}

// M__rmul__ implements n * bytes the same way as bytes * n.
func (a Bytes) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}
