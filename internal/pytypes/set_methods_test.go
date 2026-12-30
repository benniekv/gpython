// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"sort"
	"strings"
	"testing"
)

// setMemberNames is CPython 3.15.3's dir(set) without the dunder names: the
// 16 members added in phase 9 plus the pre-existing add.
var setMemberNames = []string{
	"add", "clear", "copy", "difference", "difference_update", "discard",
	"intersection", "intersection_update", "isdisjoint", "issubset",
	"issuperset", "pop", "remove", "symmetric_difference",
	"symmetric_difference_update", "union", "update",
}

// frozenSetMemberNames is CPython 3.15.3's dir(frozenset) without the dunder
// names: the 8 non-mutating members added in phase 9.
var frozenSetMemberNames = []string{
	"copy", "difference", "intersection", "isdisjoint", "issubset",
	"issuperset", "symmetric_difference", "union",
}

// setOfInts builds a Set holding the given integers.
func setOfInts(vals ...int) *Set {
	items := make([]Object, len(vals))
	for i, v := range vals {
		items[i] = Int(v)
	}
	return NewSetFromItems(items)
}

// frozenOfInts builds a FrozenSet holding the given integers.
func frozenOfInts(vals ...int) *FrozenSet {
	items := make([]Object, len(vals))
	for i, v := range vals {
		items[i] = Int(v)
	}
	return NewFrozenSetFromItems(items)
}

// setSortedText renders the elements of a set or frozenset in sorted repr
// order so assertions do not depend on Go map iteration order.
func setSortedText(t *testing.T, obj Object) string {
	t.Helper()
	var parts []string
	err := Iterate(obj, func(item Object) bool {
		text, err := ReprAsString(item)
		if err != nil {
			t.Fatalf("ReprAsString(%v) failed: %v", item, err)
		}
		parts = append(parts, text)
		return false
	})
	if err != nil {
		t.Fatalf("Iterate(%v) failed: %v", obj, err)
	}
	sort.Strings(parts)
	return "{" + strings.Join(parts, ", ") + "}"
}

// sortedPublicDictNames returns the sorted non-dunder keys of a type
// dictionary.
func sortedPublicDictNames(t *Type) string {
	names := publicDictNames(t)
	sort.Strings(names)
	return strings.Join(names, ",")
}

// TestSetMemberSurface checks that SetType exposes exactly CPython 3.15's
// public set surface and FrozenSetType exactly frozenset's, so dir(set) and
// dir(frozenset) minus gpython's methods are empty, and that the 8 frozen
// methods are reachable on a frozenset while the mutating set methods are not.
func TestSetMemberSurface(t *testing.T) {
	for _, tc := range []struct {
		typ   *Type
		names []string
	}{
		{typ: SetType, names: setMemberNames},
		{typ: FrozenSetType, names: frozenSetMemberNames},
	} {
		for _, name := range tc.names {
			if _, ok := tc.typ.Dict.Get(name); !ok {
				t.Errorf("%s.%s is missing from %s.Dict", tc.typ.Name, name, tc.typ.Name)
			}
		}
		if got, want := sortedPublicDictNames(tc.typ), strings.Join(tc.names, ","); got != want {
			t.Errorf("%s public names = %s, want exactly %s", tc.typ.Name, got, want)
		}
	}

	s := setOfInts(1, 2)
	for _, name := range setMemberNames {
		fn, err := GetAttrString(s, name)
		if err != nil {
			t.Errorf("set.%s is not reachable: %v", name, err)
			continue
		}
		if _, ok := fn.(I__call__); !ok {
			t.Errorf("set.%s = %v, want a callable", name, fn)
		}
	}

	f := frozenOfInts(1, 2)
	for _, name := range frozenSetMemberNames {
		fn, err := GetAttrString(f, name)
		if err != nil {
			t.Errorf("frozenset.%s is not reachable: %v", name, err)
			continue
		}
		if _, ok := fn.(I__call__); !ok {
			t.Errorf("frozenset.%s = %v, want a callable", name, fn)
		}
	}
	for _, name := range setMemberNames {
		if strings.Contains(strings.Join(frozenSetMemberNames, ","), name) {
			continue
		}
		if _, err := GetAttrString(f, name); err == nil {
			t.Errorf("frozenset unexpectedly exposes mutating member %s", name)
		}
	}
}

