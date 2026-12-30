// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 14 import bytecode emission: IMPORT_NAME carries CPython
// 3.15's packed (co_names index << 2) | mode argument, the compiler emits
// mode 0 at module scope and mode 2 inside a function, class, try block or
// `from a import *`, and IMPORT_FROM/IMPORT_STAR are emitted as specified.

package compile

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// decodedInstr is one decoded instruction from a code object.
type decodedInstr struct {
	op  vm.OpCode
	arg uint32
}

// decodeCode disassembles gpython bytecode into instructions. EXTENDED_ARG
// is folded into the following instruction's argument, as the VM does.
func decodeCode(t *testing.T, code []byte) []decodedInstr {
	t.Helper()
	var out []decodedInstr
	var ext uint32
	for i := 0; i < len(code); {
		op := vm.OpCode(code[i])
		i++
		var arg uint32
		if op.HAS_ARG() {
			if i+1 >= len(code) {
				t.Fatalf("truncated instruction %v at byte %d", op, i-1)
			}
			arg = uint32(code[i]) | uint32(code[i+1])<<8
			i += 2
			arg |= ext
			ext = 0
			if op == vm.EXTENDED_ARG {
				ext = arg << 16
				continue
			}
		}
		out = append(out, decodedInstr{op: op, arg: arg})
	}
	return out
}

// findCode returns the nested code object named name, or nil.
func findCode(code *pytypes.Code, name string) *pytypes.Code {
	for _, obj := range code.Consts {
		child, ok := obj.(*pytypes.Code)
		if !ok {
			continue
		}
		if child.Name == name {
			return child
		}
		if found := findCode(child, name); found != nil {
			return found
		}
	}
	return nil
}

// compileImportCode compiles src in exec mode and returns its module code.
func compileImportCode(t *testing.T, src string) *pytypes.Code {
	t.Helper()
	code, err := Compile(src, "<string>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile(%q) failed: %v", src, err)
	}
	return code
}

// importNameDecoded is one IMPORT_NAME instruction decoded through the
// VM's public argument helpers.
type importNameDecoded struct {
	name      string
	nameIndex int
	mode      uint32
	raw       uint32
}

// decodeImportNames returns every IMPORT_NAME instruction in code, decoded
// with vm.ImportNameIndex and vm.ImportNameMode.
func decodeImportNames(t *testing.T, code *pytypes.Code) []importNameDecoded {
	t.Helper()
	var out []importNameDecoded
	for _, instr := range decodeCode(t, []byte(code.Code)) {
		if instr.op != vm.IMPORT_NAME {
			continue
		}
		idx := int(vm.ImportNameIndex(int32(instr.arg)))
		if idx < 0 || idx >= len(code.Names) {
			t.Fatalf("IMPORT_NAME arg %d decodes to name index %d, out of range for %v",
				instr.arg, idx, code.Names)
		}
		out = append(out, importNameDecoded{
			name:      code.Names[idx],
			nameIndex: idx,
			mode:      vm.ImportNameMode(int32(instr.arg)),
			raw:       instr.arg,
		})
	}
	return out
}

