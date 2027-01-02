// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _sha2 module wrappers.

package sha2

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSHA2Constructors checks each constructor's digest and the shared error
// path.
func TestSHA2Constructors(t *testing.T) {
	if pytypes.GetModuleImpl("_sha2") == nil {
		t.Fatal("_sha2 not registered")
	}
	cases := []struct {
		fn   func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error)
		want string
	}{
		{sha224Func, "23097d223405d8228642a477bda255b32aadbce4bda0b3f7e36c9da7"},
		{sha256Func, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{sha384Func, "cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7"},
		{sha512Func, "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"},
	}
	for i, tc := range cases {
		obj, err := tc.fn(nil, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
		if err != nil {
			t.Errorf("constructor %d: %v", i, err)
			continue
		}
		attr, _ := pytypes.GetAttrString(obj, "hexdigest")
		out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
		if err != nil || out != pytypes.Object(pytypes.String(tc.want)) {
			t.Errorf("constructor %d digest = %v, %v", i, out, err)
		}
	}
	if _, err := sha256Func(nil, pytypes.Tuple{pytypes.String("abc")}, pytypes.NewStringDict()); err == nil {
		t.Error("sha256Func(str) accepted")
	}
	for _, typ := range []*pytypes.Type{sha224Type, sha256Type, sha384Type, sha512Type} {
		if _, err := typ.New(typ, nil, pytypes.NewStringDict()); err == nil {
			t.Errorf("type %s accepted instantiation", typ.Name)
		}
	}
}
