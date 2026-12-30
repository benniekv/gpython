// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// Tests for phase 29 (PEP 701 f-string formalisation) on the production pegen
// path: the CPython 3.15 FSTRING_START/FSTRING_MIDDLE/FSTRING_END token
// stream, nested same-quote f-strings, deep nesting, backslashes and comments
// in expressions, debug '=' literal positions, raw format specs, AST shape and
// positions, and CPython 3.15.2's exact SyntaxError texts and ranges.  Every
// expectation below was measured with python3.15 (3.15.2 and 3.15.3 agree
// byte for byte) on 2026-12-30.

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// fpepToken is one expected token of the pegen stream.
type fpepToken struct {
	kind string
	text string
	line int
	col  int
}

// fpepTokens collects the token stream without the trailing NEWLINE and
// ENDMARKER sentinels, which are not part of the f-string tokenisation.
func fpepTokens(t *testing.T, src string) []fpepToken {
	t.Helper()
	toks := pegTokenPairs(t, src)
	var out []fpepToken
	for _, tok := range toks {
		if tok.Kind == "NEWLINE" || tok.Kind == "ENDMARKER" {
			continue
		}
		out = append(out, fpepToken{kind: tok.Kind, text: tok.Text, line: tok.Line, col: tok.Col})
	}
	return out
}

