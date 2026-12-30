// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 20 compiler emission of f-strings: FORMAT_SIMPLE for a
// field without a spec, FORMAT_WITH_SPEC after the compiled spec, CONVERT_VALUE
// with CPython 3.15's 1/2/3 argument for !s/!r/!a, and BUILD_STRING only when
// there is more than one piece. Also checks that names inside fields and
// format specs reach the symbol table.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// fstringCountOp counts instructions with opcode op.
func fstringCountOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// fstringFindArg returns the argument of the first opcode op.
func fstringFindArg(insts []decodedInstr, op vm.OpCode) (uint32, bool) {
	for _, instr := range insts {
		if instr.op == op {
			return instr.arg, true
		}
	}
	return 0, false
}

// fstringIndexOp returns the index of the first opcode op, or -1.
func fstringIndexOp(insts []decodedInstr, op vm.OpCode) int {
	for i, instr := range insts {
		if instr.op == op {
			return i
		}
	}
	return -1
}

// fstringHasConst reports whether code has a constant equal to want.
func fstringHasConst(code *pytypes.Code, want string) bool {
	for _, c := range code.Consts {
		if s, ok := c.(pytypes.String); ok && string(s) == want {
			return true
		}
	}
	return false
}

// TestFStringCompilePlain checks a lone replacement field emits FORMAT_SIMPLE
// without BUILD_STRING, and a lone literal emits just its constant.
func TestFStringCompilePlain(t *testing.T) {
	code := compileImportCode(t, `f"{x}"`)
	insts := decodeCode(t, []byte(code.Code))
	if got := fstringCountOp(insts, vm.FORMAT_SIMPLE); got != 1 {
		t.Errorf(`f"{x}": FORMAT_SIMPLE count = %d, want 1`, got)
	}
	if got := fstringCountOp(insts, vm.FORMAT_WITH_SPEC); got != 0 {
		t.Errorf(`f"{x}": FORMAT_WITH_SPEC count = %d, want 0`, got)
	}
	if got := fstringCountOp(insts, vm.BUILD_STRING); got != 0 {
		t.Errorf(`f"{x}": BUILD_STRING count = %d, want 0`, got)
	}
	if got := fstringCountOp(insts, vm.CONVERT_VALUE); got != 0 {
		t.Errorf(`f"{x}": CONVERT_VALUE count = %d, want 0`, got)
	}

	lit := compileImportCode(t, `f"hello"`)
	litInsts := decodeCode(t, []byte(lit.Code))
	if got := fstringCountOp(litInsts, vm.FORMAT_SIMPLE); got != 0 {
		t.Errorf(`f"hello": FORMAT_SIMPLE count = %d, want 0`, got)
	}
	if !fstringHasConst(lit, "hello") {
		t.Errorf(`f"hello": constants %v lack "hello"`, lit.Consts)
	}

	empty := compileImportCode(t, `f""`)
	if !fstringHasConst(empty, "") {
		t.Errorf(`f"": constants %v lack ""`, empty.Consts)
	}
}

// TestFStringCompileConversions checks CONVERT_VALUE's argument for !s, !r
// and !a.
func TestFStringCompileConversions(t *testing.T) {
	tests := []struct {
		src  string
		want uint32
	}{
		{`f"{x!s}"`, 1},
		{`f"{x!r}"`, 2},
		{`f"{x!a}"`, 3},
	}
	for _, test := range tests {
		insts := decodeCode(t, []byte(compileImportCode(t, test.src).Code))
		arg, ok := fstringFindArg(insts, vm.CONVERT_VALUE)
		if !ok {
			t.Errorf("%s did not emit CONVERT_VALUE", test.src)
			continue
		}
		if arg != test.want {
			t.Errorf("%s CONVERT_VALUE arg = %d, want %d", test.src, arg, test.want)
		}
		if got := fstringCountOp(insts, vm.FORMAT_SIMPLE); got != 1 {
			t.Errorf("%s FORMAT_SIMPLE count = %d, want 1", test.src, got)
		}
	}
}

