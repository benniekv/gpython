// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// TestValidateSubRules checks pegen's unreachable-alternative validator.
func TestValidateSubRules(t *testing.T) {
	g, err := Parse([]byte("start: a b | a b c\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateGrammar(g)
	if err == nil {
		t.Fatal("ValidateGrammar succeeded, want unreachable alternative error")
	}
	if !strings.Contains(err.Error(), "In start there is an alternative that will never be visited") {
		t.Fatalf("error = %q", err.Error())
	}
	ok, err := Parse([]byte("start: a b | c d\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateGrammar(ok); err != nil {
		t.Fatalf("ValidateGrammar on distinct alternatives: %v", err)
	}
}

// TestValidateRaiseRule checks that RAISE_SYNTAX_ERROR is only accepted in
// invalid_ rules.
func TestValidateRaiseRule(t *testing.T) {
	bad, err := Parse([]byte("start: a { RAISE_SYNTAX_ERROR(\"x\") }\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateGrammar(bad)
	if err == nil {
		t.Fatal("ValidateGrammar succeeded, want RaiseRule error")
	}
	if !strings.Contains(err.Error(), "RAISE_SYNTAX_ERROR; this is only allowed in invalid_ rules") {
		t.Fatalf("error = %q", err.Error())
	}
	good, err := Parse([]byte("invalid_x: a { RAISE_SYNTAX_ERROR(\"x\") }\nstart: invalid_x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateGrammar(good); err != nil {
		t.Fatalf("ValidateGrammar on invalid_ rule: %v", err)
	}
}

// TestValidateCuts checks that a cut must be directly at the top level of a
// rule alternative and that a nested cut is rejected with the parent chain.
func TestValidateCuts(t *testing.T) {
	top, err := Parse([]byte("start: a ~ b\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateGrammar(top); err != nil {
		t.Fatalf("ValidateGrammar on top-level cut: %v", err)
	}
	nested, err := Parse([]byte("start: (a ~ b)\n"))
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateGrammar(nested)
	if err == nil {
		t.Fatal("ValidateGrammar succeeded, want Cut error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "contains cut that's not on the top level") {
		t.Fatalf("error = %q", msg)
	}
	if !strings.Contains(msg, "['Rule', 'Rhs', 'Alt', 'NamedItem', 'Group', 'Rhs', 'Alt', 'NamedItem', 'Cut']") {
		t.Fatalf("error parent chain = %q", msg)
	}
}

// TestValidateRuleNamesAndReferences checks the ParserGenerator checks:
// rule names and binding names cannot start with _, a grammar needs start or
// a trailer, and every NameLeaf must be a rule or a token.
func TestValidateRuleNamesAndReferences(t *testing.T) {
	badRule, err := Parse([]byte("_r: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateRuleNames(badRule); err == nil || !strings.Contains(err.Error(), "Rule names cannot start with underscore: '_r'") {
		t.Fatalf("ValidateRuleNames = %v, want underscore error", err)
	}
	noStart, err := Parse([]byte("a: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateRuleNames(noStart); err == nil || !strings.Contains(err.Error(), "Grammar without a trailer must have a 'start' rule") {
		t.Fatalf("ValidateRuleNames = %v, want start/trailer error", err)
	}
	withTrailer, err := Parse([]byte("@trailer \"x\"\na: x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateRuleNames(withTrailer); err != nil {
		t.Fatalf("ValidateRuleNames with trailer: %v", err)
	}

	ref, err := Parse([]byte("start: NAME\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateReferences(ref, nil); err == nil || !strings.Contains(err.Error(), "Dangling reference to rule 'NAME'") {
		t.Fatalf("ValidateReferences(nil tokens) = %v, want dangling reference", err)
	}
	tokens, err := ParseTokens([]byte("NAME\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateReferences(ref, tokens); err != nil {
		t.Fatalf("ValidateReferences with NAME token: %v", err)
	}

	badVar, err := Parse([]byte("start: _x=y\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateReferences(badVar, nil); err == nil || !strings.Contains(err.Error(), "Variable names cannot start with underscore: '_x'") {
		t.Fatalf("ValidateReferences variable name = %v, want underscore error", err)
	}
}

// TestParseTokens checks the Grammar/Tokens parser against the carried file
// and small synthetic cases.
func TestParseTokens(t *testing.T) {
	data, err := os.ReadFile("../../Grammar/Tokens")
	if err != nil {
		t.Fatal(err)
	}
	defs, err := ParseTokens(data)
	if err != nil {
		t.Fatalf("ParseTokens: %v", err)
	}
	if len(defs.All) != 69 {
		t.Errorf("token definitions = %d, want 69", len(defs.All))
	}
	if len(defs.Exact) != 48 {
		t.Errorf("exact tokens = %d, want 48", len(defs.Exact))
	}
	if len(defs.NonExact) != 21 {
		t.Errorf("non-exact tokens = %d, want 21", len(defs.NonExact))
	}
	for _, name := range []string{"ENDMARKER", "NAME", "NUMBER", "STRING", "NEWLINE", "INDENT", "DEDENT", "OP", "COMMENT", "NL", "FSTRING_START", "TSTRING_END"} {
		if !defs.HasName(name) {
			t.Errorf("HasName(%q) = false, want true", name)
		}
	}
	if defs.HasName("NO_SUCH_TOKEN") {
		t.Error("HasName(NO_SUCH_TOKEN) = true, want false")
	}
	if got := defs.Exact["("]; got != 7 {
		t.Errorf("exact index of ( = %d, want 7", got)
	}
	if len(defs.All) > 7 && defs.All[7] != "LPAR" {
		t.Errorf("All[7] = %q, want LPAR", defs.All[7])
	}
	if !defs.NonExact["OP"] {
		t.Error("OP should be non-exact")
	}

	small, err := ParseTokens([]byte("# comment\nA\nB '('\n\n"))
	if err != nil {
		t.Fatalf("ParseTokens(small): %v", err)
	}
	if !reflect.DeepEqual(small.All, []string{"A", "B"}) {
		t.Errorf("small All = %v, want [A B]", small.All)
	}
	if small.Exact["("] != 1 || !small.NonExact["A"] || !small.HasName("B") {
		t.Errorf("small definitions = %+v", small)
	}
	_, err = ParseTokens([]byte("A B C\n"))
	if err == nil || !strings.Contains(err.Error(), "Unexpected line found in Tokens file: A B C") {
		t.Fatalf("ParseTokens(bad) = %v, want unexpected line error", err)
	}
}

// TestComputeNullables checks pegen's nullable rules and the order-dependent
// visited short circuit of NullableVisitor.
func TestComputeNullables(t *testing.T) {
	g, err := Parse([]byte("a: 'x'?\nb: a\nc: b\n"))
	if err != nil {
		t.Fatal(err)
	}
	rules, items := ComputeNullables(g.Rules)
	if len(rules) != 1 || len(items) != 1 {
		t.Fatalf("nullable rules=%d items=%d, want 1 and 1", len(rules), len(items))
	}
	a, _ := g.Rule("a")
	if !rules[a] {
		t.Error("rule a is not marked nullable, want nullable")
	}
	for name, r := range map[string]*Rule{"b": mustRule(t, g, "b"), "c": mustRule(t, g, "c")} {
		if rules[r] {
			t.Errorf("rule %s is marked nullable, want non-nullable by the visited quirk", name)
		}
	}

	rev, err := Parse([]byte("b: a\na: 'x'?\n"))
	if err != nil {
		t.Fatal(err)
	}
	rules, items = ComputeNullables(rev.Rules)
	if len(rules) != 2 || len(items) != 2 {
		t.Fatalf("reversed nullable rules=%d items=%d, want 2 and 2", len(rules), len(items))
	}
	for _, name := range []string{"a", "b"} {
		if !rules[mustRule(t, rev, name)] {
			t.Errorf("reversed rule %s is not marked nullable", name)
		}
	}
}

// mustRule returns the named rule or fails the test.
func mustRule(t *testing.T, g *Grammar, name string) *Rule {
	t.Helper()
	r, ok := g.Rule(name)
	if !ok {
		t.Fatalf("rule %s missing", name)
	}
	return r
}

// TestComputeFirstSets checks the first-set calculator on nullable,
// optional, negative-lookahead and recursive grammars.
func TestComputeFirstSets(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want map[string][]string
	}{
		{
			name: "alternatives and references",
			src:  "start: a b\na: 'x' | 'y'\nb: 'z'\n",
			want: map[string][]string{
				"start": {"'x'", "'y'"},
				"a":     {"'x'", "'y'"},
				"b":     {"'z'"},
			},
		},
		{
			name: "optional continues the first set",
			src:  "start: a? 'q'\na: 'p'\n",
			want: map[string][]string{
				"start": {"'p'", "'q'"},
				"a":     {"'p'"},
			},
		},
		{
			name: "negative lookahead removes terminals",
			src:  "start: !'x' 'y'\n",
			want: map[string][]string{
				"start": {"'y'"},
			},
		},
		{
			name: "nullable rule contributes the empty string",
			src:  "a: 'x'?\n",
			want: map[string][]string{
				"a": {"", "'x'"},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse([]byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}
			got := ComputeFirstSets(g)
			canon := map[string][]string{}
			for name, set := range got {
				list := make([]string, 0, len(set))
				for term := range set {
					list = append(list, term)
				}
				sort.Strings(list)
				canon[name] = list
			}
			if !reflect.DeepEqual(canon, tc.want) {
				t.Fatalf("first sets = %v, want %v", canon, tc.want)
			}
		})
	}
}

// TestStronglyConnectedComponentsAndCycles checks the SCC and cycle routines.
func TestStronglyConnectedComponentsAndCycles(t *testing.T) {
	edges := map[string]map[string]bool{
		"a": {"b": true},
		"b": {"a": true},
		"c": {"c": true},
		"d": {},
	}
	sccs := StronglyConnectedComponents([]string{"a", "b", "c", "d"}, edges)
	want := [][]string{{"a", "b"}, {"c"}, {"d"}}
	if !reflect.DeepEqual(sccs, want) {
		t.Fatalf("SCCs = %v, want %v", sccs, want)
	}
	scc := map[string]bool{"a": true, "b": true}
	cycles := FindCyclesInSCC(edges, scc, "a")
	if len(cycles) != 1 || !reflect.DeepEqual(cycles[0], []string{"a", "b", "a"}) {
		t.Fatalf("cycles = %v, want [[a b a]]", cycles)
	}
}

// TestComputeLeftRecursives checks direct, indirect and un-leadable cycles.
func TestComputeLeftRecursives(t *testing.T) {
	g, err := Parse([]byte("a: a 'x' | 'y'\nb: c\nc: b 'z' | 'w'\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ComputeLeftRecursives(g); err != nil {
		t.Fatalf("ComputeLeftRecursives: %v", err)
	}
	for _, name := range []string{"a", "b", "c"} {
		r := mustRule(t, g, name)
		if !r.LeftRecursive {
			t.Errorf("rule %s LeftRecursive = false, want true", name)
		}
	}
	if !mustRule(t, g, "a").Leader {
		t.Error("rule a Leader = false, want true")
	}
	if !mustRule(t, g, "b").Leader || mustRule(t, g, "c").Leader {
		t.Error("cycle b/c leader should be b only (min of the candidates)")
	}

	bad, err := Parse([]byte("a: b\nb: a | c\nc: d\nd: c | a\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ComputeLeftRecursives(bad); err == nil || !strings.Contains(err.Error(), "no leadership candidate") {
		t.Fatalf("ComputeLeftRecursives(no leader) = %v, want no leadership candidate", err)
	}

	var ge *GrammarError
	dup, err := Parse([]byte("a: x\na: y\n"))
	if err == nil || !errors.As(err, &ge) {
		t.Fatalf("duplicate rule parse = %v (want *GrammarError), and dup=%v", err, dup)
	}
}

// TestAnalysisOnPythonGrammar checks first sets and left recursion on the
// carried python.gram against measurements from CPython pegen (2026-12-30).
func TestAnalysisOnPythonGrammar(t *testing.T) {
	src, err := os.ReadFile("../../Grammar/python.gram")
	if err != nil {
		t.Fatal(err)
	}
	g, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	first := ComputeFirstSets(g)
	if len(first) != 278 {
		t.Errorf("first-set entries = %d, want 278", len(first))
	}
	wantDotted := map[string]bool{"NAME": true}
	if got := first["dotted_name"]; !reflect.DeepEqual(got, wantDotted) {
		t.Errorf("first[dotted_name] = %v, want %v", got, wantDotted)
	}
	expr := first["expression"]
	for _, term := range []string{"NAME", "NUMBER", "'lambda'", "'not'"} {
		if !expr[term] {
			t.Errorf("first[expression] missing %q: %v", term, expr)
		}
	}
	if _, _, err := ComputeLeftRecursives(g); err != nil {
		t.Fatalf("ComputeLeftRecursives: %v", err)
	}
	var lr, leaders []string
	for _, r := range g.Rules {
		if r.LeftRecursive {
			lr = append(lr, r.Name)
		}
		if r.Leader {
			leaders = append(leaders, r.Name)
		}
	}
	sort.Strings(lr)
	sort.Strings(leaders)
	wantLR := []string{
		"attr", "bitwise_and", "bitwise_or", "bitwise_xor", "dotted_name",
		"name_or_attr", "primary", "shift_expr", "sum", "t_primary", "term",
	}
	wantLeaders := []string{
		"attr", "bitwise_and", "bitwise_or", "bitwise_xor", "dotted_name",
		"primary", "shift_expr", "sum", "t_primary", "term",
	}
	if !reflect.DeepEqual(lr, wantLR) {
		t.Errorf("left-recursive rules = %v, want %v", lr, wantLR)
	}
	if !reflect.DeepEqual(leaders, wantLeaders) {
		t.Errorf("leader rules = %v, want %v", leaders, wantLeaders)
	}
}
