// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _hmac module wrappers.

package hmac

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// kw builds a one-entry keyword dict.
func kw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// TestHMACNewAndCompute checks new, the compute_* functions and their errors.
func TestHMACNewAndCompute(t *testing.T) {
	if pytypes.GetModuleImpl("_hmac") == nil {
		t.Fatal("_hmac not registered")
	}
	obj, err := newFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg"), pytypes.String("sha256")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	attr, _ := pytypes.GetAttrString(obj, "hexdigest")
	out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
	if err != nil || out != pytypes.Object(pytypes.String("2d93cbc1be167bcb1637a4a23cbff01a7878f0c50ee833954ea5221bb1b8c628")) {
		t.Errorf("hexdigest = %v, %v", out, err)
	}
	if obj, err := newFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("key")},
		pytypes.DictItem{Key: "msg", Value: pytypes.None},
		pytypes.DictItem{Key: "digestmod", Value: pytypes.String("SHA256")})); err != nil || obj == nil {
		t.Errorf("new kwargs = %v, %v", obj, err)
	}
	for _, tc := range []struct {
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{pytypes.Tuple{}, pytypes.NewStringDict(), "missing required argument 'key' (pos 1)"},
		{pytypes.Tuple{pytypes.Bytes("k"), pytypes.Bytes("m")}, pytypes.NewStringDict(), "missing 1 required argument 'digestmod'"},
		{pytypes.Tuple{pytypes.Bytes("k"), pytypes.Bytes("m"), pytypes.String("nope")}, pytypes.NewStringDict(), "unsupported hash algorithm nope"},
		{pytypes.Tuple{pytypes.Bytes("k"), pytypes.Bytes("m"), pytypes.String("blake2b")}, pytypes.NewStringDict(), "invalid HACL* algorithm"},
		{pytypes.Tuple{pytypes.String("k"), pytypes.Bytes("m"), pytypes.String("sha256")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
		{pytypes.Tuple{pytypes.Bytes("k"), pytypes.String("m"), pytypes.String("sha256")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b"), pytypes.String("sha256"), pytypes.Int(1)}, pytypes.NewStringDict(), "takes at most 3 arguments"},
		{pytypes.Tuple{pytypes.Bytes("a")}, kw("key", pytypes.Bytes("b")), "multiple values for argument 'key'"},
		{pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b")}, kw("msg", pytypes.Bytes("c")), "multiple values for argument 'msg'"},
		{pytypes.Tuple{}, kw("foo", pytypes.Int(1)), "unexpected keyword argument 'foo'"},
	} {
		_, err := newFunc(nil, tc.args, tc.kw)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("new(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
	for _, name := range computeNames {
		out, err := computeFixedFunc(name, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg")}, pytypes.NewStringDict())
		if err != nil || out == nil {
			t.Errorf("compute_%s = %v, %v", name, out, err)
		}
	}
	if _, err := computeFixedFunc("sha256", pytypes.Tuple{pytypes.Bytes("key")}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "expected 2 arguments, got 1") {
		t.Errorf("compute arity = %v", err)
	}
	if _, err := computeFixedFunc("sha256", nil, kw("key", pytypes.Bytes("k"))); err == nil ||
		!strings.Contains(err.Error(), "takes no keyword arguments") {
		t.Errorf("compute kw = %v", err)
	}
	if out, err := computeDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("key"), pytypes.Bytes("msg"), pytypes.String("sha256")}, pytypes.NewStringDict()); err != nil || out == nil {
		t.Errorf("compute_digest = %v, %v", out, err)
	}
	if out, err := computeDigestFunc(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("key")},
		pytypes.DictItem{Key: "msg", Value: pytypes.Bytes("msg")},
		pytypes.DictItem{Key: "digest", Value: pytypes.String("sha256")})); err != nil || out == nil {
		t.Errorf("compute_digest kwargs = %v, %v", out, err)
	}
	if _, err := computeDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("k"), pytypes.Bytes("m")}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "missing required argument 'digest' (pos 3)") {
		t.Errorf("compute_digest missing = %v", err)
	}
	if _, err := computeDigestFunc(nil, nil, kw("digest", pytypes.String("md5"))); err == nil ||
		!strings.Contains(err.Error(), "missing required argument 'key'") {
		t.Errorf("compute_digest missing key = %v", err)
	}
	if _, err := computeDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("k")}, kw("digest", pytypes.String("md5"))); err == nil ||
		!strings.Contains(err.Error(), "missing required argument 'msg'") {
		t.Errorf("compute_digest missing msg = %v", err)
	}
	if _, err := computeDigestFunc(nil, nil, kw("foo", pytypes.Int(1))); err == nil ||
		!strings.Contains(err.Error(), "unexpected keyword argument") {
		t.Errorf("compute_digest bad kw = %v", err)
	}
	if _, err := computeDigestFunc(nil, pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b"), pytypes.String("sha256"), pytypes.Int(1)}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "takes at most 3 arguments") {
		t.Errorf("compute_digest too many = %v", err)
	}
	if alg, err := resolveHACLAlg("SHA256", true); err != nil || alg.Name != "sha256" {
		t.Errorf("resolveHACLAlg = %v, %v", alg, err)
	}
	if _, err := resolveHACLAlg("nope", true); err == nil {
		t.Error("resolveHACLAlg unknown accepted")
	}
	if got := digestNameText(pytypes.Int(1)); got != "1" {
		t.Errorf("digestNameText(int) = %q", got)
	}
	if got := digestNameText(pytypes.String("sha256")); got != "sha256" {
		t.Errorf("digestNameText(str) = %q", got)
	}
}
