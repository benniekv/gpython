// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestPhase63NormpathPOSIX checks the posix._path_normpath algorithm against
// measured CPython 3.15.3 results, including the relative dot result.
func TestPhase63NormpathPOSIX(t *testing.T) {
	cases := map[string]string{
		"": ".", ".": ".", "..": "..", "...": "...", "a": "a",
		"/": "/", "//": "//", "///": "/", "/.": "/", "/..": "/",
		"./.": ".", "./a": "a", "a/.": "a", "a/..": ".", "a/../": ".",
		"/a/../..": "/", "a//b/": "a/b", "//x/y/": "//x/y", "///x": "/x",
		"a/./b/../c": "a/c", "/a//b": "/a/b",
	}
	for in, want := range cases {
		if got := normpathPOSIX(in); got != want {
			t.Errorf("normpathPOSIX(%q) = %q; want %q", in, got, want)
		}
	}
	got, err := posixPathNormpath(nil, pytypes.Tuple{pytypes.Bytes("a//b/")})
	if b, ok := got.(pytypes.Bytes); err != nil || !ok || string(b) != "a/b" {
		t.Errorf("_path_normpath(bytes) = %v, %v", got, err)
	}
	if _, err := posixPathNormpath(nil, pytypes.Tuple{pytypes.None}); err == nil {
		t.Error("_path_normpath(None) accepted")
	} else if !strings.Contains(err.Error(), "_path_normpath: path should be string, bytes or os.PathLike, not NoneType") {
		t.Errorf("_path_normpath(None) error = %q", err.Error())
	}
	if _, err := posixPathNormpath(nil, nil); err == nil {
		t.Error("_path_normpath() accepted")
	}
}

// TestPhase63ModuleSurface checks the posix registration and a few helpers.
func TestPhase63ModuleSurface(t *testing.T) {
	if pytypes.GetModuleImpl("posix") == nil {
		t.Fatal("posix module not registered")
	}
	if len(posixConstants) < 150 {
		t.Errorf("posix constants = %d; want the measured Linux table", len(posixConstants))
	}
	if !isPathLikeObj(pytypes.String("x")) || !isPathLikeObj(pytypes.Bytes("x")) || isPathLikeObj(pytypes.Int(1)) {
		t.Error("isPathLikeObj results are wrong")
	}
	if argTypeName(pytypes.None) != "None" || argTypeName(pytypes.Int(1)) != "int" {
		t.Errorf("argTypeName = %q, %q", argTypeName(pytypes.None), argTypeName(pytypes.Int(1)))
	}
	if got := pathResult("a/b", false); got != pytypes.Object(pytypes.String("a/b")) {
		t.Errorf("pathResult(str) = %v", got)
	}
	if b, ok := pathResult("a/b", true).(pytypes.Bytes); !ok || string(b) != "a/b" {
		t.Errorf("pathResult(bytes) = %v", pathResult("a/b", true))
	}
	if _, err := posixFspath(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err != nil {
		t.Errorf("fspath(str) = %v", err)
	}
	if _, err := posixFspath(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("fspath(int) accepted")
	}
}
