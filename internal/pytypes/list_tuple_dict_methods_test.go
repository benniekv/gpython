// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"testing"
)

// listTupleDictErrText returns Python's str() of an exception returned by a
// list, tuple or dict member, or the Go error string when it is not a Python
// exception.
func listTupleDictErrText(err error) string {
	var exc *Exception
	switch e := err.(type) {
	case *Exception:
		exc = e
	case ExceptionInfo:
		if v, ok := e.Value.(*Exception); ok {
			exc = v
		}
	}
	if exc == nil {
		return err.Error()
	}
	if msg, err := StrAsString(exc); err == nil {
		return msg
	}
	return exc.Error()
}

// assertListTupleDictError checks the exception class and message of a list,
// tuple or dict member failure against CPython 3.15's type and text.
func assertListTupleDictError(t *testing.T, err error, wantType *Type, wantMsg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s(%q)", wantType.Name, wantMsg)
	}
	if !IsException(wantType, err) {
		t.Fatalf("got exception %v, want %s", err, wantType.Name)
	}
	if got := listTupleDictErrText(err); got != wantMsg {
		t.Errorf("exception message = %q, want %q", got, wantMsg)
	}
}

// listMemberNames is CPython 3.15.3's dir(list) without the dunder names: the
// 8 members added in phase 8 plus the pre-existing append, extend and sort.
var listMemberNames = []string{
	"append", "clear", "copy", "count", "extend", "index", "insert", "pop",
	"remove", "reverse", "sort",
}

// tupleMemberNames is CPython 3.15.3's dir(tuple) without the dunder names:
// the 2 members added in phase 8.
var tupleMemberNames = []string{
	"count", "index",
}

// dictMemberNames is CPython 3.15.3's dir(dict) without the dunder names: the
// 7 members added in phase 8 plus the pre-existing get, items, keys, update
// and values.
var dictMemberNames = []string{
	"clear", "copy", "fromkeys", "get", "items", "keys", "pop", "popitem",
	"setdefault", "update", "values",
}

// TestListTupleDictMemberSurface checks that ListType, TupleType and
// StringDictType expose exactly the public names CPython 3.15's dir() lists
// for list, tuple and dict, and that the three dict union operators are
// reachable as special methods on a dict instance.
func TestListTupleDictMemberSurface(t *testing.T) {
	for _, tc := range []struct {
		typ   *Type
		names []string
	}{
		{typ: ListType, names: listMemberNames},
		{typ: TupleType, names: tupleMemberNames},
		{typ: StringDictType, names: dictMemberNames},
	} {
		for _, name := range tc.names {
			if _, ok := tc.typ.Dict.Get(name); !ok {
				t.Errorf("%s.%s is missing from %s.Dict", tc.typ.Name, name, tc.typ.Name)
			}
		}
		if got := publicDictNames(tc.typ); len(got) != len(tc.names) {
			t.Errorf("%s public names = %v, want exactly %v", tc.typ.Name, got, tc.names)
		}
	}

	// The union operators are Go methods on StringDict (M__or__, M__ror__,
	// M__ior__), reached through GetAttrString's special-method reflection
	// like every other operator in gpython. CPython's dir(dict) lists them
	// as __ior__, __or__ and __ror__.
	d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
	for _, name := range []string{"__or__", "__ror__", "__ior__"} {
		fn, err := GetAttrString(d, name)
		if err != nil {
			t.Errorf("dict.%s is not reachable: %v", name, err)
			continue
		}
		if _, ok := fn.(I__call__); !ok {
			t.Errorf("dict.%s = %v, want a callable", name, fn)
		}
	}
}

