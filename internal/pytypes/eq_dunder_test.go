// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Regression test for the phase 25 smoke fix in pytypes.Eq: a Python class whose
// __eq__ returns a truthy non-bool was ignored by `==` because a gpython
// instance is a *Type implementing the Go identity equality, which shadowed
// the class's Python __eq__. Pattern matching value patterns exposed it
// (case 1 against an object whose __eq__ returns [1]).

package pytypes_test

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// TestEqCallsPythonDunder checks that pytypes.Eq calls a Python class's __eq__ in
// both operand positions and keeps class-object identity equality.
func TestEqCallsPythonDunder(t *testing.T) {
	src := `
class EqList:
    def __eq__(self, other):
        return [1]
class EqOne:
    def __eq__(self, other):
        return True
class EqClass:
    def __eq__(self, other):
        return 7
class EqRaises:
    def __eq__(self, other):
        raise ValueError("eq boom")

results = {}
results["list_truthy"] = EqList() == 1
results["one"] = EqOne() == 1
results["reverse"] = 1 == EqOne()
results["class_identity"] = EqClass == EqClass
results["instance_eq"] = EqClass() == EqClass()
try:
    EqRaises() == 1
except ValueError as e:
    results["eq_raises"] = str(e)
results["pattern_list"] = None
match EqList():
    case 1:
        results["pattern_list"] = "matched"
`
	code, err := python.Compile(src, "<eq_dunder>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if cerr := ctx.Close(); cerr != nil {
			t.Errorf("Close failed: %v", cerr)
		}
	}()
	mod, err := python.RunCode(ctx, code, "<eq_dunder>", nil)
	if err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
	obj, ok := mod.Globals.Get("results")
	if !ok {
		t.Fatal("results global missing")
	}
	results, ok := obj.(pytypes.StringDict)
	if !ok {
		t.Fatalf("results is %T, want dict", obj)
	}
	check := func(key string, want pytypes.Object) {
		t.Helper()
		got, ok := results.Get(key)
		if !ok {
			t.Errorf("results[%q] missing", key)
			return
		}
		if got != want {
			t.Errorf("results[%q] = %#v, want %#v", key, got, want)
		}
	}
	check("one", pytypes.True)
	check("reverse", pytypes.True)
	check("class_identity", pytypes.True)
	check("instance_eq", pytypes.Int(7))
	check("eq_raises", pytypes.String("eq boom"))
	if got, _ := results.Get("list_truthy"); func() bool {
		list, ok := got.(*pytypes.List)
		return ok && len(list.Items) == 1 && list.Items[0] == pytypes.Int(1)
	}() == false {
		t.Errorf("results[list_truthy] = %#v, want [1]", got)
	}
	if got, _ := results.Get("pattern_list"); got != pytypes.String("matched") {
		t.Errorf("pattern value equality = %#v, want 'matched'", got)
	}
}
