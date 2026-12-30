// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the frozendict mapping protocol, equality, hashing and dunder
// helpers (phase 34, PEP 814).

package pytypes

import "testing"

// TestFrozenDictMappingProtocol checks getitem, contains, get, iteration,
// reversed iteration and the equality and hash contracts.
func TestFrozenDictMappingProtocol(t *testing.T) {
	fd := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})
	if got, err := fd.M__getitem__(String("a")); err != nil || got != Int(1) {
		t.Errorf("fd['a'] = %v, %v, want 1", got, err)
	}
	_, err := fd.M__getitem__(String("z"))
	fdTestWantError(t, err, "KeyError", "z")
	_, err = fd.M__getitem__(Int(1))
	fdTestWantError(t, err, "KeyError", "1")
	_, err = fd.M__getitem__(NewListFromItems([]Object{Int(1)}))
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")

	if got, err := fd.M__contains__(String("a")); err != nil || got != True {
		t.Errorf("'a' in fd = %v, %v, want True", got, err)
	}
	if got, err := fd.M__contains__(String("z")); err != nil || got != False {
		t.Errorf("'z' in fd = %v, %v, want False", got, err)
	}
	if got, err := fd.M__contains__(Int(1)); err != nil || got != False {
		t.Errorf("1 in fd = %v, %v, want False", got, err)
	}
	_, err = fd.M__contains__(NewListFromItems([]Object{Int(1)}))
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")

	if got := fdTestKeys(t, fd); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("iter(fd) = %v, want [a b]", got)
	}
	_rev, err := fd.M__reversed__()
	if err != nil {
		t.Fatalf("fd.__reversed__() failed: %v", err)
	}
	if got := fdTestKeys(t, _rev); len(got) != 2 || got[0] != "b" || got[1] != "a" {
		t.Errorf("reversed(fd) = %v, want [b a]", got)
	}
	if n, err := fd.M__len__(); err != nil || n != Int(2) {
		t.Errorf("len(fd) = %v, %v, want 2", n, err)
	}

	// get's default and key rules.
	for _, tc := range []struct {
		name string
		rest Tuple
		want Object
	}{
		{"present", Tuple{String("a")}, Int(1)},
		{"missing", Tuple{String("z")}, None},
		{"default", Tuple{String("z"), Int(9)}, Int(9)},
		{"nonstring", Tuple{Int(1), Int(9)}, Int(9)},
	} {
		got, err := frozenDictGet(fd, tc.rest)
		if err != nil {
			t.Errorf("get(%s) failed: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("get(%s) = %v, want %v", tc.name, got, tc.want)
		}
	}
	_, err = frozenDictGet(fd, Tuple{NewListFromItems([]Object{Int(1)})})
	fdTestWantError(t, err, "TypeError", "cannot use 'list' as a frozendict key (unhashable type: 'list')")

	// Equality in both directions with dict and frozendict.
	dict := NewStringDictFromItems(DictItem{"b", Int(2)}, DictItem{"a", Int(1)})
	if eq, err := Eq(fd, dict); err != nil || eq != True {
		t.Errorf("fd == dict = %v, %v, want True", eq, err)
	}
	if eq, err := Eq(dict, fd); err != nil || eq != True {
		t.Errorf("dict == fd = %v, %v, want True", eq, err)
	}
	other := fdTestNew(t, DictItem{"a", Int(1)}, DictItem{"b", Int(2)})
	if eq, err := Eq(fd, other); err != nil || eq != True {
		t.Errorf("fd == frozendict = %v, %v, want True", eq, err)
	}
	if eq, err := Eq(fd, NewStringDictFromItems(DictItem{"a", Int(1)})); err != nil || eq != False {
		t.Errorf("fd == subset = %v, %v, want False", eq, err)
	}
	if eq, err := Eq(fd, NewStringDictFromItems(DictItem{"b", Int(2)}, DictItem{"c", Int(1)})); err != nil || eq != False {
		t.Errorf("fd == missing-key dict = %v, %v, want False", eq, err)
	}
	if eq, err := Eq(fd, NewStringDictFromItems(DictItem{"a", Int(9)}, DictItem{"b", Int(2)})); err != nil || eq != False {
		t.Errorf("fd == changed-value dict = %v, %v, want False", eq, err)
	}
	if eq, err := Eq(fd, Int(5)); err != nil || eq != False {
		t.Errorf("fd == 5 = %v, %v, want False", eq, err)
	}
	if ne, err := Ne(fd, NewStringDictFromItems(DictItem{"a", Int(1)})); err != nil || ne != True {
		t.Errorf("fd != subset = %v, %v, want True", ne, err)
	}
	if ne, err := fd.M__ne__(Int(5)); err != nil || ne != NotImplemented {
		t.Errorf("fd.__ne__(5) = %v, %v, want NotImplemented", ne, err)
	}
	if ne, err := Ne(fd, fd); err != nil || ne != False {
		t.Errorf("fd != fd = %v, %v, want False", ne, err)
	}

	// Value equality errors propagate through the comparison and its negation.
	bad := NewStringDictFromItems(DictItem{"a", fdTestBadEq{}})
	badFd := &FrozenDict{dict: NewStringDictFromItems(DictItem{"a", fdTestBadEq{}})}
	if _, err := Eq(badFd, bad); err == nil {
		t.Error("equality with bad __eq__ returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "eqboom")
	}
	if _, err := badFd.M__ne__(bad); err == nil {
		t.Error("inequality with bad __eq__ returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "eqboom")
	}

	// Hash is equal for equal contents in any order, cached, and fails on an
	// unhashable value.
	h1, err := Hash(fd)
	if err != nil {
		t.Fatalf("hash(fd) failed: %v", err)
	}
	h2, err := Hash(other)
	if err != nil || h1 != h2 {
		t.Errorf("hash equal frozendicts = %v, %v, want equal", h1, h2)
	}
	if h3, _ := Hash(other); h3 != h1 {
		t.Errorf("cached hash = %v, want %v", h3, h1)
	}
	nested := fdTestNew(t, DictItem{"a", fdTestNew(t, DictItem{"b", Int(1)})})
	nestedOther := fdTestNew(t, DictItem{"a", fdTestNew(t, DictItem{"b", Int(1)})})
	if nh1, _ := Hash(nested); nh1 != nil {
		if nh2, _ := Hash(nestedOther); nh1 != nh2 {
			t.Errorf("nested hashes differ: %v vs %v", nh1, nh2)
		}
	}
	unhashable := fdTestNew(t, DictItem{"a", NewListFromItems([]Object{Int(1)})})
	_, err = Hash(unhashable)
	fdTestWantError(t, err, "TypeError", "unhashable type: 'list'")
	if em1, _ := Hash(&FrozenDict{}); em1 != Object(Int(0)) {
		t.Errorf("hash(empty) = %v, want 0", em1)
	}

	// Dunder helpers.
	args, err := fd.M__getnewargs__()
	if err != nil {
		t.Fatalf("fd.__getnewargs__() failed: %v", err)
	}
	tuple, ok := args.(Tuple)
	if !ok || len(tuple) != 1 {
		t.Fatalf("__getnewargs__ = %v, want a 1-tuple", args)
	}
	snapshot, ok := tuple[0].(StringDict)
	if !ok {
		t.Fatalf("__getnewargs__[0] is %T, want StringDict", tuple[0])
	}
	snapshot.Set("a", Int(9))
	if got, _ := fd.M__getitem__(String("a")); got != Int(1) {
		t.Errorf("mutating __getnewargs__ dict changed fd: %v", got)
	}
	if st, err := fd.M__getstate__(); err != nil || st != None {
		t.Errorf("__getstate__ = %v, %v, want None", st, err)
	}
	if sz, err := fd.M__sizeof__(); err != nil || sz != Int(72) {
		t.Errorf("__sizeof__ = %v, %v, want 72", sz, err)
	}
	if sz, err := (&FrozenDict{}).M__sizeof__(); err != nil || sz != Int(56) {
		t.Errorf("empty __sizeof__ = %v, %v, want 56", sz, err)
	}
	_, err = fd.M__reduce__()
	fdTestWantError(t, err, "TypeError", "cannot pickle 'frozendict' object")

	// Repr error propagation from an inner value.
	badRepr := fdTestNew(t, DictItem{"a", fdTestBadRepr{}})
	if _, err := badRepr.M__repr__(); err == nil {
		t.Error("repr with bad value returned no error")
	} else {
		fdTestWantError(t, err, "RuntimeError", "reprboom")
	}
}
