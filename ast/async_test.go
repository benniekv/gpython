// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 AST nodes: AsyncFunctionDef, AsyncFor, AsyncWith and
// Await match CPython 3.15's field names and node type names, comprehension
// carries the is_async flag, Dump and Walk handle the new nodes, and the
// synchronous comprehension golden output does not gain is_async=0.

package ast_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseAsyncModule parses src in exec mode and returns its module node.
func parseAsyncModule(t *testing.T, src string) *ast.Module {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	mod, ok := parsed.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) = %T, want *ast.Module", src, parsed)
	}
	return mod
}

// TestAsyncASTShape checks the field shapes of AsyncFunctionDef and Await.
func TestAsyncASTShape(t *testing.T) {
	mod := parseAsyncModule(t, "async def f(a, /, b=1, *args, **kw) -> int:\n    await g()\n")
	if len(mod.Body) != 1 {
		t.Fatalf("module body has %d statements, want 1", len(mod.Body))
	}
	fn, ok := mod.Body[0].(*ast.AsyncFunctionDef)
	if !ok {
		t.Fatalf("statement is %T, want *ast.AsyncFunctionDef", mod.Body[0])
	}
	if fn.Name != "f" {
		t.Errorf("Name = %q, want f", fn.Name)
	}
	if len(fn.Args.Posonlyargs) != 1 || fn.Args.Posonlyargs[0].Arg != "a" {
		t.Errorf("Posonlyargs = %#v, want [a]", fn.Args.Posonlyargs)
	}
	if len(fn.Args.Args) != 1 || fn.Args.Args[0].Arg != "b" {
		t.Errorf("Args = %#v, want [b]", fn.Args.Args)
	}
	if len(fn.Args.Defaults) != 1 {
		t.Errorf("Defaults has %d entries, want 1", len(fn.Args.Defaults))
	}
	if fn.Args.Vararg == nil || fn.Args.Vararg.Arg != "args" {
		t.Errorf("Vararg = %#v, want args", fn.Args.Vararg)
	}
	if fn.Args.Kwarg == nil || fn.Args.Kwarg.Arg != "kw" {
		t.Errorf("Kwarg = %#v, want kw", fn.Args.Kwarg)
	}
	ret, ok := fn.Returns.(*ast.Name)
	if !ok || ret.Id != "int" {
		t.Errorf("Returns = %#v, want Name(int)", fn.Returns)
	}
	if len(fn.Body) != 1 {
		t.Fatalf("body has %d statements, want 1", len(fn.Body))
	}
	es, ok := fn.Body[0].(*ast.ExprStmt)
	if !ok {
		t.Fatalf("body statement is %T, want *ast.ExprStmt", fn.Body[0])
	}
	aw, ok := es.Value.(*ast.Await)
	if !ok {
		t.Fatalf("value is %T, want *ast.Await", es.Value)
	}
	call, ok := aw.Value.(*ast.Call)
	if !ok {
		t.Fatalf("Await.Value is %T, want *ast.Call", aw.Value)
	}
	if name, ok := call.Func.(*ast.Name); !ok || name.Id != "g" {
		t.Errorf("Await.Value func = %#v, want Name(g)", call.Func)
	}
	if fn.GetLineno() != 1 || fn.GetColOffset() != 0 {
		t.Errorf("AsyncFunctionDef position = %d:%d, want 1:0", fn.GetLineno(), fn.GetColOffset())
	}
	if aw.GetLineno() != 2 || aw.GetColOffset() != 4 {
		t.Errorf("Await position = %d:%d, want 2:4", aw.GetLineno(), aw.GetColOffset())
	}
	if got := fn.Type().Name; got != "AsyncFunctionDef" {
		t.Errorf("AsyncFunctionDef Type().Name = %q", got)
	}
	if got := aw.Type().Name; got != "Await" {
		t.Errorf("Await Type().Name = %q", got)
	}
}

