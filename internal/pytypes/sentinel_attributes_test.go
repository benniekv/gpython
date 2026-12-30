// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 35 sentinel instance attributes, mutability, dunder
// helpers and union operators (PEP 661).

package pytypes

import (
	"strings"
	"testing"
)

// TestSentinelAttributesAndMutability checks the measured attribute surface,
// writable __module__, readonly __name__/__doc__, no instance dictionary and
// the builtin type immutability error.
func TestSentinelAttributesAndMutability(t *testing.T) {
	s := sentinelTestNew(t, Tuple{String("MISSING")}, NewStringDict())
	if got, err := GetAttrString(s, "__name__"); err != nil || got != String("MISSING") {
		t.Errorf("__name__ = %v, %v", got, err)
	}
	if got, err := GetAttrString(s, "__doc__"); err != nil || got != String(sentinelDoc) {
		t.Errorf("__doc__ = %v, %v", got, err)
	}
	if got, err := GetAttrString(s, "__class__"); err != nil || got != Object(SentinelType) {
		t.Errorf("__class__ = %v, %v", got, err)
	}
	_, err := GetAttrString(s, "__qualname__")
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object has no attribute '__qualname__'")
	_, err = GetAttrString(s, "__dict__")
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object has no attribute '__dict__'")
	_, err = GetAttrString(s, "missing")
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object has no attribute 'missing'")

	_, err = SetAttrString(s, "attribute", String("value"))
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object has no attribute 'attribute' and no __dict__ for setting new attributes")
	sentinelTestWantError(t, DeleteAttrString(s, "attribute"), "AttributeError", "'sentinel' object has no attribute 'attribute' and no __dict__ for setting new attributes")
	_, err = SetAttrString(s, "__name__", String("CHANGED"))
	sentinelTestWantError(t, err, "AttributeError", "readonly attribute")
	sentinelTestWantError(t, DeleteAttrString(s, "__name__"), "AttributeError", "readonly attribute")
	_, err = SetAttrString(s, "__doc__", String("x"))
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object attribute '__doc__' is read-only")
	sentinelTestWantError(t, DeleteAttrString(s, "__doc__"), "AttributeError", "'sentinel' object attribute '__doc__' is read-only")
	_, err = SetAttrString(s, "__class__", IntType)
	sentinelTestWantError(t, err, "TypeError", "__class__ assignment only supported for mutable types or ModuleType subclasses")
	sentinelTestWantError(t, DeleteAttrString(s, "__class__"), "TypeError", "can't delete __class__ attribute")

	// __module__ is writable and deletable exactly once.
	if _, err := SetAttrString(s, "__module__", String("changed")); err != nil {
		t.Fatalf("set __module__ failed: %v", err)
	}
	if got, _ := GetAttrString(s, "__module__"); got != String("changed") {
		t.Errorf("__module__ = %v, want changed", got)
	}
	if err := DeleteAttrString(s, "__module__"); err != nil {
		t.Fatalf("delete __module__ failed: %v", err)
	}
	_, err = GetAttrString(s, "__module__")
	sentinelTestWantError(t, err, "AttributeError", "'sentinel' object has no attribute '__module__'")
	sentinelTestWantError(t, DeleteAttrString(s, "__module__"), "AttributeError", "__module__")

	// The sentinel type object and builtin types are immutable.
	_, err = SetAttrString(SentinelType, "attribute", String("value"))
	sentinelTestWantError(t, err, "TypeError", "cannot set 'attribute' attribute of immutable type 'sentinel'")
	_, err = SetAttrString(IntType, "foo", Int(1))
	sentinelTestWantError(t, err, "TypeError", "cannot set 'foo' attribute of immutable type 'int'")
	sentinelTestWantError(t, DeleteAttrString(SentinelType, "attribute"), "TypeError", "cannot set 'attribute' attribute of immutable type 'sentinel'")
	// The immutability helper ignores non-types and heap classes.
	if err := immutableTypeAttrError(Int(1), "x"); err != nil {
		t.Errorf("immutableTypeAttrError(instance) = %v, want nil", err)
	}
	heap := NewType("sentinelTestHeap", "")
	heap.Flags |= TPFLAGS_HEAPTYPE
	if err := immutableTypeAttrError(heap, "x"); err != nil {
		t.Errorf("immutableTypeAttrError(heap) = %v, want nil", err)
	}
}

