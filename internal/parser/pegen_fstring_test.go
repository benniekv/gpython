// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// Tests that the pegen scanner adapter tokenises f-strings into the token
// stream Grammar/python.gram consumes, including PEP 701 nested quotes and
// nested f-strings, and that a t-string is not mistaken for an f-string.

import (
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// pegTokenPairs returns the kind and text of every token scanSource emits.
func pegTokenPairs(t *testing.T, src string) []pegenrt.Token {
	t.Helper()
	toks, err := collectPegTokens(t, src)
	if err != nil {
		t.Fatalf("scanSource(%q): %v", src, err)
	}
	return toks
}

// TestPegFStringTokenStream checks the FSTRING_START / FSTRING_MIDDLE /
// replacement-field / FSTRING_END token sequence.
func TestPegFStringTokenStream(t *testing.T) {
	toks := pegTokenPairs(t, `f"a{x!r:>10}b"`)
	want := []struct{ kind, text string }{
		{"FSTRING_START", `f"`},
		{"FSTRING_MIDDLE", "a"},
		{"OP", "{"},
		{"NAME", "x"},
		{"OP", "!"},
		{"NAME", "r"},
		{"OP", ":"},
		{"FSTRING_MIDDLE", ">10"},
		{"OP", "}"},
		{"FSTRING_MIDDLE", "b"},
		{"FSTRING_END", `"`},
		{"NEWLINE", ""},
		{"ENDMARKER", ""},
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens %+v, want %d", len(toks), toks, len(want))
	}
	for i, w := range want {
		if toks[i].Kind != w.kind || toks[i].Text != w.text {
			t.Errorf("token %d = %s %q, want %s %q", i, toks[i].Kind, toks[i].Text, w.kind, w.text)
		}
	}
}

// TestPegFStringNestedQuotesAndFString checks PEP 701 same-quote nested
// strings and a nested f-string inside a replacement field.
func TestPegFStringNestedQuotesAndFString(t *testing.T) {
	toks := pegTokenPairs(t, `f"{d["k"]}"`)
	var kinds []string
	for _, tok := range toks {
		if tok.Kind == "NEWLINE" || tok.Kind == "ENDMARKER" {
			continue
		}
		kinds = append(kinds, tok.Kind+":"+tok.Text)
	}
	want := []string{
		`FSTRING_START:f"`,
		"OP:{",
		"NAME:d",
		"OP:[",
		`STRING:"k"`,
		"OP:]",
		"OP:}",
		`FSTRING_END:"`,
	}
	if len(kinds) != len(want) {
		t.Fatalf("tokens = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, kinds[i], want[i])
		}
	}

	mod, err := ParseString(`f"{f'{x}'}"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(nested f-string): %v", err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("nested f-string module = %T, want *ast.Expression", mod)
	}
	outer, ok := expr.Body.(*ast.JoinedStr)
	if !ok || len(outer.Values) != 1 {
		t.Fatalf("nested f-string body = %#v, want JoinedStr with one value", expr.Body)
	}
	fv, ok := outer.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("outer value = %T, want *ast.FormattedValue", outer.Values[0])
	}
	if _, ok := fv.Value.(*ast.JoinedStr); !ok {
		t.Errorf("outer field value = %T, want *ast.JoinedStr", fv.Value)
	}
}

// TestPegFStringDebugAndSpecParity checks that the production ParseString
// builds the JoinedStr/FormattedValue shape for conversions, format specs and
// the debug '=' form, folding the debug literal into the previous literal text.
func TestPegFStringDebugAndSpecParity(t *testing.T) {
	mod, err := ParseString(`f"a{x=:>{w}}"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(debug+spec): %v", err)
	}
	expr := mod.(*ast.Expression)
	joined, ok := expr.Body.(*ast.JoinedStr)
	if !ok || len(joined.Values) != 2 {
		t.Fatalf("body = %#v, want JoinedStr with literal and field", expr.Body)
	}
	if s, ok := joined.Values[0].(*ast.Str); !ok || string(s.S) != "ax=" {
		t.Errorf("Values[0] = %#v, want Str(ax=)", joined.Values[0])
	}
	fv, ok := joined.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("Values[1] = %T, want *ast.FormattedValue", joined.Values[1])
	}
	if fv.Conversion != -1 {
		t.Errorf("Conversion = %d, want -1 with a format spec", fv.Conversion)
	}
	spec, ok := fv.FormatSpec.(*ast.JoinedStr)
	if !ok || len(spec.Values) != 2 {
		t.Fatalf("FormatSpec = %#v, want JoinedStr with literal and field", fv.FormatSpec)
	}
	if s, ok := spec.Values[0].(*ast.Str); !ok || string(s.S) != ">" {
		t.Errorf("FormatSpec.Values[0] = %#v, want Str(>)", spec.Values[0])
	}
	if _, ok := spec.Values[1].(*ast.FormattedValue); !ok {
		t.Errorf("FormatSpec.Values[1] = %T, want *ast.FormattedValue", spec.Values[1])
	}
}

// TestPegTStringIsNotFString checks that a t-string prefix enters the
// t-string grammar and never produces f-string tokens, FSTRING_* tokens or a
// JoinedStr node.  Until phase 31 implemented PEP 750 the scanner emitted the
// t-string as one STRING token and the body was an *ast.Str; this test pinned
// that documented stub and its expectation moves with the implementation.
func TestPegTStringIsNotFString(t *testing.T) {
	toks := pegTokenPairs(t, `t"abc"`)
	if len(toks) == 0 || toks[0].Kind != "TSTRING_START" || toks[0].Text != `t"` {
		t.Fatalf("t-string tokens = %+v, want TSTRING_START", toks)
	}
	for _, tok := range toks {
		if tok.Kind == "FSTRING_START" || tok.Kind == "FSTRING_END" ||
			tok.Kind == "FSTRING_MIDDLE" || tok.Kind == "STRING" {
			t.Errorf("t-string produced %s token %+v", tok.Kind, tok)
		}
	}
	middle := false
	for _, tok := range toks {
		if tok.Kind == "TSTRING_MIDDLE" && tok.Text == "abc" {
			middle = true
		}
		if tok.Kind == "TSTRING_END" && tok.Text != `"` {
			t.Errorf("TSTRING_END text = %q, want quote", tok.Text)
		}
	}
	if !middle {
		t.Errorf("t-string tokens = %+v, want a TSTRING_MIDDLE 'abc'", toks)
	}
	mod, err := ParseString(`t"abc"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(t-string): %v", err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("t-string module = %T, want *ast.Expression", mod)
	}
	if _, ok := expr.Body.(*ast.TemplateStr); !ok {
		t.Errorf("t-string body = %T, want *ast.TemplateStr, not JoinedStr or Str", expr.Body)
	}
}
