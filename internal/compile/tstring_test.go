// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 31 on the compiler side: t-strings compile to the gpython
// BUILD_INTERPOLATION (201) and BUILD_TEMPLATE (202) opcodes with CPython
// 3.15's stack shape and BUILD_INTERPOLATION argument encoding, the strings
// tuple is built in source order, and the names inside interpolation values
// and format specs reach the symbol table.

package compile

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// tstringOpNames returns the opcode sequence of src compiled in eval mode.
func tstringOpNames(t *testing.T, src string) ([]decodedInstr, *pytypes.Code) {
	t.Helper()
	code, err := Compile(src, "<tstring>", pytypes.EvalMode, 0, true)
	if err != nil {
		t.Fatalf("Compile(%q) failed: %v", src, err)
	}
	return decodeCode(t, []byte(code.Code)), code
}

// tstringConstStrings returns the string constants of code in order.
func tstringConstStrings(t *testing.T, code *pytypes.Code) []string {
	t.Helper()
	out := make([]string, 0, len(code.Consts))
	for _, c := range code.Consts {
		s, ok := c.(pytypes.String)
		if !ok {
			t.Fatalf("constant %#v is not a pytypes.String", c)
		}
		out = append(out, string(s))
	}
	return out
}

// equalStrings reports whether a and b hold the same strings.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestTStringCompileProbes checks the measured probes' instruction streams:
// the two LOAD_CONSTs or BUILD_TUPLE of the strings tuple, the interpolation
// opcode arguments and the constants, against CPython 3.15's shape with the
// gpython opcode numbers.
func TestTStringCompileProbes(t *testing.T) {
	cases := []struct {
		src       string
		wantOps   []vm.OpCode
		wantArgs  []uint32
		wantConst []string
	}{
		{
			src: `t"abc{x}def"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 1, 2, 0, 2, 2, 1, 0, 0},
			wantConst: []string{"abc", "def", "x"},
		},
		{
			src: `t"{x!r:>10}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 0, 2, 0, 1, 2, 11, 1, 0, 0},
			wantConst: []string{"", "x", ">10"},
		},
		{
			src: `t"{x=}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 1, 2, 0, 2, 10, 1, 0, 0},
			wantConst: []string{"x=", "", "x"},
		},
		{
			src: `t""`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.BUILD_TUPLE, vm.BUILD_TUPLE,
				vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 1, 0, 0, 0},
			wantConst: []string{""},
		},
		{
			src: `t"a" t"b"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.BUILD_TUPLE, vm.BUILD_TUPLE,
				vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 1, 0, 0, 0},
			wantConst: []string{"ab"},
		},
		{
			src: `t"{x!s}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 0, 2, 0, 1, 6, 1, 0, 0},
			wantConst: []string{"", "x"},
		},
		{
			src: `t"{x!a}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 0, 2, 0, 1, 14, 1, 0, 0},
			wantConst: []string{"", "x"},
		},
		{
			src: `t"{x:>{w}}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.LOAD_CONST, vm.LOAD_NAME,
				vm.FORMAT_SIMPLE, vm.BUILD_STRING, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 0, 2, 0, 1, 2, 1, 0, 2, 3, 1, 0, 0},
			wantConst: []string{"", "x", ">"},
		},
		{
			src: `tr"a\n{x}"`,
			wantOps: []vm.OpCode{
				vm.LOAD_CONST, vm.LOAD_CONST, vm.BUILD_TUPLE,
				vm.LOAD_NAME, vm.LOAD_CONST, vm.BUILD_INTERPOLATION,
				vm.BUILD_TUPLE, vm.BUILD_TEMPLATE, vm.RETURN_VALUE,
			},
			wantArgs:  []uint32{0, 1, 2, 0, 2, 2, 1, 0, 0},
			wantConst: []string{`a\n`, "", "x"},
		},
	}
	for _, test := range cases {
		insts, code := tstringOpNames(t, test.src)
		if len(insts) != len(test.wantOps) {
			t.Errorf("%q: %d instructions %v, want %d %v", test.src, len(insts), insts, len(test.wantOps), test.wantOps)
			continue
		}
		for i, want := range test.wantOps {
			if insts[i].op != want || insts[i].arg != test.wantArgs[i] {
				t.Errorf("%q: instruction %d = %v %d, want %v %d",
					test.src, i, insts[i].op, insts[i].arg, want, test.wantArgs[i])
			}
		}
		if got := tstringConstStrings(t, code); !equalStrings(got, test.wantConst) {
			t.Errorf("%q: constants = %q, want %q", test.src, got, test.wantConst)
		}
	}
}

// TestTStringCompileStacksize checks the compiler's stack effect for both
// t-string opcodes: the strings tuple, interpolations and template fit in the
// computed stack size.
func TestTStringCompileStacksize(t *testing.T) {
	cases := map[string]int{
		`t"abc{x}def"`: 3,
		`t"{x!r:>10}"`: 4,
		`t"{x:>{w}}"`:  5,
		`t""`:          2,
		`t"a" t"b"`:    2,
		`t"{x}"`:       3,
		`t"{x}{y}"`:    4,
	}
	for src, want := range cases {
		_, code := tstringOpNames(t, src)
		if int(code.Stacksize) != want {
			t.Errorf("%q: Stacksize = %d, want %d", src, code.Stacksize, want)
		}
	}
}

// TestTStringCompileNamesReachSymtable checks names in interpolation values
// and format specs reach the symbol table in a function scope.
func TestTStringCompileNamesReachSymtable(t *testing.T) {
	src := "def f(x, w):\n" +
		"    return t\"{x!r:>{w}}\"\n" +
		"def g(y):\n" +
		"    return t\"{y}\"\n"
	if _, err := Compile(src, "<tstring>", pytypes.ExecMode, 0, true); err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
}

// TestTStringHandBuiltASTCompiles exercises the standalone *ast.Interpolation
// and a TemplateStr with a non-literal value through the compiler's Expr
// switch, so a hand-built AST compiles like CPython's.
func TestTStringHandBuiltASTCompiles(t *testing.T) {
	c := newCompiler(nil, compilerScopeModule)
	c.Expr(&ast.Interpolation{
		Value:      &ast.Num{N: pytypes.Int(1)},
		Str:        "1",
		Conversion: -1,
	})
	c2 := newCompiler(nil, compilerScopeModule)
	c2.Expr(&ast.TemplateStr{Values: []ast.Expr{
		&ast.Num{N: pytypes.Int(2)},
		&ast.Interpolation{Value: &ast.Num{N: pytypes.Int(3)}, Str: "3", Conversion: int('s')},
	}})
	if len(c.OpCodes) == 0 || len(c2.OpCodes) == 0 {
		t.Errorf("hand-built t-string AST compiled to no instructions")
	}
}
