// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 26 compiler support: async def and async generators get
// CO_COROUTINE / CO_ASYNC_GENERATOR, await emits GET_AWAITABLE/SEND/END_SEND,
// async for emits GET_AITER/GET_ANEXT/END_ASYNC_FOR, async with emits
// BEFORE_ASYNC_WITH/SETUP_ASYNC_WITH/ASYNC_WITH_CLEANUP and async
// comprehensions compile inline or as async generator expressions. The
// async misuse cases raise CPython 3.15's SyntaxError texts.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// asyncCompileError compiles src and asserts it fails with a SyntaxError
// whose message is want.
func asyncCompileError(t *testing.T, src, want string) {
	t.Helper()
	_, err := Compile(src, "<string>", pytypes.ExecMode, 0, true)
	if err == nil {
		t.Errorf("Compile(%q) succeeded, want SyntaxError %q", src, want)
		return
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		t.Errorf("Compile(%q) error = %#v, want SyntaxError", src, err)
		return
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		t.Errorf("Compile(%q) SyntaxError has no message: %#v", src, exc)
		return
	}
	if got := string(args[0].(pytypes.String)); got != want {
		t.Errorf("Compile(%q) error = %q, want %q", src, got, want)
	}
}

// asyncCountOpArg counts instructions with opcode op and argument arg.
func asyncCountOpArg(insts []decodedInstr, op vm.OpCode, arg uint32) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op && instr.arg == arg {
			n++
		}
	}
	return n
}