// TestListMemberResults checks the results and in-place effects of the 8 list
// members against python3.15's answers, through the Python attribute path.
// Each subtest gets its own list so one member cannot change another's input.
func TestListMemberResults(t *testing.T) {
	t.Run("clear", func(t *testing.T) {
		l := NewListFromItems([]Object{Int(1), Int(2), Int(3)})
		got, err := callMember(t, l, "clear", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("clear failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("clear() = %s, want None", text)
		}
		if text := memberText(t, l); text != "[]" {
			t.Errorf("list after clear = %s, want []", text)
		}
	})

	t.Run("copy", func(t *testing.T) {
		l := NewListFromItems([]Object{Int(1), Int(2)})
		got, err := callMember(t, l, "copy", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("copy failed: %v", err)
		}
		cp, ok := got.(*List)
		if !ok {
			t.Fatalf("copy() = %T, want *List", got)
		}
		if cp == l {
			t.Errorf("copy() returned the same list")
		}
		if text := memberText(t, cp); text != "[1, 2]" {
			t.Errorf("copy() = %s, want [1, 2]", text)
		}
		cp.Append(Int(3))
		if text := memberText(t, l); text != "[1, 2]" {
			t.Errorf("list changed through its copy: %s", text)
		}
	})

	countCases := []struct {
		name string
		self *List
		arg  Object
		want string
	}{
		{name: "repeated", self: NewListFromItems([]Object{Int(1), Int(2), Int(1), Int(1)}), arg: Int(1), want: "3"},
		{name: "absent", self: NewListFromItems([]Object{Int(1), Int(2)}), arg: Int(9), want: "0"},
		{name: "equal-int-float", self: NewListFromItems([]Object{Int(1), Int(2)}), arg: Float(1.0), want: "1"},
		{name: "empty", self: NewList(), arg: Int(1), want: "0"},
	}
	for _, tc := range countCases {
		t.Run("count-"+tc.name, func(t *testing.T) {
			got, err := callMember(t, tc.self, "count", Tuple{tc.arg}, StringDict{})
			if err != nil {
				t.Fatalf("count failed: %v", err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("count() = %s, want %s", text, tc.want)
			}
		})
	}

	indexCases := []struct {
		name string
		self *List
		args Tuple
		want string
	}{
		{name: "first", self: NewListFromItems([]Object{Int(1), Int(2), Int(3)}), args: Tuple{Int(2)}, want: "1"},
		{name: "repeated-first", self: NewListFromItems([]Object{Int(1), Int(2), Int(1)}), args: Tuple{Int(1), Int(1)}, want: "2"},
		{name: "start-stop", self: NewListFromItems([]Object{Int(1), Int(2), Int(3)}), args: Tuple{Int(2), Int(1), Int(3)}, want: "1"},
		{name: "negative-start", self: NewListFromItems([]Object{Int(1), Int(2), Int(3)}), args: Tuple{Int(3), Int(-1)}, want: "2"},
		{name: "clamped-bounds", self: NewListFromItems([]Object{Int(1), Int(2)}), args: Tuple{Int(1), Int(-10), Int(10)}, want: "0"},
		{name: "empty", self: NewList(), args: Tuple{Int(1)}, want: ""},
	}
	for _, tc := range indexCases {
		t.Run("index-"+tc.name, func(t *testing.T) {
			got, err := callMember(t, tc.self, "index", tc.args, StringDict{})
			if tc.want == "" {
				assertListTupleDictError(t, err, ValueError, "list.index(x): x not in list")
				return
			}
			if err != nil {
				t.Fatalf("index failed: %v", err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("index() = %s, want %s", text, tc.want)
			}
		})
	}

	insertCases := []struct {
		name  string
		index int
		value Object
		want  string
	}{
		{name: "middle", index: 1, value: Int(9), want: "[1, 9, 2]"},
		{name: "front", index: 0, value: Int(9), want: "[9, 1, 2]"},
		{name: "end", index: 2, value: Int(9), want: "[1, 2, 9]"},
		{name: "high-clamped", index: 100, value: Int(9), want: "[1, 2, 9]"},
		{name: "negative", index: -1, value: Int(9), want: "[1, 9, 2]"},
		{name: "low-clamped", index: -100, value: Int(9), want: "[9, 1, 2]"},
	}
	for _, tc := range insertCases {
		t.Run("insert-"+tc.name, func(t *testing.T) {
			l := NewListFromItems([]Object{Int(1), Int(2)})
			got, err := callMember(t, l, "insert", Tuple{Int(tc.index), tc.value}, StringDict{})
			if err != nil {
				t.Fatalf("insert failed: %v", err)
			}
			if text := memberText(t, got); text != "None" {
				t.Errorf("insert() = %s, want None", text)
			}
			if text := memberText(t, l); text != tc.want {
				t.Errorf("list after insert = %s, want %s", text, tc.want)
			}
		})
	}

	popCases := []struct {
		name string
		args Tuple
		want string
		left string
	}{
		{name: "default", args: Tuple{}, want: "3", left: "[1, 2]"},
		{name: "negative", args: Tuple{Int(-1)}, want: "3", left: "[1, 2]"},
		{name: "zero", args: Tuple{Int(0)}, want: "1", left: "[2, 3]"},
		{name: "middle", args: Tuple{Int(1)}, want: "2", left: "[1, 3]"},
	}
	for _, tc := range popCases {
		t.Run("pop-"+tc.name, func(t *testing.T) {
			l := NewListFromItems([]Object{Int(1), Int(2), Int(3)})
			got, err := callMember(t, l, "pop", tc.args, StringDict{})
			if err != nil {
				t.Fatalf("pop failed: %v", err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("pop() = %s, want %s", text, tc.want)
			}
			if text := memberText(t, l); text != tc.left {
				t.Errorf("list after pop = %s, want %s", text, tc.left)
			}
		})
	}

	t.Run("remove", func(t *testing.T) {
		l := NewListFromItems([]Object{Int(1), Int(2), Int(1)})
		got, err := callMember(t, l, "remove", Tuple{Int(1)}, StringDict{})
		if err != nil {
			t.Fatalf("remove failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("remove() = %s, want None", text)
		}
		if text := memberText(t, l); text != "[2, 1]" {
			t.Errorf("list after remove = %s, want [2, 1]", text)
		}
	})

	t.Run("reverse", func(t *testing.T) {
		l := NewListFromItems([]Object{Int(1), Int(2), Int(3), Int(4)})
		got, err := callMember(t, l, "reverse", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("reverse failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("reverse() = %s, want None", text)
		}
		if text := memberText(t, l); text != "[4, 3, 2, 1]" {
			t.Errorf("list after reverse = %s, want [4, 3, 2, 1]", text)
		}
	})

	// The unbound call through the type, as CPython 3.15's method descriptor
	// allows: list.copy([1, 2]).
	t.Run("unbound", func(t *testing.T) {
		l := NewListFromItems([]Object{Int(1), Int(2)})
		got, err := callMember(t, ListType, "copy", Tuple{l}, StringDict{})
		if err != nil {
			t.Fatalf("list.copy failed: %v", err)
		}
		if text := memberText(t, got); text != "[1, 2]" {
			t.Errorf("list.copy([1, 2]) = %s, want [1, 2]", text)
		}
	})
}

// TestTupleMemberResults checks the results of tuple.count and tuple.index
// against python3.15's answers, including the optional index bounds and the
// unbound form tuple.count((1, 2, 1), 1).
func TestTupleMemberResults(t *testing.T) {
	base := Tuple{Int(1), Int(2), Int(1), Int(3)}

	t.Run("count", func(t *testing.T) {
		got, err := callMember(t, Tuple{Int(1), Int(2), Int(1), Int(1)}, "count", Tuple{Int(1)}, StringDict{})
		if err != nil {
			t.Fatalf("count failed: %v", err)
		}
		if text := memberText(t, got); text != "3" {
			t.Errorf("count() = %s, want 3", text)
		}
		got, err = callMember(t, Tuple{Int(1), Int(2)}, "count", Tuple{Int(9)}, StringDict{})
		if err != nil {
			t.Fatalf("count absent failed: %v", err)
		}
		if text := memberText(t, got); text != "0" {
			t.Errorf("count(9) = %s, want 0", text)
		}
	})

	indexCases := []struct {
		name string
		args Tuple
		want string
	}{
		{name: "first", args: Tuple{Int(2)}, want: "1"},
		{name: "repeated-start", args: Tuple{Int(1), Int(1)}, want: "2"},
		{name: "start-stop", args: Tuple{Int(1), Int(1), Int(3)}, want: "2"},
		{name: "negative-start", args: Tuple{Int(3), Int(-1)}, want: "3"},
		{name: "clamped", args: Tuple{Int(1), Int(-10), Int(10)}, want: "0"},
	}
	for _, tc := range indexCases {
		t.Run("index-"+tc.name, func(t *testing.T) {
			got, err := callMember(t, base, "index", tc.args, StringDict{})
			if err != nil {
				t.Fatalf("index failed: %v", err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("index() = %s, want %s", text, tc.want)
			}
		})
	}

	t.Run("index-missing", func(t *testing.T) {
		_, err := callMember(t, base, "index", Tuple{Int(9)}, StringDict{})
		assertListTupleDictError(t, err, ValueError, "tuple.index(x): x not in tuple")
	})

	t.Run("unbound", func(t *testing.T) {
		got, err := callMember(t, TupleType, "count", Tuple{Tuple{Int(1), Int(2), Int(1)}, Int(1)}, StringDict{})
		if err != nil {
			t.Fatalf("tuple.count failed: %v", err)
		}
		if text := memberText(t, got); text != "2" {
			t.Errorf("tuple.count((1, 2, 1), 1) = %s, want 2", text)
		}
		got, err = callMember(t, TupleType, "index", Tuple{base, Int(3)}, StringDict{})
		if err != nil {
			t.Fatalf("tuple.index failed: %v", err)
		}
		if text := memberText(t, got); text != "3" {
			t.Errorf("tuple.index((1, 2, 1, 3), 3) = %s, want 3", text)
		}
	})
}

// TestDictMemberResults checks the results and in-place effects of the phase 8
// dict members against python3.15's answers, through the Python attribute
// path.
func TestDictMemberResults(t *testing.T) {
	t.Run("clear", func(t *testing.T) {
		d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)})
		got, err := callMember(t, d, "clear", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("clear failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("clear() = %s, want None", text)
		}
		if text := memberText(t, d); text != "{}" {
			t.Errorf("dict after clear = %s, want {}", text)
		}
	})

	t.Run("copy", func(t *testing.T) {
		d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)})
		got, err := callMember(t, d, "copy", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("copy failed: %v", err)
		}
		cp, ok := got.(StringDict)
		if !ok {
			t.Fatalf("copy() = %T, want StringDict", got)
		}
		if text := memberText(t, cp); text != "{'a': 1, 'b': 2}" {
			t.Errorf("copy() = %s, want {'a': 1, 'b': 2}", text)
		}
		cp.Set("c", Int(3))
		if text := memberText(t, d); text != "{'a': 1, 'b': 2}" {
			t.Errorf("original changed through its copy: %s", text)
		}
	})

	t.Run("fromkeys", func(t *testing.T) {
		// The classmethod form dict.fromkeys(...).
		got, err := callMember(t, StringDictType, "fromkeys", Tuple{NewListFromStrings([]string{"a", "b"})}, StringDict{})
		if err != nil {
			t.Fatalf("dict.fromkeys failed: %v", err)
		}
		if text := memberText(t, got); text != "{'a': None, 'b': None}" {
			t.Errorf("dict.fromkeys(['a', 'b']) = %s, want {'a': None, 'b': None}", text)
		}
		// The instance form d.fromkeys(...) with an explicit value.
		src := NewStringDict()
		got, err = callMember(t, src, "fromkeys", Tuple{NewListFromStrings([]string{"a", "b"}), Int(0)}, StringDict{})
		if err != nil {
			t.Fatalf("d.fromkeys failed: %v", err)
		}
		if text := memberText(t, got); text != "{'a': 0, 'b': 0}" {
			t.Errorf("d.fromkeys(['a', 'b'], 0) = %s, want {'a': 0, 'b': 0}", text)
		}
		if text := memberText(t, src); text != "{}" {
			t.Errorf("d.fromkeys changed its receiver: %s", text)
		}
		// A string iterable yields its characters as keys.
		got, err = callMember(t, StringDictType, "fromkeys", Tuple{String("ab"), Int(1)}, StringDict{})
		if err != nil {
			t.Fatalf("dict.fromkeys('ab', 1) failed: %v", err)
		}
		if text := memberText(t, got); text != "{'a': 1, 'b': 1}" {
			t.Errorf("dict.fromkeys('ab', 1) = %s, want {'a': 1, 'b': 1}", text)
		}
		// A repeated key keeps its first position.
		got, err = callMember(t, StringDictType, "fromkeys", Tuple{NewListFromStrings([]string{"b", "a", "b"})}, StringDict{})
		if err != nil {
			t.Fatalf("dict.fromkeys repeated failed: %v", err)
		}
		if text := memberText(t, got); text != "{'b': None, 'a': None}" {
			t.Errorf("dict.fromkeys repeated = %s, want {'b': None, 'a': None}", text)
		}
	})

	t.Run("pop", func(t *testing.T) {
		d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)})
		got, err := callMember(t, d, "pop", Tuple{String("a")}, StringDict{})
		if err != nil {
			t.Fatalf("pop failed: %v", err)
		}
		if text := memberText(t, got); text != "1" {
			t.Errorf("pop('a') = %s, want 1", text)
		}
		if text := memberText(t, d); text != "{'b': 2}" {
			t.Errorf("dict after pop = %s, want {'b': 2}", text)
		}
		got, err = callMember(t, d, "pop", Tuple{String("z"), Int(99)}, StringDict{})
		if err != nil {
			t.Fatalf("pop default failed: %v", err)
		}
		if text := memberText(t, got); text != "99" {
			t.Errorf("pop('z', 99) = %s, want 99", text)
		}
		_, err = callMember(t, d, "pop", Tuple{String("z")}, StringDict{})
		assertListTupleDictError(t, err, KeyError, "'z'")
	})

	t.Run("popitem", func(t *testing.T) {
		d := NewStringDictFromItems(
			DictItem{Key: "a", Value: Int(1)},
			DictItem{Key: "b", Value: Int(2)},
			DictItem{Key: "c", Value: Int(3)},
		)
		// CPython 3.7 and later pop the last inserted pair first.
		got, err := callMember(t, d, "popitem", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("popitem failed: %v", err)
		}
		if text := memberText(t, got); text != "('c', 3)" {
			t.Errorf("popitem() = %s, want ('c', 3)", text)
		}
		if text := memberText(t, d); text != "{'a': 1, 'b': 2}" {
			t.Errorf("dict after popitem = %s, want {'a': 1, 'b': 2}", text)
		}
		got, err = callMember(t, d, "popitem", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("second popitem failed: %v", err)
		}
		if text := memberText(t, got); text != "('b', 2)" {
			t.Errorf("second popitem() = %s, want ('b', 2)", text)
		}
		got, err = callMember(t, d, "popitem", Tuple{}, StringDict{})
		if err != nil {
			t.Fatalf("third popitem failed: %v", err)
		}
		if text := memberText(t, got); text != "('a', 1)" {
			t.Errorf("third popitem() = %s, want ('a', 1)", text)
		}
		_, err = callMember(t, d, "popitem", Tuple{}, StringDict{})
		assertListTupleDictError(t, err, KeyError, "'popitem(): dictionary is empty'")
	})

	t.Run("setdefault", func(t *testing.T) {
		d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		got, err := callMember(t, d, "setdefault", Tuple{String("a"), Int(5)}, StringDict{})
		if err != nil {
			t.Fatalf("setdefault present failed: %v", err)
		}
		if text := memberText(t, got); text != "1" {
			t.Errorf("setdefault('a', 5) = %s, want 1", text)
		}
		got, err = callMember(t, d, "setdefault", Tuple{String("b"), Int(5)}, StringDict{})
		if err != nil {
			t.Fatalf("setdefault absent failed: %v", err)
		}
		if text := memberText(t, got); text != "5" {
			t.Errorf("setdefault('b', 5) = %s, want 5", text)
		}
		got, err = callMember(t, d, "setdefault", Tuple{String("c")}, StringDict{})
		if err != nil {
			t.Fatalf("setdefault default None failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("setdefault('c') = %s, want None", text)
		}
		if text := memberText(t, d); text != "{'a': 1, 'b': 5, 'c': None}" {
			t.Errorf("dict after setdefault = %s, want {'a': 1, 'b': 5, 'c': None}", text)
		}
	})

	// Phase 56 generalized dict keys: a non-string hashable key is accepted
	// and rendered by dict.__repr__, matching CPython 3.15.
	t.Run("non-string-key", func(t *testing.T) {
		got, err := callMember(t, StringDictType, "fromkeys", Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{})
		if err != nil {
			t.Fatalf("dict.fromkeys([1]) failed: %v", err)
		}
		if text := memberText(t, got); text != "{1: None}" {
			t.Errorf("dict.fromkeys([1]) = %s, want {1: None}", text)
		}
		d := NewStringDict()
		got, err = callMember(t, d, "setdefault", Tuple{Int(1)}, StringDict{})
		if err != nil {
			t.Fatalf("setdefault(1) failed: %v", err)
		}
		if text := memberText(t, got); text != "None" {
			t.Errorf("setdefault(1) = %s, want None", text)
		}
		if text := memberText(t, d); text != "{1: None}" {
			t.Errorf("dict after setdefault(1) = %s, want {1: None}", text)
		}
	})

	t.Run("unbound-copy", func(t *testing.T) {
		d := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		got, err := callMember(t, StringDictType, "copy", Tuple{d}, StringDict{})
		if err != nil {
			t.Fatalf("dict.copy(d) failed: %v", err)
		}
		if text := memberText(t, got); text != "{'a': 1}" {
			t.Errorf("dict.copy({'a': 1}) = %s, want {'a': 1}", text)
		}
	})
}

