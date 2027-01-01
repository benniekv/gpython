// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _collections accelerator internals.

package collections

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestDequeInternals exercises deque construction, bound limits and the
// method wrappers directly.
func TestDequeInternals(t *testing.T) {
	obj, err := dequeNew(dequeType, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2)})},
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "maxlen", Value: pytypes.Int(2)}))
	if err != nil {
		t.Fatalf("dequeNew: %v", err)
	}
	d := obj.(*Deque)
	d.appendItem(pytypes.Int(3))
	if d.items[0] != pytypes.Object(pytypes.Int(2)) || d.items[1] != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("bounded append = %v", d.items)
	}
	if _, err := dequeNew(dequeType, pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "maxlen", Value: pytypes.Int(-1)})); err == nil {
		t.Error("negative maxlen succeeded")
	}
	if _, err := popMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("pop: %v", err)
	}
	if _, err := popleftMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("popleft: %v", err)
	}
	if _, err := popleftMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("popleft empty succeeded")
	}
	if _, err := appendMethod(d, pytypes.Tuple{pytypes.Int(5)}, pytypes.StringDict{}); err != nil {
		t.Errorf("append: %v", err)
	}
	if _, err := appendleftMethod(d, pytypes.Tuple{pytypes.Int(4)}, pytypes.StringDict{}); err != nil {
		t.Errorf("appendleft: %v", err)
	}
	if _, err := rotateMethod(d, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("rotate: %v", err)
	}
	if _, err := reverseMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("reverse: %v", err)
	}
	if _, err := clearMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("clear: %v", err)
	}
	m := &Deque{maxlen: -1}
	m.appendItem(pytypes.Int(1))
	m.appendItem(pytypes.Int(2))
	m.appendItem(pytypes.Int(1))
	if res, err := countMethod(m, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("count = %v, %v", res, err)
	}
	if res, err := indexMethod(m, pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("index = %v, %v", res, err)
	}
	if _, err := removeMethod(m, pytypes.Tuple{pytypes.Int(9)}, pytypes.StringDict{}); err == nil {
		t.Error("remove missing succeeded")
	}
	if _, err := copyMethod(m, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("copy: %v", err)
	}
	if res, err := m.M__repr__(); err != nil || res == nil {
		t.Errorf("repr: %v %v", res, err)
	}
	if res, err := m.M__eq__(&Deque{items: []pytypes.Object{pytypes.Int(1), pytypes.Int(2), pytypes.Int(1)}}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("eq = %v, %v", res, err)
	}
	if res, err := m.M__ne__(&Deque{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("ne = %v, %v", res, err)
	}
	if res, err := m.M__contains__(pytypes.Int(2)); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("contains = %v, %v", res, err)
	}
}

// TestDefaultDictInternals covers defaultdict construction, the missing-key
// factory, mapping operations and repr.
func TestDefaultDictInternals(t *testing.T) {
	dd, err := defaultdictNew(defaultdictType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{})
	if err == nil || dd != nil {
		t.Fatalf("defaultdictNew accepted a non-callable factory: %v %v", dd, err)
	}
	if _, err := defaultdictNew(defaultdictType, pytypes.Tuple{pytypes.ListType}, pytypes.StringDict{}); err != nil {
		t.Errorf("defaultdictNew with list factory: %v", err)
	}
	d := &DefaultDict{dict: pytypes.NewStringDict(), factory: pytypes.Object(pytypes.None)}
	if _, err := d.M__getitem__(pytypes.String("x")); err == nil {
		t.Error("missing key without factory succeeded")
	}
	if _, err := d.M__setitem__(pytypes.String("x"), pytypes.Int(1)); err != nil {
		t.Errorf("setitem: %v", err)
	}
	if res, err := d.M__getitem__(pytypes.String("x")); err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("getitem = %v, %v", res, err)
	}
	if res, err := d.M__len__(); err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("len = %v, %v", res, err)
	}
	if res, err := d.M__contains__(pytypes.String("x")); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("contains = %v, %v", res, err)
	}
	if _, err := ddGetMethod(d, pytypes.Tuple{pytypes.String("y"), pytypes.Int(9)}, pytypes.StringDict{}); err != nil {
		t.Errorf("get: %v", err)
	}
	if _, err := ddKeysMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("keys: %v", err)
	}
	if _, err := ddValuesMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("values: %v", err)
	}
	if _, err := ddItemsMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("items: %v", err)
	}
	if _, err := ddSetdefaultMethod(d, pytypes.Tuple{pytypes.String("z"), pytypes.Int(3)}, pytypes.StringDict{}); err != nil {
		t.Errorf("setdefault: %v", err)
	}
	if _, err := ddUpdateMethod(d, pytypes.Tuple{pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "w", Value: pytypes.Int(4)})}, pytypes.StringDict{}); err != nil {
		t.Errorf("update: %v", err)
	}
	if _, err := ddPopMethod(d, pytypes.Tuple{pytypes.String("w")}, pytypes.StringDict{}); err != nil {
		t.Errorf("pop: %v", err)
	}
	if _, err := ddCopyMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("copy: %v", err)
	}
	if _, err := ddPopitemMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("popitem: %v", err)
	}
	if _, err := ddClearMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("clear: %v", err)
	}
	if _, err := ddFromkeysMethod(d, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a")})}, pytypes.StringDict{}); err != nil {
		t.Errorf("fromkeys: %v", err)
	}
	if _, err := d.M__repr__(); err != nil {
		t.Errorf("repr: %v", err)
	}
	if _, err := d.M__eq__(pytypes.NewStringDict()); err != nil {
		t.Errorf("eq: %v", err)
	}
	if _, err := d.M__ne__(pytypes.NewStringDict()); err != nil {
		t.Errorf("ne: %v", err)
	}
	if _, err := d.M__iter__(); err != nil {
		t.Errorf("iter: %v", err)
	}
	if _, err := d.M__delitem__(pytypes.String("missing")); err == nil {
		t.Error("delitem missing succeeded")
	}
}

