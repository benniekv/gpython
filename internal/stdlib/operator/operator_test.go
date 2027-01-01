// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _operator accelerator helpers and getter types.

package operator

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestGetterTypes covers itemgetter, attrgetter and methodcaller construction,
// calling and repr.
func TestGetterTypes(t *testing.T) {
	ig, err := itemgetterNew(itemgetterType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("itemgetterNew: %v", err)
	}
	res, err := ig.(*itemgetter).M__call__(pytypes.Tuple{pytypes.Tuple{pytypes.Int(7), pytypes.Int(8)}}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.Int(8)) {
		t.Errorf("itemgetter call = %v, %v", res, err)
	}
	if _, err := itemgetterNew(itemgetterType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("itemgetterNew with no args succeeded")
	}
	rep, err := ig.(*itemgetter).M__repr__()
	if err != nil || rep != pytypes.Object(pytypes.String("operator.itemgetter(1)")) {
		t.Errorf("itemgetter repr = %v, %v", rep, err)
	}
	if _, err := attrgetterNew(attrgetterType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("attrgetter with non-string name succeeded")
	}
	if _, err := methodcallerNew(methodcallerType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("methodcaller with no args succeeded")
	}
	mc, err := methodcallerNew(methodcallerType, pytypes.Tuple{pytypes.String("split")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("methodcallerNew: %v", err)
	}
	res, err = mc.(*methodcaller).M__call__(pytypes.Tuple{pytypes.String("a b")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("methodcaller call: %v", err)
	}
	if lst, ok := res.(*pytypes.List); !ok || lst.Len() != 2 {
		t.Errorf("methodcaller split = %v", res)
	}
}

// TestOperatorFuncs covers the Go helpers for concat, contains, countOf,
// indexOf, lengthHint, compare_digest and identity comparisons.
func TestOperatorFuncs(t *testing.T) {
	res, err := concatMethod(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("b")}, pytypes.StringDict{})
	if err != nil || res != pytypes.Object(pytypes.String("ab")) {
		t.Errorf("concat = %v, %v", res, err)
	}
	if _, err := concatMethod(nil, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err == nil {
		t.Error("concat ints succeeded")
	}
	if _, err := containsMethod(nil, pytypes.Tuple{pytypes.String("abc"), pytypes.String("b")}, pytypes.StringDict{}); err != nil {
		t.Errorf("contains: %v", err)
	}
	items := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2), pytypes.Int(1)})
	if res, err := countOfMethod(nil, pytypes.Tuple{items, pytypes.Int(1)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("countOf = %v, %v", res, err)
	}
	if res, err := indexOfMethod(nil, pytypes.Tuple{items, pytypes.Int(2)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("indexOf = %v, %v", res, err)
	}
	if _, err := indexOfMethod(nil, pytypes.Tuple{items, pytypes.Int(9)}, pytypes.StringDict{}); err == nil {
		t.Error("indexOf missing succeeded")
	}
	if res, err := lengthHintMethod(nil, pytypes.Tuple{items}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("lengthHint = %v, %v", res, err)
	}
	if res, err := lengthHintMethod(nil, pytypes.Tuple{pytypes.Int(5), pytypes.Int(7)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("lengthHint default = %v, %v", res, err)
	}
	if res, err := compareDigestMethod(nil, pytypes.Tuple{pytypes.String("ab"), pytypes.String("ab")}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("compare_digest = %v, %v", res, err)
	}
	if res, err := compareDigestMethod(nil, pytypes.Tuple{pytypes.String("ab"), pytypes.String("ac")}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.False) {
		t.Errorf("compare_digest unequal = %v, %v", res, err)
	}
	if res, err := isMethod(nil, pytypes.Tuple{pytypes.None, pytypes.None}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("is_ = %v, %v", res, err)
	}
	if res, err := isNotMethod(nil, pytypes.Tuple{pytypes.None, pytypes.Int(0)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("is_not = %v, %v", res, err)
	}
	if res, err := isNoneMethod(nil, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("is_none = %v, %v", res, err)
	}
	if res, err := isNotNoneMethod(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("is_not_none = %v, %v", res, err)
	}
	if res, err := truthMethod(nil, pytypes.Tuple{pytypes.NewList()}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.False) {
		t.Errorf("truth = %v, %v", res, err)
	}
	if res, err := notMethod(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.True) {
		t.Errorf("not_ = %v, %v", res, err)
	}
	if res, err := indexMethod(nil, pytypes.Tuple{pytypes.Int(5)}, pytypes.StringDict{}); err != nil || res != pytypes.Object(pytypes.Int(5)) {
		t.Errorf("index = %v, %v", res, err)
	}
	if operatorModule.Info.Name != "_operator" {
		t.Errorf("module name = %q", operatorModule.Info.Name)
	}
}
