// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _hashlib module functions and argument validation.

package hashlib

import (
	"encoding/hex"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestHashlibModuleGlobals checks the registered module and its tables.
func TestHashlibModuleGlobals(t *testing.T) {
	if pytypes.GetModuleImpl("_hashlib") == nil {
		t.Fatal("_hashlib not registered")
	}
	if !strings.HasPrefix(strings.TrimSpace(unsupportedDigestmodType.Name), "UnsupportedDigestmod") {
		t.Errorf("unsupported type name = %q", unsupportedDigestmodType.Name)
	}
	if _, err := hashType.New(hashType, nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(testErrorText(t, err), "cannot create '_hashlib.HASH' instances") {
		t.Errorf("HASH New = %v", err)
	}
	if _, err := hashXOFType.New(hashXOFType, nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(testErrorText(t, err), "cannot create '_hashlib.HASHXOF' instances") {
		t.Errorf("HASHXOF New = %v", err)
	}
	if got, err := pytypes.GetAttrString(hashType, "__module__"); err == nil && got != pytypes.Object(pytypes.String("_hashlib")) {
		t.Errorf("HASH __module__ = %v", got)
	}
	if _, ok := hashGlobals.Get("_constructors"); !ok {
		t.Error("_constructors missing from globals")
	}
	if got, ok := hashGlobals.Get("openssl_md_meth_names"); !ok || got.Type().Name != "frozenset" {
		t.Errorf("openssl_md_meth_names = %v", got)
	}
	if got, ok := hashGlobals.Get("_GIL_MINSIZE"); !ok || got != pytypes.Object(pytypes.Int(2048)) {
		t.Errorf("_GIL_MINSIZE = %v", got)
	}
}

// TestOpensslConstructors checks openssl_<alg> argument handling and results.
func TestOpensslConstructors(t *testing.T) {
	funcs := map[string]string{
		"md5": "900150983cd24fb0d6963f7d28e17f72", "sha1": "a9993e364706816aba3e25717850c26c9cd0d89d",
		"sha224":   "23097d223405d8228642a477bda255b32aadbce4bda0b3f7e36c9da7",
		"sha256":   "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		"sha384":   "cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7",
		"sha512":   "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f",
		"sha3_224": "e642824c3f8cf24ad09234ee7d3c766fc9a3a5168d0c94ad73b46fdf",
		"sha3_256": "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532",
		"sha3_384": "ec01498288516fc926459f58e2c6ad8df9b473cb0fc08c2596da7cf0e49be4b298d88cea927ac7f539f1edf228376d25",
		"sha3_512": "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0",
	}
	for name, want := range funcs {
		alg := LookupAlg(name)
		out, err := opensslConstructor(name, alg, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
		if err != nil {
			t.Errorf("openssl_%s: %v", name, err)
			continue
		}
		if got := hashHex(t, out, nil); got != want {
			t.Errorf("openssl_%s(abc) = %s, want %s", name, got, want)
		}
	}
	for _, name := range []string{"shake_128", "shake_256"} {
		alg := LookupAlg(name)
		out, err := opensslConstructor(name, alg, nil, kw("data", pytypes.Bytes("abc")))
		if err != nil {
			t.Errorf("openssl_%s: %v", name, err)
			continue
		}
		h := out.(*Hash)
		if h.Type() != hashXOFType {
			t.Errorf("openssl_%s type = %v, want HASHXOF", name, h.Type())
		}
		if got, err := testMethod(t, out, "hexdigest", pytypes.Int(2)); err != nil || got != pytypes.Object(pytypes.String("5881")) && name == "shake_128" {
			t.Errorf("openssl_%s hexdigest = %v, %v", name, got, err)
		}
	}
	if out, err := opensslConstructor("md5", LookupAlg("md5"), nil, kw("usedforsecurity", pytypes.False)); err != nil || out == nil {
		t.Errorf("usedforsecurity = %v, %v", out, err)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b")}, pytypes.NewStringDict(), "takes at most 1 positional argument (2 given)"},
		{pytypes.Tuple{pytypes.Bytes("a")}, kw("data", pytypes.Bytes("b")), "multiple values for argument 'data'"},
		{pytypes.Tuple{}, kw("foo", pytypes.Int(1)), "unexpected keyword argument 'foo'"},
		{pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
	}
	for _, tc := range errCases {
		_, err := opensslConstructor("md5", LookupAlg("md5"), tc.args, tc.kw)
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("opensslConstructor(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
}

// TestNewFunc checks _hashlib.new argument handling and algorithms.
func TestNewFunc(t *testing.T) {
	out, err := newFunc(nil, pytypes.Tuple{pytypes.String("SHA256"), pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	if got := hashHex(t, out, nil); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("new sha256 = %s", got)
	}
	if out, err := newFunc(nil, nil, kw("name", pytypes.String("md5"))); err != nil || out.(*Hash).Name() != "md5" {
		t.Errorf("new name kw = %v, %v", out, err)
	}
	if out, err := newFunc(nil, pytypes.Tuple{pytypes.String("shake_128")}, pytypes.NewStringDict()); err != nil || out.(*Hash).Type() != hashXOFType {
		t.Errorf("new shake_128 = %v, %v", out, err)
	}
	if out, err := newFunc(nil, pytypes.Tuple{pytypes.String("sha3-256"), pytypes.Bytes("abc")}, pytypes.NewStringDict()); err != nil {
		t.Errorf("new alias = %v", err)
	} else if got := hashHex(t, out, nil); got != "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532" {
		t.Errorf("new sha3-256 = %s", got)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{}, pytypes.NewStringDict(), "missing required argument 'name' (pos 1)"},
		{pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict(), "argument 'name' must be str, not int"},
		{pytypes.Tuple{pytypes.String("nope")}, pytypes.NewStringDict(), "unsupported hash algorithm nope"},
		{pytypes.Tuple{pytypes.String("sha256")}, kw("foo", pytypes.Int(1)), "unexpected keyword argument 'foo'"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.String("abc")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b"), pytypes.Bytes("c")}, pytypes.NewStringDict(), "takes at most 2 positional arguments (3 given)"},
		{pytypes.Tuple{pytypes.String("md5")}, kw("name", pytypes.String("md5")), "multiple values for argument 'name'"},
		{pytypes.Tuple{pytypes.String("md5"), pytypes.Bytes("x")}, kw("data", pytypes.Bytes("y")), "multiple values for argument 'data'"},
	}
	for _, tc := range errCases {
		_, err := newFunc(nil, tc.args, tc.kw)
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("new(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
	if _, err := newFunc(nil, pytypes.Tuple{pytypes.String("nope")}, pytypes.NewStringDict()); !pytypes.IsException(unsupportedDigestmodType, err) {
		t.Errorf("new unknown error type = %v", err)
	}
}

// TestFipsAndCompareDigest checks get_fips_mode and compare_digest.
func TestFipsAndCompareDigest(t *testing.T) {
	if out, err := getFipsModeFunc(nil, nil, pytypes.NewStringDict()); err != nil || out != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("get_fips_mode = %v, %v", out, err)
	}
	if _, err := getFipsModeFunc(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("get_fips_mode arg accepted")
	}
	if _, err := getFipsModeFunc(nil, nil, kw("x", pytypes.Int(1))); err == nil {
		t.Error("get_fips_mode kw accepted")
	}
	mv, err := pytypes.Call(pytypes.MemoryViewType, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict())
	if err == nil {
		t.Errorf("memoryview(str) accepted: %v", mv)
	}
	mv, err = pytypes.Call(pytypes.MemoryViewType, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("memoryview: %v", err)
	}
	baObj, err := pytypes.ByteArrayNew(pytypes.ByteArrayType, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("bytearray: %v", err)
	}
	okCases := []struct {
		a, b pytypes.Object
		want pytypes.Object
	}{
		{pytypes.Bytes("a"), pytypes.Bytes("a"), pytypes.True},
		{pytypes.Bytes("a"), pytypes.Bytes("b"), pytypes.False},
		{pytypes.String("a"), pytypes.String("a"), pytypes.True},
		{pytypes.Bytes("aa"), pytypes.Bytes("a"), pytypes.False},
		{mv, pytypes.Bytes("a"), pytypes.True},
		{baObj, pytypes.Bytes("a"), pytypes.True},
	}
	for _, tc := range okCases {
		out, err := compareDigestFunc(nil, pytypes.Tuple{tc.a, tc.b}, pytypes.NewStringDict())
		if err != nil || out != tc.want {
			t.Errorf("compare_digest(%v,%v) = %v, %v", tc.a, tc.b, out, err)
		}
	}
	for _, tc := range []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDict(), "expected 2 arguments, got 1"},
		{pytypes.Tuple{pytypes.String("a"), pytypes.Bytes("a")}, pytypes.NewStringDict(), "a bytes-like object is required, not 'str'"},
		{pytypes.Tuple{pytypes.Int(1), pytypes.Int(1)}, pytypes.NewStringDict(), "unsupported operand types(s) or combination of types: 'int' and 'int'"},
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Int(1)}, pytypes.NewStringDict(), "unsupported operand types(s)"},
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("a")}, kw("a", pytypes.Bytes("a")), "takes no keyword arguments"},
	} {
		_, err := compareDigestFunc(nil, tc.args, tc.kw)
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("compare_digest(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
}

// TestResolveDigestmodAndNames checks digestmod resolution and method naming.
func TestResolveDigestmodAndNames(t *testing.T) {
	alg, err := resolveDigestmod(pytypes.String("SHA256"))
	if err != nil || alg.Name != "sha256" {
		t.Errorf("resolveDigestmod(str) = %v, %v", alg, err)
	}
	if _, err := resolveDigestmod(pytypes.String("nope")); err == nil {
		t.Error("resolveDigestmod(unknown) accepted")
	}
	if _, err := resolveDigestmod(pytypes.String("shake_128")); err == nil {
		t.Error("resolveDigestmod(shake) accepted")
	}
	method := getGlobal(t, "openssl_sha256")
	alg, err = resolveDigestmod(method)
	if err != nil || alg.Name != "sha256" {
		t.Errorf("resolveDigestmod(openssl_sha256) = %v, %v", alg, err)
	}
	if _, err := resolveDigestmod(pytypes.Int(1)); err == nil {
		t.Error("resolveDigestmod(int) accepted")
	}
	if digestNameOfMethod(pytypes.Int(1)) != "" {
		t.Error("digestNameOfMethod(int) not empty")
	}
	other := pytypes.MustNewMethod("other", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.None, nil
	}, 0, "")
	if digestNameOfMethod(other) != "" {
		t.Error("digestNameOfMethod(other) not empty")
	}
	if err := unsupportedAlgError("x"); !pytypes.IsException(unsupportedDigestmodType, err) {
		t.Errorf("unsupportedAlgError type = %v", err)
	}
}

// TestHmacModuleFuncs checks hmac_new and hmac_digest.
func TestHmacModuleFuncs(t *testing.T) {
	out, err := hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg"), pytypes.String("sha256")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("hmac_new: %v", err)
	}
	if got, _ := pytypes.GetAttrString(out, "name"); got != pytypes.Object(pytypes.String("hmac-sha256")) {
		t.Errorf("hmac_new name = %v", got)
	}
	if got, err := testMethod(t, out, "hexdigest"); err != nil || got != pytypes.Object(pytypes.String("2d93cbc1be167bcb1637a4a23cbff01a7878f0c50ee833954ea5221bb1b8c628")) {
		t.Errorf("hmac_new hexdigest = %v, %v", got, err)
	}
	method := getGlobal(t, "openssl_sha256")
	if out, err := hmacNewFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("key")},
		pytypes.DictItem{Key: "digestmod", Value: method})); err != nil || out == nil {
		t.Errorf("hmac_new method digestmod = %v, %v", out, err)
	}
	if out, err := hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("key")}, kw("digestmod", pytypes.String("sha256"))); err != nil || out == nil {
		t.Errorf("hmac_new default msg = %v, %v", out, err)
	}
	digestNew, err := hmacDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg"), pytypes.String("sha256")}, pytypes.NewStringDict())
	if err != nil || hex.EncodeToString([]byte(digestNew.(pytypes.Bytes))) != "2d93cbc1be167bcb1637a4a23cbff01a7878f0c50ee833954ea5221bb1b8c628" {
		t.Errorf("hmac_digest = %v, %v", digestNew, err)
	}
	if out, err := hmacDigestFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("key")},
		pytypes.DictItem{Key: "msg", Value: pytypes.Bytes("msg")},
		pytypes.DictItem{Key: "digest", Value: pytypes.String("sha256")})); err != nil || out == nil {
		t.Errorf("hmac_digest kwargs = %v, %v", out, err)
	}
	// Keyword aliases and error paths.
	_, err = hmacNewFunc(nil, nil, kw("digestmod", pytypes.String("sha256")))
	if err == nil || !strings.Contains(testErrorText(t, err), "missing required argument 'key'") {
		t.Errorf("hmac_new missing key = %v", err)
	}
	_, err = hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg")}, pytypes.NewStringDict())
	if err == nil || testErrorText(t, err) != "Missing required parameter 'digestmod'." {
		t.Errorf("hmac_new missing mod = %v", err)
	}
	_, err = hmacNewFunc(nil, pytypes.Tuple{pytypes.String("key"), pytypes.Bytes("msg"), pytypes.String("sha256")}, pytypes.NewStringDict())
	if err == nil || !strings.Contains(testErrorText(t, err), "a bytes-like object is required") {
		t.Errorf("hmac_new key str = %v", err)
	}
	_, err = hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Int(1), pytypes.String("sha256")}, pytypes.NewStringDict())
	if err == nil || !strings.Contains(testErrorText(t, err), "object supporting the buffer API required") {
		t.Errorf("hmac_new msg int = %v", err)
	}
	_, err = hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b"), pytypes.String("sha256"), pytypes.Int(1)}, pytypes.NewStringDict())
	if err == nil || !strings.Contains(testErrorText(t, err), "takes at most 3 arguments") {
		t.Errorf("hmac_new extra = %v", err)
	}
	_, err = hmacNewFunc(nil, nil, kw("foo", pytypes.Int(1)))
	if err == nil || !strings.Contains(testErrorText(t, err), "unexpected keyword argument") {
		t.Errorf("hmac_new bad kw = %v", err)
	}
	_, err = hmacNewFunc(nil, pytypes.Tuple{pytypes.Bytes("k"), pytypes.Bytes("m"), pytypes.String("nope")}, pytypes.NewStringDict())
	if err == nil || !pytypes.IsException(unsupportedDigestmodType, err) {
		t.Errorf("hmac_new unknown = %v", err)
	}
	_, err = hmacDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg")}, pytypes.NewStringDict())
	if err == nil || !strings.Contains(testErrorText(t, err), "missing required argument 'digest' (pos 3)") {
		t.Errorf("hmac_digest missing mod = %v", err)
	}
	_, err = hmacDigestFunc(nil, nil, kw("digest", pytypes.String("sha256")))
	if err == nil || !strings.Contains(testErrorText(t, err), "missing required argument 'key'") {
		t.Errorf("hmac_digest missing key = %v", err)
	}
	_, err = hmacDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("k")}, kw("digest", pytypes.String("sha256")))
	if err == nil || !strings.Contains(testErrorText(t, err), "missing required argument 'msg'") {
		t.Errorf("hmac_digest missing msg = %v", err)
	}
	_, err = hmacDigestFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("k")},
		pytypes.DictItem{Key: "msg", Value: pytypes.Bytes("m")},
		pytypes.DictItem{Key: "digestmod", Value: pytypes.String("sha256")}))
	if err == nil || !strings.Contains(testErrorText(t, err), "unexpected keyword argument") {
		t.Errorf("hmac_digest bad kw = %v", err)
	}
}

