// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// SRE matching state and its construction, the Go counterpart of SRE_STATE
// and state_init/state_reset/state_fini in Modules/_sre/sre.c.

package sre

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// maxRepeat is CPython's SRE_MAXREPEAT (the all-ones SRE_CODE value) and
// maxGroups is SRE_MAXGROUPS (INT32_MAX / 2 on 64-bit hosts).
const (
	maxRepeat = 0xffffffff
	maxGroups = 1073741823
)

// sreRepeat is one active repeat context, the counterpart of SRE_REPEAT in
// sre.h. pattern is the skip-word index in the code array, or -1 for a
// possessive repeat. lastPtr is the saved input position for zero-width match
// protection, or -1 when unset.
type sreRepeat struct {
	count   int
	pattern int
	lastPtr int
	prev    *sreRepeat
}

// markSnapshot is one saved copy of the mark array pushed for backtracking.
type markSnapshot struct {
	values []int
}

// sreState is the matching state for one subject operation. chars holds the
// subject as code points for str or bytes values for bytes-like subjects.
type sreState struct {
	chars       []uint32
	length      int
	subject     pytypes.Object
	isBytes     bool
	start       int
	end         int
	ptr         int
	pos         int
	endpos      int
	matchAll    bool
	mustAdvance bool

	lastmark  int
	lastindex int
	mark      []int
	repeat    *sreRepeat
	markSnaps []markSnapshot
}

// sreBuffer is implemented by gpython's bytes-like objects (bytearray and
// memoryview) that _sre accepts as a subject or pattern.
type sreBuffer interface {
	// SreBuffer returns the raw bytes viewed by the object.
	SreBuffer() []byte
}

// reset implements state_reset: clears the captured mark state, the active
// repeat context and the backtracking data stack.
func (st *sreState) reset() {
	st.lastmark = -1
	st.lastindex = -1
	st.repeat = nil
	st.markSnaps = st.markSnaps[:0]
}

// markPush saves the first n+1 mark entries, matching MARK_PUSH.
func (st *sreState) markPush(n int) {
	if n < 0 {
		return
	}
	vals := make([]int, n+1)
	copy(vals, st.mark[:n+1])
	st.markSnaps = append(st.markSnaps, markSnapshot{values: vals})
}

// markPopKeep restores the first n+1 mark entries without dropping the
// snapshot, matching MARK_POP_KEEP.
func (st *sreState) markPopKeep(n int) {
	if n < 0 {
		return
	}
	snap := st.markSnaps[len(st.markSnaps)-1]
	copy(st.mark[:n+1], snap.values)
}

// markPop restores and drops the top mark snapshot, matching MARK_POP.
func (st *sreState) markPop(n int) {
	if n < 0 {
		return
	}
	snap := st.markSnaps[len(st.markSnaps)-1]
	copy(st.mark[:n+1], snap.values)
	st.markSnaps = st.markSnaps[:len(st.markSnaps)-1]
}

// markPopDiscard drops the top mark snapshot without restoring it, matching
// MARK_POP_DISCARD.
func (st *sreState) markPopDiscard(n int) {
	if n < 0 {
		return
	}
	st.markSnaps = st.markSnaps[:len(st.markSnaps)-1]
}

// stateInit prepares state for matching pattern against string with the
// [start, end] slice CPython's state_init uses (pos/endpos clamped to the
// subject length). It mirrors getstring and the type checks of sre.c.
func stateInit(pattern *Pattern, stringObj pytypes.Object, start, end int) (*sreState, error) {
	st := &sreState{
		subject:   stringObj,
		lastmark:  -1,
		lastindex: -1,
	}
	switch s := stringObj.(type) {
	case pytypes.String:
		runes := []rune(string(s))
		st.chars = make([]uint32, len(runes))
		for i, r := range runes {
			st.chars[i] = uint32(r)
		}
		st.length = len(runes)
		st.isBytes = false
	case pytypes.Bytes:
		data := []byte(s)
		st.chars = make([]uint32, len(data))
		for i, b := range data {
			st.chars[i] = uint32(b)
		}
		st.length = len(data)
		st.isBytes = true
	default:
		if buf, ok := stringObj.(sreBuffer); ok {
			data := buf.SreBuffer()
			st.chars = make([]uint32, len(data))
			for i, b := range data {
				st.chars[i] = uint32(b)
			}
			st.length = len(data)
			st.isBytes = true
		} else {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"expected string or bytes-like object, got '%s'", stringObj.Type().Name)
		}
	}
	if st.isBytes && pattern.isBytes == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"cannot use a string pattern on a bytes-like object")
	}
	if !st.isBytes && pattern.isBytes > 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"cannot use a bytes pattern on a string-like object")
	}
	if start < 0 {
		start = 0
	} else if start > st.length {
		start = st.length
	}
	if end < 0 {
		end = 0
	} else if end > st.length {
		end = st.length
	}
	st.start = start
	st.end = end
	st.ptr = start
	st.pos = start
	st.endpos = end
	st.mark = make([]int, pattern.groups*2)
	for i := range st.mark {
		st.mark[i] = -1
	}
	return st, nil
}

// slice returns a Python str or bytes slice of the subject from start to end
// character offsets, matching getslice.
func (st *sreState) slice(start, end int) pytypes.Object {
	if st.isBytes {
		out := make([]byte, end-start)
		for i := start; i < end; i++ {
			out[i-start] = byte(st.chars[i])
		}
		return pytypes.Bytes(out)
	}
	runes := make([]rune, end-start)
	for i := start; i < end; i++ {
		runes[i-start] = rune(st.chars[i])
	}
	return pytypes.String(string(runes))
}

// getSlice returns a slice of the original subject with CPython's identity
// shortcut for the whole bytes object.
func (st *sreState) getSlice(subject pytypes.Object, start, end int) pytypes.Object {
	if st.isBytes {
		if b, ok := subject.(pytypes.Bytes); ok && start == 0 && end == len(b) {
			return b
		}
		return st.slice(start, end)
	}
	return st.slice(start, end)
}

// stateGetSlice implements state_getslice for a 1-based group index. When the
// group did not participate, it returns an empty string/bytes if empty is
// true and None otherwise.
func (st *sreState) stateGetSlice(index int, subject pytypes.Object, empty bool) (pytypes.Object, error) {
	idx := (index - 1) * 2
	var i, j int
	if subject == nil || subject == pytypes.None || idx >= st.lastmark ||
		idx >= len(st.mark) || st.mark[idx] < 0 || st.mark[idx+1] < 0 {
		if empty {
			i, j = 0, 0
		} else {
			return pytypes.None, nil
		}
	} else {
		i = st.mark[idx]
		j = st.mark[idx+1]
		if i > j {
			return nil, pytypes.ExceptionNewf(pytypes.SystemError,
				"The span of capturing group is wrong, please report a bug for the re module.")
		}
	}
	return st.getSlice(subject, i, j), nil
}

// maxSsize is Python's sys.maxsize used as the default endpos.
const maxSsize = math.MaxInt64
