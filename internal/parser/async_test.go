// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 pegen async/await actions: async def, async for,
// async with, await and async comprehension build the AsyncFunctionDef,
// AsyncFor, AsyncWith, Await nodes and the comprehension is_async flag, and
// malformed async syntax produces CPython 3.15.2's SyntaxError text.

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestParseAsyncForms parses every async grammar form and checks the AST
// node it produces.
func TestParseAsyncForms(t *testing.T) {
	mod, err := ParseString("async def f():\n    pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("async def parse failed: %v", err)
	}
	fn, ok := mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef)
	if !ok {
		t.Fatalf("async def statement = %T, want *ast.AsyncFunctionDef", mod.(*ast.Module).Body[0])
	}
	if fn.Name != "f" || len(fn.Body) != 1 {
		t.Errorf("AsyncFunctionDef = %#v", fn)
	}
	if fn.GetLineno() != 1 || fn.GetColOffset() != 0 {
		t.Errorf("AsyncFunctionDef position = %d:%d, want 1:0", fn.GetLineno(), fn.GetColOffset())
	}

	// Decorated async def carries the decorators and return annotation.
	mod, err = ParseString("@dec\n@dec2(1)\nasync def g(x=1) -> int:\n    return await h()\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("decorated async def parse failed: %v", err)
	}
	fn, ok = mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef)
	if !ok {
		t.Fatalf("decorated async def = %T", mod.(*ast.Module).Body[0])
	}
	if len(fn.DecoratorList) != 2 {
		t.Errorf("decorator count = %d, want 2", len(fn.DecoratorList))
	}
	if fn.Returns == nil {
		t.Error("Returns is nil, want Name(int)")
	}
	if fn.Args == nil || len(fn.Args.Args) != 1 || len(fn.Args.Defaults) != 1 {
		t.Errorf("Arguments = %#v, want one defaulted arg", fn.Args)
	}
	ret, ok := fn.Body[0].(*ast.Return)
	if !ok {
		t.Fatalf("body statement = %T, want *ast.Return", fn.Body[0])
	}
	if _, ok := ret.Value.(*ast.Await); !ok {
		t.Errorf("Return.Value = %T, want *ast.Await", ret.Value)
	}

	// async for with else.
	mod, err = ParseString("async def f():\n    async for x in y:\n        pass\n    else:\n        pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("async for parse failed: %v", err)
	}
	af, ok := mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0].(*ast.AsyncFor)
	if !ok {
		t.Fatalf("async for statement = %T", mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0])
	}
	if af.Target == nil || af.Iter == nil || len(af.Body) != 1 || len(af.Orelse) != 1 {
		t.Errorf("AsyncFor = %#v", af)
	}

	// async with in both parenthesized and plain item forms.
	for _, src := range []string{
		"async def f():\n    async with a as x, b:\n        pass\n",
		"async def f():\n    async with (a as x, b,):\n        pass\n",
	} {
		mod, err = ParseString(src, pytypes.ExecMode)
		if err != nil {
			t.Fatalf("async with parse failed for %q: %v", src, err)
		}
		aw, ok := mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0].(*ast.AsyncWith)
		if !ok {
			t.Fatalf("async with statement = %T", mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0])
		}
		if len(aw.Items) != 2 {
			t.Errorf("async with %q items = %d, want 2", src, len(aw.Items))
		}
	}

	// await nested in expressions.
	mod, err = ParseString("async def f():\n    return (await a) + (await b())\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("nested await parse failed: %v", err)
	}
	ret = mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0].(*ast.Return)
	bin, ok := ret.Value.(*ast.BinOp)
	if !ok {
		t.Fatalf("Return.Value = %T, want *ast.BinOp", ret.Value)
	}
	if _, ok := bin.Left.(*ast.Await); !ok {
		t.Errorf("BinOp.Left = %T, want *ast.Await", bin.Left)
	}
	if _, ok := bin.Right.(*ast.Await); !ok {
		t.Errorf("BinOp.Right = %T, want *ast.Await", bin.Right)
	}

	// All four comprehension forms carry IsAsync=1 on their async clause and
	// 0 on synchronous clauses.
	mod, err = ParseString("async def f():\n"+
		"    return ([x async for x in y], {x async for x in y}, {x: y async for x, y in z}, (x async for x in y))\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("async comprehension parse failed: %v", err)
	}
	ret = mod.(*ast.Module).Body[0].(*ast.AsyncFunctionDef).Body[0].(*ast.Return)
	tup, ok := ret.Value.(*ast.Tuple)
	if !ok || len(tup.Elts) != 4 {
		t.Fatalf("Return.Value = %#v, want 4-tuple", ret.Value)
	}
	gens := [][]ast.Comprehension{
		tup.Elts[0].(*ast.ListComp).Generators,
		tup.Elts[1].(*ast.SetComp).Generators,
		tup.Elts[2].(*ast.DictComp).Generators,
		tup.Elts[3].(*ast.GeneratorExp).Generators,
	}
	for i, g := range gens {
		if len(g) != 1 || g[0].IsAsync != 1 {
			t.Errorf("async comprehension %d generators = %#v, want one IsAsync=1", i, g)
		}
	}

	mod, err = ParseString("x = [a for a in b for c in d]\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("sync comprehension parse failed: %v", err)
	}
	lc := mod.(*ast.Module).Body[0].(*ast.Assign).Value.(*ast.ListComp)
	if len(lc.Generators) != 2 || lc.Generators[0].IsAsync != 0 || lc.Generators[1].IsAsync != 0 {
		t.Errorf("sync comprehension generators = %#v, want IsAsync=0", lc.Generators)
	}
}

// TestParseAsyncSyntaxErrors checks the parser SyntaxError text for an await
// misuse the grammar rejects.
func TestParseAsyncSyntaxErrors(t *testing.T) {
	_, err := ParseString("async def f():\n    await = 1\n", pytypes.ExecMode)
	if err == nil {
		t.Fatal("ParseString accepted `await = 1`")
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Fatalf("error = %#v, want *pytypes.Exception SyntaxError", err)
	}
	msg, _ := exc.Args.(pytypes.Tuple)[0].(pytypes.String)
	if string(msg) != "invalid syntax" {
		t.Errorf("error text = %q, want %q", msg, "invalid syntax")
	}
	if lineno, ok := exc.Dict.Get("lineno"); !ok || lineno != pytypes.Int(2) {
		t.Errorf("lineno = %v (present %v), want line 2", lineno, ok)
	}
	if offset, ok := exc.Dict.Get("offset"); !ok || offset != pytypes.Int(11) {
		t.Errorf("offset = %v (present %v), want 11", offset, ok)
	}
}
