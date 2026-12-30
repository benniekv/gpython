// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file tests the host adapter between the hand-written scanner and the
// pegen-generated structural parser: the token kind mapping, soft keyword
// handling, positions, the structural entry point, and the reproducibility
// of internal/parser/parser_gen.go from Grammar/python.gram with -skip-actions.

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pegen"
	"github.com/go-python/gpython/internal/pegenrt"
)

// collectPegTokens runs scanSource and returns the emitted tokens.
func collectPegTokens(t *testing.T, src string) ([]pegenrt.Token, error) {
	t.Helper()
	var out []pegenrt.Token
	err := scanSource([]byte(src), func(tok pegenrt.Token) bool {
		out = append(out, tok)
		return true
	})
	return out, err
}

// TestPegTokenKindMapping checks the adapter's mapping from scanner token
// kinds to the Python token kind names pegen matches.
func TestPegTokenKindMapping(t *testing.T) {
	cases := []struct {
		tok  Token
		want string
	}{
		{tokName, "NAME"},
		{tokIf, "NAME"},
		{tokFalse, "NAME"},
		{tokMatch, "NAME"},
		{tokCase, "NAME"},
		{tokType, "NAME"},
		{tokLazy, "NAME"},
		{tokNumber, "NUMBER"},
		{tokString, "STRING"},
		{tokNewline, "NEWLINE"},
		{tokIndent, "INDENT"},
		{tokDedent, "DEDENT"},
		{tokEOF, "ENDMARKER"},
		{tokEndMarker, "ENDMARKER"},
		{tokIllegal, "ERRORTOKEN"},
		{tokAdd, "OP"},
		{tokWalrus, "OP"},
		{tokEllipsis, "OP"},
		{tokColon, "OP"},
	}
	for _, tc := range cases {
		if got := pegenTokenKind(tc.tok); got != tc.want {
			t.Errorf("pegenTokenKind(%v) = %q, want %q", tc.tok, got, tc.want)
		}
	}
}

// TestScanSourceMapsTokens checks the token stream the adapter hands to the
// generated parser: keyword spellings become NAME, soft keywords stay NAME,
// operators are OP, and EOF is ENDMARKER.
func TestScanSourceMapsTokens(t *testing.T) {
	src := "if match:\n    x = a + 1\n"
	toks, err := collectPegTokens(t, src)
	if err != nil {
		t.Fatalf("scanSource: %v", err)
	}
	want := []pegenrt.Token{
		{Kind: "NAME", Text: "if", Line: 1, Col: 1},
		{Kind: "NAME", Text: "match", Line: 1, Col: 4},
		{Kind: "OP", Text: ":", Line: 1, Col: 9},
		{Kind: "NEWLINE", Text: "", Line: 1, Col: 10},
		{Kind: "INDENT", Text: "", Line: 2, Col: 1},
		{Kind: "NAME", Text: "x", Line: 2, Col: 5},
		{Kind: "OP", Text: "=", Line: 2, Col: 7},
		{Kind: "NAME", Text: "a", Line: 2, Col: 9},
		{Kind: "OP", Text: "+", Line: 2, Col: 11},
		{Kind: "NUMBER", Text: "1", Line: 2, Col: 13},
		{Kind: "NEWLINE", Text: "", Line: 2, Col: 14},
		{Kind: "DEDENT", Text: "", Line: 2, Col: 14},
		{Kind: "ENDMARKER", Text: "", Line: 2, Col: 14},
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens %+v, want %d", len(toks), toks, len(want))
	}
	for i := range want {
		if toks[i] != want[i] {
			t.Errorf("token %d = %+v, want %+v", i, toks[i], want[i])
		}
	}
}

// TestScanSourceSoftKeywordsAndStrings checks that all four soft keywords
// are NAME tokens and that a string token keeps its source spelling.
func TestScanSourceSoftKeywordsAndStrings(t *testing.T) {
	toks, err := collectPegTokens(t, "match case type lazy x = b'abc'\n")
	if err != nil {
		t.Fatalf("scanSource: %v", err)
	}
	for i, text := range []string{"match", "case", "type", "lazy"} {
		if toks[i].Kind != "NAME" || toks[i].Text != text {
			t.Errorf("soft keyword %d = %+v, want NAME %q", i, toks[i], text)
		}
	}
	// The tokens before the string are the four names, 'x' and '='.
	strTok := toks[6]
	if strTok.Kind != "STRING" || strTok.Text != "b'abc'" {
		t.Errorf("string token = %+v, want STRING b'abc'", strTok)
	}
	if last := toks[len(toks)-1]; last.Kind != "ENDMARKER" {
		t.Errorf("last token = %+v, want ENDMARKER", last)
	}
}

