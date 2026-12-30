// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 25 pattern-matching opcode handlers: MATCH_MAPPING,
// MATCH_SEQUENCE, GET_LEN, MATCH_KEYS and MATCH_CLASS, their CPython 3.15
// stack effects, their underflow checks and CPython's error texts for the
// class-pattern runtime errors.

package vm

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pyrange"
	"github.com/go-python/gpython/internal/python"
)

// matchTestObj is a minimal Python object with a type, attributes and an
// optional attribute error, used to exercise MATCH_CLASS directly.
type matchTestObj struct {
	typ   *python.Type
	attrs python.StringDict
	errs  map[string]error
	trace *[]string
}

func (o *matchTestObj) Type() *python.Type { return o.typ }
func (o *matchTestObj) M__repr__() (python.Object, error) {
	return python.String("<matchTestObj>"), nil
}
func (o *matchTestObj) M__str__() (python.Object, error) {
	return o.M__repr__()
}
func (o *matchTestObj) M__getattribute__(name string) (python.Object, error) {
	if o.trace != nil {
		*o.trace = append(*o.trace, name)
	}
	if err, ok := o.errs[name]; ok {
		return nil, err
	}
	if v, ok := o.attrs.Get(name); ok {
		return v, nil
	}
	return nil, python.ExceptionNewf(python.AttributeError, "'%s' has no attribute '%s'", o.typ.Name, name)
}

// newMatchTestClass makes a type and object for MATCH_CLASS tests.
func newMatchTestClass(name string, matchArgs python.Object, attrs python.StringDict, trace *[]string) (*python.Type, *matchTestObj) {
	typ := python.ObjectType.NewType(name, name+" class", nil, nil)
	if matchArgs != nil {
		typ.Dict.Set("__match_args__", matchArgs)
	}
	return typ, &matchTestObj{typ: typ, attrs: attrs, trace: trace}
}