// TestFStringCompileFormatSpec checks the value -> conversion -> spec ->
// FORMAT_WITH_SPEC order and the nested format-spec compilation.
func TestFStringCompileFormatSpec(t *testing.T) {
	src := `f"{x!r:>10}"`
	code := compileImportCode(t, src)
	insts := decodeCode(t, []byte(code.Code))
	convIdx := fstringIndexOp(insts, vm.CONVERT_VALUE)
	specIdx := -1
	for i, instr := range insts {
		if instr.op == vm.LOAD_CONST && int(instr.arg) < len(code.Consts) {
			if s, ok := code.Consts[instr.arg].(pytypes.String); ok && string(s) == ">10" {
				specIdx = i
				break
			}
		}
	}
	formatIdx := fstringIndexOp(insts, vm.FORMAT_WITH_SPEC)
	if convIdx < 0 || specIdx < 0 || formatIdx < 0 {
		t.Fatalf("%s missing CONVERT_VALUE/spec/ FORMAT_WITH_SPEC: %+v", src, insts)
	}
	if !(convIdx < specIdx && specIdx < formatIdx) {
		t.Errorf("%s instruction order conv=%d spec=%d format=%d, want conv<spec<format",
			src, convIdx, specIdx, formatIdx)
	}
	if got := fstringCountOp(insts, vm.FORMAT_SIMPLE); got != 0 {
		t.Errorf("%s FORMAT_SIMPLE count = %d, want 0", src, got)
	}

	nested := compileImportCode(t, `f"{x!s:{w}.{p}f}"`)
	ninsts := decodeCode(t, []byte(nested.Code))
	if arg, ok := fstringFindArg(ninsts, vm.BUILD_STRING); !ok || arg != 4 {
		t.Errorf("nested spec BUILD_STRING = %d (present %v), want 4", arg, ok)
	}
	if got := fstringCountOp(ninsts, vm.FORMAT_SIMPLE); got != 2 {
		t.Errorf("nested spec FORMAT_SIMPLE count = %d, want 2", got)
	}
	if got := fstringCountOp(ninsts, vm.FORMAT_WITH_SPEC); got != 1 {
		t.Errorf("nested spec FORMAT_WITH_SPEC count = %d, want 1", got)
	}

	emptySpec := compileImportCode(t, `f"{x:}"`)
	einsts := decodeCode(t, []byte(emptySpec.Code))
	if got := fstringCountOp(einsts, vm.FORMAT_WITH_SPEC); got != 1 {
		t.Errorf(`f"{x:}": FORMAT_WITH_SPEC count = %d, want 1`, got)
	}
	if !fstringHasConst(emptySpec, "") {
		t.Errorf(`f"{x:}": constants %v lack empty spec ""`, emptySpec.Consts)
	}
}

// TestFStringCompileBuildString checks BUILD_STRING's argument and literal
// concatenation.
func TestFStringCompileBuildString(t *testing.T) {
	insts := decodeCode(t, []byte(compileImportCode(t, `f"a{x}b"`).Code))
	if arg, ok := fstringFindArg(insts, vm.BUILD_STRING); !ok || arg != 3 {
		t.Errorf(`f"a{x}b": BUILD_STRING = %d (present %v), want 3`, arg, ok)
	}
	two := decodeCode(t, []byte(compileImportCode(t, `f"{x}{y}"`).Code))
	if arg, ok := fstringFindArg(two, vm.BUILD_STRING); !ok || arg != 2 {
		t.Errorf(`f"{x}{y}": BUILD_STRING = %d (present %v), want 2`, arg, ok)
	}
	concat := compileImportCode(t, `f"a{x}" "b"`)
	cinsts := decodeCode(t, []byte(concat.Code))
	if arg, ok := fstringFindArg(cinsts, vm.BUILD_STRING); !ok || arg != 3 {
		t.Errorf(`f"a{x}" "b": BUILD_STRING = %d (present %v), want 3`, arg, ok)
	}
	for _, want := range []string{"a", "b"} {
		if !fstringHasConst(concat, want) {
			t.Errorf(`f"a{x}" "b": constants %v lack %q`, concat.Consts, want)
		}
	}
}

// TestFStringCompileDebug checks the debug '=' literal prefix and its default
// repr CONVERT_VALUE.
func TestFStringCompileDebug(t *testing.T) {
	code := compileImportCode(t, `f"{x=}"`)
	insts := decodeCode(t, []byte(code.Code))
	if !fstringHasConst(code, "x=") {
		t.Errorf(`f"{x=}": constants %v lack "x="`, code.Consts)
	}
	if arg, ok := fstringFindArg(insts, vm.CONVERT_VALUE); !ok || arg != 2 {
		t.Errorf(`f"{x=}": CONVERT_VALUE = %d (present %v), want 2`, arg, ok)
	}
	if arg, ok := fstringFindArg(insts, vm.BUILD_STRING); !ok || arg != 2 {
		t.Errorf(`f"{x=}": BUILD_STRING = %d (present %v), want 2`, arg, ok)
	}
	withSpec := decodeCode(t, []byte(compileImportCode(t, `f"{x=:>10}"`).Code))
	if got := fstringCountOp(withSpec, vm.CONVERT_VALUE); got != 0 {
		t.Errorf(`f"{x=:>10}": CONVERT_VALUE count = %d, want 0`, got)
	}
}

// TestFStringCompileNamesReachSymtable checks that names inside fields and
// format specs are seen by symtable, because compiling a function that uses a
// parameter inside an f-string requires the parameter scope to be known.
func TestFStringCompileNamesReachSymtable(t *testing.T) {
	src := "def f(x, w):\n    return f'{x!r:{w}}'\n"
	if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
		t.Fatalf("Compile(%q) failed: %v", src, err)
	}
}
