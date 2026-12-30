// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 23 py support: hidden fast-local varnames are skipped by
// Frame.FastToLocals/LocalsToFast, and the minimal traceback introspection
// surface (Exception.__traceback__, Frame.f_code, Code.co_name, traceback
// tb_next/tb_frame/tb_lineno aliases) reports the VM's traceback correctly.

package pytypes

import "testing"

// TestFrameFastToLocalsSkipsHiddenVarnames checks that a varname marked in
// Code.HiddenVarnames is never copied into the frame locals dict and that a
// user locals dict cannot write it back through LocalsToFast.
func TestFrameFastToLocalsSkipsHiddenVarnames(t *testing.T) {
	hidden := "<save>x#1"
	code := &Code{
		Varnames:       []string{"x", hidden},
		Nlocals:        2,
		Flags:          CO_OPTIMIZED | CO_NEWLOCALS,
		HiddenVarnames: map[string]bool{hidden: true},
	}
	allocation := make([]Object, 2)
	frame := &Frame{
		Code:       code,
		LocalVars:  Tuple(allocation),
		Localsplus: allocation,
		Locals:     NewStringDict(),
	}
	frame.LocalVars[0] = Int(7)
	frame.LocalVars[1] = Int(99)
	frame.FastToLocals()
	if got, ok := frame.Locals.Get("x"); !ok || got != Int(7) {
		t.Errorf("locals[x] = %#v (ok %v), want 7", got, ok)
	}
	if _, ok := frame.Locals.Get(hidden); ok {
		t.Errorf("locals contains hidden varname %q", hidden)
	}

	// A locals dict that happens to contain the hidden name must not change
	// the hidden fast local slot.
	locals := NewStringDict()
	locals.Set(hidden, Int(123))
	locals.Set("x", Int(8))
	frame.Locals = locals
	frame.LocalsToFast(true)
	if frame.LocalVars[0] != Int(8) {
		t.Errorf("LocalVars[x] = %#v, want 8", frame.LocalVars[0])
	}
	if frame.LocalVars[1] != Int(99) {
		t.Errorf("LocalVars[hidden] = %#v, want unchanged 99", frame.LocalVars[1])
	}
}

// TestTracebackIntrospectionProperties checks the properties added for the
// phase 23 traceback test: Frame.f_code, Code.co_name, Exception.__traceback__
// get/set and the traceback tb_next/tb_frame/tb_lineno aliases.
func TestTracebackIntrospectionProperties(t *testing.T) {
	code := &Code{Name: "caller"}
	frame := &Frame{Code: code}
	fcode, ok := FrameType.Dict.Get("f_code")
	if !ok {
		t.Fatal("Frame.f_code property not installed")
	}
	res, err := fcode.(*Property).Fget(frame)
	if err != nil {
		t.Fatalf("f_code Fget failed: %v", err)
	}
	if got, ok := res.(*Code); !ok || got != code {
		t.Errorf("f_code = %#v, want %p", res, code)
	}
	coName, ok := CodeType.Dict.Get("co_name")
	if !ok {
		t.Fatal("Code.co_name property not installed")
	}
	res, err = coName.(*Property).Fget(code)
	if err != nil {
		t.Fatalf("co_name Fget failed: %v", err)
	}
	if res != String("caller") {
		t.Errorf("co_name = %#v, want %q", res, "caller")
	}

	inner := NewTraceback(nil, frame, 3, 4)
	outer := NewTraceback(inner, frame, 5, 6)
	exc := &Exception{Base: ValueError, Args: Tuple{}, Dict: NewStringDict()}
	prop, ok := BaseException.Dict.Get("__traceback__")
	if !ok {
		t.Fatal("BaseException.__traceback__ property not installed")
	}
	p := prop.(*Property)
	res, err = p.Fget(exc)
	if err != nil || res != None {
		t.Errorf("unset __traceback__ = %#v (%v), want None", res, err)
	}
	if err := p.Fset(exc, outer); err != nil {
		t.Fatalf("__traceback__ Fset failed: %v", err)
	}
	res, err = p.Fget(exc)
	if err != nil || res != outer {
		t.Errorf("set __traceback__ = %#v (%v), want %#v", res, err, outer)
	}
	if err := p.Fset(exc, Int(1)); err == nil {
		t.Error("__traceback__ Fset accepted a non-traceback")
	}
	if err := p.Fset(exc, None); err != nil || exc.Traceback != nil {
		t.Errorf("__traceback__ Fset None = %v, Traceback = %#v", err, exc.Traceback)
	}

	for _, test := range []struct {
		name string
		want Object
	}{
		{"tb_next", inner},
		{"__tb_next__", inner},
	} {
		prop, ok := TracebackType.Dict.Get(test.name)
		if !ok {
			t.Errorf("traceback property %q not installed", test.name)
			continue
		}
		got, err := prop.(*Property).Fget(outer)
		if err != nil || got != test.want {
			t.Errorf("%s = %#v (%v), want %#v", test.name, got, err, test.want)
		}
	}
	for _, name := range []string{"tb_frame", "__tb_frame__"} {
		prop, ok := TracebackType.Dict.Get(name)
		if !ok {
			t.Errorf("traceback property %q not installed", name)
			continue
		}
		got, err := prop.(*Property).Fget(inner)
		if err != nil || got != frame {
			t.Errorf("%s = %#v (%v), want frame", name, got, err)
		}
	}
	for _, name := range []string{"tb_lineno", "__tb_lineno__"} {
		prop, ok := TracebackType.Dict.Get(name)
		if !ok {
			t.Errorf("traceback property %q not installed", name)
			continue
		}
		got, err := prop.(*Property).Fget(inner)
		if err != nil || got != Int(4) {
			t.Errorf("%s = %#v (%v), want 4", name, got, err)
		}
	}
}
