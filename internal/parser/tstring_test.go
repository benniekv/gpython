// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// Tests for phase 31 (PEP 750 t-strings) on the production pegen path: the
// CPython 3.15 TSTRING_START/TSTRING_MIDDLE/TSTRING_END token stream, the
// TemplateStr/Interpolation AST shape and positions, the scanner metadata and
// Interpolation.str rules, prefix legality and CPython 3.15.2's exact
// SyntaxError texts and ranges.  Every expectation was measured with python3.15
// (3.15.2 and 3.15.3 agree byte for byte) on 2026-12-30.

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// tstringStartToken builds a TSTRING_START token for the action unit tests.
func tstringStartToken(text string) pegenrt.Token {
	return pegenrt.Token{Kind: "TSTRING_START", Text: text, Line: 1, Col: 1}
}

// TestPegTStringTokenStream checks the token kinds, texts and start positions
// against CPython 3.15's tokenizer output.
func TestPegTStringTokenStream(t *testing.T) {
	cases := []struct {
		src  string
		want []fpepToken
	}{
		{
			src: `t"a{x}b{y}c"`,
			want: []fpepToken{
				{"TSTRING_START", `t"`, 1, 1},
				{"TSTRING_MIDDLE", "a", 1, 3},
				{"OP", "{", 1, 4},
				{"NAME", "x", 1, 5},
				{"OP", "}", 1, 6},
				{"TSTRING_MIDDLE", "b", 1, 7},
				{"OP", "{", 1, 8},
				{"NAME", "y", 1, 9},
				{"OP", "}", 1, 10},
				{"TSTRING_MIDDLE", "c", 1, 11},
				{"TSTRING_END", `"`, 1, 12},
			},
		},
		{
			src: `t"{x!r:>10}"`,
			want: []fpepToken{
				{"TSTRING_START", `t"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", "!", 1, 5},
				{"NAME", "r", 1, 6},
				{"OP", ":", 1, 7},
				{"TSTRING_MIDDLE", ">10", 1, 8},
				{"OP", "}", 1, 11},
				{"TSTRING_END", `"`, 1, 12},
			},
		},
		{
			src: `tr"a\n{x}"`,
			want: []fpepToken{
				{"TSTRING_START", `tr"`, 1, 1},
				{"TSTRING_MIDDLE", `a\n`, 1, 4},
				{"OP", "{", 1, 7},
				{"NAME", "x", 1, 8},
				{"OP", "}", 1, 9},
				{"TSTRING_END", `"`, 1, 10},
			},
		},
		{
			src: `t"a{{b}}c"`,
			want: []fpepToken{
				{"TSTRING_START", `t"`, 1, 1},
				{"TSTRING_MIDDLE", "a{", 1, 3},
				{"TSTRING_MIDDLE", "b}", 1, 6},
				{"TSTRING_MIDDLE", "c", 1, 9},
				{"TSTRING_END", `"`, 1, 10},
			},
		},
		{
			src: `t"{x:}"`,
			want: []fpepToken{
				{"TSTRING_START", `t"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", ":", 1, 5},
				{"TSTRING_MIDDLE", "", 1, 6},
				{"OP", "}", 1, 6},
				{"TSTRING_END", `"`, 1, 7},
			},
		},
		{
			src: `t"{x:{w}.{p}f}"`,
			want: []fpepToken{
				{"TSTRING_START", `t"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", ":", 1, 5},
				{"OP", "{", 1, 6},
				{"NAME", "w", 1, 7},
				{"OP", "}", 1, 8},
				{"TSTRING_MIDDLE", ".", 1, 9},
				{"OP", "{", 1, 10},
				{"NAME", "p", 1, 11},
				{"OP", "}", 1, 12},
				{"TSTRING_MIDDLE", "f", 1, 13},
				{"OP", "}", 1, 14},
				{"TSTRING_END", `"`, 1, 15},
			},
		},
		{
			src: `t"""a{x}b"""`,
			want: []fpepToken{
				{"TSTRING_START", `t"""`, 1, 1},
				{"TSTRING_MIDDLE", "a", 1, 5},
				{"OP", "{", 1, 6},
				{"NAME", "x", 1, 7},
				{"OP", "}", 1, 8},
				{"TSTRING_MIDDLE", "b", 1, 9},
				{"TSTRING_END", `"""`, 1, 10},
			},
		},
	}
	for _, test := range cases {
		got := fpepTokens(t, test.src)
		if len(got) != len(test.want) {
			t.Errorf("%q: got %d tokens %+v, want %d %+v", test.src, len(got), got, len(test.want), test.want)
			continue
		}
		for i := range test.want {
			if got[i] != test.want[i] {
				t.Errorf("%q: token %d = %+v, want %+v", test.src, i, got[i], test.want[i])
			}
		}
	}
}

// tstringBody parses src in eval mode and returns its expression body.
func tstringBody(t *testing.T, src string) ast.Expr {
	t.Helper()
	mod, err := ParseString(src, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(%q): %v", src, err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("ParseString(%q) module = %T, want *ast.Expression", src, mod)
	}
	return expr.Body
}

// tstringProbes builds the TemplateStr body of src.
func tstringProbes(t *testing.T, src string) *ast.TemplateStr {
	t.Helper()
	body := tstringBody(t, src)
	tstr, ok := body.(*ast.TemplateStr)
	if !ok {
		t.Fatalf("ParseString(%q) body = %T, want *ast.TemplateStr", src, body)
	}
	return tstr
}

// tstringPos checks a position.
func tstringPos(t *testing.T, label string, got ast.Pos, line, col int) {
	t.Helper()
	if got.Lineno != line || got.ColOffset != col {
		t.Errorf("%s pos = %d:%d, want %d:%d", label, got.Lineno, got.ColOffset, line, col)
	}
}

// TestPegTStringASTShapeAndPositions checks the measured TemplateStr and
// Interpolation fields and positions for every probe in the brief, plus the
// upper-case prefix and triple-quoted forms.
func TestPegTStringASTShapeAndPositions(t *testing.T) {
	// t"abc{x}def"
	tstr := tstringProbes(t, `t"abc{x}def"`)
	tstringPos(t, "TemplateStr", tstr.Pos, 1, 0)
	if len(tstr.Values) != 3 {
		t.Fatalf("t\"abc{x}def\" Values = %d, want 3", len(tstr.Values))
	}
	if got := tstr.Values[0].(*ast.Str).S; got != "abc" {
		t.Errorf("Values[0] = %q, want abc", got)
	}
	tstringPos(t, "Values[0]", tstr.Values[0].(*ast.Str).Pos, 1, 2)
	interp := tstr.Values[1].(*ast.Interpolation)
	tstringPos(t, "Interpolation", interp.Pos, 1, 5)
	if interp.Str != "x" || interp.Conversion != -1 || interp.FormatSpec != nil {
		t.Errorf("Interpolation = %+v, want str=x conversion=-1 spec=nil", interp)
	}
	if name, ok := interp.Value.(*ast.Name); !ok || string(name.Id) != "x" {
		t.Errorf("Interpolation.Value = %#v, want Name(x)", interp.Value)
	} else {
		tstringPos(t, "Name", name.Pos, 1, 6)
	}
	if got := tstr.Values[2].(*ast.Str).S; got != "def" {
		t.Errorf("Values[2] = %q, want def", got)
	}
	tstringPos(t, "Values[2]", tstr.Values[2].(*ast.Str).Pos, 1, 8)

	// T"a{b}": upper-case prefix.
	upper := tstringProbes(t, `T"a{b}"`)
	tstringPos(t, "T TemplateStr", upper.Pos, 1, 0)
	if len(upper.Values) != 2 {
		t.Fatalf("T\"a{b}\" Values = %d, want 2", len(upper.Values))
	}
	tstringPos(t, "T Interpolation", upper.Values[1].(*ast.Interpolation).Pos, 1, 3)

	// t"{x!r:>10}"
	conv := tstringProbes(t, `t"{x!r:>10}"`)
	cinterp := conv.Values[0].(*ast.Interpolation)
	tstringPos(t, "conv Interpolation", cinterp.Pos, 1, 2)
	if cinterp.Conversion != int('r') {
		t.Errorf("conv Conversion = %d, want %d", cinterp.Conversion, int('r'))
	}
	spec, ok := cinterp.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("conv FormatSpec = %T, want *ast.JoinedStr", cinterp.FormatSpec)
	}
	tstringPos(t, "conv FormatSpec", spec.Pos, 1, 6)

	// t"{x:>{w}}"
	nested := tstringProbes(t, `t"{x:>{w}}"`)
	ninterp := nested.Values[0].(*ast.Interpolation)
	nspec := ninterp.FormatSpec.(*ast.JoinedStr)
	tstringPos(t, "nested FormatSpec", nspec.Pos, 1, 4)
	if len(nspec.Values) != 2 {
		t.Fatalf("nested spec Values = %d, want 2", len(nspec.Values))
	}
	if _, ok := nspec.Values[1].(*ast.FormattedValue); !ok {
		t.Errorf("nested spec value = %T, want *ast.FormattedValue", nspec.Values[1])
	}

	// t"" and (t"a{x}")
	if empty := tstringProbes(t, `t""`); len(empty.Values) != 0 {
		t.Errorf("t\"\" Values = %#v, want none", empty.Values)
	}
	if paren := tstringProbes(t, `(t"a{x}")`); len(paren.Values) != 2 {
		t.Errorf("(t\"a{x}\") Values = %d, want 2", len(paren.Values))
	}
}

// TestPegTStringDebugAndConcatenation checks debug metadata, adjacent
// t-string folding and the measured Interpolation.str values.
func TestPegTStringDebugAndConcatenation(t *testing.T) {
	cases := []struct {
		src      string
		wantStrs []string
		wantStr  string
		wantConv int
	}{
		{`t"{x=}"`, []string{"x="}, "x", int('r')},
		{`t"{ x = }"`, []string{" x = "}, " x ", int('r')},
		{`t"{ x }"`, nil, " x ", -1},
		{`t"{x=:>10}"`, []string{"x="}, "x", -1},
		{"t\"\"\"{x # c\n=}\"\"\"", []string{"x \n="}, "x \n", int('r')},
		{"t\"{x # c\n}\"", nil, "x \n", -1},
		{`t"{x=!r}"`, []string{"x="}, "x", int('r')},
	}
	for _, test := range cases {
		tstr := tstringProbes(t, test.src)
		if test.wantStrs == nil {
			if len(tstr.Values) != 1 {
				t.Errorf("%q: Values = %d, want 1", test.src, len(tstr.Values))
				continue
			}
		} else {
			if len(tstr.Values) != 2 {
				t.Errorf("%q: Values = %d, want 2", test.src, len(tstr.Values))
				continue
			}
			if got := string(tstr.Values[0].(*ast.Str).S); got != test.wantStrs[0] {
				t.Errorf("%q: debug Constant = %q, want %q", test.src, got, test.wantStrs[0])
			}
		}
		interp, ok := tstr.Values[len(tstr.Values)-1].(*ast.Interpolation)
		if !ok {
			t.Errorf("%q: last value = %T, want *ast.Interpolation", test.src, tstr.Values[len(tstr.Values)-1])
			continue
		}
		if interp.Str != test.wantStr {
			t.Errorf("%q: Str = %q, want %q", test.src, interp.Str, test.wantStr)
		}
		if interp.Conversion != test.wantConv {
			t.Errorf("%q: Conversion = %d, want %d", test.src, interp.Conversion, test.wantConv)
		}
	}

	adjacent := tstringProbes(t, `t"a" t"b"`)
	if len(adjacent.Values) != 1 || string(adjacent.Values[0].(*ast.Str).S) != "ab" {
		t.Errorf("adjacent t-strings Values = %#v, want one 'ab'", adjacent.Values)
	}
	tstringPos(t, "adjacent piece", adjacent.Values[0].(*ast.Str).Pos, 1, 2)
	more := tstringProbes(t, `t"a{x}b" t"c"`)
	if len(more.Values) != 3 {
		t.Fatalf("t\"a{x}b\" t\"c\" Values = %d, want 3", len(more.Values))
	}
	if got := string(more.Values[2].(*ast.Str).S); got != "bc" {
		t.Errorf("folded trailing piece = %q, want bc", got)
	}
	if _, ok := more.Values[1].(*ast.Interpolation); !ok {
		t.Errorf("middle value = %T, want *ast.Interpolation", more.Values[1])
	}
}

// TestPegTStringPrefixes checks the legal t-string prefixes against CPython
// 3.15: t, T and every combination of one r/R with one t/T.
func TestPegTStringPrefixes(t *testing.T) {
	for _, prefix := range []string{"t", "T", "tr", "rt", "tR", "Tr", "TR", "rT", "Rt", "RT"} {
		src := prefix + `"a"`
		toks := fpepTokens(t, src)
		if len(toks) != 3 || toks[0].kind != "TSTRING_START" || toks[0].text != prefix+`"` {
			t.Errorf("prefix %q tokens = %+v, want TSTRING_START %q", prefix, toks, prefix+`"`)
			continue
		}
		if toks[1].kind != "TSTRING_MIDDLE" || toks[2].kind != "TSTRING_END" {
			t.Errorf("prefix %q tokens = %+v, want TSTRING_MIDDLE and TSTRING_END", prefix, toks)
		}
		body := tstringBody(t, src)
		tstr, ok := body.(*ast.TemplateStr)
		if !ok || len(tstr.Values) != 1 || string(tstr.Values[0].(*ast.Str).S) != "a" {
			t.Errorf("prefix %q body = %#v, want TemplateStr with 'a'", prefix, body)
		}
	}
	// An f-string prefix never becomes a t-string and vice versa.
	for _, src := range []string{`f"a"`, `rf"a"`, `fr"a"`} {
		toks := fpepTokens(t, src)
		if len(toks) == 0 || toks[0].kind != "FSTRING_START" {
			t.Errorf("%q tokens = %+v, want FSTRING_START", src, toks)
		}
	}
}

// TestPegTStringRawAndEscapes checks raw middle text, decoded escapes and
// doubled braces in the AST.
func TestPegTStringRawAndEscapes(t *testing.T) {
	raw := tstringProbes(t, `tr"a\n{x}"`)
	if got := string(raw.Values[0].(*ast.Str).S); got != `a\n` {
		t.Errorf(`raw middle = %q, want a\n`, got)
	}
	decoded := tstringProbes(t, `t"a\n{x}"`)
	if got := string(decoded.Values[0].(*ast.Str).S); got != "a\n" {
		t.Errorf("decoded middle = %q, want newline", got)
	}
	braces := tstringProbes(t, `t"a{{b}}c"`)
	if len(braces.Values) != 1 || string(braces.Values[0].(*ast.Str).S) != "a{b}c" {
		t.Errorf("doubled braces Values = %#v, want one 'a{b}c'", braces.Values)
	}
	rawSpec := tstringProbes(t, `tr"{x:\n}"`)
	spec := rawSpec.Values[0].(*ast.Interpolation).FormatSpec.(*ast.JoinedStr)
	if len(spec.Values) != 1 || string(spec.Values[0].(*ast.Str).S) != `\n` {
		t.Errorf("raw spec Values = %#v, want one backslash-n", spec.Values)
	}
}
