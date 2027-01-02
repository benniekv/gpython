// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Per-context handled-exception state behind bare raise across function calls.
//
// CPython keeps the currently handled exception in the thread state, so a
// bare `raise` inside a function called from an except block reraises the
// caller's exception (carried Lib/shutil.py's rmtree onexc hook relies on
// this). gpython's Vm carried the exception per frame, which lost it on a
// call; this map stores the active exception per Context, guarded because
// several contexts may run concurrently.

package pytypes

import "sync"

var (
	handledExcMu sync.Mutex
	handledExc   = map[Context]ExceptionInfo{}
)

// SetHandledException records info as ctx's currently handled exception.
// An empty ExceptionInfo clears the entry.
func SetHandledException(ctx Context, info ExceptionInfo) {
	if ctx == nil {
		return
	}
	handledExcMu.Lock()
	if info.Type == nil && info.Value == nil {
		delete(handledExc, ctx)
	} else {
		handledExc[ctx] = info
	}
	handledExcMu.Unlock()
}

// GetHandledException returns ctx's currently handled exception, or an empty
// ExceptionInfo when none is active.
func GetHandledException(ctx Context) ExceptionInfo {
	if ctx == nil {
		return ExceptionInfo{}
	}
	handledExcMu.Lock()
	defer handledExcMu.Unlock()
	return handledExc[ctx]
}
