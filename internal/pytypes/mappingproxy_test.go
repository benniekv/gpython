// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the mappingproxy type pulled forward for phase 54.

package pytypes_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestMappingProxySurface covers construction, the mapping protocol, methods,
// repr/str, equality and the constructor errors.
func TestMappingProxySurface(t *testing.T) {
	dict := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "a", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "b", Value: pytypes.Int(2)},
	)
	obj, err := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{dict}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("MappingProxyType(dict) failed: %v", err)
	}
	proxy := obj.(*pytypes.MappingProxy)
	if proxy.Type() != pytypes.MappingProxyType {
		t.Errorf("Type = %v", proxy.Type())
	}
	if proxy.Mapping().Len() != 2 {
		t.Errorf("Mapping() len = %d", proxy.Mapping().Len())
	}
	if n, err := proxy.M__len__(); err != nil || n != pytypes.Int(2) {
		t.Errorf("len = %v, %v", n, err)
	}
	if v, err := proxy.M__getitem__(pytypes.String("a")); err != nil || v != pytypes.Int(1) {
		t.Errorf("proxy['a'] = %v, %v", v, err)
	}
	if _, err := proxy.M__getitem__(pytypes.String("z")); err == nil {
		t.Error("proxy['z'] succeeded")
	}
	it, err := proxy.M__iter__()
	if err != nil {
		t.Fatalf("iter: %v", err)
	}
	iter := it.(pytypes.I_iterator)
	var keys []string
	for {
		item, err := iter.M__next__()
		if err != nil {
			break
		}
		keys = append(keys, string(item.(pytypes.String)))
	}
	if strings.Join(keys, ",") != "a,b" {
		t.Errorf("keys = %v", keys)
	}
	if v, err := proxy.M__contains__(pytypes.String("a")); err != nil || v != pytypes.True {
		t.Errorf("contains a = %v, %v", v, err)
	}
	if v, err := proxy.M__contains__(pytypes.String("z")); err != nil || v != pytypes.False {
		t.Errorf("contains z = %v, %v", v, err)
	}
	if v, err := proxy.M__contains__(pytypes.Int(1)); err != nil || v != pytypes.False {
		t.Errorf("contains int = %v, %v", v, err)
	}
	if r, err := proxy.M__repr__(); err != nil || r != pytypes.String("mappingproxy({'a': 1, 'b': 2})") {
		t.Errorf("repr = %v, %v", r, err)
	}
	if s, err := proxy.M__str__(); err != nil || s != pytypes.String("{'a': 1, 'b': 2}") {
		t.Errorf("str = %v, %v", s, err)
	}
	// Equality with dict, proxy, non-mapping and inequality.
	other, _ := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{dict}, pytypes.NewStringDict())
	if eq, err := proxy.M__eq__(other); err != nil || eq != pytypes.True {
		t.Errorf("proxy == proxy = %v, %v", eq, err)
	}
	if eq, err := proxy.M__eq__(dict); err != nil || eq != pytypes.True {
		t.Errorf("proxy == dict = %v, %v", eq, err)
	}
	if ne, err := proxy.M__ne__(dict); err != nil || ne != pytypes.False {
		t.Errorf("proxy != dict = %v, %v", ne, err)
	}
	if eq, err := proxy.M__eq__(pytypes.Int(1)); err != nil || eq != pytypes.NotImplemented {
		t.Errorf("proxy == 1 = %v, %v", eq, err)
	}
	if ne, err := proxy.M__ne__(pytypes.Int(1)); err != nil || ne != pytypes.NotImplemented {
		t.Errorf("proxy != 1 = %v, %v", ne, err)
	}
	// Methods registered via the type: get, keys, values, items.
	call := func(name string, args ...pytypes.Object) (pytypes.Object, error) {
		fn, err := pytypes.GetAttrString(proxy, name)
		if err != nil {
			return nil, err
		}
		return pytypes.Call(fn, pytypes.Tuple(args), pytypes.NewStringDict())
	}
	if v, err := call("get", pytypes.String("a")); err != nil || v != pytypes.Int(1) {
		t.Errorf("get(a) = %v, %v", v, err)
	}
	if v, err := call("get", pytypes.String("z")); err != nil || v != pytypes.None {
		t.Errorf("get(z) = %v, %v", v, err)
	}
	if v, err := call("get", pytypes.String("z"), pytypes.Int(7)); err != nil || v != pytypes.Int(7) {
		t.Errorf("get(z,7) = %v, %v", v, err)
	}
	if v, err := call("get", pytypes.Int(1), pytypes.Int(7)); err != nil || v != pytypes.Int(7) {
		t.Errorf("get(int,7) = %v, %v", v, err)
	}
	if v, err := call("get"); err == nil {
		t.Errorf("get() = %v, want error", v)
	}
	checkTuple := func(name string, want string) {
		v, err := call(name)
		if err != nil {
			t.Errorf("%s() error: %v", name, err)
			return
		}
		if got := pytypes.DebugRepr(v); got != want {
			t.Errorf("%s() = %s, want %s", name, got, want)
		}
	}
	checkTuple("keys", "('a', 'b')")
	checkTuple("values", "(1, 2)")
	checkTuple("items", "(('a', 1), ('b', 2))")
	if _, err := call("keys", pytypes.Int(1)); err == nil {
		t.Error("keys(1) succeeded")
	}
	if _, err := call("values", pytypes.Int(1)); err == nil {
		t.Error("values(1) succeeded")
	}
	if _, err := call("items", pytypes.Int(1)); err == nil {
		t.Error("items(1) succeeded")
	}
	// Re-wrapping a proxy returns it, and the proxy reads live dict changes.
	if again, err := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{proxy}, pytypes.NewStringDict()); err != nil || again != proxy {
		t.Errorf("MappingProxyType(proxy) = %v, %v", again, err)
	}
	dict.Set("c", pytypes.Int(3))
	if n, _ := proxy.M__len__(); n != pytypes.Int(3) {
		t.Errorf("proxy len after dict update = %v, want 3", n)
	}
	// Setting an item is not supported.
	if _, err := pytypes.SetItem(proxy, pytypes.String("x"), pytypes.Int(1)); err == nil {
		t.Error("proxy item assignment succeeded")
	}
	// Constructor errors.
	if _, err := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{pytypes.NewList()}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "must be a mapping") {
		t.Errorf("MappingProxyType([]) error = %v", err)
	}
	if _, err := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "takes exactly 1") && !strings.Contains(err.Error(), "exactly") {
		t.Errorf("MappingProxyType() error = %v", err)
	}
	if _, err := pytypes.Call(pytypes.MappingProxyType, pytypes.Tuple{dict, dict}, pytypes.NewStringDict()); err == nil {
		t.Error("MappingProxyType(d, d) succeeded")
	}
}
