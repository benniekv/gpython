// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 37 parser layer: parenthesised context managers (Python
// 3.10), bracketless except and except* (PEP 758) and unpacking in
// comprehensions (PEP 798), including the AST shapes and CPython 3.15.2's
// SyntaxError texts and positions. The expected values were measured from both
// CPython 3.15.2 and 3.15.3, which agree on every case here.

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseSmallGrammarModule parses src in exec mode and returns its module.
func parseSmallGrammarModule(t *testing.T, src string) *ast.Module {
	t.Helper()
	mod, err := ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	module, ok := mod.(*ast.Module)
	if !ok {
		t.Fatalf("ParseString(%q) = %T, want *ast.Module", src, mod)
	}
	return module
}

// smallGrammarName returns the Name node expr as id, or "" when expr is not a
// Name.
func smallGrammarName(expr ast.Expr) (string, bool) {
	name, ok := expr.(*ast.Name)
	if !ok {
		return "", false
	}
	return string(name.Id), true
}

// TestParseParenthesisedWithItems checks the AST of every parenthesised
// with-item form: one With with multiple items, trailing commas, nested
// parentheses and the single-item tuple form with a target.
func TestParseParenthesisedWithItems(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantItems int
		wantCtx   []string
		wantVars  []string
		wantTuple bool
	}{
		{name: "two items", src: "with (a, b):\n    pass\n", wantItems: 2, wantCtx: []string{"a", "b"}},
		{name: "trailing comma", src: "with (a, b,):\n    pass\n", wantItems: 2, wantCtx: []string{"a", "b"}},
		{name: "single parenthesised", src: "with (a):\n    pass\n", wantItems: 1, wantCtx: []string{"a"}},
		{name: "single trailing comma", src: "with (a,):\n    pass\n", wantItems: 1, wantCtx: []string{"a"}},
		{name: "nested parentheses", src: "with ((a, b)):\n    pass\n", wantItems: 1, wantCtx: []string{"tuple(a,b)"}, wantTuple: true},
		{name: "parenthesised second item", src: "with (a, (b)):\n    pass\n", wantItems: 2, wantCtx: []string{"a", "b"}},
		{name: "tuple context as target", src: "with (a, b) as c:\n    pass\n", wantItems: 1, wantCtx: []string{"tuple(a,b)"}, wantVars: []string{"c"}, wantTuple: true},
		{name: "two as items", src: "with (a as x, b as y):\n    pass\n", wantItems: 2, wantCtx: []string{"a", "b"}, wantVars: []string{"x", "y"}},
		{name: "single as trailing comma", src: "with (a as x,):\n    pass\n", wantItems: 1, wantCtx: []string{"a"}, wantVars: []string{"x"}},
		{name: "multiline as items", src: "with (\n    a as x,\n    b as y,\n):\n    pass\n", wantItems: 2, wantCtx: []string{"a", "b"}, wantVars: []string{"x", "y"}},
		{name: "empty parentheses", src: "with ():\n    pass\n", wantItems: 1, wantCtx: []string{"tuple()"}, wantTuple: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			module := parseSmallGrammarModule(t, tc.src)
			with, ok := module.Body[0].(*ast.With)
			if !ok {
				t.Fatalf("%q built %T, want *ast.With", tc.src, module.Body[0])
			}
			if len(with.Items) != tc.wantItems {
				t.Fatalf("%q has %d with items, want %d", tc.src, len(with.Items), tc.wantItems)
			}
			for i, item := range with.Items {
				wantCtx := tc.wantCtx[i]
				if tc.wantTuple && i == 0 {
					tup, ok := item.ContextExpr.(*ast.Tuple)
					if !ok {
						t.Fatalf("%q item %d context is %T, want *ast.Tuple", tc.src, i, item.ContextExpr)
					}
					got := "tuple("
					for j, elt := range tup.Elts {
						name, ok := smallGrammarName(elt)
						if !ok {
							t.Fatalf("%q tuple element %d is %T, want Name", tc.src, j, elt)
						}
						if j > 0 {
							got += ","
						}
						got += name
					}
					got += ")"
					if got != wantCtx {
						t.Errorf("%q item %d context = %q, want %q", tc.src, i, got, wantCtx)
					}
				} else {
					got, ok := smallGrammarName(item.ContextExpr)
					if !ok || got != wantCtx {
						t.Errorf("%q item %d context = %v (Name %v), want Name %q", tc.src, i, item.ContextExpr, ok, wantCtx)
					}
				}
				wantVar := ""
				if i < len(tc.wantVars) {
					wantVar = tc.wantVars[i]
				}
				if wantVar == "" {
					if item.OptionalVars != nil {
						t.Errorf("%q item %d OptionalVars = %#v, want nil", tc.src, i, item.OptionalVars)
					}
				} else {
					gotVar, ok := smallGrammarName(item.OptionalVars)
					if !ok || gotVar != wantVar {
						t.Errorf("%q item %d OptionalVars = %#v, want Name %q", tc.src, i, item.OptionalVars, wantVar)
					}
				}
			}
		})
	}
}

