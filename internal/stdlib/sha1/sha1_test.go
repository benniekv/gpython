// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _sha1 module wrappers.

package sha1

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSHA1Module checks module registration and the sha1 constructor.
func TestSHA1Module(t *testing.T) {
	if pytypes.GetModuleImpl("_sha1") == nil {
		t.Fatal("_sha1 not registered")
	}
	obj, err := sha1Func(nil, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("sha1Func: %v", err)
	}
	attr, _ := pytypes.GetAttrString(obj, "hexdigest")
	out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
	if err != nil || out != pytypes.Object(pytypes.String("a9993e364706816aba3e25717850c26c9cd0d89d")) {
		t.Errorf("hexdigest = %v, %v", out, err)
	}
	if _, err := sha1Func(nil, pytypes.Tuple{pytypes.String("abc")}, pytypes.NewStringDict()); err == nil {
		t.Error("sha1Func(str) accepted")
	}
	if _, err := sha1Func(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "foo", Value: pytypes.Int(1)})); err == nil ||
		!strings.Contains(err.Error(), "unexpected keyword argument") {
		t.Errorf("sha1Func bad kw = %v", err)
	}
	if got, ok := sha1Module.Globals.Get("SHA1Type"); !ok || got != pytypes.Object(sha1Type) {
		t.Errorf("SHA1Type global = %v", got)
	}
}
