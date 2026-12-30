// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests that the phase 27 PEP 585/604 expressions compile through the existing
// AST paths: Subscript (single dimensions, multi-dimension tuples and
// Ellipsis) emits BINARY_SUBSCR, and `int | str` emits BINARY_OR, both for
// value expressions and in module/class/function annotations. No compiler
// production change was needed for phase 27; these tests pin the emitted
// bytecode the VM executes.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/vm"
)

// TestGenericAliasUnionCompileValues checks value expressions using | and
// subscripting emit the arithmetic and subscript opcodes.
func TestGenericAliasUnionCompileValues(t *testing.T) {
	code := compileImportCode(t, "a = int | str\nb = list[int]\nc = dict[str, list[int]]\nd = tuple[int, ...]\ne = type[int]\n")
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.BINARY_OR); got != 1 {
		t.Errorf("BINARY_OR count = %d, want 1 for `int | str`", got)
	}
	if got := annotationCountOp(insts, vm.BINARY_SUBSCR); got != 5 {
		// list[int], dict[...], list[int] inside it, tuple[int, ...], type[int]
		t.Errorf("BINARY_SUBSCR count = %d, want 5", got)
	}
	for _, name := range []string{"int", "str", "list", "dict", "tuple", "type"} {
		if !annotationHasName(code.Names, name) {
			t.Errorf("code names %v lack %q", code.Names, name)
		}
	}
}

// TestGenericAliasUnionCompileModuleAnnotations checks module-level
// annotations evaluate both the union and generic alias expressions eagerly
// and store them in __annotations__.
func TestGenericAliasUnionCompileModuleAnnotations(t *testing.T) {
	code := compileImportCode(t, "x: int | str = 1\ny: list[int] = []\nz: dict[str, list[int]] = {}\n")
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.BINARY_OR); got != 1 {
		t.Errorf("BINARY_OR count = %d, want 1 for the annotation int | str", got)
	}
	if got := annotationCountOp(insts, vm.BINARY_SUBSCR); got != 3 {
		// y's list[int], z's dict subscript, and the nested list[int].
		t.Errorf("BINARY_SUBSCR count = %d, want 3 for the alias annotations", got)
	}
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 3 {
		t.Errorf("STORE_SUBSCR count = %d, want 3 annotation stores", got)
	}
	for _, key := range []string{"x", "y", "z"} {
		if !annotationHasStringConst(code, key) {
			t.Errorf("constants %v lack annotation key %q", code.Consts, key)
		}
	}
}

// TestGenericAliasUnionCompileFunctionAnnotations checks a function's
// parameter and return annotations are evaluated in the enclosing module code
// (gpython's phase 21 eager-annotation model).
func TestGenericAliasUnionCompileFunctionAnnotations(t *testing.T) {
	code := compileImportCode(t, "def f(x: int | str) -> list[int]:\n    return [1]\n")
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.BINARY_OR); got != 1 {
		t.Errorf("module BINARY_OR count = %d, want 1 for the x annotation", got)
	}
	if got := annotationCountOp(insts, vm.BINARY_SUBSCR); got != 1 {
		t.Errorf("module BINARY_SUBSCR count = %d, want 1 for the return annotation", got)
	}
}

// TestGenericAliasUnionCompileClassAnnotations checks a class-body annotation
// using a generic alias compiles in the class code object.
func TestGenericAliasUnionCompileClassAnnotations(t *testing.T) {
	module := compileImportCode(t, "class D:\n    x: list[int]\n")
	d := findCode(module, "D")
	if d == nil {
		t.Fatal("class code D not found")
	}
	insts := decodeCode(t, []byte(d.Code))
	if got := annotationCountOp(insts, vm.BINARY_SUBSCR); got != 1 {
		t.Errorf("class D BINARY_SUBSCR count = %d, want 1 for x: list[int]", got)
	}
	if got := annotationCountOp(insts, vm.BINARY_OR); got != 0 {
		t.Errorf("class D BINARY_OR count = %d, want 0", got)
	}
}
