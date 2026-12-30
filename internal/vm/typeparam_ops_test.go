// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 28 PEP 695 opcode handlers in isolation: their stack
// effects, underflow and bad-operand SystemErrors, the module taken from the
// frame globals for MAKE_TYPE_ALIAS, the TypeVar kind argument, the
// __classdict__ lookup fallback of LOAD_FROM_DICT_OR_GLOBALS and the starred
// alias wrapper of UNPACKED_ALIAS.

package vm

import (
	"testing"

	"github.com/go-python/gpython/internal/py"
)

// newTypeParamTestVm returns a Vm with a frame whose code has the given
// co_names and whose globals/builtins are the given dicts.
func newTypeParamTestVm(names []string, globalsObj, builtinsObj any) *Vm {
	globals := py.NewStringDict()
	if g, ok := globalsObj.(py.StringDict); ok && !g.IsZero() {
		globals = g
	}
	builtins := py.NewStringDict()
	if b, ok := builtinsObj.(py.StringDict); ok && !b.IsZero() {
		builtins = b
	}
	code := &py.Code{Names: names}
	frame := &py.Frame{
		Code:     code,
		Globals:  globals,
		Locals:   py.NewStringDict(),
		Builtins: builtins,
		Stack:    make([]py.Object, 0, 8),
	}
	return &Vm{frame: frame}
}

// TestLoadLocalsOpcode checks LOAD_LOCALS pushes the frame's Locals mapping
// and reports SystemError outside a frame.
func TestLoadLocalsOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_LOAD_LOCALS(&Vm{}, 0)); !ok {
		t.Error("LOAD_LOCALS without a frame did not return SystemError")
	}
	vm := newTypeParamTestVm(nil, py.NewStringDict(), py.NewStringDict())
	vm.frame.Locals.Set("a", py.Int(1))
	if err := do_LOAD_LOCALS(vm, 0); err != nil {
		t.Fatalf("LOAD_LOCALS failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 {
		t.Fatalf("stack len = %d, want 1", len(vm.frame.Stack))
	}
	if got, ok := vm.frame.Stack[0].(py.StringDict); !ok {
		t.Errorf("pushed locals = %#v, want dict with a=1", vm.frame.Stack[0])
	} else if v, found := got.Get("a"); !found || v != py.Int(1) {
		t.Errorf("pushed locals = %#v, want dict with a=1", got)
	}
}