// TestAsyncForAndWithShape checks AsyncFor and AsyncWith mirror For and With.
func TestAsyncForAndWithShape(t *testing.T) {
	mod := parseAsyncModule(t,
		"async def f():\n"+
			"    async for x in ag():\n"+
			"        pass\n"+
			"    else:\n"+
			"        pass\n"+
			"    async with a() as y, b():\n"+
			"        pass\n")
	fn := mod.Body[0].(*ast.AsyncFunctionDef)
	if len(fn.Body) != 2 {
		t.Fatalf("body has %d statements, want 2", len(fn.Body))
	}
	af, ok := fn.Body[0].(*ast.AsyncFor)
	if !ok {
		t.Fatalf("statement[0] is %T, want *ast.AsyncFor", fn.Body[0])
	}
	target, ok := af.Target.(*ast.Name)
	if !ok || target.Id != "x" || target.Ctx != ast.Store {
		t.Errorf("AsyncFor.Target = %#v, want Name(x, Store)", af.Target)
	}
	if call, ok := af.Iter.(*ast.Call); !ok {
		t.Errorf("AsyncFor.Iter = %T, want *ast.Call", af.Iter)
	} else if name, ok := call.Func.(*ast.Name); !ok || name.Id != "ag" {
		t.Errorf("AsyncFor.Iter func = %#v, want ag", call.Func)
	}
	if len(af.Body) != 1 || len(af.Orelse) != 1 {
		t.Errorf("AsyncFor body/orelse = %d/%d, want 1/1", len(af.Body), len(af.Orelse))
	}
	if got := af.Type().Name; got != "AsyncFor" {
		t.Errorf("AsyncFor Type().Name = %q", got)
	}

	aw, ok := fn.Body[1].(*ast.AsyncWith)
	if !ok {
		t.Fatalf("statement[1] is %T, want *ast.AsyncWith", fn.Body[1])
	}
	if len(aw.Items) != 2 {
		t.Fatalf("AsyncWith items = %d, want 2", len(aw.Items))
	}
	if aw.Items[0].OptionalVars == nil {
		t.Error("AsyncWith item 0 has no OptionalVars")
	}
	if aw.Items[1].OptionalVars != nil {
		t.Error("AsyncWith item 1 has OptionalVars")
	}
	if len(aw.Body) != 1 {
		t.Errorf("AsyncWith body = %d, want 1", len(aw.Body))
	}
	if got := aw.Type().Name; got != "AsyncWith" {
		t.Errorf("AsyncWith Type().Name = %q", got)
	}
}

// TestAsyncComprehensionIsAsync checks the Comprehension IsAsync field and
// its Dump representation: is_async=1 appears for async comprehensions and
// is_async=0 is omitted for synchronous ones.
func TestAsyncComprehensionIsAsync(t *testing.T) {
	asyncSrc := "async def f():\n" +
		"    a = [x async for x in ag()]\n" +
		"    b = {x async for x in ag()}\n" +
		"    c = {x: x async for x in ag()}\n" +
		"    d = (x async for x in ag())\n"
	fn := parseAsyncModule(t, asyncSrc).Body[0].(*ast.AsyncFunctionDef)
	if len(fn.Body) != 4 {
		t.Fatalf("body has %d statements, want 4", len(fn.Body))
	}
	exprs := make([]ast.Expr, 4)
	for i, stmt := range fn.Body {
		assign, ok := stmt.(*ast.Assign)
		if !ok {
			t.Fatalf("statement %d is %T, want *ast.Assign", i, stmt)
		}
		exprs[i] = assign.Value
	}
	check := func(i int, gens []ast.Comprehension) {
		t.Helper()
		if len(gens) != 1 {
			t.Errorf("comprehension %d has %d generators, want 1", i, len(gens))
			return
		}
		if gens[0].IsAsync != 1 {
			t.Errorf("comprehension %d IsAsync = %d, want 1", i, gens[0].IsAsync)
		}
	}
	check(0, exprs[0].(*ast.ListComp).Generators)
	check(1, exprs[1].(*ast.SetComp).Generators)
	check(2, exprs[2].(*ast.DictComp).Generators)
	check(3, exprs[3].(*ast.GeneratorExp).Generators)

	dump := ast.Dump(exprs[0])
	if !strings.Contains(dump, "ListComp(") || !strings.Contains(dump, "is_async=1") {
		t.Errorf("async ListComp Dump = %q, want is_async=1", dump)
	}
	syncDump := ast.Dump(parseAsyncModule(t, "x = [y for y in z]\n").Body[0].(*ast.Assign).Value)
	if strings.Contains(syncDump, "is_async") {
		t.Errorf("sync ListComp Dump = %q, want no is_async field", syncDump)
	}
}

// TestAsyncWalk checks Walk visits the new nodes and their children in parent
// then child order.
func TestAsyncWalk(t *testing.T) {
	mod := parseAsyncModule(t,
		"async def f():\n"+
			"    async for x in a:\n"+
			"        await b\n"+
			"    async with c as d:\n"+
			"        return\n")
	var seen []string
	ast.Walk(mod, func(node ast.Ast) bool {
		switch n := node.(type) {
		case *ast.AsyncFunctionDef:
			seen = append(seen, "AsyncFunctionDef:"+string(n.Name))
		case *ast.AsyncFor:
			seen = append(seen, "AsyncFor")
		case *ast.AsyncWith:
			seen = append(seen, "AsyncWith")
		case *ast.Await:
			seen = append(seen, "Await")
		case *ast.Name:
			seen = append(seen, "Name:"+string(n.Id))
		}
		return true
	})
	want := []string{
		"AsyncFunctionDef:f",
		"AsyncFor", "Name:x", "Name:a", "Await", "Name:b",
		"AsyncWith", "Name:c", "Name:d",
	}
	if len(seen) != len(want) {
		t.Fatalf("Walk seen = %v, want %v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Errorf("Walk[%d] = %q, want %q", i, seen[i], want[i])
		}
	}
}
