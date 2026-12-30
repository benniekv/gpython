// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file tests the scanner for the hand-written parser.
//
// The scanner is tested on its own, before the parser is built on top of
// it. A scanner bug would be much harder to find through the parser.

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// scanAll scans src to completion and returns the tokens.
func scanAll(t *testing.T, src string) ([]Token, error) {
	t.Helper()
	s := NewScanner(strings.NewReader(src), "<test>", pytypes.ExecMode)
	var toks []Token
	for {
		tok, err := s.Scan()
		if err != nil {
			return toks, err
		}
		toks = append(toks, tok)
		if tok == tokEOF {
			return toks, nil
		}
		if len(toks) > 10000 {
			t.Fatal("scanner did not terminate")
		}
	}
}

// TestScannerTokens checks the token stream for a set of inputs.
func TestScannerTokens(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Token
	}{
		{
			name: "empty",
			src:  "",
			want: []Token{tokNewline, tokEOF},
		},
		{
			name: "name",
			src:  "x",
			want: []Token{tokName, tokNewline, tokEOF},
		},
		{
			name: "keyword",
			src:  "def",
			want: []Token{tokDef, tokNewline, tokEOF},
		},
		{
			name: "soft keyword is a name",
			src:  "match",
			want: []Token{tokName, tokNewline, tokEOF},
		},
		{
			name: "number",
			src:  "123",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "float",
			src:  "1.5",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "float with exponent",
			src:  "1.5e-3",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "leading dot float",
			src:  ".5",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "hex",
			src:  "0xFF",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "octal",
			src:  "0o777",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "binary",
			src:  "0b1010",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "imaginary",
			src:  "1j",
			want: []Token{tokNumber, tokNewline, tokEOF},
		},
		{
			name: "string",
			src:  `"hello"`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "single quoted string",
			src:  `'hello'`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "triple quoted string",
			src:  `"""hello"""`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "raw string",
			src:  `r"a\nb"`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "bytes string",
			src:  `b"abc"`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "raw bytes string",
			src:  `rb"abc"`,
			want: []Token{tokString, tokNewline, tokEOF},
		},
		{
			name: "operators",
			src:  "+ - * /",
			want: []Token{tokAdd, tokSub, tokMul, tokDiv, tokNewline, tokEOF},
		},
		{
			name: "longest match wins",
			src:  "**",
			want: []Token{tokPow, tokNewline, tokEOF},
		},
		{
			name: "floor division",
			src:  "//",
			want: []Token{tokFloorDiv, tokNewline, tokEOF},
		},
		{
			name: "walrus",
			src:  ":=",
			want: []Token{tokWalrus, tokNewline, tokEOF},
		},
		{
			name: "ellipsis",
			src:  "...",
			want: []Token{tokEllipsis, tokNewline, tokEOF},
		},
		{
			name: "arrow",
			src:  "->",
			want: []Token{tokArrow, tokNewline, tokEOF},
		},
		{
			name: "comment is skipped",
			src:  "# a comment\nx",
			want: []Token{tokNewline, tokName, tokNewline, tokEOF},
		},
		{
			name: "newline",
			src:  "x\ny",
			want: []Token{tokName, tokNewline, tokName, tokNewline, tokEOF},
		},
		{
			name: "indent",
			src:  "if x:\n    y\n",
			want: []Token{tokIf, tokName, tokColon, tokNewline, tokIndent, tokName, tokNewline, tokDedent, tokNewline, tokEOF},
		},
		{
			name: "two indents",
			src:  "if x:\n    if y:\n        z\n",
			want: []Token{
				tokIf, tokName, tokColon, tokNewline,
				tokIndent,
				tokIf, tokName, tokColon, tokNewline,
				tokIndent,
				tokName, tokNewline,
				tokDedent, tokDedent,
				tokNewline,
				tokEOF,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := scanAll(t, test.src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("got %d tokens %v, want %d %v",
					len(got), got, len(test.want), test.want)
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Fatalf("token %d: got %v, want %v (all: %v)",
						i, got[i], test.want[i], got)
				}
			}
		})
	}
}

// TestScannerNumbers checks the value of each numeric literal.
func TestScannerNumbers(t *testing.T) {
	tests := []struct {
		src  string
		want pytypes.Object
	}{
		{"0", pytypes.Int(0)},
		{"123", pytypes.Int(123)},
		{"0xFF", pytypes.Int(255)},
		{"0o777", pytypes.Int(511)},
		{"0b1010", pytypes.Int(10)},
		{"1.5", pytypes.Float(1.5)},
		{"1e3", pytypes.Float(1000)},
		{".5", pytypes.Float(0.5)},
		{"1.", pytypes.Float(1)},
	}

	for _, test := range tests {
		t.Run(test.src, func(t *testing.T) {
			s := NewScanner(strings.NewReader(test.src), "<test>", pytypes.ExecMode)
			tok, err := s.Scan()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tok != tokNumber {
				t.Fatalf("got token %v, want a number", tok)
			}
			got := s.Value()
			if got != test.want {
				t.Fatalf("got %v (%T), want %v (%T)", got, got, test.want, test.want)
			}
		})
	}
}

