// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 symtable handling of async and await: async def
// scopes carry the Coroutine flag, yield in an async def makes it an async
// generator, async generator expressions have Coroutine+Generator, async
// for/with and await validate their enclosing scope with CPython 3.15.2's
// SyntaxError texts, and return with a value in an async generator is
// rejected.

package symtable

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// asyncSymTableError returns the SyntaxError message NewSymTable raises for
// src, failing the test when src is accepted or fails with another error kind.
func asyncSymTableError(t *testing.T, src string) string {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	_, err = NewSymTable(parsed, "<string>")
	if err == nil {
		t.Fatalf("NewSymTable(%q) succeeded, want SyntaxError", src)
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Fatalf("NewSymTable(%q) error = %#v, want SyntaxError", src, err)
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("NewSymTable(%q) SyntaxError has no message: %#v", src, exc)
	}
	return string(args[0].(pytypes.String))
}

// TestAsyncSymTableFlags checks Coroutine and Generator on coroutine, async
// generator and async generator expression scopes.
func TestAsyncSymTableFlags(t *testing.T) {
	_, st := parseSymTable(t, "async def f():\n    return await g()\n")
	f := findModuleChild(t, st, "f")
	if !f.Coroutine {
		t.Error("async def f Coroutine = false, want true")
	}
	if f.Generator {
		t.Error("async def f Generator = true, want false for a coroutine")
	}
	if got := f.GetScope("g"); got != ScopeGlobalImplicit && got != ScopeGlobalExplicit {
		t.Errorf("g scope = %v, want global use", got)
	}

	_, st = parseSymTable(t, "async def ag():\n    yield 1\n")
	ag := findModuleChild(t, st, "ag")
	if !ag.Coroutine || !ag.Generator {
		t.Errorf("async generator Coroutine=%v Generator=%v, want both true", ag.Coroutine, ag.Generator)
	}

	_, st = parseSymTable(t, "def f():\n    return (x async for x in y)\n")
	f = findModuleChild(t, st, "f")
	if len(f.Children) != 1 || f.Children[0].Name != "genexpr" {
		t.Fatalf("f children = %v, want one genexpr", childNames(f))
	}
	ge := f.Children[0]
	if !ge.Coroutine || !ge.Generator {
		t.Errorf("async genexpr Coroutine=%v Generator=%v, want both true", ge.Coroutine, ge.Generator)
	}

	// A synchronous generator expression inside an async function is still a
	// plain generator scope.
	_, st = parseSymTable(t, "async def f():\n    return (x for x in y)\n")
	f = findModuleChild(t, st, "f")
	if len(f.Children) != 1 {
		t.Fatalf("f children = %v, want one genexpr", childNames(f))
	}
	if f.Children[0].Coroutine || !f.Children[0].Generator {
		t.Errorf("sync genexpr in async def Coroutine=%v Generator=%v, want false/true",
			f.Children[0].Coroutine, f.Children[0].Generator)
	}
}

// TestAsyncStatementScoping checks async for/with bindings and uses, and that
// an inlined async comprehension has no child scope of its own.
func TestAsyncStatementScoping(t *testing.T) {
	_, st := parseSymTable(t, "async def f(agen, cm):\n"+
		"    async for x in agen:\n"+
		"        y = x\n"+
		"    async with cm as z:\n"+
		"        w = z\n"+
		"    return [a async for a in agen]\n")
	f := findModuleChild(t, st, "f")
	if len(f.Children) != 0 {
		t.Errorf("f children = %v, want none (inlined async comprehension creates no child)", childNames(f))
	}
	for _, name := range []string{"x", "y", "z", "w", "a"} {
		if got := f.GetScope(name); got != ScopeLocal {
			t.Errorf("f scope of %s = %v, want ScopeLocal", name, got)
		}
	}
	for _, name := range []string{"agen", "cm"} {
		if got := f.GetScope(name); got != ScopeLocal {
			t.Errorf("f scope of param %s = %v, want ScopeLocal", name, got)
		}
	}
}

// TestAsyncSymTableErrors checks every compile-time SyntaxError phase 26 must
// report from the symtable with CPython 3.15.2's text.
func TestAsyncSymTableErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"await_module", "await x\n", "'await' outside function"},
		{"await_sync_def", "def f():\n    await x\n", "'await' outside async function"},
		{"await_nested_sync", "async def f():\n    def g():\n        await x\n", "'await' outside async function"},
		{"await_class", "class C:\n    await x\n", "'await' outside function"},
		{"await_class_in_async", "async def f():\n    class C:\n        await x\n", "'await' outside function"},
		{"async_for_module", "async for x in y:\n    pass\n", "'async for' outside async function"},
		{"async_for_sync", "def f():\n    async for x in y:\n        pass\n", "'async for' outside async function"},
		{"async_with_module", "async with x:\n    pass\n", "'async with' outside async function"},
		{"async_with_sync", "def f():\n    async with x:\n        pass\n", "'async with' outside async function"},
		{"yield_from_async", "async def f():\n    yield from x\n", "'yield from' inside async function"},
		{"return_value_asyncgen", "async def f():\n    yield 1\n    return 2\n", "'return' with value in async generator"},
		{"return_value_before_yield", "async def f():\n    if x:\n        return 2\n    yield 1\n", "'return' with value in async generator"},
		{"async_comp_sync", "def f():\n    return [x async for x in y]\n", "asynchronous comprehension outside of an asynchronous function"},
		{"async_comp_module", "x = [a async for a in b]\n", "asynchronous comprehension outside of an asynchronous function"},
	}
	for _, tc := range tests {
		got := asyncSymTableError(t, tc.src)
		if got != tc.want {
			t.Errorf("%s: error = %q, want %q", tc.name, got, tc.want)
		}
	}

	// These are accepted despite looking similar.
	for _, src := range []string{
		"async def f():\n    await x\n",
		"async def f():\n    return 2\n",
		"async def f():\n    yield 1\n    return\n",
		"def f():\n    return (x async for x in y)\n",
		"async def f():\n    def g():\n        yield from x\n",
		"async def f():\n    (lambda: (yield 1))\n",
		"async def ag():\n    return 2\n",
	} {
		parsed, err := parser.ParseString(src, pytypes.ExecMode)
		if err != nil {
			t.Fatalf("ParseString(%q) failed: %v", src, err)
		}
		if _, err := NewSymTable(parsed, "<string>"); err != nil {
			if strings.Contains(err.Error(), "async") || strings.Contains(err.Error(), "await") {
				t.Errorf("NewSymTable(%q) failed: %v", src, err)
			}
		}
	}
}
