// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 22 runtime effects of PEP 572: a walrus expression
// yields the assigned value, binds the target in the enclosing scope from a
// comprehension, and works with conditionals, loops, calls, defaults and
// f-string fields.

package vm_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// walrusModuleCounter gives each runWalrusSource module a unique name.
var walrusModuleCounter int

// runWalrusSource compiles and executes src in a fresh module and returns its
// globals and the run error.
func runWalrusSource(t *testing.T, src string) (pytypes.StringDict, error) {
	t.Helper()
	code, err := compile.Compile(src, "<walrus>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile %q failed: %v", src, err)
	}
	opts := python.DefaultContextOpts()
	ctx := python.NewContext(opts)
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	walrusModuleCounter++
	name := fmt.Sprintf("walrus_vm_mod_%d", walrusModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<walrus>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return mod.Globals, err
}

// walrusGlobalInt fetches global name as an int.
func walrusGlobalInt(t *testing.T, globals pytypes.StringDict, name string) int64 {
	t.Helper()
	obj, ok := globals.Get(name)
	if !ok {
		t.Fatalf("global %q missing; globals: %v", name, globals.Keys())
	}
	n, ok := obj.(pytypes.Int)
	if !ok {
		t.Fatalf("global %q is %T, want pytypes.Int", name, obj)
	}
	return int64(n)
}

// TestWalrusRuntimeValueAndBinding checks that a named expression evaluates
// to the assigned value, binds at module scope and that the assigned object is
// the same object the expression yields.
func TestWalrusRuntimeValueAndBinding(t *testing.T) {
	globals, err := runWalrusSource(t, `
res = (x := 7)
same = (y := []) is y
plain = (z := 2) + 3
`)
	if err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	if got := walrusGlobalInt(t, globals, "res"); got != 7 {
		t.Errorf("res = %d, want 7", got)
	}
	if got := walrusGlobalInt(t, globals, "x"); got != 7 {
		t.Errorf("x = %d, want 7", got)
	}
	if got := walrusGlobalInt(t, globals, "plain"); got != 5 {
		t.Errorf("plain = %d, want 5", got)
	}
	same, ok := globals.Get("same")
	if !ok || same != pytypes.True {
		t.Errorf("same = %#v, want True", same)
	}
	if _, ok := globals.Get("z"); !ok {
		t.Error("z missing after (z := 2) + 3")
	}
}

// TestWalrusRuntimeComprehensionBinding checks that a comprehension binds its
// walrus target in the enclosing function and module scopes, and that the
// condition binding is visible after the comprehension.
func TestWalrusRuntimeComprehensionBinding(t *testing.T) {
	globals, err := runWalrusSource(t, `
data = [1, 2, 3]
squares = [s := v * 2 for v in data]
def worker(seq):
    picked = [q := v for v in seq if (last := v) > 1]
    return picked, q, last
worker_result = worker(data)
module_guard = [last := v for v in data if v == 3]
`)
	if err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	if got := walrusGlobalInt(t, globals, "s"); got != 6 {
		t.Errorf("module comprehension s = %d, want 6", got)
	}
	if got := walrusGlobalInt(t, globals, "last"); got != 3 {
		t.Errorf("module condition last = %d, want 3", got)
	}
	squares, ok := globals.Get("squares")
	if !ok {
		t.Fatal("squares missing")
	}
	if s, ok := squares.(*pytypes.List); !ok || s.Len() != 3 {
		t.Errorf("squares = %#v, want list of 3", squares)
	}
	result, ok := globals.Get("worker_result")
	if !ok {
		t.Fatal("worker_result missing")
	}
	tuple, ok := result.(pytypes.Tuple)
	if !ok || len(tuple) != 3 {
		t.Fatalf("worker_result = %#v, want 3-tuple", result)
	}
	if n, ok := tuple[1].(pytypes.Int); !ok || int64(n) != 3 {
		t.Errorf("worker q = %#v, want 3", tuple[1])
	}
	if n, ok := tuple[2].(pytypes.Int); !ok || int64(n) != 3 {
		t.Errorf("worker last = %#v, want 3", tuple[2])
	}
}

// TestWalrusRuntimePositions checks the runtime effect in if/elif/while tests,
// call arguments, displays, subscripts, defaults, lambda bodies and f-strings.
func TestWalrusRuntimePositions(t *testing.T) {
	globals, err := runWalrusSource(t, `
if (n := 6) > 5:
    if_result = n
counter = 0
while (counter := counter + 2) < 5:
    pass
def take(v):
    return v
call_result = take(arg := 9)
list_result = [item := 4]
set_result = {s := 5}
sub = {}
sub[k := "a"] = 1
def with_default(v=(d := 3)):
    return v
default_result = with_default()
lam = lambda v=(l := 2): v + 1
lambda_result = lam()
lambda_pair = (lambda: ((mv := 9), mv))()
fstring_result = f"{(f := 4)}"
fstring_spec = f"{x := 1}" if False else "skip"
`)
	if err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	checks := map[string]int64{
		"if_result":      6,
		"counter":        6,
		"arg":            9,
		"item":           4,
		"s":              5,
		"d":              3,
		"default_result": 3,
		"l":              2,
		"lambda_result":  3,
		"f":              4,
	}
	for name, want := range checks {
		if got := walrusGlobalInt(t, globals, name); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	if got := walrusGlobalInt(t, globals, "call_result"); got != 9 {
		t.Errorf("call_result = %d, want 9", got)
	}
	if k, ok := globals.Get("k"); !ok {
		t.Error("subscript target k missing")
	} else if s, ok := k.(pytypes.String); !ok || string(s) != "a" {
		t.Errorf("k = %#v, want 'a'", k)
	}
	if fs, ok := globals.Get("fstring_result"); !ok {
		t.Error("fstring_result missing")
	} else if s, ok := fs.(pytypes.String); !ok || string(s) != "4" {
		t.Errorf("fstring_result = %#v, want '4'", fs)
	}
	for _, name := range []string{"list_result", "set_result"} {
		if _, ok := globals.Get(name); !ok {
			t.Errorf("%s missing", name)
		}
	}
	pair, ok := globals.Get("lambda_pair")
	if !ok {
		t.Fatal("lambda_pair missing")
	}
	tuple, ok := pair.(pytypes.Tuple)
	if !ok || len(tuple) != 2 {
		t.Fatalf("lambda_pair = %#v, want 2-tuple", pair)
	}
	if n, ok := tuple[0].(pytypes.Int); !ok || int64(n) != 9 {
		t.Errorf("lambda_pair[0] = %#v, want 9", tuple[0])
	}
	if n, ok := tuple[1].(pytypes.Int); !ok || int64(n) != 9 {
		t.Errorf("lambda_pair[1] = %#v, want 9", tuple[1])
	}
}

// TestWalrusRuntimeFStringTopLevelSpecMatchesOracle checks the measured
// CPython 3.15 meaning of f"{x := 1}": x with the format spec "= 1", not a
// walrus in the field.
func TestWalrusRuntimeFStringTopLevelSpecMatchesOracle(t *testing.T) {
	globals, err := runWalrusSource(t, "x = 5\nres = f\"{x := 1}\"\n")
	if err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	obj, ok := globals.Get("res")
	if !ok {
		t.Fatal("res missing")
	}
	got, ok := obj.(pytypes.String)
	if !ok {
		t.Fatalf("res is %T, want pytypes.String", obj)
	}
	if string(got) != " 5" {
		t.Errorf("f\"{x := 1}\" = %q, want %q", got, " 5")
	}
}
