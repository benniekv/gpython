// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// String-like arguments to int(x, base).
//
// SMOKE-FIX: json import failed in Lib/re/_compiler.py _mk_bitmap with
// TypeError "int() can't convert non-string with explicit base" because
// int(bytearray(b'101'), 2) was unsupported (IntNew had a FIXME for
// bytearray). intFromStringLike accepts bytes, bytearray and str, matching
// CPython 3.15; CPython rejects memoryview with an explicit base.

package pytypes

// intFromStringLike converts a str or bytes-like argument for int(x[, base]).
// ok is false when x is not one of those types.
func intFromStringLike(x Object, base int) (Object, bool, error) {
	switch v := x.(type) {
	case Bytes:
		out, err := IntFromString(string(v), base)
		return out, true, err
	case *ByteArray:
		out, err := IntFromString(string(v.SreBuffer()), base)
		return out, true, err
	case String:
		out, err := IntFromString(string(v), base)
		return out, true, err
	}
	return nil, false, nil
}