// TestPegFStringPEP701TokenStream checks the token kinds, texts and start
// positions against CPython 3.15's tokenizer output, including the split
// FSTRING_MIDDLE pieces for doubled braces, empty format-spec middle tokens,
// and the absence of any scanner-injected debug FSTRING_MIDDLE.
func TestPegFStringPEP701TokenStream(t *testing.T) {
	cases := []struct {
		src  string
		want []fpepToken
	}{
		{
			src: `f"{x=}"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", "=", 1, 5},
				{"OP", "}", 1, 6},
				{"FSTRING_END", `"`, 1, 7},
			},
		},
		{
			src: `f"{x = }"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", "=", 1, 6},
				{"OP", "}", 1, 8},
				{"FSTRING_END", `"`, 1, 9},
			},
		},
		{
			src: `f"{{}}"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"FSTRING_MIDDLE", "{", 1, 3},
				{"FSTRING_MIDDLE", "}", 1, 5},
				{"FSTRING_END", `"`, 1, 7},
			},
		},
		{
			src: `f"a{{b}}c"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"FSTRING_MIDDLE", "a{", 1, 3},
				{"FSTRING_MIDDLE", "b}", 1, 6},
				{"FSTRING_MIDDLE", "c", 1, 9},
				{"FSTRING_END", `"`, 1, 10},
			},
		},
		{
			src: `f"{x:}"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", ":", 1, 5},
				{"FSTRING_MIDDLE", "", 1, 6},
				{"OP", "}", 1, 6},
				{"FSTRING_END", `"`, 1, 7},
			},
		},
		{
			src: `f"{x:{w}.{p}f}"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", ":", 1, 5},
				{"OP", "{", 1, 6},
				{"NAME", "w", 1, 7},
				{"OP", "}", 1, 8},
				{"FSTRING_MIDDLE", ".", 1, 9},
				{"OP", "{", 1, 10},
				{"NAME", "p", 1, 11},
				{"OP", "}", 1, 12},
				{"FSTRING_MIDDLE", "f", 1, 13},
				{"OP", "}", 1, 14},
				{"FSTRING_END", `"`, 1, 15},
			},
		},
		{
			src: "f\"{x # c\n}\"",
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"NAME", "x", 1, 4},
				{"OP", "}", 2, 1},
				{"FSTRING_END", `"`, 2, 2},
			},
		},
		{
			src: `f"{f"{x}"}"`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"OP", "{", 1, 3},
				{"FSTRING_START", `f"`, 1, 4},
				{"OP", "{", 1, 6},
				{"NAME", "x", 1, 7},
				{"OP", "}", 1, 8},
				{"FSTRING_END", `"`, 1, 9},
				{"OP", "}", 1, 10},
				{"FSTRING_END", `"`, 1, 11},
			},
		},
		{
			src: `f"\"a\""`,
			want: []fpepToken{
				{"FSTRING_START", `f"`, 1, 1},
				{"FSTRING_MIDDLE", `\"a\"`, 1, 3},
				{"FSTRING_END", `"`, 1, 8},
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

// fpepParseBody parses src in eval mode and returns the expression body.
func fpepParseBody(t *testing.T, src string) ast.Expr {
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

// fpepJoined returns the JoinedStr body of a parsed f-string.
func fpepJoined(t *testing.T, src string) *ast.JoinedStr {
	t.Helper()
	body := fpepParseBody(t, src)
	joined, ok := body.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("ParseString(%q) body = %T, want *ast.JoinedStr", src, body)
	}
	return joined
}

// fpepCheckStr checks a *ast.Str value and start position.
func fpepCheckStr(t *testing.T, src string, e ast.Expr, want string, line, col int) {
	t.Helper()
	s, ok := e.(*ast.Str)
	if !ok {
		t.Errorf("%q: value = %T, want *ast.Str", src, e)
		return
	}
	if string(s.S) != want {
		t.Errorf("%q: Str = %q, want %q", src, string(s.S), want)
	}
	if s.Pos.Lineno != line || s.Pos.ColOffset != col {
		t.Errorf("%q: Str pos = %d:%d, want %d:%d", src, s.Pos.Lineno, s.Pos.ColOffset, line, col)
	}
}

// TestPegFStringPEP701ASTShapeAndPositions checks JoinedStr/FormattedValue/
// Constant shapes and start positions against CPython 3.15.2.
func TestPegFStringPEP701ASTShapeAndPositions(t *testing.T) {
	// Same-quote nested subscript: f"{d["k"]}".
	joined := fpepJoined(t, `f"{d["k"]}"`)
	if joined.Pos.Lineno != 1 || joined.Pos.ColOffset != 0 {
		t.Errorf("same-quote JoinedStr pos = %d:%d, want 1:0", joined.Pos.Lineno, joined.Pos.ColOffset)
	}
	if len(joined.Values) != 1 {
		t.Fatalf("same-quote values = %d, want 1", len(joined.Values))
	}
	fv, ok := joined.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("same-quote value = %T, want *ast.FormattedValue", joined.Values[0])
	}
	if fv.Pos.Lineno != 1 || fv.Pos.ColOffset != 2 {
		t.Errorf("FormattedValue pos = %d:%d, want 1:2", fv.Pos.Lineno, fv.Pos.ColOffset)
	}
	sub, ok := fv.Value.(*ast.Subscript)
	if !ok {
		t.Fatalf("field value = %T, want *ast.Subscript", fv.Value)
	}
	if sub.Pos.ColOffset != 3 {
		t.Errorf("Subscript pos = %d, want 3", sub.Pos.ColOffset)
	}
	name, ok := sub.Value.(*ast.Name)
	if !ok || string(name.Id) != "d" || name.Pos.ColOffset != 3 {
		t.Errorf("Subscript value = %#v, want Name d at 1:3", sub.Value)
	}
	idx, ok := sub.Slice.(*ast.Index)
	if !ok {
		t.Fatalf("subscript slice = %T, want *ast.Index", sub.Slice)
	}
	fpepCheckStr(t, `f"{d["k"]}"`, idx.Value, "k", 1, 5)

	// Debug '=' with default !r conversion and the debug literal position.
	joined = fpepJoined(t, `f"{x=}"`)
	if len(joined.Values) != 2 {
		t.Fatalf("f\"{x=}\" values = %d, want 2", len(joined.Values))
	}
	fpepCheckStr(t, `f"{x=}"`, joined.Values[0], "x=", 1, 3)
	fv, ok = joined.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("debug value = %T, want *ast.FormattedValue", joined.Values[1])
	}
	if fv.Conversion != int('r') || fv.Pos.ColOffset != 2 {
		t.Errorf("debug FormattedValue conversion=%d pos=%d, want 'r' at 2", fv.Conversion, fv.Pos.ColOffset)
	}

	// Whitespace around debug '=' is preserved in the literal.
	joined = fpepJoined(t, `f"{ x = !r}"`)
	if len(joined.Values) != 2 {
		t.Fatalf("spaced debug values = %d, want 2", len(joined.Values))
	}
	fpepCheckStr(t, `f"{ x = !r}"`, joined.Values[0], " x = ", 1, 3)
	fv = joined.Values[1].(*ast.FormattedValue)
	if fv.Conversion != int('r') || fv.Value.(*ast.Name).Pos.ColOffset != 4 {
		t.Errorf("spaced debug conversion=%d name pos=%d, want 'r' and 4", fv.Conversion, fv.Value.(*ast.Name).Pos.ColOffset)
	}

	// Debug with a format spec keeps conversion -1.
	joined = fpepJoined(t, `f"{x=:>10}"`)
	fpepCheckStr(t, `f"{x=:>10}"`, joined.Values[0], "x=", 1, 3)
	fv = joined.Values[1].(*ast.FormattedValue)
	if fv.Conversion != -1 {
		t.Errorf("debug+spec conversion = %d, want -1", fv.Conversion)
	}
	spec, ok := fv.FormatSpec.(*ast.JoinedStr)
	if !ok || spec.Pos.ColOffset != 5 || len(spec.Values) != 1 {
		t.Fatalf("debug+spec format spec = %#v, want JoinedStr at 1:5 with one value", fv.FormatSpec)
	}
	fpepCheckStr(t, `f"{x=:>10}"`, spec.Values[0], ">10", 1, 6)

	// Debug with comments strips the comment text and keeps the newline.
	joined = fpepJoined(t, "f\"\"\"{x # c\n=}\"\"\"")
	if len(joined.Values) != 2 {
		t.Fatalf("comment debug values = %d, want 2", len(joined.Values))
	}
	fpepCheckStr(t, "comment debug", joined.Values[0], "x \n=", 1, 5)

	// Doubled braces stay literal even with four braces in a row: the
	// parser must not match an FSTRING_MIDDLE spelling '{' as a field brace.
	joined = fpepJoined(t, `f"{{{{}}}}"`)
	if len(joined.Values) != 1 {
		t.Fatalf("escaped braces values = %d, want 1", len(joined.Values))
	}
	fpepCheckStr(t, `f"{{{{}}}}"`, joined.Values[0], "{{}}", 1, 2)

	// Explicit empty format spec is an empty JoinedStr, not nil.
	joined = fpepJoined(t, `f"{x:}"`)
	fv = joined.Values[0].(*ast.FormattedValue)
	spec, ok = fv.FormatSpec.(*ast.JoinedStr)
	if !ok || len(spec.Values) != 0 {
		t.Errorf("empty spec = %#v, want empty *ast.JoinedStr", fv.FormatSpec)
	}

	// Raw f-string literal and raw format spec keep backslashes.
	joined = fpepJoined(t, `rf"\n{x}"`)
	if len(joined.Values) != 2 {
		t.Fatalf("raw values = %d, want 2", len(joined.Values))
	}
	fpepCheckStr(t, `rf"\n{x}"`, joined.Values[0], `\n`, 1, 3)
	joined = fpepJoined(t, `rf"{x:\n}"`)
	fv = joined.Values[0].(*ast.FormattedValue)
	spec, ok = fv.FormatSpec.(*ast.JoinedStr)
	if !ok || len(spec.Values) != 1 {
		t.Fatalf("raw spec = %#v, want JoinedStr with one value", fv.FormatSpec)
	}
	fpepCheckStr(t, `rf"{x:\n}"`, spec.Values[0], `\n`, 1, 6)

	// Triple-quoted content with one or two embedded quotes.
	fpepCheckStr(t, `f"""a"b"""`, fpepJoined(t, `f"""a"b"""`).Values[0], `a"b`, 1, 4)
	fpepCheckStr(t, `f"""a""b"""`, fpepJoined(t, `f"""a""b"""`).Values[0], `a""b`, 1, 4)
	// Backslash-newline in a literal is a line continuation.
	fpepCheckStr(t, "f\"a\\\nb\"", fpepJoined(t, "f\"a\\\nb\"").Values[0], "ab", 1, 2)
	// A '#' inside a string in a debug expression is kept.
	joined = fpepJoined(t, `f"{'#'=}"`)
	fpepCheckStr(t, `f"{'#'=}"`, joined.Values[0], `'#'=`, 1, 3)

	// Multiline expression keeps source positions on both lines.
	joined = fpepJoined(t, "f\"{x +\ny}\"")
	fv = joined.Values[0].(*ast.FormattedValue)
	bin, ok := fv.Value.(*ast.BinOp)
	if !ok {
		t.Fatalf("multiline value = %T, want *ast.BinOp", fv.Value)
	}
	right, ok := bin.Right.(*ast.Name)
	if !ok || right.Pos.Lineno != 2 || right.Pos.ColOffset != 0 {
		t.Errorf("multiline right = %#v, want Name y at 2:0", bin.Right)
	}
}

