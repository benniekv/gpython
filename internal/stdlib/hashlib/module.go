// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _hashlib module: the OpenSSL-style hash interface implemented on Go
// hash algorithms.

package hashlib

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// hashDoc is CPython 3.15's _hashlib.HASH.__doc__.
const hashDoc = "A hash is an object used to calculate a checksum of a string of information.\n\n" +
	"Methods:\n\n" +
	"update() -- updates the current digest with an additional string\n" +
	"digest() -- return the current digest value\n" +
	"hexdigest() -- return the current digest as a string of hexadecimal digits\n" +
	"copy() -- return a copy of the current hash object\n\n" +
	"Attributes:\n\n" +
	"name -- the hash algorithm being used by this object\n" +
	"digest_size -- number of bytes in this hashes output"

// hashXOFDoc is CPython 3.15's _hashlib.HASHXOF.__doc__.
const hashXOFDoc = "A hash is an object used to calculate a checksum of a string of information.\n\n" +
	"Methods:\n\n" +
	"update() -- updates the current digest with an additional string\n" +
	"digest(length) -- return the current digest value\n" +
	"hexdigest(length) -- return the current digest as a string of hexadecimal digits\n" +
	"copy() -- return a copy of the current hash object\n\n" +
	"Attributes:\n\n" +
	"name -- the hash algorithm being used by this object\n" +
	"digest_size -- number of bytes in this hashes output"

// updateDocString is CPython's HASH.update docstring.
const updateDocString = "Update this hash object's state with the provided string."

// hashType is the _hashlib.HASH type.
var hashType = NewFixedHashType("HASH", "_hashlib", hashDoc, updateDocString, nil)

// hashXOFType is the _hashlib.HASHXOF type, a subclass of HASH.
var hashXOFType = NewXOFHashType("HASHXOF", "_hashlib", hashXOFDoc, updateDocString, nil)

// hashHMACType is the _hashlib.HMAC type.
var hashHMACType = NewHMACType("HMAC", "_hashlib", "")

// newExceptionType creates a module exception type with CPython's __name__ and
// __module__, avoiding a READY flag inherited from a parent type.
func newExceptionType(base *pytypes.Type, name, module string) *pytypes.Type {
	t := base.NewTypeFlags(name, "", nil, nil, 0)
	t.Base = base
	t.Module = module
	if err := t.Ready(); err != nil {
		panic(err)
	}
	return t
}

// unsupportedDigestmodType is _hashlib.UnsupportedDigestmodError, a ValueError
// subclass.
var unsupportedDigestmodType = newExceptionType(pytypes.ValueError, "UnsupportedDigestmodError", "_hashlib")

// unsupportedAlgError builds CPython/OpenSSL's unsupported digest error.
func unsupportedAlgError(name string) error {
	return pytypes.ExceptionNewf(unsupportedDigestmodType,
		"[digital envelope routines] unsupported hash algorithm %s", name)
}

// opensslNames lists the digest names exposed as openssl_* constructors and in
// _hashlib._constructors.
var opensslNames = []string{
	"md5", "sha1", "sha224", "sha256", "sha384", "sha512",
	"sha3_224", "sha3_256", "sha3_384", "sha3_512", "shake_128", "shake_256",
}

// opensslConstructors maps an openssl_* function name to its algorithm.
var opensslConstructors = map[string]*Alg{}

// hashGlobals holds the _hashlib module globals. The openssl_* functions are
// placed in the globals as *pytypes.Method values so the same function objects
// appear as module attributes and as _constructors keys, matching CPython's
// identity.
var hashGlobals = pytypes.NewStringDict()

// hashModule is the _hashlib ModuleImpl.
var hashModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_hashlib",
		Doc:  "OpenSSL interface for hashlib module",
	},
	Globals: hashGlobals,
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("compare_digest", compareDigestFunc, 0,
			"Return a == b.  A bytes-like object is required."),
		pytypes.MustNewMethod("get_fips_mode", getFipsModeFunc, 0,
			"Determine the OpenSSL FIPS mode of operation."),
		pytypes.MustNewMethod("hmac_digest", hmacDigestFunc, 0,
			"Single-shot HMAC."),
		pytypes.MustNewMethod("hmac_new", hmacNewFunc, 0,
			"Return a new hmac object."),
		pytypes.MustNewMethod("new", newFunc, 0,
			"Return a new hash object using the named algorithm."),
		pytypes.MustNewMethod("pbkdf2_hmac", pbkdf2HMACFunc, 0,
			"Password based key derivation function 2 (PKCS #5 v2.0) with HMAC as pseudorandom function."),
		pytypes.MustNewMethod("scrypt", scryptFunc, 0,
			"scrypt password-based key derivation function."),
	},
}

// init prepares the _hashlib types, globals and registration.
func init() {
	hashXOFType.Base = hashType
	if err := hashType.Ready(); err != nil {
		panic(err)
	}
	if err := hashXOFType.Ready(); err != nil {
		panic(err)
	}
	if err := hashHMACType.Ready(); err != nil {
		panic(err)
	}
	hashGlobals.Set("HASH", hashType)
	hashGlobals.Set("HASHXOF", hashXOFType)
	hashGlobals.Set("HMAC", hashHMACType)
	hashGlobals.Set("UnsupportedDigestmodError", unsupportedDigestmodType)
	hashGlobals.Set("_GIL_MINSIZE", pytypes.Int(2048))

	constructors := pytypes.NewStringDict()
	var allOpensslMethods []*pytypes.Method
	for _, name := range opensslNames {
		alg := LookupAlg(name)
		opensslConstructors["openssl_"+name] = alg
		fnName := name
		method := pytypes.MustNewMethod("openssl_"+name,
			func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
				return opensslConstructor(fnName, alg, args, kwargs)
			}, 0, "Return a new hash object using the named algorithm.")
		hashGlobals.Set("openssl_"+name, method)
		allOpensslMethods = append(allOpensslMethods, method)
		if err := constructors.SetObject(method, pytypes.String(name)); err != nil {
			panic(err)
		}
	}
	hashGlobals.Set("_constructors", pytypes.NewMappingProxy(constructors))

	names := algNames()
	items := make([]pytypes.Object, len(names))
	for i, name := range names {
		items[i] = pytypes.String(name)
	}
	hashGlobals.Set("openssl_md_meth_names", pytypes.NewFrozenSetFromItems(items))
	pytypes.RegisterModule(hashModule)
}

