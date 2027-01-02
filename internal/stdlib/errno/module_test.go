// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errno

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestErrnoModule checks the registered constants, errorcode table and names.
func TestErrnoModule(t *testing.T) {
	if pytypes.GetModuleImpl("errno") == nil {
		t.Fatal("errno module not registered")
	}
	g := errnoModule.Globals
	for name, want := range map[string]int{"EPERM": 1, "ENOENT": 2, "EINTR": 4, "EACCES": 13, "EPIPE": 32, "ENOSYS": 38} {
		got, ok := g.Get(name)
		if !ok || got != pytypes.Object(pytypes.Int(want)) {
			t.Errorf("errno.%s = %v, %v; want %d", name, got, ok, want)
		}
	}
	ecObj, ok := g.Get("errorcode")
	if !ok {
		t.Fatal("errorcode missing")
	}
	ec := ecObj.(pytypes.StringDict)
	if ec.Len() != len(errorCode) {
		t.Errorf("errorcode len = %d, want %d", ec.Len(), len(errorCode))
	}
	got, err := ec.M__getitem__(pytypes.Int(2))
	if err != nil || got != pytypes.Object(pytypes.String("ENOENT")) {
		t.Errorf("errorcode[2] = %v, %v", got, err)
	}
	if errorCode[13] != "EACCES" || len(errnoConstants) < 100 {
		t.Errorf("errno tables = %d constants, errorCode[13]=%q", len(errnoConstants), errorCode[13])
	}
	if _, err := ec.M__getitem__(pytypes.Int(99999)); err == nil {
		t.Error("errorcode[99999] succeeded; want KeyError")
	}
}
