// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 36 compiler changes: __firstlineno__ and
// __static_attributes__ class namespace stores, decorator first-line
// co_firstlineno, and static attribute collection scopes.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// classStaticAttributes finds the __static_attributes__ constant tuple stored
// by code, or nil when it has none.
func classStaticAttributes(code *pytypes.Code) pytypes.Tuple {
	for _, c := range code.Consts {
		if tuple, ok := c.(pytypes.Tuple); ok {
			return tuple
		}
	}
	return nil
}

// classStoreNameIndex returns the instruction index of the STORE_NAME for name
// in code, or -1.
func classStoreNameIndex(t *testing.T, code *pytypes.Code, name string) int {
	t.Helper()
	nameIdx := -1
	for i, n := range code.Names {
		if n == name {
			nameIdx = i
			break
		}
	}
	if nameIdx < 0 {
		return -1
	}
	for i, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op == vm.STORE_NAME && int(instr.arg) == nameIdx {
			return i
		}
	}
	return -1
}

// classStoreConstant returns the constant loaded immediately before the
// STORE_NAME of name in code, plus its instruction index, or ok false.
func classStoreConstant(t *testing.T, code *pytypes.Code, name string) (pytypes.Object, int, bool) {
	t.Helper()
	insts := decodeCode(t, []byte(code.Code))
	nameIdx := -1
	for i, n := range code.Names {
		if n == name {
			nameIdx = i
			break
		}
	}
	if nameIdx < 0 {
		return nil, -1, false
	}
	for i, instr := range insts {
		if instr.op != vm.STORE_NAME {
			continue
		}
		if int(instr.arg) != nameIdx || i == 0 {
			continue
		}
		prev := insts[i-1]
		if prev.op == vm.LOAD_CONST {
			if int(prev.arg) < len(code.Consts) {
				return code.Consts[prev.arg], i, true
			}
		}
	}
	return nil, -1, false
}

// TestCompileClassFirstlineno checks __firstlineno__ uses the class or first
// decorator line and is stored before the body.
func TestCompileClassFirstlineno(t *testing.T) {
	module := compileImportCode(t, "x = 1\n\nclass C:\n    pass\n")
	c := findCode(module, "C")
	if c == nil {
		t.Fatal("class C code not found")
	}
	if c.Firstlineno != 3 {
		t.Errorf("class C co_firstlineno = %d, want 3", c.Firstlineno)
	}
	constant, idx, ok := classStoreConstant(t, c, "__firstlineno__")
	if !ok {
		t.Fatal("class C does not store __firstlineno__")
	}
	if constant != pytypes.Int(3) {
		t.Errorf("class C __firstlineno__ constant = %#v, want 3", constant)
	}
	if int32(idx) >= int32(len(decodeCode(t, []byte(c.Code)))) {
		t.Errorf("__firstlineno__ store index %d out of range", idx)
	}

	decorated := compileImportCode(t, "@d1\n@d2\nclass D:\n    pass\n")
	d := findCode(decorated, "D")
	if d == nil {
		t.Fatal("decorated class D code not found")
	}
	if d.Firstlineno != 1 {
		t.Errorf("decorated D co_firstlineno = %d, want first decorator line 1", d.Firstlineno)
	}
	constant, _, ok = classStoreConstant(t, d, "__firstlineno__")
	if !ok || constant != pytypes.Int(1) {
		t.Errorf("decorated D __firstlineno__ = %#v (ok %v), want 1", constant, ok)
	}
}

