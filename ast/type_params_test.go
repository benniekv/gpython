// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the PEP 695 AST nodes: TypeAlias, TypeVar, TypeVarTuple and
// ParamSpec with CPython 3.15's field names, the type_params field on
// functions and classes, their Dump rendering, Walk coverage and registered
// Python type objects.

package ast_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseTypeParamsModule parses src in exec mode and returns its module body.
func parseTypeParamsModule(t *testing.T, src string) []ast.Stmt {
	t.Helper()
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	mod, ok := parsed.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Module", src, parsed)
	}
	return mod.Body
}

// TestTypeAliasASTShape checks the `type X[T] = value` node fields, the
// Store-context Name target and the exact Dump rendering with the CPython
// field names name, type_params and value.
func TestTypeAliasASTShape(t *testing.T) {
	body := parseTypeParamsModule(t, "type X = int")
	if len(body) != 1 {
		t.Fatalf("body has %d statements, want 1", len(body))
	}
	alias, ok := body[0].(*ast.TypeAlias)
	if !ok {
		t.Fatalf("statement is %T, want *ast.TypeAlias", body[0])
	}
	if alias.Name == nil || alias.Name.Id != "X" || alias.Name.Ctx != ast.Store {
		t.Errorf("TypeAlias.Name = %#v, want Name(id='X', ctx=Store)", alias.Name)
	}
	if len(alias.TypeParams) != 0 {
		t.Errorf("TypeAlias.TypeParams = %v, want empty", alias.TypeParams)
	}
	if _, ok := alias.Value.(*ast.Name); !ok {
		t.Errorf("TypeAlias.Value = %T, want *ast.Name", alias.Value)
	}
	if alias.Type() != ast.TypeAliasType {
		t.Errorf("TypeAlias.Type() = %v, want TypeAliasType", alias.Type())
	}
	// The empty type_params field is omitted from Dump, matching CPython
	// 3.15's ast.dump with empty fields hidden.
	want := "TypeAlias(name=Name(id='X', ctx=Store()), value=Name(id='int', ctx=Load()))"
	if got := ast.Dump(alias); got != want {
		t.Errorf("Dump = %q, want %q", got, want)
	}

	body = parseTypeParamsModule(t, "type X[T] = list[T]")
	alias = body[0].(*ast.TypeAlias)
	if len(alias.TypeParams) != 1 {
		t.Fatalf("TypeAlias.TypeParams len = %d, want 1", len(alias.TypeParams))
	}
	tv, ok := alias.TypeParams[0].(*ast.TypeVar)
	if !ok {
		t.Fatalf("type param = %T, want *ast.TypeVar", alias.TypeParams[0])
	}
	if tv.Name != "T" || tv.Bound != nil || tv.DefaultValue != nil {
		t.Errorf("TypeVar = %#v, want name T with nil bound and default", tv)
	}
	if got := ast.Dump(alias); !strings.Contains(got, "type_params=[TypeVar(name='T', bound=None, default_value=None)]") {
		t.Errorf("Dump = %q, want type_params field", got)
	}
}

