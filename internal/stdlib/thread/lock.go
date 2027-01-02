// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _thread lock type and allocate_lock, pulled forward minimally for
// Lib/_strptime.py's module-level cache lock. Phase 67 owns the full locking
// and thread semantics.

package thread

import (
	"sync"
	"time"

	"github.com/go-python/gpython/internal/pytypes"
)

// lockType is the _thread.LockType type object.
var lockType = pytypes.NewTypeInModule("LockType", "_thread",
	"A lock object is a synchronization primitive.  To create a lock,\ncall the PyThread_allocate_lock() function.  Methods are:\n\nacquire(), release(), locked()")

// threadLock is a minimal mutex-backed lock.
type threadLock struct {
	mu     sync.Mutex
	locked bool
}

// Type returns _thread.LockType.
func (l *threadLock) Type() *pytypes.Type { return lockType }

// lockNew implements LockType().
func lockNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "LockType() takes no arguments")
	}
	return &threadLock{}, nil
}

// allocateLockMethod implements _thread.allocate_lock().
func allocateLockMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "allocate_lock() takes no arguments")
	}
	return &threadLock{}, nil
}

// lockBoolArg reads an optional truthiness argument defaulting to def.
func lockBoolArg(obj pytypes.Object, def bool) (bool, error) {
	if obj == nil {
		return def, nil
	}
	b, err := pytypes.ObjectIsTrue(obj)
	if err != nil {
		return false, err
	}
	return b, nil
}

// lockAcquire implements LockType.acquire(blocking=True, timeout=-1).
func lockAcquire(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	l, ok := self.(*threadLock)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'acquire' for '_thread.lock' objects doesn't apply to a '%s' object",
			self.Type().Name)
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"acquire() takes at most 2 positional arguments (%d given)", len(args))
	}
	blocking := true
	var timeoutObj pytypes.Object
	for i, arg := range args {
		if i == 0 {
			b, err := lockBoolArg(arg, true)
			if err != nil {
				return nil, err
			}
			blocking = b
		} else {
			timeoutObj = arg
		}
	}
	if v, ok := kwargs.Get("blocking"); ok {
		b, err := lockBoolArg(v, true)
		if err != nil {
			return nil, err
		}
		blocking = b
	}
	if v, ok := kwargs.Get("timeout"); ok {
		timeoutObj = v
	}
	if timeoutObj != nil && timeoutObj != pytypes.None {
		timeout, ok := timeoutObj.(pytypes.Float)
		if !ok {
			if n, isInt := timeoutObj.(pytypes.Int); isInt {
				timeout = pytypes.Float(n)
			} else {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"'%s' object cannot be interpreted as an integer", timeoutObj.Type().Name)
			}
		}
		if timeout < 0 {
			blocking = true
		} else if !blocking {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"can't specify a timeout for a non-blocking call")
		} else if timeout == 0 {
			return pytypes.NewBool(l.tryAcquire()), nil
		} else {
			if !l.tryAcquire() {
				deadline := time.Now().Add(time.Duration(float64(timeout) * float64(time.Second)))
				for !l.tryAcquire() {
					if time.Now().After(deadline) {
						return pytypes.False, nil
					}
					time.Sleep(time.Millisecond)
				}
			}
			return pytypes.True, nil
		}
	}
	if blocking {
		l.mu.Lock()
		l.locked = true
		return pytypes.True, nil
	}
	return pytypes.NewBool(l.tryAcquire()), nil
}

// tryAcquire attempts a non-blocking acquire.
func (l *threadLock) tryAcquire() bool {
	if !l.mu.TryLock() {
		return false
	}
	l.locked = true
	return true
}

// lockRelease implements LockType.release().
func lockRelease(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	l, ok := self.(*threadLock)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'release' for '_thread.lock' objects doesn't apply to a '%s' object",
			self.Type().Name)
	}
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "release() takes no arguments")
	}
	if !l.locked {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "release unlocked lock")
	}
	l.locked = false
	l.mu.Unlock()
	return pytypes.None, nil
}

// lockLockedMethod implements LockType.locked().
func lockLockedMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	l, ok := self.(*threadLock)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'locked' for '_thread.lock' objects doesn't apply to a '%s' object",
			self.Type().Name)
	}
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "locked() takes no arguments")
	}
	return pytypes.NewBool(l.locked), nil
}

// M__enter__ acquires the lock and returns it.
func (l *threadLock) M__enter__() (pytypes.Object, error) {
	l.mu.Lock()
	l.locked = true
	return l, nil
}

// M__exit__ releases the lock.
func (l *threadLock) M__exit__(excType, excValue, traceback pytypes.Object) (pytypes.Object, error) {
	if l.locked {
		l.locked = false
		l.mu.Unlock()
	}
	return pytypes.False, nil
}

// Interface checks for threadLock.
var (
	_ pytypes.I__enter__ = (*threadLock)(nil)
	_ pytypes.I__exit__  = (*threadLock)(nil)
)
