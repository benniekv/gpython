// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// _hashlib.pbkdf2_hmac and _hashlib.scrypt.

package hashlib

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// pbkdf2HMACFunc implements _hashlib.pbkdf2_hmac(hash_name, password, salt,
// iterations, dklen=None).
func pbkdf2HMACFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 5 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() takes at most 5 positional arguments (%d given)", len(args))
	}
	names := []string{"hash_name", "password", "salt", "iterations", "dklen"}
	vals := make([]pytypes.Object, 5)
	copy(vals, args)
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range names {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"pbkdf2_hmac() got an unexpected keyword argument '%s'", item.Key)
		}
		if idx < len(args) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"pbkdf2_hmac() got multiple values for argument '%s'", item.Key)
		}
		if vals[idx] != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"pbkdf2_hmac() got multiple values for argument '%s'", item.Key)
		}
		vals[idx] = item.Value
	}
	if vals[0] == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() missing required argument 'hash_name' (pos 1)")
	}
	if vals[1] == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() missing required argument 'password' (pos 2)")
	}
	if vals[2] == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() missing required argument 'salt' (pos 3)")
	}
	if vals[3] == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() missing required argument 'iterations' (pos 4)")
	}
	hashName, ok := vals[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pbkdf2_hmac() argument 'hash_name' must be str, not %s", vals[0].Type().Name)
	}
	alg := LookupAlg(string(hashName))
	if alg == nil || alg.New == nil {
		return nil, unsupportedAlgError(string(hashName))
	}
	password, err := BytesLike(vals[1])
	if err != nil {
		return nil, err
	}
	salt, err := BytesLike(vals[2])
	if err != nil {
		return nil, err
	}
	iterations, err := intArg(vals[3])
	if err != nil {
		return nil, err
	}
	if iterations < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"iteration value must be greater than 0.")
	}
	if iterations > math.MaxInt32 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError,
			"iteration value is too great.")
	}
	dklen := int64(alg.DigestSize)
	if vals[4] != nil && vals[4] != pytypes.Object(pytypes.None) {
		dklen, err = intArg(vals[4])
		if err != nil {
			return nil, err
		}
	}
	if dklen < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"key length must be greater than 0.")
	}
	if dklen > math.MaxInt32 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError,
			"key length is too great.")
	}
	out, err := pbkdf2HMAC(alg, password, salt, int(iterations), int(dklen))
	if err != nil {
		return nil, err
	}
	return pytypes.Bytes(out), nil
}

// scryptFunc implements _hashlib.scrypt(password, *, salt, n, r, p, maxmem=0,
// dklen=64).
func scryptFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scrypt() takes at most 1 positional argument (%d given)", len(args))
	}
	var passwordObj pytypes.Object
	if len(args) == 1 {
		passwordObj = args[0]
	}
	names := []string{"password", "salt", "n", "r", "p", "maxmem", "dklen"}
	vals := make([]pytypes.Object, 7)
	vals[5] = pytypes.Int(0)
	vals[6] = pytypes.Int(64)
	vals[0] = passwordObj
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range names {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"scrypt() got an unexpected keyword argument '%s'", item.Key)
		}
		if idx == 0 {
			if passwordObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"scrypt() got multiple values for argument 'password'")
			}
		}
		vals[idx] = item.Value
	}
	if vals[0] == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scrypt() missing required argument 'password' (pos 1)")
	}
	for i, name := range []string{"salt", "n", "r", "p"} {
		if vals[i+1] == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"scrypt() missing required argument '%s' (pos %d)", name, i+2)
		}
	}
	password, err := BytesLike(vals[0])
	if err != nil {
		return nil, err
	}
	salt, err := BytesLike(vals[1])
	if err != nil {
		return nil, err
	}
	n, r, p, maxmem, dklen, err := scryptArgs(vals[2], vals[3], vals[4], vals[5], vals[6])
	if err != nil {
		return nil, err
	}
	if n < 2 || n&(n-1) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "n must be a power of 2")
	}
	if maxmem < 0 || maxmem > math.MaxInt32 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"maxmem must be positive and at most %d", int64(math.MaxInt32))
	}
	if dklen < 1 || dklen > math.MaxInt32 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"dklen must be at least 1 and at most %d", int64(math.MaxInt32))
	}
	if r < 1 || p < 1 || uint64(r)*uint64(p) >= 1<<30 ||
		r > math.MaxInt32/128 || n > math.MaxInt32/128/r ||
		(r > 0 && uint64(n) > uint64(math.MaxInt32)/128/uint64(r)) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid parameter combination for n, r, p, and maxmem")
	}
	limit := maxmem
	if limit == 0 {
		limit = 32 * 1024 * 1024
	}
	required := uint64(128) * uint64(r) * (uint64(n) + uint64(p))
	if required > uint64(limit) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"[digital envelope routines] memory limit exceeded")
	}
	out, err := scryptKey(password, salt, int(n), int(r), int(p), int(dklen))
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid parameter combination for n, r, p, and maxmem")
	}
	return pytypes.Bytes(out), nil
}

// scryptArgs converts the five integer parameters of scrypt, matching its
// unsigned/signed C conversions.
func scryptArgs(nObj, rObj, pObj, maxmemObj, dklenObj pytypes.Object) (n, r, p, maxmem, dklen int64, err error) {
	for _, pair := range []struct {
		obj  pytypes.Object
		name string
		dst  *int64
	}{
		{nObj, "n", &n}, {rObj, "r", &r}, {pObj, "p", &p},
	} {
		u, uerr := uintArg(pair.obj, pair.name, math.MaxUint64)
		if uerr != nil {
			return 0, 0, 0, 0, 0, uerr
		}
		if u > math.MaxInt64 {
			return 0, 0, 0, 0, 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"'%s' is too large", pair.name)
		}
		*pair.dst = int64(u)
	}
	maxmem, err = signedLongArg(maxmemObj)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}
	dklen, err = signedLongArg(dklenObj)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}
	return n, r, p, maxmem, dklen, nil
}

// signedLongArg converts an integer argument to C long (int64 on this host).
func signedLongArg(obj pytypes.Object) (int64, error) {
	return intArg(obj)
}

// IntArg converts a Python integer-like object to int64 with CPython's
// PyLong conversion errors, for the sibling accelerators.
func IntArg(obj pytypes.Object) (int64, error) { return intArg(obj) }

// IntRangeArg converts an integer argument and enforces [lo, hi] with
// CPython's "'name' must be between lo and hi" ValueError.
func IntRangeArg(obj pytypes.Object, name string, lo, hi int64) (int64, error) {
	return intRangeArg(obj, name, lo, hi)
}

// UintArg converts a Python integer to uint64, rejecting negatives and values
// above hi with CPython's conversion errors.
func UintArg(obj pytypes.Object, name string, hi uint64) (uint64, error) {
	return uintArg(obj, name, hi)
}
