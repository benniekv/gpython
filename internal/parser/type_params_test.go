// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the PEP 695 grammar actions: the type statement, type parameter
// lists on def/async def/class and the type parameter list errors, all with
// CPython 3.15's node shapes and SyntaxError texts.

package parser

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// typeParamSyntaxText returns the SyntaxError message of err, or "" when err
// is not a SyntaxError.
func typeParamSyntaxText(err error) string {
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		return ""
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		return ""
	}
	text, ok := args[0].(pytypes.String)
	if !ok {
		return ""
	}
	return string(text)
}

// TestParseTypeParamForms parses every PEP 695 form and checks the resulting
// AST nodes and type parameter kinds.
func TestParseTypeParamForms(t *testing.T) {
	tests := []struct {
		src      string
		wantKind string
		wantLen  int
	}{
		{"type X = int", "", 0},
		{"type X[T] = list[T]", "TypeVar", 1},
		{"def f[T](x: T) -> T:\n    pass", "TypeVar", 1},
		{"async def f[T](x: T) -> T:\n    pass", "TypeVar", 1},
		{"class C[T]:\n    pass", "TypeVar", 1},
		{"class C[T: int, *Ts, **P]:\n    pass", "TypeVar,TypeVarTuple,ParamSpec", 3},
		{"class C[T, *Ts, **P](list[T]):\n    pass", "TypeVar,TypeVarTuple,ParamSpec", 3},
		{"type D[T = int, *Ts = *tuple[int, ...], **P = ...] = int", "TypeVar,TypeVarTuple,ParamSpec", 3},
	}
	for _, tc := range tests {
		parsed, err := ParseString(tc.src, pytypes.ExecMode)
		if err != nil {
			t.Errorf("ParseString(%q) failed: %v", tc.src, err)
			continue
		}
		mod, ok := parsed.(*ast.Module)
		if !ok || len(mod.Body) != 1 {
			t.Errorf("ParseString(%q) returned %T body len %d", tc.src, parsed, len(mod.Body))
			continue
		}
		var params []ast.TypeParam
		switch node := mod.Body[0].(type) {
		case *ast.TypeAlias:
			params = node.TypeParams
		case *ast.FunctionDef:
			params = node.TypeParams
		case *ast.AsyncFunctionDef:
			params = node.TypeParams
		case *ast.ClassDef:
			params = node.TypeParams
		default:
			t.Errorf("ParseString(%q) statement = %T", tc.src, mod.Body[0])
			continue
		}
		if len(params) != tc.wantLen {
			t.Errorf("ParseString(%q) type params len = %d, want %d", tc.src, len(params), tc.wantLen)
			continue
		}
		var kinds []string
		for _, p := range params {
			switch p.(type) {
			case *ast.TypeVar:
				kinds = append(kinds, "TypeVar")
			case *ast.TypeVarTuple:
				kinds = append(kinds, "TypeVarTuple")
			case *ast.ParamSpec:
				kinds = append(kinds, "ParamSpec")
			}
		}
		if got := strings.Join(kinds, ","); got != tc.wantKind {
			t.Errorf("ParseString(%q) kinds = %q, want %q", tc.src, got, tc.wantKind)
		}
	}
}

// TestParseTypeParamsListOnClassDef checks ClassDefRaw1 keeps the
// type_params binding separate from the bases and the base's own subscript.
func TestParseTypeParamsListOnClassDef(t *testing.T) {
	parsed, err := ParseString("class C[T](list[T]):\n    pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	cls := parsed.(*ast.Module).Body[0].(*ast.ClassDef)
	if len(cls.TypeParams) != 1 || cls.TypeParams[0].(*ast.TypeVar).Name != "T" {
		t.Errorf("ClassDef.TypeParams = %v", cls.TypeParams)
	}
	if len(cls.Bases) != 1 {
		t.Fatalf("ClassDef.Bases len = %d, want 1", len(cls.Bases))
	}
	sub, ok := cls.Bases[0].(*ast.Subscript)
	if !ok {
		t.Fatalf("base = %T, want *ast.Subscript", cls.Bases[0])
	}
	idx, ok := sub.Slice.(*ast.Index)
	if !ok || idx.Value.(*ast.Name).Id != "T" {
		t.Errorf("base slice = %#v, want Index(Name('T'))", sub.Slice)
	}
}

// TestParseTypeStatementSoftKeyword checks `type` remains a usable name and
// the `type` statement is recognized only when followed by NAME '='.
func TestParseTypeStatementSoftKeyword(t *testing.T) {
	for _, src := range []string{
		"type = 42",
		"type(1)",
		"def f(type):\n    return type",
		"type = int\ntype X = type",
		"type X = int\ntype = X",
	} {
		if _, err := ParseString(src, pytypes.ExecMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
		}
	}
	parsed, err := ParseString("type = int\ntype X = type\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString failed: %v", err)
	}
	body := parsed.(*ast.Module).Body
	if len(body) != 2 {
		t.Fatalf("body len = %d, want 2", len(body))
	}
	if _, ok := body[0].(*ast.Assign); !ok {
		t.Errorf("first statement = %T, want *ast.Assign", body[0])
	}
	if _, ok := body[1].(*ast.TypeAlias); !ok {
		t.Errorf("second statement = %T, want *ast.TypeAlias", body[1])
	}
}

// TestParseTypeParamErrors checks the grammar's invalid type parameter rules
// keep CPython 3.15's messages.
func TestParseTypeParamErrors(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"def f[](): pass\n", "Type parameter list cannot be empty"},
		{"type X[] = int\n", "Type parameter list cannot be empty"},
		{"class C[]: pass\n", "Type parameter list cannot be empty"},
		{"type X[*Ts: int] = int\n", "cannot use bound with TypeVarTuple"},
		{"type X[*Ts: (int, str)] = int\n", "cannot use constraints with TypeVarTuple"},
		{"type X[**P: int] = int\n", "cannot use bound with ParamSpec"},
		{"type X[**P: (int, str)] = int\n", "cannot use constraints with ParamSpec"},
		{"type X\n", "invalid syntax"},
		{"type X[T]: int = int\n", "invalid syntax"},
	}
	for _, tc := range tests {
		_, err := ParseString(tc.src, pytypes.ExecMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", tc.src)
			continue
		}
		if got := typeParamSyntaxText(err); got != tc.want {
			t.Errorf("ParseString(%q) error = %q, want %q", tc.src, got, tc.want)
		}
	}
}