// opensslConstructor implements openssl_<alg>(data=b”, *, usedforsecurity=True).
func opensslConstructor(name string, alg *Alg, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"openssl_%s() takes at most 1 positional argument (%d given)", name, len(args))
	}
	data := pytypes.Object(pytypes.Bytes(""))
	var dataSet bool
	if len(args) == 1 {
		data = args[0]
		dataSet = true
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "data":
			if dataSet {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"openssl_%s() got multiple values for argument 'data'", name)
			}
			data = item.Value
			dataSet = true
		case "usedforsecurity":
			// FIPS policy is not enforced by the Go implementation.
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"openssl_%s() got an unexpected keyword argument '%s'", name, item.Key)
		}
	}
	typ := hashType
	if alg.NewXOF != nil {
		typ = hashXOFType
	}
	h := NewHash(typ, alg)
	bytesData, err := BytesLikeHash(data)
	if err != nil {
		return nil, err
	}
	if h.xof != nil {
		_, _ = h.xof.Write(bytesData)
	} else {
		_, _ = h.core.Write(bytesData)
	}
	return h, nil
}

// newFunc implements _hashlib.new(name, data=b”, *, usedforsecurity=True).
func newFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() takes at most 2 positional arguments (%d given)", len(args))
	}
	var nameObj pytypes.Object
	var data pytypes.Object = pytypes.Bytes("")
	var dataSet bool
	if len(args) >= 1 {
		nameObj = args[0]
	}
	if len(args) == 2 {
		data = args[1]
		dataSet = true
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "name":
			if nameObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"new() got multiple values for argument 'name'")
			}
			nameObj = item.Value
		case "data":
			if dataSet {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"new() got multiple values for argument 'data'")
			}
			data = item.Value
			dataSet = true
		case "usedforsecurity":
			// FIPS policy is not enforced by the Go implementation.
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"new() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if nameObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() missing required argument 'name' (pos 1)")
	}
	name, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"new() argument 'name' must be str, not %s", nameObj.Type().Name)
	}
	alg := LookupAlg(string(name))
	if alg == nil {
		// SMOKE-FIX: _hashlib.new("nope") raised a plain ValueError instead
		// of UnsupportedDigestmodError measured on python3.15; raise the
		// module exception (covered by hashlib_probe.py "new unknown").
		return nil, unsupportedAlgError(string(name))
	}
	typ := hashType
	if alg.NewXOF != nil {
		typ = hashXOFType
	}
	h := NewHash(typ, alg)
	bytesData, err := BytesLikeHash(data)
	if err != nil {
		return nil, err
	}
	if h.xof != nil {
		_, _ = h.xof.Write(bytesData)
	} else {
		_, _ = h.core.Write(bytesData)
	}
	return h, nil
}

// getFipsModeFunc implements _hashlib.get_fips_mode(), returning 0 because
// the Go implementation is not backed by an OpenSSL FIPS provider.
func getFipsModeFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get_fips_mode() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_fips_mode() takes no arguments (%d given)", len(args))
	}
	return pytypes.Int(0), nil
}

// isString reports whether obj is a Python str.
func isString(obj pytypes.Object) bool {
	_, ok := obj.(pytypes.String)
	return ok
}

// compareBytes extracts bytes-like data for compare_digest; ok is false for a
// non-buffer operand.
func compareBytes(obj pytypes.Object) ([]byte, bool) {
	switch v := obj.(type) {
	case pytypes.String:
		return []byte(v), true
	case pytypes.Bytes:
		return []byte(v), true
	case *pytypes.ByteArray:
		return v.SreBuffer(), true
	case *pytypes.MemoryView:
		b, err := v.M__bytes__()
		if err != nil {
			return nil, false
		}
		return []byte(b.(pytypes.Bytes)), true
	}
	return nil, false
}

// compareDigestFunc implements _hashlib.compare_digest(a, b).
func compareDigestFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_hashlib.compare_digest() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compare_digest expected 2 arguments, got %d", len(args))
	}
	aStr := isString(args[0])
	bStr := isString(args[1])
	if aStr != bStr {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"a bytes-like object is required, not 'str'")
	}
	a, ok := compareBytes(args[0])
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unsupported operand types(s) or combination of types: '%s' and '%s'",
			args[0].Type().Name, args[1].Type().Name)
	}
	b, ok := compareBytes(args[1])
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unsupported operand types(s) or combination of types: '%s' and '%s'",
			args[0].Type().Name, args[1].Type().Name)
	}
	if len(a) != len(b) {
		return pytypes.False, nil
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return pytypes.NewBool(diff == 0), nil
}

// digestNameOfMethod returns the algorithm name of an openssl_* method, or ""
// for any other callable.
func digestNameOfMethod(obj pytypes.Object) string {
	m, ok := obj.(*pytypes.Method)
	if !ok || !strings.HasPrefix(m.Name, "openssl_") {
		return ""
	}
	return strings.TrimPrefix(m.Name, "openssl_")
}