// TestImportNameArgumentEncoding checks the packed name-index-plus-mode
// argument for the compiler's mode 0 and mode 2 rules.
func TestImportNameArgumentEncoding(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		codeName string // "" is the module code object
		want     []struct {
			module string
			mode   uint32
		}
	}{
		{
			name: "module scope",
			src:  "import a",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}},
		},
		{
			name: "module scope second alias",
			src:  "import a, b",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}, {"b", vm.ImportModeEager}},
		},
		{
			name: "dotted as import",
			src:  "import a.b as c",
			want: []struct {
				module string
				mode   uint32
			}{{"a.b", vm.ImportModeEager}},
		},
		{
			name:     "function scope",
			src:      "def f():\n    import a\n",
			codeName: "f",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name:     "class scope",
			src:      "class C:\n    import a\n",
			codeName: "C",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "try body",
			src:  "try:\n    import a\nexcept ImportError:\n    pass\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "except handler",
			src:  "try:\n    pass\nexcept ImportError:\n    import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "try else",
			src:  "try:\n    pass\nexcept ImportError:\n    pass\nelse:\n    import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}},
		},
		{
			name: "finally body",
			src:  "try:\n    pass\nfinally:\n    import a\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "from import module scope",
			src:  "from a import b",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeEager}},
		},
		{
			name: "from star forces eager",
			src:  "from a import *",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
		{
			name: "from import in try",
			src:  "try:\n    from a import b\nexcept ImportError:\n    pass\n",
			want: []struct {
				module string
				mode   uint32
			}{{"a", vm.ImportModeForcedEager}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			code := compileImportCode(t, test.src)
			if test.codeName != "" {
				code = findCode(code, test.codeName)
				if code == nil {
					t.Fatalf("code object %q not found", test.codeName)
				}
			}
			got := decodeImportNames(t, code)
			if len(got) != len(test.want) {
				t.Fatalf("got %d IMPORT_NAME instructions (%+v), want %d", len(got), got, len(test.want))
			}
			for i, want := range test.want {
				if got[i].name != want.module {
					t.Errorf("IMPORT_NAME[%d] name = %q, want %q", i, got[i].name, want.module)
				}
				if got[i].mode != want.mode {
					t.Errorf("IMPORT_NAME[%d] mode = %d, want %d", i, got[i].mode, want.mode)
				}
				wantRaw := vm.ImportNameArg(uint32(got[i].nameIndex), want.mode)
				if got[i].raw != wantRaw {
					t.Errorf("IMPORT_NAME[%d] raw arg = %d, want %d (index %d << 2 | mode %d)",
						i, got[i].raw, wantRaw, got[i].nameIndex, want.mode)
				}
			}
		})
	}
}

// TestImportEmittedBytecode checks the exact instruction sequences from the
// spec's "The emitted bytecode" section for import a, import a.b as c,
// from a import b and from a import *.
func TestImportEmittedBytecode(t *testing.T) {
	t.Run("import a", func(t *testing.T) {
		code := compileImportCode(t, "import a")
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 0}, // index 0 << 2 | mode 0
			{vm.STORE_NAME, 0},
			{vm.LOAD_CONST, 1},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})

	t.Run("import a.b as c", func(t *testing.T) {
		code := compileImportCode(t, "import a.b as c")
		if len(code.Names) != 3 || code.Names[0] != "a.b" || code.Names[1] != "b" || code.Names[2] != "c" {
			t.Fatalf("Names = %v, want [a.b b c]", code.Names)
		}
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 0},
			{vm.LOAD_ATTR, 1},
			{vm.STORE_NAME, 2},
			{vm.LOAD_CONST, 1},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})

	t.Run("from a import b", func(t *testing.T) {
		code := compileImportCode(t, "from a import b")
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 0},
			{vm.IMPORT_FROM, 1},
			{vm.STORE_NAME, 1},
			{vm.POP_TOP, 0},
			{vm.LOAD_CONST, 2},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})

	t.Run("from a import *", func(t *testing.T) {
		code := compileImportCode(t, "from a import *")
		want := []decodedInstr{
			{vm.LOAD_CONST, 0},
			{vm.LOAD_CONST, 1},
			{vm.IMPORT_NAME, 2}, // index 0 << 2 | mode 2 (star forces eager)
			{vm.IMPORT_STAR, 0},
			{vm.LOAD_CONST, 2},
			{vm.RETURN_VALUE, 0},
		}
		assertInstrs(t, decodeCode(t, []byte(code.Code)), want)
	})
}

// assertInstrs compares got and want op-by-op, checking arguments for
// instructions that take one.
func assertInstrs(t *testing.T, got, want []decodedInstr) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d instructions %+v, want %d %+v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i].op != want[i].op {
			t.Errorf("instr[%d] op = %v, want %v", i, got[i].op, want[i].op)
			continue
		}
		if want[i].op.HAS_ARG() && got[i].arg != want[i].arg {
			t.Errorf("instr[%d] %v arg = %d, want %d", i, got[i].op, got[i].arg, want[i].arg)
		}
	}
}
