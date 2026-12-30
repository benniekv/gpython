// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 25 compiler support: match statements emit the
// MATCH_MAPPING/MATCH_SEQUENCE/MATCH_KEYS/MATCH_CLASS/GET_LEN opcodes, keep
// their temporaries in hidden fast locals, and reject the invalid pattern
// forms with CPython 3.15's SyntaxError texts.

package compile

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// matchCompileError asserts that compiling src fails with a SyntaxError whose
// message is want.
func matchCompileError(t *testing.T, src, want string) {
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

// matchCountOp counts instructions with opcode op.
func matchCountOp(insts []decodedInstr, op vm.OpCode) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op {
			n++
		}
	}
	return n
}

// matchHasOpArg reports whether insts contains opcode op with argument arg.
func matchHasOpArg(insts []decodedInstr, op vm.OpCode, arg uint32) bool {
	for _, instr := range insts {
		if instr.op == op && instr.arg == arg {
			return true
		}
	}
	return false
}

// TestMatchBytecodeShape checks that a match covering every pattern kind
// emits the phase 25 opcodes and records its temporaries in HiddenVarnames.
func TestMatchBytecodeShape(t *testing.T) {
	module := compileImportCode(t,
		"def f(s):\n"+
			"    match s:\n"+
			"        case [a, *b]:\n"+
			"            return a\n"+
			"        case {\"k\": v, **r}:\n"+
			"            return v\n"+
			"        case C(x, y=1):\n"+
			"            return x\n"+
			"        case 1 | 2:\n"+
			"            return 3\n"+
			"        case None:\n"+
			"            return 4\n")
	f := findCode(module, "f")
	if f == nil {
		t.Fatal("nested code f not found")
	}
	insts := decodeCode(t, []byte(f.Code))
	for _, op := range []vm.OpCode{
		vm.MATCH_SEQUENCE,
		vm.GET_LEN,
		vm.UNPACK_EX,
		vm.MATCH_MAPPING,
		vm.MATCH_KEYS,
		vm.DICT_UPDATE,
		vm.DELETE_SUBSCR,
		vm.MATCH_CLASS,
		vm.POP_JUMP_IF_NONE,
		vm.COMPARE_OP,
	} {
		if matchCountOp(insts, op) == 0 {
			t.Errorf("match bytecode lacks %v", op)
		}
	}
	if !matchHasOpArg(insts, vm.UNPACK_EX, 1) {
		t.Errorf("sequence [a, *b] lacks UNPACK_EX 1")
	}
	if !matchHasOpArg(insts, vm.MATCH_CLASS, 1) {
		t.Errorf("class pattern C(x, y=1) lacks MATCH_CLASS 1")
	}
	if matchHasOpArg(insts, vm.COMPARE_OP, uint32(vm.PyCmp_EQ)) == false {
		t.Errorf("match bytecode lacks COMPARE_OP EQ for value patterns")
	}
	if matchHasOpArg(insts, vm.COMPARE_OP, uint32(vm.PyCmp_IS)) == false {
		t.Errorf("match bytecode lacks COMPARE_OP IS for singleton patterns")
	}
	// Captures are real locals; every compiler temporary is hidden.
	for _, name := range []string{"a", "b", "v", "r", "x"} {
		if matchVarIndex(f.Varnames, name) < 0 {
			t.Errorf("Varnames = %v, want capture %s", f.Varnames, name)
		}
	}
	hiddenCount := 0
	for name := range f.HiddenVarnames {
		if strings.Contains(name, "<match>") {
			hiddenCount++
			if matchVarIndex(f.Varnames, name) < 0 {
				t.Errorf("hidden var %q missing from Varnames %v", name, f.Varnames)
			}
			for _, realName := range []string{"a", "b", "v", "r", "x"} {
				if name == realName {
					t.Errorf("capture %q was wrongly hidden", name)
				}
			}
		}
	}
	if hiddenCount == 0 {
		t.Errorf("HiddenVarnames = %v, want <match> entries", f.HiddenVarnames)
	}
}

// matchVarIndex returns the index of name in varnames or -1.
func matchVarIndex(varnames []string, name string) int {
	for i, n := range varnames {
		if n == name {
			return i
		}
	}
	return -1
}

// TestMatchModuleAndClassHiddenTemps checks that a module-level and
// class-body match keep their temporaries hidden and still bind the captures
// through the module/class namespace (their names are not fast locals).
func TestMatchModuleAndClassHiddenTemps(t *testing.T) {
	module := compileImportCode(t,
		"match [1, 2]:\n"+
			"    case [a, b]:\n"+
			"        pass\n"+
			"class C:\n"+
			"    match [3, 4]:\n"+
			"        case [c, d]:\n"+
			"            pass\n")
	if matchVarIndex(module.Varnames, "a") >= 0 || matchVarIndex(module.Varnames, "b") >= 0 {
		t.Errorf("module Varnames = %v, want captures a/b in the namespace, not fast locals", module.Varnames)
	}
	hidden := 0
	for name := range module.HiddenVarnames {
		if strings.Contains(name, "<match>") {
			hidden++
		}
	}
	if hidden == 0 {
		t.Errorf("module HiddenVarnames = %v, want <match> entries", module.HiddenVarnames)
	}
	cls := findCode(module, "C")
	if cls == nil {
		t.Fatal("class code C not found")
	}
	if matchVarIndex(cls.Varnames, "c") >= 0 || matchVarIndex(cls.Varnames, "d") >= 0 {
		t.Errorf("class Varnames = %v, want captures c/d in the class namespace", cls.Varnames)
	}
}