// TestFrozenSetConstructor checks that frozenset() now builds instances so the
// phase 9 frozenset methods can be called from Python, matching CPython
// 3.15's empty, iterable and non-iterable cases.
func TestFrozenSetConstructor(t *testing.T) {
	empty, err := Call(FrozenSetType, Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("frozenset() failed: %v", err)
	}
	if _, ok := empty.(*FrozenSet); !ok {
		t.Fatalf("frozenset() = %T, want *FrozenSet", empty)
	}
	if text := setSortedText(t, empty); text != "{}" {
		t.Errorf("frozenset() = %s, want {}", text)
	}

	built, err := Call(FrozenSetType, Tuple{NewListFromItems([]Object{Int(1), Int(2), Int(1)})}, StringDict{})
	if err != nil {
		t.Fatalf("frozenset([1, 2, 1]) failed: %v", err)
	}
	if text := setSortedText(t, built); text != "{1, 2}" {
		t.Errorf("frozenset([1, 2, 1]) = %s, want {1, 2}", text)
	}

	_, err = Call(FrozenSetType, Tuple{Int(5)}, StringDict{})
	assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
}

// TestSetIterableArguments checks that every set-argument method accepts a
// list, tuple, string, dict and iterator (the Go stand-in for a generator),
// and that a non-iterable raises CPython 3.15's TypeError. It also covers the
// variadic forms and the no-argument copies of union, intersection and
// difference.
func TestSetIterableArguments(t *testing.T) {
	list := NewListFromItems([]Object{Int(2), Int(3)})
	tuple := Tuple{Int(2), Int(3)}
	str := String("bc")
	dict := NewStringDictFromItems(DictItem{Key: "b", Value: Int(9)})
	iter := NewIterator(Tuple{Int(2), Int(3)})

	// The shared conversion helper accepts each iterable kind.
	for _, tc := range []struct {
		name string
		arg  Object
		want string
	}{
		{name: "list", arg: list, want: "{2, 3}"},
		{name: "tuple", arg: tuple, want: "{2, 3}"},
		{name: "string", arg: str, want: "{'b', 'c'}"},
		{name: "dict", arg: dict, want: "{'b'}"},
		{name: "iterator", arg: iter, want: "{2, 3}"},
	} {
		got, err := setFromIterable(tc.arg)
		if err != nil {
			t.Errorf("setFromIterable(%s) failed: %v", tc.name, err)
			continue
		}
		if text := setSortedText(t, got); text != tc.want {
			t.Errorf("setFromIterable(%s) = %s, want %s", tc.name, text, tc.want)
		}
	}
	if _, err := setFromIterable(Int(5)); err != nil {
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
	} else {
		t.Errorf("setFromIterable(5) succeeded, want TypeError")
	}

	// union, intersection, difference and symmetric_difference accept every
	// iterable kind through the Python method path.
	for _, tc := range []struct {
		name   string
		method string
		self   *Set
		arg    Object
		want   string
	}{
		{name: "union-list", method: "union", self: setOfInts(1), arg: list, want: "{1, 2, 3}"},
		{name: "union-tuple", method: "union", self: setOfInts(1), arg: tuple, want: "{1, 2, 3}"},
		{name: "union-string", method: "union", self: NewSetFromItems([]Object{String("a")}), arg: str, want: "{'a', 'b', 'c'}"},
		{name: "union-dict", method: "union", self: NewSetFromItems([]Object{String("a")}), arg: dict, want: "{'a', 'b'}"},
		{name: "union-iterator", method: "union", self: setOfInts(1), arg: NewIterator(Tuple{Int(2), Int(3)}), want: "{1, 2, 3}"},
		{name: "intersection-list", method: "intersection", self: setOfInts(1, 2, 3), arg: list, want: "{2, 3}"},
		{name: "intersection-tuple", method: "intersection", self: setOfInts(1, 2, 3), arg: tuple, want: "{2, 3}"},
		{name: "intersection-string", method: "intersection", self: NewSetFromItems([]Object{String("a"), String("b")}), arg: str, want: "{'b'}"},
		{name: "intersection-dict", method: "intersection", self: NewSetFromItems([]Object{String("a"), String("b")}), arg: dict, want: "{'b'}"},
		{name: "intersection-iterator", method: "intersection", self: setOfInts(1, 2, 3), arg: NewIterator(Tuple{Int(2), Int(3)}), want: "{2, 3}"},
		{name: "difference-list", method: "difference", self: setOfInts(1, 2, 3), arg: list, want: "{1}"},
		{name: "difference-iterator", method: "difference", self: setOfInts(1, 2, 3), arg: NewIterator(Tuple{Int(2), Int(3)}), want: "{1}"},
		{name: "symmetric-difference-list", method: "symmetric_difference", self: setOfInts(1, 2), arg: list, want: "{1, 3}"},
		{name: "symmetric-difference-iterator", method: "symmetric_difference", self: setOfInts(1, 2), arg: NewIterator(Tuple{Int(2), Int(3)}), want: "{1, 3}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := callMember(t, tc.self, tc.method, Tuple{tc.arg}, StringDict{})
			if err != nil {
				t.Fatalf("%s failed: %v", tc.name, err)
			}
			if _, ok := got.(*Set); !ok {
				t.Errorf("%s returned %T, want *Set", tc.name, got)
			}
			if text := setSortedText(t, got); text != tc.want {
				t.Errorf("%s = %s, want %s", tc.name, text, tc.want)
			}
		})
	}

	t.Run("variadic-union", func(t *testing.T) {
		got, err := callMember(t, setOfInts(1), "union", Tuple{list, tuple}, StringDict{})
		if err != nil {
			t.Fatalf("union failed: %v", err)
		}
		if text := setSortedText(t, got); text != "{1, 2, 3}" {
			t.Errorf("union([2, 3], (2, 3)) = %s, want {1, 2, 3}", text)
		}
	})
	t.Run("variadic-intersection", func(t *testing.T) {
		got, err := callMember(t, setOfInts(1, 2, 3), "intersection",
			Tuple{NewListFromItems([]Object{Int(1), Int(2)}), NewListFromItems([]Object{Int(2), Int(3)})}, StringDict{})
		if err != nil {
			t.Fatalf("intersection failed: %v", err)
		}
		if text := setSortedText(t, got); text != "{2}" {
			t.Errorf("intersection([1, 2], [2, 3]) = %s, want {2}", text)
		}
	})
	t.Run("variadic-difference", func(t *testing.T) {
		got, err := callMember(t, setOfInts(1, 2, 3, 4), "difference",
			Tuple{NewListFromItems([]Object{Int(1)}), NewListFromItems([]Object{Int(2)})}, StringDict{})
		if err != nil {
			t.Fatalf("difference failed: %v", err)
		}
		if text := setSortedText(t, got); text != "{3, 4}" {
			t.Errorf("difference([1], [2]) = %s, want {3, 4}", text)
		}
	})
	t.Run("no-argument-copies", func(t *testing.T) {
		s := setOfInts(1, 2)
		for _, name := range []string{"union", "intersection", "difference"} {
			got, err := callMember(t, s, name, Tuple{}, StringDict{})
			if err != nil {
				t.Fatalf("%s() failed: %v", name, err)
			}
			cp, ok := got.(*Set)
			if !ok {
				t.Fatalf("%s() = %T, want *Set", name, got)
			}
			if cp == s {
				t.Errorf("%s() returned the same set, want a copy", name)
			}
			if text := setSortedText(t, cp); text != "{1, 2}" {
				t.Errorf("%s() = %s, want {1, 2}", name, text)
			}
		}
	})
}

