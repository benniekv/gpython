// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package thread implements the minimal _thread module that phase 55's
// functools and reprlib imports need, and registers the Python module _thread.
//
// CPython's _thread is provided by Modules/_threadmodule.c. gpython runs a
// single interpreter goroutine per Context, so get_ident returns the constant
// 1 and RLock is a reentrant no-op lock that still supports the context
// manager protocol; phase 62 pulled forward the real LockType and
// allocate_lock (a sync.Mutex-backed lock) that Lib/_strptime.py's cache lock
// needs. Phase 67 owns the full threading surface and the goroutine-backed
// lock semantics.
package thread

// FIXME phase 67: get_ident always returns 1 and the lock objects do not
// block or synchronise goroutines; phase 67 (Threading and concurrency)
// implements the real _thread module.

import "github.com/go-python/gpython/internal/pytypes"

// threadModule is the _thread ModuleImpl registered at package init.
var threadModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_thread"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "RLock", Value: rlockType},
		pytypes.DictItem{Key: "LockType", Value: lockType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("get_ident", getIdentMethod, 0,
			"Return a non-zero integer identifying the current thread."),
		pytypes.MustNewMethod("allocate_lock", allocateLockMethod, 0,
			"Return a new lock object."),
	},
}

// rlockType is the _thread.RLock type object.
var rlockType = pytypes.NewTypeX("RLock", "RLock() -> a reentrant lock object", rlockNew, nil)

// rlock is a no-op reentrant lock with the context manager protocol.
type rlock struct{}

// rlockNew implements _thread.RLock().
func rlockNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "RLock() takes no arguments")
	}
	return &rlock{}, nil
}

// Type returns _thread.RLock.
func (l *rlock) Type() *pytypes.Type { return rlockType }

// M__enter__ acquires the lock and returns it.
func (l *rlock) M__enter__() (pytypes.Object, error) { return l, nil }

// M__exit__ releases the lock.
func (l *rlock) M__exit__(excType, excValue, traceback pytypes.Object) (pytypes.Object, error) {
	return pytypes.False, nil
}

// acquireMethod implements RLock.acquire(blocking=True, timeout=-1).
func acquireMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return pytypes.True, nil
}

// releaseMethod implements RLock.release().
func releaseMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return pytypes.None, nil
}

// getIdentMethod implements _thread.get_ident().
func getIdentMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get_ident() takes no arguments")
	}
	return pytypes.Int(1), nil
}

// init installs the RLock methods and registers the _thread module.
func init() {
	rlockType.New = rlockNew
	rlockType.Dict.Set("acquire", pytypes.MustNewMethod("acquire", acquireMethod, 0,
		"Lock the lock."))
	rlockType.Dict.Set("release", pytypes.MustNewMethod("release", releaseMethod, 0,
		"Release the lock."))
	lockType.New = lockNew
	lockType.Dict.Set("acquire", pytypes.MustNewMethod("acquire", lockAcquire, 0,
		"Lock the lock."))
	lockType.Dict.Set("release", pytypes.MustNewMethod("release", lockRelease, 0,
		"Release the lock."))
	lockType.Dict.Set("locked", pytypes.MustNewMethod("locked", lockLockedMethod, 0,
		"Return whether the lock is in the locked state."))
	if err := lockType.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(threadModule)
}

// Interface checks for the lock.
var (
	_ pytypes.I__enter__ = (*rlock)(nil)
	_ pytypes.I__exit__  = (*rlock)(nil)
)
