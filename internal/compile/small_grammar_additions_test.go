// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 37 compiler layer: PEP 798 compiles a starred list or
// set comprehension with LIST_EXTEND/SET_UPDATE, a dict comprehension from
// {**mapping for ...} with DICT_UPDATE and a starred generator expression with
// an inner GET_ITER/FOR_ITER/YIELD_VALUE loop, while the ordinary comprehension
// forms keep LIST_APPEND/SET_ADD/MAP_ADD. The parenthesised with and
// bracketless except forms compile through the existing With and Try nodes.

package compile

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// smallGrammarCompileErrors compiles src and returns the SyntaxError message.
func smallGrammarCompileError(t *testing.T, src string) string {
	t.Helper()
	_, err := Compile(src, "<string>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Fatalf("Compile(%q) succeeded, want SyntaxError", src)
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Fatalf("Compile(%q) error = %#v, want SyntaxError", src, err)
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("Compile(%q) SyntaxError has no message: %#v", src, exc)
	}
	return string(args[0].(pytypes.String))
}

// smallGrammarOp finds the first instruction with opcode op in code and
// returns its argument and whether it was present.
func smallGrammarOp(t *testing.T, code *pytypes.Code, op vm.OpCode) (uint32, bool) {
	t.Helper()
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op == op {
			return instr.arg, true
		}
	}
	return 0, false
}

// smallGrammarOpCount counts instructions with opcode op in code.
func smallGrammarOpCount(t *testing.T, code *pytypes.Code, op vm.OpCode) int {
	t.Helper()
	n := 0
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op == op {
			n++
		}
	}
	return n
}

// TestPep798InlinedComprehensionOpcodes checks the container opcodes and stack
// depths of the inlined list, set and dict comprehension forms.
func TestPep798InlinedComprehensionOpcodes(t *testing.T) {
	tests := []struct {
		src     string
		op      vm.OpCode
		wantArg uint32
		absent  []vm.OpCode
	}{
		{
			src:     "x = [*L for L in lists]\n",
			op:      vm.LIST_EXTEND,
			wantArg: 2,
			absent:  []vm.OpCode{vm.LIST_APPEND},
		},
		{
			src:     "x = [*L for L in vals for y in L]\n",
			op:      vm.LIST_EXTEND,
			wantArg: 3,
			absent:  []vm.OpCode{vm.LIST_APPEND},
		},
		{
			src:     "x = {*s for s in sets}\n",
			op:      vm.SET_UPDATE,
			wantArg: 2,
			absent:  []vm.OpCode{vm.SET_ADD},
		},
		{
			src:     "x = {**d for d in dicts}\n",
			op:      vm.DICT_UPDATE,
			wantArg: 2,
			absent:  []vm.OpCode{vm.MAP_ADD},
		},
	}
	for _, tc := range tests {
		code := compileImportCode(t, tc.src)
		arg, ok := smallGrammarOp(t, code, tc.op)
		if !ok {
			t.Errorf("%q did not emit %v", tc.src, tc.op)
			continue
		}
		if arg != tc.wantArg {
			t.Errorf("%q %v arg = %d, want %d", tc.src, tc.op, arg, tc.wantArg)
		}
		for _, absent := range tc.absent {
			if got := smallGrammarOpCount(t, code, absent); got != 0 {
				t.Errorf("%q emitted %v %d times, want none", tc.src, absent, got)
			}
		}
	}
}

// TestPep798OrdinaryComprehensionsUnchanged checks that the non-starred forms
// keep LIST_APPEND, SET_ADD and MAP_ADD and do not emit the unpacking opcodes.
func TestPep798OrdinaryComprehensionsUnchanged(t *testing.T) {
	for _, tc := range []struct {
		src      string
		wantOp   vm.OpCode
		absentOp []vm.OpCode
	}{
		{"x = [L for L in lists]\n", vm.LIST_APPEND, []vm.OpCode{vm.LIST_EXTEND}},
		{"x = {s for s in sets}\n", vm.SET_ADD, []vm.OpCode{vm.SET_UPDATE}},
		{"x = {d: d for d in dicts}\n", vm.MAP_ADD, []vm.OpCode{vm.DICT_UPDATE}},
	} {
		code := compileImportCode(t, tc.src)
		if _, ok := smallGrammarOp(t, code, tc.wantOp); !ok {
			t.Errorf("%q did not emit %v", tc.src, tc.wantOp)
		}
		for _, absent := range tc.absentOp {
			if got := smallGrammarOpCount(t, code, absent); got != 0 {
				t.Errorf("%q emitted %v %d times, want none", tc.src, absent, got)
			}
		}
	}
}