// TestOrderedDictAndTupleGetter exercises OrderedDict order operations and
// the _tuplegetter descriptor.
func TestOrderedDictAndTupleGetter(t *testing.T) {
	od, err := orderedDictNew(orderedDictType, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{
		pytypes.Tuple{pytypes.String("a"), pytypes.Int(1)},
		pytypes.Tuple{pytypes.String("b"), pytypes.Int(2)},
	})}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("orderedDictNew: %v", err)
	}
	d := od.(*OrderedDict)
	if _, err := odMoveToEndMethod(d, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{}); err != nil {
		t.Errorf("move_to_end: %v", err)
	}
	if d.items[0].Key != "b" || d.items[1].Key != "a" {
		t.Errorf("order after move_to_end = %v", d.items)
	}
	if res, err := odPopitemMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || res == nil {
		t.Errorf("popitem = %v, %v", res, err)
	}
	if _, err := odPopMethod(d, pytypes.Tuple{pytypes.String("b")}, pytypes.StringDict{}); err != nil {
		t.Errorf("pop: %v", err)
	}
	if _, err := odSetdefaultMethod(d, pytypes.Tuple{pytypes.String("c"), pytypes.Int(3)}, pytypes.StringDict{}); err != nil {
		t.Errorf("setdefault: %v", err)
	}
	if _, err := odGetMethod(d, pytypes.Tuple{pytypes.String("c")}, pytypes.StringDict{}); err != nil {
		t.Errorf("get: %v", err)
	}
	if _, err := odKeysMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("keys: %v", err)
	}
	if _, err := odValuesMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("values: %v", err)
	}
	if _, err := odItemsMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("items: %v", err)
	}
	if _, err := odUpdateMethod(d, pytypes.Tuple{pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "d", Value: pytypes.Int(4)})}, pytypes.StringDict{}); err != nil {
		t.Errorf("update: %v", err)
	}
	if _, err := odCopyMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("copy: %v", err)
	}
	if _, err := odFromkeysMethod(d, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{pytypes.String("k")})}, pytypes.StringDict{}); err != nil {
		t.Errorf("fromkeys: %v", err)
	}
	if _, err := odClearMethod(d, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("clear: %v", err)
	}
	if _, err := d.M__repr__(); err != nil {
		t.Errorf("repr: %v", err)
	}
	if _, err := d.M__iter__(); err != nil {
		t.Errorf("iter: %v", err)
	}
	if _, err := d.M__reversed__(); err != nil {
		t.Errorf("reversed: %v", err)
	}
	if _, err := d.M__len__(); err != nil {
		t.Errorf("len: %v", err)
	}
	if _, err := d.M__contains__(pytypes.String("x")); err != nil {
		t.Errorf("contains: %v", err)
	}
	if _, err := d.M__getitem__(pytypes.String("x")); err == nil {
		t.Error("getitem missing succeeded")
	}
	if _, err := d.M__setitem__(pytypes.String("x"), pytypes.Int(1)); err != nil {
		t.Errorf("setitem: %v", err)
	}
	if _, err := d.M__eq__(pytypes.NewStringDict()); err != nil {
		t.Errorf("eq: %v", err)
	}
	if _, err := d.M__ne__(pytypes.NewStringDict()); err != nil {
		t.Errorf("ne: %v", err)
	}
	if _, err := d.M__delitem__(pytypes.String("x")); err != nil {
		t.Errorf("delitem: %v", err)
	}

	tg, err := tupleGetterNew(tuplegetterType, pytypes.Tuple{pytypes.Int(1), pytypes.String("doc")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("tupleGetterNew: %v", err)
	}
	val, err := tg.(*TupleGetter).M__get__(pytypes.Tuple{pytypes.Int(9), pytypes.Int(8)}, pytypes.TupleType)
	if err != nil || val != pytypes.Object(pytypes.Int(8)) {
		t.Errorf("tuplegetter get = %v, %v", val, err)
	}
	if selfVal, err := tg.(*TupleGetter).M__get__(pytypes.None, pytypes.TupleType); err != nil || selfVal != tg {
		t.Errorf("tuplegetter class access = %v, %v", selfVal, err)
	}
	if _, err := tg.(*TupleGetter).M__repr__(); err != nil {
		t.Errorf("tuplegetter repr: %v", err)
	}

	// _count_elements tallies a dict.
	dct := pytypes.NewStringDict()
	if _, err := countElementsMethod(nil, pytypes.Tuple{dct, pytypes.String("aab")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("countElements: %v", err)
	}
	if v, ok := dct.Get("a"); !ok || v != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("count a = %v, %v", v, ok)
	}
}
