// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

// strNewValue finishes str() construction for the non-str/bytes-coercion
// paths: bytes with an encoding decode, str with an encoding is a TypeError,
// and everything else keeps the established Str conversion. It lives in a
// sibling file so the oversized string.go does not grow.
func strNewValue(sObj, encoding, errors Object) (Object, error) {
	if b, ok := sObj.(Bytes); ok && encoding != nil {
		args := Tuple{encoding}
		if errors != nil && errors != Object(None) {
			args = append(args, errors)
		}
		return b.Decode(args, StringDict{})
	}
	if _, ok := sObj.(String); ok && encoding != nil {
		return nil, ExceptionNewf(TypeError,
			"decoding to str: need a bytes-like object, %s found", sObj.Type().Name)
	}
	// FIXME ignoring buffer protocol
	return Str(sObj)
}
