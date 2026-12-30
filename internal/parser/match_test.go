// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 25 pegen pattern actions: every grammar rule of the
// match statement builds the CPython 3.15 AST node, match/case remain usable
// as ordinary names, the previously classified match/pattern error probes now
// match CPython 3.15.2's SyntaxError type, text and positions, and the
// complex-literal real/imaginary checks match CPython's messages and ranges.

package parser

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestParseMatchForms parses every match statement and pattern rule form and
// checks the AST node it produces.
func TestParseMatchForms(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		cases int
	}{
		{"literal_number", "match x:\n    case 1:\n        pass\n", 1},
		{"literal_neg", "match x:\n    case -1:\n        pass\n", 1},
		{"literal_pos", "match x:\n    case +1:\n        pass\n", 1},
		{"literal_complex_add", "match x:\n    case 1 + 2j:\n        pass\n", 1},
		{"literal_complex_sub", "match x:\n    case 1.0 - 2j:\n        pass\n", 1},
		{"literal_string", "match x:\n    case \"s\" \"t\":\n        pass\n", 1},
		{"literal_bytes", "match x:\n    case b\"b\":\n        pass\n", 1},
		{"literal_none", "match x:\n    case None:\n        pass\n", 1},
		{"literal_true", "match x:\n    case True:\n        pass\n", 1},
		{"literal_false", "match x:\n    case False:\n        pass\n", 1},
		{"capture", "match x:\n    case y:\n        pass\n", 1},
		{"wildcard", "match x:\n    case _:\n        pass\n", 1},
		{"value", "match x:\n    case a.b.c:\n        pass\n", 1},
		{"group", "match x:\n    case (1):\n        pass\n", 1},
		{"as", "match x:\n    case 1 as y:\n        pass\n", 1},
		{"or", "match x:\n    case 1 | 2 | 3:\n        pass\n", 1},
		{"sequence_empty_list", "match x:\n    case []:\n        pass\n", 1},
		{"sequence_list", "match x:\n    case [1, 2]:\n        pass\n", 1},
		{"sequence_empty_tuple", "match x:\n    case ():\n        pass\n", 1},
		{"sequence_tuple", "match x:\n    case (1, 2):\n        pass\n", 1},
		{"sequence_open", "match x:\n    case a, b:\n        pass\n", 1},
		{"sequence_single_open", "match x:\n    case a,:\n        pass\n", 1},
		{"star_named", "match x:\n    case [*rest]:\n        pass\n", 1},
		{"star_wild", "match x:\n    case [*_]:\n        pass\n", 1},
		{"mapping_empty", "match x:\n    case {}:\n        pass\n", 1},
		{"mapping_rest", "match x:\n    case {**r}:\n        pass\n", 1},
		{"mapping_items", "match x:\n    case {\"a\": 1, 2: y}:\n        pass\n", 1},
		{"mapping_items_rest", "match x:\n    case {\"a\": 1, **r}:\n        pass\n", 1},
		{"mapping_keys", "match x:\n    case {None: 1, True: 2, False: 3, a.b: 4}:\n        pass\n", 1},
		{"class_empty", "match x:\n    case C():\n        pass\n", 1},
		{"class_pos", "match x:\n    case C(1, a):\n        pass\n", 1},
		{"class_kw", "match x:\n    case C(a=1, b=y):\n        pass\n", 1},
		{"class_both", "match x:\n    case C(1, a=2):\n        pass\n", 1},
		{"subject_tuple", "match x, y:\n    case _:\n        pass\n", 1},
		{"guard", "match x:\n    case 1 if x > 0:\n        pass\n", 1},
		{"multiple_cases", "match x:\n    case 1:\n        pass\n    case _:\n        pass\n", 2},
	}
	for _, tc := range tests {
		mod, err := ParseString(tc.src, pytypes.ExecMode)
		if err != nil {
			t.Errorf("%s: ParseString(%q) failed: %v", tc.name, tc.src, err)
			continue
		}
		m, ok := mod.(*ast.Module)
		if !ok || len(m.Body) != 1 {
			t.Errorf("%s: module = %#v, want one statement", tc.name, mod)
			continue
		}
		match, ok := m.Body[0].(*ast.Match)
		if !ok {
			t.Errorf("%s: statement = %T, want *ast.Match", tc.name, m.Body[0])
			continue
		}
		if len(match.Cases) != tc.cases {
			t.Errorf("%s: cases = %d, want %d", tc.name, len(match.Cases), tc.cases)
		}
		if match.GetLineno() != 1 || match.GetColOffset() != 0 {
			t.Errorf("%s: Match position = %d:%d, want 1:0", tc.name, match.GetLineno(), match.GetColOffset())
		}
	}

	// Check a few concrete shapes the table cannot cover.
	mod, err := ParseString("match x:\n    case a.b.c:\n        pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("value pattern parse failed: %v", err)
	}
	mv := mod.(*ast.Module).Body[0].(*ast.Match).Cases[0].Pattern.(*ast.MatchValue)
	attr, ok := mv.Value.(*ast.Attribute)
	if !ok || attr.Attr != "c" {
		t.Fatalf("value pattern = %#v, want Attribute(..., 'c')", mv.Value)
	}
	inner, ok := attr.Value.(*ast.Attribute)
	if !ok || inner.Attr != "b" {
		t.Errorf("nested value attribute = %#v, want Attribute(..., 'b')", attr.Value)
	}

	mod, err = ParseString("match x:\n    case \"s\" \"t\":\n        pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("string pattern parse failed: %v", err)
	}
	ms := mod.(*ast.Module).Body[0].(*ast.Match).Cases[0].Pattern.(*ast.MatchValue)
	if s, ok := ms.Value.(*ast.Str); !ok || s.S != "st" {
		t.Errorf("concatenated string pattern = %#v, want Str('st')", ms.Value)
	}

	mod, err = ParseString("match x:\n    case {\"a\": 1, 2: y}:\n        pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("mapping item parse failed: %v", err)
	}
	mp := mod.(*ast.Module).Body[0].(*ast.Match).Cases[0].Pattern.(*ast.MatchMapping)
	if len(mp.Keys) != 2 || len(mp.Patterns) != 2 {
		t.Fatalf("mapping keys/patterns = %d/%d, want 2/2", len(mp.Keys), len(mp.Patterns))
	}
	if n, ok := mp.Keys[1].(*ast.Num); !ok || n.N != pytypes.Int(2) {
		t.Errorf("mapping key[1] = %#v, want Num(2)", mp.Keys[1])
	}
	if _, ok := mp.Patterns[1].(*ast.MatchAs); !ok {
		t.Errorf("mapping pattern[1] = %T, want *ast.MatchAs", mp.Patterns[1])
	}

	mod, err = ParseString("match x:\n    case C(1, a=2):\n        pass\n", pytypes.ExecMode)
	if err != nil {
		t.Fatalf("class pattern parse failed: %v", err)
	}
	mc := mod.(*ast.Module).Body[0].(*ast.Match).Cases[0].Pattern.(*ast.MatchClass)
	if len(mc.Patterns) != 1 || len(mc.KwdAttrs) != 1 || len(mc.KwdPatterns) != 1 || mc.KwdAttrs[0] != "a" {
		t.Errorf("class pattern = %#v", mc)
	}
}

