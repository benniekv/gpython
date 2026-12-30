// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 25 AST nodes: ast.Match, ast.MatchCase and the nine
// pattern node types match CPython 3.15's match_case/Match*/pattern node names
// and field names, implement the Pattern interface, have their own ASTType
// objects, render through Dump and are visited by Walk.

package ast_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseMatch parses src and returns its first statement as *ast.Match.
func parseMatch(t *testing.T, src string) *ast.Match {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.ExecMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	m, ok := mod.(*ast.Module)
	if !ok || len(m.Body) == 0 {
		t.Fatalf("ParseString(%q) returned %#v, want a module with a statement", src, mod)
	}
	match, ok := m.Body[0].(*ast.Match)
	if !ok {
		t.Fatalf("first statement is %T, want *ast.Match", m.Body[0])
	}
	return match
}

// TestMatchASTShape checks Match, MatchCase and every pattern node's field
// contents for the CPython 3.15 source forms.
func TestMatchASTShape(t *testing.T) {
	match := parseMatch(t,
		"match x:\n"+
			"    case 1 | 2 as n if n > 1:\n"+
			"        pass\n"+
			"    case [1, *rest, 2]:\n"+
			"        pass\n"+
			"    case {\"k\": v, **r}:\n"+
			"        pass\n"+
			"    case C(p, q=2):\n"+
			"        pass\n"+
			"    case None:\n"+
			"        pass\n"+
			"    case True:\n"+
			"        pass\n"+
			"    case False:\n"+
			"        pass\n")
	subject, ok := match.Subject.(*ast.Name)
	if !ok || subject.Id != "x" {
		t.Errorf("Subject = %#v, want Name(x)", match.Subject)
	}
	if len(match.Cases) != 7 {
		t.Fatalf("Cases length = %d, want 7", len(match.Cases))
	}

	// Case 0: 1 | 2 as n if n > 1
	c := match.Cases[0]
	as, ok := c.Pattern.(*ast.MatchAs)
	if !ok || as.Name != "n" || as.Pattern == nil {
		t.Fatalf("case 0 pattern = %#v, want MatchAs(name='n')", c.Pattern)
	}
	or, ok := as.Pattern.(*ast.MatchOr)
	if !ok || len(or.Patterns) != 2 {
		t.Fatalf("MatchAs pattern = %#v, want MatchOr of 2", as.Pattern)
	}
	if v, ok := or.Patterns[0].(*ast.MatchValue); !ok {
		t.Errorf("or pattern[0] = %T, want *ast.MatchValue", or.Patterns[0])
	} else if n, ok := v.Value.(*ast.Num); !ok || n.N != pytypes.Int(1) {
		t.Errorf("MatchValue value = %#v, want Num(1)", v.Value)
	}
	if c.Guard == nil {
		t.Error("case 0 guard = nil, want n > 1")
	}
	if len(c.Body) != 1 {
		t.Errorf("case 0 body length = %d, want 1", len(c.Body))
	}

	// Case 1: [1, *rest, 2]
	seq, ok := match.Cases[1].Pattern.(*ast.MatchSequence)
	if !ok || len(seq.Patterns) != 3 {
		t.Fatalf("case 1 pattern = %#v, want MatchSequence of 3", match.Cases[1].Pattern)
	}
	star, ok := seq.Patterns[1].(*ast.MatchStar)
	if !ok || star.Name != "rest" {
		t.Errorf("sequence star = %#v, want MatchStar(name='rest')", seq.Patterns[1])
	}

	// Case 2: {"k": v, **r}
	mp, ok := match.Cases[2].Pattern.(*ast.MatchMapping)
	if !ok || len(mp.Keys) != 1 || len(mp.Patterns) != 1 || mp.Rest != "r" {
		t.Fatalf("case 2 pattern = %#v, want MatchMapping with 1 key and rest r", match.Cases[2].Pattern)
	}
	if s, ok := mp.Keys[0].(*ast.Str); !ok || s.S != "k" {
		t.Errorf("mapping key = %#v, want Str('k')", mp.Keys[0])
	}
	if v, ok := mp.Patterns[0].(*ast.MatchAs); !ok || v.Name != "v" {
		t.Errorf("mapping pattern = %#v, want MatchAs(name='v')", mp.Patterns[0])
	}

	// Case 3: C(p, q=2)
	cls, ok := match.Cases[3].Pattern.(*ast.MatchClass)
	if !ok || len(cls.Patterns) != 1 || len(cls.KwdAttrs) != 1 || len(cls.KwdPatterns) != 1 {
		t.Fatalf("case 3 pattern = %#v, want MatchClass(p, q=2)", match.Cases[3].Pattern)
	}
	if name, ok := cls.Cls.(*ast.Name); !ok || name.Id != "C" {
		t.Errorf("MatchClass cls = %#v, want Name(C)", cls.Cls)
	}
	if cls.KwdAttrs[0] != "q" {
		t.Errorf("MatchClass kwd_attrs = %v, want ['q']", cls.KwdAttrs)
	}
	if v, ok := cls.Patterns[0].(*ast.MatchAs); !ok || v.Name != "p" {
		t.Errorf("MatchClass positional pattern = %#v, want MatchAs(name='p')", cls.Patterns[0])
	}

	// Cases 4-6: None/True/False are MatchSingleton.
	for i, want := range []pytypes.Object{pytypes.None, pytypes.True, pytypes.False} {
		s, ok := match.Cases[4+i].Pattern.(*ast.MatchSingleton)
		if !ok || s.Value != want {
			t.Errorf("case %d pattern = %#v, want MatchSingleton(%v)", 4+i, match.Cases[4+i].Pattern, want)
		}
	}
}

