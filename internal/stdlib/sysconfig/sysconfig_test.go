// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 minimal sysconfig shim.

package sysconfig

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestConfigVar covers get_config_var's lookup, missing-name and error paths.
func TestConfigVar(t *testing.T) {
	if v, err := configVarMethod(nil, pytypes.Tuple{pytypes.String("TZPATH")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("")) {
		t.Errorf("get_config_var(TZPATH) = %v, %v", v, err)
	}
	if v, err := configVarMethod(nil, pytypes.Tuple{pytypes.String("nope")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.None {
		t.Errorf("get_config_var(nope) = %v, %v", v, err)
	}
	if _, err := configVarMethod(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("get_config_var(int) succeeded")
	}
	if _, err := configVarMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("get_config_var() succeeded")
	}
	if _, err := configVarMethod(nil, pytypes.Tuple{pytypes.String("TZPATH")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("get_config_var kw succeeded")
	}
}

// TestConfigVars covers get_config_vars' full-dict and argument-list forms.
func TestConfigVars(t *testing.T) {
	v, err := configVarsMethod(nil, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("get_config_vars: %v", err)
	}
	dict := v.(pytypes.StringDict)
	if got, ok := dict.Get("TZPATH"); !ok || got != pytypes.Object(pytypes.String("")) {
		t.Errorf("config vars TZPATH = %v, %v", got, ok)
	}
	v, err = configVarsMethod(nil, pytypes.Tuple{pytypes.String("TZPATH"), pytypes.String("nope")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("get_config_vars(args): %v", err)
	}
	items := v.(*pytypes.List).Items
	if len(items) != 2 || items[0] != pytypes.Object(pytypes.String("")) || items[1] != pytypes.None {
		t.Errorf("config vars list = %v", items)
	}
	if _, err := configVarsMethod(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("get_config_vars(int) succeeded")
	}
	if _, err := configVarsMethod(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("get_config_vars kw succeeded")
	}
	if pytypes.GetModuleImpl("sysconfig") != sysconfigModule || sysconfigModule.Info.Name != "sysconfig" {
		t.Error("sysconfig module registration wrong")
	}
}
