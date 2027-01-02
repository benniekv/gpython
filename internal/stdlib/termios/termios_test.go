// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package termios

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestTermios exercises attribute, winsize, control and error paths on a pty
// master opened from /dev/ptmx.
func TestTermios(t *testing.T) {
	if pytypes.GetModuleImpl("termios") == nil {
		t.Fatal("termios module not registered")
	}
	f, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("/dev/ptmx unavailable: %v", err)
	}
	defer f.Close()
	fd := int(f.Fd())
	attrsObj, err := tcgetattr(nil, pytypes.Tuple{pytypes.Int(fd)})
	if err != nil {
		t.Fatalf("tcgetattr: %v", err)
	}
	attrs := attrsObj.(*pytypes.List)
	if attrs.Len() != 7 || attrs.Items[6].(*pytypes.List).Len() != 32 {
		t.Errorf("tcgetattr shape = %d/%d", attrs.Len(), attrs.Items[6].(*pytypes.List).Len())
	}
	if _, err := tcsetattr(nil, pytypes.Tuple{pytypes.Int(fd),
		pytypes.Int(termiosConstants["TCSANOW"]), attrsObj}); err != nil {
		t.Errorf("tcsetattr: %v", err)
	}
	if _, err := tcsetattr(nil, pytypes.Tuple{pytypes.Int(fd),
		pytypes.Int(termiosConstants["TCSANOW"]), pytypes.Tuple{pytypes.Int(1)}}); err == nil {
		t.Error("tcsetattr(short attrs) accepted")
	}
	if _, err := tcgetattr(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("tcgetattr(str) accepted")
	}
	if _, err := tcgetwinsize(nil, pytypes.Tuple{pytypes.Int(fd)}); err != nil {
		t.Errorf("tcgetwinsize: %v", err)
	}
	if _, err := tcsetwinsize(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Tuple{pytypes.Int(30), pytypes.Int(100)}}); err != nil {
		t.Errorf("tcsetwinsize: %v", err)
	}
	ws, err := tcgetwinsize(nil, pytypes.Tuple{pytypes.Int(fd)})
	if err != nil {
		t.Errorf("tcgetwinsize after set: %v", err)
	} else if tup, ok := ws.(pytypes.Tuple); !ok || len(tup) != 2 ||
		tup[0] != pytypes.Object(pytypes.Int(30)) || tup[1] != pytypes.Object(pytypes.Int(100)) {
		t.Errorf("tcgetwinsize = %v", ws)
	}
	for _, tc := range []struct {
		fn   func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error)
		arg  pytypes.Object
		name string
	}{
		{tcflush, pytypes.Int(termiosConstants["TCIOFLUSH"]), "tcflush"},
		{tcdrain, nil, "tcdrain"},
		{tcsendbreak, pytypes.Int(0), "tcsendbreak"},
	} {
		args := pytypes.Tuple{pytypes.Int(fd)}
		if tc.arg != nil {
			args = append(args, tc.arg)
		}
		if _, err := tc.fn(nil, args); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if _, err := tcflow(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(termiosConstants["TCOOFF"])}); err != nil {
		t.Errorf("tcflow: %v", err)
	}
	if _, err := tcflow(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Int(termiosConstants["TCOON"])}); err != nil {
		t.Errorf("tcflow on: %v", err)
	}
	if _, err := tcflush(nil, pytypes.Tuple{pytypes.Int(99999), pytypes.Int(0)}); err == nil {
		t.Error("tcflush(bad fd) accepted")
	}
	if _, err := tcgetattr(nil, pytypes.Tuple{}); err == nil {
		t.Error("tcgetattr() accepted")
	}
	if _, err := tcsetwinsize(nil, pytypes.Tuple{pytypes.Int(fd), pytypes.Tuple{pytypes.Int(1)}}); err == nil {
		t.Error("tcsetwinsize(short) accepted")
	}
	if termiosConstants["TCGETS"] != 0x5401 || termiosConstants["NCCS"] != 32 {
		t.Errorf("termios constants = %v", termiosConstants["TCGETS"])
	}
}
