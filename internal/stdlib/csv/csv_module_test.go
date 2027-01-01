// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the _csv module-level functions and dialect registry.

package csv

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestModuleFunctions checks the module-level functions and registry.
func TestModuleFunctions(t *testing.T) {
	mod := &pytypes.Module{Globals: pytypes.NewStringDict()}
	reg, err := registryOf(mod)
	if err != nil {
		t.Fatalf("registryOf: %v", err)
	}
	if _, err := registryOf(nil); err != nil {
		t.Fatalf("registryOf(nil): %v", err)
	}
	if _, err := csvRegisterDialectMethod(mod, pytypes.Tuple{pytypes.String("mine")}, ckw("delimiter", pytypes.String(";"))); err != nil {
		t.Fatalf("register: %v", err)
	}
	if v, ok := reg.Get("mine"); !ok {
		t.Errorf("registry missing mine: %v", v)
	}
	got, err := csvGetDialectMethod(mod, pytypes.Tuple{pytypes.String("mine")}, pytypes.StringDict{})
	if err != nil || got.(*Dialect).delimiter != ';' {
		t.Errorf("get_dialect = %v, %v", got, err)
	}
	names, err := csvListDialectsMethod(mod, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil || names.(*pytypes.List).Len() != 1 {
		t.Errorf("list_dialects = %v, %v", names, err)
	}
	if _, err := csvUnregisterDialectMethod(mod, pytypes.Tuple{pytypes.String("mine")}, pytypes.StringDict{}); err != nil {
		t.Errorf("unregister: %v", err)
	}
	if _, err := csvUnregisterDialectMethod(mod, pytypes.Tuple{pytypes.String("mine")}, pytypes.StringDict{}); err == nil {
		t.Error("unregister of missing dialect accepted")
	}
	if _, err := csvGetDialectMethod(mod, pytypes.Tuple{pytypes.String("mine")}, pytypes.StringDict{}); err == nil {
		t.Error("get of missing dialect accepted")
	}
	// Error paths.
	if _, err := csvRegisterDialectMethod(mod, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("register accepted no args")
	}
	if _, err := csvRegisterDialectMethod(mod, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("register accepted non-string name")
	}
	if _, err := csvRegisterDialectMethod(mod, pytypes.Tuple{pytypes.String("x")}, ckw("bad", pytypes.Int(1))); err == nil {
		t.Error("register accepted unknown keyword")
	}
	if _, err := csvRegisterDialectMethod(mod, pytypes.Tuple{pytypes.String("x"), pytypes.Int(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("register with int dialect: %v", err)
	}
	if _, err := csvUnregisterDialectMethod(mod, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("unregister accepted no args")
	}
	if _, err := csvUnregisterDialectMethod(mod, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("unregister accepted non-string name")
	}
	if _, err := csvGetDialectMethod(mod, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("get accepted no args")
	}
	if _, err := csvListDialectsMethod(mod, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("list accepted args")
	}
	if _, err := dialectNameArg(pytypes.Int(1)); err == nil {
		t.Error("dialectNameArg(int) accepted")
	}
	// field_size_limit.
	old, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("field limit get: %v", err)
	}
	prev := old.(pytypes.Int)
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.Int(10)}, pytypes.StringDict{}); err != nil {
		t.Fatalf("field limit set: %v", err)
	}
	if cur := currentFieldSizeLimit(); cur != 10 {
		t.Errorf("field limit = %d, want 10", cur)
	}
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.Int(prev)}, pytypes.StringDict{}); err != nil {
		t.Fatalf("field limit restore: %v", err)
	}
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil ||
		csvErrText(t, err) != "limit must be an integer" {
		t.Errorf("field limit bad = %v", err)
	}
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.True}, pytypes.StringDict{}); err != nil {
		t.Errorf("field limit bool: %v", err)
	}
	csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.Int(prev)}, pytypes.StringDict{})
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err == nil {
		t.Error("field limit accepted two args")
	}
	if _, err := csvFieldSizeLimitMethod(nil, pytypes.Tuple{}, ckw("x", pytypes.Int(1))); err == nil {
		t.Error("field limit accepted keyword")
	}
	// creational reader/writer helpers.
	if _, err := csvReaderMethod(mod, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("reader() accepted no args")
	}
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}, pytypes.Tuple{}, pytypes.Tuple{}}, pytypes.StringDict{}); err == nil {
		t.Error("reader accepted three args")
	}
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, ckw("bad", pytypes.Int(1))); err == nil {
		t.Error("reader accepted unknown keyword")
	}
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, ckw("dialect", pytypes.String("excel"))); err == nil ||
		!strings.Contains(csvErrText(t, err), "unknown dialect") {
		t.Errorf("reader with unknown dialect: %v", err)
	}
	if _, err := csvWriterMethod(mod, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("writer() accepted no args")
	}
	if _, err := csvWriterMethod(mod, pytypes.Tuple{pytypes.Int(3)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(csvErrText(t, err), `have a "write" method`) {
		t.Errorf("writer(3) error = %v", err)
	}
	if _, err := csvWriterMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, pytypes.StringDict{}); err == nil {
		t.Error("writer(tuple) accepted without write")
	}
	// fmtparams before excel is registered still fails on the dialect name.
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "dialect", Value: pytypes.String("excel")},
		pytypes.DictItem{Key: "delimiter", Value: pytypes.String(";")})); err == nil {
		t.Error("reader fmtparams with unknown excel accepted")
	}
	csvRegisterDialectMethod(mod, pytypes.Tuple{pytypes.String("excel")}, pytypes.StringDict{})
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "dialect", Value: pytypes.String("excel")},
		pytypes.DictItem{Key: "delimiter", Value: pytypes.String(";")})); err != nil {
		t.Errorf("reader fmtparams: %v", err)
	}
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}}, ckw("dialect", pytypes.String("excel"))); err != nil {
		t.Errorf("reader excel: %v", err)
	}
	if _, err := csvReaderMethod(mod, pytypes.Tuple{pytypes.Tuple{}, pytypes.String("excel")}, ckw("dialect", pytypes.String("excel"))); err == nil {
		t.Error("reader accepted duplicate dialect")
	}
	if _, err := nonCreatableType("_csv.reader")(readerType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("readerType.New did not fail")
	}
	// splitDialectCall direct edge.
	if _, _, _, err := splitDialectCall("reader", pytypes.Tuple{pytypes.Tuple{}, pytypes.Tuple{}, pytypes.Tuple{}}, pytypes.StringDict{}); err == nil {
		t.Error("splitDialectCall accepted 3 args")
	}
}

// lineReader builds a reader over lines with dialect d.