// TestTypeParamsASTShape checks the three type parameter node kinds and the
// type_params field on FunctionDef, AsyncFunctionDef and ClassDef.
func TestTypeParamsASTShape(t *testing.T) {
	// Function and async function type_params.
	for _, src := range []string{
		"def f[T](x: T) -> T: pass",
		"async def f[T](x: T) -> T: pass",
	} {
		body := parseTypeParamsModule(t, src)
		var got []ast.TypeParam
		switch node := body[0].(type) {
		case *ast.FunctionDef:
			got = node.TypeParams
		case *ast.AsyncFunctionDef:
			got = node.TypeParams
		default:
			t.Fatalf("%q produced %T", src, body[0])
		}
		if len(got) != 1 {
			t.Fatalf("%q TypeParams len = %d, want 1", src, len(got))
		}
		tv, ok := got[0].(*ast.TypeVar)
		if !ok || tv.Name != "T" {
			t.Errorf("%q TypeParams[0] = %#v, want TypeVar T", src, got[0])
		}
	}

	body := parseTypeParamsModule(t, "class C[T: int, *Ts, **P]: pass")
	cls, ok := body[0].(*ast.ClassDef)
	if !ok {
		t.Fatalf("statement is %T, want *ast.ClassDef", body[0])
	}
	if len(cls.TypeParams) != 3 {
		t.Fatalf("ClassDef.TypeParams len = %d, want 3", len(cls.TypeParams))
	}
	if tv, ok := cls.TypeParams[0].(*ast.TypeVar); !ok || tv.Name != "T" || tv.Bound == nil || tv.DefaultValue != nil {
		t.Errorf("TypeVar = %#v, want T with bound and no default", cls.TypeParams[0])
	}
	if tt, ok := cls.TypeParams[1].(*ast.TypeVarTuple); !ok || tt.Name != "Ts" || tt.DefaultValue != nil {
		t.Errorf("TypeVarTuple = %#v, want Ts with no default", cls.TypeParams[1])
	}
	if ps, ok := cls.TypeParams[2].(*ast.ParamSpec); !ok || ps.Name != "P" || ps.DefaultValue != nil {
		t.Errorf("ParamSpec = %#v, want P with no default", cls.TypeParams[2])
	}
	// Type objects.
	if cls.TypeParams[0].Type() != ast.TypeVarType {
		t.Errorf("TypeVar.Type() = %v, want TypeVarType", cls.TypeParams[0].Type())
	}
	if cls.TypeParams[1].Type() != ast.TypeVarTupleType {
		t.Errorf("TypeVarTuple.Type() = %v, want TypeVarTupleType", cls.TypeParams[1].Type())
	}
	if cls.TypeParams[2].Type() != ast.ParamSpecType {
		t.Errorf("ParamSpec.Type() = %v, want ParamSpecType", cls.TypeParams[2].Type())
	}
	if ast.TypeVarType.Name != "TypeVar" || ast.TypeVarTupleType.Name != "TypeVarTuple" ||
		ast.ParamSpecType.Name != "ParamSpec" || ast.TypeAliasType.Name != "TypeAlias" {
		t.Errorf("type names = %q/%q/%q/%q", ast.TypeVarType.Name, ast.TypeVarTupleType.Name,
			ast.ParamSpecType.Name, ast.TypeAliasType.Name)
	}

	// PEP 696 default_value fields.
	body = parseTypeParamsModule(t, "type D[T = int, *Ts = *tuple[int, ...], **P = ...] = int")
	alias := body[0].(*ast.TypeAlias)
	if len(alias.TypeParams) != 3 {
		t.Fatalf("alias type params = %d, want 3", len(alias.TypeParams))
	}
	if tv := alias.TypeParams[0].(*ast.TypeVar); tv.DefaultValue == nil {
		t.Error("TypeVar DefaultValue is nil, want int")
	}
	if tt := alias.TypeParams[1].(*ast.TypeVarTuple); tt.DefaultValue == nil {
		t.Error("TypeVarTuple DefaultValue is nil, want *tuple[int, ...]")
	} else if _, ok := tt.DefaultValue.(*ast.Starred); !ok {
		t.Errorf("TypeVarTuple DefaultValue = %T, want *ast.Starred", tt.DefaultValue)
	}
	if ps := alias.TypeParams[2].(*ast.ParamSpec); ps.DefaultValue == nil {
		t.Error("ParamSpec DefaultValue is nil, want Ellipsis")
	}
}

// TestTypeParamsWalk checks Walk visits TypeAlias, every type parameter node
// and the bound/default expressions inside them.
func TestTypeParamsWalk(t *testing.T) {
	src := "type X[T: list[T], *Ts = *tuple[T, ...], **P = ...] = T"
	parsed, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	seen := make(map[reflect.Type]int)
	ast.Walk(parsed, func(node ast.Ast) bool {
		if node == nil {
			return false
		}
		seen[reflect.TypeOf(node)]++
		return true
	})
	wantTypes := []reflect.Type{
		reflect.TypeOf((*ast.Module)(nil)),
		reflect.TypeOf((*ast.TypeAlias)(nil)),
		reflect.TypeOf((*ast.TypeVar)(nil)),
		reflect.TypeOf((*ast.TypeVarTuple)(nil)),
		reflect.TypeOf((*ast.ParamSpec)(nil)),
		reflect.TypeOf((*ast.Starred)(nil)),
		reflect.TypeOf((*ast.Tuple)(nil)),
	}
	for _, typ := range wantTypes {
		if seen[typ] == 0 {
			t.Errorf("Walk did not visit %v; seen %v", typ, seen)
		}
	}
	// Name 'X' (the alias target), list, T and tuple must all be walked.
	if seen[reflect.TypeOf((*ast.Name)(nil))] < 4 {
		t.Errorf("Name visit count = %d, want at least 4", seen[reflect.TypeOf((*ast.Name)(nil))])
	}
	if seen[reflect.TypeOf((*ast.Ellipsis)(nil))] == 0 {
		t.Error("Walk did not visit the ParamSpec Ellipsis default")
	}
}
