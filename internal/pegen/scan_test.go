// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

// formatTokens renders tokens as TYPE:"literal" strings for comparison.
func formatTokens(toks []Token) []string {
	out := make([]string, len(toks))
	for i, tok := range toks {
		out[i] = fmt.Sprintf("%s:%q", tok.Type, tok.String)
	}
	return out
}

// TestTokenizeStreams checks the filtered token stream of the scanner on the
// constructs the .gram meta-language uses: comments, indentation, brackets,
// continuations and strings.
func TestTokenizeStreams(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "simple line",
			src:  "x = 1\n",
			want: []string{`NAME:"x"`, `OP:"="`, `NUMBER:"1"`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "comments and blank lines are filtered",
			src:  "# c\na = 1 # tail\n\nb = 2\n",
			want: []string{
				`NAME:"a"`, `OP:"="`, `NUMBER:"1"`, `NEWLINE:"\n"`,
				`NAME:"b"`, `OP:"="`, `NUMBER:"2"`, `NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "indent and dedent",
			src:  "if x:\n    y\n    z\nw\n",
			want: []string{
				`NAME:"if"`, `NAME:"x"`, `OP:":"`, `NEWLINE:"\n"`,
				`INDENT:"    "`, `NAME:"y"`, `NEWLINE:"\n"`, `NAME:"z"`, `NEWLINE:"\n"`,
				`DEDENT:""`, `NAME:"w"`, `NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "nested dedent",
			src:  "a:\n  b\n  c:\n    d\n  e\nf\n",
			want: []string{
				`NAME:"a"`, `OP:":"`, `NEWLINE:"\n"`,
				`INDENT:"  "`, `NAME:"b"`, `NEWLINE:"\n"`, `NAME:"c"`, `OP:":"`, `NEWLINE:"\n"`,
				`INDENT:"    "`, `NAME:"d"`, `NEWLINE:"\n"`,
				`DEDENT:""`, `NAME:"e"`, `NEWLINE:"\n"`, `DEDENT:""`,
				`NAME:"f"`, `NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "three-space indent literal",
			src:  "a:\n   | x\nb:\n    | y\n",
			want: []string{
				`NAME:"a"`, `OP:":"`, `NEWLINE:"\n"`,
				`INDENT:"   "`, `OP:"|"`, `NAME:"x"`, `NEWLINE:"\n"`, `DEDENT:""`,
				`NAME:"b"`, `OP:":"`, `NEWLINE:"\n"`,
				`INDENT:"    "`, `OP:"|"`, `NAME:"y"`, `NEWLINE:"\n"`, `DEDENT:""`,
				`ENDMARKER:""`,
			},
		},
		{
			name: "brackets suppress newline and indent",
			src:  "x = (1,\n  2)\n",
			want: []string{
				`NAME:"x"`, `OP:"="`, `OP:"("`, `NUMBER:"1"`, `OP:","`,
				`NUMBER:"2"`, `OP:")"`, `NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "action braces suppress newline and indent",
			src:  "r: a { f(\n    x) }\n",
			want: []string{
				`NAME:"r"`, `OP:":"`, `NAME:"a"`, `OP:"{"`, `NAME:"f"`,
				`OP:"("`, `NAME:"x"`, `OP:")"`, `OP:"}"`, `NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "backslash line continuation",
			src:  "x = 1 + \\\n 2\n",
			want: []string{
				`NAME:"x"`, `OP:"="`, `NUMBER:"1"`, `OP:"+"`, `NUMBER:"2"`,
				`NEWLINE:"\n"`, `ENDMARKER:""`,
			},
		},
		{
			name: "EOF without newline",
			src:  "x = 1",
			want: []string{
				`NAME:"x"`, `OP:"="`, `NUMBER:"1"`, `NEWLINE:""`, `ENDMARKER:""`,
			},
		},
		{
			name: "empty input",
			src:  "",
			want: []string{`ENDMARKER:""`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			toks, err := Tokenize([]byte(tc.src))
			if err != nil {
				t.Fatalf("Tokenize(%q): %v", tc.src, err)
			}
			got := formatTokens(toks)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Tokenize(%q)\n got  %v\n want %v", tc.src, got, tc.want)
			}
		})
	}
}

// TestStringLiteralTokens checks that string prefixes, escapes and
// triple-quoted multi-line strings scan as one STRING token with pegen's
// literal text.
func TestStringLiteralTokens(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "escaped single quote",
			src:  "s = 'a\\'b'\n",
			want: []string{`NAME:"s"`, `OP:"="`, `STRING:"'a\\'b'"`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "escaped double quote",
			src:  "s = \"a\\\"b\"\n",
			want: []string{`NAME:"s"`, `OP:"="`, `STRING:"\"a\\\"b\""`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "triple quoted multiline",
			src:  "s = '''a\nb'''\n",
			want: []string{`NAME:"s"`, `OP:"="`, `STRING:"'''a\nb'''"`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "raw prefix",
			src:  "s = r'\\n'\n",
			want: []string{`NAME:"s"`, `OP:"="`, `STRING:"r'\\n'"`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "two letter prefix",
			src:  "s = rb\"\\x\"\n",
			want: []string{`NAME:"s"`, `OP:"="`, `STRING:"rb\"\\x\""`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
		{
			name: "invalid prefix is a name then a string",
			src:  "s = kf\"x\"\n",
			want: []string{`NAME:"s"`, `OP:"="`, `NAME:"kf"`, `STRING:"\"x\""`, `NEWLINE:"\n"`, `ENDMARKER:""`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			toks, err := Tokenize([]byte(tc.src))
			if err != nil {
				t.Fatalf("Tokenize: %v", err)
			}
			got := formatTokens(toks)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got  %v\nwant %v", got, tc.want)
			}
		})
	}
}

// TestNumberAndOperatorTokens checks numbers and the longest-match operator
// scanning.
func TestNumberAndOperatorTokens(t *testing.T) {
	src := "x = 0x1f + 1_000 + 1.5e-3 + 2j + .5 + 1. + a->b != c == d ... := ? $ ! ~ @ **= //=\n"
	toks, err := Tokenize([]byte(src))
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	want := []string{
		`NAME:"x"`, `OP:"="`, `NUMBER:"0x1f"`, `OP:"+"`, `NUMBER:"1_000"`, `OP:"+"`,
		`NUMBER:"1.5e-3"`, `OP:"+"`, `NUMBER:"2j"`, `OP:"+"`, `NUMBER:".5"`, `OP:"+"`,
		`NUMBER:"1."`, `OP:"+"`, `NAME:"a"`, `OP:"->"`, `NAME:"b"`, `OP:"!="`,
		`NAME:"c"`, `OP:"=="`, `NAME:"d"`, `OP:"..."`, `OP:":="`, `OP:"?"`, `OP:"$"`,
		`OP:"!"`, `OP:"~"`, `OP:"@"`, `OP:"**="`, `OP:"//="`, `NEWLINE:"\n"`, `ENDMARKER:""`,
	}
	got := formatTokens(toks)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

// TestScannerPositions checks that every token carries its 1-based start
// position and that a comment-only line does not change the indentation
// stack.
func TestScannerPositions(t *testing.T) {
	src := "# comment\nif x:\n    y\n  # indented comment\nz\n"
	toks, err := Tokenize([]byte(src))
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	want := []struct {
		typ TokenType
		lit string
		pos Position
	}{
		{TokenName, "if", Position{2, 1}},
		{TokenName, "x", Position{2, 4}},
		{TokenOp, ":", Position{2, 5}},
		{TokenNewline, "\n", Position{2, 6}},
		{TokenIndent, "    ", Position{3, 1}},
		{TokenName, "y", Position{3, 5}},
		{TokenNewline, "\n", Position{3, 6}},
		{TokenDedent, "", Position{5, 1}},
		{TokenName, "z", Position{5, 1}},
		{TokenNewline, "\n", Position{5, 2}},
		{TokenEndMarker, "", Position{6, 1}},
	}
	if len(toks) != len(want) {
		t.Fatalf("token count = %d, want %d: %v", len(toks), len(want), formatTokens(toks))
	}
	for i, w := range want {
		got := toks[i]
		if got.Type != w.typ || got.String != w.lit || got.Pos != w.pos {
			t.Errorf("token %d = (%s %q %v), want (%s %q %v)",
				i, got.Type, got.String, got.Pos, w.typ, w.lit, w.pos)
		}
	}
}

// TestNestedDedentPositions checks the position of a dedent to a partial
// indentation level and of a triple-quoted string's following newline.
func TestNestedDedentAndMultilinePositions(t *testing.T) {
	toks, err := Tokenize([]byte("a:\n  b\n  c:\n    d\n  e\n"))
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	var dedents []Position
	for _, tok := range toks {
		if tok.Type == TokenDedent {
			dedents = append(dedents, tok.Pos)
		}
	}
	want := []Position{{5, 3}, {6, 1}}
	if !reflect.DeepEqual(dedents, want) {
		t.Fatalf("dedent positions = %v, want %v", dedents, want)
	}

	toks, err = Tokenize([]byte("s = '''a\nb'''\n"))
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	for _, tok := range toks {
		if tok.Type == TokenNewline {
			if tok.Pos != (Position{2, 5}) {
				t.Fatalf("newline after triple string at %v, want 2:5", tok.Pos)
			}
			return
		}
	}
	t.Fatal("no NEWLINE token after triple string")
}

// TestScannerErrors checks that every malformed lexical construct returns a
// *ParseError with the right line, column and message.
func TestScannerErrors(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		line    int
		col     int
		message string
	}{
		{
			name:    "unterminated single string",
			src:     "x = 'abc\n",
			line:    1,
			col:     5,
			message: "unterminated string literal",
		},
		{
			name:    "unterminated double string at EOF",
			src:     "x = \"abc",
			line:    1,
			col:     5,
			message: "unterminated string literal",
		},
		{
			name:    "unterminated triple string",
			src:     "x = '''abc\n",
			line:    1,
			col:     5,
			message: "EOF in multi-line string",
		},
		{
			name:    "unindent mismatch",
			src:     "a:\n    b\n  c\n",
			line:    3,
			col:     3,
			message: "unindent does not match any outer indentation level",
		},
		{
			name:    "unclosed bracket at EOF",
			src:     "x = (1,\n",
			line:    2,
			col:     1,
			message: "unexpected EOF in multi-line statement",
		},
		{
			name:    "bad line continuation",
			src:     "x = \\ y\n",
			line:    1,
			col:     5,
			message: "unexpected character after line continuation character",
		},
		{
			name:    "line continuation at EOF",
			src:     "x = \\\n",
			line:    2,
			col:     1,
			message: "unexpected EOF in multi-line statement",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Tokenize([]byte(tc.src))
			if err == nil {
				t.Fatalf("Tokenize(%q) succeeded, want error", tc.src)
			}
			var pe *ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("error type %T, want *ParseError: %v", err, err)
			}
			if pe.Line != tc.line || pe.Col != tc.col {
				t.Fatalf("error at %d:%d, want %d:%d: %v", pe.Line, pe.Col, tc.line, tc.col, err)
			}
			if !strings.Contains(pe.Message, tc.message) {
				t.Fatalf("message %q does not contain %q", pe.Message, tc.message)
			}
		})
	}
}

// TestTokenTypeAndPositionStrings checks the string forms of every token type
// and of Position.
func TestTokenTypeAndPositionStrings(t *testing.T) {
	want := map[TokenType]string{
		TokenError:         "ERRORTOKEN",
		TokenName:          "NAME",
		TokenNumber:        "NUMBER",
		TokenString:        "STRING",
		TokenNewline:       "NEWLINE",
		TokenIndent:        "INDENT",
		TokenDedent:        "DEDENT",
		TokenOp:            "OP",
		TokenEndMarker:     "ENDMARKER",
		TokenFStringStart:  "FSTRING_START",
		TokenFStringMiddle: "FSTRING_MIDDLE",
		TokenFStringEnd:    "FSTRING_END",
		TokenType(-1):      "UNKNOWN",
	}
	for typ, s := range want {
		if got := typ.String(); got != s {
			t.Errorf("TokenType(%d).String() = %q, want %q", typ, got, s)
		}
	}
	if got := (Position{3, 14}).String(); got != "3:14" {
		t.Errorf("Position.String() = %q, want 3:14", got)
	}
}

// TestTokenizeCarriedGrammars pins the scanner's token stream over the
// carried grammars against counts measured with CPython's pegen tokenizer on
// 2026-12-30.  The sha256 test pins the exact input bytes.
func TestTokenizeCarriedGrammars(t *testing.T) {
	tests := []struct {
		file  string
		count map[TokenType]int
	}{
		{
			file: "../../Grammar/python.gram",
			count: map[TokenType]int{
				TokenOp:        6965,
				TokenName:      4578,
				TokenString:    1147,
				TokenNewline:   921,
				TokenIndent:    239,
				TokenDedent:    239,
				TokenNumber:    41,
				TokenEndMarker: 1,
			},
		},
		{
			file: "../../Grammar/metagrammar.gram",
			count: map[TokenType]int{
				TokenOp:        480,
				TokenName:      317,
				TokenString:    56,
				TokenNewline:   81,
				TokenIndent:    19,
				TokenDedent:    19,
				TokenNumber:    6,
				TokenEndMarker: 1,
			},
		},
	}
	for _, tc := range tests {
		src, err := os.ReadFile(tc.file)
		if err != nil {
			t.Fatal(err)
		}
		toks, err := Tokenize(src)
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		got := map[TokenType]int{}
		for _, tok := range toks {
			got[tok.Type]++
		}
		if !reflect.DeepEqual(got, tc.count) {
			t.Fatalf("%s token counts\n got  %v\n want %v", tc.file, got, tc.count)
		}
	}
}
