// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package grp

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestGrpEntries exercises group lookup, struct shape and error paths.
func TestGrpEntries(t *testing.T) {
	if pytypes.GetModuleImpl("grp") == nil {
		t.Fatal("grp module not registered")
	}
	gid := os.Getgid()
	obj, err := getgrgid(nil, pytypes.Tuple{pytypes.Int(gid)})
	if err != nil {
		t.Fatalf("getgrgid(%d): %v", gid, err)
	}
	entry := obj.(*pystructseq.Object)
	name, err := pytypes.GetAttrString(entry, "gr_name")
	if err != nil {
		t.Fatalf("gr_name: %v", err)
	}
	out, err := getgrnam(nil, pytypes.Tuple{name})
	if err != nil {
		t.Fatalf("getgrnam(%v): %v", name, err)
	}
	if o, err := pytypes.GetAttrString(out, "gr_name"); err != nil || o != name {
		t.Errorf("getgrnam name = %v, %v; want %v", o, err, name)
	}
	all, err := getgrall(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if all.(*pytypes.List).Len() == 0 {
		t.Error("getgrall returned no groups")
	}
	if _, err := getgrgid(nil, pytypes.Tuple{pytypes.Int(999999999)}); err == nil {
		t.Error("getgrgid(unknown) succeeded")
	}
	if _, err := getgrnam(nil, pytypes.Tuple{pytypes.String("no-such-group-p63")}); err == nil {
		t.Error("getgrnam(unknown) succeeded")
	}
	if _, err := getgrnuidBad(); err == nil {
		t.Error("getgrgid(str) accepted")
	}
	members := pyMembers([]string{"a", "b"})
	if members.(*pytypes.List).Len() != 2 {
		t.Errorf("pyMembers len = %v", members)
	}
	if v, _ := groupType.Dict.Get("n_fields"); v != pytypes.Object(pytypes.Int(4)) {
		t.Errorf("n_fields = %v", v)
	}
}

// getgrnuidBad calls getgrgid with a string to exercise argument validation.
func getgrnuidBad() (pytypes.Object, error) {
	return getgrgid(nil, pytypes.Tuple{pytypes.String("x")})
}