// TestPegFStringPEP701ExpressionForms checks the PEP 701 expression forms:
// backslashes, comments, lambda in parentheses, walrus, dict, slice, starred,
// yield, comprehensions and conditional expressions.
func TestPegFStringPEP701ExpressionForms(t *testing.T) {
	valid := []string{
		`f"{'a'}"`,
		`f"{d["k"]}"`,
		`f"{f'{d["k"]}'}"`,
		`f"{f"{f"{f"{f"{1+1}"}"}"}"}"`,
		`f"{f"{f"{f"{f"{f"{f"{1}"}"}"}"}"}"}"`,
		`f"{'\n'}"`,
		`f"{'\\'}"`,
		`rf"{'\n'}"`,
		`f"{chr(92)}"`,
		"f\"\"\"{x  # comment\n}\"\"\"",
		"f\"\"\"{x # comment\n+ 1}\"\"\"",
		"f\"\"\" {1 + \\\n2} \"\"\"",
		`f"{(lambda v: v * 2)(3)}"`,
		`f"{(x := 1)}"`,
		`f"{ {'a': 1}['a'] }"`,
		`f"{a[1:2]}"`,
		`f"{a[::2]}"`,
		`f"{[1, *a]}"`,
		`f"{ {**d, 1: 2} }"`,
		`f"{(yield 1)}"`,
		`f"{*a,}"`,
		`f"{*a, *b}"`,
		`f"{x if y else z}"`,
		`f"{[a for a in b]}"`,
		`f"{ {a for a in b} }"`,
		`f"{ {k: v for k, v in d.items()} }"`,
		`f"{x,y}"`,
		`f"{x, y}"`,
		`f"{x:=10}"`,
		`f"{(lambda x: x)}"`,
		`f"{x:{w}}"`,
		`f"{x:{w}.{p}f}"`,
		`f"{x!r:>{w}}"`,
		`f"{x:{w!r}}"`,
		`f"{x:{w:{p}}}"`,
		`f"{'':*^{1:{1}}}"`,
		`f"{x:}"`,
		"f\"\"\"{x +\n y}\"\"\"",
		"f\"\"\"{x:>\n10}\"\"\"",
		`f"{x=!r:>10}"`,
		`f"{x=:{w}}"`,
		`f"{x=:{w}=}"`,
		`f"a" "b"`,
		`f"{'\N{BULLET}':>10}"`,
		`f"\N{BULLET}{x}"`,
		"f\"{\nx}\"",
		`f"""a"b"""`,
		`f"""a""b"""`,
		"f\"a\\\nb\"",
		"rf\"a\\\nb\"",
		`f"\{x}"`,
		`f"{'#'=}"`,
		"f\"\"\"\\N\n{x}\"\"\"",
	}
	for _, src := range valid {
		if _, err := ParseString(src, pytypes.EvalMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
		}
	}
}

