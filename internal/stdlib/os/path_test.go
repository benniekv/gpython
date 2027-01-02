// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the minimal os.path and os.fspath helpers added in phase 62.

package os

import (
	stdos "os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestPathHelpers covers join, normpath, isabs, isfile and fspath.
func TestPathHelpers(t *testing.T) {
	v, err := pathJoin(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("b")})
	if err != nil || v != pytypes.Object(pytypes.String("a/b")) {
		t.Errorf("join(a,b) = %v, %v", v, err)
	}
	v, err = pathJoin(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("/b")})
	if err != nil || v != pytypes.Object(pytypes.String("/b")) {
		t.Errorf("join(a,/b) = %v, %v", v, err)
	}
	v, err = pathJoin(nil, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("b")})
	if err != nil || v != pytypes.Object(pytypes.String("a/b")) {
		t.Errorf("join(bytes a, b) = %v, %v", v, err)
	}
	if _, err := pathJoin(nil, pytypes.Tuple{}); err == nil {
		t.Error("join() succeeded")
	}
	if _, err := pathJoin(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("join(int) succeeded")
	}
	if v, err := pathNormpath(nil, pytypes.Tuple{pytypes.String("")}); err != nil ||
		v != pytypes.Object(pytypes.String(".")) {
		t.Errorf("normpath empty = %v, %v", v, err)
	}
	if v, err := pathNormpath(nil, pytypes.Tuple{pytypes.String("/a/./b/")}); err != nil ||
		v != pytypes.Object(pytypes.String("/a/b")) {
		t.Errorf("normpath /a/./b/ = %v, %v", v, err)
	}
	if v, err := pathNormpath(nil, pytypes.Tuple{pytypes.String("/")}); err != nil ||
		v != pytypes.Object(pytypes.String("/")) {
		t.Errorf("normpath / = %v, %v", v, err)
	}
	if _, err := pathNormpath(nil, pytypes.Tuple{}); err == nil {
		t.Error("normpath() succeeded")
	}
	if _, err := pathNormpath(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("normpath(int) succeeded")
	}
	if v, err := pathIsabs(nil, pytypes.Tuple{pytypes.String("/a")}); err != nil ||
		v != pytypes.True {
		t.Errorf("isabs(/a) = %v, %v", v, err)
	}
	if v, err := pathIsabs(nil, pytypes.Tuple{pytypes.String("a")}); err != nil ||
		v != pytypes.False {
		t.Errorf("isabs(a) = %v, %v", v, err)
	}
	if _, err := pathIsabs(nil, pytypes.Tuple{}); err == nil {
		t.Error("isabs() succeeded")
	}
	if _, err := pathIsabs(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("isabs(int) succeeded")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := stdos.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if v, err := pathIsfile(nil, pytypes.Tuple{pytypes.String(file)}); err != nil || v != pytypes.True {
		t.Errorf("isfile(file) = %v, %v", v, err)
	}
	if v, err := pathIsfile(nil, pytypes.Tuple{pytypes.String(dir)}); err != nil || v != pytypes.False {
		t.Errorf("isfile(dir) = %v, %v", v, err)
	}
	if v, err := pathIsfile(nil, pytypes.Tuple{pytypes.String(file + "x")}); err != nil || v != pytypes.False {
		t.Errorf("isfile(missing) = %v, %v", v, err)
	}
	if _, err := pathIsfile(nil, pytypes.Tuple{}); err == nil {
		t.Error("isfile() succeeded")
	}
	if _, err := pathIsfile(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("isfile(int) succeeded")
	}
	s := pytypes.String("p")
	if v, err := osFspath(nil, pytypes.Tuple{s}, pytypes.StringDict{}); err != nil || v != pytypes.Object(s) {
		t.Errorf("fspath(str) = %v, %v", v, err)
	}
	b := pytypes.Bytes("b")
	if v, err := osFspath(nil, pytypes.Tuple{b}, pytypes.StringDict{}); err != nil || string(v.(pytypes.Bytes)) != string(b) {
		t.Errorf("fspath(bytes) = %v, %v", v, err)
	}
	if _, err := osFspath(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(err.Error(), "expected str, bytes or os.PathLike object, not int") {
		t.Errorf("fspath(int) err = %v", err)
	}
	if _, err := osFspath(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("fspath() succeeded")
	}
	if osPathModule == nil {
		t.Error("osPathModule nil")
	}
	if pathStr, err := pathStr(pytypes.String("/x"), "f", 1); err != nil || pathStr != "/x" {
		t.Errorf("pathStr = %q, %v", pathStr, err)
	}
	if _, err := pathStr(pytypes.Int(1), "f", 2); err == nil {
		t.Error("pathStr(int) succeeded")
	}
}
