// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 59 prerequisite helpers in pytypes: percent
// mapping formatting, dict pairs, tuple subclass comparisons, repr
// validation plumbing, object getstate/reduce_ex and bytearray.copy.

package pytypes

import (
	"strings"
	"testing"
)

// TestPercentMappingDirect exercises the mapping-key formatting branches.
func TestPercentMappingDirect(t *testing.T) {
	m := NewStringDict()
	m.Set("a", Int(1))
	got, err := stringMod(String("%(a)s"), m)
	if err != nil || got != String("1") {
		t.Errorf("stringMod mapping = %v, %v", got, err)
	}
	if _, err := stringMod(String("%(a)s"), Tuple{Int(1)}); err == nil {
		t.Error("tuple accepted for mapping key")
	}
	if _, err := stringMod(String("%(a)s %s"), m); err == nil {
		t.Error("mixed mapping and positional accepted")
	}
	if _, err := stringMod(String("%(a)"), m); err == nil {
		t.Error("unterminated mapping key accepted")
	}
	if _, err := stringMod(String("%(a)*s"), m); err == nil {
		t.Error("star width with mapping key accepted")
	}
	if _, err := stringMod(String("%(missing)s"), m); err == nil {
		t.Error("missing key accepted")
	}
	// Width and precision star forms.
	if out, err := stringMod(String("%*.*f"), Tuple{Int(8), Int(2), Float(3.14159)}); err != nil || out != String("    3.14") {
		t.Errorf("star width/precision = %v, %v", out, err)
	}
	if out, err := stringMod(String("%*s"), Tuple{Int(-3), String("a")}); err != nil || out != String("a  ") {
		t.Errorf("negative star width = %v, %v", out, err)
	}
	if _, err := stringMod(String("%*s"), Tuple{String("x"), String("a")}); err == nil {
		t.Error("non-int star width accepted")
	}
	if _, err := stringMod(String("%.*f"), Tuple{String("x"), Float(1)}); err == nil {
		t.Error("non-int star precision accepted")
	}
	if _, err := stringMod(String("%s %s"), Tuple{Int(1)}); err == nil || !strings.Contains(err.Error(), "not enough arguments") {
		t.Errorf("too few args error = %v", err)
	}
	if _, err := stringMod(String("abc"), Int(1)); err == nil || !strings.Contains(err.Error(), "not all arguments converted") {
		t.Errorf("leftover arg error = %v", err)
	}
	if percentMappingArg(Int(1)) || !percentMappingArg(m) {
		t.Error("percentMappingArg wrong")
	}
}

// TestDictPairsDirect checks non-string keys and malformed pair errors.
func TestDictPairsDirect(t *testing.T) {
	list := NewListFromItems([]Object{Tuple{Int(1), Int(2)}})
	out, err := DictNew(StringDictType, Tuple{list}, StringDict{})
	if err != nil {
		t.Fatalf("DictNew pairs failed: %v", err)
	}
	dict := out.(StringDict)
	if item, ok, err := dict.GetObject(Int(1)); err != nil || !ok || item != Object(Int(2)) {
		t.Errorf("dict pair entry = %v, %v, %v", item, ok, err)
	}
	if _, err := DictNew(StringDictType, Tuple{NewListFromItems([]Object{Tuple{Int(1)}})}, StringDict{}); err == nil {
		t.Error("one-element pair accepted")
	}
	if _, err := DictNew(StringDictType, Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{}); err == nil {
		t.Error("non-sequence pair accepted")
	}
}

// TestTupleSubclassComparisonsDirect checks the tuple rich compare dunders on
// bound tuple and tuple subclass receivers.
func TestTupleSubclassComparisonsDirect(t *testing.T) {
	a := Tuple{Int(1), Int(2)}
	b := Tuple{Int(1), Int(3)}
	if got, err := tupleDunderEq(a, Tuple{b}); err != nil || got != False {
		t.Errorf("tupleDunderEq = %v, %v", got, err)
	}
	if got, err := tupleDunderEq(a, Tuple{Tuple{Int(1), Int(2)}}); err != nil || got != True {
		t.Errorf("tupleDunderEq equal = %v, %v", got, err)
	}
	if got, err := tupleDunderLt(a, Tuple{b}); err != nil || got != True {
		t.Errorf("tupleDunderLt = %v, %v", got, err)
	}
	if got, err := tupleDunderLe(a, Tuple{b}); err != nil || got != True {
		t.Errorf("tupleDunderLe = %v, %v", got, err)
	}
	if got, err := tupleDunderGt(b, Tuple{a}); err != nil || got != True {
		t.Errorf("tupleDunderGt = %v, %v", got, err)
	}
	if got, err := tupleDunderGe(a, Tuple{b}); err != nil || got != False {
		t.Errorf("tupleDunderGe = %v, %v", got, err)
	}
	if got, err := tupleDunderLt(a, Tuple{Int(1)}); err != nil || got != NotImplemented {
		t.Errorf("tupleDunderLt non-tuple = %v, %v", got, err)
	}
	if _, err := tupleDunderEq(a, nil); err == nil {
		t.Error("tupleDunderEq with no argument succeeded")
	}
}

