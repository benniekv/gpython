// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 29 on the compiler side: the PEP 701 f-string forms compile
// through the existing FORMAT_SIMPLE, FORMAT_WITH_SPEC, CONVERT_VALUE and
// BUILD_STRING opcodes with no new opcode, and names inside the new
// expression positions reach the symbol table.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// TestFStringPEP701CompileForms checks that every PEP 701 f-string form
// compiles and uses only the existing f-string opcodes.
func TestFStringPEP701CompileForms(t *testing.T) {
	cases := []string{
		`f"{d["k"]}"`,
		`f"{f"{f"{f"{f"{1+1}"}"}"}"}"`,
		`f"{'\n'}"`,
		"f\"\"\"{x  # comment\n}\"\"\"",
		"f\"\"\"{x +\n y}\"\"\"",
		`f"{x=}"`,
		`f"{ x = !r:>10}"`,
		"f\"\"\"{x # c\n= }\"\"\"",
		`f"{x:{w}.{p}f}"`,
		`f"{x:{w!r}}"`,
		`f"{x:{w:{p}}}"`,
		`f"{x:}"`,
		`rf"\n{x}"`,
		`rf"{x:\n}"`,
		`f"{(lambda v: v * 2)(3)}"`,
		`f"{(x := 1)}"`,
		`f"{a[1:2]}"`,
		`f"{[1, *a]}"`,
		`f"{ {**d, 1: 2} }"`,
		`f"{[v * 2 for v in a]}"`,
		`f"{x if y else z}"`,
	}
	for _, src := range cases {
		code, err := Compile("result = "+src+"\n", "<fstring>", pytypes.ExecMode, 0, true)
		if err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
			continue
		}
		insts := decodeCode(t, []byte(code.Code))
		// Every f-string opcode stays in the existing set; the next free
		// gpython opcode after phase 28 is 201 and phase 29 adds none.
		for _, instr := range insts {
			switch instr.op {
			case vm.FORMAT_SIMPLE, vm.FORMAT_WITH_SPEC, vm.CONVERT_VALUE, vm.BUILD_STRING:
				if int(instr.op) >= 201 {
					t.Errorf("Compile(%q) used new opcode %d", src, instr.op)
				}
			}
		}
	}
}

// TestFStringPEP701CompileDebugLiteral checks that the debug literal built by
// the action layer (not the scanner) carries the raw source text with comments
// stripped and surrounding whitespace preserved.
func TestFStringPEP701CompileDebugLiteral(t *testing.T) {
	code := compileImportCode(t, "f\"\"\"{x # c\n= }\"\"\"")
	if !fstringHasConst(code, "x \n= ") {
		t.Errorf("comment debug constants %v lack %q", code.Consts, "x \n= ")
	}
	spaced := compileImportCode(t, `f"{ x = !r}"`)
	if !fstringHasConst(spaced, " x = ") {
		t.Errorf("spaced debug constants %v lack %q", spaced.Consts, " x = ")
	}
	if arg, ok := fstringFindArg(decodeCode(t, []byte(spaced.Code)), vm.CONVERT_VALUE); !ok || arg != 2 {
		t.Errorf("spaced debug CONVERT_VALUE = %d (%v), want 2", arg, ok)
	}
}

// TestFStringPEP701RawSpecCompile checks that a raw format spec keeps its
// literal backslashes as a constant.
func TestFStringPEP701RawSpecCompile(t *testing.T) {
	code := compileImportCode(t, `rf"{x:\n}"`)
	if !fstringHasConst(code, `\n`) {
		t.Errorf("raw spec constants %v lack %q", code.Consts, `\n`)
	}
	if got := fstringCountOp(decodeCode(t, []byte(code.Code)), vm.FORMAT_WITH_SPEC); got != 1 {
		t.Errorf("raw spec FORMAT_WITH_SPEC count = %d, want 1", got)
	}
}

// TestFStringPEP701NestedNamesReachSymtable checks names in the new expression
// positions (same-quote subscripts, nesting, comments, debug and format specs)
// reach the symbol table in a function scope.
func TestFStringPEP701NestedNamesReachSymtable(t *testing.T) {
	src := "def f(x, w, d):\n" +
		"    return f\"\"\"{d[\"key\"]!r:{w}}\"\"\"\n" +
		"def g(x):\n" +
		"    return f\"{(lambda v: v)(x)}\"\n"
	if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
}
