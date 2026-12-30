// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the named mapping methods of the PEP 667 FrameLocalsProxy.

package pytypes

import "testing"

// pep667CallProxyMethod calls a named method on proxy through Python attribute
// lookup and Call, returning the result or error.
func pep667CallProxyMethod(proxy Object, name string, args Tuple, kwargs StringDict) (Object, error) {
	fn, err := GetAttrString(proxy, name)
	if err != nil {
		return nil, err
	}
	return Call(fn, args, kwargs)
}

// pep667WantList checks that obj is a *List with the given string keys, or
// stringifiable values, in order.
func pep667WantList(t *testing.T, label string, obj Object, wantLen int) *List {
	t.Helper()
	list, ok := obj.(*List)
	if !ok {
		t.Fatalf("%s = %T, want *List", label, obj)
	}
	if len(list.Items) != wantLen {
		t.Fatalf("%s len = %d, want %d", label, len(list.Items), wantLen)
	}
	return list
}

// TestFrameLocalsProxyViews checks keys, values, items and copy.
func TestFrameLocalsProxyViews(t *testing.T) {
	proxy := NewFrameLocalsProxy(newPEP667TestFrame())
	if _, err := proxy.M__setitem__(String("extra"), Int(20)); err != nil {
		t.Fatalf("set extra failed: %v", err)
	}

	keys, err := pep667CallProxyMethod(proxy, "keys", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("keys failed: %v", err)
	}
	keyList := pep667WantList(t, "keys", keys, 5)
	wantKeys := []Object{String("a"), String("p"), String("c"), String("f"), String("extra")}
	for i, want := range wantKeys {
		if keyList.Items[i] != want {
			t.Errorf("keys[%d] = %#v, want %#v", i, keyList.Items[i], want)
		}
	}

	values, err := pep667CallProxyMethod(proxy, "values", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("values failed: %v", err)
	}
	valueList := pep667WantList(t, "values", values, 5)
	wantValues := []Object{Int(1), Int(5), Int(3), Int(4), Int(20)}
	for i, want := range wantValues {
		if valueList.Items[i] != want {
			t.Errorf("values[%d] = %#v, want %#v", i, valueList.Items[i], want)
		}
	}

	items, err := pep667CallProxyMethod(proxy, "items", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("items failed: %v", err)
	}
	itemList := pep667WantList(t, "items", items, 5)
	pair, ok := itemList.Items[0].(Tuple)
	if !ok || len(pair) != 2 || pair[0] != String("a") || pair[1] != Int(1) {
		t.Errorf("items[0] = %#v, want (a, 1)", itemList.Items[0])
	}

	copied, err := pep667CallProxyMethod(proxy, "copy", Tuple{}, StringDict{})
	if err != nil {
		t.Fatalf("copy failed: %v", err)
	}
	dict, ok := copied.(StringDict)
	if !ok {
		t.Fatalf("copy = %T, want dict", copied)
	}
	if dict.Keys()[0] != "a" || dict.Keys()[4] != "extra" {
		t.Errorf("copy keys = %v", dict.Keys())
	}
	dict.Set("a", Int(99))
	if frameValue, _ := proxy.M__getitem__(String("a")); frameValue != Int(1) {
		t.Errorf("mutating copy changed proxy: %#v", frameValue)
	}

	// Copy omits non-string extra keys that StringDict cannot represent.
	if _, err := proxy.M__setitem__(Int(1), String("one")); err != nil {
		t.Fatalf("set int extra failed: %v", err)
	}
	copied2 := proxy.Snapshot()
	if _, ok := copied2.Get("string1"); ok {
		t.Error("Snapshot included non-string key")
	}
}

