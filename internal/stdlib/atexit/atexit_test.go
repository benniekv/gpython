// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package atexit

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// testCallable records its calls in a shared log.
type testCallable struct {
	name string
	log  *[]string
}

// Type returns a ready placeholder type for the callable.
func (c *testCallable) Type() *pytypes.Type { return pytypes.ListType }

// M__call__ records the call name and extra arguments.
func (c *testCallable) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	*c.log = append(*c.log, fmt.Sprintf("%s:%d", c.name, len(args)))
	return pytypes.None, nil
}

// TestAtexit exercises register, unregister, _clear, _ncallbacks and the
// last-in-first-out _run_exitfuncs order.
func TestAtexit(t *testing.T) {
	if pytypes.GetModuleImpl("atexit") == nil {
		t.Fatal("atexit module not registered")
	}
	atexitClear(nil, nil, pytypes.StringDict{})
	var log []string
	a := &testCallable{name: "a", log: &log}
	b := &testCallable{name: "b", log: &log}
	if _, err := atexitRegister(nil, pytypes.Tuple{a, pytypes.String("x")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("register a: %v", err)
	}
	got, err := atexitRegister(nil, pytypes.Tuple{b}, pytypes.StringDict{})
	if err != nil || got != pytypes.Object(b) {
		t.Errorf("register b = %v, %v", got, err)
	}
	if n, err := atexitNcallbacks(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || n != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("_ncallbacks = %v, %v", n, err)
	}
	if _, err := atexitRegister(nil, nil, pytypes.StringDict{}); err == nil {
		t.Error("register() accepted")
	}
	if _, err := atexitRun(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Fatalf("_run_exitfuncs: %v", err)
	}
	if len(log) != 2 || log[0] != "b:0" || log[1] != "a:1" {
		t.Errorf("exit order = %v; want [b:0 a:1]", log)
	}
	if n, _ := atexitNcallbacks(nil, pytypes.Tuple{}, pytypes.StringDict{}); n != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("_ncallbacks after run = %v", n)
	}
	// Re-register then unregister and clear.
	atexitRegister(nil, pytypes.Tuple{a}, pytypes.StringDict{})
	atexitRegister(nil, pytypes.Tuple{b}, pytypes.StringDict{})
	if _, err := atexitUnregister(nil, pytypes.Tuple{a}, pytypes.StringDict{}); err != nil {
		t.Errorf("unregister: %v", err)
	}
	if n, _ := atexitNcallbacks(nil, pytypes.Tuple{}, pytypes.StringDict{}); n != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("_ncallbacks after unregister = %v", n)
	}
	if _, err := atexitUnregister(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("unregister() accepted")
	}
	if _, err := atexitClear(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("_clear(1) accepted")
	}
	if _, err := atexitClear(nil, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("_clear: %v", err)
	}
	if _, err := atexitNcallbacks(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("_ncallbacks(1) accepted")
	}
	if _, err := atexitRun(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("_run_exitfuncs(1) accepted")
	}
}
