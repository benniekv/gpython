// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 24 compiler change: ast.TryStar emits the adapted
// PEP 654 handler loop (CHECK_EG_MATCH, COPY, SWAP, POP_JUMP_IF_NONE,
// PREP_RERAISE_STAR, RERAISE, POP_EXCEPT), wraps clause bodies in
// SETUP_FINALLY to collect raised exceptions into the result list, keeps the
// else clause at import mode 0, and rejects break/continue/return that would
// unwind out of an except* handler with CPython 3.15's SyntaxError.

package compile

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// tryStarCountOp counts instructions with opcode op.
func tryStarCountOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// tryStarHasOpArg reports whether insts contains opcode op with argument arg.
func tryStarHasOpArg(insts []decodedInstr, op vm.OpCode, arg uint32) bool {
	for _, instr := range insts {
		if instr.op == op && instr.arg == arg {
			return true
		}
	}
	return false
}

// TestTryStarBytecodeShape checks that a try/except* compiles the phase 24
// opcode shape and records its hidden reraise temporary in HiddenVarnames.
func TestTryStarBytecodeShape(t *testing.T) {
	code := compileImportCode(t,
		"try:\n    raise ValueError\nexcept* ValueError as e:\n    pass\n")
	insts := decodeCode(t, []byte(code.Code))

	for _, op := range []vm.OpCode{
		vm.SETUP_EXCEPT,
		vm.CHECK_EG_MATCH,
		vm.BUILD_LIST,
		vm.POP_JUMP_IF_NONE,
		vm.SETUP_FINALLY,
		vm.LIST_APPEND,
		vm.POP_EXCEPT,
		vm.PREP_RERAISE_STAR,
		vm.COPY,
		vm.POP_JUMP_IF_NOT_NONE,
		vm.RERAISE,
		vm.JUMP_FORWARD,
	} {
		if tryStarCountOp(insts, op) == 0 {
			t.Errorf("try/except* bytecode lacks %v", op)
		}
	}
	if !tryStarHasOpArg(insts, vm.COPY, 2) || !tryStarHasOpArg(insts, vm.COPY, 1) {
		t.Errorf("try/except* bytecode lacks COPY 2 / COPY 1")
	}
	if !tryStarHasOpArg(insts, vm.SWAP, 2) {
		t.Errorf("try/except* bytecode lacks SWAP 2 in the handler prologue")
	}
	if !tryStarHasOpArg(insts, vm.RERAISE, 0) {
		t.Errorf("try/except* bytecode lacks RERAISE 0")
	}
	if !tryStarHasOpArg(insts, vm.LIST_APPEND, 6) {
		t.Errorf("try/except* cleanup lacks LIST_APPEND 6")
	}
	foundHidden := false
	for name := range code.HiddenVarnames {
		if strings.Contains(name, "<eg>reraise") {
			foundHidden = true
			if tryStarHiddenIndex(code.Varnames, name) < 0 {
				t.Errorf("hidden var %q not in Varnames %v", name, code.Varnames)
			}
		}
	}
	if !foundHidden {
		t.Errorf("HiddenVarnames = %v, want an <eg>reraise entry", code.HiddenVarnames)
	}
}

// tryStarHiddenIndex returns the index of name in varnames or -1.
func tryStarHiddenIndex(varnames []string, name string) int {
	for i, n := range varnames {
		if n == name {
			return i
		}
	}
	return -1
}

// TestTryStarWithElseFinally checks that else and finally compile around the
// handler loop: the outer SETUP_FINALLY, the else at import mode 0 and the
// finalbody.
func TestTryStarWithElseFinally(t *testing.T) {
	code := compileImportCode(t,
		"try:\n    import a\nexcept* ValueError:\n    import b\nelse:\n    import c\nfinally:\n    import d\n")
	insts := decodeCode(t, []byte(code.Code))
	if tryStarCountOp(insts, vm.SETUP_FINALLY) < 2 {
		t.Errorf("SETUP_FINALLY count = %d, want at least 2 (handler cleanup + finally)",
			tryStarCountOp(insts, vm.SETUP_FINALLY))
	}
	if tryStarCountOp(insts, vm.SETUP_EXCEPT) != 1 {
		t.Errorf("SETUP_EXCEPT count = %d, want 1", tryStarCountOp(insts, vm.SETUP_EXCEPT))
	}
	imports := decodeImportNames(t, code)
	modes := make(map[string]uint32, len(imports))
	for _, imp := range imports {
		modes[imp.name] = imp.mode
	}
	// try body and except* body are in an exception handler (mode 2); else
	// is not (mode 0); finally's mode is inside try/finally (mode 2).
	if modes["a"] != vm.ImportModeForcedEager {
		t.Errorf("import a mode = %d, want forced eager 2", modes["a"])
	}
	if modes["b"] != vm.ImportModeForcedEager {
		t.Errorf("import b mode = %d, want forced eager 2", modes["b"])
	}
	if modes["c"] != vm.ImportModeEager {
		t.Errorf("import c (else) mode = %d, want eager 0", modes["c"])
	}
	if modes["d"] != vm.ImportModeForcedEager {
		t.Errorf("import d (finally) mode = %d, want forced eager 2", modes["d"])
	}
}

// tryStarCompileError checks that compiling src fails with a SyntaxError whose
// message is want.
func tryStarCompileError(t *testing.T, src, want string) {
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
	args := exc.Args.(pytypes.Tuple)
	msg, _ := args[0].(pytypes.String)
	if string(msg) != want {
		t.Errorf("Compile(%q) error = %q, want %q", src, string(msg), want)
	}
}

// TestTryStarUnwindSyntaxErrors checks CPython 3.15's forbidden break,
// continue and return inside an except* handler, while a loop and a nested
// function inside the handler are accepted.
func TestTryStarUnwindSyntaxErrors(t *testing.T) {
	const msg = "'break', 'continue' and 'return' cannot appear in an except* block"
	for _, src := range []string{
		"def f():\n    try:\n        pass\n    except* ValueError:\n        return 1\n",
		"def f():\n    while True:\n        try:\n            pass\n        except* ValueError:\n            break\n",
		"def f():\n    while True:\n        try:\n            pass\n        except* ValueError:\n            continue\n",
		"def f():\n    while True:\n        try:\n            pass\n        except* ValueError:\n            try:\n                break\n            finally:\n                pass\n",
	} {
		tryStarCompileError(t, src, msg)
	}
	for _, src := range []string{
		"def f():\n    try:\n        pass\n    except* ValueError:\n        for x in [1]:\n            break\n",
		"def f():\n    try:\n        pass\n    except* ValueError:\n        for x in [1]:\n            continue\n",
		"def f():\n    try:\n        pass\n    except* ValueError:\n        def g():\n            return 1\n",
	} {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}

// TestTryStarCompileNested checks that nested try/except* and a normal
// try/except next to one compile without stack-depth panics.
func TestTryStarCompileNested(t *testing.T) {
	for _, src := range []string{
		"def f():\n    try:\n        try:\n            raise ExceptionGroup('m', [ValueError(1)])\n        except* ValueError:\n            pass\n    except Exception:\n        pass\n",
		"def f():\n    try:\n        pass\n    except ValueError:\n        pass\n    try:\n        pass\n    except* TypeError:\n        pass\n",
		"try:\n    pass\nexcept* A:\n    pass\nexcept* B as e:\n    pass\n",
	} {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}
