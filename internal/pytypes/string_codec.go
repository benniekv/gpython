// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// String encode fallback for Go callers without a codec registry.

package pytypes

import "fmt"

// Encode returns the bytes encoding of s. CPython 3.15 delegates to the codec
// registry; this Go-only fallback (used when CodecEncodeHook is not installed)
// implements UTF-8 (default), ASCII and latin-1/iso-8859-1 directly and raises
// LookupError("unknown encoding: <name>") for everything else. The errors
// handler honours strict, replace and ignore. Python code goes through
// StringEncodeWithContext, which routes through the registry.
func (s String) Encode(args Tuple, kwargs StringDict) (Object, error) {
	var encObj, errObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|ss:encode", []string{"encoding", "errors"}, &encObj, &errObj)
	if err != nil {
		return nil, err
	}
	encodingName := "utf-8"
	if encObj != nil {
		encodingName = string(encObj.(String))
	}
	errorsHandler := "strict"
	if errObj != nil {
		errorsHandler = string(errObj.(String))
	}
	codec, err := ResolveEncodingName(encodingName)
	if err != nil {
		return nil, err
	}
	errorsLower, err := ResolveErrorHandlerName(errorsHandler)
	if err != nil {
		return nil, err
	}
	if codec == "utf-8" {
		// FIXME phase 53: invalid UTF-8 and lone surrogates need the codec
		// error machinery; valid Go strings encode directly.
		return Bytes([]byte(s)), nil
	}
	limit := 128
	if codec == "latin-1" {
		limit = 256
	}
	runes := []rune(string(s))
	out := make([]byte, 0, len(runes))
	for i := 0; i < len(runes); {
		r := runes[i]
		if int(r) < limit {
			out = append(out, byte(r))
			i++
			continue
		}
		// CPython reports the first run of consecutive unencodable
		// characters as one error span.
		j := i + 1
		for j < len(runes) && int(runes[j]) >= limit {
			j++
		}
		if errorsLower == "strict" {
			reason := fmt.Sprintf("ordinal not in range(%d)", limit)
			if j-i == 1 {
				return nil, ExceptionNewf(UnicodeEncodeError,
					"'%s' codec can't encode character '%s' in position %d: %s",
					codec, EscapeEncodeRune(r), i, reason)
			}
			return nil, ExceptionNewf(UnicodeEncodeError,
				"'%s' codec can't encode characters in position %d-%d: %s",
				codec, i, j-1, reason)
		}
		if errorsLower == "replace" {
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
		}
		i = j
	}
	return Bytes(out), nil
}