// TestParseAsyncParenthesisedWith checks that async with takes the same
// parenthesised multi-item form.
func TestParseAsyncParenthesisedWith(t *testing.T) {
	module := parseSmallGrammarModule(t, "async def f():\n    async with (a as x, b,):\n        pass\n")
	fn := module.Body[0].(*ast.AsyncFunctionDef)
	aw, ok := fn.Body[0].(*ast.AsyncWith)
	if !ok {
		t.Fatalf("async with built %T, want *ast.AsyncWith", fn.Body[0])
	}
	if len(aw.Items) != 2 {
		t.Fatalf("async with has %d items, want 2", len(aw.Items))
	}
	if aw.Items[0].OptionalVars == nil || aw.Items[1].OptionalVars != nil {
		t.Errorf("async with optional vars = %#v / %#v, want target then none", aw.Items[0].OptionalVars, aw.Items[1].OptionalVars)
	}
}

// TestParseParenthesisedWithErrors checks the measured CPython 3.15.2
// SyntaxError text and range for invalid parenthesised with forms.
func TestParseParenthesisedWithErrors(t *testing.T) {
	tests := []struct {
		src       string
		msg       string
		line, off int
		endLine   int
		endOff    int
	}{
		{"with (a, b:):\n    pass\n", "invalid syntax", 1, 11, 1, 12},
		{"with (a as x:):\n    pass\n", "invalid syntax", 1, 13, 1, 14},
		{"with (a, b) as:\n    pass\n", "invalid syntax", 1, 15, 1, 16},
	}
	for _, tc := range tests {
		_, err := ParseString(tc.src, pytypes.ExecMode)
		msg, line, off, endLine, endOff := lazySyntaxErrorParts(t, err)
		if msg != tc.msg || line != tc.line || off != tc.off || endLine != tc.endLine || endOff != tc.endOff {
			t.Errorf("ParseString(%q) error = (%q, %d, %d, %d, %d), want (%q, %d, %d, %d, %d)",
				tc.src, msg, line, off, endLine, endOff, tc.msg, tc.line, tc.off, tc.endLine, tc.endOff)
		}
	}
}

// exceptShape describes the expected handler expression of a valid bracketless
// except form.
type exceptShape struct {
	star   bool
	tuple  []string
	single string
	asName string
	binOp  bool
}