// TestLoadFromDictOrGlobalsOpcode checks mapping lookup, globals fallback,
// builtins fallback, NameError and the SystemError cases.
func TestLoadFromDictOrGlobalsOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_LOAD_FROM_DICT_OR_GLOBALS(newTypeParamTestVm([]string{"x"}, nil, nil), 0)); !ok {
		t.Error("LOAD_FROM_DICT_OR_GLOBALS underflow did not return SystemError")
	}
	globals := py.NewStringDictFromItems(py.DictItem{Key: "g", Value: py.String("global")})
	builtins := py.NewStringDictFromItems(py.DictItem{Key: "b", Value: py.String("builtin")})

	// Hit in the mapping wins over globals.
	vm := newTypeParamTestVm([]string{"g"}, globals, builtins)
	mapping := py.NewStringDictFromItems(py.DictItem{Key: "g", Value: py.String("class")})
	vm.PUSH(mapping)
	if err := do_LOAD_FROM_DICT_OR_GLOBALS(vm, 0); err != nil {
		t.Fatalf("dict hit failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != py.String("class") {
		t.Errorf("dict hit stack = %#v, want [class]", vm.frame.Stack)
	}
	// Miss in the mapping falls back to globals.
	vm = newTypeParamTestVm([]string{"g"}, globals, builtins)
	vm.PUSH(py.NewStringDict())
	if err := do_LOAD_FROM_DICT_OR_GLOBALS(vm, 0); err != nil {
		t.Fatalf("globals fallback failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != py.String("global") {
		t.Errorf("globals fallback stack = %#v", vm.frame.Stack)
	}
	// Then builtins.
	vm = newTypeParamTestVm([]string{"b"}, globals, builtins)
	vm.PUSH(py.NewStringDict())
	if err := do_LOAD_FROM_DICT_OR_GLOBALS(vm, 0); err != nil {
		t.Fatalf("builtins fallback failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != py.String("builtin") {
		t.Errorf("builtins fallback stack = %#v", vm.frame.Stack)
	}
	// Missing everywhere is NameError with CPython's message.
	vm = newTypeParamTestVm([]string{"missing"}, globals, builtins)
	vm.PUSH(py.NewStringDict())
	err := do_LOAD_FROM_DICT_OR_GLOBALS(vm, 0)
	if !py.IsException(py.NameError, err) {
		t.Errorf("missing name error = %v, want NameError", err)
	}
	// A non-dict mapping is consulted through __getitem__: a list raises
	// TypeError, not KeyError, so the handler returns it.
	vm = newTypeParamTestVm([]string{"x"}, globals, builtins)
	vm.PUSH(py.NewList())
	if err := do_LOAD_FROM_DICT_OR_GLOBALS(vm, 0); !py.IsException(py.TypeError, err) {
		t.Errorf("list mapping error = %v, want TypeError", err)
	}
}

// TestBuildTypeParamOpcode checks BUILD_TYPE_PARAM builds each kind, maps
// None bound/default to absent and reports SystemError on bad operands.
func TestBuildTypeParamOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_BUILD_TYPE_PARAM(newTypeParamTestVm(nil, nil, nil), 0)); !ok {
		t.Error("BUILD_TYPE_PARAM underflow did not return SystemError")
	}
	for _, tc := range []struct {
		kind int
		want *py.Type
	}{
		{py.TypeParamKindTypeVar, py.TypeVarType},
		{py.TypeParamKindTypeVarTuple, py.TypeVarTupleType},
		{py.TypeParamKindParamSpec, py.ParamSpecType},
	} {
		vm := newTypeParamTestVm(nil, nil, nil)
		vm.PUSH(py.String("T"))
		vm.PUSH(py.None)
		vm.PUSH(py.None)
		if err := do_BUILD_TYPE_PARAM(vm, int32(tc.kind)); err != nil {
			t.Fatalf("BUILD_TYPE_PARAM kind %d failed: %v", tc.kind, err)
		}
		if len(vm.frame.Stack) != 1 || vm.frame.Stack[0].Type() != tc.want {
			t.Errorf("kind %d stack = %#v, want one %v", tc.kind, vm.frame.Stack, tc.want)
		}
		if got, err := py.GetAttrString(vm.frame.Stack[0], "__name__"); err != nil || got != py.String("T") {
			t.Errorf("kind %d __name__ = %v, %v", tc.kind, got, err)
		}
		if got, err := py.GetAttrString(vm.frame.Stack[0], "__bound__"); err != nil || got != py.None {
			t.Errorf("kind %d __bound__ = %v, %v", tc.kind, got, err)
		}
	}
	// Bad kind.
	vm := newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.String("T"))
	vm.PUSH(py.None)
	vm.PUSH(py.None)
	if _, ok := systemErrorText(do_BUILD_TYPE_PARAM(vm, 99)); !ok {
		t.Error("bad kind did not return SystemError")
	}
	// Bad name.
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Int(1))
	vm.PUSH(py.None)
	vm.PUSH(py.None)
	if _, ok := systemErrorText(do_BUILD_TYPE_PARAM(vm, 0)); !ok {
		t.Error("non-string name did not return SystemError")
	}
}

// TestMakeTypeAliasOpcode checks MAKE_TYPE_ALIAS consumes the four stack
// values, takes __module__ from the frame globals when it is a string, and
// reports SystemError on underflow or wrong operand kinds.
func TestMakeTypeAliasOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_MAKE_TYPE_ALIAS(newTypeParamTestVm(nil, nil, nil), 0)); !ok {
		t.Error("MAKE_TYPE_ALIAS underflow did not return SystemError")
	}
	pushArgs := func(vm *Vm, qualname, name, params py.Object) {
		vm.PUSH(params)
		vm.PUSH(py.String("thunk"))
		vm.PUSH(name)
		vm.PUSH(qualname)
	}
	globals := py.NewStringDictFromItems(py.DictItem{Key: "__name__", Value: py.String("mymod")})
	vm := newTypeParamTestVm(nil, globals, py.NewStringDict())
	pushArgs(vm, py.String("q"), py.String("X"), py.Tuple{})
	if err := do_MAKE_TYPE_ALIAS(vm, 0); err != nil {
		t.Fatalf("MAKE_TYPE_ALIAS failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0].Type() != py.TypeAliasTypeType {
		t.Fatalf("stack = %#v, want one TypeAliasType", vm.frame.Stack)
	}
	alias := vm.frame.Stack[0]
	if got, _ := py.GetAttrString(alias, "__name__"); got != py.String("X") {
		t.Errorf("__name__ = %v", got)
	}
	if got, _ := py.GetAttrString(alias, "__qualname__"); got != py.String("q") {
		t.Errorf("__qualname__ = %v", got)
	}
	if got, _ := py.GetAttrString(alias, "__module__"); got != py.String("mymod") {
		t.Errorf("__module__ = %v, want mymod", got)
	}
	// Without a string __name__, __module__ is None.
	vm = newTypeParamTestVm(nil, py.NewStringDict(), py.NewStringDict())
	pushArgs(vm, py.String("X"), py.String("X"), py.Tuple{})
	if err := do_MAKE_TYPE_ALIAS(vm, 0); err != nil {
		t.Fatalf("MAKE_TYPE_ALIAS without module failed: %v", err)
	}
	if got, _ := py.GetAttrString(vm.frame.Stack[0], "__module__"); got != py.None {
		t.Errorf("__module__ without __name__ = %v, want None", got)
	}
	// Wrong operand types.
	for _, tc := range []struct {
		name     string
		qualname py.Object
		nameObj  py.Object
		params   py.Object
	}{
		{"qualname", py.Int(1), py.String("X"), py.Tuple{}},
		{"name", py.String("X"), py.Int(1), py.Tuple{}},
		{"params", py.String("X"), py.String("X"), py.Int(1)},
	} {
		vm := newTypeParamTestVm(nil, py.NewStringDict(), py.NewStringDict())
		pushArgs(vm, tc.qualname, tc.nameObj, tc.params)
		if _, ok := systemErrorText(do_MAKE_TYPE_ALIAS(vm, 0)); !ok {
			t.Errorf("bad %s did not return SystemError", tc.name)
		}
	}
}