// TestMatchMappingOpcode checks MATCH_MAPPING peeks TOS and pushes the bool
// result, treating dicts and dict subclasses as mappings.
func TestMatchMappingOpcode(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	d := python.NewStringDictFromItems(python.DictItem{Key: "a", Value: python.Int(1)})
	vm.PUSH(d)
	if err := do_MATCH_MAPPING(vm, 0); err != nil {
		t.Fatalf("MATCH_MAPPING dict failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != d || vm.frame.Stack[1] != python.True {
		t.Errorf("stack = %#v, want [dict, True]", vm.frame.Stack)
	}
	for _, obj := range []python.Object{python.NewList(), python.Tuple{}, python.String("ab"), python.Int(1)} {
		vm = newOpcodeTestVm(nil, nil)
		vm.PUSH(obj)
		if err := do_MATCH_MAPPING(vm, 0); err != nil {
			t.Fatalf("MATCH_MAPPING(%T) failed: %v", obj, err)
		}
		if len(vm.frame.Stack) != 2 || vm.frame.Stack[1] != python.False {
			t.Errorf("MATCH_MAPPING(%T) stack = %#v, want [obj, False]", obj, vm.frame.Stack)
		}
	}
	if _, ok := systemErrorText(do_MATCH_MAPPING(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty MATCH_MAPPING did not return SystemError")
	}
}

// TestMatchSequenceOpcode checks MATCH_SEQUENCE accepts list, tuple and range
// and rejects str, bytes, dict and set.
func TestMatchSequenceOpcode(t *testing.T) {
	rng, err := python.Call(pyrange.RangeType, python.Tuple{python.Int(3)}, python.StringDict{})
	if err != nil {
		t.Fatalf("range(3) failed: %v", err)
	}
	yes := []python.Object{python.NewListFromItems(python.Tuple{python.Int(1)}), python.Tuple{python.Int(1)}, rng}
	for _, obj := range yes {
		vm := newOpcodeTestVm(nil, nil)
		vm.PUSH(obj)
		if err := do_MATCH_SEQUENCE(vm, 0); err != nil {
			t.Fatalf("MATCH_SEQUENCE(%T) failed: %v", obj, err)
		}
		if len(vm.frame.Stack) != 2 || vm.frame.Stack[1] != python.True {
			t.Errorf("MATCH_SEQUENCE(%T) stack = %#v, want [obj, True]", obj, vm.frame.Stack)
		}
	}
	no := []python.Object{python.String("ab"), python.Bytes("ab"), python.NewStringDict(), python.NewSet()}
	for _, obj := range no {
		vm := newOpcodeTestVm(nil, nil)
		vm.PUSH(obj)
		if err := do_MATCH_SEQUENCE(vm, 0); err != nil {
			t.Fatalf("MATCH_SEQUENCE(%T) failed: %v", obj, err)
		}
		if len(vm.frame.Stack) != 2 || vm.frame.Stack[1] != python.False {
			t.Errorf("MATCH_SEQUENCE(%T) stack = %#v, want [obj, False]", obj, vm.frame.Stack)
		}
	}
	if _, ok := systemErrorText(do_MATCH_SEQUENCE(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty MATCH_SEQUENCE did not return SystemError")
	}
}

// TestGetLenOpcode checks GET_LEN pushes len(TOS) and leaves TOS in place.
func TestGetLenOpcode(t *testing.T) {
	vm := newOpcodeTestVm(nil, nil)
	list := python.NewListFromItems(python.Tuple{python.Int(1), python.Int(2)})
	vm.PUSH(list)
	if err := do_GET_LEN(vm, 0); err != nil {
		t.Fatalf("GET_LEN failed: %v", err)
	}
	if len(vm.frame.Stack) != 2 || vm.frame.Stack[0] != list || vm.frame.Stack[1] != python.Int(2) {
		t.Errorf("stack = %#v, want [list, 2]", vm.frame.Stack)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(python.Int(1))
	err := do_GET_LEN(vm, 0)
	if err == nil || !strings.Contains(err.Error(), "has no len()") {
		t.Errorf("GET_LEN(int) error = %v, want no len() TypeError", err)
	}
	if _, ok := systemErrorText(do_GET_LEN(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty GET_LEN did not return SystemError")
	}
}

// TestMatchKeysOpcode checks MATCH_KEYS leaves subject and keys and pushes the
// values tuple, pushes None on a missing key, and propagates non-KeyError
// lookup errors.
func TestMatchKeysOpcode(t *testing.T) {
	d := python.NewStringDictFromItems(
		python.DictItem{Key: "a", Value: python.Int(1)},
		python.DictItem{Key: "b", Value: python.Int(2)},
	)
	keys := python.Tuple{python.String("a"), python.String("b")}
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(d)
	vm.PUSH(keys)
	if err := do_MATCH_KEYS(vm, 0); err != nil {
		t.Fatalf("MATCH_KEYS failed: %v", err)
	}
	if len(vm.frame.Stack) != 3 {
		t.Fatalf("MATCH_KEYS stack length = %d, want 3 (%#v)", len(vm.frame.Stack), vm.frame.Stack)
	}
	if _, ok := vm.frame.Stack[0].(python.StringDict); !ok {
		t.Errorf("stack[0] = %T, want subject dict", vm.frame.Stack[0])
	}
	if got, ok := vm.frame.Stack[1].(python.Tuple); !ok || len(got) != 2 {
		t.Errorf("stack[1] = %#v, want keys tuple", vm.frame.Stack[1])
	}
	vals, ok := vm.frame.Stack[2].(python.Tuple)
	if !ok || len(vals) != 2 || vals[0] != python.Int(1) || vals[1] != python.Int(2) {
		t.Errorf("values = %#v, want (1, 2)", vm.frame.Stack[2])
	}

	// Missing key yields None and keeps subject/keys.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(d)
	vm.PUSH(python.Tuple{python.String("a"), python.String("missing")})
	if err := do_MATCH_KEYS(vm, 0); err != nil {
		t.Fatalf("MATCH_KEYS missing key failed: %v", err)
	}
	if len(vm.frame.Stack) != 3 || vm.frame.Stack[2] != python.None {
		t.Errorf("missing key stack = %#v, want [subject, keys, None]", vm.frame.Stack)
	}

	// A non-KeyError lookup error propagates.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(python.String("abc"))
	vm.PUSH(python.Tuple{python.String("x")})
	if err := do_MATCH_KEYS(vm, 0); err == nil {
		t.Error("MATCH_KEYS on str succeeded, want lookup error")
	} else if python.IsException(python.KeyError, err) {
		t.Errorf("MATCH_KEYS on str error = %v, want non-KeyError", err)
	}

	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(python.Int(1))
	vm.PUSH(python.Int(2))
	if _, ok := systemErrorText(do_MATCH_KEYS(vm, 0)); !ok {
		t.Error("MATCH_KEYS with non-tuple keys did not return SystemError")
	}
	if _, ok := systemErrorText(do_MATCH_KEYS(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty MATCH_KEYS did not return SystemError")
	}
}

// TestMatchClassOpcode checks MATCH_CLASS's positional and keyword attribute
// order, match failure on missing attributes, and CPython's runtime TypeError
// texts.
func TestMatchClassOpcode(t *testing.T) {
	attrs := python.NewStringDictFromItems(
		python.DictItem{Key: "a", Value: python.Int(1)},
		python.DictItem{Key: "b", Value: python.Int(2)},
		python.DictItem{Key: "k", Value: python.Int(3)},
	)
	var trace []string
	typ, subject := newMatchTestClass("C", python.Tuple{python.String("a"), python.String("b")}, attrs, &trace)
	vm := newOpcodeTestVm(nil, nil)
	vm.PUSH(subject)
	vm.PUSH(typ)
	vm.PUSH(python.Tuple{python.String("k")})
	if err := do_MATCH_CLASS(vm, 2); err != nil {
		t.Fatalf("MATCH_CLASS failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("stack = %#v, want [values]", vm.frame.Stack)
	}
	vals, ok := vm.frame.Stack[0].(python.Tuple)
	if !ok || len(vals) != 3 || vals[0] != python.Int(1) || vals[1] != python.Int(2) || vals[2] != python.Int(3) {
		t.Errorf("values = %#v, want (1, 2, 3)", vm.frame.Stack[0])
	}
	if strings.Join(trace, ",") != "a,b,k" {
		t.Errorf("attribute order = %v, want [a b k]", trace)
	}

	// Missing attribute fails the match (pushes None).
	_, missing := newMatchTestClass("Missing", python.Tuple{python.String("nope")}, python.NewStringDict(), nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(missing)
	vm.PUSH(missing.typ)
	vm.PUSH(python.Tuple{})
	if err := do_MATCH_CLASS(vm, 1); err != nil {
		t.Fatalf("MATCH_CLASS missing attr failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != python.None {
		t.Errorf("missing attr stack = %#v, want [None]", vm.frame.Stack)
	}

	// A non-AttributeError from an attribute lookup propagates.
	_, raises := newMatchTestClass("Raises", python.Tuple{python.String("boom")}, python.NewStringDict(), nil)
	raises.errs = map[string]error{"boom": python.ExceptionNewf(python.ValueError, "boom")}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(raises)
	vm.PUSH(raises.typ)
	vm.PUSH(python.Tuple{})
	err := do_MATCH_CLASS(vm, 1)
	if err == nil || !python.IsException(python.ValueError, err) {
		t.Errorf("ValueError attr error = %v, want ValueError", err)
	}

	// Subject not an instance fails with None.
	_, other := newMatchTestClass("Other", nil, attrs, nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(other)
	vm.PUSH(typ)
	vm.PUSH(python.Tuple{})
	if err := do_MATCH_CLASS(vm, 0); err != nil {
		t.Fatalf("MATCH_CLASS non-instance failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != python.None {
		t.Errorf("non-instance stack = %#v, want [None]", vm.frame.Stack)
	}

	// Error cases.
	noArgs, noArgsObj := newMatchTestClass("NoArgs", nil, attrs, nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(noArgsObj)
	vm.PUSH(noArgs)
	vm.PUSH(python.Tuple{})
	err = do_MATCH_CLASS(vm, 1)
	if err == nil || !strings.Contains(err.Error(), "NoArgs() accepts 0 positional sub-patterns (1 given)") {
		t.Errorf("missing __match_args__ error = %v", err)
	}
	badTuple, badTupleObj := newMatchTestClass("BadArgs", python.Int(5), attrs, nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(badTupleObj)
	vm.PUSH(badTuple)
	vm.PUSH(python.Tuple{})
	err = do_MATCH_CLASS(vm, 1)
	if err == nil || !strings.Contains(err.Error(), "BadArgs.__match_args__ must be a tuple (got int)") {
		t.Errorf("non-tuple __match_args__ error = %v", err)
	}
	badElem, badElemObj := newMatchTestClass("BadElem", python.Tuple{python.Int(1)}, attrs, nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(badElemObj)
	vm.PUSH(badElem)
	vm.PUSH(python.Tuple{})
	err = do_MATCH_CLASS(vm, 1)
	if err == nil || !strings.Contains(err.Error(), "__match_args__ elements must be strings (got int)") {
		t.Errorf("non-string __match_args__ element error = %v", err)
	}
	oneArg, oneArgObj := newMatchTestClass("OneArg", python.Tuple{python.String("a")}, attrs, nil)
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(oneArgObj)
	vm.PUSH(oneArg)
	vm.PUSH(python.Tuple{})
	err = do_MATCH_CLASS(vm, 2)
	if err == nil || !strings.Contains(err.Error(), "OneArg() accepts 1 positional sub-pattern (2 given)") {
		t.Errorf("too many positional patterns error = %v", err)
	}

	// Keyword-only pattern does not read __match_args__, even when invalid.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(badTupleObj)
	vm.PUSH(badTuple)
	vm.PUSH(python.Tuple{python.String("a")})
	if err := do_MATCH_CLASS(vm, 0); err != nil {
		t.Fatalf("keyword-only MATCH_CLASS failed: %v", err)
	}
	if vals, ok := vm.frame.Stack[0].(python.Tuple); !ok || len(vals) != 1 || vals[0] != python.Int(1) {
		t.Errorf("keyword-only values = %#v, want (1)", vm.frame.Stack[0])
	}

	// Non-class, bad stack shapes and underflow.
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(subject)
	vm.PUSH(python.Int(5))
	vm.PUSH(python.Tuple{})
	err = do_MATCH_CLASS(vm, 0)
	if err == nil || !strings.Contains(err.Error(), "class pattern must refer to a class") {
		t.Errorf("non-class error = %v", err)
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(subject)
	vm.PUSH(typ)
	vm.PUSH(python.Int(5))
	if _, ok := systemErrorText(do_MATCH_CLASS(vm, 0)); !ok {
		t.Error("MATCH_CLASS non-tuple kwd names did not return SystemError")
	}
	vm = newOpcodeTestVm(nil, nil)
	vm.PUSH(subject)
	vm.PUSH(typ)
	vm.PUSH(python.Tuple{python.Int(5)})
	if _, ok := systemErrorText(do_MATCH_CLASS(vm, 0)); !ok {
		t.Error("MATCH_CLASS non-string kwd name did not return SystemError")
	}
	if _, ok := systemErrorText(do_MATCH_CLASS(newOpcodeTestVm(nil, nil), 0)); !ok {
		t.Error("empty MATCH_CLASS did not return SystemError")
	}
}
