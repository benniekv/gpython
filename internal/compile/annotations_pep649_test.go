// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 30 compiler changes: the generated __annotate__ code
// objects for module, class and function annotations, the format check
// (format > 2 raises NotImplementedError), the dict-building opcode shape,
// SET_FUNCTION_ATTRIBUTE 16, the module __conditional_annotations__ set and
// class hidden conditional cell, classdict scopes, and the PEP 695 type
// parameter annotation scope reuse.
//
// Recorded deviations from CPython 3.15's bytecode:
//   - gpython's annotation function uses LOAD_GLOBAL NotImplementedError
//     instead of CPython's LOAD_COMMON_CONSTANT, and builds the dict with
//     BUILD_MAP 0 plus DUP_TOP/ROT_TWO/STORE_SUBSCR in gpython's
//     [value, dict, key] stack order instead of CPython's COPY 2 form;
//   - MAKE_FUNCTION/MAKE_CLOSURE still carry gpython's packed defaults,
//     kwdefaults and annotations bits; the annotation function is attached
//     with SET_FUNCTION_ATTRIBUTE 16, the one flag the phase needs;
//   - no opcode was added for phase 30 (the next free gpython opcode remains
//     201); gpython's pre-existing LOAD_FAST/LOAD_DEREF/LOAD_GLOBAL/
//     COMPARE_OP/RAISE_VARARGS/SET_ADD/BUILD_SET ops cover the shape.

package compile

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/symtable"
	"github.com/go-python/gpython/internal/vm"
)

// pep649CollectCodes returns every nested code object named name in code,
// depth first in constant order.
func pep649CollectCodes(code *pytypes.Code, name string) []*pytypes.Code {
	var out []*pytypes.Code
	var walk func(*pytypes.Code)
	walk = func(c *pytypes.Code) {
		for _, obj := range c.Consts {
			child, ok := obj.(*pytypes.Code)
			if !ok {
				continue
			}
			if child.Name == name {
				out = append(out, child)
			}
			walk(child)
		}
	}
	walk(code)
	return out
}

// pep649StringConsts returns the string constants of code in order.
func pep649StringConsts(code *pytypes.Code) []string {
	var out []string
	for _, c := range code.Consts {
		if s, ok := c.(pytypes.String); ok {
			out = append(out, string(s))
		}
	}
	return out
}

// pep649CountArg counts instructions op with the given argument.
func pep649CountArg(insts []decodedInstr, op vm.OpCode, arg uint32) int {
	n := 0
	for _, instr := range insts {
		if instr.op == op && instr.arg == arg {
			n++
		}
	}
	return n
}

// pep649HasNameArg reports whether an instruction op takes co_names[want].
func pep649HasNameArg(insts []decodedInstr, op vm.OpCode, code *pytypes.Code, want string) bool {
	for _, instr := range insts {
		if instr.op == op && int(instr.arg) < len(code.Names) && code.Names[instr.arg] == want {
			return true
		}
	}
	return false
}

