// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the shared HMAC hash object.

package hashlib

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestHMACObject checks creation, update, digest, hexdigest, copy and the
// read-only attributes.
func TestHMACObject(t *testing.T) {
	h, err := NewHMAC(hashHMACType, LookupAlg("sha256"), []byte("key"), []byte("msg"), true)
	if err != nil {
		t.Fatalf("NewHMAC: %v", err)
	}
	want := "2d93cbc1be167bcb1637a4a23cbff01a7878f0c50ee833954ea5221bb1b8c628"
	if got, err := testMethod(t, h, "hexdigest"); err != nil || got != pytypes.Object(pytypes.String(want)) {
		t.Errorf("hexdigest = %v, %v", got, err)
	}
	if got, err := testMethod(t, h, "digest"); err != nil || hex.EncodeToString([]byte(got.(pytypes.Bytes))) != want {
		t.Errorf("digest = %v, %v", got, err)
	}
	if got, err := testMethod(t, h, "update", pytypes.Bytes("x")); err != nil || got != pytypes.Object(pytypes.None) {
		t.Errorf("update = %v, %v", got, err)
	}
	copied, err := testMethod(t, h, "copy")
	if err != nil {
		t.Fatalf("copy: %v", err)
	}
	if got, err := testMethod(t, copied, "update", pytypes.Bytes("y")); err != nil || got != pytypes.Object(pytypes.None) {
		t.Errorf("copy update = %v, %v", got, err)
	}
	if got, _ := testMethod(t, h, "hexdigest"); got == pytypes.Object(pytypes.String(want)) {
		t.Error("original hexdigest unchanged after copy update")
	}
	if h.alg.Name != "sha256" {
		t.Errorf("HMAC alg = %q, want sha256 display name", h.alg.Name)
	}
	if h.Type() != hashHMACType {
		t.Errorf("Type = %v", h.Type())
	}
	rep, _ := h.M__repr__()
	if !strings.HasPrefix(string(rep.(pytypes.String)), "<sha256 HMAC object @") {
		t.Errorf("repr = %v", rep)
	}
	if got, err := pytypes.GetAttrString(h, "name"); err != nil || got != pytypes.Object(pytypes.String("hmac-sha256")) {
		t.Errorf("name attr = %v, %v", got, err)
	}
	if got, err := pytypes.GetAttrString(h, "block_size"); err != nil || got != pytypes.Object(pytypes.Int(64)) {
		t.Errorf("block_size = %v, %v", got, err)
	}
	if got, err := pytypes.GetAttrString(h, "digest_size"); err != nil || got != pytypes.Object(pytypes.Int(32)) {
		t.Errorf("digest_size = %v, %v", got, err)
	}
	if _, err := pytypes.SetAttrString(h, "name", pytypes.String("x")); err == nil ||
		!strings.Contains(testErrorText(t, err), "is not writable") {
		t.Errorf("set name = %v", err)
	}
	if _, err := NewHMAC(hashHMACType, LookupAlg("shake_128"), []byte("k"), nil, false); err == nil ||
		!strings.Contains(testErrorText(t, err), "unsupported hash algorithm") {
		t.Errorf("NewHMAC(shake) = %v", err)
	}
}

// TestHMACUpdateErrors checks the update argument errors.
func TestHMACUpdateErrors(t *testing.T) {
	h, err := NewHMAC(hashHMACType, LookupAlg("sha256"), []byte("k"), nil, false)
	if err != nil {
		t.Fatalf("NewHMAC: %v", err)
	}
	if got, err := pytypes.Call(mustAttr(t, h, "update"), nil, kw("msg", pytypes.Bytes("x"))); err != nil {
		t.Errorf("update(msg=) = %v, %v", got, err)
	}
	if _, err := testMethod(t, h, "update"); err == nil ||
		!strings.Contains(testErrorText(t, err), "missing required argument 'msg' (pos 1)") {
		t.Errorf("update() = %v", err)
	}
	if _, err := testMethod(t, h, "update", pytypes.Bytes("a"), pytypes.Bytes("b")); err == nil ||
		!strings.Contains(testErrorText(t, err), "takes at most 1 argument (2 given)") {
		t.Errorf("update two = %v", err)
	}
	if _, err := pytypes.Call(mustAttr(t, h, "update"), nil, kw("x", pytypes.Bytes("a"))); err == nil ||
		!strings.Contains(testErrorText(t, err), "unexpected keyword argument 'x'") {
		t.Errorf("update bad kw = %v", err)
	}
	if _, err := pytypes.Call(mustAttr(t, h, "update"), pytypes.Tuple{pytypes.Bytes("a")},
		kw("msg", pytypes.Bytes("b"))); err == nil ||
		!strings.Contains(testErrorText(t, err), "multiple values for argument 'msg'") {
		t.Errorf("update duplicate = %v", err)
	}
	if _, err := testMethod(t, h, "update", pytypes.String("x")); err == nil ||
		testErrorText(t, err) != "Strings must be encoded before hashing" {
		t.Errorf("update str = %v", err)
	}
	if _, err := testMethod(t, h, "digest", pytypes.Int(1)); err == nil ||
		!strings.Contains(testErrorText(t, err), "HMAC.digest() takes no arguments (1 given)") {
		t.Errorf("digest arg = %v", err)
	}
	if _, err := testMethod(t, h, "copy", pytypes.Int(1)); err == nil ||
		testErrorText(t, err) != "copy() takes no arguments" {
		t.Errorf("copy arg = %v", err)
	}
}

// TestHMACDigestAndLongKey checks the one-shot digest and the long-key path.
func TestHMACDigestAndLongKey(t *testing.T) {
	sum, err := HMACDigest(LookupAlg("sha256"), []byte("key"), []byte("msg"))
	if err != nil || hex.EncodeToString(sum) != "2d93cbc1be167bcb1637a4a23cbff01a7878f0c50ee833954ea5221bb1b8c628" {
		t.Errorf("HMACDigest = %s, %v", hex.EncodeToString(sum), err)
	}
	longKey := make([]byte, 200)
	for i := range longKey {
		longKey[i] = 'k'
	}
	sum, err = HMACDigest(LookupAlg("sha512"), longKey, []byte("msg"))
	if err != nil || hex.EncodeToString(sum) !=
		"b5245971beb52a5a986812c4666a05c735bf5bb7aba32eae2192adad605df4112d6c285d1c46cf81ccb7ab8c2c3b7b3c6793216909b5add05223ed21f24cdb1e" {
		t.Errorf("HMACDigest long key = %s, %v", hex.EncodeToString(sum), err)
	}
}

// TestNewHMACType checks that the HMAC type refuses direct instantiation.
func TestNewHMACType(t *testing.T) {
	typ := NewHMACType("HMAC", "_testhmac", "")
	if err := typ.Ready(); err != nil {
		t.Fatalf("Ready: %v", err)
	}
	if _, err := typ.New(typ, nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(testErrorText(t, err), "cannot create '_testhmac.HMAC' instances") {
		t.Errorf("New = %v", err)
	}
}

// mustAttr returns a bound attribute of obj, failing on error.
func mustAttr(t *testing.T, obj pytypes.Object, name string) pytypes.Object {
	t.Helper()
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("get %s: %v", name, err)
	}
	return attr
}
