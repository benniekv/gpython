// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _blake2 module constructors and validation.

package blake2

import (
	"math"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// kw builds a one-entry keyword dict.
func kw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// callHex calls the blake2 type constructor and returns the hexdigest.
func callHex(t *testing.T, typ *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) string {
	t.Helper()
	obj, err := typ.New(typ, args, kwargs)
	if err != nil {
		t.Fatalf("constructor failed: %v", err)
	}
	attr, err := pytypes.GetAttrString(obj, "hexdigest")
	if err != nil {
		t.Fatalf("hexdigest attr: %v", err)
	}
	out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("hexdigest failed: %v", err)
	}
	return string(out.(pytypes.String))
}

// TestBlake2Constructors checks the defaults, parameters and the error paths.
func TestBlake2Constructors(t *testing.T) {
	if pytypes.GetModuleImpl("_blake2") == nil {
		t.Fatal("_blake2 not registered")
	}
	if got := callHex(t, blake2bType, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict()); got !=
		"ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923" {
		t.Errorf("blake2b(abc) = %s", got)
	}
	if got := callHex(t, blake2sType, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict()); got !=
		"508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982" {
		t.Errorf("blake2s(abc) = %s", got)
	}
	params := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "digest_size", Value: pytypes.Int(16)},
		pytypes.DictItem{Key: "key", Value: pytypes.Bytes("key")},
		pytypes.DictItem{Key: "salt", Value: pytypes.Bytes("salt")},
		pytypes.DictItem{Key: "person", Value: pytypes.Bytes("person")},
		pytypes.DictItem{Key: "fanout", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "depth", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "leaf_size", Value: pytypes.Int(10)},
		pytypes.DictItem{Key: "node_offset", Value: pytypes.Int(5)},
		pytypes.DictItem{Key: "node_depth", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "inner_size", Value: pytypes.Int(8)},
		pytypes.DictItem{Key: "last_node", Value: pytypes.True},
		pytypes.DictItem{Key: "usedforsecurity", Value: pytypes.False},
	)
	if got := callHex(t, blake2sType, pytypes.Tuple{pytypes.Bytes("abc")}, params); got != "093b3cb6119666b90bdcd8999d24ad09" {
		t.Errorf("blake2s params = %s", got)
	}
	errCases := []struct {
		typ  *pytypes.Type
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{blake2bType, pytypes.Tuple{pytypes.Bytes("a"), pytypes.Bytes("b")}, pytypes.NewStringDict(), "takes at most 1 positional argument"},
		{blake2bType, pytypes.Tuple{pytypes.Bytes("a")}, kw("data", pytypes.Bytes("b")), "given by name ('data') and position (1)"},
		{blake2bType, nil, kw("foo", pytypes.Int(1)), "unexpected keyword argument 'foo'"},
		{blake2bType, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict(), "Strings must be encoded before hashing"},
		{blake2bType, nil, kw("digest_size", pytypes.Int(0)), "digest_size for blake2b must be between 1 and 64 bytes, got 0"},
		{blake2bType, nil, kw("digest_size", pytypes.Float(1.5)), "cannot be interpreted as an integer"},
		{blake2bType, nil, kw("key", pytypes.String("k")), "a bytes-like object is required"},
		{blake2bType, nil, kw("key", pytypes.Bytes(strings.Repeat("x", 65))), "maximum key length is 64 bytes, got 65"},
		{blake2bType, nil, kw("salt", pytypes.Bytes(strings.Repeat("x", 17))), "maximum salt length is 16 bytes, got 17"},
		{blake2bType, nil, kw("person", pytypes.Bytes(strings.Repeat("x", 17))), "maximum person length is 16 bytes, got 17"},
		{blake2bType, nil, kw("fanout", pytypes.Int(256)), "'fanout' must be between 0 and 255"},
		{blake2bType, nil, kw("depth", pytypes.Int(0)), "'depth' must be between 1 and 255"},
		{blake2bType, nil, kw("node_depth", pytypes.Int(256)), "'node_depth' must be between 0 and 255"},
		{blake2bType, nil, kw("inner_size", pytypes.Int(65)), "'inner_size' must be between 0 and 64"},
		{blake2bType, nil, kw("leaf_size", pytypes.Int(-1)), "Cannot convert negative int"},
		{blake2bType, nil, kw("leaf_size", pytypes.Int(1<<32)), "'leaf_size' is too large"},
		{blake2bType, nil, kw("node_offset", pytypes.Int(-1)), "Cannot convert negative int"},
		{blake2sType, nil, kw("node_offset", pytypes.Int(1<<48)), "'node_offset' is too large"},
		{blake2bType, nil, kw("last_node", pytypes.String("x")), ""},
	}
	for _, tc := range errCases {
		_, err := tc.typ.New(tc.typ, tc.args, tc.kw)
		if tc.want == "" {
			if err != nil {
				t.Errorf("constructor(%v,%v) = %v, want success", tc.args, tc.kw, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("constructor(%v,%v) = %v, want %q", tc.args, tc.kw, err, tc.want)
		}
	}
	// The module constants are present.
	for _, key := range []string{"BLAKE2B_MAX_DIGEST_SIZE", "BLAKE2S_SIZE", "blake2b", "blake2s",
		"BLAKE2B_MAX_KEY_SIZE", "BLAKE2B_PERSON_SIZE", "BLAKE2B_SALT_SIZE",
		"BLAKE2S_MAX_DIGEST_SIZE", "BLAKE2S_MAX_KEY_SIZE", "BLAKE2S_PERSON_SIZE", "BLAKE2S_SALT_SIZE"} {
		if key == "BLAKE2S_SIZE" {
			continue
		}
		if _, ok := blake2Module.Globals.Get(key); !ok {
			t.Errorf("missing global %s", key)
		}
	}
	if blake2bSpec.nodeOffsetMax != math.MaxUint64 {
		t.Errorf("blake2b nodeOffsetMax = %d", blake2bSpec.nodeOffsetMax)
	}
}