// TestPEP649CompileModuleAnnotations checks a module's annotations compile
// into a generated __annotate__ function with the format check and guarded
// dict entries, while the module code creates __annotate__ and the
// __conditional_annotations__ set and records each annotation index.
func TestPEP649CompileModuleAnnotations(t *testing.T) {
	code := compileImportCode(t, "x: int = 1\ny: str\n")
	for _, want := range []string{"__annotate__", "__conditional_annotations__", "x"} {
		if !annotationHasName(code.Names, want) {
			t.Errorf("module names %v lack %q", code.Names, want)
		}
	}
	for _, forbidden := range []string{"int", "str", "__annotations__"} {
		if annotationHasName(code.Names, forbidden) {
			t.Errorf("module names %v unexpectedly contain %q", code.Names, forbidden)
		}
	}
	anns := pep649CollectCodes(code, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("module nested __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if ann.Argcount != 1 || ann.Posonlyargcount != 1 || ann.Kwonlyargcount != 0 {
		t.Errorf("annotate arg counts = argc %d posonly %d kwonly %d, want 1/1/0",
			ann.Argcount, ann.Posonlyargcount, ann.Kwonlyargcount)
	}
	if len(ann.Varnames) != 1 || ann.Varnames[0] != "format" {
		t.Errorf("annotate Varnames = %v, want [format]", ann.Varnames)
	}
	if got := pep649StringConsts(ann); len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Errorf("annotate string constants = %v, want [x y] in source order", got)
	}
	for _, name := range []string{"int", "str", "__conditional_annotations__", "NotImplementedError"} {
		if !annotationHasName(ann.Names, name) {
			t.Errorf("annotate names %v lack %q", ann.Names, name)
		}
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if len(ainsts) < 6 {
		t.Fatalf("annotate instructions = %+v, too short", ainsts)
	}
	// Prologue: LOAD_FAST format; LOAD_CONST 2; COMPARE_OP >;
	// POP_JUMP_IF_FALSE; LOAD_GLOBAL NotImplementedError; RAISE_VARARGS 1.
	wantPrologue := []vm.OpCode{vm.LOAD_FAST, vm.LOAD_CONST, vm.COMPARE_OP,
		vm.POP_JUMP_IF_FALSE, vm.LOAD_GLOBAL, vm.RAISE_VARARGS}
	for i, wantOp := range wantPrologue {
		if ainsts[i].op != wantOp {
			t.Errorf("annotate instruction[%d] = %v, want %v", i, ainsts[i].op, wantOp)
		}
	}
	if ainsts[0].arg != 0 || ainsts[1].arg != pep649ConstIndex(t, ann, pytypes.Int(2)) || int(ainsts[2].arg) != vm.PyCmp_GT {
		t.Errorf("annotate prologue args = %d %d %d, want format/2/GT", ainsts[0].arg, ainsts[1].arg, ainsts[2].arg)
	}
	if ainsts[5].arg != 1 {
		t.Errorf("annotate RAISE_VARARGS arg = %d, want 1", ainsts[5].arg)
	}
	if got := annotationCountOp(ainsts, vm.BUILD_MAP); got != 1 {
		t.Errorf("annotate BUILD_MAP count = %d, want 1", got)
	}
	if got := annotationCountOp(ainsts, vm.STORE_SUBSCR); got != 2 {
		t.Errorf("annotate STORE_SUBSCR count = %d, want 2", got)
	}
	if got := pep649CountArg(ainsts, vm.COMPARE_OP, vm.PyCmp_IN); got != 2 {
		t.Errorf("annotate COMPARE_OP IN count = %d, want 2 guarded entries", got)
	}
	if got := annotationCountOp(ainsts, vm.POP_JUMP_IF_FALSE); got != 3 {
		t.Errorf("annotate POP_JUMP_IF_FALSE count = %d, want 3 (format check + two guards)", got)
	}
	if got := pep649CountArg(ainsts, vm.LOAD_GLOBAL, uint32(pep649NameIndex(t, ann, "__conditional_annotations__"))); got != 2 {
		t.Errorf("annotate conditional set LOAD_GLOBAL count = %d, want 2", got)
	}
	if got := annotationCountOp(ainsts, vm.RETURN_VALUE); got != 1 {
		t.Errorf("annotate RETURN_VALUE count = %d, want 1", got)
	}

	insts := decodeCode(t, []byte(code.Code))
	if !pep649HasNameArg(insts, vm.STORE_NAME, code, "__annotate__") {
		t.Error("module code does not STORE_NAME __annotate__")
	}
	if !pep649HasNameArg(insts, vm.STORE_NAME, code, "__conditional_annotations__") {
		t.Error("module code does not STORE_NAME __conditional_annotations__")
	}
	if got := annotationCountOp(insts, vm.BUILD_SET); got != 1 {
		t.Errorf("module BUILD_SET count = %d, want 1", got)
	}
	if got := annotationCountOp(insts, vm.SET_ADD); got != 2 {
		t.Errorf("module SET_ADD count = %d, want 2 recorded annotation indexes", got)
	}
	if got := annotationCountOp(insts, vm.STORE_SUBSCR); got != 0 {
		t.Errorf("module STORE_SUBSCR count = %d, want 0 (annotations are lazy)", got)
	}
	if got := annotationCountOp(insts, vm.SET_FUNCTION_ATTRIBUTE); got != 0 {
		t.Errorf("module SET_FUNCTION_ATTRIBUTE count = %d, want 0", got)
	}
}

// TestPEP649CompileModuleNoAnnotations checks an unannotated module has no
// __annotate__ function or conditional-annotations set.
func TestPEP649CompileModuleNoAnnotations(t *testing.T) {
	code := compileImportCode(t, "x = 1\n")
	if got := pep649CollectCodes(code, "__annotate__"); len(got) != 0 {
		t.Errorf("unannotated module has %d __annotate__ code objects, want 0", len(got))
	}
	if annotationHasName(code.Names, "__annotate__") || annotationHasName(code.Names, "__conditional_annotations__") {
		t.Errorf("unannotated module names %v contain annotation setup names", code.Names)
	}
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.BUILD_SET); got != 0 {
		t.Errorf("unannotated module BUILD_SET count = %d, want 0", got)
	}
	// A non-simple target is not a stored annotation either.
	code = compileImportCode(t, "o.x: int = 1\n")
	if got := pep649CollectCodes(code, "__annotate__"); len(got) != 0 {
		t.Errorf("non-simple module annotation has %d __annotate__ code objects, want 0", len(got))
	}
}