// TestSentinelDunderMethods exercises each exposed dunder method, its
// measured argument-count and type errors, and the copy/reduce helpers.
func TestSentinelDunderMethods(t *testing.T) {
	s := sentinelTestNew(t, Tuple{String("MISSING")}, NewStringDict())
	if got, err := sentinelTestCall(t, s, "__repr__", Tuple{}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__repr__ = %v, %v", got, err)
	}
	if got, err := sentinelTestCall(t, s, "__str__", Tuple{}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__str__ = %v, %v", got, err)
	}
	_, err := sentinelTestCall(t, s, "__repr__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 0 arguments, got 1")
	_, err = sentinelTestCall(t, s, "__repr__", Tuple{}, NewStringDictFromItems(DictItem{"x", Int(1)}))
	sentinelTestWantError(t, err, "TypeError", "takes no keyword arguments")

	_, err = sentinelTestCall(t, s, "__hash__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 0 arguments, got 1")
	_, err = sentinelTestCall(t, s, "__eq__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	_, err = sentinelTestCall(t, s, "__ne__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	for _, name := range []string{"__lt__", "__le__", "__gt__", "__ge__"} {
		if got, err := sentinelTestCall(t, s, name, Tuple{s}, NewStringDict()); err != nil || got != Object(NotImplemented) {
			t.Errorf("%s = %v, %v, want NotImplemented", name, got, err)
		}
	}
	if _, err := sentinelTestCall(t, s, "__lt__", Tuple{}, NewStringDict()); err == nil {
		t.Error("__lt__() succeeded, want TypeError")
	} else {
		sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	}
	if _, err := sentinelTestCall(t, s, "__ror__", Tuple{}, NewStringDict()); err == nil {
		t.Error("__ror__() succeeded, want TypeError")
	} else {
		sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	}
	if _, err := sentinelTestCall(t, s, "__delattr__", Tuple{String("__module__")}, NewStringDict()); err != nil {
		t.Errorf("__delattr__('__module__') failed: %v", err)
	}
	_, err = sentinelTestCall(t, s, "__getattribute__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	_, err = sentinelTestCall(t, s, "__getattribute__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "attribute name must be string, not 'int'")
	if got, err := sentinelTestCall(t, s, "__getattribute__", Tuple{String("__name__")}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__getattribute__('__name__') = %v, %v", got, err)
	}
	_, err = sentinelTestCall(t, s, "__setattr__", Tuple{String("x")}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "__setattr__ expected 2 arguments, got 1")
	_, err = sentinelTestCall(t, s, "__setattr__", Tuple{String("x"), Int(1)}, NewStringDictFromItems(DictItem{"k", Int(1)}))
	sentinelTestWantError(t, err, "TypeError", "__setattr__() takes no keyword arguments")
	_, err = sentinelTestCall(t, s, "__setattr__", Tuple{Int(1), Int(2)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "attribute name must be string, not 'int'")
	_, err = sentinelTestCall(t, s, "__delattr__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	_, err = sentinelTestCall(t, s, "__delattr__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "attribute name must be string, not 'int'")

	if got, err := sentinelTestCall(t, s, "__sizeof__", Tuple{}, NewStringDict()); err != nil || got != Int(40) {
		t.Errorf("__sizeof__ = %v, %v, want 40", got, err)
	}
	_, err = sentinelTestCall(t, s, "__sizeof__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "object.__sizeof__() takes no arguments (1 given)")
	_, err = sentinelTestCall(t, s, "__sizeof__", Tuple{}, NewStringDictFromItems(DictItem{"x", Int(1)}))
	sentinelTestWantError(t, err, "TypeError", "object.__sizeof__() takes no keyword arguments")
	if got, err := sentinelTestCall(t, s, "__getstate__", Tuple{}, NewStringDict()); err != nil || got != None {
		t.Errorf("__getstate__ = %v, %v, want None", got, err)
	}
	_, err = sentinelTestCall(t, s, "__getstate__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "object.__getstate__() takes no arguments (1 given)")
	if got, err := sentinelTestCall(t, s, "__copy__", Tuple{}, NewStringDict()); err != nil || got != Object(s) {
		t.Errorf("__copy__ = %v, %v, want self", got, err)
	}
	_, err = sentinelTestCall(t, s, "__copy__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "sentinel.__copy__() takes no arguments (1 given)")
	if got, err := sentinelTestCall(t, s, "__deepcopy__", Tuple{None}, NewStringDict()); err != nil || got != Object(s) {
		t.Errorf("__deepcopy__ = %v, %v, want self", got, err)
	}
	_, err = sentinelTestCall(t, s, "__deepcopy__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "sentinel.__deepcopy__() takes exactly one argument (0 given)")
	_, err = sentinelTestCall(t, s, "__deepcopy__", Tuple{}, NewStringDictFromItems(DictItem{"x", Int(1)}))
	sentinelTestWantError(t, err, "TypeError", "sentinel.__deepcopy__() takes no keyword arguments")
	if got, err := sentinelTestCall(t, s, "__reduce__", Tuple{}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__reduce__ = %v, %v, want MISSING", got, err)
	}
	_, err = sentinelTestCall(t, s, "__reduce__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "sentinel.__reduce__() takes no arguments (1 given)")
	if got, err := sentinelTestCall(t, s, "__reduce_ex__", Tuple{Int(4)}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__reduce_ex__ = %v, %v, want MISSING", got, err)
	}
	_, err = sentinelTestCall(t, s, "__reduce_ex__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "object.__reduce_ex__() takes exactly one argument (0 given)")
	if got, err := sentinelTestCall(t, s, "__init__", Tuple{Int(1)}, NewStringDict()); err != nil || got != None {
		t.Errorf("__init__ = %v, %v, want None", got, err)
	}

	if got, err := sentinelTestCall(t, s, "__format__", Tuple{String("")}, NewStringDict()); err != nil || got != String("MISSING") {
		t.Errorf("__format__('') = %v, %v", got, err)
	}
	_, err = sentinelTestCall(t, s, "__format__", Tuple{}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "object.__format__() takes exactly one argument (0 given)")
	_, err = sentinelTestCall(t, s, "__format__", Tuple{String(">5")}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "unsupported format string passed to sentinel.__format__")
	_, err = sentinelTestCall(t, s, "__format__", Tuple{Int(1)}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "__format__() argument must be str, not int")
}

// TestSentinelUnion checks the | and reflected | union construction across
// the accepted operands and the NotImplemented and TypeError cases.
func TestSentinelUnion(t *testing.T) {
	s := sentinelTestNew(t, Tuple{String("MISSING")}, NewStringDict())
	alias := NewGenericAlias(ListType, IntType)
	union := &UnionType{Args: Tuple{IntType, StringType}}
	aliasType := NewTypeAliasType("Z", "Z", None, Tuple{}, nil)
	tv, err := NewTypeParam(TypeParamKindTypeVar, "T", nil, nil)
	if err != nil {
		t.Fatalf("NewTypeParam failed: %v", err)
	}
	for _, tc := range []struct {
		name  string
		other Object
		text  string
	}{
		{"type", IntType, "MISSING | int"},
		{"none", None, "MISSING | None"},
		{"sentinel", sentinelTestNew(t, Tuple{String("b")}, NewStringDict()), "MISSING | b"},
		{"alias", alias, "MISSING | list[int]"},
		{"union", union, "MISSING | int | str"},
		{"type-alias", aliasType, "MISSING | Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Or(s, tc.other)
			if err != nil {
				t.Fatalf("s | other failed: %v", err)
			}
			u, ok := got.(*UnionType)
			if !ok {
				t.Fatalf("s | other is %T, want *UnionType", got)
			}
			if text, _ := ReprAsString(u); text != tc.text {
				t.Errorf("repr = %q, want %q", text, tc.text)
			}
			if u.Args[0] != Object(s) {
				t.Errorf("first union arg = %v, want the sentinel", u.Args[0])
			}
			rev, err := Or(tc.other, s)
			if err != nil {
				t.Fatalf("other | s failed: %v", err)
			}
			if rev.(*UnionType).Args[len(rev.(*UnionType).Args)-1] != Object(s) {
				t.Errorf("reflected union does not end with the sentinel: %v", rev)
			}
		})
	}
	// Deduplication returns the sentinel itself when nothing else remains.
	if got, err := Or(s, s); err != nil || got != Object(s) {
		t.Errorf("s | s = %v, %v, want self", got, err)
	}
	// Type variables are not accepted directly by sentinel.__or__, but their
	// reflected operator still builds a union with the sentinel.
	if got, err := s.M__or__(tv); err != nil || got != Object(NotImplemented) {
		t.Errorf("s.__or__(TypeVar) = %v, %v, want NotImplemented", got, err)
	}
	if got, err := s.M__ror__(tv); err != nil || got != Object(NotImplemented) {
		t.Errorf("s.__ror__(TypeVar) = %v, %v, want NotImplemented", got, err)
	}
	if got, err := Or(tv, s); err != nil {
		t.Errorf("TypeVar | s failed: %v", err)
	} else if _, ok := got.(*UnionType); !ok {
		t.Errorf("TypeVar | s is %T, want *UnionType", got)
	}
	for _, bad := range []Object{Int(1), String("x")} {
		if got, err := s.M__or__(bad); err != nil || got != Object(NotImplemented) {
			t.Errorf("s.__or__(%v) = %v, %v, want NotImplemented", bad, got, err)
		}
		if got, err := s.M__ror__(bad); err != nil || got != Object(NotImplemented) {
			t.Errorf("s.__ror__(%v) = %v, %v, want NotImplemented", bad, got, err)
		}
	}
	_, err = Or(s, Int(1))
	sentinelTestWantError(t, err, "TypeError", "unsupported operand type(s) for |: 'sentinel' and 'int'")
	_, err = Or(Int(1), s)
	sentinelTestWantError(t, err, "TypeError", "unsupported operand type(s) for |: 'int' and 'sentinel'")
	if got, err := sentinelTestCall(t, s, "__or__", Tuple{}, NewStringDict()); err == nil {
		t.Errorf("__or__() = %v, want error", got)
	} else {
		sentinelTestWantError(t, err, "TypeError", "expected 1 argument, got 0")
	}
	// The __or__/__ror__ bound method docs are CPython's slot-wrapper docs.
	if got, _ := sentinelTestCall(t, s, "__or__", Tuple{IntType}, NewStringDict()); got == nil {
		t.Error("__or__(int) returned nil")
	}
	fn, err := GetAttrString(s, "__or__")
	if err != nil {
		t.Fatalf("get __or__ failed: %v", err)
	}
	if doc, ok := fn.(*Method); !ok || doc.Doc != "Return self|value." {
		t.Errorf("__or__ doc = %#v, want Return self|value.", fn)
	}
	// M__format__ handles a non-string spec and a non-empty spec directly.
	if _, err := s.M__format__(Int(1)); err == nil || !strings.Contains(err.Error(), "__format__() argument must be str") {
		t.Errorf("M__format__(int) error = %v", err)
	}
	if _, err := s.M__format__(String(">5")); err == nil || !strings.Contains(err.Error(), "unsupported format string") {
		t.Errorf("M__format__('>5') error = %v", err)
	}
}