// TestMatchPatternTypes checks the ASTType names and Type() methods of every
// match/pattern node.
func TestMatchPatternTypes(t *testing.T) {
	match := parseMatch(t, "match x:\n    case 1 | _:\n        pass\n")
	if got := match.Type().Name; got != "Match" {
		t.Errorf("Match.Type().Name = %q, want Match", got)
	}
	if got := match.Cases[0].Type().Name; got != "match_case" {
		t.Errorf("MatchCase.Type().Name = %q, want match_case", got)
	}
	if got := ast.MatchCaseType.Name; got != "match_case" {
		t.Errorf("MatchCaseType.Name = %q, want match_case", got)
	}
	wantTypes := []struct {
		node ast.Ast
		name string
	}{
		{&ast.MatchValue{}, "MatchValue"},
		{&ast.MatchSingleton{}, "MatchSingleton"},
		{&ast.MatchSequence{}, "MatchSequence"},
		{&ast.MatchMapping{}, "MatchMapping"},
		{&ast.MatchClass{}, "MatchClass"},
		{&ast.MatchStar{}, "MatchStar"},
		{&ast.MatchAs{}, "MatchAs"},
		{&ast.MatchOr{}, "MatchOr"},
	}
	for _, wt := range wantTypes {
		if got := wt.node.Type().Name; got != wt.name {
			t.Errorf("Type().Name = %q, want %q", got, wt.name)
		}
	}
	if got := ast.Pattern(&ast.MatchAs{}).Type().Name; got != "MatchAs" {
		t.Errorf("MatchAs as Pattern Type().Name = %q, want MatchAs", got)
	}
}

// TestMatchDump checks ast.Dump's rendering of Match, match_case and every
// pattern node against the CPython ast.dump shape (gpython renders constants
// as Num/Str/NameConstant).
func TestMatchDump(t *testing.T) {
	match := parseMatch(t,
		"match x:\n"+
			"    case 1 | 2 as n if n > 1:\n"+
			"        pass\n"+
			"    case [1, *rest, 2]:\n"+
			"        pass\n"+
			"    case {\"k\": v, **r}:\n"+
			"        pass\n"+
			"    case C(p, q=2):\n"+
			"        pass\n"+
			"    case None:\n"+
			"        pass\n")
	got := ast.Dump(match)
	want := "Match(subject=Name(id='x', ctx=Load()), cases=[" +
		"match_case(pattern=MatchAs(pattern=MatchOr(patterns=[MatchValue(value=Num(n=1)), MatchValue(value=Num(n=2))]), name='n'), " +
		"guard=Compare(left=Name(id='n', ctx=Load()), ops=[Gt()], comparators=[Num(n=1)]), " +
		"body=[Pass()]), " +
		"match_case(pattern=MatchSequence(patterns=[MatchValue(value=Num(n=1)), MatchStar(name='rest'), MatchValue(value=Num(n=2))]), " +
		"guard=None, body=[Pass()]), " +
		"match_case(pattern=MatchMapping(keys=[Str(s='k')], patterns=[MatchAs(pattern=None, name='v')], rest='r'), " +
		"guard=None, body=[Pass()]), " +
		"match_case(pattern=MatchClass(cls=Name(id='C', ctx=Load()), patterns=[MatchAs(pattern=None, name='p')], " +
		"kwd_attrs=['q'], kwd_patterns=[MatchValue(value=Num(n=2))]), " +
		"guard=None, body=[Pass()]), " +
		"match_case(pattern=MatchSingleton(value=None), guard=None, body=[Pass()])])"
	if got != want {
		t.Errorf("Dump(Match) =\n%s\nwant\n%s", got, want)
	}
}

// TestMatchWalk checks that Walk visits the subject, each case, its pattern,
// guard and body, and every pattern child expression and subpattern.
func TestMatchWalk(t *testing.T) {
	match := parseMatch(t,
		"match x:\n"+
			"    case {\"k\": [a, *s, b], mod.k2: C(c, d=1), **r} if g:\n"+
			"        pass\n")
	var seen []string
	ast.Walk(match, func(n ast.Ast) bool {
		switch node := n.(type) {
		case *ast.Match:
			seen = append(seen, "Match")
		case *ast.MatchCase:
			seen = append(seen, "MatchCase")
		case *ast.MatchMapping:
			seen = append(seen, "MatchMapping")
		case *ast.MatchSequence:
			seen = append(seen, "MatchSequence")
		case *ast.MatchClass:
			seen = append(seen, "MatchClass")
		case *ast.MatchStar:
			seen = append(seen, "MatchStar:"+string(node.Name))
		case *ast.MatchAs:
			seen = append(seen, "MatchAs:"+string(node.Name))
		case *ast.MatchValue:
			seen = append(seen, "MatchValue")
		case *ast.Name:
			seen = append(seen, "Name:"+string(node.Id))
		case *ast.Str:
			seen = append(seen, "Str:"+string(node.S))
		}
		return true
	})
	joined := strings.Join(seen, ",")
	for _, want := range []string{
		"Match", "Name:x", "MatchCase", "MatchMapping", "Str:k",
		"MatchSequence", "MatchAs:a", "MatchStar:s", "MatchAs:b",
		"Name:mod", "MatchClass", "Name:C", "MatchAs:c", "MatchValue",
		"Name:g",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("Walk did not visit %s: %s", want, joined)
		}
	}
	// The guard g must be visited after the case pattern's nodes.
	if !strings.HasSuffix(joined, "Name:g") {
		t.Errorf("Walk order ends with %q, want the guard Name:g last (%s)", joined, fmt.Sprint(seen))
	}
}