// TestFrameLocalsProxyViewErrors checks argument and keyword errors for keys,
// values, items and copy.
func TestFrameLocalsProxyViewErrors(t *testing.T) {
	proxy := NewFrameLocalsProxy(newPEP667TestFrame())
	for _, tc := range []struct {
		name   string
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{"keys", Tuple{Int(1)}, StringDict{}, "FrameLocalsProxy.keys() takes no arguments (1 given)"},
		{"keys", Tuple{}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "FrameLocalsProxy.keys() takes no keyword arguments"},
		{"values", Tuple{Int(1)}, StringDict{}, "FrameLocalsProxy.values() takes no arguments (1 given)"},
		{"values", Tuple{}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "FrameLocalsProxy.values() takes no keyword arguments"},
		{"items", Tuple{Int(1)}, StringDict{}, "FrameLocalsProxy.items() takes no arguments (1 given)"},
		{"items", Tuple{}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "FrameLocalsProxy.items() takes no keyword arguments"},
		{"copy", Tuple{Int(1)}, StringDict{}, "FrameLocalsProxy.copy() takes no arguments (1 given)"},
		{"copy", Tuple{}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "FrameLocalsProxy.copy() takes no keyword arguments"},
	} {
		_, err := pep667CallProxyMethod(proxy, tc.name, tc.args, tc.kwargs)
		pep667WantError(t, err, TypeError, tc.want)
	}
}

