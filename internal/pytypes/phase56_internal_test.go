// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the phase 56 pytypes helpers.

package pytypes

import (
	"strings"
	"testing"
)

// TestPhase56IdentityAndDictObjects covers IsIdentical, objectIdentical, the
// non-string key helpers of StringDict and the string-only os.environ mode.
func TestPhase56IdentityAndDictObjects(t *testing.T) {
	tup := Tuple{Int(1)}
	if !IsIdentical(tup, tup) {
		t.Error("same tuple is not identical")
	}
	if IsIdentical(Tuple{Int(1)}, Tuple{Int(1)}) {
		t.Error("different tuple values compared identical")
	}
	if objectIdentical(Int(1), String("1")) {
		t.Error("different types compared identical")
	}
	if !objectIdentical(Int(1), Int(1)) {
		t.Error("same comparable value not identical")
	}

	d := NewStringDict()
	if err := d.SetObject(Int(4), String("four")); err != nil {
		t.Fatalf("SetObject(4) failed: %v", err)
	}
	if v, ok, err := d.GetObject(Int(4)); err != nil || !ok || v != Object(String("four")) {
		t.Errorf("GetObject(4) = %v, %v, %v", v, ok, err)
	}
	if ok, err := d.ContainsObject(Int(4)); err != nil || !ok {
		t.Errorf("ContainsObject(4) = %v, %v", ok, err)
	}
	if ok, err := d.DeleteObject(Int(4)); err != nil || !ok {
		t.Errorf("DeleteObject(4) = %v, %v", ok, err)
	}
	if ok, err := d.DeleteObject(Int(4)); err != nil || ok {
		t.Errorf("DeleteObject(4) second = %v, %v", ok, err)
	}
	if err := d.SetObject(NewList(), Int(1)); err == nil {
		t.Error("unhashable list key was accepted")
	}
	if keysEqual(Int(1), Int(2)) || !keysEqual(Int(1), Int(1)) {
		t.Error("keysEqual int mismatch")
	}

	restricted := NewStringDict()
	restricted.Set("A", String("1"))
	restricted.RestrictKeysToString()
	if err := restricted.SetObject(Int(1), None); err == nil || !IsException(KeyError, err) {
		t.Errorf("restricted SetObject(int) error = %v, want KeyError", err)
	}
	if _, _, err := restricted.GetObject(Int(1)); err == nil || !IsException(KeyError, err) {
		t.Errorf("restricted GetObject(int) error = %v, want KeyError", err)
	}
	if _, err := restricted.DeleteObject(Int(1)); err == nil || !IsException(KeyError, err) {
		t.Errorf("restricted DeleteObject(int) error = %v, want KeyError", err)
	}
}

// TestPhase56ScalarOps covers the int and str scalar dunder implementations.
func TestPhase56ScalarOps(t *testing.T) {
	if v, err := scalarDunderInt(Int(5), nil); err != nil || v != Object(Int(5)) {
		t.Errorf("__int__(5) = %v, %v", v, err)
	}
	if v, err := scalarDunderInt(nil, Tuple{Int(6)}); err != nil || v != Object(Int(6)) {
		t.Errorf("unbound __int__(6) = %v, %v", v, err)
	}
	if _, err := scalarDunderInt(Int(5), Tuple{Int(1)}); err == nil {
		t.Error("__int__ with an argument succeeded")
	}
	if v, err := scalarDunderIndex(Int(5), nil); err != nil || v != Object(Int(5)) {
		t.Errorf("__index__(5) = %v, %v", v, err)
	}
	if _, err := scalarDunderIndex(Int(5), Tuple{Int(1)}); err == nil {
		t.Error("__index__ with an argument succeeded")
	}
	if v, err := scalarDunderHash(String("a"), nil); err != nil || v == nil {
		t.Errorf("__hash__('a') = %v, %v", v, err)
	}
	if _, err := scalarDunderHash(Int(1), Tuple{Int(1)}); err == nil {
		t.Error("__hash__ with an argument succeeded")
	}
	if v, err := scalarDunderBool(Int(0), nil); err != nil || v != Object(False) {
		t.Errorf("__bool__(0) = %v, %v", v, err)
	}
	if v, err := scalarDunderBool(Int(2), nil); err != nil || v != Object(True) {
		t.Errorf("__bool__(2) = %v, %v", v, err)
	}
	if _, err := scalarDunderBool(Int(1), Tuple{Int(1)}); err == nil {
		t.Error("__bool__ with an argument succeeded")
	}
	if v, err := strDunderLen(String("abc"), nil); err != nil || v != Object(Int(3)) {
		t.Errorf("__len__('abc') = %v, %v", v, err)
	}
	if _, err := strDunderLen(String("abc"), Tuple{Int(1)}); err == nil {
		t.Error("__len__ with an argument succeeded")
	}
	if _, err := strDunderLen(Int(1), nil); err == nil {
		t.Error("str.__len__ on an int succeeded")
	}
	if got := scalarString(String("x")); got != String("x") {
		t.Errorf("scalarString = %q", got)
	}
}

