// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The translation table argument of bytes.translate.
//
// SMOKE-FIX: base64.b16decode(b'68656C6C6F') failed with TypeError "a
// bytes-like object is required, not 'NoneType'" because Lib/base64.py calls
// s.translate(None, delete=b'abcdef') and gpython's bytes.translate rejected
// the None table. CPython 3.15 accepts None for an identity mapping.

package pytypes

// bytesTranslateTable returns the 256-byte mapping table of a bytes.translate
// table argument; None yields an identity table.
func bytesTranslateTable(obj Object) (Bytes, error) {
	if obj == Object(None) {
		table := make(Bytes, 256)
		for i := 0; i < 256; i++ {
			table[i] = byte(i)
		}
		return table, nil
	}
	table, ok := obj.(Bytes)
	if !ok {
		return nil, bytesLikeError(obj)
	}
	return table, nil
}