// TestPBKDF2Func checks pbkdf2_hmac argument handling and vectors.
func TestPBKDF2Func(t *testing.T) {
	out, err := pbkdf2HMACFunc(nil, pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("password"), pytypes.Bytes("salt"), pytypes.Int(1), pytypes.Int(16)}, pytypes.NewStringDict())
	if err != nil || hex.EncodeToString([]byte(out.(pytypes.Bytes))) != "120fb6cffcf8b32c43e7225256c4f837" {
		t.Errorf("pbkdf2 = %v, %v", out, err)
	}
	out, err = pbkdf2HMACFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "hash_name", Value: pytypes.String("sha256")},
		pytypes.DictItem{Key: "password", Value: pytypes.Bytes("pw")},
		pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("salt")},
		pytypes.DictItem{Key: "iterations", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "dklen", Value: pytypes.None}))
	if err != nil || out == nil {
		t.Errorf("pbkdf2 kwargs = %v, %v", out, err)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{}, pytypes.NewStringDict(), "missing required argument 'hash_name' (pos 1)"},
		{pytypes.Tuple{pytypes.String("sha256")}, pytypes.NewStringDict(), "missing required argument 'password' (pos 2)"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p")}, pytypes.NewStringDict(), "missing required argument 'salt' (pos 3)"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s")}, pytypes.NewStringDict(), "missing required argument 'iterations' (pos 4)"},
		{pytypes.Tuple{pytypes.Int(1), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1)}, pytypes.NewStringDict(), "argument 'hash_name' must be str, not int"},
		{pytypes.Tuple{pytypes.String("nope"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1)}, pytypes.NewStringDict(), "unsupported hash algorithm nope"},
		{pytypes.Tuple{pytypes.String("shake_128"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1)}, pytypes.NewStringDict(), "unsupported hash algorithm shake_128"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.String("p"), pytypes.Bytes("s"), pytypes.Int(1)}, pytypes.NewStringDict(), "a bytes-like object is required"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(0)}, pytypes.NewStringDict(), "iteration value must be greater than 0."},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(int64(math.MaxInt32) + 1)}, pytypes.NewStringDict(), "iteration value is too great."},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1), pytypes.Int(0)}, pytypes.NewStringDict(), "key length must be greater than 0."},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1), pytypes.Int(int64(math.MaxInt32) + 1)}, pytypes.NewStringDict(), "key length is too great."},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1)}, kw("x", pytypes.Int(1)), "unexpected keyword argument 'x'"},
		{pytypes.Tuple{pytypes.String("sha256"), pytypes.Bytes("p"), pytypes.Bytes("s"), pytypes.Int(1), pytypes.Int(2), pytypes.Int(3)}, pytypes.NewStringDict(), "takes at most 5 positional arguments"},
		{pytypes.Tuple{pytypes.String("sha256")}, kw("hash_name", pytypes.String("md5")), "multiple values for argument 'hash_name'"},
	}
	for _, tc := range errCases {
		_, err := pbkdf2HMACFunc(nil, tc.args, tc.kw)
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("pbkdf2(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
}

// TestScryptFunc checks scrypt argument validation and vectors.
func TestScryptFunc(t *testing.T) {
	args := pytypes.Tuple{pytypes.Bytes("password")}
	kwargs := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("")},
		pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "p", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "dklen", Value: pytypes.Int(16)},
	)
	out, err := scryptFunc(nil, args, kwargs)
	if err != nil || hex.EncodeToString([]byte(out.(pytypes.Bytes))) != "7182d9be80a0294c8e594e789a33dc95" {
		t.Errorf("scrypt = %v, %v", out, err)
	}
	if out, err := scryptFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "password", Value: pytypes.Bytes("password")},
		pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("")},
		pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "p", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "dklen", Value: pytypes.Int(16)},
	)); err != nil || out == nil {
		t.Errorf("scrypt all kwargs = %v, %v", out, err)
	}
	errCases := []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{}, pytypes.NewStringDict(), "missing required argument 'password' (pos 1)"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDict(), "missing required argument 'salt' (pos 2)"},
		{pytypes.Tuple{pytypes.Bytes("p")}, kw("salt", pytypes.Bytes("s")), "missing required argument 'n' (pos 3)"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)}), "missing required argument 'r' (pos 4)"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)}), "missing required argument 'p' (pos 5)"},
		{pytypes.Tuple{pytypes.Bytes("p"), pytypes.Bytes("s")}, pytypes.NewStringDict(), "takes at most 1 positional argument (2 given)"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "password", Value: pytypes.Bytes("p")},
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)}), "multiple values for argument 'password'"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "bad", Value: pytypes.Int(1)}), "unexpected keyword argument 'bad'"},
		{pytypes.Tuple{pytypes.String("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)}), "a bytes-like object is required"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)}), "n must be a power of 2"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(3)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)}), "n must be a power of 2"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(0)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)}), "invalid parameter combination"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "maxmem", Value: pytypes.Int(-1)}), "maxmem must be positive"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(2)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(1)},
			pytypes.DictItem{Key: "dklen", Value: pytypes.Int(0)}), "dklen must be at least 1"},
		{pytypes.Tuple{pytypes.Bytes("p")}, pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("s")},
			pytypes.DictItem{Key: "n", Value: pytypes.Int(1024)},
			pytypes.DictItem{Key: "r", Value: pytypes.Int(8)},
			pytypes.DictItem{Key: "p", Value: pytypes.Int(16)},
			pytypes.DictItem{Key: "maxmem", Value: pytypes.Int(32)},
			pytypes.DictItem{Key: "dklen", Value: pytypes.Int(16)}), "memory limit exceeded"},
	}
	for _, tc := range errCases {
		_, err := scryptFunc(nil, tc.args, tc.kw)
		if err == nil || !strings.Contains(testErrorText(t, err), tc.want) {
			t.Errorf("scrypt(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
	if _, _, _, _, _, err := scryptArgs(pytypes.Int(-1), pytypes.Int(1), pytypes.Int(1), pytypes.Int(0), pytypes.Int(64)); err == nil {
		t.Error("scryptArgs negative accepted")
	}
	huge := (*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))
	if _, _, _, _, _, err := scryptArgs(huge, pytypes.Int(1), pytypes.Int(1), pytypes.Int(0), pytypes.Int(64)); err == nil {
		t.Error("scryptArgs huge accepted")
	}
	if _, _, _, _, _, err := scryptArgs(pytypes.Int(2), pytypes.Int(1), pytypes.Int(1), pytypes.String("x"), pytypes.Int(64)); err == nil {
		t.Error("scryptArgs bad maxmem accepted")
	}
	if _, _, _, _, _, err := scryptArgs(pytypes.Int(2), pytypes.Int(1), pytypes.Int(1), pytypes.Int(0), pytypes.String("x")); err == nil {
		t.Error("scryptArgs bad dklen accepted")
	}
	if n, err := signedLongArg(pytypes.Int(4)); err != nil || n != 4 {
		t.Errorf("signedLongArg = %d, %v", n, err)
	}
}