// TestMatchCompileErrors checks CPython 3.15's compile-time pattern
// SyntaxErrors: duplicate captures, star counts, or-pattern names, irrefutable
// patterns, duplicate mapping keys and duplicate class keyword attributes.
func TestMatchCompileErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"match x:\n    case [a, a]: pass\n", "multiple assignments to name 'a' in pattern"},
		{"match x:\n    case [a, *a]: pass\n", "multiple assignments to name 'a' in pattern"},
		{"match x:\n    case x as x: pass\n", "multiple assignments to name 'x' in pattern"},
		{"match x:\n    case {\"a\": a, **a}: pass\n", "multiple assignments to name 'a' in pattern"},
		{"match x:\n    case [a] | [b]: pass\n", "alternative patterns bind different names"},
		{"match x:\n    case ([a, b] | [a]): pass\n", "alternative patterns bind different names"},
		{"match x:\n    case [a] | [_]: pass\n", "alternative patterns bind different names"},
		{"match x:\n    case _:\n        pass\n    case 1:\n        pass\n", "wildcard makes remaining patterns unreachable"},
		{"match x:\n    case y:\n        pass\n    case 1:\n        pass\n", "name capture 'y' makes remaining patterns unreachable"},
		{"match x:\n    case x as y:\n        pass\n    case 1:\n        pass\n", "name capture 'x' makes remaining patterns unreachable"},
		{"match x:\n    case 1 | _:\n        pass\n    case 2:\n        pass\n", "wildcard makes remaining patterns unreachable"},
		{"match x:\n    case {'a': 1, 'a': 2}: pass\n", "mapping pattern checks duplicate key ('a')"},
		{"match x:\n    case {1: 1, True: 2}: pass\n", "mapping pattern checks duplicate key (True)"},
		{"match x:\n    case {1+2j: 1, 1+2j: 2}: pass\n", "mapping pattern checks duplicate key ((1+2j))"},
		{"match x:\n    case C(a=1, a=2): pass\n", "attribute name repeated in class pattern: a"},
		{"match x:\n    case [*a, *b]: pass\n", "multiple starred names in sequence pattern"},
	}
	for _, tc := range tests {
		matchCompileError(t, tc.src, tc.want)
	}
}