// TestSetFunctionTypeParamsOpcode checks SET_FUNCTION_TYPE_PARAMS sets the
// tuple on the function, leaves it on the stack, and rejects bad operands.
func TestSetFunctionTypeParamsOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_SET_FUNCTION_TYPE_PARAMS(newTypeParamTestVm(nil, nil, nil), 0)); !ok {
		t.Error("SET_FUNCTION_TYPE_PARAMS underflow did not return SystemError")
	}
	vm := newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Int(1))
	vm.PUSH(py.String("not a function"))
	if _, ok := systemErrorText(do_SET_FUNCTION_TYPE_PARAMS(vm, 0)); !ok {
		t.Error("non-function did not return SystemError")
	}
	vm = newTypeParamTestVm(nil, nil, nil)
	fn := &py.Function{}
	params := py.Tuple{py.String("T")}
	vm.PUSH(params)
	vm.PUSH(fn)
	if err := do_SET_FUNCTION_TYPE_PARAMS(vm, 0); err != nil {
		t.Fatalf("SET_FUNCTION_TYPE_PARAMS failed: %v", err)
	}
	if len(vm.frame.Stack) != 1 || vm.frame.Stack[0] != py.Object(fn) {
		t.Errorf("stack = %#v, want [fn]", vm.frame.Stack)
	}
	if len(fn.TypeParams) != 1 || fn.TypeParams[0] != py.String("T") {
		t.Errorf("fn.TypeParams = %v, want (T,)", fn.TypeParams)
	}
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.Int(1))
	vm.PUSH(fn)
	if _, ok := systemErrorText(do_SET_FUNCTION_TYPE_PARAMS(vm, 0)); !ok {
		t.Error("non-tuple params did not return SystemError")
	}
}

// TestUnpackedAliasOpcode checks UNPACKED_ALIAS wraps a GenericAlias and
// leaves other values unchanged.
func TestUnpackedAliasOpcode(t *testing.T) {
	if _, ok := systemErrorText(do_UNPACKED_ALIAS(newTypeParamTestVm(nil, nil, nil), 0)); !ok {
		t.Error("UNPACKED_ALIAS underflow did not return SystemError")
	}
	vm := newTypeParamTestVm(nil, nil, nil)
	inner := py.NewGenericAlias(py.TupleType, py.Tuple{py.IntType, py.Ellipsis})
	vm.PUSH(inner)
	if err := do_UNPACKED_ALIAS(vm, 0); err != nil {
		t.Fatalf("UNPACKED_ALIAS failed: %v", err)
	}
	got, ok := vm.frame.Stack[0].(*py.GenericAlias)
	if !ok || !got.Unpacked {
		t.Errorf("UNPACKED_ALIAS result = %#v, want unpacked GenericAlias", vm.frame.Stack[0])
	}
	vm = newTypeParamTestVm(nil, nil, nil)
	vm.PUSH(py.IntType)
	if err := do_UNPACKED_ALIAS(vm, 0); err != nil {
		t.Fatalf("UNPACKED_ALIAS int failed: %v", err)
	}
	if vm.frame.Stack[0] != py.Object(py.IntType) {
		t.Errorf("UNPACKED_ALIAS int = %v, want int unchanged", vm.frame.Stack[0])
	}
}