// TestPegFStringPEP701NestingDepth checks the five-level nesting guarantee
// (and the 150-level stack limit's measured boundary).
func TestPegFStringPEP701NestingDepth(t *testing.T) {
	// Build n nested same-quote f-strings around 1: f"{f"{...1...}"}".
	nest := func(n int) string {
		s := "1"
		for i := 0; i < n; i++ {
			s = `f"{` + s + `}"`
		}
		return s
	}
	for _, n := range []int{5, 7} {
		joined := fpepJoined(t, nest(n))
		depth := 1
		cur := ast.Expr(joined)
		for {
			js, ok := cur.(*ast.JoinedStr)
			if !ok {
				break
			}
			fv, ok := js.Values[0].(*ast.FormattedValue)
			if !ok {
				t.Fatalf("nest %d: value = %T, want *ast.FormattedValue", n, js.Values[0])
			}
			if inner, ok := fv.Value.(*ast.JoinedStr); ok {
				depth++
				cur = inner
				continue
			}
			break
		}
		if depth != n {
			t.Errorf("nest %d: joined depth = %d, want %d", n, depth, n)
		}
	}
	// CPython 3.15.2 accepts 149 nested f-string starts and rejects the 150th.
	if _, err := ParseString(nest(149), pytypes.EvalMode); err != nil {
		t.Errorf("nest 149 failed: %v", err)
	}
	_, _, _, err := ParsePegASTMode([]byte(nest(150)), pytypes.EvalMode)
	if err == nil {
		t.Fatal("nest 150 succeeded, want SyntaxError")
	}
	se, ok := err.(*pegenrt.SyntaxError)
	if !ok {
		t.Fatalf("nest 150 error = %T, want *pegenrt.SyntaxError", err)
	}
	if se.Message != "too many nested f-strings or t-strings" {
		t.Errorf("nest 150 message = %q, want %q", se.Message, "too many nested f-strings or t-strings")
	}
	if se.Line != 1 || se.Col != 449 || se.EndLine != 1 || se.EndCol != 449 {
		t.Errorf("nest 150 position = %d:%d-%d:%d, want 1:449-1:449",
			se.Line, se.Col, se.EndLine, se.EndCol)
	}
}