// TestModulePickleAndByteArrayCopyDirect checks module pickle refusal and
// bytearray.copy.
func TestModulePickleAndByteArrayCopyDirect(t *testing.T) {
	ba := &ByteArray{data: []byte("abc")}
	cp, err := byteArrayCopy(ba, Tuple{})
	if err != nil {
		t.Fatalf("byteArrayCopy failed: %v", err)
	}
	if got := cp.(*ByteArray); string(got.data) != "abc" || got == ba {
		t.Errorf("byteArrayCopy = %v", got)
	}
	if _, err := byteArrayCopy(nil, Tuple{ba}); err != nil {
		t.Errorf("unbound byteArrayCopy = %v", err)
	}
	if _, err := byteArrayCopy(ba, Tuple{Int(1)}); err == nil {
		t.Error("byteArrayCopy extra argument accepted")
	}
	if _, err := byteArrayCopy(String("x"), Tuple{}); err == nil {
		t.Error("byteArrayCopy non-bytearray accepted")
	}
	if _, err := moduleReduceError(&Module{}, Tuple{}); err == nil || !IsException(TypeError, err) {
		t.Errorf("moduleReduceError = %v, want TypeError", err)
	}
}

// TestObjectStateAndReprHelpersDirect checks object.__getstate__ and
// InstallReprMethod on a fresh type.
func TestObjectStateAndReprHelpersDirect(t *testing.T) {
	if got, err := objectDunderGetState(None, Tuple{}); err != nil || got != Object(None) {
		t.Errorf("objectDunderGetState(None) = %v, %v", got, err)
	}
	if _, err := objectDunderGetState(None, Tuple{Int(1)}); err == nil {
		t.Error("objectDunderGetState extra argument accepted")
	}
	if _, err := objectNewObj(nil, Tuple{}); err == nil {
		t.Error("objectNewObj missing cls accepted")
	}
	if _, err := objectNewObj(nil, Tuple{Int(1)}); err == nil {
		t.Error("objectNewObj non-type accepted")
	}
	ty := NewType("phase59test", "")
	InstallReprMethod(ty)
	if _, ok := ty.Dict.Get("__repr__"); !ok {
		t.Error("InstallReprMethod did not install __repr__")
	}
	InstallReprMethod(ty) // idempotent
	if got, err := reprReceiver(String("abc")); err != nil || got != String("'abc'") {
		t.Errorf("reprReceiver(String) = %v, %v", got, err)
	}
	if got, err := reprReceiver(NewType("unnamed", "")); err != nil || got == nil {
		t.Errorf("reprReceiver(Type) = %v, %v", got, err)
	}
	if _, err := objectReconstruct(nil, Tuple{}); !IsException(TypeError, err) {
		t.Errorf("objectReconstruct arity = %v, want TypeError", err)
	}
	if _, err := objectReconstruct(nil, Tuple{Int(1), ObjectType, None}); !IsException(TypeError, err) {
		t.Errorf("objectReconstruct non-type cls = %v, want TypeError", err)
	}
	if _, err := objectReconstruct(nil, Tuple{ListType, Int(1), None}); !IsException(TypeError, err) {
		t.Errorf("objectReconstruct non-type base = %v, want TypeError", err)
	}
	reconType := NewType("ReconTest", "")
	newMethod := MustNewMethod("__new__", func(self Object, args Tuple) (Object, error) {
		return NewStringDict(), nil
	}, 0, "test __new__")
	reconType.Dict.Set("__new__", newMethod)
	if obj, err := objectReconstruct(nil, Tuple{reconType, ObjectType, None}); err != nil || obj == nil {
		t.Errorf("objectReconstruct object base = %v, %v", obj, err)
	}
	if _, err := objectReconstruct(nil, Tuple{reconType, reconType, None}); err != nil {
		t.Errorf("objectReconstruct custom base = %v", err)
	}
}
