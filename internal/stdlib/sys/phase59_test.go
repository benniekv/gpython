// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 59 sys.version_info ordering and recursion limit
// helpers.

package sys

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestVersionInfoOrdering checks the rich comparisons added for
// stringprep and the other 3.15 callers that compare sys.version_info with
// tuples.
func TestVersionInfoOrdering(t *testing.T) {
	v := &versionInfo{}
	if got, err := v.M__eq__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(15), pytypes.Int(3), pytypes.String("final"), pytypes.Int(0)}); err != nil || got != pytypes.True {
		t.Errorf("version_info == tuple = %v, %v", got, err)
	}
	if got, err := v.M__ne__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(14)}); err != nil || got != pytypes.True {
		t.Errorf("version_info != tuple = %v, %v", got, err)
	}
	if got, err := v.M__lt__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(16)}); err != nil || got != pytypes.True {
		t.Errorf("version_info < (3,16) = %v, %v", got, err)
	}
	if got, err := v.M__le__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(5)}); err != nil || got != pytypes.False {
		t.Errorf("version_info <= (3,5) = %v, %v", got, err)
	}
	if got, err := v.M__gt__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(4)}); err != nil || got != pytypes.True {
		t.Errorf("version_info > (3,4) = %v, %v", got, err)
	}
	if got, err := v.M__ge__(pytypes.Tuple{pytypes.Int(3), pytypes.Int(15), pytypes.Int(3)}); err != nil || got != pytypes.True {
		t.Errorf("version_info >= tuple = %v, %v", got, err)
	}
	if got, err := v.M__eq__(pytypes.Int(3)); err != nil || got != pytypes.NotImplemented {
		t.Errorf("version_info == int = %v, %v", got, err)
	}
	if got, err := v.M__lt__(pytypes.Int(3)); err != nil || got != pytypes.NotImplemented {
		t.Errorf("version_info < int = %v, %v", got, err)
	}
	other := &versionInfo{}
	if got, err := v.M__eq__(other); err != nil || got != pytypes.True {
		t.Errorf("version_info == version_info = %v, %v", got, err)
	}
	if got, err := v.M__lt__(other); err != nil || got != pytypes.False {
		t.Errorf("version_info < version_info = %v, %v", got, err)
	}
}

// TestRecursionLimitHelpers checks get and set recursion limit.
func TestRecursionLimitHelpers(t *testing.T) {
	oldObj, err := sys_getrecursionlimit(nil)
	if err != nil {
		t.Fatalf("getrecursionlimit failed: %v", err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{pytypes.Int(5000)}); err != nil {
		t.Fatalf("setrecursionlimit(5000) failed: %v", err)
	}
	got, err := sys_getrecursionlimit(nil)
	if err != nil || got != pytypes.Object(pytypes.Int(5000)) {
		t.Errorf("getrecursionlimit after set = %v, %v", got, err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{pytypes.Int(0)}); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("setrecursionlimit(0) = %v, want ValueError", err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{pytypes.String("x")}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("setrecursionlimit('x') = %v, want TypeError", err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("setrecursionlimit() = %v, want TypeError", err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{pytypes.Int(5000), pytypes.Int(1)}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("setrecursionlimit extra = %v, want TypeError", err)
	}
	if _, err := sys_setrecursionlimit(nil, pytypes.Tuple{oldObj}); err != nil {
		t.Errorf("restore recursion limit = %v", err)
	}
}