// TestPhase56AbstractCheck covers checkAbstract and FormatAbstractMethods.
func TestPhase56AbstractCheck(t *testing.T) {
	cls := NewType("A", "")
	if err := checkAbstract(cls); err != nil {
		t.Errorf("checkAbstract with no methods = %v, want nil", err)
	}
	empty := NewFrozenSetFromItems(nil)
	cls.Dict.Set("__abstractmethods__", empty)
	if err := checkAbstract(cls); err != nil {
		t.Errorf("checkAbstract with empty frozenset = %v, want nil", err)
	}
	item := NewFrozenSetFromItems([]Object{String("g"), String("f")})
	cls.Dict.Set("__abstractmethods__", item)
	err := checkAbstract(cls)
	if err == nil || !strings.Contains(err.Error(), "abstract methods 'f', 'g'") {
		t.Errorf("checkAbstract error = %v", err)
	}
	one := NewFrozenSetFromItems([]Object{String("f")})
	cls.Dict.Set("__abstractmethods__", one)
	if err := checkAbstract(cls); err == nil || !strings.Contains(err.Error(), "abstract method 'f'") {
		t.Errorf("checkAbstract singular error = %v", err)
	}
	cls.Dict.Set("__abstractmethods__", NewSetFromItems([]Object{String("f")}))
	if err := checkAbstract(cls); err == nil {
		t.Error("checkAbstract with set succeeded")
	}
	if got := FormatAbstractMethods(item); got != "[f g]" {
		t.Errorf("FormatAbstractMethods = %q, want [f g]", got)
	}
	cls.Dict.Set("__abstractmethods__", Int(1))
	if err := checkAbstract(cls); err != nil {
		t.Errorf("checkAbstract with non-set = %v, want nil", err)
	}
}

// TestPhase56VirtualUnregister and metaclass repr helpers cover
// UnregisterVirtualSubclass, callMetaclassMethod and typeDunderStr.
func TestPhase56VirtualUnregister(t *testing.T) {
	base := NewType("B", "")
	sub := NewType("S", "")
	RegisterVirtualSubclass(base, sub)
	if !sub.IsSubtype(base) {
		t.Error("registered virtual subclass not a subtype")
	}
	UnregisterVirtualSubclass(base, sub)
	if sub.IsSubtype(base) {
		t.Error("unregistered virtual subclass still a subtype")
	}
	UnregisterVirtualSubclass(base, sub)
	UnregisterVirtualSubclass(nil, sub)
	if out, ok, err := callMetaclassMethod(ListType, "__repr__", nil, NewStringDict()); !ok || err != nil || out != Object(String("<class 'list'>")) {
		t.Errorf("callMetaclassMethod(list, __repr__) = %v, %v, %v", out, ok, err)
	}
	if out, err := typeDunderStr(TypeType, nil); err != nil || out != Object(String("<class 'type'>")) {
		t.Errorf("typeDunderStr(type) = %v, %v", out, err)
	}
}

// TestPhase56FrameStack covers PushFrame, PopFrame and FrameAtDepth.
func TestPhase56FrameStack(t *testing.T) {
	ctx := &fakePhase56Context{}
	f1 := &Frame{Context: ctx}
	f2 := &Frame{Context: ctx}
	PushFrame(f1)
	PushFrame(f2)
	if got, ok := FrameAtDepth(ctx, 0); !ok || got != f2 {
		t.Errorf("depth 0 = %v, %v", got, ok)
	}
	if got, ok := FrameAtDepth(ctx, 1); !ok || got != f1 {
		t.Errorf("depth 1 = %v, %v", got, ok)
	}
	if _, ok := FrameAtDepth(ctx, 2); ok {
		t.Error("depth past stack succeeded")
	}
	PopFrame(f2)
	PopFrame(f1)
	PopFrame(f1)
	if _, ok := FrameAtDepth(ctx, 0); ok {
		t.Error("stack not empty after pops")
	}
	if _, ok := FrameAtDepth(nil, 0); ok {
		t.Error("nil context succeeded")
	}
	PushFrame(nil)
	PopFrame(nil)
}

// TestPhase56CodeAttrs covers codeNameTuple and code property reads.
func TestPhase56CodeAttrs(t *testing.T) {
	if got := codeNameTuple([]string{"a", "b"}); len(got) != 2 || got[0] != Object(String("a")) {
		t.Errorf("codeNameTuple = %v", got)
	}
	co := &Code{Argcount: 2, Kwonlyargcount: 1, Posonlyargcount: 1, Nlocals: 3,
		Stacksize: 4, Flags: 5, Code: "x", Filename: "f.py", Name: "fn",
		Firstlineno: 7, Lnotab: "l", Freevars: []string{"fv"},
		Cellvars: []string{"cv"}, Names: []string{"nm"}, Varnames: []string{"a", "b"}}
	for _, name := range []string{"co_filename", "co_lnotab", "co_code", "co_argcount",
		"co_posonlyargcount", "co_kwonlyargcount", "co_nlocals", "co_stacksize",
		"co_flags", "co_firstlineno", "co_freevars", "co_cellvars", "co_names",
		"co_varnames", "co_consts", "co_name"} {
		if _, err := GetAttrString(co, name); err != nil {
			t.Errorf("code.%s failed: %v", name, err)
		}
	}
}

// fakePhase56Context is a comparable Context placeholder for frame stack tests.
type fakePhase56Context struct{ Context }
