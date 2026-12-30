// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// These tests cover the scanner fixes the structural parser needed: multi-line
// triple-quoted strings that span physical lines, trailing whitespace and
// trailing comments ending a logical line, backslash line continuations, and
// PEP 515 underscores after a base prefix.

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// scanKinds returns the token kinds and values for src.
func scanKinds(t *testing.T, src string) ([]Token, []string) {
	t.Helper()
	s := NewScanner(strings.NewReader(src), "<test>", pytypes.ExecMode)
	var kinds []Token
	var values []string
	for {
		tok, err := s.Scan()
		if err != nil {
			t.Fatalf("Scan(%q): %v", src, err)
		}
		kinds = append(kinds, tok)
		values = append(values, s.Text())
		if tok == tokEOF {
			return kinds, values
		}
	}
}

// TestScannerMultilineTripleQuotedString checks that a triple-quoted string
// spanning lines terminates instead of looping, keeps the newline in its
// value, and lets scanning continue on the following line.
func TestScannerMultilineTripleQuotedString(t *testing.T) {
	src := "x = '''a\nb'''\ny = 2\n"
	s := NewScanner(strings.NewReader(src), "<test>", pytypes.ExecMode)
	tok, err := s.Scan()
	if err != nil || tok != tokName {
		t.Fatalf("first token = %v, %v; want name", tok, err)
	}
	if tok, _ = s.Scan(); tok != tokAssign {
		t.Fatalf("second token = %v, want =", tok)
	}
	tok, err = s.Scan()
	if err != nil || tok != tokString {
		t.Fatalf("string token = %v, %v; want string", tok, err)
	}
	if got := s.Value(); got != pytypes.String("a\nb") {
		t.Errorf("string value = %q, want %q", got, "a\nb")
	}
	if got := s.Text(); got != `'''a`+"\nb'''" {
		t.Errorf("string text = %q", got)
	}
	if tok, _ = s.Scan(); tok != tokNewline {
		t.Errorf("token after string = %v, want newline", tok)
	}
}

// TestScannerTrailingCommentAndSpaceEndLine checks that a trailing comment
// or trailing whitespace ends a logical line with NEWLINE.
func TestScannerTrailingCommentAndSpaceEndLine(t *testing.T) {
	for _, src := range []string{"x = 1 # comment\ny = 2\n", "x = 1   \ny = 2\n"} {
		kinds, _ := scanKinds(t, src)
		want := []Token{tokName, tokAssign, tokNumber, tokNewline, tokName, tokAssign, tokNumber, tokNewline, tokEOF}
		if len(kinds) != len(want) {
			t.Fatalf("scan(%q) = %v, want %v", src, kinds, want)
		}
		for i := range want {
			if kinds[i] != want[i] {
				t.Fatalf("scan(%q) token %d = %v, want %v", src, i, kinds[i], want[i])
			}
		}
	}
}

// TestScannerLineContinuation checks that a backslash at the end of a line
// joins the next physical line without a NEWLINE.
func TestScannerLineContinuation(t *testing.T) {
	src := "x = 1 + \\\n    2\n"
	kinds, _ := scanKinds(t, src)
	want := []Token{tokName, tokAssign, tokNumber, tokAdd, tokNumber, tokNewline, tokEOF}
	if len(kinds) != len(want) {
		t.Fatalf("tokens = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Errorf("token %d = %v, want %v", i, kinds[i], want[i])
		}
	}
}

// TestScannerBasePrefixUnderscores checks PEP 515 underscores after a base
// prefix and in an all-zero decimal literal.
func TestScannerBasePrefixUnderscores(t *testing.T) {
	cases := []struct {
		src  string
		want pytypes.Object
	}{
		{"0x_FF", pytypes.Int(255)},
		{"0x_f_f", pytypes.Int(255)},
		{"0o_7", pytypes.Int(7)},
		{"0b_10", pytypes.Int(2)},
		{"0_0", pytypes.Int(0)},
	}
	for _, tc := range cases {
		s := NewScanner(strings.NewReader(tc.src), "<test>", pytypes.ExecMode)
		tok, err := s.Scan()
		if err != nil || tok != tokNumber {
			t.Fatalf("Scan(%q) = %v, %v; want number", tc.src, tok, err)
		}
		if got := s.Value(); got != tc.want {
			t.Errorf("Value(%q) = %v, want %v", tc.src, got, tc.want)
		}
	}
}
