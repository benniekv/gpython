// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pystructseq

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// testSpec builds a 3-field structseq with a 2-field sequence.
func testSpec() Spec {
	return Spec{Name: "pair3", Module: "p63", Doc: "test structseq",
		Fields: []string{"a", "b", "c"}, SeqLen: 2, NUnnamed: 1,
		FieldDocs: map[string]string{"a": "first"}}
}

// TestStructSeq exercises construction, sequence access, repr, attributes and
// error paths.
func TestStructSeq(t *testing.T) {
	typ := NewType(testSpec())
	if typ.DisplayName() != "p63.pair3" {
		t.Errorf("DisplayName = %q", typ.DisplayName())
	}
	if v, _ := typ.Dict.Get("n_fields"); v != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("n_fields = %v", v)
	}
	if v, _ := typ.Dict.Get("n_sequence_fields"); v != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("n_sequence_fields = %v", v)
	}
	if v, _ := typ.Dict.Get("n_unnamed_fields"); v != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("n_unnamed_fields = %v", v)
	}
	spec := testSpec()
	obj, err := newFromArgs(typ, &spec, pytypes.Tuple{pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3)}}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("construct: %v", err)
	}
	o := obj.(*Object)
	if n, _ := o.M__len__(); n != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("len = %v", n)
	}
	if got, err := o.M__getitem__(pytypes.Int(1)); err != nil || got != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("[1] = %v, %v", got, err)
	}
	if got, err := o.M__getitem__(&pytypes.Slice{Step: pytypes.Int(1), Start: pytypes.Int(0), Stop: pytypes.Int(2)}); err != nil {
		t.Errorf("slice: %v", err)
	} else if tup, ok := got.(pytypes.Tuple); !ok || len(tup) != 2 {
		t.Errorf("slice = %v", got)
	}
	if got, err := o.M__contains__(pytypes.Int(2)); err != nil || got != pytypes.True {
		t.Errorf("contains = %v, %v", got, err)
	}
	if got, err := o.M__contains__(pytypes.Int(3)); err != nil || got != pytypes.False {
		t.Errorf("contains(c) = %v, %v", got, err)
	}
	if r, err := o.M__repr__(); err != nil || !strings.Contains(string(r.(pytypes.String)), "pair3(") {
		t.Errorf("repr = %v, %v", r, err)
	}
	if got, err := pytypes.GetAttrString(o, "c"); err != nil || got != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("attr c = %v, %v", got, err)
	}
	if _, err := o.M__getattr__("missing"); err == nil {
		t.Error("unknown attribute accepted")
	}
	it, err := o.M__iter__()
	if err != nil {
		t.Fatal(err)
	}
	seg, err := pytypes.Next(it)
	if err != nil || seg != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("first iter = %v, %v", seg, err)
	}
	// count and index are registered methods on the type.
	if v, _ := typ.Dict.Get("count"); v != nil {
		res, err := v.(*pytypes.Method).Call(obj, pytypes.Tuple{pytypes.Int(2)})
		if err != nil || res != pytypes.Object(pytypes.Int(1)) {
			t.Errorf("count = %v, %v", res, err)
		}
	} else {
		t.Error("count method missing")
	}
	if v, _ := typ.Dict.Get("index"); v != nil {
		res, err := v.(*pytypes.Method).Call(obj, pytypes.Tuple{pytypes.Int(2)})
		if err != nil || res != pytypes.Object(pytypes.Int(1)) {
			t.Errorf("index = %v, %v", res, err)
		}
		if _, err := v.(*pytypes.Method).Call(obj, pytypes.Tuple{pytypes.Int(9)}); err == nil {
			t.Error("index(missing) accepted")
		}
	}
	// Constructor errors.
	if _, err := newFromArgs(typ, &spec, pytypes.Tuple{pytypes.Tuple{pytypes.Int(1)}}, pytypes.StringDict{}); err == nil {
		t.Error("short sequence accepted")
	}
	if _, err := newFromArgs(typ, &spec, pytypes.Tuple{pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3), pytypes.Int(4)}}, pytypes.StringDict{}); err == nil {
		t.Error("long sequence accepted")
	}
	if _, err := newFromArgs(typ, &spec, pytypes.Tuple{pytypes.Tuple{pytypes.Int(1)}}, pytypes.StringDict{}); err == nil {
		t.Error("non-sequence accepted")
	}
	if _, err := newFromArgs(typ, &spec, pytypes.Tuple{pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3), pytypes.Int(4)}}, pytypes.StringDict{}); err == nil {
		t.Error("too many args accepted")
	}
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "a", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "b", Value: pytypes.Int(2)},
		pytypes.DictItem{Key: "c", Value: pytypes.Int(3)})
	if _, err := newFromArgs(typ, &spec, nil, kw); err != nil {
		t.Errorf("keyword construction: %v", err)
	}
	badkw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "z", Value: pytypes.Int(1)})
	if _, err := newFromArgs(typ, &spec, nil, badkw); err == nil {
		t.Error("unknown keyword accepted")
	}
	if _, err := newFromArgs(typ, &spec, nil, pytypes.NewStringDictFromItems()); err == nil {
		t.Error("missing keywords accepted")
	}
	// Descriptor protocol.
	fd := &fieldDescriptor{name: "a", index: 0, typ: typ, doc: "first"}
	if got, err := fd.M__get__(nil, nil); err != nil || got != pytypes.Object(fd) {
		t.Errorf("unbound get = %v, %v", got, err)
	}
	if got, err := fd.M__get__(o, typ); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("bound get = %v, %v", got, err)
	}
	if _, err := fd.M__get__(pytypes.Int(1), typ); err == nil {
		t.Error("descriptor on wrong type accepted")
	}
	if r, err := fd.M__repr__(); err != nil || !strings.Contains(string(r.(pytypes.String)), "<member 'a'") {
		t.Errorf("descriptor repr = %v, %v", r, err)
	}
	if got, err := seqCount(o, pytypes.Tuple{pytypes.Int(2)}); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("seqCount = %v, %v", got, err)
	}
	if got, err := seqIndex(o, pytypes.Tuple{pytypes.Int(2)}); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("seqIndex = %v, %v", got, err)
	}
}
