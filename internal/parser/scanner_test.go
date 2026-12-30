// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file tests the scanner for the hand-written parser.
//
// The scanner is tested on its own, before the parser is built on top of
// it. A scanner bug would be much harder to find through the parser.

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// scanAll scans src to completion and returns the tokens.
func scanAll(t *testing.T, src string) ([]Token, error) {
	t.Helper()
	toks, _, err := scanAllWithText(t, src)
	return toks, err
}

// scanAllWithText scans src to completion and returns the tokens and the
// source text of each token.
func scanAllWithText(t *testing.T, src string) ([]Token, []string, error) {
	t.Helper()
	s := NewScanner(strings.NewReader(src), "<test>", pytypes.ExecMode)
	var toks []Token
	var texts []string
	for {
		tok, err := s.Scan()
		if err != nil {
			return toks, texts, err
		}
		toks = append(toks, tok)
		texts = append(texts, s.Text())
		if tok == tokEOF {
			return toks, texts, nil
		}
		if len(toks) > 10000 {
			t.Fatal("scanner did not terminate")
		}
	}
}

// scannerGoldenCase is one record of the CPython tokenize golden.
type scannerGoldenCase struct {
	Name   string      `json:"name"`
	Src    string      `json:"src"`
	Tokens [][2]string `json:"tokens"`
}

// loadScannerGolden reads testdata/scanner_tokens_golden.jsonl, skipping the
// provenance header lines.
func loadScannerGolden(t *testing.T) []scannerGoldenCase {
	t.Helper()
	f, err := os.Open("testdata/scanner_tokens_golden.jsonl")
	if err != nil {
		t.Fatalf("open scanner golden: %v", err)
	}
	defer f.Close()
	var cases []scannerGoldenCase
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var rec scannerGoldenCase
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("scanner golden line %q: %v", line, err)
		}
		cases = append(cases, rec)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read scanner golden: %v", err)
	}
	if len(cases) == 0 {
		t.Fatal("scanner golden has no records")
	}
	return cases
}

// keywordTokenSet is the set of hard keyword tokens, built from keywords so
// that scannerTokenKind can map a keyword back to CPython's NAME.
var keywordTokenSet = func() map[Token]bool {
	m := make(map[Token]bool, len(keywords))
	for _, tok := range keywords {
		m[tok] = true
	}
	return m
}()

// operatorTokenSet is the set of operator tokens, built from
// scannerOperators so that scannerTokenKind can map them to CPython's OP.
var operatorTokenSet = func() map[Token]bool {
	m := make(map[Token]bool, len(scannerOperators))
	for _, op := range scannerOperators {
		m[op.tok] = true
	}
	return m
}()

// scannerTokenKind maps a scanner token kind to the kind CPython's tokenize
// reports for the same token.
//
// tokenize calls every identifier and every keyword NAME, and every operator
// OP. The scanner names a keyword after its source spelling (tokDef, tokIf),
// so a keyword token maps back to NAME; the scanner's operator tokens map to
// OP, and the conversion marker '!' inside an f-string or t-string field is
// OP as well. The f-string and t-string pieces keep CPython's FSTRING_* and
// TSTRING_* kind names. The structural tokens keep their own names, and the
// scanner's end-of-input token, EOF, is tokenize's ENDMARKER. Any other token
// keeps its scanner name so a mismatch is reported instead of being
// mislabelled.
func scannerTokenKind(tok Token) string {
	switch tok {
	case tokName:
		return "NAME"
	case tokNumber:
		return "NUMBER"
	case tokString:
		return "STRING"
	case tokNewline:
		return "NEWLINE"
	case tokIndent:
		return "INDENT"
	case tokDedent:
		return "DEDENT"
	case tokEOF:
		return "ENDMARKER"
	case tokFstringStart:
		return "FSTRING_START"
	case tokFstringMiddle:
		return "FSTRING_MIDDLE"
	case tokFstringEnd:
		return "FSTRING_END"
	case tokTstringStart:
		return "TSTRING_START"
	case tokTstringMiddle:
		return "TSTRING_MIDDLE"
	case tokTstringEnd:
		return "TSTRING_END"
	case tokBang:
		return "OP"
	}
	if keywordTokenSet[tok] {
		return "NAME"
	}
	if operatorTokenSet[tok] {
		return "OP"
	}
	return tok.String()
}

// scannerTokenHasText reports whether the golden compares a token's source
// text. tokenize records the newline text for NEWLINE and the indentation
// whitespace for INDENT, while the scanner deliberately stores no text for
// NEWLINE, INDENT, DEDENT and ENDMARKER, so those four compare the kind
// alone.
func scannerTokenHasText(kind string) bool {
	switch kind {
	case "NEWLINE", "INDENT", "DEDENT", "ENDMARKER":
		return false
	}
	return true
}

// TestScannerTokens checks the scanner's token stream against the CPython
// 3.15.2 tokenize golden in testdata/scanner_tokens_golden.jsonl.
//
// The golden records, per case, CPython's tokenize kind name and the source
// text of each token. tokenize calls every keyword and every operator NAME
// and OP, so scannerTokenKind maps the scanner's keyword tokens back to NAME
// and its operator tokens to OP. COMMENT and NL are not in the golden: the
// scanner discards comments and non-logical newlines. NEWLINE, INDENT, DEDENT
// and ENDMARKER have no source text in the scanner, so those four compare
// the kind alone.
//
// The golden is generated from CPython by make_scanner_tokens_golden.py and
// is never regenerated from gpython.
func TestScannerTokens(t *testing.T) {
	for _, test := range loadScannerGolden(t) {
		t.Run(test.Name, func(t *testing.T) {
			got, texts, err := scanAllWithText(t, test.Src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(test.Tokens) {
				t.Fatalf("got %d tokens, want %d (got kinds %v texts %q; want %v)",
					len(got), len(test.Tokens), scannerKinds(got), texts, test.Tokens)
			}
			for i, want := range test.Tokens {
				kind := scannerTokenKind(got[i])
				if kind != want[0] {
					t.Fatalf("token %d: got kind %s, want %s (all kinds: %v)",
						i, kind, want[0], scannerKinds(got))
				}
				if scannerTokenHasText(want[0]) && texts[i] != want[1] {
					t.Fatalf("token %d (%s): got text %q, want %q",
						i, kind, texts[i], want[1])
				}
			}
		})
	}
}

// scannerKinds maps every token in toks to its CPython tokenize kind name,
// for a readable failure report.
func scannerKinds(toks []Token) []string {
	kinds := make([]string, len(toks))
	for i, tok := range toks {
		kinds[i] = scannerTokenKind(tok)
	}
	return kinds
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
