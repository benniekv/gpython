// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

// bytesEncodeString implements bytes(str, encoding, errors): it resolves any
// encoding name through String.Encode, which applies the errors handler. It
// lives in a sibling file so the oversized bytes.go does not grow.
//
// SMOKE-FIX: phase 63's carried Lib/glob.py calls bytes(".", "ASCII");
// BytesNew only handled utf-8 and raised NotImplementedError for ascii/latin-1.
func bytesEncodeString(s String, encoding, errors Object) (Object, error) {
	enc, ok := encoding.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError,
			"encoding must be str, not %s", encoding.Type().Name)
	}
	encArgs := Tuple{enc}
	if errors != nil && errors != Object(None) {
		encArgs = append(encArgs, errors)
	}
	return s.Encode(encArgs, StringDict{})
}