// TestFrameLocalsProxyGetSetdefault checks get and setdefault success and
// error paths.
func TestFrameLocalsProxyGetSetdefault(t *testing.T) {
	frame := newPEP667TestFrame()
	proxy := NewFrameLocalsProxy(frame)

	for _, tc := range []struct {
		args Tuple
		want Object
	}{
		{Tuple{String("a")}, Int(1)},
		{Tuple{String("b")}, None}, // unbound local is absent
		{Tuple{String("missing"), Int(9)}, Int(9)},
		{Tuple{Int(3), String("d")}, String("d")},
	} {
		got, err := pep667CallProxyMethod(proxy, "get", tc.args, StringDict{})
		if err != nil || got != tc.want {
			t.Errorf("get(%v) = %#v (%v), want %#v", tc.args, got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{Tuple{}, StringDict{}, "get expected 1 or 2 arguments"},
		{Tuple{String("a"), Int(1), Int(2)}, StringDict{}, "get expected 1 or 2 arguments"},
		{Tuple{String("a")}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "get() takes no keyword arguments"},
	} {
		_, err := pep667CallProxyMethod(proxy, "get", tc.args, tc.kwargs)
		pep667WantError(t, err, TypeError, tc.want)
	}
	_, err := pep667CallProxyMethod(proxy, "get", Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{})
	pep667WantError(t, err, TypeError, "unhashable type: 'list'")

	// setdefault: existing fast local, unbound local binds through its slot,
	// existing extra, new extra and non-string extra.
	got, err := pep667CallProxyMethod(proxy, "setdefault", Tuple{String("a"), Int(99)}, StringDict{})
	if err != nil || got != Int(1) {
		t.Errorf("setdefault existing = %#v (%v), want 1", got, err)
	}
	got, err = pep667CallProxyMethod(proxy, "setdefault", Tuple{String("b"), Int(11)}, StringDict{})
	if err != nil || got != Int(11) || frame.Localsplus[1] != Int(11) {
		t.Errorf("setdefault unbound = %#v (%v), slot %#v, want 11", got, err, frame.Localsplus[1])
	}
	if _, err := proxy.M__setitem__(String("extra"), Int(20)); err != nil {
		t.Fatalf("set extra failed: %v", err)
	}
	got, err = pep667CallProxyMethod(proxy, "setdefault", Tuple{String("extra"), Int(99)}, StringDict{})
	if err != nil || got != Int(20) {
		t.Errorf("setdefault existing extra = %#v (%v), want 20", got, err)
	}
	got, err = pep667CallProxyMethod(proxy, "setdefault", Tuple{String("new"), Int(30)}, StringDict{})
	if err != nil || got != Int(30) {
		t.Errorf("setdefault new extra = %#v (%v), want 30", got, err)
	}
	got, err = pep667CallProxyMethod(proxy, "setdefault", Tuple{Int(5)}, StringDict{})
	if err != nil || got != None {
		t.Errorf("setdefault int default None = %#v (%v), want None", got, err)
	}
	if v, err := proxy.M__getitem__(Int(5)); err != nil || v != None {
		t.Errorf("int key stored default = %#v (%v), want None", v, err)
	}
	for _, tc := range []struct {
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{Tuple{}, StringDict{}, "setdefault expected 1 or 2 arguments"},
		{Tuple{String("a"), Int(1), Int(2)}, StringDict{}, "setdefault expected 1 or 2 arguments"},
		{Tuple{String("a")}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "setdefault() takes no keyword arguments"},
	} {
		_, err := pep667CallProxyMethod(proxy, "setdefault", tc.args, tc.kwargs)
		pep667WantError(t, err, TypeError, tc.want)
	}
	_, err = pep667CallProxyMethod(proxy, "setdefault", Tuple{NewListFromItems([]Object{Int(1)}), Int(1)}, StringDict{})
	pep667WantError(t, err, TypeError, "unhashable type: 'list'")
}

// TestFrameLocalsProxyPopUpdate checks pop, update and their error paths.
func TestFrameLocalsProxyPopUpdate(t *testing.T) {
	frame := newPEP667TestFrame()
	proxy := NewFrameLocalsProxy(frame)
	if _, err := proxy.M__setitem__(String("extra"), Int(20)); err != nil {
		t.Fatalf("set extra failed: %v", err)
	}

	got, err := pep667CallProxyMethod(proxy, "pop", Tuple{String("extra")}, StringDict{})
	if err != nil || got != Int(20) {
		t.Errorf("pop extra = %#v (%v), want 20", got, err)
	}
	got, err = pep667CallProxyMethod(proxy, "pop", Tuple{String("missing"), String("d")}, StringDict{})
	if err != nil || got != String("d") {
		t.Errorf("pop missing default = %#v (%v), want d", got, err)
	}
	_, err = pep667CallProxyMethod(proxy, "pop", Tuple{String("missing")}, StringDict{})
	pep667WantError(t, err, KeyError, "missing")
	for _, key := range []Object{String("a"), String("b")} {
		_, err = pep667CallProxyMethod(proxy, "pop", Tuple{key}, StringDict{})
		pep667WantError(t, err, ValueError, "cannot remove local variables from FrameLocalsProxy")
	}
	for _, tc := range []struct {
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{Tuple{}, StringDict{}, "pop expected at least 1 argument, got 0"},
		{Tuple{String("a"), Int(1), Int(2)}, StringDict{}, "pop expected at most 2 arguments, got 3"},
		{Tuple{String("a")}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "pop() takes no keyword arguments"},
	} {
		_, err := pep667CallProxyMethod(proxy, "pop", tc.args, tc.kwargs)
		pep667WantError(t, err, TypeError, tc.want)
	}
	_, err = pep667CallProxyMethod(proxy, "pop", Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{})
	pep667WantError(t, err, TypeError, "unhashable type: 'list'")

	// update with a dict, a proxy, no argument and errors.
	if _, err := pep667CallProxyMethod(proxy, "update", Tuple{NewStringDictFromItems(DictItem{Key: "a", Value: Int(7)}, DictItem{Key: "up", Value: Int(8)})}, StringDict{}); err != nil {
		t.Fatalf("update dict failed: %v", err)
	}
	if frame.Localsplus[0] != Int(7) {
		t.Errorf("update local a = %#v, want 7", frame.Localsplus[0])
	}
	if v, err := proxy.M__getitem__(String("up")); err != nil || v != Int(8) {
		t.Errorf("update extra up = %#v (%v), want 8", v, err)
	}
	other := NewFrameLocalsProxy(newPEP667TestFrame())
	if got, err := pep667CallProxyMethod(other, "update", Tuple{proxy}, StringDict{}); err != nil || got != None {
		t.Errorf("update from proxy = %#v (%v), want None", got, err)
	}
	if got, err := pep667CallProxyMethod(proxy, "update", Tuple{}, StringDict{}); err != nil || got != None {
		t.Errorf("update no args = %#v (%v), want None", got, err)
	}
	for _, tc := range []struct {
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{Tuple{StringDict{}, StringDict{}}, StringDict{}, "update expected at most 1 argument, got 2"},
		{Tuple{StringDict{}}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}), "FrameLocalsProxy.update() takes no keyword arguments"},
		{Tuple{None}, StringDict{}, "update() argument must be dict or another FrameLocalsProxy"},
		{Tuple{NewListFromItems([]Object{Int(1)})}, StringDict{}, "update() argument must be dict or another FrameLocalsProxy"},
	} {
		_, err := pep667CallProxyMethod(proxy, "update", tc.args, tc.kwargs)
		pep667WantError(t, err, TypeError, tc.want)
	}
}
