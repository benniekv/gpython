// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stat

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestStatHelpers covers S_IMODE, S_IFMT, S_IS* and filemode.
func TestStatHelpers(t *testing.T) {
	call := func(fn func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error), v int) pytypes.Object {
		t.Helper()
		got, err := fn(nil, pytypes.Tuple{pytypes.Int(v)})
		if err != nil {
			t.Fatalf("call(%d): %v", v, err)
		}
		return got
	}
	if got := call(statSImode, 0o123456); got != pytypes.Object(pytypes.Int(0o3456)) {
		t.Errorf("S_IMODE = %v", got)
	}
	if got := call(statSIfmt, 0o123456); got != pytypes.Object(pytypes.Int(0o120000)) {
		t.Errorf("S_IFMT = %v", got)
	}
	checks := []struct {
		fn   func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error)
		yes  int
		no   int
		name string
	}{
		{statSIsdir, 0o040000, 0o100000, "dir"},
		{statSIschr, 0o020000, 0o100000, "chr"},
		{statSIsblk, 0o060000, 0o100000, "blk"},
		{statSIsreg, 0o100000, 0o040000, "reg"},
		{statSIsfifo, 0o010000, 0o100000, "fifo"},
		{statSIslnk, 0o120000, 0o100000, "lnk"},
		{statSIssock, 0o140000, 0o100000, "sock"},
	}
	for _, c := range checks {
		if got := call(c.fn, c.yes); got != pytypes.True {
			t.Errorf("S_IS%s(%#o) = %v; want True", c.name, c.yes, got)
		}
		if got := call(c.fn, c.no); got != pytypes.False {
			t.Errorf("S_IS%s(%#o) = %v; want False", c.name, c.no, got)
		}
	}
	if got := call(statSIsalwaysfalse, 0o100000); got != pytypes.False {
		t.Errorf("S_ISDOOR = %v; want False", got)
	}
	modes := map[int]string{
		0o040755: "drwxr-xr-x", 0o100644: "-rw-r--r--", 0o1004755: "?rwsr-xr-x",
		0o102755: "-rwxr-sr-x", 0o041777: "drwxrwxrwt", 0o120777: "lrwxrwxrwx",
		0o010644: "prw-r--r--", 0o060644: "brw-r--r--", 0o020644: "crw-r--r--",
		0o140644: "srw-r--r--", 0: "?---------",
	}
	for mode, want := range modes {
		got, err := statFilemode(nil, pytypes.Tuple{pytypes.Int(mode)})
		if err != nil || got != pytypes.Object(pytypes.String(want)) {
			t.Errorf("filemode(%#o) = %v, %v; want %q", mode, got, err, want)
		}
	}
	if _, err := statSImode(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("S_IMODE(str) accepted")
	}
	if _, err := statSImode(nil, pytypes.Tuple{}); err == nil {
		t.Error("S_IMODE() accepted")
	}
	if _, err := statFilemode(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("filemode(str) accepted")
	}
	if !strings.Contains(fmtErr(statSImode, pytypes.String("x")), "TypeError") {
		t.Error("modeArg error is not TypeError")
	}
	if statConstants["S_IFREG"] != 0o100000 || statConstants["S_IFDIR"] != 0o040000 {
		t.Errorf("stat constants = %v", statConstants)
	}
}

// fmtErr calls fn with a bad argument and returns the exception type name.
func fmtErr(fn func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error), arg pytypes.Object) string {
	_, err := fn(nil, pytypes.Tuple{arg})
	if err == nil {
		return ""
	}
	if ei, ok := err.(pytypes.ExceptionInfo); ok {
		return ei.Type.Name
	}
	return err.Error()
}