// TestSetMutationAndMembers checks the in-place methods and the element
// methods against CPython 3.15: clear, copy, pop, discard, remove, add,
// update, difference_update, intersection_update and
// symmetric_difference_update, including the partial-update behaviour of
// update and difference_update and the all-or-nothing behaviour of
// intersection_update and symmetric_difference_update.
func TestSetMutationAndMembers(t *testing.T) {
	t.Run("clear", func(t *testing.T) {
		s := setOfInts(1, 2, 3)
		got, err := callMember(t, s, "clear", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("clear failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("clear() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{}" {
			t.Errorf("set after clear = %s, want {}", text)
		}
	})

	t.Run("copy", func(t *testing.T) {
		s := setOfInts(1, 2)
		got, err := callMember(t, s, "copy", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("copy failed: %v", err)
		}
		cp, ok := got.(*Set)
		if !ok {
			t.Fatalf("copy() = %T, want *Set", got)
		}
		if cp == s {
			t.Errorf("copy() returned the same set")
		}
		if text := setSortedText(t, cp); text != "{1, 2}" {
			t.Errorf("copy() = %s, want {1, 2}", text)
		}
		cp.Add(Int(3))
		if text := setSortedText(t, s); text != "{1, 2}" {
			t.Errorf("set changed through its copy: %s", text)
		}
	})

	t.Run("add-discard-remove-pop", func(t *testing.T) {
		s := setOfInts(1)
		if got, err := callMember(t, s, "add", Tuple{Int(2)}, StringDict{}); err != nil {
			t.Fatalf("add failed: %v", err)
		} else if text := memberText(t, got); text != "None" {
			t.Errorf("add() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{1, 2}" {
			t.Errorf("set after add = %s, want {1, 2}", text)
		}
		if got, err := callMember(t, s, "discard", Tuple{Int(1)}, StringDict{}); err != nil {
			t.Fatalf("discard failed: %v", err)
		} else if text := memberText(t, got); text != "None" {
			t.Errorf("discard() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{2}" {
			t.Errorf("set after discard = %s, want {2}", text)
		}
		// discard of an absent element and of a non-iterable element is a
		// no-op, matching CPython 3.15.
		for _, arg := range []Object{Int(9), Int(5)} {
			if _, err := callMember(t, s, "discard", Tuple{arg}, StringDict{}); err != nil {
				t.Errorf("discard(%v) failed: %v", arg, err)
			}
		}
		if text := setSortedText(t, s); text != "{2}" {
			t.Errorf("set after absent discard = %s, want {2}", text)
		}
		if got, err := callMember(t, s, "remove", Tuple{Int(2)}, StringDict{}); err != nil {
			t.Fatalf("remove failed: %v", err)
		} else if text := memberText(t, got); text != "None" {
			t.Errorf("remove() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{}" {
			t.Errorf("set after remove = %s, want {}", text)
		}
		// pop returns the only element and leaves the set empty.
		s.Add(Int(7))
		got, err := callMember(t, s, "pop", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("pop failed: %v", err)
		}
		if text := memberText(t, got); text != "7" {
			t.Errorf("pop() = %s, want 7", text)
		}
		if len(s.items) != 0 {
			t.Errorf("set after pop has %d elements, want 0", len(s.items))
		}
	})

	t.Run("update", func(t *testing.T) {
		s := setOfInts(1)
		got, err := callMember(t, s, "update", Tuple{
			NewListFromItems([]Object{Int(2)}),
			Tuple{Int(3)},
		}, StringDict{})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("update() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{1, 2, 3}" {
			t.Errorf("set after update = %s, want {1, 2, 3}", text)
		}
		// update applies arguments left to right, so a later non-iterable
		// leaves the earlier update applied, as in CPython 3.15.
		_, err = callMember(t, s, "update", Tuple{
			NewListFromItems([]Object{Int(4)}),
			Int(5),
		}, StringDict{})
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
		if text := setSortedText(t, s); text != "{1, 2, 3, 4}" {
			t.Errorf("set after partial update = %s, want {1, 2, 3, 4}", text)
		}
	})

	t.Run("difference-update", func(t *testing.T) {
		s := setOfInts(1, 2, 3)
		got, err := callMember(t, s, "difference_update", Tuple{
			NewListFromItems([]Object{Int(1)}),
			Tuple{Int(3)},
		}, StringDict{})
		if err != nil {
			t.Fatalf("difference_update failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("difference_update() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{2}" {
			t.Errorf("set after difference_update = %s, want {2}", text)
		}
		_, err = callMember(t, s, "difference_update", Tuple{
			NewListFromItems([]Object{Int(2)}),
			Int(5),
		}, StringDict{})
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
		if text := setSortedText(t, s); text != "{}" {
			t.Errorf("set after partial difference_update = %s, want {}", text)
		}
	})

	t.Run("intersection-update", func(t *testing.T) {
		s := setOfInts(1, 2, 3)
		got, err := callMember(t, s, "intersection_update", Tuple{
			NewListFromItems([]Object{Int(1), Int(2)}),
			Tuple{Int(2)},
		}, StringDict{})
		if err != nil {
			t.Fatalf("intersection_update failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("intersection_update() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{2}" {
			t.Errorf("set after intersection_update = %s, want {2}", text)
		}
		// intersection_update commits only after every argument succeeds.
		s = setOfInts(1, 2, 3)
		_, err = callMember(t, s, "intersection_update", Tuple{
			NewListFromItems([]Object{Int(1), Int(2)}),
			Int(5),
		}, StringDict{})
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
		if text := setSortedText(t, s); text != "{1, 2, 3}" {
			t.Errorf("set after failed intersection_update = %s, want {1, 2, 3}", text)
		}
		// A no-argument call leaves the set unchanged and returns None.
		got, err = callMember(t, s, "intersection_update", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("intersection_update() failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("intersection_update() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{1, 2, 3}" {
			t.Errorf("set after empty intersection_update = %s, want {1, 2, 3}", text)
		}
	})

	t.Run("symmetric-difference-update", func(t *testing.T) {
		s := setOfInts(1, 2)
		got, err := callMember(t, s, "symmetric_difference_update",
			Tuple{NewListFromItems([]Object{Int(2), Int(3)})}, StringDict{})
		if err != nil {
			t.Fatalf("symmetric_difference_update failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("symmetric_difference_update() = %s, want None", text)
		}
		if text := setSortedText(t, s); text != "{1, 3}" {
			t.Errorf("set after symmetric_difference_update = %s, want {1, 3}", text)
		}
		// Non-iterable leaves the receiver unchanged.
		_, err = callMember(t, s, "symmetric_difference_update", Tuple{Int(5)}, StringDict{})
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
		if text := setSortedText(t, s); text != "{1, 3}" {
			t.Errorf("set after failed symmetric_difference_update = %s, want {1, 3}", text)
		}
	})

	t.Run("symmetric-difference", func(t *testing.T) {
		got, err := callMember(t, setOfInts(1, 2), "symmetric_difference",
			Tuple{NewListFromItems([]Object{Int(2), Int(2), Int(3)})}, StringDict{})
		if err != nil {
			t.Fatalf("symmetric_difference failed: %v", err)
		}
		if _, ok := got.(*Set); !ok {
			t.Fatalf("symmetric_difference() = %T, want *Set", got)
		}
		if text := setSortedText(t, got); text != "{1, 3}" {
			t.Errorf("symmetric_difference([2, 2, 3]) = %s, want {1, 3}", text)
		}
	})

	t.Run("predicates", func(t *testing.T) {
		s := setOfInts(1, 2)
		for _, tc := range []struct {
			name string
			arg  Object
			want string
		}{
			{name: "isdisjoint", arg: NewListFromItems([]Object{Int(3)}), want: "True"},
			{name: "isdisjoint", arg: NewListFromItems([]Object{Int(2)}), want: "False"},
			{name: "issubset", arg: NewListFromItems([]Object{Int(1), Int(2), Int(3)}), want: "True"},
			{name: "issubset", arg: NewListFromItems([]Object{Int(1)}), want: "False"},
			{name: "issuperset", arg: NewListFromItems([]Object{Int(1)}), want: "True"},
			{name: "issuperset", arg: NewListFromItems([]Object{Int(1), Int(3)}), want: "False"},
		} {
			got, err := callMember(t, s, tc.name, Tuple{tc.arg}, StringDict{})
			if err != nil {
				t.Errorf("%s failed: %v", tc.name, err)
				continue
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("%s = %s, want %s", tc.name, text, tc.want)
			}
		}
	})
}

// TestFrozenSetMethods checks that the 8 frozenset methods return frozensets
// or booleans as CPython 3.15 does, that copy returns the same object, and
// that each accepts every iterable kind and the no-argument forms.
func TestFrozenSetMethods(t *testing.T) {
	f := frozenOfInts(1, 2)

	if got, err := callMember(t, f, "copy", Tuple{}, StringDict{}); err != nil {
		t.Fatalf("frozenset.copy failed: %v", err)
	} else if got != Object(f) {
		t.Errorf("frozenset.copy() = %v, want the same object", got)
	}

	for _, tc := range []struct {
		name string
		args Tuple
		want string
	}{
		{name: "difference", args: Tuple{NewListFromItems([]Object{Int(2)})}, want: "{1}"},
		{name: "difference", args: Tuple{}, want: "{1, 2}"},
		{name: "intersection", args: Tuple{NewListFromItems([]Object{Int(2), Int(3)})}, want: "{2}"},
		{name: "intersection", args: Tuple{}, want: "{1, 2}"},
		{name: "intersection", args: Tuple{Tuple{Int(1), Int(2)}, NewIterator(Tuple{Int(2)})}, want: "{2}"},
		{name: "symmetric_difference", args: Tuple{NewListFromItems([]Object{Int(2), Int(3)})}, want: "{1, 3}"},
		{name: "union", args: Tuple{NewListFromItems([]Object{Int(3)})}, want: "{1, 2, 3}"},
		{name: "union", args: Tuple{}, want: "{1, 2}"},
		{name: "union", args: Tuple{Tuple{Int(3)}, NewListFromItems([]Object{Int(4)})}, want: "{1, 2, 3, 4}"},
	} {
		got, err := callMember(t, f, tc.name, tc.args, StringDict{})
		if err != nil {
			t.Errorf("frozenset.%s failed: %v", tc.name, err)
			continue
		}
		if _, ok := got.(*FrozenSet); !ok {
			t.Errorf("frozenset.%s returned %T, want *FrozenSet", tc.name, got)
			continue
		}
		if text := setSortedText(t, got); text != tc.want {
			t.Errorf("frozenset.%s = %s, want %s", tc.name, text, tc.want)
		}
	}

	for _, tc := range []struct {
		name string
		arg  Object
		want string
	}{
		{name: "isdisjoint", arg: NewListFromItems([]Object{Int(3)}), want: "True"},
		{name: "isdisjoint", arg: NewListFromItems([]Object{Int(2)}), want: "False"},
		{name: "issubset", arg: NewListFromItems([]Object{Int(1), Int(2), Int(3)}), want: "True"},
		{name: "issubset", arg: NewListFromItems([]Object{Int(1)}), want: "False"},
		{name: "issuperset", arg: NewListFromItems([]Object{Int(1)}), want: "True"},
		{name: "issuperset", arg: NewListFromItems([]Object{Int(1), Int(3)}), want: "False"},
	} {
		got, err := callMember(t, f, tc.name, Tuple{tc.arg}, StringDict{})
		if err != nil {
			t.Errorf("frozenset.%s failed: %v", tc.name, err)
			continue
		}
		if text := memberText(t, got); text != tc.want {
			t.Errorf("frozenset.%s = %s, want %s", tc.name, text, tc.want)
		}
	}

	// Unbound calls through the type work for set and frozenset alike.
	if got, err := callMember(t, SetType, "copy", Tuple{setOfInts(1, 2)}, StringDict{}); err != nil {
		t.Errorf("set.copy({1, 2}) failed: %v", err)
	} else if text := setSortedText(t, got); text != "{1, 2}" {
		t.Errorf("set.copy({1, 2}) = %s, want {1, 2}", text)
	}
	if got, err := callMember(t, FrozenSetType, "union", Tuple{f, NewListFromItems([]Object{Int(3)})}, StringDict{}); err != nil {
		t.Errorf("frozenset.union(f, [3]) failed: %v", err)
	} else if _, ok := got.(*FrozenSet); !ok {
		t.Errorf("frozenset.union(f, [3]) = %T, want *FrozenSet", got)
	}
}

// TestSetMixedOperands checks the binary operators after phase 9: the four
// symbols report CPython 3.15's TypeErrors for a non-set operand (the old code
// printed "for &" for every operator), set and frozenset operands mix and the
// result type follows the left operand, and equality works across the two
// kinds.
func TestSetMixedOperands(t *testing.T) {
	list := NewListFromItems([]Object{Int(2)})
	s := setOfInts(1)
	f := frozenOfInts(2)

	for _, tc := range []struct {
		name string
		run  func() (Object, error)
		msg  string
	}{
		{name: "set-or-list", run: func() (Object, error) { return Or(s, list) },
			msg: "unsupported operand type(s) for |: 'set' and 'list'"},
		{name: "set-and-list", run: func() (Object, error) { return And(s, list) },
			msg: "unsupported operand type(s) for &: 'set' and 'list'"},
		{name: "set-sub-list", run: func() (Object, error) { return Sub(s, list) },
			msg: "unsupported operand type(s) for -: 'set' and 'list'"},
		{name: "set-xor-list", run: func() (Object, error) { return Xor(s, list) },
			msg: "unsupported operand type(s) for ^: 'set' and 'list'"},
		{name: "frozen-or-list", run: func() (Object, error) { return Or(f, list) },
			msg: "unsupported operand type(s) for |: 'frozenset' and 'list'"},
	} {
		_, err := tc.run()
		assertListTupleDictError(t, err, TypeError, tc.msg)
	}

	if got, err := Or(s, f); err != nil {
		t.Fatalf("set | frozenset failed: %v", err)
	} else if _, ok := got.(*Set); !ok {
		t.Errorf("set | frozenset = %T, want *Set", got)
	} else if text := setSortedText(t, got); text != "{1, 2}" {
		t.Errorf("set | frozenset = %s, want {1, 2}", text)
	}
	if got, err := Or(f, s); err != nil {
		t.Fatalf("frozenset | set failed: %v", err)
	} else if _, ok := got.(*FrozenSet); !ok {
		t.Errorf("frozenset | set = %T, want *FrozenSet", got)
	} else if text := setSortedText(t, got); text != "{1, 2}" {
		t.Errorf("frozenset | set = %s, want {1, 2}", text)
	}
	for _, tc := range []struct {
		name string
		run  func() (Object, error)
		want string
	}{
		{name: "and", run: func() (Object, error) { return And(setOfInts(1, 2), frozenOfInts(2)) }, want: "{2}"},
		{name: "sub", run: func() (Object, error) { return Sub(setOfInts(1, 2), frozenOfInts(2)) }, want: "{1}"},
		{name: "xor", run: func() (Object, error) { return Xor(setOfInts(1), frozenOfInts(2)) }, want: "{1, 2}"},
		{name: "frozen-and", run: func() (Object, error) { return And(frozenOfInts(1, 2), setOfInts(2)) }, want: "{2}"},
		{name: "frozen-sub", run: func() (Object, error) { return Sub(frozenOfInts(1, 2), setOfInts(2)) }, want: "{1}"},
		{name: "frozen-xor", run: func() (Object, error) { return Xor(frozenOfInts(1), setOfInts(2)) }, want: "{1, 2}"},
	} {
		got, err := tc.run()
		if err != nil {
			t.Errorf("%s failed: %v", tc.name, err)
			continue
		}
		if text := setSortedText(t, got); text != tc.want {
			t.Errorf("%s = %s, want %s", tc.name, text, tc.want)
		}
	}

	if eq, err := setOfInts(1, 2).M__eq__(frozenOfInts(1, 2)); err != nil {
		t.Fatalf("set.__eq__(frozenset) failed: %v", err)
	} else if eq != True {
		t.Errorf("set == frozenset = %v, want True", eq)
	}
	if eq, err := frozenOfInts(1, 2).M__eq__(setOfInts(1, 2)); err != nil {
		t.Fatalf("frozenset.__eq__(set) failed: %v", err)
	} else if eq != True {
		t.Errorf("frozenset == set = %v, want True", eq)
	}
	if ne, err := setOfInts(1).M__ne__(frozenOfInts(1)); err != nil {
		t.Fatalf("set.__ne__(frozenset) failed: %v", err)
	} else if ne != False {
		t.Errorf("set != equal frozenset = %v, want False", ne)
	}
	if eq, err := setOfInts(1).M__eq__(Int(1)); err != nil {
		t.Fatalf("set.__eq__(int) failed: %v", err)
	} else if eq != NotImplemented {
		t.Errorf("set == int = %v, want NotImplemented", eq)
	}
	if ne, err := setOfInts(1).M__ne__(Int(1)); err != nil {
		t.Fatalf("set.__ne__(int) failed: %v", err)
	} else if ne != NotImplemented {
		t.Errorf("set != int = %v, want NotImplemented", ne)
	}
}

// setMemberErrorCase describes one failing set or frozenset member call.
type setMemberErrorCase struct {
	name string
	run  func(t *testing.T) (Object, error)
	typ  *Type
	msg  string
}

// TestSetMemberErrors checks the exception classes and messages of the phase 9
// members against CPython 3.15's wording: every non-iterable argument, the
// argument counts, the keyword-argument rejection, the unbound-method and
// descriptor errors, KeyError for remove and pop, and the absence of the
// mutating methods from frozenset.
func TestSetMemberErrors(t *testing.T) {
	s := func() *Set { return setOfInts(1) }
	f := func() *FrozenSet { return frozenOfInts(1) }
	kw := func() StringDict {
		return NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)})
	}

	cases := []setMemberErrorCase{
		// Non-iterable arguments to every iterable-taking method.
		{name: "set-union-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "union", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-intersection-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "intersection", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-difference-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "difference", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-update-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "update", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-intersection-update-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "intersection_update", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-difference-update-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "difference_update", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-symmetric-difference-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-symmetric-difference-update-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference_update", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-issubset-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "issubset", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-issuperset-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "issuperset", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "set-isdisjoint-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "isdisjoint", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},

		// Argument counts and keyword arguments.
		{name: "set-add-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "add", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.add() takes exactly one argument (0 given)"},
		{name: "set-add-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "add", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "set.add() takes exactly one argument (2 given)"},
		{name: "set-add-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "add", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "set.add() takes no keyword arguments"},
		{name: "set-clear-arg", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "clear", Tuple{Int(1)}, StringDict{})
		}, typ: TypeError, msg: "set.clear() takes no arguments (1 given)"},
		{name: "set-clear-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "clear", Tuple{}, kw())
		}, typ: TypeError, msg: "set.clear() takes no keyword arguments"},
		{name: "set-copy-arg", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "copy", Tuple{Int(1)}, StringDict{})
		}, typ: TypeError, msg: "set.copy() takes no arguments (1 given)"},
		{name: "set-copy-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "copy", Tuple{}, kw())
		}, typ: TypeError, msg: "set.copy() takes no keyword arguments"},
		{name: "set-discard-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "discard", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.discard() takes exactly one argument (0 given)"},
		{name: "set-discard-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "discard", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "set.discard() takes exactly one argument (2 given)"},
		{name: "set-discard-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "discard", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "set.discard() takes no keyword arguments"},
		{name: "set-pop-arg", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "pop", Tuple{Int(1)}, StringDict{})
		}, typ: TypeError, msg: "set.pop() takes no arguments (1 given)"},
		{name: "set-pop-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "pop", Tuple{}, kw())
		}, typ: TypeError, msg: "set.pop() takes no keyword arguments"},
		{name: "set-remove-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "remove", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.remove() takes exactly one argument (0 given)"},
		{name: "set-remove-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "remove", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "set.remove() takes exactly one argument (2 given)"},
		{name: "set-remove-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "remove", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "set.remove() takes no keyword arguments"},
		{name: "set-symmetric-difference-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.symmetric_difference() takes exactly one argument (0 given)"},
		{name: "set-symmetric-difference-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "set.symmetric_difference() takes exactly one argument (2 given)"},
		{name: "set-symmetric-difference-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "set.symmetric_difference() takes no keyword arguments"},
		{name: "set-symmetric-difference-update-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference_update", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.symmetric_difference_update() takes exactly one argument (0 given)"},
		{name: "set-symmetric-difference-update-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference_update", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "set.symmetric_difference_update() takes exactly one argument (2 given)"},
		{name: "set-symmetric-difference-update-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "symmetric_difference_update", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "set.symmetric_difference_update() takes no keyword arguments"},
		{name: "set-union-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "union", Tuple{}, kw())
		}, typ: TypeError, msg: "set.union() takes no keyword arguments"},
		{name: "set-intersection-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "intersection", Tuple{}, kw())
		}, typ: TypeError, msg: "set.intersection() takes no keyword arguments"},
		{name: "set-difference-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "difference", Tuple{}, kw())
		}, typ: TypeError, msg: "set.difference() takes no keyword arguments"},
		{name: "set-update-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "update", Tuple{}, kw())
		}, typ: TypeError, msg: "set.update() takes no keyword arguments"},
		{name: "set-intersection-update-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "intersection_update", Tuple{}, kw())
		}, typ: TypeError, msg: "set.intersection_update() takes no keyword arguments"},
		{name: "set-difference-update-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "difference_update", Tuple{}, kw())
		}, typ: TypeError, msg: "set.difference_update() takes no keyword arguments"},
		{name: "set-isdisjoint-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "isdisjoint", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.isdisjoint() takes exactly one argument (0 given)"},
		{name: "set-issubset-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "issubset", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.issubset() takes exactly one argument (0 given)"},
		{name: "set-issuperset-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "issuperset", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "set.issuperset() takes exactly one argument (0 given)"},

		// KeyError cases.
		{name: "set-remove-absent-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, s(), "remove", Tuple{Int(2)}, StringDict{})
		}, typ: KeyError, msg: "2"},
		{name: "set-remove-absent-str", run: func(t *testing.T) (Object, error) {
			return callMember(t, NewSetFromItems([]Object{String("a")}), "remove", Tuple{String("b")}, StringDict{})
		}, typ: KeyError, msg: "'b'"},
		{name: "set-pop-empty", run: func(t *testing.T) (Object, error) {
			return callMember(t, NewSet(), "pop", Tuple{}, StringDict{})
		}, typ: KeyError, msg: "'pop from an empty set'"},

		// Unbound and descriptor errors.
		{name: "set-unbound-copy-no-arg", run: func(t *testing.T) (Object, error) {
			return ltdRegisteredMethod(t, SetType, "copy").Call(SetType, Tuple{})
		}, typ: TypeError, msg: "unbound method set.copy() needs an argument"},
		{name: "set-unbound-copy-wrong-receiver", run: func(t *testing.T) (Object, error) {
			return ltdRegisteredMethod(t, SetType, "copy").Call(SetType,
				Tuple{NewListFromItems([]Object{Int(1)})})
		}, typ: TypeError, msg: "descriptor 'copy' for 'set' objects doesn't apply to a 'list' object"},
		{name: "frozen-unbound-copy-no-arg", run: func(t *testing.T) (Object, error) {
			return ltdRegisteredMethod(t, FrozenSetType, "copy").Call(FrozenSetType, Tuple{})
		}, typ: TypeError, msg: "unbound method frozenset.copy() needs an argument"},
		{name: "frozen-unbound-copy-wrong-receiver", run: func(t *testing.T) (Object, error) {
			return ltdRegisteredMethod(t, FrozenSetType, "copy").Call(FrozenSetType,
				Tuple{setOfInts(1)})
		}, typ: TypeError, msg: "descriptor 'copy' for 'frozenset' objects doesn't apply to a 'set' object"},

		// frozenset argument-count, keyword and non-iterable errors.
		{name: "frozen-copy-arg", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "copy", Tuple{Int(1)}, StringDict{})
		}, typ: TypeError, msg: "frozenset.copy() takes no arguments (1 given)"},
		{name: "frozen-copy-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "copy", Tuple{}, kw())
		}, typ: TypeError, msg: "frozenset.copy() takes no keyword arguments"},
		{name: "frozen-difference-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "difference", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-intersection-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "intersection", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-symmetric-difference-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "symmetric_difference", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-union-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "union", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-isdisjoint-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "isdisjoint", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "frozenset.isdisjoint() takes exactly one argument (0 given)"},
		{name: "frozen-isdisjoint-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "isdisjoint", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-issubset-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "issubset", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "frozenset.issubset() takes exactly one argument (0 given)"},
		{name: "frozen-issubset-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "issubset", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-issuperset-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "issuperset", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "frozenset.issuperset() takes exactly one argument (0 given)"},
		{name: "frozen-issuperset-int", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "issuperset", Tuple{Int(5)}, StringDict{})
		}, typ: TypeError, msg: "'int' object is not iterable"},
		{name: "frozen-symmetric-difference-zero", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "symmetric_difference", Tuple{}, StringDict{})
		}, typ: TypeError, msg: "frozenset.symmetric_difference() takes exactly one argument (0 given)"},
		{name: "frozen-symmetric-difference-two", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "symmetric_difference", Tuple{Int(1), Int(2)}, StringDict{})
		}, typ: TypeError, msg: "frozenset.symmetric_difference() takes exactly one argument (2 given)"},
		{name: "frozen-symmetric-difference-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "symmetric_difference", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "frozenset.symmetric_difference() takes no keyword arguments"},
		{name: "frozen-union-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "union", Tuple{}, kw())
		}, typ: TypeError, msg: "frozenset.union() takes no keyword arguments"},
		{name: "frozen-isdisjoint-kw", run: func(t *testing.T) (Object, error) {
			return callMember(t, f(), "isdisjoint", Tuple{Int(1)}, kw())
		}, typ: TypeError, msg: "frozenset.isdisjoint() takes no keyword arguments"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run(t)
			assertListTupleDictError(t, err, tc.typ, tc.msg)
		})
	}
}