// TestParseBracketlessExcept checks PEP 758's accepted except and except*
// forms and the AST their handler expression builds.
func TestParseBracketlessExcept(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		shape exceptShape
	}{
		{
			name:  "parenthesised tuple",
			src:   "try:\n    pass\nexcept (A, B):\n    pass\n",
			shape: exceptShape{tuple: []string{"A", "B"}},
		},
		{
			name:  "parenthesised tuple as",
			src:   "try:\n    pass\nexcept (A, B,) as e:\n    pass\n",
			shape: exceptShape{tuple: []string{"A", "B"}, asName: "e"},
		},
		{
			name:  "bracketless tuple",
			src:   "try:\n    pass\nexcept A, B:\n    pass\n",
			shape: exceptShape{tuple: []string{"A", "B"}},
		},
		{
			name:  "bracketless trailing comma",
			src:   "try:\n    pass\nexcept A, B,:\n    pass\n",
			shape: exceptShape{tuple: []string{"A", "B"}},
		},
		{
			name:  "single name",
			src:   "try:\n    pass\nexcept A:\n    pass\n",
			shape: exceptShape{single: "A"},
		},
		{
			name:  "single parenthesised name",
			src:   "try:\n    pass\nexcept (A):\n    pass\n",
			shape: exceptShape{single: "A"},
		},
		{
			name:  "except star bracketless tuple",
			src:   "try:\n    pass\nexcept* A, B:\n    pass\n",
			shape: exceptShape{star: true, tuple: []string{"A", "B"}},
		},
		{
			name:  "except star trailing comma",
			src:   "try:\n    pass\nexcept* A, B,:\n    pass\n",
			shape: exceptShape{star: true, tuple: []string{"A", "B"}},
		},
		{
			name:  "bitwise or single",
			src:   "try:\n    pass\nexcept A | B:\n    pass\n",
			shape: exceptShape{binOp: true},
		},
		{
			name:  "bracketless with bitwise or element",
			src:   "try:\n    pass\nexcept A, B | C:\n    pass\n",
			shape: exceptShape{tuple: []string{"A", "<binop>"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			module := parseSmallGrammarModule(t, tc.src)
			var handler *ast.ExceptHandler
			var foundStar bool
			switch stmt := module.Body[0].(type) {
			case *ast.Try:
				handler = stmt.Handlers[0]
			case *ast.TryStar:
				handler = stmt.Handlers[0]
				foundStar = true
			default:
				t.Fatalf("%q built %T, want *ast.Try or *ast.TryStar", tc.src, module.Body[0])
			}
			if foundStar != tc.shape.star {
				t.Errorf("%q star = %v, want %v", tc.src, foundStar, tc.shape.star)
			}
			if string(handler.Name) != tc.shape.asName {
				t.Errorf("%q handler name = %q, want %q", tc.src, handler.Name, tc.shape.asName)
			}
			if tc.shape.single != "" {
				got, ok := smallGrammarName(handler.ExprType)
				if !ok || got != tc.shape.single {
					t.Errorf("%q handler type = %#v, want Name %q", tc.src, handler.ExprType, tc.shape.single)
				}
				return
			}
			if tc.shape.binOp {
				if _, ok := handler.ExprType.(*ast.BinOp); !ok {
					t.Errorf("%q handler type = %T, want *ast.BinOp", tc.src, handler.ExprType)
				}
				return
			}
			tup, ok := handler.ExprType.(*ast.Tuple)
			if !ok {
				t.Fatalf("%q handler type = %T, want *ast.Tuple", tc.src, handler.ExprType)
			}
			if len(tup.Elts) != len(tc.shape.tuple) {
				t.Fatalf("%q tuple has %d elements, want %d", tc.src, len(tup.Elts), len(tc.shape.tuple))
			}
			for i, want := range tc.shape.tuple {
				if want == "<binop>" {
					if _, ok := tup.Elts[i].(*ast.BinOp); !ok {
						t.Errorf("%q tuple element %d = %T, want *ast.BinOp", tc.src, i, tup.Elts[i])
					}
					continue
				}
				got, ok := smallGrammarName(tup.Elts[i])
				if !ok || got != want {
					t.Errorf("%q tuple element %d = %#v, want Name %q", tc.src, i, tup.Elts[i], want)
				}
			}
		})
	}
}

// TestParseBracketlessExceptErrors checks the measured CPython 3.15.2
// SyntaxError text and range for invalid except and except* forms.
func TestParseBracketlessExceptErrors(t *testing.T) {
	tests := []struct {
		src       string
		msg       string
		line, off int
		endLine   int
		endOff    int
	}{
		{
			"try:\n    pass\nexcept A, B as e:\n    pass\n",
			"multiple exception types must be parenthesized when using 'as'", 3, 8, 3, 17,
		},
		{
			"try:\n    pass\nexcept* A, B as e:\n    pass\n",
			"multiple exception types must be parenthesized when using 'as'", 3, 9, 3, 18,
		},
		{"try:\n    pass\nexcept A,\n    pass\n", "invalid syntax", 3, 10, 3, 11},
		{"try:\n    pass\nexcept A, B as (e):\n    pass\n", "invalid syntax", 3, 13, 3, 15},
		{"try:\n    pass\nexcept A, B as e, f:\n    pass\n", "invalid syntax", 3, 13, 3, 15},
		{"try:\n    pass\nexcept A, B C:\n    pass\n", "invalid syntax", 3, 13, 3, 14},
	}
	for _, tc := range tests {
		_, err := ParseString(tc.src, pytypes.ExecMode)
		msg, line, off, endLine, endOff := lazySyntaxErrorParts(t, err)
		if msg != tc.msg || line != tc.line || off != tc.off || endLine != tc.endLine || endOff != tc.endOff {
			t.Errorf("ParseString(%q) error = (%q, %d, %d, %d, %d), want (%q, %d, %d, %d, %d)",
				tc.src, msg, line, off, endLine, endOff, tc.msg, tc.line, tc.off, tc.endLine, tc.endOff)
		}
	}
}