// TestPep798FunctionComprehensionOpcodes checks a starred list comprehension
// inside a function uses the function's local slot but keeps the LIST_EXTEND
// depth and emits no nested <listcomp> code object.
func TestPep798FunctionComprehensionOpcodes(t *testing.T) {
	module := compileImportCode(t, "def f(vals):\n    return [*L for L in vals]\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if findCode(module, "<listcomp>") != nil {
		t.Error("starred list comprehension emitted a nested <listcomp> code object")
	}
	arg, ok := smallGrammarOp(t, f, vm.LIST_EXTEND)
	if !ok {
		t.Fatal("f did not emit LIST_EXTEND")
	}
	if arg != 2 {
		t.Errorf("f LIST_EXTEND arg = %d, want 2", arg)
	}
}

// TestPep798GeneratorExpressionBytecode checks the starred generator
// expression builds the existing <genexpr> code object with the extra inner
// iterator loop yielding each item. The outermost synchronous iterator is
// passed in already iterated by the caller, so only the starred inner loop
// emits GET_ITER.
func TestPep798GeneratorExpressionBytecode(t *testing.T) {
	for _, tc := range []struct {
		name        string
		src         string
		wantIter    int
		wantGetIter int
	}{
		{"starred", "x = (*t for t in ts)\n", 2, 1},
		{"ordinary", "x = (+t for t in ts)\n", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module := compileImportCode(t, tc.src)
			g := findCode(module, "<genexpr>")
			if g == nil {
				t.Fatalf("%q: nested <genexpr> code not found", tc.src)
			}
			if got := smallGrammarOpCount(t, g, vm.FOR_ITER); got != tc.wantIter {
				t.Errorf("%q: <genexpr> FOR_ITER count = %d, want %d", tc.src, got, tc.wantIter)
			}
			if got := smallGrammarOpCount(t, g, vm.YIELD_VALUE); got != 1 {
				t.Errorf("%q: <genexpr> YIELD_VALUE count = %d, want 1", tc.src, got)
			}
			if got := smallGrammarOpCount(t, g, vm.GET_ITER); got != tc.wantGetIter {
				t.Errorf("%q: <genexpr> GET_ITER count = %d, want %d", tc.src, got, tc.wantGetIter)
			}
		})
	}
}

// TestPep798AsyncComprehensionOpcodes checks the async starred list
// comprehension and starred async generator expression compile with the
// coroutine/async-generator flags and the PEP 798 container/yield opcodes.
func TestPep798AsyncComprehensionOpcodes(t *testing.T) {
	module := compileImportCode(t, "async def f(ait):\n    return [*x async for x in ait]\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if f.Flags&pytypes.CO_COROUTINE == 0 {
		t.Errorf("f Flags = %#x, want CO_COROUTINE set", f.Flags)
	}
	if _, ok := smallGrammarOp(t, f, vm.LIST_EXTEND); !ok {
		t.Error("async starred list comprehension did not emit LIST_EXTEND")
	}

	module = compileImportCode(t, "async def g(ait):\n    return (*x async for x in ait)\n")
	g := findCode(module, "<genexpr>")
	if g == nil {
		t.Fatal("nested <genexpr> code not found")
	}
	if g.Flags&pytypes.CO_ASYNC_GENERATOR == 0 {
		t.Errorf("g <genexpr> Flags = %#x, want CO_ASYNC_GENERATOR set", g.Flags)
	}
	if got := smallGrammarOpCount(t, g, vm.ASYNC_GEN_WRAP); got != 1 {
		t.Errorf("async starred <genexpr> ASYNC_GEN_WRAP count = %d, want 1", got)
	}
	if got := smallGrammarOpCount(t, g, vm.FOR_ITER); got != 1 {
		t.Errorf("async starred <genexpr> FOR_ITER count = %d, want 1 (inner loop)", got)
	}
	if got := smallGrammarOpCount(t, g, vm.GET_ITER); got != 1 {
		t.Errorf("async starred <genexpr> GET_ITER count = %d, want 1 (inner loop)", got)
	}
	if got := smallGrammarOpCount(t, g, vm.GET_AITER); got != 1 {
		t.Errorf("async starred <genexpr> GET_AITER count = %d, want 1", got)
	}
}