// TestParseMatchSoftKeywords checks that match and case remain ordinary
// names outside a match statement.
func TestParseMatchSoftKeywords(t *testing.T) {
	sources := []string{
		"match = 1\ncase = 2\nmatch = match + case\n",
		"def match(case):\n    return case\nmatch(1)\n",
		"match, case = 1, 2\n",
		"class match:\n    pass\ncase = match()\n",
		"match = {'match': 'case'}\n",
	}
	for _, src := range sources {
		mod, err := ParseString(src, pytypes.ExecMode)
		if err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
			continue
		}
		m, ok := mod.(*ast.Module)
		if !ok {
			t.Errorf("ParseString(%q) = %T, want *ast.Module", src, mod)
			continue
		}
		for _, stmt := range m.Body {
			if _, isMatch := stmt.(*ast.Match); isMatch {
				t.Errorf("ParseString(%q) built a Match statement from ordinary names", src)
			}
		}
	}
}

// matchErrorProbe is one CPython 3.15.2 error measurement.
type matchErrorProbe struct {
	id              string
	src             string
	errType         pegenrt.ErrType
	msg             string
	line, off       int
	endLine, endOff int
}

// TestParseMatchErrorProbes checks the match/pattern error probes that phase
// 91 recorded as classified deviations: the parser actions now build pattern
// nodes so the invalid_* rules run and match CPython 3.15.2's error types,
// messages and positions exactly.
func TestParseMatchErrorProbes(t *testing.T) {
	probes := []matchErrorProbe{
		{"invalid_match_stmt0", "match x\n", pegenrt.SyntaxErr, "expected ':'", 1, 8, 1, 9},
		{"invalid_match_stmt1", "match x:\npass\n", pegenrt.IndentationErr,
			"expected an indented block after 'match' statement on line 1", 2, 1, 2, 5},
		{"invalid_match_stmt2", "case 1:\n    pass\n", pegenrt.SyntaxErr,
			"case statement must be inside match statement", 1, 1, 1, 8},
		{"invalid_case_block0", "match x:\n    case 1\n        pass\n", pegenrt.SyntaxErr,
			"expected ':'", 2, 11, 2, 12},
		{"invalid_case_block1", "match x:\n    case 1:\n    pass\n", pegenrt.IndentationErr,
			"expected an indented block after 'case' statement on line 2", 3, 5, 3, 9},
		{"invalid_as_pattern0", "match x:\n    case 1 as _:\n        pass\n", pegenrt.SyntaxErr,
			"cannot use '_' as a target", 2, 15, 2, 16},
		{"invalid_as_pattern1", "match x:\n    case 1 as 1 + 2:\n        pass\n", pegenrt.SyntaxErr,
			"cannot use expression as pattern target", 2, 15, 2, 20},
		{"invalid_class_pattern", "match x:\n    case C(a=1, 2):\n        pass\n", pegenrt.SyntaxErr,
			"positional patterns follow keyword patterns", 2, 17, 2, 18},
		{"invalid_mapping_pattern", "match x:\n    case {**rest, 1: 2}:\n        pass\n", pegenrt.SyntaxErr,
			"double star pattern must be the last (right-most) subpattern in the mapping pattern", 2, 13, 2, 17},
	}
	for _, probe := range probes {
		_, _, ok, err := ParsePegAST([]byte(probe.src))
		if err == nil || ok {
			t.Errorf("%s: ParsePegAST(%q) ok=%v err=%v, want error %q",
				probe.id, probe.src, ok, err, probe.msg)
			continue
		}
		se, is := err.(*pegenrt.SyntaxError)
		if !is {
			t.Errorf("%s: error %T %v, want *pegenrt.SyntaxError", probe.id, err, err)
			continue
		}
		if se.Type != probe.errType || se.Message != probe.msg ||
			se.Line != probe.line || se.Col != probe.off ||
			se.EndLine != probe.endLine || se.EndCol != probe.endOff {
			t.Errorf("%s: got %s %q %d:%d-%d:%d, want %s %q %d:%d-%d:%d",
				probe.id, se.Type, se.Message, se.Line, se.Col, se.EndLine, se.EndCol,
				probe.errType, probe.msg, probe.line, probe.off, probe.endLine, probe.endOff)
		}
	}
}

