// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pwd

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestPwdEntries exercises passwd lookup, struct shape and error paths.
func TestPwdEntries(t *testing.T) {
	if pytypes.GetModuleImpl("pwd") == nil {
		t.Fatal("pwd module not registered")
	}
	uid := os.Getuid()
	obj, err := getpwuid(nil, pytypes.Tuple{pytypes.Int(uid)})
	if err != nil {
		t.Fatalf("getpwuid(%d): %v", uid, err)
	}
	entry := obj.(*pystructseq.Object)
	name, err := pytypes.GetAttrString(entry, "pw_name")
	if err != nil {
		t.Fatalf("pw_name: %v", err)
	}
	out, err := getpwnam(nil, pytypes.Tuple{name})
	if err != nil {
		t.Fatalf("getpwnam(%v): %v", name, err)
	}
	if o, err := pytypes.GetAttrString(out, "pw_uid"); err != nil || o != pytypes.Object(pytypes.Int(uid)) {
		t.Errorf("getpwnam uid = %v, %v; want %d", o, err, uid)
	}
	if o, err := pytypes.GetAttrString(entry, "pw_name"); err != nil || o != name {
		t.Errorf("getpwuid name = %v, %v; want %v", o, err, name)
	}
	all, err := getpwall(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if all.(*pytypes.List).Len() == 0 {
		t.Error("getpwall returned no users")
	}
	if _, err := getpwuid(nil, pytypes.Tuple{pytypes.Int(999999999)}); err == nil {
		t.Error("getpwuid(unknown) succeeded")
	}
	if _, err := getpwnam(nil, pytypes.Tuple{pytypes.String("no-such-user-p63")}); err == nil {
		t.Error("getpwnam(unknown) succeeded")
	}
	if _, err := getpwuid(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("getpwuid(str) accepted")
	}
	if _, err := getpwnam(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("getpwnam(int) accepted")
	}
	if v, _ := passwdType.Dict.Get("n_fields"); v != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("n_fields = %v", v)
	}
}
