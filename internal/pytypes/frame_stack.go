// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Active Python frame stack for sys._getframe.
//
// gpython runs each Context in its own goroutine and enters a frame through
// RunFrame, so the active frames per Context form a stack. sys._getframe(depth)
// indexes from the top of that stack (depth 0 is the currently executing
// Python frame). The stack is guarded by a mutex because several contexts may
// run concurrently.

package pytypes

import "sync"

var (
	frameStackMu sync.Mutex
	frameStacks  = map[Context][]*Frame{}
)

// PushFrame pushes f onto its context's active frame stack.
func PushFrame(f *Frame) {
	if f == nil || f.Context == nil {
		return
	}
	frameStackMu.Lock()
	frameStacks[f.Context] = append(frameStacks[f.Context], f)
	frameStackMu.Unlock()
}

// PopFrame removes f from the top of its context's active frame stack.
func PopFrame(f *Frame) {
	if f == nil || f.Context == nil {
		return
	}
	frameStackMu.Lock()
	stack := frameStacks[f.Context]
	if len(stack) > 0 && stack[len(stack)-1] == f {
		stack = stack[:len(stack)-1]
	} else {
		// Defensive removal if frames were unwound out of order.
		for i := len(stack) - 1; i >= 0; i-- {
			if stack[i] == f {
				stack = append(stack[:i], stack[i+1:]...)
				break
			}
		}
	}
	if len(stack) == 0 {
		delete(frameStacks, f.Context)
	} else {
		frameStacks[f.Context] = stack
	}
	frameStackMu.Unlock()
}

// FrameAtDepth returns the frame depth frames below the top of ctx's active
// frame stack. Depth 0 is the top (most recently entered) frame. ok is false
// when depth is negative or beyond the stack.
func FrameAtDepth(ctx Context, depth int) (frame *Frame, ok bool) {
	if ctx == nil || depth < 0 {
		return nil, false
	}
	frameStackMu.Lock()
	defer frameStackMu.Unlock()
	stack := frameStacks[ctx]
	if depth >= len(stack) {
		return nil, false
	}
	return stack[len(stack)-1-depth], true
}