// TestMatchHelperNormalization checks the normalisation helpers used by the
// match actions for every binding shape they accept (nil, typed slices,
// []any and single values) and the defensive fallbacks.
func TestMatchHelperNormalization(t *testing.T) {
	pat := &ast.MatchAs{Name: "x"}
	if got := actPattern(pat); got != pat {
		t.Errorf("actPattern(pattern) = %#v, want the pattern", got)
	}
	if got := actPattern("not a pattern"); got != nil {
		t.Errorf("actPattern(string) = %#v, want nil", got)
	}
	if got := actPatternList(nil); got != nil {
		t.Errorf("actPatternList(nil) = %#v, want nil", got)
	}
	if got := actPatternList([]ast.Pattern{pat}); len(got) != 1 || got[0] != pat {
		t.Errorf("actPatternList([]ast.Pattern) = %#v", got)
	}
	if got := actPatternList([]any{pat, "bad"}); len(got) != 1 || got[0] != pat {
		t.Errorf("actPatternList([]any) = %#v, want one pattern", got)
	}
	if got := actPatternList(pat); len(got) != 1 || got[0] != pat {
		t.Errorf("actPatternList(single) = %#v", got)
	}
	if got := actPatternList(42); got != nil {
		t.Errorf("actPatternList(int) = %#v, want nil", got)
	}

	kase := &ast.MatchCase{Pattern: pat}
	if got := actMatchCaseList(nil); got != nil {
		t.Errorf("actMatchCaseList(nil) = %#v, want nil", got)
	}
	if got := actMatchCaseList([]*ast.MatchCase{kase}); len(got) != 1 || got[0] != kase {
		t.Errorf("actMatchCaseList([]*ast.MatchCase) = %#v", got)
	}
	if got := actMatchCaseList([]any{kase, nil}); len(got) != 1 || got[0] != kase {
		t.Errorf("actMatchCaseList([]any) = %#v", got)
	}
	if got := actMatchCaseList(kase); len(got) != 1 || got[0] != kase {
		t.Errorf("actMatchCaseList(single) = %#v", got)
	}
	if got := actMatchCaseList(42); got != nil {
		t.Errorf("actMatchCaseList(int) = %#v, want nil", got)
	}

	pair := &actKeyPatternPair{key: &ast.Name{Id: "k"}, pattern: pat}
	if got := actKeyPatternPairs(nil); got != nil {
		t.Errorf("actKeyPatternPairs(nil) = %#v, want nil", got)
	}
	if got := actKeyPatternPairs([]*actKeyPatternPair{pair}); len(got) != 1 || got[0] != pair {
		t.Errorf("actKeyPatternPairs([]*actKeyPatternPair) = %#v", got)
	}
	if got := actKeyPatternPairs([]any{pair, nil}); len(got) != 1 || got[0] != pair {
		t.Errorf("actKeyPatternPairs([]any) = %#v", got)
	}
	if got := actKeyPatternPairs(pair); len(got) != 1 || got[0] != pair {
		t.Errorf("actKeyPatternPairs(single) = %#v", got)
	}
	if got := actKeyPatternPairs(42); got != nil {
		t.Errorf("actKeyPatternPairs(int) = %#v, want nil", got)
	}
	if got := actPatternKeys([]*actKeyPatternPair{pair, nil}); len(got) != 1 || got[0] != pair.key {
		t.Errorf("actPatternKeys = %#v", got)
	}
	if got := actPatternPatterns([]*actKeyPatternPair{pair, nil}); len(got) != 1 || got[0] != pat {
		t.Errorf("actPatternPatterns = %#v", got)
	}
	if got := actPatternNames([]*actKeyPatternPair{pair, nil}); len(got) != 1 || got[0] != "k" {
		t.Errorf("actPatternNames = %#v", got)
	}
	if actTokenIsImaginary(pegenrt.Token{}) {
		t.Error("actTokenIsImaginary(empty) = true, want false")
	}
	if !actTokenIsImaginary(pegenrt.Token{Text: "1j"}) || !actTokenIsImaginary(pegenrt.Token{Text: "2J"}) {
		t.Error("actTokenIsImaginary did not recognise j/J literal")
	}
	if actTokenIsImaginary(pegenrt.Token{Text: "1.5"}) {
		t.Error("actTokenIsImaginary(real) = true, want false")
	}
}

