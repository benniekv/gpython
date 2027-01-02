// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _md5 module wrappers.

package md5

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestMD5Module checks module registration, the constructor and its errors.
func TestMD5Module(t *testing.T) {
	if pytypes.GetModuleImpl("_md5") == nil {
		t.Fatal("_md5 not registered")
	}
	obj, err := md5Func(nil, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("md5Func: %v", err)
	}
	attr, err := pytypes.GetAttrString(obj, "hexdigest")
	if err != nil {
		t.Fatalf("hexdigest attr: %v", err)
	}
	out, err := pytypes.Call(attr, nil, pytypes.NewStringDict())
	if err != nil || out != pytypes.Object(pytypes.String("900150983cd24fb0d6963f7d28e17f72")) {
		t.Errorf("hexdigest = %v, %v", out, err)
	}
	if _, err := md5Func(nil, pytypes.Tuple{pytypes.String("abc")}, pytypes.NewStringDict()); err == nil {
		t.Error("md5Func(str) accepted")
	}
	if _, err := md5Func(nil, nil, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "foo", Value: pytypes.Int(1)})); err == nil ||
		!strings.Contains(err.Error(), "unexpected keyword argument") {
		t.Errorf("md5Func bad kw = %v", err)
	}
	if got, ok := md5Module.Globals.Get("MD5Type"); !ok || got != pytypes.Object(md5Type) {
		t.Errorf("MD5Type global = %v", got)
	}
	if md5Module.Info.Name != "_md5" || len(md5Module.Methods) != 1 {
		t.Errorf("md5Module = %+v", md5Module.Info)
	}
}