// TestPegFStringPEP701TokenMetadataAndRaw checks the scanner's debug metadata
// on delimiter tokens and the raw marker on FSTRING_MIDDLE tokens.
func TestPegFStringPEP701TokenMetadataAndRaw(t *testing.T) {
	find := func(toks []pegenrt.Token, kind, text string) pegenrt.Token {
		for _, tok := range toks {
			if tok.Kind == kind && tok.Text == text {
				return tok
			}
		}
		t.Fatalf("token %s %q not found in %+v", kind, text, toks)
		return pegenrt.Token{}
	}
	toks, err := collectPegTokens(t, `f"{x=}"`)
	if err != nil {
		t.Fatal(err)
	}
	if got := find(toks, "OP", "}").Metadata; got != "x=" {
		t.Errorf(`f"{x=}" rbrace metadata = %q, want %q`, got, "x=")
	}
	toks, _ = collectPegTokens(t, `f"{x = !r}"`)
	if got := find(toks, "OP", "!").Metadata; got != "x = " {
		t.Errorf(`f"{x = !r}" bang metadata = %q, want %q`, got, "x = ")
	}
	toks, _ = collectPegTokens(t, `f"{x=:>10}"`)
	if got := find(toks, "OP", ":").Metadata; got != "x=" {
		t.Errorf(`f"{x=:>10}" colon metadata = %q, want %q`, got, "x=")
	}
	toks, _ = collectPegTokens(t, "f\"\"\"{x # c\n=}\"\"\"")
	if got := find(toks, "OP", "}").Metadata; got != "x \n=" {
		t.Errorf("comment debug metadata = %q, want %q", got, "x \n=")
	}
	toks, _ = collectPegTokens(t, `rf"{x:\n}"`)
	mid := find(toks, "FSTRING_MIDDLE", `\n`)
	if !mid.Raw {
		t.Errorf("raw f-string FSTRING_MIDDLE Raw = false, want true")
	}
	toks, _ = collectPegTokens(t, `f"{x:\n}"`)
	mid = find(toks, "FSTRING_MIDDLE", `\n`)
	if mid.Raw {
		t.Errorf("non-raw f-string FSTRING_MIDDLE Raw = true, want false")
	}
}

// fpepError is the measured CPython 3.15.2 SyntaxError for one source.
type fpepError struct {
	msg     string
	line    int
	off     int
	endLine int
	endOff  int
}

// fpepCheckError parses src and compares the SyntaxError text and range.
func fpepCheckError(t *testing.T, src string, want fpepError) {
	t.Helper()
	_, _, _, err := ParsePegASTMode([]byte(src), pytypes.EvalMode)
	if err == nil {
		t.Errorf("ParsePegASTMode(%q) succeeded, want SyntaxError %q", src, want.msg)
		return
	}
	se, ok := err.(*pegenrt.SyntaxError)
	if !ok {
		t.Errorf("ParsePegASTMode(%q) error = %T %v, want *pegenrt.SyntaxError", src, err, err)
		return
	}
	if se.Message != want.msg || se.Line != want.line || se.Col != want.off ||
		se.EndLine != want.endLine || se.EndCol != want.endOff {
		t.Errorf("ParsePegASTMode(%q) = %q %d:%d-%d:%d, want %q %d:%d-%d:%d",
			src, se.Message, se.Line, se.Col, se.EndLine, se.EndCol,
			want.msg, want.line, want.off, want.endLine, want.endOff)
	}
}