// TestScanSourceEmptyAndComment checks the framing tokens for an empty
// source and a source with comments, including the synthetic newline that
// ends a line with a trailing comment.
func TestScanSourceEmptyAndComment(t *testing.T) {
	toks, err := collectPegTokens(t, "")
	if err != nil {
		t.Fatalf("scanSource empty: %v", err)
	}
	if len(toks) != 1 || toks[0].Kind != "ENDMARKER" || toks[0].Line != 1 || toks[0].Col != 1 {
		t.Errorf("empty source tokens = %+v, want one ENDMARKER at 1:1", toks)
	}

	toks, err = collectPegTokens(t, "x = 1 # trailing\n")
	if err != nil {
		t.Fatalf("scanSource comment: %v", err)
	}
	kinds := make([]string, 0, len(toks))
	for _, tok := range toks {
		kinds = append(kinds, tok.Kind)
	}
	want := []string{"NAME", "OP", "NUMBER", "NEWLINE", "ENDMARKER"}
	if strings.Join(kinds, ",") != strings.Join(want, ",") {
		t.Errorf("trailing comment token kinds = %v, want %v", kinds, want)
	}
}

// TestScanSourceErrors checks that scanner errors are returned to the
// generated parser callers instead of being emitted as tokens.
func TestScanSourceErrors(t *testing.T) {
	for _, src := range []string{"x = $\n", "if x:\n  y\n z\n"} {
		if _, err := collectPegTokens(t, src); err == nil {
			t.Errorf("scanSource(%q) returned nil error", src)
		}
		ok, _, err := ParsePeg([]byte(src))
		if err == nil && ok {
			t.Errorf("ParsePeg(%q) accepted invalid source", src)
		}
	}
}

// TestParsePegStructural checks the generated parser entry point: a valid
// source matches and records its file rule span, and an invalid source is
// rejected without an error.
func TestParsePegStructural(t *testing.T) {
	ok, p, err := ParsePeg([]byte("x = 1\n"))
	if err != nil || !ok {
		t.Fatalf("ParsePeg valid: ok=%v err=%v", ok, err)
	}
	if len(p.Trace()) == 0 || p.Trace()[len(p.Trace())-1].Rule != "file" {
		t.Errorf("trace does not end with the file rule: %d spans", len(p.Trace()))
	}
	ok, _, err = ParsePeg([]byte("x =\n"))
	if err != nil {
		t.Fatalf("ParsePeg invalid returned error: %v", err)
	}
	if ok {
		t.Error("ParsePeg accepted invalid source")
	}
}

// TestPegStructuralLargeSourcePipeline checks that the structural parser's
// pipeline path (sources at or above the generated threshold) accepts a
// large source and records rule spans like the slice path.
func TestPegStructuralLargeSourcePipeline(t *testing.T) {
	line := "x = 1\n"
	src := strings.Repeat(line, 12000) // over 70 KB, above the 32 KiB threshold
	ok, p, err := ParsePeg([]byte(src))
	if err != nil || !ok {
		t.Fatalf("ParsePeg large: ok=%v err=%v", ok, err)
	}
	if len(p.Trace()) == 0 {
		t.Error("large source recorded no rule spans")
	}
	if last := p.Trace()[len(p.Trace())-1]; last.Rule != "file" {
		t.Errorf("last span rule = %q, want file", last.Rule)
	}
}

// TestParserGeneratorIsReproducible regenerates internal/parser/parser_gen.go from
// the carried python.gram and Tokens with the options the go:generate
// entry uses (-pkg parser -skip-actions, default concurrency ab) and
// requires the result to be byte for byte the committed file.
func TestParserGeneratorIsReproducible(t *testing.T) {
	src, err := os.ReadFile("../../Grammar/python.gram")
	if err != nil {
		t.Fatal(err)
	}
	g, err := pegen.Parse(src)
	if err != nil {
		t.Fatalf("parse python.gram: %v", err)
	}
	tokData, err := os.ReadFile("../../Grammar/Tokens")
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := pegen.ParseTokens(tokData)
	if err != nil {
		t.Fatalf("parse Tokens: %v", err)
	}
	var buf bytes.Buffer
	opts := pegen.GenerateOptions{
		Pkg:         "parser",
		Source:      "python.gram",
		SkipActions: true,
		Concurrency: "ab",
	}
	if err := pegen.Generate(&buf, g, tokens, opts); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	committed, err := os.ReadFile("parser_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), committed) {
		t.Fatalf("regenerated parser_gen.go differs from the committed file (%d bytes vs %d bytes)",
			buf.Len(), len(committed))
	}
}