// TestParseMatchComplexErrors checks CPython 3.15.2's "real number required in
// complex literal" and "imaginary number required in complex literal" errors
// from the real_number/imaginary_number actions, with their token ranges.
func TestParseMatchComplexErrors(t *testing.T) {
	probes := []matchErrorProbe{
		{"real_required", "match x:\n    case 1j + 2j: pass\n", pegenrt.SyntaxErr,
			"real number required in complex literal", 2, 10, 2, 12},
		{"imag_required", "match x:\n    case 1 + 2: pass\n", pegenrt.SyntaxErr,
			"imaginary number required in complex literal", 2, 14, 2, 15},
		{"real_required_neg", "match x:\n    case -1j + 2: pass\n", pegenrt.SyntaxErr,
			"real number required in complex literal", 2, 11, 2, 13},
	}
	for _, probe := range probes {
		_, _, ok, err := ParsePegAST([]byte(probe.src))
		if err == nil || ok {
			t.Errorf("%s: ParsePegAST(%q) ok=%v err=%v, want error %q",
				probe.id, probe.src, ok, err, probe.msg)
			continue
		}
		se, is := err.(*pegenrt.SyntaxError)
		if !is {
			t.Errorf("%s: error %T %v, want *pegenrt.SyntaxError", probe.id, err, err)
			continue
		}
		if se.Type != probe.errType || se.Message != probe.msg ||
			se.Line != probe.line || se.Col != probe.off ||
			se.EndLine != probe.endLine || se.EndCol != probe.endOff {
			t.Errorf("%s: got %s %q %d:%d-%d:%d, want %s %q %d:%d-%d:%d",
				probe.id, se.Type, se.Message, se.Line, se.Col, se.EndLine, se.EndCol,
				probe.errType, probe.msg, probe.line, probe.off, probe.endLine, probe.endOff)
		}
	}
}
