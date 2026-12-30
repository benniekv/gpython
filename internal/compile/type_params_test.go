// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 28 compilation: the generated PEP 695 type parameter
// wrapper and annotation-thunk code objects, the BUILD_TYPE_PARAM,
// MAKE_TYPE_ALIAS, SET_FUNCTION_TYPE_PARAMS, LOAD_LOCALS and
// LOAD_FROM_DICT_OR_GLOBALS opcodes, the class namespace capture, and the
// compiler's default-order SyntaxError with CPython 3.15's message and
// position.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// typeParamCompileError compiles src and returns its SyntaxError message,
// line and 1-based offset, failing when Compile succeeds or raises another
// error type.
func typeParamCompileError(t *testing.T, src string) (string, int, int) {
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
		t.Fatalf("SyntaxError has no args: %#v", exc)
	}
	msg, _ := args[0].(pytypes.String)
	lineObj, _ := pytypes.GetAttrString(exc, "lineno")
	offObj, _ := pytypes.GetAttrString(exc, "offset")
	line, _ := lineObj.(pytypes.Int)
	off, _ := offObj.(pytypes.Int)
	return string(msg), int(line), int(off)
}

// TestTypeAliasCompileShape checks a plain `type` statement compiles the
// value expression into a zero-argument thunk wrapped by MAKE_TYPE_ALIAS, and
// a generic alias builds its type parameter in a wrapper scope.
func TestTypeAliasCompileShape(t *testing.T) {
	code := compileImportCode(t, "type X = int\n")
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.MAKE_TYPE_ALIAS); got != 1 {
		t.Errorf("MAKE_TYPE_ALIAS count = %d, want 1", got)
	}
	if !annotationHasStringConst(code, "X") {
		t.Errorf("module constants %v lack alias name X", code.Consts)
	}
	thunk := findCode(code, "X")
	if thunk == nil {
		t.Fatal("alias thunk code X not found")
	}
	if thunk.Argcount != 0 || len(thunk.Freevars) != 0 || len(thunk.Cellvars) != 0 {
		t.Errorf("alias thunk shape: argcount=%d free=%v cell=%v, want 0/empty/empty",
			thunk.Argcount, thunk.Freevars, thunk.Cellvars)
	}
	if !annotationHasName(thunk.Names, "int") {
		t.Errorf("alias thunk names %v lack int", thunk.Names)
	}

	code = compileImportCode(t, "type A[T] = list[T]\n")
	wrapper := findCode(code, "<generic parameters of A>")
	if wrapper == nil {
		t.Fatal("generic alias wrapper code not found")
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	if got := annotationCountOp(winsts, vm.BUILD_TYPE_PARAM); got != 1 {
		t.Errorf("wrapper BUILD_TYPE_PARAM count = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.MAKE_TYPE_ALIAS); got != 1 {
		t.Errorf("wrapper MAKE_TYPE_ALIAS count = %d, want 1", got)
	}
	// The wrapper keeps the type parameter tuple below the alias thunk and
	// also builds the thunk's closure tuple for the free T.
	if got := annotationCountOp(winsts, vm.BUILD_TUPLE); got != 2 {
		t.Errorf("wrapper BUILD_TUPLE count = %d, want 2", got)
	}
	aliasThunk := findCode(code, "A")
	if aliasThunk == nil {
		t.Fatal("generic alias thunk code A not found")
	}
	if got := aliasThunk.Freevars; len(got) != 1 || got[0] != "T" {
		t.Errorf("alias thunk freevars = %v, want [T]", got)
	}
	ainsts := decodeCode(t, []byte(aliasThunk.Code))
	if got := annotationCountOp(ainsts, vm.BINARY_SUBSCR); got != 1 {
		t.Errorf("alias thunk BINARY_SUBSCR count = %d, want 1", got)
	}
	if got := annotationCountOp(ainsts, vm.LOAD_DEREF); got != 1 {
		t.Errorf("alias thunk LOAD_DEREF count = %d, want 1 (T)", got)
	}
}

// TestGenericFunctionCompileShape checks the generic function wrapper builds
// the type parameter, evaluates annotations in the wrapper, sets
// __type_params__ and closes the body over T when the body uses it.
func TestGenericFunctionCompileShape(t *testing.T) {
	code := compileImportCode(t, "def f[T](x: T) -> T:\n    return x\n")
	wrapper := findCode(code, "<generic parameters of f>")
	if wrapper == nil {
		t.Fatal("generic function wrapper not found")
	}
	if wrapper.Argcount != 1 || len(wrapper.Varnames) < 1 || wrapper.Varnames[0] != ".defaults" {
		t.Errorf("wrapper argc/varnames = %d/%v, want 1/[.defaults ...]", wrapper.Argcount, wrapper.Varnames)
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	if got := annotationCountOp(winsts, vm.BUILD_TYPE_PARAM); got != 1 {
		t.Errorf("wrapper BUILD_TYPE_PARAM count = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.SET_FUNCTION_TYPE_PARAMS); got != 1 {
		t.Errorf("wrapper SET_FUNCTION_TYPE_PARAMS count = %d, want 1", got)
	}
	for _, instr := range winsts {
		if instr.op == vm.BUILD_TYPE_PARAM && instr.arg != uint32(pytypes.TypeParamKindTypeVar) {
			t.Errorf("BUILD_TYPE_PARAM kind = %d, want TypeVar %d", instr.arg, pytypes.TypeParamKindTypeVar)
		}
	}
	if got := annotationCountOp(winsts, vm.MAKE_FUNCTION); got != 1 {
		t.Errorf("wrapper MAKE_FUNCTION count = %d, want 1", got)
	}
	body := findCode(code, "f")
	if body == nil {
		t.Fatal("function body code f not found")
	}
	if body.Argcount != 1 || len(body.Varnames) != 1 || body.Varnames[0] != "x" {
		t.Errorf("body argc/varnames = %d/%v, want 1/[x]", body.Argcount, body.Varnames)
	}

	// A body that uses T closes over the type parameter cell.
	code = compileImportCode(t, "def g[T](x: T):\n    return T\n")
	wrapper = findCode(code, "<generic parameters of g>")
	if got := wrapper.Cellvars; len(got) != 1 || got[0] != "T" {
		t.Errorf("wrapper cellvars = %v, want [T]", got)
	}
	gbody := findCode(code, "g")
	if got := gbody.Freevars; len(got) != 1 || got[0] != "T" {
		t.Errorf("g freevars = %v, want [T]", got)
	}
}

// TestGenericFunctionDefaultsCompile checks positional defaults are passed to
// the wrapper in .defaults, keyword-only defaults in .kwdefaults, and the
// annotation expression is evaluated in the wrapper while the default remains
// in the enclosing scope.
func TestGenericFunctionDefaultsCompile(t *testing.T) {
	code := compileImportCode(t, "def f[T](x=1, *, z=2):\n    pass\n")
	wrapper := findCode(code, "<generic parameters of f>")
	if wrapper == nil {
		t.Fatal("generic function wrapper not found")
	}
	if got := wrapper.Argcount; got != 2 {
		t.Errorf("wrapper Argcount = %d, want 2", got)
	}
	if len(wrapper.Varnames) < 2 || wrapper.Varnames[0] != ".defaults" || wrapper.Varnames[1] != ".kwdefaults" {
		t.Errorf("wrapper Varnames = %v, want [.defaults .kwdefaults ...]", wrapper.Varnames)
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	if got := annotationCountOp(winsts, vm.BINARY_SUBSCR); got != 2 {
		t.Errorf("wrapper BINARY_SUBSCR count = %d, want 2 (one default each)", got)
	}
	// The enclosing module code builds the defaults tuple and kwargs dict and
	// calls the wrapper with two arguments.
	insts := decodeCode(t, []byte(code.Code))
	sawCallTwo := false
	for _, instr := range insts {
		if instr.op == vm.CALL_FUNCTION && instr.arg == 2 {
			sawCallTwo = true
		}
	}
	if !sawCallTwo {
		t.Error("module code has no CALL_FUNCTION 2 for the wrapper arguments")
	}
	if got := annotationCountOp(insts, vm.STORE_MAP); got != 1 {
		t.Errorf("module STORE_MAP count = %d, want 1 for the kwdefaults dict", got)
	}

	// Annotation in the wrapper, default in the module.
	code = compileImportCode(t, "G = 1\ndef f[T](x=G) -> T:\n    return x\n")
	wrapper = findCode(code, "<generic parameters of f>")
	if annotationHasName(wrapper.Names, "G") {
		t.Errorf("wrapper names %v contain G, want the default evaluated outside", wrapper.Names)
	}
	if !annotationHasName(code.Names, "G") {
		t.Errorf("module names %v lack G, want the default evaluated there", code.Names)
	}
}

// TestGenericClassCompileShape checks the generic class wrapper builds the
// type parameter tuple into .type_params, calls __build_class__, and the
// class body stores __type_params__ and __parameters__.
func TestGenericClassCompileShape(t *testing.T) {
	code := compileImportCode(t, "class C[T]:\n    pass\n")
	wrapper := findCode(code, "<generic parameters of C>")
	if wrapper == nil {
		t.Fatal("generic class wrapper not found")
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	if got := annotationCountOp(winsts, vm.BUILD_TYPE_PARAM); got != 1 {
		t.Errorf("wrapper BUILD_TYPE_PARAM count = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.LOAD_BUILD_CLASS); got != 1 {
		t.Errorf("wrapper LOAD_BUILD_CLASS count = %d, want 1", got)
	}
	if got := annotationCountOp(winsts, vm.MAKE_CLOSURE); got != 1 {
		t.Errorf("wrapper MAKE_CLOSURE count = %d, want 1 for the class body", got)
	}
	cls := findCode(code, "C")
	if cls == nil {
		t.Fatal("class body code C not found")
	}
	if !annotationHasName(cls.Names, "__type_params__") || !annotationHasName(cls.Names, "__parameters__") {
		t.Errorf("class body names %v lack __type_params__/__parameters__", cls.Names)
	}
	cinsts := decodeCode(t, []byte(cls.Code))
	if got := annotationCountOp(cinsts, vm.STORE_NAME); got < 4 {
		t.Errorf("class body STORE_NAME count = %d, want at least 4 (module, qualname, type params, parameters)", got)
	}

	// Generic base expression is evaluated in the wrapper scope with T.
	code = compileImportCode(t, "class C[T](list[T]):\n    pass\n")
	wrapper = findCode(code, "<generic parameters of C>")
	winsts = decodeCode(t, []byte(wrapper.Code))
	if got := annotationCountOp(winsts, vm.BINARY_SUBSCR); got != 1 {
		t.Errorf("wrapper BINARY_SUBSCR count = %d, want 1 for the base list[T]", got)
	}
	if !annotationHasName(wrapper.Names, "list") {
		t.Errorf("wrapper names %v lack list", wrapper.Names)
	}
}

// TestTypeParamsClassDictCompile checks a class with a PEP 695 annotation
// scope owns the hidden __classdict__ cell, initializes it from LOAD_LOCALS
// and the alias thunk resolves implicit globals through
// LOAD_FROM_DICT_OR_GLOBALS.
func TestTypeParamsClassDictCompile(t *testing.T) {
	code := compileImportCode(t, "class K:\n    A = 1\n    type Y = A\n")
	k := findCode(code, "K")
	if k == nil {
		t.Fatal("class code K not found")
	}
	if got := k.Cellvars; len(got) != 1 || got[0] != "__classdict__" {
		t.Errorf("class K cellvars = %v, want [__classdict__]", got)
	}
	kints := decodeCode(t, []byte(k.Code))
	if got := annotationCountOp(kints, vm.LOAD_LOCALS); got != 1 {
		t.Errorf("class K LOAD_LOCALS count = %d, want 1", got)
	}
	if got := annotationCountOp(kints, vm.STORE_DEREF); got != 1 {
		t.Errorf("class K STORE_DEREF count = %d, want 1", got)
	}
	y := findCode(code, "Y")
	if y == nil {
		t.Fatal("alias code Y not found")
	}
	if got := y.Freevars; len(got) != 1 || got[0] != "__classdict__" {
		t.Errorf("alias Y freevars = %v, want [__classdict__]", got)
	}
	yints := decodeCode(t, []byte(y.Code))
	if got := annotationCountOp(yints, vm.LOAD_FROM_DICT_OR_GLOBALS); got != 1 {
		t.Errorf("alias Y LOAD_FROM_DICT_OR_GLOBALS count = %d, want 1", got)
	}
	for _, instr := range yints {
		if instr.op == vm.LOAD_FROM_DICT_OR_GLOBALS {
			idx := int(instr.arg)
			if idx < 0 || idx >= len(y.Names) || y.Names[idx] != "A" {
				t.Errorf("LOAD_FROM_DICT_OR_GLOBALS arg = %d (names %v), want A", idx, y.Names)
			}
		}
	}
}

// TestTypeParamDefaultOrderCompileError checks the PEP 696 ordering rule is
// enforced by the compiler with CPython 3.15's message and 1-based offset.
func TestTypeParamDefaultOrderCompileError(t *testing.T) {
	tests := []struct {
		src  string
		want string
		off  int
	}{
		{"type X[T=int, U] = int", "non-default type parameter 'U' follows default type parameter", 15},
		{"def f[T=int, U](): pass", "non-default type parameter 'U' follows default type parameter", 14},
		{"class C[T=int, U]: pass", "non-default type parameter 'U' follows default type parameter", 16},
	}
	for _, tc := range tests {
		msg, line, off := typeParamCompileError(t, tc.src)
		if msg != tc.want {
			t.Errorf("Compile(%q) message = %q, want %q", tc.src, msg, tc.want)
		}
		if line != 1 || off != tc.off {
			t.Errorf("Compile(%q) position = %d:%d, want 1:%d", tc.src, line, off, tc.off)
		}
	}
	// A default followed by another default is valid, and a following
	// TypeVarTuple/ParamSpec with its own default is valid too.
	for _, src := range []string{
		"type X[T=int, U=str] = int",
		"type X[T=int, *Ts = *tuple[int, ...], **P = ...] = int",
		"type X[**P, *Ts] = int",
	} {
		if _, err := Compile(src, "<string>", pytypes.ExecMode, 0, true); err != nil {
			t.Errorf("Compile(%q) failed: %v", src, err)
		}
	}
}

// TestTypeParamsVariadicDefaultsCompile checks TypeVarTuple and ParamSpec
// defaults compile their thunks, with UNPACKED_ALIAS for the starred
// TypeVarTuple default, and that a TypeVar bound compiles a bound thunk.
func TestTypeParamsVariadicDefaultsCompile(t *testing.T) {
	code := compileImportCode(t, "type X[T: int = str, *Ts = *tuple[int, ...], **P = int] = int\n")
	wrapper := findCode(code, "<generic parameters of X>")
	if wrapper == nil {
		t.Fatal("generic alias wrapper not found")
	}
	winsts := decodeCode(t, []byte(wrapper.Code))
	kinds := []uint32{}
	for _, instr := range winsts {
		if instr.op == vm.BUILD_TYPE_PARAM {
			kinds = append(kinds, instr.arg)
		}
	}
	want := []uint32{
		uint32(pytypes.TypeParamKindTypeVar),
		uint32(pytypes.TypeParamKindTypeVarTuple),
		uint32(pytypes.TypeParamKindParamSpec),
	}
	if len(kinds) != len(want) {
		t.Fatalf("BUILD_TYPE_PARAM kinds = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("BUILD_TYPE_PARAM[%d] = %d, want %d", i, kinds[i], want[i])
		}
	}
	// The Ts default thunk is named Ts and contains UNPACKED_ALIAS.
	tsThunk := findCode(code, "Ts")
	if tsThunk == nil {
		t.Fatal("TypeVarTuple default thunk Ts not found")
	}
	tsInsts := decodeCode(t, []byte(tsThunk.Code))
	if got := annotationCountOp(tsInsts, vm.UNPACKED_ALIAS); got != 1 {
		t.Errorf("Ts default thunk UNPACKED_ALIAS count = %d, want 1", got)
	}
	// The T bound and default thunks are both named T (two distinct code
	// objects); the bound evaluates int and the default str.
	tCount := 0
	var visit func(*pytypes.Code)
	visit = func(c *pytypes.Code) {
		for _, obj := range c.Consts {
			if child, ok := obj.(*pytypes.Code); ok {
				if child.Name == "T" {
					tCount++
				}
				visit(child)
			}
		}
	}
	visit(code)
	if tCount != 2 {
		t.Errorf("T thunk code objects = %d, want 2 (bound and default)", tCount)
	}
}
