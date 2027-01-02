// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 lock additions to the _thread shim.

package thread

import (
	"testing"
	"time"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestThreadLock covers allocate_lock, LockType and the lock methods.
func TestThreadLock(t *testing.T) {
	if lockType.Type() == nil && lockType.Name != "LockType" {
		t.Error("lockType wrong")
	}
	obj, err := allocateLockMethod(nil, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("allocate_lock: %v", err)
	}
	l := obj.(*threadLock)
	if l.Type() != lockType {
		t.Error("lock Type wrong")
	}
	if _, err := allocateLockMethod(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("allocate_lock(1) succeeded")
	}
	if _, err := allocateLockMethod(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("allocate_lock kw succeeded")
	}
	if _, err := lockNew(lockType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("LockType(1) succeeded")
	}
	if _, err := lockNew(lockType, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("LockType kw succeeded")
	}
	if v, err := lockLockedMethod(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v != pytypes.False {
		t.Errorf("locked initial = %v, %v", v, err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.False}, pytypes.StringDict{}); err != nil || v != pytypes.True {
		t.Errorf("non-blocking acquire = %v, %v", v, err)
	}
	if v, err := lockLockedMethod(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v != pytypes.True {
		t.Errorf("locked after acquire = %v, %v", v, err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.False}, pytypes.StringDict{}); err != nil || v != pytypes.False {
		t.Errorf("second non-blocking acquire = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release error: %v", err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("release unlocked succeeded")
	}
	if v, err := lockAcquire(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v != pytypes.True {
		t.Errorf("blocking acquire = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release after blocking: %v", err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.False, pytypes.Float(0)}, pytypes.StringDict{}); err == nil || v != nil {
		t.Errorf("non-blocking with timeout = %v, %v", v, err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.Float(0.001)}, pytypes.StringDict{}); err != nil || v != pytypes.True {
		t.Errorf("timeout acquire free = %v, %v", v, err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.Float(0.001)}, pytypes.StringDict{}); err != nil || v != pytypes.False {
		t.Errorf("timeout acquire locked = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release after timeout: %v", err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.Float(-1)}, pytypes.StringDict{}); err != nil || v != pytypes.True {
		t.Errorf("negative timeout free = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release after negative timeout: %v", err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "blocking", Value: pytypes.False})); err != nil || v != pytypes.True {
		t.Errorf("kw blocking acquire = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release after kw acquire: %v", err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.Int(0)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "timeout", Value: pytypes.Float(0)})); err != nil || v != pytypes.True {
		t.Errorf("kw timeout zero acquire = %v, %v", v, err)
	}
	if _, err := lockRelease(l, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("release after kw timeout: %v", err)
	}
	if _, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("string timeout accepted")
	}
	if _, err := lockAcquire(l, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3)}, pytypes.StringDict{}); err == nil {
		t.Error("acquire three args succeeded")
	}
	if _, err := lockRelease(l, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("release with arg succeeded")
	}
	if _, err := lockLockedMethod(l, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("locked with arg succeeded")
	}
	if _, err := lockAcquire(pytypes.Int(1), pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("acquire on int succeeded")
	}
	if _, err := lockRelease(pytypes.Int(1), pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("release on int succeeded")
	}
	if _, err := lockLockedMethod(pytypes.Int(1), pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("locked on int succeeded")
	}
	if entered, err := l.M__enter__(); err != nil || entered != pytypes.Object(l) {
		t.Errorf("enter = %v, %v", entered, err)
	}
	if exited, err := l.M__exit__(pytypes.None, pytypes.None, pytypes.None); err != nil || exited != pytypes.False {
		t.Errorf("exit = %v, %v", exited, err)
	}
	if exited, err := l.M__exit__(pytypes.None, pytypes.None, pytypes.None); err != nil || exited != pytypes.False {
		t.Errorf("second exit = %v, %v", exited, err)
	}
	if v, err := lockAcquire(l, pytypes.Tuple{pytypes.True, pytypes.Float(0.001)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.True {
		t.Errorf("reacquire after exit = %v, %v", v, err)
	}
	_ = time.Now()
}
