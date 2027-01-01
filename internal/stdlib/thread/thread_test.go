// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the minimal _thread shim.

package thread

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestThreadShim covers get_ident and the RLock object.
func TestThreadShim(t *testing.T) {
	ident, err := getIdentMethod(nil, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || ident != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("get_ident = %v, %v, want 1", ident, err)
	}
	if _, err := getIdentMethod(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("get_ident with argument succeeded")
	}
	obj, err := rlockNew(rlockType, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("rlockNew: %v", err)
	}
	l := obj.(*rlock)
	if got, err := l.M__enter__(); err != nil || got != l {
		t.Errorf("enter = %v, %v", got, err)
	}
	if got, err := l.M__exit__(pytypes.None, pytypes.None, pytypes.None); err != nil || got != pytypes.Object(pytypes.False) {
		t.Errorf("exit = %v, %v", got, err)
	}
	if got, err := acquireMethod(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.True) {
		t.Errorf("acquire = %v, %v", got, err)
	}
	if got, err := releaseMethod(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.None) {
		t.Errorf("release = %v, %v", got, err)
	}
	if _, err := rlockNew(rlockType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("RLock with argument succeeded")
	}
	if threadModule.Info.Name != "_thread" {
		t.Errorf("module name = %q", threadModule.Info.Name)
	}
}
