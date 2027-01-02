// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _hmac module functions: new, compute_<alg> and compute_digest.

package hmac

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/hashlib"
)

// hmackAlgorithms maps the lowercase algorithm names _hmac accepts for new
// and compute_digest to registry names.
var hmacAlgorithms = map[string]string{
	"md5":        "md5",
	"sha1":       "sha1",
	"sha224":     "sha224",
	"sha256":     "sha256",
	"sha384":     "sha384",
	"sha512":     "sha512",
	"sha3_224":   "sha3_224",
	"sha3_256":   "sha3_256",
	"sha3_384":   "sha3_384",
	"sha3_512":   "sha3_512",
	"blake2b":    "blake2b",
	"blake2s":    "blake2s",
	"blake2b_32": "blake2b",
	"blake2s_32": "blake2s",
}

// hmacBlakeNames are the blake2 spellings _hmac.new rejects with CPython's
// HACL* error while compute_digest accepts them.
var hmacBlakeNames = map[string]bool{
	"blake2b": true, "blake2s": true, "blake2b_32": true, "blake2s_32": true,
}

// resolveHACLAlg resolves a digestmod string for _hmac. For allowBlake false
// (new) a blake2 name raises ValueError "invalid HACL* algorithm"; otherwise
// unknown names raise UnknownHashError.
func resolveHACLAlg(text string, allowBlake bool) (*hashlib.Alg, error) {
	lower := strings.ToLower(text)
	if canonical, ok := hmacAlgorithms[lower]; ok {
		if hmacBlakeNames[lower] && !allowBlake {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "invalid HACL* algorithm")
		}
		return hashlib.LookupAlg(canonical), nil
	}
	return nil, unknownHashError(text)
}

// newFunc implements _hmac.new(key, msg=None, digestmod).
func newFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args)+kwargs.Len() > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() takes at most 3 arguments (%d given)", len(args)+kwargs.Len())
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
					"new() got multiple values for argument 'key'")
			}
			keyObj = item.Value
		case "msg":
			if msgObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"new() got multiple values for argument 'msg'")
			}
			msgObj = item.Value
		case "digestmod":
			if digestObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"new() got multiple values for argument 'digestmod'")
			}
			digestObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"new() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if keyObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() missing required argument 'key' (pos 1)")
	}
	if digestObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() missing 1 required argument 'digestmod'")
	}
	key, err := hashlib.BytesLikeHash(keyObj)
	if err != nil {
		return nil, err
	}
	var msg []byte
	hasMsg := false
	if msgObj != nil && msgObj != pytypes.Object(pytypes.None) {
		msg, err = hashlib.BytesLikeHash(msgObj)
		if err != nil {
			return nil, err
		}
		hasMsg = true
	}
	text := digestNameText(digestObj)
	alg, err := resolveHACLAlg(text, false)
	if err != nil {
		return nil, err
	}
	return hashlib.NewHMAC(hmacType, alg, key, msg, hasMsg)
}

// digestNameText returns the string text of a digestmod argument the way
// CPython formats it in the unknown-hash error.
func digestNameText(obj pytypes.Object) string {
	if s, ok := obj.(pytypes.String); ok {
		return string(s)
	}
	if rep, err := pytypes.ReprAsString(obj); err == nil {
		return rep
	}
	return obj.Type().Name
}

// computeFixedFunc implements _hmac.compute_<name>(key, msg).
func computeFixedFunc(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_hmac.compute_%s() takes no keyword arguments", name)
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compute_%s expected 2 arguments, got %d", name, len(args))
	}
	alg, err := resolveHACLAlg(name, true)
	if err != nil {
		return nil, err
	}
	return hmacDigestArgs(alg, args[0], args[1])
}

// hmacDigestArgs converts key and msg and returns the one-shot digest.
func hmacDigestArgs(alg *hashlib.Alg, keyObj, msgObj pytypes.Object) (pytypes.Object, error) {
	key, err := hashlib.BytesLikeHash(keyObj)
	if err != nil {
		return nil, err
	}
	msg, err := hashlib.BytesLikeHash(msgObj)
	if err != nil {
		return nil, err
	}
	sum, err := hashlib.HMACDigest(alg, key, msg)
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(sum), nil
}

// computeDigestFunc implements _hmac.compute_digest(key, msg, digest).
func computeDigestFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args)+kwargs.Len() > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compute_digest() takes at most 3 arguments (%d given)", len(args)+kwargs.Len())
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
			keyObj = item.Value
		case "msg":
			msgObj = item.Value
		case "digest":
			digestObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"compute_digest() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if keyObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compute_digest() missing required argument 'key' (pos 1)")
	}
	if msgObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compute_digest() missing required argument 'msg' (pos 2)")
	}
	if digestObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compute_digest() missing required argument 'digest' (pos 3)")
	}
	alg, err := resolveHACLAlg(digestNameText(digestObj), true)
	if err != nil {
		return nil, err
	}
	return hmacDigestArgs(alg, keyObj, msgObj)
}