// TestActionPythonReprString checks the %R-style quoting of conversion names.
func TestActionPythonReprString(t *testing.T) {
	if got := actPythonReprString("z"); got != "'z'" {
		t.Errorf("actPythonReprString(z) = %q, want %q", got, "'z'")
	}
	if got := actPythonReprString("a'b\\c"); got != `'a\'b\\c'` {
		t.Errorf("actPythonReprString(quoted) = %q, want %q", got, `'a\'b\\c'`)
	}
}

// TestPegFStringPEP701Errors checks CPython 3.15.2's exact SyntaxError texts
// and positions for the invalid f-string forms.
func TestPegFStringPEP701Errors(t *testing.T) {
	cases := []struct {
		src  string
		want fpepError
	}{
		{`f"abc`, fpepError{"unterminated f-string literal (detected at line 1)", 1, 1, 1, 1}},
		{`f"`, fpepError{"unterminated f-string literal (detected at line 1)", 1, 1, 1, 1}},
		{"f\"\n", fpepError{"unterminated f-string literal (detected at line 1)", 1, 1, 1, 1}},
		{`f"""abc`, fpepError{"unterminated triple-quoted f-string literal (detected at line 1)", 1, 1, 1, 1}},
		{"f\"abc\ndef\"", fpepError{"unterminated f-string literal (detected at line 1)", 1, 1, 1, 1}},
		{"f\"\"\"a\nb", fpepError{"unterminated triple-quoted f-string literal (detected at line 2)", 1, 1, 1, 1}},
		{"f\"\"\"a\nb\n", fpepError{"unterminated triple-quoted f-string literal (detected at line 2)", 1, 1, 1, 1}},
		{`f"}"`, fpepError{"f-string: single '}' is not allowed", 1, 3, 1, 3}},
		{`f"x}"`, fpepError{"f-string: single '}' is not allowed", 1, 4, 1, 4}},
		{`f"{{}"`, fpepError{"f-string: single '}' is not allowed", 1, 5, 1, 5}},
		{`f"{}"`, fpepError{"f-string: valid expression required before '}'", 1, 4, 1, 5}},
		{`f"{ }"`, fpepError{"f-string: valid expression required before '}'", 1, 5, 1, 6}},
		{`f"{x"`, fpepError{"f-string: expecting '}'", 1, 5, 1, 5}},
		{`f"{{{"`, fpepError{"f-string: expecting '}'", 1, 6, 1, 6}},
		{`f"{"`, fpepError{"f-string: expecting '}'", 1, 4, 1, 4}},
		{`f"""{x"""`, fpepError{"f-string: expecting '}'", 1, 7, 1, 7}},
		{"f\"\"\"{x\n\"\"\"", fpepError{"f-string: expecting '}' to close '{' on line 1", 2, 1, 2, 1}},
		{`f"""{x`, fpepError{"'{' was never closed", 1, 5, 1, 0}},
		{`f"{x # comment}"`, fpepError{"'{' was never closed", 1, 3, 1, 0}},
		{`f"{x!}"`, fpepError{"f-string: missing conversion character", 1, 6, 1, 7}},
		{`f"{x! r}"`, fpepError{"f-string: conversion type must come right after the exclamation mark", 1, 5, 1, 8}},
		{`f"{!r}"`, fpepError{"f-string: valid expression required before '!'", 1, 4, 1, 5}},
		{`f"{:}"`, fpepError{"f-string: valid expression required before ':'", 1, 4, 1, 5}},
		{`f"{=}"`, fpepError{"f-string: valid expression required before '='", 1, 4, 1, 5}},
		{`f"{x!r!s}"`, fpepError{"f-string: expecting ':' or '}'", 1, 7, 1, 8}},
		{`f"{x=!r!s}"`, fpepError{"f-string: expecting ':' or '}'", 1, 8, 1, 9}},
		{`f"{x!z}"`, fpepError{"f-string: invalid conversion character 'z': expected 's', 'r', or 'a'", 1, 6, 1, 7}},
		{`f"{x!R}"`, fpepError{"f-string: invalid conversion character 'R': expected 's', 'r', or 'a'", 1, 6, 1, 7}},
		{`f"{x!rs}"`, fpepError{"f-string: invalid conversion character 'rs': expected 's', 'r', or 'a'", 1, 6, 1, 8}},
		{`f"{x!1}"`, fpepError{"f-string: invalid conversion character", 1, 6, 1, 7}},
		{`f"{x!"}"`, fpepError{"f-string: invalid conversion character", 1, 6, 1, 9}},
		{`f"{lambda x: x}"`, fpepError{"f-string: lambda expressions are not allowed without parentheses", 1, 4, 1, 13}},
		{`f"{1 +}"`, fpepError{"f-string: expecting '=', or '!', or ':', or '}'", 1, 6, 1, 7}},
		{`f"{-=}"`, fpepError{"f-string: expecting a valid expression after '{'", 1, 4, 1, 6}},
		{`f"{x==}"`, fpepError{"f-string: expecting '=', or '!', or ':', or '}'", 1, 5, 1, 7}},
		{`f"{a for a in b}"`, fpepError{"f-string: expecting '=', or '!', or ':', or '}'", 1, 6, 1, 9}},
		{`f"{x; y}"`, fpepError{"f-string: expecting '=', or '!', or ':', or '}'", 1, 5, 1, 6}},
		{`f"{x:{w}"`, fpepError{"f-string: expecting '}', or format specs", 1, 9, 1, 10}},
		{`f"{x:{{}}"`, fpepError{"f-string: expecting '}', or format specs", 1, 10, 1, 11}},
		{`f"{x:{w"`, fpepError{"f-string: expecting '}'", 1, 8, 1, 8}},
		{`f"{x:{w:{p:{q}}}}"`, fpepError{"f-string: expressions nested too deeply", 1, 11, 1, 11}},
		{`f"{x'}"`, fpepError{"unterminated string literal (detected at line 1)", 1, 5, 1, 5}},
		{`f"{x\}"`, fpepError{"unexpected character after line continuation character", 1, 6, 1, 0}},
		{"f\"{x:>\n}\"", fpepError{"f-string: newlines are not allowed in format specifiers for single quoted f-strings", 1, 7, 1, 7}},
		{"f\"{x:\n}\"", fpepError{"f-string: newlines are not allowed in format specifiers for single quoted f-strings", 1, 6, 1, 6}},
		{`f"{x]}"`, fpepError{"f-string: unmatched ']'", 1, 5, 1, 5}},
		{`f"{x)}"`, fpepError{"f-string: unmatched ')'", 1, 5, 1, 5}},
		{`f"{)}"`, fpepError{"f-string: unmatched ')'", 1, 4, 1, 4}},
		{`f"{]}"`, fpepError{"f-string: unmatched ']'", 1, 4, 1, 4}},
		{`f"{(x}"`, fpepError{"closing parenthesis '}' does not match opening parenthesis '('", 1, 6, 1, 6}},
		{`f"{[}"`, fpepError{"closing parenthesis '}' does not match opening parenthesis '['", 1, 5, 1, 5}},
		{`f"{x[}"`, fpepError{"closing parenthesis '}' does not match opening parenthesis '['", 1, 6, 1, 6}},
		{`f"a{`, fpepError{"'{' was never closed", 1, 4, 1, 0}},
		{`f"{x: {w:{p:{q}}}}"`, fpepError{"f-string: expressions nested too deeply", 1, 12, 1, 12}},
		{`f"{x:{w:{p: {q}}}}"`, fpepError{"f-string: expressions nested too deeply", 1, 12, 1, 12}},
		{`f"{x:>"}"`, fpepError{"unterminated string literal (detected at line 1)", 1, 9, 1, 9}},
		{`f"{x:"}"`, fpepError{"unterminated string literal (detected at line 1)", 1, 8, 1, 8}},
	}
	for _, test := range cases {
		fpepCheckError(t, test.src, test.want)
	}
}