// TestDictUnionOperators checks PEP 584 dict union against python3.15:
// `a | b` returns a new dict with a's keys first, an existing key keeps a's
// position with b's value, a key only in b is appended in b's order; the
// operands are unchanged; `a |= b` mutates in place, keeps the identity and
// accepts an iterable of pairs like update(); and a non-dict operand gives
// CPython 3.15's exact TypeError.
func TestDictUnionOperators(t *testing.T) {
	unionCases := []struct {
		name string
		a    StringDict
		b    StringDict
		want string
	}{
		{
			name: "disjoint",
			a:    NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)}),
			b:    NewStringDictFromItems(DictItem{Key: "c", Value: Int(3)}),
			want: "{'a': 1, 'b': 2, 'c': 3}",
		},
		{
			name: "shared-key-middle",
			a:    NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)}),
			b:    NewStringDictFromItems(DictItem{Key: "c", Value: Int(3)}, DictItem{Key: "a", Value: Int(9)}, DictItem{Key: "d", Value: Int(4)}),
			want: "{'a': 9, 'b': 2, 'c': 3, 'd': 4}",
		},
		{
			name: "shared-key-first",
			a:    NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}, DictItem{Key: "y", Value: Int(2)}),
			b:    NewStringDictFromItems(DictItem{Key: "y", Value: Int(3)}, DictItem{Key: "z", Value: Int(4)}, DictItem{Key: "x", Value: Int(5)}),
			want: "{'x': 5, 'y': 3, 'z': 4}",
		},
		{
			name: "empty-left",
			a:    NewStringDict(),
			b:    NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}),
			want: "{'a': 1}",
		},
		{
			name: "empty-right",
			a:    NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}),
			b:    NewStringDict(),
			want: "{'a': 1}",
		},
	}
	for _, tc := range unionCases {
		t.Run("union-"+tc.name, func(t *testing.T) {
			aBefore := memberText(t, tc.a)
			bBefore := memberText(t, tc.b)
			got, err := Or(tc.a, tc.b)
			if err != nil {
				t.Fatalf("a | b failed: %v", err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("a | b = %s, want %s", text, tc.want)
			}
			if text := memberText(t, tc.a); text != aBefore {
				t.Errorf("a changed by |: %s, want %s", text, aBefore)
			}
			if text := memberText(t, tc.b); text != bBefore {
				t.Errorf("b changed by |: %s, want %s", text, bBefore)
			}
		})
	}

	t.Run("new-object", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		b := NewStringDictFromItems(DictItem{Key: "b", Value: Int(2)})
		got, err := Or(a, b)
		if err != nil {
			t.Fatalf("a | b failed: %v", err)
		}
		d := got.(StringDict)
		d.Set("c", Int(3))
		if text := memberText(t, a); text != "{'a': 1}" {
			t.Errorf("mutating the union changed a: %s", text)
		}
		if text := memberText(t, b); text != "{'b': 2}" {
			t.Errorf("mutating the union changed b: %s", text)
		}
	})

	t.Run("or-not-implemented", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		got, err := a.M__or__(Int(1))
		if err != nil {
			t.Fatalf("__or__ failed: %v", err)
		}
		if got != NotImplemented {
			t.Errorf("dict.__or__(int) = %v, want NotImplemented", got)
		}
		got, err = a.M__ror__(Int(1))
		if err != nil {
			t.Fatalf("__ror__ failed: %v", err)
		}
		if got != NotImplemented {
			t.Errorf("dict.__ror__(int) = %v, want NotImplemented", got)
		}
	})

	t.Run("or-type-error", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		_, err := Or(a, Int(1))
		assertListTupleDictError(t, err, TypeError, "unsupported operand type(s) for |: 'dict' and 'int'")
		_, err = Or(Int(1), a)
		assertListTupleDictError(t, err, TypeError, "unsupported operand type(s) for |: 'int' and 'dict'")
	})

	t.Run("ror-order", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		b := NewStringDictFromItems(DictItem{Key: "b", Value: Int(2)})
		got, err := a.M__ror__(b)
		if err != nil {
			t.Fatalf("__ror__ failed: %v", err)
		}
		if text := memberText(t, got); text != "{'b': 2, 'a': 1}" {
			t.Errorf("a.__ror__(b) = %s, want {'b': 2, 'a': 1}", text)
		}
	})

	t.Run("ior-dict", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}, DictItem{Key: "b", Value: Int(2)})
		b := NewStringDictFromItems(DictItem{Key: "c", Value: Int(3)}, DictItem{Key: "a", Value: Int(9)})
		got, err := IOr(a, b)
		if err != nil {
			t.Fatalf("a |= b failed: %v", err)
		}
		d, ok := got.(StringDict)
		if !ok || d.data != a.data {
			t.Errorf("a |= b returned a different dict, want a itself")
		}
		if text := memberText(t, a); text != "{'a': 9, 'b': 2, 'c': 3}" {
			t.Errorf("a after a |= b = %s, want {'a': 9, 'b': 2, 'c': 3}", text)
		}
		if text := memberText(t, b); text != "{'c': 3, 'a': 9}" {
			t.Errorf("b changed by a |= b: %s", text)
		}
	})

	t.Run("ior-iterable", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		pairs := NewListFromItems([]Object{
			Tuple{String("b"), Int(2)},
			Tuple{String("a"), Int(9)},
		})
		got, err := IOr(a, pairs)
		if err != nil {
			t.Fatalf("a |= iterable failed: %v", err)
		}
		if text := memberText(t, got); text != "{'a': 9, 'b': 2}" {
			t.Errorf("a |= pairs = %s, want {'a': 9, 'b': 2}", text)
		}
	})

	t.Run("ior-type-error", func(t *testing.T) {
		a := NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)})
		_, err := IOr(a, Int(5))
		assertListTupleDictError(t, err, TypeError, "'int' object is not iterable")
	})
}

