// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Length and subscription protocol for bytes.
//
// SMOKE-FIX: "TypeError: 'bytes' object is not subscriptable" in
// Lib/codecs.py line 521 (self.bytebuffer = data[decodedbytes:]) exposed by
// the phase 53 StreamReaderWriter read probe; fixed by giving Bytes M__len__
// and M__getitem__ (integer index and slice).

package pytypes

// M__len__ returns the number of bytes.
func (a Bytes) M__len__() (Object, error) {
	return Int(len(a)), nil
}

// M__getitem__ returns the byte at an integer index or a Bytes slice, matching
// CPython 3.15's bytes indexing (an index yields an int, a slice yields bytes).
func (a Bytes) M__getitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, slicelength, err := slice.GetIndices(len(a))
		if err != nil {
			return nil, err
		}
		if step == 1 {
			return Bytes(append([]byte(nil), a[start:stop]...)), nil
		}
		out := make(Bytes, slicelength)
		for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
			out[j] = a[i]
		}
		return out, nil
	}
	i, err := IndexIntCheck(key, len(a))
	if err != nil {
		return nil, err
	}
	return Int(a[i]), nil
}