// TestSmallGrammarCompileValidForms checks that parenthesised context managers
// and bracketless except/except* statements compile through the existing With
// and Try/TryStar nodes.
func TestSmallGrammarCompileValidForms(t *testing.T) {
	for _, src := range []string{
		"with (a, b):\n    pass\n",
		"with (a, b,):\n    pass\n",
		"with (a):\n    pass\n",
		"with ((a, b)):\n    pass\n",
		"with (a, b) as c:\n    pass\n",
		"with (a as x, b as y,):\n    pass\n",
		"with ():\n    pass\n",
		"try:\n    pass\nexcept A, B:\n    pass\n",
		"try:\n    pass\nexcept A, B,:\n    pass\n",
		"try:\n    pass\nexcept* A, B:\n    pass\n",
		"try:\n    pass\nexcept* A, B,:\n    pass\n",
		"try:\n    pass\nexcept A.B, C | D:\n    pass\n",
	} {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}

// TestPep798CompileErrors checks the measured parser SyntaxError texts reach
// the compiler API for the invalid PEP 798 forms.
func TestPep798CompileErrors(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{
			"x = {**d: 1 for d in dicts}\n",
			"cannot use dict unpacking in a dictionary key",
		},
		{
			"x = {1: **d for d in dicts}\n",
			"cannot use dict unpacking in a dictionary value",
		},
		{
			"x = [*L, 1 for L in lists]\n",
			"did you forget parentheses around the comprehension target?",
		},
		{
			"x = [**d for d in dicts]\n",
			"cannot use dict unpacking in list comprehension",
		},
		{
			"x = (**d for d in dicts)\n",
			"cannot use dict unpacking in generator expression",
		},
		{
			"x = {**d, **e for d in dicts}\n",
			"cannot use dict unpacking here",
		},
	}
	for _, tc := range tests {
		if got := smallGrammarCompileError(t, tc.src); got != tc.msg {
			t.Errorf("Compile(%q) error = %q, want %q", tc.src, got, tc.msg)
		}
	}
}

// TestPep798LegacyComprehensionItemHelper covers the legacy nested-scope
// comprehension item selection for list, set and dict nodes and the panic
// branches of both item-emission helpers. It calls the helpers directly so
// every branch is exercised without constructing an unreachable legacy scope.
func TestPep798LegacyComprehensionItemHelper(t *testing.T) {
	elt := &ast.Num{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1}}, N: pytypes.Int(1)}
	for _, test := range []struct {
		name string
		ast  ast.Ast
		want vm.OpCode
	}{
		{"list", &ast.ListComp{}, vm.LIST_APPEND},
		{"set", &ast.SetComp{}, vm.SET_ADD},
		{"dict", &ast.DictComp{}, vm.MAP_ADD},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := newCompiler(nil, compilerScopeModule)
			c.emitLegacyComprehensionItem(test.ast, elt, elt, 2)
			code := &pytypes.Code{Code: string(c.OpCodes.Assemble())}
			if _, ok := smallGrammarOp(t, code, test.want); !ok {
				t.Errorf("legacy %s helper did not emit %v", test.name, test.want)
			}
		})
	}

	t.Run("legacy unknown kind panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("emitLegacyComprehensionItem with an unknown node did not panic")
			}
		}()
		c := newCompiler(nil, compilerScopeModule)
		c.emitLegacyComprehensionItem(&ast.Pass{}, elt, nil, 2)
	})

	t.Run("unknown kind panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("emitComprehensionItem with an unknown kind did not panic")
			}
		}()
		c := newCompiler(nil, compilerScopeModule)
		c.emitComprehensionItem(comprehensionKind(99), elt, nil, 2)
	})
}
