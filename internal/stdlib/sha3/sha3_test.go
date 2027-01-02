// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _sha3 module wrappers and type attributes.

package sha3

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSHA3Types checks constructor results, the SHAKE path and the type
// attribute surface.
func TestSHA3Types(t *testing.T) {
	if pytypes.GetModuleImpl("_sha3") == nil {
		t.Fatal("_sha3 not registered")
	}
	want := map[string]string{
		"sha3_224": "e642824c3f8cf24ad09234ee7d3c766fc9a3a5168d0c94ad73b46fdf",
		"sha3_256": "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532",
		"sha3_384": "ec01498288516fc926459f58e2c6ad8df9b473cb0fc08c2596da7cf0e49be4b298d88cea927ac7f539f1edf228376d25",
		"sha3_512": "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0",
	}
	for name, digest := range want {
		typ := sha3Types[name]
		obj, err := pytypes.Call(typ, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		attr, _ := pytypes.GetAttrString(obj, "hexdigest")
		out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
		if err != nil || out != pytypes.Object(pytypes.String(digest)) {
			t.Errorf("%s digest = %v, %v", name, out, err)
		}
	}
	for _, name := range []string{"shake_128", "shake_256"} {
		typ := sha3Types[name]
		obj, err := pytypes.Call(typ, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		attr, _ := pytypes.GetAttrString(obj, "hexdigest")
		out, err := pytypes.Call(attr, pytypes.Tuple{pytypes.Int(2)}, pytypes.NewStringDict())
		if err != nil || out == nil {
			t.Errorf("%s hexdigest(2) = %v, %v", name, out, err)
		}
		capacity, err := pytypes.GetAttrString(obj, "_capacity_bits")
		if err != nil || capacity.Type().Name != "int" {
			t.Errorf("%s capacity = %v, %v", name, capacity, err)
		}
	}
	typ := sha3Types["sha3_256"]
	if _, err := pytypes.Call(typ, pytypes.Tuple{pytypes.String("abc")}, pytypes.NewStringDict()); err == nil {
		t.Error("sha3_256(str) accepted")
	}
	if _, err := pytypes.Call(typ, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "foo", Value: pytypes.Int(1)})); err == nil ||
		!strings.Contains(err.Error(), "unexpected keyword argument") {
		t.Errorf("sha3_256 bad kw = %v", err)
	}
	if got, ok := sha3Module.Globals.Get("implementation"); !ok || got != pytypes.Object(pytypes.String("HACL")) {
		t.Errorf("implementation global = %v", got)
	}
}