// ltdRegisteredMethod fetches a registered method from a type dictionary so a
// test can call it the way the VM does when the method is read from the type,
// with the type object as self.
func ltdRegisteredMethod(t *testing.T, typ *Type, name string) *Method {
	t.Helper()
	obj, ok := typ.Dict.Get(name)
	if !ok {
		t.Fatalf("%s.%s is not registered", typ.Name, name)
	}
	return obj.(*Method)
}

// TestListTupleDictMemberErrors checks the exception classes and messages of
// the phase 8 members against CPython 3.15's wording, including the
// argument-count errors, the unbound-method errors and the slice-index
// wording of list.index and tuple.index.
func TestListTupleDictMemberErrors(t *testing.T) {
	list := func(items ...Object) *List { return NewListFromItems(items) }
	cases := []struct {
		name string
		run  func(t *testing.T) (Object, error)
		typ  *Type
		msg  string
	}{
		// list
		{
			name: "clear-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "clear", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "list.clear() takes no arguments (1 given)",
		},
		{
			name: "copy-arg",
			run:  func(t *testing.T) (Object, error) { return callMember(t, list(), "copy", Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError, msg: "list.copy() takes no arguments (1 given)",
		},
		{
			name: "reverse-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(), "reverse", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "list.reverse() takes no arguments (1 given)",
		},
		{
			name: "count-no-args",
			run:  func(t *testing.T) (Object, error) { return callMember(t, list(), "count", Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "list.count() takes exactly one argument (0 given)",
		},
		{
			name: "count-two-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "count", Tuple{Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "list.count() takes exactly one argument (2 given)",
		},
		{
			name: "index-no-args",
			run:  func(t *testing.T) (Object, error) { return callMember(t, list(Int(1)), "index", Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "index expected at least 1 argument, got 0",
		},
		{
			name: "index-four-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "index", Tuple{Int(1), Int(2), Int(3), Int(4)}, StringDict{})
			},
			typ: TypeError, msg: "index expected at most 3 arguments, got 4",
		},
		{
			name: "index-bad-bound",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "index", Tuple{Int(1), String("a")}, StringDict{})
			},
			typ: TypeError, msg: "slice indices must be integers or have an __index__ method",
		},
		{
			name: "index-not-found",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1), Int(2)), "index", Tuple{Int(9)}, StringDict{})
			},
			typ: ValueError, msg: "list.index(x): x not in list",
		},
		{
			name: "index-bounds-exclude",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1), Int(2), Int(3)), "index", Tuple{Int(2), Int(0), Int(1)}, StringDict{})
			},
			typ: ValueError, msg: "list.index(x): x not in list",
		},
		{
			name: "insert-one-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(), "insert", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "insert expected 2 arguments, got 1",
		},
		{
			name: "insert-three-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(), "insert", Tuple{Int(1), Int(2), Int(3)}, StringDict{})
			},
			typ: TypeError, msg: "insert expected 2 arguments, got 3",
		},
		{
			name: "insert-bad-index",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(), "insert", Tuple{String("a"), Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "'str' object cannot be interpreted as an integer",
		},
		{
			name: "pop-empty",
			run:  func(t *testing.T) (Object, error) { return callMember(t, list(), "pop", Tuple{}, StringDict{}) },
			typ:  IndexError, msg: "pop from empty list",
		},
		{
			name: "pop-empty-with-index",
			run:  func(t *testing.T) (Object, error) { return callMember(t, list(), "pop", Tuple{Int(5)}, StringDict{}) },
			typ:  IndexError, msg: "pop from empty list",
		},
		{
			name: "pop-high",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1), Int(2), Int(3)), "pop", Tuple{Int(3)}, StringDict{})
			},
			typ: IndexError, msg: "pop index out of range",
		},
		{
			name: "pop-low",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1), Int(2), Int(3)), "pop", Tuple{Int(-4)}, StringDict{})
			},
			typ: IndexError, msg: "pop index out of range",
		},
		{
			name: "pop-bad-index",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "pop", Tuple{String("a")}, StringDict{})
			},
			typ: TypeError, msg: "'str' object cannot be interpreted as an integer",
		},
		{
			name: "pop-two-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "pop", Tuple{Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "pop expected at most 1 argument, got 2",
		},
		{
			name: "remove-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "remove", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "list.remove() takes exactly one argument (0 given)",
		},
		{
			name: "remove-two-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1)), "remove", Tuple{Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "list.remove() takes exactly one argument (2 given)",
		},
		{
			name: "remove-missing",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, list(Int(1), Int(2)), "remove", Tuple{Int(3)}, StringDict{})
			},
			typ: ValueError, msg: "list.remove(x): x not in list",
		},
		{
			name: "list-descriptor-wrong-receiver",
			run: func(t *testing.T) (Object, error) {
				return ltdRegisteredMethod(t, ListType, "pop").Call(ListType, Tuple{Int(5)})
			},
			typ: TypeError, msg: "descriptor 'pop' for 'list' objects doesn't apply to a 'int' object",
		},
		{
			name: "list-unbound-needs-argument",
			run: func(t *testing.T) (Object, error) {
				return ltdRegisteredMethod(t, ListType, "pop").Call(ListType, Tuple{})
			},
			typ: TypeError, msg: "unbound method list.pop() needs an argument",
		},

		// tuple
		{
			name: "tuple-count-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, Tuple{Int(1)}, "count", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "tuple.count() takes exactly one argument (0 given)",
		},
		{
			name: "tuple-count-two-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, Tuple{Int(1)}, "count", Tuple{Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "tuple.count() takes exactly one argument (2 given)",
		},
		{
			name: "tuple-index-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, Tuple{Int(1)}, "index", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "index expected at least 1 argument, got 0",
		},
		{
			name: "tuple-index-bad-bound",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, Tuple{Int(1)}, "index", Tuple{Int(1), String("a")}, StringDict{})
			},
			typ: TypeError, msg: "slice indices must be integers or have an __index__ method",
		},
		{
			name: "tuple-index-not-found",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, Tuple{Int(1)}, "index", Tuple{Int(9)}, StringDict{})
			},
			typ: ValueError, msg: "tuple.index(x): x not in tuple",
		},
		{
			name: "tuple-descriptor-wrong-receiver",
			run: func(t *testing.T) (Object, error) {
				return ltdRegisteredMethod(t, TupleType, "count").Call(TupleType, Tuple{Int(5)})
			},
			typ: TypeError, msg: "descriptor 'count' for 'tuple' objects doesn't apply to a 'int' object",
		},

		// dict
		{
			name: "dict-clear-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "clear", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "dict.clear() takes no arguments (1 given)",
		},
		{
			name: "dict-copy-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "copy", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "dict.copy() takes no arguments (1 given)",
		},
		{
			name: "dict-popitem-arg",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "popitem", Tuple{Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "dict.popitem() takes no arguments (1 given)",
		},
		{
			name: "dict-pop-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "pop", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "pop expected at least 1 argument, got 0",
		},
		{
			name: "dict-pop-three-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "pop", Tuple{String("a"), Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "pop expected at most 2 arguments, got 3",
		},
		{
			name: "dict-pop-keyerror",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "pop", Tuple{String("z")}, StringDict{})
			},
			typ: KeyError, msg: "'z'",
		},
		{
			name: "dict-popitem-empty",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "popitem", Tuple{}, StringDict{})
			},
			typ: KeyError, msg: "'popitem(): dictionary is empty'",
		},
		{
			name: "dict-setdefault-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "setdefault", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "setdefault expected at least 1 argument, got 0",
		},
		{
			name: "dict-setdefault-three-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, NewStringDict(), "setdefault", Tuple{String("a"), Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "setdefault expected at most 2 arguments, got 3",
		},
		{
			name: "dict-fromkeys-no-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, StringDictType, "fromkeys", Tuple{}, StringDict{})
			},
			typ: TypeError, msg: "fromkeys expected at least 1 argument, got 0",
		},
		{
			name: "dict-fromkeys-three-args",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, StringDictType, "fromkeys", Tuple{NewListFromStrings([]string{"a"}), Int(1), Int(2)}, StringDict{})
			},
			typ: TypeError, msg: "fromkeys expected at most 2 arguments, got 3",
		},
		{
			name: "dict-fromkeys-not-iterable",
			run: func(t *testing.T) (Object, error) {
				return callMember(t, StringDictType, "fromkeys", Tuple{Int(5)}, StringDict{})
			},
			typ: TypeError, msg: "'int' object is not iterable",
		},
		{
			name: "dict-descriptor-wrong-receiver",
			run: func(t *testing.T) (Object, error) {
				return ltdRegisteredMethod(t, StringDictType, "pop").Call(StringDictType, Tuple{Int(5)})
			},
			typ: TypeError, msg: "descriptor 'pop' for 'dict' objects doesn't apply to a 'int' object",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run(t)
			assertListTupleDictError(t, err, tc.typ, tc.msg)
		})
	}
}

// Finding recorded by the phase 8 smoke test, left for the dict attribute-model
// phase: StringDict implements IGetDict, so GetAttrString reads a dict key
// before the dict's own type dictionary. `{'keys': 1}.keys()` therefore raises
// TypeError("'int' object is not callable"), and the phase 8 methods have the
// same fault: `{'copy': 1}.copy()` and `{'pop': 5}.pop('a', 9)` raise the same
// TypeError, where CPython 3.15 returns the method's result. A fix is to
// exclude self.Type() == StringDictType from the instance-dictionary read in
// internal/python/internal.go (a plain dict has no instance attributes in CPython), but
// that was tried and it breaks TestStringFormatFields/attr-on-dict, which
// expects `"{0.x}".format({'x': 7})` to be "7"; CPython 3.15 raises
// AttributeError there, so that phase 5 test encodes the bug. The record is at
// the site in internal/python/internal.go (GetAttrString FIXME). No assertion is made here
// because a test that passes on gpython would encode the wrong behaviour.
