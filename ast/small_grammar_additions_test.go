// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 37 AST layer: PEP 798 reuses the existing ListComp,
// SetComp, GeneratorExp and DictComp nodes without adding comprehension
// unpack flags (CPython 3.15.2's ast.comprehension._fields is exactly target,
// iter, ifs, is_async), and With/Try/ExceptHandler carry the multiple items
// and unparenthesised exception tuples built by the parser. Walk and Dump
// handle a starred comprehension element and a DictComp with a nil Value.

package ast

import (
	"reflect"
	"strings"
	"testing"
)

// TestComprehensionHasNoUnpackFlags pins the measured CPython 3.15.2
// comprehension AST shape: PEP 798 is represented by a Starred element or a
// DictComp whose Value is nil, not by new fields on Comprehension.
func TestComprehensionHasNoUnpackFlags(t *testing.T) {
	typ := reflect.TypeOf(Comprehension{})
	want := []string{"Target", "Iter", "Ifs", "IsAsync"}
	if typ.NumField() != len(want) {
		t.Fatalf("Comprehension has %d fields, want %d (%v)", typ.NumField(), len(want), want)
	}
	for i, name := range want {
		if got := typ.Field(i).Name; got != name {
			t.Errorf("Comprehension field %d = %q, want %q", i, got, name)
		}
	}
}

// walkNames collects every Name id visited by Walk below root.
func walkNames(root Ast) []string {
	var names []string
	Walk(root, func(node Ast) bool {
		if name, ok := node.(*Name); ok {
			names = append(names, string(name.Id))
		}
		return true
	})
	return names
}

// TestWalkSmallGrammarNodes checks that Walk reaches the PEP 798 Starred
// element, the DictComp key when Value is nil, the WithItem expressions and
// the unparenthesised exception tuple in an ExceptHandler.
func TestWalkSmallGrammarNodes(t *testing.T) {
	lists := &Name{Id: "lists", Ctx: Load}
	starred := &ListComp{
		Elt: &Starred{Value: &Name{Id: "L", Ctx: Load}, Ctx: Load},
		Generators: []Comprehension{{
			Target: &Name{Id: "L", Ctx: Store},
			Iter:   lists,
		}},
	}
	wantList := []string{"L", "L", "lists"}
	if got := walkNames(starred); !reflect.DeepEqual(got, wantList) {
		t.Errorf("ListComp starred Walk names = %v, want %v", got, wantList)
	}

	dictStar := &DictComp{
		Key: &Name{Id: "d", Ctx: Load},
		Generators: []Comprehension{{
			Target: &Name{Id: "d", Ctx: Store},
			Iter:   &Name{Id: "dicts", Ctx: Load},
		}},
	}
	wantDict := []string{"d", "d", "dicts"}
	if got := walkNames(dictStar); !reflect.DeepEqual(got, wantDict) {
		t.Errorf("DictComp unpack Walk names = %v, want %v", got, wantDict)
	}

	with := &With{
		Items: []*WithItem{
			{ContextExpr: &Name{Id: "a", Ctx: Load}, OptionalVars: &Name{Id: "x", Ctx: Store}},
			{ContextExpr: &Name{Id: "b", Ctx: Load}},
		},
		Body: []Stmt{&Pass{}},
	}
	wantWith := []string{"a", "x", "b"}
	if got := walkNames(with); !reflect.DeepEqual(got, wantWith) {
		t.Errorf("With items Walk names = %v, want %v", got, wantWith)
	}

	try := &Try{
		Body: []Stmt{&Pass{}},
		Handlers: []*ExceptHandler{{
			ExprType: &Tuple{Elts: []Expr{
				&Name{Id: "A", Ctx: Load},
				&Name{Id: "B", Ctx: Load},
			}, Ctx: Load},
			Body: []Stmt{&Pass{}},
		}},
	}
	wantTry := []string{"A", "B"}
	if got := walkNames(try); !reflect.DeepEqual(got, wantTry) {
		t.Errorf("Try except tuple Walk names = %v, want %v", got, wantTry)
	}
}

// TestDumpSmallGrammarNodes checks Dump on the PEP 798 marker shapes: a
// Starred comprehension element and a DictComp with a nil Value.
func TestDumpSmallGrammarNodes(t *testing.T) {
	starred := &ListComp{
		Elt: &Starred{Value: &Name{Id: "L", Ctx: Load}, Ctx: Load},
		Generators: []Comprehension{{
			Target: &Name{Id: "L", Ctx: Store},
			Iter:   &Name{Id: "lists", Ctx: Load},
		}},
	}
	out := Dump(starred)
	if !strings.Contains(out, "elt=Starred(value=Name(id='L', ctx=Load()), ctx=Load())") {
		t.Errorf("ListComp starred Dump = %q, want a Starred element", out)
	}

	dictStar := &DictComp{
		Key: &Name{Id: "d", Ctx: Load},
		Generators: []Comprehension{{
			Target: &Name{Id: "d", Ctx: Store},
			Iter:   &Name{Id: "dicts", Ctx: Load},
		}},
	}
	out = Dump(dictStar)
	if !strings.Contains(out, "key=Name(id='d', ctx=Load()), value=None") {
		t.Errorf("DictComp unpack Dump = %q, want value=None", out)
	}
}