// TestScannerStringValues checks the value of each string literal.
func TestScannerStringValues(t *testing.T) {
	tests := []struct {
		src  string
		want pytypes.Object
	}{
		{`"hello"`, pytypes.String("hello")},
		{`'hello'`, pytypes.String("hello")},
		{`""`, pytypes.String("")},
		{`"a\nb"`, pytypes.String("a\nb")},
		{`r"a\nb"`, pytypes.String(`a\nb`)},
		{`"""x"""`, pytypes.String("x")},
		{`b"abc"`, pytypes.Bytes([]byte("abc"))},
	}

	for _, test := range tests {
		t.Run(test.src, func(t *testing.T) {
			s := NewScanner(strings.NewReader(test.src), "<test>", pytypes.ExecMode)
			tok, err := s.Scan()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tok != tokString {
				t.Fatalf("got token %v, want a string", tok)
			}
			got := s.Value()
			if !sameValue(got, test.want) {
				t.Fatalf("got %v (%T), want %v (%T)", got, got, test.want, test.want)
			}
		})
	}
}

// sameValue compares two Python values. pytypes.Bytes is a slice, so it
// cannot be compared with ==.
func sameValue(a, b pytypes.Object) bool {
	if ab, ok := a.(pytypes.Bytes); ok {
		bb, ok := b.(pytypes.Bytes)
		return ok && string(ab) == string(bb)
	}
	return a == b
}

// TestScannerErrors checks that the scanner rejects invalid input.
func TestScannerErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"leading zero", "0777"},
		{"invalid character", "x $ y"},
		{"unterminated string", `"abc`},
		{"empty hex", "0x"},
		{"bad hex", "0xZZ"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := scanAll(t, test.src)
			if err == nil {
				t.Fatalf("expected an error for %q", test.src)
			}
		})
	}
}

// TestScannerPositions checks that the scanner reports the position of
// each token.
func TestScannerPositions(t *testing.T) {
	src := "x = 1\ny = 2\n"
	s := NewScanner(strings.NewReader(src), "<test>", pytypes.ExecMode)

	var positions []ast.Pos
	for {
		tok, err := s.Scan()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		positions = append(positions, s.Pos())
		if tok == tokEOF {
			break
		}
	}

	if len(positions) < 4 {
		t.Fatalf("expected at least 4 positions, got %d", len(positions))
	}
	// The first token is on line 1. The value "2" is on line 2.
	if positions[0].Lineno != 1 {
		t.Errorf("first token on line %d, want 1", positions[0].Lineno)
	}
}

// TestSoftKeywords checks the soft keyword table and the scanner's
// treatment of soft keywords.
//
// The scanner emits a soft keyword as an ordinary name, because whether
// "match" is a keyword depends on what follows it, and the scanner
// cannot know that. The parser reclassifies the token later, using the
// softKeywords table. This test checks both halves of that contract:
// the table maps each soft keyword to the right token, and the scanner
// does not classify the soft keyword itself.
func TestSoftKeywords(t *testing.T) {
	want := map[string]Token{
		"match": tokMatch,
		"case":  tokCase,
		"type":  tokType,
		"lazy":  tokLazy,
	}

	if len(softKeywords) != len(want) {
		t.Errorf("softKeywords has %d entries, want %d", len(softKeywords), len(want))
	}

	for text, tok := range want {
		got, ok := softKeywords[text]
		if !ok {
			t.Errorf("softKeywords has no entry for %q", text)
			continue
		}
		if got != tok {
			t.Errorf("softKeywords[%q] = %v, want %v", text, got, tok)
		}
	}

	// The scanner must emit each soft keyword as an ordinary name.
	for text := range want {
		toks, err := scanAll(t, text)
		if err != nil {
			t.Errorf("unexpected error scanning %q: %v", text, err)
			continue
		}
		if len(toks) < 2 {
			t.Errorf("scanning %q gave %d tokens, want at least 2", text, len(toks))
			continue
		}
		if toks[0] != tokName {
			t.Errorf("scanner emitted %v for soft keyword %q, want %v", toks[0], text, tokName)
		}
	}

	// A word that is not a soft keyword must not be in the table.
	if _, ok := softKeywords["def"]; ok {
		t.Error(`softKeywords has an entry for "def", which is a hard keyword`)
	}
	if _, ok := softKeywords["variable"]; ok {
		t.Error(`softKeywords has an entry for "variable", which is not a keyword`)
	}
}