// TestMatchCompileAllowed checks forms that are valid: a guard makes an
// irrefutable pattern's following cases reachable, or patterns may bind the
// same names in a different order, mapping attribute keys are not duplicate
// checked, and duplicate class keyword names with different patterns still
// compile only when the names differ.
func TestMatchCompileAllowed(t *testing.T) {
	for _, src := range []string{
		"match x:\n    case _ if x:\n        pass\n    case 1:\n        pass\n",
		"match x:\n    case x if x:\n        pass\n    case 1:\n        pass\n",
		"match x:\n    case [a, b] | [b, a]:\n        pass\n",
		"match x:\n    case {a.b: 1, a.b: 2}:\n        pass\n",
		"match x:\n    case [*a]:\n        pass\n",
		"match x:\n    case {\"a\": x, **r} | {\"b\": x, **r}:\n        pass\n",
	} {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}

// TestMatchNestedCompile checks nested matches, matches inside functions with
// guards and walrus expressions, and matches in class/module scopes compile
// without stack-depth panics.
func TestMatchNestedCompile(t *testing.T) {
	sources := []string{
		"def f(s):\n    match s:\n        case [x, y] if (z := x + y):\n            match [z]:\n                case [q]:\n                    return q\n",
		"def f(s):\n    for v in s:\n        match v:\n            case 0:\n                continue\n            case 1:\n                break\n            case x:\n                return x\n",
		"class C:\n    match [1]:\n        case [a]:\n            def g():\n                return a\n",
		"match x, y:\n    case a, b:\n        pass\n",
		"match s:\n    case [*_]:\n        pass\n    case ():\n        pass\n    case {**r}:\n        pass\n    case C():\n        pass\n    case C(a=1):\n        pass\n    case [a, *b, c]:\n        pass\n    case x as y:\n        pass\n",
	}
	for _, src := range sources {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}

// TestMatchConstantKey checks the compile-time constant folding used by the
// duplicate mapping-key rule for every expression shape a literal_expr key
// can take.
func TestMatchConstantKey(t *testing.T) {
	pos := func(op ast.UnaryOpNumber, operand ast.Expr) ast.Expr {
		return &ast.UnaryOp{Op: op, Operand: operand}
	}
	bin := func(op ast.OperatorNumber, left, right ast.Expr) ast.Expr {
		return &ast.BinOp{Op: op, Left: left, Right: right}
	}
	num := func(n pytypes.Object) ast.Expr { return &ast.Num{N: n} }
	tests := []struct {
		name string
		expr ast.Expr
		want pytypes.Object
		ok   bool
	}{
		{"num", num(pytypes.Int(2)), pytypes.Int(2), true},
		{"str", &ast.Str{S: "s"}, pytypes.String("s"), true},
		{"bytes", &ast.Bytes{S: pytypes.Bytes("b")}, pytypes.Bytes("b"), true},
		{"none", &ast.NameConstant{Value: pytypes.None}, pytypes.None, true},
		{"true", &ast.NameConstant{Value: pytypes.True}, pytypes.True, true},
		{"pos_int", pos(ast.UAdd, num(pytypes.Int(2))), pytypes.Int(2), true},
		{"neg_int", pos(ast.USub, num(pytypes.Int(2))), pytypes.Int(-2), true},
		{"complex_add", bin(ast.Add, num(pytypes.Int(1)), num(pytypes.Complex(1i))), pytypes.Complex(1 + 1i), true},
		{"complex_sub", bin(ast.Sub, num(pytypes.Int(1)), num(pytypes.Complex(1i))), pytypes.Complex(1 - 1i), true},
		{"bad_unary", pos(ast.Invert, num(pytypes.Int(2))), nil, false},
		{"bad_unary_operand", pos(ast.UAdd, &ast.Name{Id: "x"}), nil, false},
		{"bad_unary_pos_type", pos(ast.UAdd, &ast.Str{S: "s"}), nil, false},
		{"bad_unary_neg_type", pos(ast.USub, &ast.Str{S: "s"}), nil, false},
		{"bad_bin", bin(ast.Mult, num(pytypes.Int(2)), num(pytypes.Int(3))), nil, false},
		{"bad_bin_left", bin(ast.Add, &ast.Name{Id: "x"}, num(pytypes.Int(3))), nil, false},
		{"bad_bin_right", bin(ast.Add, num(pytypes.Int(2)), &ast.Name{Id: "y"}), nil, false},
		{"bad_bin_add_type", bin(ast.Add, &ast.Str{S: "s"}, num(pytypes.Int(2))), nil, false},
		{"bad_bin_sub_type", bin(ast.Sub, &ast.Str{S: "s"}, num(pytypes.Int(2))), nil, false},
		{"nonconst_name", &ast.Name{Id: "x"}, nil, false},
		{"nonconst_attr", &ast.Attribute{Attr: "a"}, nil, false},
		{"nonconst_other", &ast.Ellipsis{}, nil, false},
	}
	for _, tc := range tests {
		got, ok := matchConstantKey(tc.expr)
		if ok != tc.ok {
			t.Errorf("%s: ok = %v, want %v", tc.name, ok, tc.ok)
			continue
		}
		if tc.ok {
			eq, err := pytypes.Eq(got, tc.want)
			if err != nil || eq != pytypes.True {
				t.Errorf("%s: got %#v, want %#v (eq=%v err=%v)", tc.name, got, tc.want, eq, err)
			}
		}
	}
}

// TestAddMatchCaptureDuplicate checks the defensive duplicate-capture check
// in addMatchCapture directly.
func TestAddMatchCaptureDuplicate(t *testing.T) {
	c := newCompiler(nil, compilerScopeModule)
	set := newMatchCaptureSet()
	c.addMatchCapture(set, "a", &ast.MatchAs{Name: "a"})
	defer func() {
		r := recover()
		if r == nil {
			t.Error("duplicate addMatchCapture did not panic")
			return
		}
		exc, ok := r.(*pytypes.Exception)
		if !ok || exc.Type() != pytypes.SyntaxError {
			t.Errorf("duplicate addMatchCapture panic = %#v, want SyntaxError", r)
		}
	}()
	c.addMatchCapture(set, "a", &ast.MatchAs{Name: "a"})
}

// TestCompileMatchStarPatternDirect checks compileMatchPattern's standalone
// MatchStar branch on a hand-built pattern, since a parser-produced star
// pattern only appears inside a sequence.
func TestCompileMatchStarPatternDirect(t *testing.T) {
	c := newCompiler(nil, compilerScopeModule)
	c.compileMatchPattern(&ast.MatchStar{PatternBase: ast.PatternBase{Pos: ast.Pos{Lineno: 1}}, Name: "s"}, "val", new(Label), map[string]string{"s": "cap"})
	insts := decodeCode(t, []byte(c.OpCodes.Assemble()))
	if matchCountOp(insts, vm.LOAD_FAST) != 1 || matchCountOp(insts, vm.STORE_FAST) != 1 {
		t.Errorf("hand-built MatchStar emitted LOAD_FAST=%d STORE_FAST=%d, want 1 each",
			matchCountOp(insts, vm.LOAD_FAST), matchCountOp(insts, vm.STORE_FAST))
	}
}
