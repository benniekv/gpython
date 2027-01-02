// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _hashlib HMAC entry points: hmac_new and hmac_digest.

package hashlib

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// resolveDigestmod resolves the digestmod argument of hmac_new/hmac_digest:
// a string name or one of the module's openssl_* functions. It returns the
// algorithm or an UnsupportedDigestmodError.
func resolveDigestmod(obj pytypes.Object) (*Alg, error) {
	switch v := obj.(type) {
	case pytypes.String:
		name := string(v)
		if alg := LookupAlg(name); alg != nil && alg.New != nil {
			return alg, nil
		}
		return nil, unsupportedAlgError(name)
	case *pytypes.Method:
		if name := digestNameOfMethod(v); name != "" {
			if alg := LookupAlg(name); alg != nil && alg.New != nil {
				return alg, nil
			}
		}
		return nil, unsupportedAlgError(v.Name)
	}
	return nil, unsupportedAlgError(obj.Type().Name)
}

// hmacNewFunc implements _hashlib.hmac_new(key, msg=None, digestmod).
func hmacNewFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_new() takes at most 3 arguments (%d given)", len(args))
	}
	var keyObj, msgObj, digestObj pytypes.Object
	if len(args) >= 1 {
		keyObj = args[0]
	}
	if len(args) >= 2 {
		msgObj = args[1]
	}
	if len(args) == 3 {
		digestObj = args[2]
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "key":
			if keyObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_new() got multiple values for argument 'key'")
			}
			keyObj = item.Value
		case "msg":
			if msgObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_new() got multiple values for argument 'msg'")
			}
			msgObj = item.Value
		case "digestmod":
			if digestObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_new() got multiple values for argument 'digestmod'")
			}
			digestObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"hmac_new() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if keyObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_new() missing required argument 'key' (pos 1)")
	}
	if digestObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Missing required parameter 'digestmod'.")
	}
	key, err := BytesLike(keyObj)
	if err != nil {
		return nil, err
	}
	var msg []byte
	hasMsg := false
	if msgObj != nil && msgObj != pytypes.Object(pytypes.None) {
		msg, err = BytesLikeHash(msgObj)
		if err != nil {
			return nil, err
		}
		hasMsg = true
	}
	alg, err := resolveDigestmod(digestObj)
	if err != nil {
		return nil, err
	}
	return NewHMAC(hashHMACType, alg, key, msg, hasMsg)
}

// hmacDigestFunc implements _hashlib.hmac_digest(key, msg, digest).
func hmacDigestFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_digest() takes at most 3 arguments (%d given)", len(args))
	}
	var keyObj, msgObj, digestObj pytypes.Object
	if len(args) >= 1 {
		keyObj = args[0]
	}
	if len(args) >= 2 {
		msgObj = args[1]
	}
	if len(args) == 3 {
		digestObj = args[2]
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "key":
			if keyObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_digest() got multiple values for argument 'key'")
			}
			keyObj = item.Value
		case "msg":
			if msgObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_digest() got multiple values for argument 'msg'")
			}
			msgObj = item.Value
		case "digest":
			if digestObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"hmac_digest() got multiple values for argument 'digest'")
			}
			digestObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"hmac_digest() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if keyObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_digest() missing required argument 'key' (pos 1)")
	}
	if msgObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_digest() missing required argument 'msg' (pos 2)")
	}
	if digestObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"hmac_digest() missing required argument 'digest' (pos 3)")
	}
	key, err := BytesLike(keyObj)
	if err != nil {
		return nil, err
	}
	msg, err := BytesLikeHash(msgObj)
	if err != nil {
		return nil, err
	}
	alg, err := resolveDigestmod(digestObj)
	if err != nil {
		return nil, err
	}
	sum, err := HMACDigest(alg, key, msg)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(sum), nil
}

// errUnsupportedAlg is returned for an algorithm that cannot back a KDF.
var errUnsupportedAlg = pytypes.ExceptionNewf(pytypes.ValueError, "unsupported hash algorithm")