// TestFStringDebugCommentStripping checks the scanner's comment stripping of
// debug metadata, including strings, quotes and backslashes inside the
// expression.
func TestFStringDebugCommentStripping(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"x", "x"},
		{"x # c\n=", "x \n="},
		{"'\\n' # c\n=", "'\\n' \n="},
		{"'#' # c\n=", "'#' \n="},
		{"#\n\\", "\n\\"},
		{"\"a'#b\" # c", "\"a'#b\" "},
	}
	for _, test := range cases {
		if got := fsStripDebugComments(test.in); got != test.want {
			t.Errorf("fsStripDebugComments(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

// TestFStringSourceBetween checks the scanner source slicing helper bounds.
func TestFStringSourceBetween(t *testing.T) {
	s := &Scanner{source: []byte("ab\n"), lineStarts: []int{0, 0, 3}}
	if got := s.sourceBetween(ast.Pos{Lineno: 0}, ast.Pos{Lineno: 1}); got != "" {
		t.Errorf("sourceBetween start line 0 = %q, want empty", got)
	}
	if got := s.sourceBetween(ast.Pos{Lineno: 1}, ast.Pos{Lineno: 2}); got != "ab\n" {
		t.Errorf("sourceBetween full line = %q, want %q", got, "ab\n")
	}
	if got := s.sourceBetween(ast.Pos{Lineno: 1}, ast.Pos{Lineno: 1, ColOffset: 5}); got != "" {
		t.Errorf("sourceBetween end past source = %q, want empty", got)
	}
	if got := s.sourceBetween(ast.Pos{Lineno: 1, ColOffset: 2}, ast.Pos{Lineno: 1, ColOffset: 1}); got != "" {
		t.Errorf("sourceBetween reversed = %q, want empty", got)
	}
	if got := s.sourceBetween(ast.Pos{Lineno: 1, ColOffset: 1}, ast.Pos{Lineno: 1, ColOffset: 2}); got != "b" {
		t.Errorf("sourceBetween single char = %q, want %q", got, "b")
	}
	empty := &Scanner{}
	if got := empty.sourceBetween(ast.Pos{Lineno: 1}, ast.Pos{Lineno: 1}); got != "" {
		t.Errorf("sourceBetween no lines = %q, want empty", got)
	}
}

// TestFStringTokenLookup checks topFStringExpr on an empty stack and a literal
// mode.
func TestFStringTokenLookup(t *testing.T) {
	if _, ok := (&Scanner{}).topFStringExpr(); ok {
		t.Error("topFStringExpr on empty stack = true, want false")
	}
	s := &Scanner{fstringModes: []fstringMode{{kind: fstringLiteralMode}}}
	if _, ok := s.topFStringExpr(); ok {
		t.Error("topFStringExpr on literal mode = true, want false")
	}
}

// TestFStringActionEdgeCases checks the action-level edge branches of
// actJoinedStr, actDecodeFStringPart and actDecodedConstantFromToken.
func TestFStringActionEdgeCases(t *testing.T) {
	start := pegenrt.Token{Kind: "FSTRING_START", Text: `f"`, Line: 1, Col: 1}
	piece := &ast.Str{ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: 1, ColOffset: 2}}, S: "a"}
	joined := actJoinedStr(start, []ast.Expr{piece, nil, &ast.Str{S: "\\\n"}})
	js, ok := joined.(*ast.JoinedStr)
	if !ok || len(js.Values) != 1 {
		t.Fatalf("actJoinedStr = %#v, want JoinedStr with one value", joined)
	}
	if got := actDecodeFStringPart(&ast.Str{S: "{{"}, false); got == nil {
		t.Error("actDecodeFStringPart({{) = nil, want {")
	} else if s, ok := got.(*ast.Str); !ok || string(s.S) != "{" {
		t.Errorf("actDecodeFStringPart({{) = %#v, want {", got)
	}
	if got := actDecodeFStringPart(&ast.Str{S: "\\\n"}, false); got != nil {
		t.Errorf("actDecodeFStringPart(line continuation) = %#v, want nil", got)
	}
	bad := &ast.Str{S: `\xZZ`}
	if got := actDecodeFStringPart(bad, false); got != bad {
		t.Errorf("actDecodeFStringPart(bad escape) = %#v, want original", got)
	}
	if got := actDecodedConstantFromToken(pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: "{{", Line: 1, Col: 1}); got == nil {
		t.Error("actDecodedConstantFromToken({{) = nil")
	} else if s, ok := got.(*ast.Str); !ok || string(s.S) != "{" {
		t.Errorf("actDecodedConstantFromToken({{) = %#v, want {", got)
	}
	if got := actDecodedConstantFromToken(pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: `\n`, Raw: true, Line: 1, Col: 1}); got == nil {
		t.Error("actDecodedConstantFromToken(raw) = nil")
	} else if s, ok := got.(*ast.Str); !ok || string(s.S) != `\n` {
		t.Errorf("actDecodedConstantFromToken(raw) = %#v, want \\n", got)
	}
	if got := actDecodedConstantFromToken(pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: `\xZZ`, Line: 1, Col: 1}); got == nil {
		t.Error("actDecodedConstantFromToken(bad escape) = nil")
	}
}