// TestPEP649CompileModuleConditionalAnnotations checks module annotations are
// always tracked/guarded in source order even when the AnnAssign is inside an
// if statement, matching PEP 749 partial-module semantics.
func TestPEP649CompileModuleConditionalAnnotations(t *testing.T) {
	code := compileImportCode(t, "if False:\n    a: int\nb: str\n")
	anns := pep649CollectCodes(code, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("module __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if got := pep649StringConsts(ann); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("annotate keys = %v, want [a b]", got)
	}
	ainsts := decodeCode(t, []byte(ann.Code))
	if got := pep649CountArg(ainsts, vm.COMPARE_OP, vm.PyCmp_IN); got != 2 {
		t.Errorf("annotate IN guards = %d, want 2", got)
	}
	if got := annotationCountOp(ainsts, vm.STORE_SUBSCR); got != 2 {
		t.Errorf("annotate STORE_SUBSCR = %d, want 2", got)
	}
	insts := decodeCode(t, []byte(code.Code))
	if got := annotationCountOp(insts, vm.SET_ADD); got != 2 {
		t.Errorf("module SET_ADD = %d, want 2 (both indexes recorded)", got)
	}
}

// TestPEP649CompileFunctionAnnotations checks a function's annotations live
// in a sibling __annotate__ code object attached with
// SET_FUNCTION_ATTRIBUTE 16, while defaults and kwdefaults keep MAKE_FUNCTION's
// packed encoding and no annotation expression is evaluated in the module.
func TestPEP649CompileFunctionAnnotations(t *testing.T) {
	src := "def f(a: int, /, b: str = 'x', *args: float, c: bool, d=2, **kw: object) -> bool:\n    pass\n"
	code := compileImportCode(t, src)
	for _, name := range []string{"int", "str", "float", "bool", "object", "__annotations__"} {
		if annotationHasName(code.Names, name) {
			t.Errorf("module names %v unexpectedly contain annotation name %q", code.Names, name)
		}
	}
	anns := pep649CollectCodes(code, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("module __annotate__ code objects = %d, want 1", len(anns))
	}
	ann := anns[0]
	if ann.Argcount != 1 || ann.Posonlyargcount != 1 {
		t.Errorf("annotate arg counts = %d/%d, want 1/1", ann.Argcount, ann.Posonlyargcount)
	}
	if len(ann.Varnames) != 1 || ann.Varnames[0] != "format" {
		t.Errorf("annotate Varnames = %v, want [format]", ann.Varnames)
	}
	wantKeys := []string{"a", "b", "args", "c", "kw", "return"}
	gotKeys := pep649StringConsts(ann)
	if len(gotKeys) != len(wantKeys) {
		t.Fatalf("annotate string constants = %v, want %v", gotKeys, wantKeys)
	}
	for i := range wantKeys {
		if gotKeys[i] != wantKeys[i] {
			t.Errorf("annotate key[%d] = %q, want %q", i, gotKeys[i], wantKeys[i])
		}
	}
	for _, name := range []string{"int", "str", "float", "bool", "object"} {
		if !annotationHasName(ann.Names, name) {
			t.Errorf("annotate names %v lack %q", ann.Names, name)
		}
	}
	if got := annotationCountOp(decodeCode(t, []byte(ann.Code)), vm.STORE_SUBSCR); got != 6 {
		t.Errorf("annotate STORE_SUBSCR = %d, want 6", got)
	}

	insts := decodeCode(t, []byte(code.Code))
	if got := pep649CountArg(insts, vm.SET_FUNCTION_ATTRIBUTE, 16); got != 1 {
		t.Errorf("module SET_FUNCTION_ATTRIBUTE 16 count = %d, want 1", got)
	}
	// One MAKE_FUNCTION for the annotate closure (arg 0) and one for f with
	// posdefaults=1, kwdefaults=1 and no annotation count bits.
	posDefaultOne := 0
	for _, instr := range insts {
		if instr.op != vm.MAKE_FUNCTION && instr.op != vm.MAKE_CLOSURE {
			continue
		}
		if (instr.arg >> 16) != 0 {
			t.Errorf("MAKE_FUNCTION arg 0x%x has annotation bits set", instr.arg)
		}
		if instr.arg == 1+(1<<8) {
			posDefaultOne++
		}
	}
	if posDefaultOne != 1 {
		t.Errorf("MAKE_FUNCTION with posdefaults 1/kwdefaults 1 = %d, want 1", posDefaultOne)
	}
}

// TestPEP649CompileFunctionNoAnnotations checks a function with no
// annotations gets no __annotate__ code object and no
// SET_FUNCTION_ATTRIBUTE; a return-only annotation does get one.
func TestPEP649CompileFunctionNoAnnotations(t *testing.T) {
	code := compileImportCode(t, "def h(a, b=1):\n    pass\nl = lambda x: x\n")
	if got := pep649CollectCodes(code, "__annotate__"); len(got) != 0 {
		t.Errorf("unannotated defs/lambda have %d __annotate__ code objects, want 0", len(got))
	}
	if got := annotationCountOp(decodeCode(t, []byte(code.Code)), vm.SET_FUNCTION_ATTRIBUTE); got != 0 {
		t.Errorf("unannotated defs SET_FUNCTION_ATTRIBUTE = %d, want 0", got)
	}

	retCode := compileImportCode(t, "def r() -> int:\n    pass\n")
	anns := pep649CollectCodes(retCode, "__annotate__")
	if len(anns) != 1 {
		t.Fatalf("return-only function __annotate__ code objects = %d, want 1", len(anns))
	}
	if got := pep649StringConsts(anns[0]); len(got) != 1 || got[0] != "return" {
		t.Errorf("return-only annotate keys = %v, want [return]", got)
	}
	if got := pep649CountArg(decodeCode(t, []byte(retCode.Code)), vm.SET_FUNCTION_ATTRIBUTE, 16); got != 1 {
		t.Errorf("return-only SET_FUNCTION_ATTRIBUTE 16 = %d, want 1", got)
	}
}

// TestPEP649CompileDefensivePanics checks the compiler's internal-error panic
// paths in the annotation code: a conditional annotation without the hidden
// free variable, a simple AnnAssign whose target is not a Name, a simple
// AnnAssign missing from the block's annotation table, and a conditional
// class annotation without its hidden cellvar. These are invariants that
// valid source cannot violate; the test invokes the helpers directly to keep
// them exercised and documented. It also covers the branch where the extra
// conditional free variable is already listed in the annotation scope.
func TestPEP649CompileDefensivePanics(t *testing.T) {
	expectPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}

	// compileAnnotateScope with a conditional entry but no extra free variable.
	c := newCompiler(nil, compilerScopeModule)
	c.SymTable = &symtable.SymTable{Type: symtable.ModuleBlock, Symbols: symtable.Symbols{}}
	annSym := &symtable.SymTable{Type: symtable.AnnotationBlock, Name: "__annotate__", Symbols: symtable.Symbols{}}
	expectPanic("conditional annotation without free variable", func() {
		c.compileAnnotateScope(annSym, []annotationEntry{{key: "x", expr: &ast.Name{Id: "int", Ctx: ast.Load}, conditional: true}}, "__annotate__", "", false)
	})

	// The extra conditional free variable already present in sym freevars.
	c2 := newCompiler(nil, compilerScopeModule)
	c2.SymTable = &symtable.SymTable{Type: symtable.ModuleBlock, Symbols: symtable.Symbols{}}
	annSym2 := &symtable.SymTable{
		Type:    symtable.AnnotationBlock,
		Name:    "__annotate__",
		Symbols: symtable.Symbols{"__conditional_annotations__": {Scope: symtable.ScopeFree}},
	}
	got := c2.compileAnnotateScope(annSym2, nil, "__annotate__", "__conditional_annotations__", false)
	if len(got.Code.Freevars) != 1 || got.Code.Freevars[0] != "__conditional_annotations__" {
		t.Errorf("already-present extra freevar Freevars = %v, want [__conditional_annotations__]", got.Code.Freevars)
	}

	// annAssign: simple target that is not a Name.
	c3 := newCompiler(nil, compilerScopeModule)
	c3.SymTable = &symtable.SymTable{Type: symtable.ModuleBlock, Symbols: symtable.Symbols{}}
	badTarget := &ast.AnnAssign{
		Target:     &ast.Attribute{Attr: "x", Ctx: ast.Store},
		Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
		Simple:     1,
	}
	expectPanic("simple AnnAssign non-Name target", func() { c3.annAssign(badTarget) })

	// annAssign: simple module annotation absent from annotationIndex.
	c4 := newCompiler(nil, compilerScopeModule)
	c4.SymTable = &symtable.SymTable{Type: symtable.ModuleBlock, Symbols: symtable.Symbols{}}
	missing := &ast.AnnAssign{
		Target:     &ast.Name{Id: "x", Ctx: ast.Store},
		Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
		Simple:     1,
	}
	expectPanic("simple AnnAssign missing annotation index", func() { c4.annAssign(missing) })

	// annAssign: conditional class annotation without the hidden cellvar.
	c5 := newCompiler(nil, compilerScopeClass)
	c5.SymTable = &symtable.SymTable{Type: symtable.ClassBlock, Symbols: symtable.Symbols{}}
	cond := &ast.AnnAssign{
		Target:     &ast.Name{Id: "x", Ctx: ast.Store},
		Annotation: &ast.Name{Id: "int", Ctx: ast.Load},
		Simple:     1,
	}
	c5.annotationEntries = []annotationEntry{{key: "x", conditional: true, node: cond}}
	c5.annotationIndex = map[*ast.AnnAssign]int{cond: 0}
	expectPanic("conditional class annotation without cellvar", func() { c5.annAssign(cond) })
}

// pep649ConstIndex returns the index of obj in code.Consts using pytypes.Eq,
// failing the test when it is absent.
func pep649ConstIndex(t *testing.T, c *pytypes.Code, obj pytypes.Object) uint32 {
	t.Helper()
	for i, existing := range c.Consts {
		eq, err := pytypes.Eq(obj, existing)
		if err == nil && eq == pytypes.True {
			return uint32(i)
		}
	}
	t.Fatalf("constant %#v not found in code %q constants %v", obj, c.Name, c.Consts)
	return 0
}

// pep649NameIndex returns the index of name in code.Names, failing the test
// when it is absent.
func pep649NameIndex(t *testing.T, c *pytypes.Code, name string) int {
	t.Helper()
	for i, existing := range c.Names {
		if existing == name {
			return i
		}
	}
	t.Fatalf("name %q not found in code %q names %v", name, c.Name, c.Names)
	return -1
}