// TestParsePep798Comprehensions checks PEP 798's accepted AST shapes: the
// Starred element on list, set and generator comprehensions, the DictComp
// whose Key is the mapping expression and whose Value is nil, and that the
// generators keep the four CPython 3.15.2 fields.
func TestParsePep798Comprehensions(t *testing.T) {
	for _, tc := range []struct {
		src      string
		wantGens int
		wantIfs  int
	}{
		{"x = [*L for L in lists]\n", 1, 0},
		{"x = [*L for L in lists if L]\n", 1, 1},
		{"x = [*L for L in lists for y in L]\n", 2, 0},
		{"x = {*s for s in sets}\n", 1, 0},
		{"x = (*t for t in ts)\n", 1, 0},
	} {
		module := parseSmallGrammarModule(t, tc.src)
		assign := module.Body[0].(*ast.Assign)
		var elt ast.Expr
		var gens []ast.Comprehension
		switch comp := assign.Value.(type) {
		case *ast.ListComp:
			elt, gens = comp.Elt, comp.Generators
		case *ast.SetComp:
			elt, gens = comp.Elt, comp.Generators
		case *ast.GeneratorExp:
			elt, gens = comp.Elt, comp.Generators
		default:
			t.Fatalf("%q value = %T, want a comprehension", tc.src, assign.Value)
		}
		star, ok := elt.(*ast.Starred)
		if !ok {
			t.Fatalf("%q comprehension element = %T, want *ast.Starred", tc.src, elt)
		}
		if _, ok := smallGrammarName(star.Value); !ok {
			t.Errorf("%q Starred value = %#v, want a Name", tc.src, star.Value)
		}
		if len(gens) != tc.wantGens {
			t.Errorf("%q has %d generators, want %d", tc.src, len(gens), tc.wantGens)
		}
		if got := len(gens[0].Ifs); got != tc.wantIfs {
			t.Errorf("%q first generator has %d ifs, want %d", tc.src, got, tc.wantIfs)
		}
		if gens[0].IsAsync != 0 {
			t.Errorf("%q first generator is_async = %d, want 0", tc.src, gens[0].IsAsync)
		}
	}

	module := parseSmallGrammarModule(t, "x = {**d for d in dicts}\n")
	dc := module.Body[0].(*ast.Assign).Value.(*ast.DictComp)
	if name, ok := smallGrammarName(dc.Key); !ok || name != "d" {
		t.Errorf("DictComp unpack Key = %#v, want Name d", dc.Key)
	}
	if dc.Value != nil {
		t.Errorf("DictComp unpack Value = %#v, want nil", dc.Value)
	}
	if len(dc.Generators) != 1 {
		t.Errorf("DictComp unpack has %d generators, want 1", len(dc.Generators))
	}
}

// TestParsePep798Errors checks the measured CPython 3.15.2 SyntaxError text
// and range for the invalid PEP 798 comprehension forms.
func TestParsePep798Errors(t *testing.T) {
	tests := []struct {
		src       string
		msg       string
		line, off int
		endLine   int
		endOff    int
	}{
		{
			"x = {**d: 1 for d in dicts}\n",
			"cannot use dict unpacking in a dictionary key", 1, 6, 1, 9,
		},
		{
			"x = {1: **d for d in dicts}\n",
			"cannot use dict unpacking in a dictionary value", 1, 9, 1, 12,
		},
		{
			"x = [*L, 1 for L in lists]\n",
			"did you forget parentheses around the comprehension target?", 1, 6, 1, 11,
		},
		{
			"x = [1, *L for L in lists]\n",
			"did you forget parentheses around the comprehension target?", 1, 6, 1, 11,
		},
		{
			"x = {**d, 1: 2 for d in dicts}\n",
			"cannot use dict unpacking here", 1, 6, 1, 8,
		},
		{
			"x = [**d for d in dicts]\n",
			"cannot use dict unpacking in list comprehension", 1, 6, 1, 9,
		},
		{
			"x = (**d for d in dicts)\n",
			"cannot use dict unpacking in generator expression", 1, 6, 1, 9,
		},
		{
			"x = {**d, **e for d in dicts}\n",
			"cannot use dict unpacking here", 1, 6, 1, 8,
		},
	}
	for _, tc := range tests {
		_, err := ParseString(tc.src, pytypes.ExecMode)
		msg, line, off, endLine, endOff := lazySyntaxErrorParts(t, err)
		if msg != tc.msg || line != tc.line || off != tc.off || endLine != tc.endLine || endOff != tc.endOff {
			t.Errorf("ParseString(%q) error = (%q, %d, %d, %d, %d), want (%q, %d, %d, %d, %d)",
				tc.src, msg, line, off, endLine, endOff, tc.msg, tc.line, tc.off, tc.endLine, tc.endOff)
		}
	}
}
