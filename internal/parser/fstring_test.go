// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the parser layer of basic PEP 498 f-strings: the token pieces the
// lexer emits for a literal, the accepted forms (prefixes, quotes, conversions,
// format specs, nested spec fields, escaped braces, debug '=' and implicit
// concatenation) and the rejected forms with CPython 3.15's messages.
//
// Recorded deviations from CPython 3.15: a syntax error inside a replacement
// field expression carries gpython's own parser message (prefixed with
// "f-string: "), and some malformed nested format-spec cases report
// "f-string: expecting '}'" where CPython reports "f-string: expecting '}', or
// format specs".

package parser

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestFStringLexPieces checks that the lexer expands an f-string into the
// FSTRING_START / FSTRING_MIDDLE / expression / FSTRING_CONVERSION /
// FSTRING_END token sequence.
func TestFStringLexPieces(t *testing.T) {
	toks, err := LexString(`f"a{x!r:>10}b"`, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("LexString failed: %v", err)
	}
	var got []string
	for _, tok := range toks {
		switch tok.token {
		case EVAL_INPUT, NEWLINE, ENDMARKER:
			continue
		}
		name := tokenToString[tok.token]
		if tok.value != nil {
			switch v := tok.value.(type) {
			case pytypes.String:
				name += "(" + string(v) + ")"
			}
		}
		if tok.token == '{' || tok.token == '}' || tok.token == ':' {
			name = string(rune(tok.token))
		}
		got = append(got, name)
	}
	want := []string{
		"FSTRING_START",
		"FSTRING_MIDDLE(a)",
		"{",
		"NAME(x)",
		"FSTRING_CONVERSION(r)",
		":",
		"FSTRING_MIDDLE(>10)",
		"}",
		"FSTRING_MIDDLE(b)",
		"FSTRING_END",
	}
	if len(got) != len(want) {
		t.Fatalf("token count = %d, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestFStringGrammarAccepts checks the basic f-string forms parse.
func TestFStringGrammarAccepts(t *testing.T) {
	valid := []string{
		`f""`,
		`f''`,
		`f"hello"`,
		`F"hello"`,
		`f"""triple"""`,
		`f'''triple'''`,
		`rf"\n"`,
		`fr"\n"`,
		`Rf"\n{x}"`,
		`fR"\n{x}"`,
		`f"{x}"`,
		`f"a{x}b"`,
		`f"{x!s}"`,
		`f"{x!r}"`,
		`f"{x!a}"`,
		`f"{x:>10}"`,
		`f"{x!r:>10}"`,
		`f"{x:}"`,
		`f"{x:{w}.{p}f}"`,
		`f"{x:{w}}"`,
		`f"{{}}"`,
		`f"{{x}}"`,
		`f"{{{{x}}}}"`,
		`f"{x + 1}"`,
		`f"{f(1, 2)}"`,
		`f"{a[0]}"`,
		`f"{ {'k': 1}['k'] }"`,
		`f"{'a'}"`,
		`f'{"a"}'`,
		`f"{(lambda v: v * 2)(3)}"`,
		`f"{x, y}"`,
		`f"{x!r:>{w}}"`,
		`f"{x=}"`,
		`f"{x = }"`,
		`f"{x=!s}"`,
		`f"{x=:>10}"`,
		`f"a{x}" "b"`,
		`"a" f"{x}"`,
		`f"{x}" f"{y}"`,
		`f"a\nb{x}"`,
		`f"""a
{x}"""`,
	}
	for _, src := range valid {
		if _, err := ParseString(src, pytypes.EvalMode); err != nil {
			t.Errorf("ParseString(%q) failed: %v", src, err)
		}
	}
}

// fstringSyntaxText returns the SyntaxError message of err, or "" when err is
// not a SyntaxError.
func fstringSyntaxText(err error) string {
	exc, ok := err.(*pytypes.Exception)
	if !ok || exc.Type() != pytypes.SyntaxError {
		return ""
	}
	args, ok := exc.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		return ""
	}
	msg, _ := args[0].(pytypes.String)
	return string(msg)
}

// TestFStringGrammarRejects checks the invalid f-string forms and the messages
// CPython 3.15 reports for them.
func TestFStringGrammarRejects(t *testing.T) {
	tests := []struct {
		src string
		msg string
	}{
		{`f"{x!z}"`, `f-string: invalid conversion character 'z': expected 's', 'r', or 'a'`},
		{`f"{}"`, `f-string: valid expression required before '}'`},
		{`f"{ }"`, `f-string: valid expression required before '}'`},
		{`f"{x"`, `f-string: expecting '}'`},
		{`f"x}"`, `f-string: single '}' is not allowed`},
		{`f"}"`, `f-string: single '}' is not allowed`},
		{`f"{{{"`, `f-string: expecting '}'`},
		{`f"{x!}"`, `f-string: missing conversion character`},
		{`f"{x! r}"`, `f-string: conversion type must come right after the exclamation mark`},
		{`f"{!r}"`, `f-string: valid expression required before '!'`},
		{`f"{:}"`, `f-string: valid expression required before ':'`},
		{`f"{x!r!s}"`, `f-string: expecting ':' or '}'`},
		{`f"{"`, `f-string: expecting '}'`},
		{`f"abc`, `unterminated f-string literal (detected at line 1)`},
		{`f"""abc`, `unterminated triple-quoted f-string literal (detected at line 1)`},
		{`f"abc
"`, `unterminated f-string literal (detected at line 1)`},
		{`f"{lambda x: x}"`, `f-string: lambda expressions are not allowed without parentheses`},
	}
	for _, test := range tests {
		_, err := ParseString(test.src, pytypes.EvalMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError", test.src)
			continue
		}
		if txt := fstringSyntaxText(err); txt != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, txt, test.msg)
		}
	}
}

// TestFStringParseErrorIsSyntaxError checks that a malformed expression inside
// replacement braces is reported as a SyntaxError. Deviation: the message is
// gpython's goyacc/lexer diagnostic ("unexpected EOF while parsing" or "invalid
// syntax"), not CPython's per-f-string PEG wording.
func TestFStringParseErrorIsSyntaxError(t *testing.T) {
	_, err := ParseString(`f"{1 +}"`, pytypes.EvalMode)
	if err == nil {
		t.Fatal(`f"{1 +}" parsed, want SyntaxError`)
	}
	if msg := fstringSyntaxText(err); msg == "" {
		t.Errorf("error is %v, want a SyntaxError with a message", err)
	}
}