// TestAsyncCompileFlagsAndOpcodes checks the code flags and opcode shape of
// coroutines, async generators, async genexprs and await.
func TestAsyncCompileFlagsAndOpcodes(t *testing.T) {
	module := compileImportCode(t, "async def f():\n"+
		"    x = await g()\n"+
		"    return x\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if f.Flags&pytypes.CO_COROUTINE == 0 {
		t.Errorf("async def Flags = %#x, want CO_COROUTINE set", f.Flags)
	}
	if f.Flags&pytypes.CO_ASYNC_GENERATOR != 0 || f.Flags&pytypes.CO_GENERATOR != 0 {
		t.Errorf("async def Flags = %#x, want no generator flags", f.Flags)
	}
	insts := decodeCode(t, []byte(f.Code))
	for _, op := range []vm.OpCode{vm.GET_AWAITABLE, vm.SEND, vm.END_SEND} {
		if asyncCountOpArg(insts, op, 0) == 0 && asyncCountOpArg(insts, op, 1) == 0 {
			// SEND carries an absolute target, not 0/1; count any arg.
			found := false
			for _, instr := range insts {
				if instr.op == op {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("coroutine bytecode lacks %v", op)
			}
		}
	}
	if asyncCountOpArg(insts, vm.GET_AWAITABLE, 0) == 0 {
		t.Errorf("ordinary await lacks GET_AWAITABLE 0")
	}
	// GET_AWAITABLE is followed by SEND and the SEND loop yields through
	// YIELD_VALUE.
	if asyncCountOpArg(insts, vm.END_SEND, 0) == 0 {
		t.Errorf("coroutine bytecode lacks END_SEND")
	}

	// Async generator uses CO_ASYNC_GENERATOR and wraps its yield.
	module = compileImportCode(t, "async def ag():\n    yield 1\n")
	ag := findCode(module, "ag")
	if ag == nil {
		t.Fatal("nested code ag not found")
	}
	if ag.Flags&pytypes.CO_ASYNC_GENERATOR == 0 {
		t.Errorf("async generator Flags = %#x, want CO_ASYNC_GENERATOR set", ag.Flags)
	}
	if ag.Flags&pytypes.CO_COROUTINE != 0 || ag.Flags&pytypes.CO_GENERATOR != 0 {
		t.Errorf("async generator Flags = %#x, want only CO_ASYNC_GENERATOR", ag.Flags)
	}
	insts = decodeCode(t, []byte(ag.Code))
	if asyncCountOpArg(insts, vm.ASYNC_GEN_WRAP, 0) == 0 {
		t.Errorf("async generator bytecode lacks ASYNC_GEN_WRAP")
	}
	if asyncCountOpArg(insts, vm.YIELD_VALUE, 0) == 0 {
		t.Errorf("async generator bytecode lacks YIELD_VALUE")
	}

	// An async generator expression in a synchronous function is still an
	// async generator code object.
	module = compileImportCode(t, "def f():\n    return (x async for x in y)\n")
	f = findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if f.Flags&pytypes.CO_COROUTINE != 0 || f.Flags&pytypes.CO_ASYNC_GENERATOR != 0 {
		t.Errorf("sync def Flags = %#x, want plain function", f.Flags)
	}
	ge := findCode(module, "<genexpr>")
	if ge == nil {
		t.Fatal("nested code <genexpr> not found")
	}
	if ge.Flags&pytypes.CO_ASYNC_GENERATOR == 0 {
		t.Errorf("async genexpr Flags = %#x, want CO_ASYNC_GENERATOR set", ge.Flags)
	}
	insts = decodeCode(t, []byte(ge.Code))
	for _, op := range []vm.OpCode{vm.GET_AITER, vm.GET_ANEXT, vm.END_SEND, vm.ASYNC_GEN_WRAP} {
		found := false
		for _, instr := range insts {
			if instr.op == op {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("async genexpr bytecode lacks %v", op)
		}
	}
}

// TestAsyncForWithBytecode checks the async for and async with opcode shape.
func TestAsyncForWithBytecode(t *testing.T) {
	module := compileImportCode(t, "async def loop(agen):\n"+
		"    async for x in agen:\n"+
		"        pass\n"+
		"    else:\n"+
		"        pass\n"+
		"async def use(cm):\n"+
		"    async with cm as x:\n"+
		"        return x\n")
	loop := findCode(module, "loop")
	if loop == nil {
		t.Fatal("nested code loop not found")
	}
	insts := decodeCode(t, []byte(loop.Code))
	for _, op := range []vm.OpCode{vm.GET_AITER, vm.GET_ANEXT, vm.SETUP_EXCEPT, vm.END_ASYNC_FOR, vm.END_SEND} {
		found := false
		for _, instr := range insts {
			if instr.op == op {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("async for bytecode lacks %v", op)
		}
	}

	use := findCode(module, "use")
	if use == nil {
		t.Fatal("nested code use not found")
	}
	insts = decodeCode(t, []byte(use.Code))
	for _, op := range []vm.OpCode{vm.BEFORE_ASYNC_WITH, vm.SETUP_ASYNC_WITH, vm.ASYNC_WITH_CLEANUP, vm.ASYNC_WITH_CLEANUP_FINISH, vm.END_FINALLY} {
		found := false
		for _, instr := range insts {
			if instr.op == op {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("async with bytecode lacks %v", op)
		}
	}
	if asyncCountOpArg(insts, vm.GET_AWAITABLE, 1) == 0 {
		t.Errorf("async with lacks GET_AWAITABLE 1 for __aenter__")
	}
	if asyncCountOpArg(insts, vm.GET_AWAITABLE, 2) == 0 {
		t.Errorf("async with lacks GET_AWAITABLE 2 for __aexit__")
	}
}

// TestAsyncComprehensionInlineBytecode checks that an async list, set and
// dict comprehension compiles inline in its coroutine (no child code object)
// and an async generator expression compiles to an async generator code
// object.
func TestAsyncComprehensionInlineBytecode(t *testing.T) {
	module := compileImportCode(t, "async def f(agen):\n"+
		"    a = [x async for x in agen]\n"+
		"    b = {x async for x in agen}\n"+
		"    c = {'k'+str(x): x async for x in agen}\n"+
		"    d = (x async for x in agen)\n"+
		"    return a, b, c, d\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	if nested := findCode(f, "<listcomp>"); nested != nil {
		t.Error("async list comprehension created a nested <listcomp> code object")
	}
	if nested := findCode(f, "<setcomp>"); nested != nil {
		t.Error("async set comprehension created a nested <setcomp> code object")
	}
	if nested := findCode(f, "<dictcomp>"); nested != nil {
		t.Error("async dict comprehension created a nested <dictcomp> code object")
	}
	insts := decodeCode(t, []byte(f.Code))
	if n := asyncCountOpArg(insts, vm.GET_AITER, 0); n < 3 {
		t.Errorf("inlined async comprehensions GET_AITER count = %d, want at least 3", n)
	}
	if n := asyncCountOpArg(insts, vm.END_ASYNC_FOR, 0); n < 3 {
		t.Errorf("inlined async comprehensions END_ASYNC_FOR count = %d, want at least 3", n)
	}
	ge := findCode(module, "<genexpr>")
	if ge == nil {
		t.Fatal("async genexpr code object not found")
	}
	if ge.Flags&pytypes.CO_ASYNC_GENERATOR == 0 {
		t.Errorf("async genexpr Flags = %#x, want CO_ASYNC_GENERATOR", ge.Flags)
	}
}

// TestAsyncCompileErrors checks the compile-time SyntaxErrors for async
// misuse.
func TestAsyncCompileErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"await x\n", "'await' outside function"},
		{"def f():\n    await x\n", "'await' outside async function"},
		{"async for x in y:\n    pass\n", "'async for' outside async function"},
		{"async with x:\n    pass\n", "'async with' outside async function"},
		{"def f():\n    async for x in y:\n        pass\n", "'async for' outside async function"},
		{"def f():\n    async with x:\n        pass\n", "'async with' outside async function"},
		{"async def f():\n    yield from x\n", "'yield from' inside async function"},
		{"async def f():\n    yield 1\n    return 2\n", "'return' with value in async generator"},
		{"def f():\n    return [x async for x in y]\n", "asynchronous comprehension outside of an asynchronous function"},
	}
	for _, tc := range tests {
		asyncCompileError(t, tc.src, tc.want)
	}
	if _, err := Compile("async def f():\n    return 2\n", "<string>", pytypes.ExecMode, 0, true); err != nil {
		t.Errorf("valid async def failed to compile: %v", err)
	}
	if _, err := Compile("def f():\n    return (x async for x in y)\n", "<string>", pytypes.ExecMode, 0, true); err != nil {
		t.Errorf("valid async genexpr in sync def failed to compile: %v", err)
	}
}