// TestCompileClassStaticAttributes checks sorted, deduplicated collection from
// self attribute stores in methods, nested functions, async methods and
// properties, excluding augmented assignments, other receivers, nested
// classes and classmethods.
func TestCompileClassStaticAttributes(t *testing.T) {
	src := `
class C:
    def m(self):
        self.z = 1
        self.a = 2
        self.z = 3
        other.x = 4
        obj.self = 5
        self.arr[0] = 6
        del self.removed
        def inner():
            self.b = 7
        async def am(self):
            self.async_attr = 8
        @property
        def p(self):
            self.prop_attr = 9
            return 1
        @classmethod
        def cm(cls):
            cls.cls_attr = 10
    def aug(self):
        self.aug_attr += 1
    def free():
        pass
    class Nested:
        def n(self):
            self.nested_attr = 1
`
	module := compileImportCode(t, src)
	c := findCode(module, "C")
	if c == nil {
		t.Fatal("class C code not found")
	}
	got := classStaticAttributes(c)
	want := []string{"a", "async_attr", "b", "prop_attr", "z"}
	if len(got) != len(want) {
		t.Fatalf("class C __static_attributes__ = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != pytypes.String(want[i]) {
			t.Errorf("class C __static_attributes__[%d] = %v, want %q", i, got[i], want[i])
		}
	}
	if _, _, ok := classStoreConstant(t, c, "__static_attributes__"); !ok {
		t.Error("class C does not store __static_attributes__")
	}
	nested := findCode(module, "Nested")
	if nested == nil {
		t.Fatal("nested class code not found")
	}
	nestedGot := classStaticAttributes(nested)
	if len(nestedGot) != 1 || nestedGot[0] != pytypes.String("nested_attr") {
		t.Errorf("Nested __static_attributes__ = %v, want [nested_attr]", nestedGot)
	}

	empty := findCode(compileImportCode(t, "class Empty:\n    pass\n"), "Empty")
	if empty == nil {
		t.Fatal("Empty class code not found")
	}
	if _, _, ok := classStoreConstant(t, empty, "__static_attributes__"); !ok {
		t.Fatal("Empty does not store __static_attributes__")
	}
	tuple, _, _ := classStoreConstant(t, empty, "__static_attributes__")
	if gotEmpty, ok := tuple.(pytypes.Tuple); !ok || len(gotEmpty) != 0 {
		t.Errorf("Empty __static_attributes__ = %#v, want empty tuple", tuple)
	}
}

// TestCompileFunctionDecoratedFirstlineno checks function code objects use
// the first decorator line too, matching CPython's codegen_function.
func TestCompileFunctionDecoratedFirstlineno(t *testing.T) {
	module := compileImportCode(t, "def plain():\n    pass\n\n@d1\n@d2\ndef decorated():\n    pass\n\n@d1\nasync def afunc():\n    pass\n")
	want := map[string]int32{"plain": 1, "decorated": 4, "afunc": 9}
	for name, line := range want {
		code := findCode(module, name)
		if code == nil {
			t.Fatalf("function %s code not found", name)
		}
		if code.Firstlineno != line {
			t.Errorf("%s co_firstlineno = %d, want %d", name, code.Firstlineno, line)
		}
	}
}

// TestCompileLnotabFromBase checks LnotabFrom uses firstLine as the base and
// clamps values below 1 to 1 while keeping Lnotab identical to base line 1.
func TestCompileLnotabFromBase(t *testing.T) {
	instrs := Instructions{
		&Op{pos: pos{n: 1, p: 0, lineno: 10}},
		&Op{pos: pos{n: 1, p: 1, lineno: 12}},
	}
	base := instrs.LnotabFrom(10)
	if string(base) != string([]byte{1, 2}) {
		t.Errorf("LnotabFrom(10) deltas = %v, want [1 2] for line 12 at offset 1", base)
	}
	fromLow := instrs.LnotabFrom(0)
	if string(fromLow) != string(instrs.Lnotab()) {
		t.Errorf("LnotabFrom(0) = %v, want same as Lnotab() %v", fromLow, instrs.Lnotab())
	}
	if got := instrs.LnotabFrom(0); len(got) == 0 {
		t.Error("LnotabFrom(0) with lines above 1 produced no deltas")
	}
}

// TestCompileClassStaticAttributesOrder checks the store order: __firstlineno__
// before the body and __static_attributes__ after the body and after any
// __annotate_func__ store.
func TestCompileClassStaticAttributesOrder(t *testing.T) {
	module := compileImportCode(t, "class C:\n    a: int = 1\n    def m(self):\n        self.x = 2\n")
	c := findCode(module, "C")
	if c == nil {
		t.Fatal("class C code not found")
	}
	_, firstIdx, ok := classStoreConstant(t, c, "__firstlineno__")
	if !ok {
		t.Fatal("__firstlineno__ not stored")
	}
	_, staticIdx, ok := classStoreConstant(t, c, "__static_attributes__")
	if !ok {
		t.Fatal("__static_attributes__ not stored")
	}
	if firstIdx >= staticIdx {
		t.Errorf("__firstlineno__ store at %d must precede __static_attributes__ at %d", firstIdx, staticIdx)
	}
	if idx := classStoreNameIndex(t, c, "__annotate_func__"); idx < 0 {
		t.Error("__annotate_func__ not stored for annotated class")
	} else if idx <= firstIdx || idx >= staticIdx {
		t.Errorf("__annotate_func__ store at %d, want between __firstlineno__ %d and __static_attributes__ %d", idx, firstIdx, staticIdx)
	}
}
