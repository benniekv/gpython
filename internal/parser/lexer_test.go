// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

func TestCountIndent(t *testing.T) {
	for _, test := range []struct {
		in       string
		expected int
	}{
		{"", 0},
		{" ", 1},
		{"  ", 2},
		{"   ", 3},
		{"    ", 4},
		{"     ", 5},
		{"      ", 6},
		{"       ", 7},
		{"        ", 8},
		{"\t", 8},
		{"\t\t", 16},
		{"\t\t\t", 24},
		{"\t ", 9},
		{"\t  ", 10},
		{" \t", 8},
		{"  \t", 8},
		{"   \t", 8},
		{"    \t", 8},
		{"     \t", 8},
		{"      \t", 8},
		{"       \t", 8},
		{"        \t", 16},
		{"         \t", 16},
		{"               \t", 16},
		{"                \t", 24},
		{"               \t ", 17},
		{"                \t ", 25},
	} {
		got := countIndent(test.in)
		if got != test.expected {
			t.Errorf("countIndent(%q) expecting %d got %d", test.in, test.expected, got)
		}
	}
}

func TestLexToken(t *testing.T) {
	yylval := &yySymType{}
	for _, test := range []struct {
		token       int
		valueString string
		valueObj    pytypes.Object
		expected    string
	}{
		{NAME, "potato", nil, `"NAME" (57348) = pytypes.String{potato} 0:0`},
		{STRING, "", pytypes.String("potato"), `"STRING" (57351) = pytypes.String{potato} 0:0`},
		{NUMBER, "", pytypes.Int(1), `"NUMBER" (57352) = pytypes.Int{1} 0:0`},
		{'+', "", nil, `"+" (43) 0:0`},
		{LTLTEQ, "", nil, `"<<=" (57367) 0:0`},
	} {
		yylval.str = test.valueString
		yylval.obj = test.valueObj
		lt := newLexToken(test.token, yylval)
		got := lt.String()
		if got != test.expected {
			t.Errorf("newLexToken(%d,%q,%v) expecting %q got %q", test.token, test.valueString, test.valueObj, test.expected, got)
		}
	}

}

func TestLexTokensEq(t *testing.T) {
	for _, test := range []struct {
		as       LexTokens
		bs       LexTokens
		expected bool
	}{
		{
			LexTokens{},
			LexTokens{},
			true,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			true,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			false,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NUMBER, pytypes.Int(2), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			false,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			false,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
				{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
				{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			true,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
				{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
				{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			false,
		},
	} {
		got := test.as.Eq(test.bs)
		if got != test.expected {
			t.Errorf("LexTokensEq(%v, %v) expecting %v got %v", test.as, test.bs, test.expected, got)
		}
	}
}

func TestLexTokensString(t *testing.T) {
	for _, test := range []struct {
		as       LexTokens
		expected string
	}{
		{
			LexTokens{},
			"[]",
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			},
			`[{"NUMBER" (57352) = pytypes.Int{1} 1:0}, ]`,
		},
		{
			LexTokens{
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 2}},
				{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 3, ColOffset: 4}},
			},
			`[{"NUMBER" (57352) = pytypes.Int{1} 1:2}, {"NUMBER" (57352) = pytypes.Int{1} 3:4}, ]`,
		},
	} {
		got := test.as.String()
		if got != test.expected {
			t.Errorf("LexTokensString(%v) expecting %q got %q", test.as, test.expected, got)
		}
	}
}

func TestLex(t *testing.T) {
	for _, test := range []struct {
		in        string
		errString string
		mode      pytypes.CompileMode
		lts       LexTokens
	}{
		{"", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
		}},
		{"", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
		}},
		{"\n", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
		}},
		{"pass", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
		}},
		{"pass\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 4}},
			{ENDMARKER, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
		}},
		{"\n#hello\n  #comment\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
		}},
		{"\n#hello\n\f  #comment\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
		}},
		{"1\n 2\n", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{NUMBER, pytypes.Int(2), ast.Pos{Lineno: 2, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 2}},
			{DEDENT, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
		}},
		{"1", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
		}},
		{"01", "illegal decimal with leading zero 1:0", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
		}},
		{"1", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
		}},
		{"1 2 3", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(2), ast.Pos{Lineno: 1, ColOffset: 2}},
			{NUMBER, pytypes.Int(3), ast.Pos{Lineno: 1, ColOffset: 4}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 5}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 5}},
		}},
		{"01", "illegal decimal with leading zero 1:0", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
		}},
		{"1\n 2\r\n  3\r\n4\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{NUMBER, pytypes.Int(2), ast.Pos{Lineno: 2, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 2}},
			{INDENT, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{NUMBER, pytypes.Int(3), ast.Pos{Lineno: 3, ColOffset: 2}},
			{NEWLINE, nil, ast.Pos{Lineno: 3, ColOffset: 3}},
			{DEDENT, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
			{DEDENT, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
			{NUMBER, pytypes.Int(4), ast.Pos{Lineno: 4, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 4, ColOffset: 1}},
			{ENDMARKER, nil, ast.Pos{Lineno: 5, ColOffset: 0}},
		}},
		{"if 1:\n  pass \n pass\n", "Inconsistent indent 3:1", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{IF, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 3}},
			{':', nil, ast.Pos{Lineno: 1, ColOffset: 4}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 5}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 2, ColOffset: 2}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 6}},
		}},
		{"(\n  1\n)", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{'(', nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 2, ColOffset: 2}},
			{')', nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 3, ColOffset: 1}},
			{ENDMARKER, nil, ast.Pos{Lineno: 3, ColOffset: 1}},
		}},
		{"{\n  1\n}", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{'{', nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 2, ColOffset: 2}},
			{'}', nil, ast.Pos{Lineno: 3, ColOffset: 0}},
		}},
		{"[\n  1\n]", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{'[', nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 2, ColOffset: 2}},
			{']', nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 3, ColOffset: 1}},
		}},
		{"1\\\n2", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{NUMBER, pytypes.Int(2), ast.Pos{Lineno: 2, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 2, ColOffset: 1}},
		}},
		{"1\\\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
		}},
		{"1\\", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 1}},
		}},
		{"'1\\\n2'", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{STRING, pytypes.String("12"), ast.Pos{Lineno: 1, ColOffset: 0}},
		}},
		{"0x1234 +\t0.1-6.1j", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(0x1234), ast.Pos{Lineno: 1, ColOffset: 0}},
			{'+', nil, ast.Pos{Lineno: 1, ColOffset: 7}},
			{NUMBER, pytypes.Float(0.1), ast.Pos{Lineno: 1, ColOffset: 9}},
			{'-', nil, ast.Pos{Lineno: 1, ColOffset: 12}},
			{NUMBER, pytypes.Complex(complex(0, 6.1)), ast.Pos{Lineno: 1, ColOffset: 13}},
			{ENDMARKER, nil, ast.Pos{Lineno: 1, ColOffset: 17}},
		}},
		{"001", "illegal decimal with leading zero 1:0", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
		}},
		{"u'''1\n2\n'''", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{STRING, pytypes.String("1\n2\n"), ast.Pos{Lineno: 1, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 3, ColOffset: 3}},
		}},
		{"\"hello\n", "EOL while scanning string literal 1:1", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
		}},
		{"1 >>-3\na <<=+12", "", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{NUMBER, pytypes.Int(1), ast.Pos{Lineno: 1, ColOffset: 0}},
			{GTGT, nil, ast.Pos{Lineno: 1, ColOffset: 2}},
			{'-', nil, ast.Pos{Lineno: 1, ColOffset: 4}},
			{NUMBER, pytypes.Int(3), ast.Pos{Lineno: 1, ColOffset: 5}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 6}},
			{NAME, pytypes.String("a"), ast.Pos{Lineno: 2, ColOffset: 0}},
			{LTLTEQ, nil, ast.Pos{Lineno: 2, ColOffset: 2}},
			{'+', nil, ast.Pos{Lineno: 2, ColOffset: 5}},
			{NUMBER, pytypes.Int(12), ast.Pos{Lineno: 2, ColOffset: 6}},
			{ENDMARKER, nil, ast.Pos{Lineno: 2, ColOffset: 8}},
		}},
		{"$asdasd", "invalid syntax 1:0", "eval", LexTokens{
			{EVAL_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
		}},
		{"if True:\n   pass\n\n", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{IF, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{TRUE, nil, ast.Pos{Lineno: 1, ColOffset: 3}},
			{':', nil, ast.Pos{Lineno: 1, ColOffset: 7}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 8}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 2, ColOffset: 3}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 7}},
			{DEDENT, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
		}},
		{"while True:\n pass\nelse:\n return\n", "", "single", LexTokens{
			{SINGLE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{WHILE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{TRUE, nil, ast.Pos{Lineno: 1, ColOffset: 6}},
			{':', nil, ast.Pos{Lineno: 1, ColOffset: 10}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 11}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 2, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 5}},
			{DEDENT, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{ELSE, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{':', nil, ast.Pos{Lineno: 3, ColOffset: 4}},
			{NEWLINE, nil, ast.Pos{Lineno: 3, ColOffset: 5}},
			{INDENT, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
			{RETURN, nil, ast.Pos{Lineno: 4, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 4, ColOffset: 7}},
			{DEDENT, nil, ast.Pos{Lineno: 5, ColOffset: 0}},
			{NEWLINE, nil, ast.Pos{Lineno: 5, ColOffset: 0}},
		}},
		{"while True:\n pass\nelse:\n return\n", "", "exec", LexTokens{
			{FILE_INPUT, nil, ast.Pos{Lineno: 0, ColOffset: 0}},
			{WHILE, nil, ast.Pos{Lineno: 1, ColOffset: 0}},
			{TRUE, nil, ast.Pos{Lineno: 1, ColOffset: 6}},
			{':', nil, ast.Pos{Lineno: 1, ColOffset: 10}},
			{NEWLINE, nil, ast.Pos{Lineno: 1, ColOffset: 11}},
			{INDENT, nil, ast.Pos{Lineno: 2, ColOffset: 0}},
			{PASS, nil, ast.Pos{Lineno: 2, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 2, ColOffset: 5}},
			{DEDENT, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{ELSE, nil, ast.Pos{Lineno: 3, ColOffset: 0}},
			{':', nil, ast.Pos{Lineno: 3, ColOffset: 4}},
			{NEWLINE, nil, ast.Pos{Lineno: 3, ColOffset: 5}},
			{INDENT, nil, ast.Pos{Lineno: 4, ColOffset: 0}},
			{RETURN, nil, ast.Pos{Lineno: 4, ColOffset: 1}},
			{NEWLINE, nil, ast.Pos{Lineno: 4, ColOffset: 7}},
			{DEDENT, nil, ast.Pos{Lineno: 5, ColOffset: 0}},
			{ENDMARKER, nil, ast.Pos{Lineno: 5, ColOffset: 0}},
		}},
	} {
		lts, err := LexString(test.in, test.mode)
		errString := ""
		if err != nil {
			lineno := -1
			offset := -1
			if exc, ok := err.(*pytypes.Exception); ok {
				linenoObj, _ := exc.Dict.Get("lineno")
				lineno = int(linenoObj.(pytypes.Int))
				offsetObj, _ := exc.Dict.Get("offset")
				offset = int(offsetObj.(pytypes.Int))
				errString = fmt.Sprintf("%s %d:%d", exc.Args.(pytypes.Tuple)[0], lineno, offset)
			} else {
				panic("bad exception")
			}
		}
		if errString != test.errString || !lts.Eq(test.lts) {
			t.Errorf("Lex(%q) expecting (%v, %q) got (%v, %q)", test.in, test.lts, test.errString, lts, errString)
			n := len(lts)
			if len(test.lts) > n {
				n = len(test.lts)
			}
			for i := 0; i < n; i++ {
				var want, got LexToken
				if i < len(lts) {
					got = lts[i]
				}
				if i < len(test.lts) {
					want = test.lts[i]
				}
				if want != got {
					t.Logf(">>> want[%d] = %v", i, &want)
					t.Logf(">>>  got[%d] = %v", i, &got)
				}
			}
		}
	}
}

func TestLexerIsIdentifier(t *testing.T) {
	for _, test := range []struct {
		in    rune
		start bool
		char  bool
	}{
		{'a', true, true},
		{'r', true, true},
		{'z', true, true},
		{'A', true, true},
		{'R', true, true},
		{'Z', true, true},
		{'0', false, true},
		{'4', false, true},
		{'9', false, true},
		{'_', true, true},
		{'@', false, false},
		{'[', false, false},
		{' ', false, false},
		{'\t', false, false},
		{'µ', true, true},
		{'©', false, false},
		{'—', false, false},
	} {
		got := isIdentifierStart(test.in)
		if got != test.start {
			t.Errorf("isIdentifierStart(%q) got %v expected %v", test.in, got, test.start)
		}
		got = isIdentifierChar(test.in)
		if got != test.char {
			t.Errorf("isIdentifierChar(%q) got %v expected %v", test.in, got, test.char)
		}
	}

}

func TestLexerReadIdentifier(t *testing.T) {
	x := yyLex{}
	for _, test := range []struct {
		in       string
		expected string
		out      string
	}{
		{"", "", ""},
		{"1", "", "1"},
		{"potato", "potato", ""},
		{"break+", "break", "+"},
		{"_aAzZ09ß²¹", "_aAzZ09ß", "²¹"},
		{"123abc", "", "123abc"},
		{" abc", "", " abc"},
		{"+abc", "", "+abc"},
	} {
		x.line = test.in
		got := x.readIdentifier()
		if got != test.expected || x.line != test.out {
			t.Errorf("readIdentifier(%q) got %q remainder %q, expected %q remainder %q", test.in, got, x.line, test.expected, test.out)
		}
	}
}

func TestLexerReadIdentifierOrKeyword(t *testing.T) {
	x := yyLex{}
	for _, test := range []struct {
		in    string
		token int
		value string
		out   string
	}{
		{"", eof, "", ""},
		{"1", eof, "", "1"},
		{"potato", NAME, "potato", ""},
		{"break+", BREAK, "break", "+"},
		{"breaker+", NAME, "breaker", "+"},
		{"_aAzZ09ß²¹", NAME, "_aAzZ09ß", "²¹"},
		{"123abc", eof, "", "123abc"},
		{" abc", eof, "", " abc"},
		{"+abc", eof, "", "+abc"},
	} {
		x.line = test.in
		token, value := x.readIdentifierOrKeyword()
		if token != test.token || value != test.value || x.line != test.out {
			t.Errorf("readIdentifierOrKeyword(%q) got (%q,%q) remainder %q, expected (%q,%q) remainder %q", test.in, tokenToString[token], value, x.line, tokenToString[test.token], test.value, test.out)
		}
	}
}

func TestLexerReadOperator(t *testing.T) {
	x := yyLex{}
	for _, test := range []struct {
		in       string
		expected int
		out      string
	}{
		{"", eof, ""},
		{" <", eof, " <"},
		{"<", '<', ""},
		{"<+", '<', "+"},
		{"<< ", LTLT, " "},
		{"<<=", LTLTEQ, ""},
		{"<<< ", LTLT, "< "},
		{"<==", LTEQ, "="},
		{"/", '/', ""},
		{"//", DIVDIV, ""},
		{"=//", '=', "//"},
		{"//=", DIVDIVEQ, ""},
		{"....", ELIPSIS, "."},
	} {
		x.line = test.in
		got := x.readOperator()
		if got != test.expected || x.line != test.out {
			t.Errorf("readOperator(%q) got %q remainder %q, expected %q remainder %q", test.in, tokenToString[got], x.line, tokenToString[test.expected], test.out)
		}
	}
}

func TestLexerReadNumber(t *testing.T) {
	x := yyLex{}
	for _, test := range []struct {
		in    string
		token int
		value pytypes.Object
		out   string
	}{
		{"", eof, nil, ""},
		{"break", eof, pytypes.Object(nil), "break"},

		{"0o0", NUMBER, pytypes.Int(0), ""},
		{"0O765a", NUMBER, pytypes.Int(0765), "a"},
		{"0o0007779", NUMBER, pytypes.Int(0777), "9"},

		{"0x0", NUMBER, pytypes.Int(0), ""},
		{"0XaBcDeFg", NUMBER, pytypes.Int(0xABCDEF), "g"},
		{"0x000123z", NUMBER, pytypes.Int(0x123), "z"},
		{"0x0b", NUMBER, pytypes.Int(11), ""},

		{"0b0", NUMBER, pytypes.Int(0), ""},
		{"0B100", NUMBER, pytypes.Int(4), ""},
		{"0B0001112", NUMBER, pytypes.Int(7), "2"},

		{"1.", NUMBER, pytypes.Float(1), ""},
		{".1", NUMBER, pytypes.Float(.1), ""},
		{"0.1", NUMBER, pytypes.Float(0.1), ""},
		{"00000.10000", NUMBER, pytypes.Float(0.1), ""},
		{"1.E1", NUMBER, pytypes.Float(10), ""},
		{".1e1", NUMBER, pytypes.Float(1), ""},
		{"0.1e-01", NUMBER, pytypes.Float(0.01), ""},
		{"00000.10000E-000001", NUMBER, pytypes.Float(0.01), ""},
		{"1.j", NUMBER, pytypes.Complex(complex(0, 1)), ""},
		{".1j", NUMBER, pytypes.Complex(complex(0, .1)), ""},
		{"0.1j", NUMBER, pytypes.Complex(complex(0, 0.1)), ""},
		{"00000.10000j", NUMBER, pytypes.Complex(complex(0, 0.1)), ""},
		{"1.E1j", NUMBER, pytypes.Complex(complex(0, 10)), ""},
		{".1e1j", NUMBER, pytypes.Complex(complex(0, 1)), ""},
		{"0.1e-01j", NUMBER, pytypes.Complex(complex(0, 0.01)), ""},
		{"00000.10000E-000001j", NUMBER, pytypes.Complex(complex(0, 0.01)), ""},

		{"1", NUMBER, pytypes.Int(1), ""},
		{"1+2", NUMBER, pytypes.Int(1), "+2"},
		{"01", eofError, nil, "01"},
		{"00", NUMBER, pytypes.Int(0), ""},
		{"123", NUMBER, pytypes.Int(123), ""},
		{"0123", eofError, nil, "0123"},
		{"0123j", NUMBER, pytypes.Complex(complex(0, 123)), ""},
		{"00j", NUMBER, pytypes.Complex(complex(0, 0)), ""},
	} {
		x.line = test.in
		token, value := x.readNumber()
		if token != test.token || value != test.value || x.line != test.out {
			t.Errorf("readNumber(%q) got (%q,%T,%#v) remainder %q, expected (%q,%T,%#v) remainder %q", test.in, tokenToString[token], value, value, x.line, tokenToString[test.token], test.value, test.value, test.out)
		}
	}
}

func TestLexerReadString(t *testing.T) {
	for _, test := range []struct {
		in    string
		token int
		value pytypes.Object
		out   string
	}{
		{``, eof, nil, ``},
		{`1`, eof, nil, `1`},

		{`""a`, STRING, pytypes.String(""), `a`},
		{`u"abc"`, STRING, pytypes.String("abc"), ``},
		{`"a\nc"`, STRING, pytypes.String("a\nc"), ``},
		{`r"a\nc"`, STRING, pytypes.String(`a\nc`), ``},
		{`"a\"c"`, STRING, pytypes.String("a\"c"), ``},
		{`"a\\"+`, STRING, pytypes.String("a\\"), `+`},
		{`"a`, eofError, nil, "a"},
		{"\"a\n", eofError, nil, "a\n"},
		{"\"a\\\nb\"c", STRING, pytypes.String(`ab`), `c`},

		{`''a`, STRING, pytypes.String(``), `a`},
		{`U'abc'`, STRING, pytypes.String(`abc`), ``},
		{`'a\nc'`, STRING, pytypes.String("a\nc"), ``},
		{`R'a\nc'`, STRING, pytypes.String(`a\nc`), ``},
		{`'a\'c'`, STRING, pytypes.String("a'c"), ``},
		{`'\n`, eofError, nil, `\n`},
		{`'a`, eofError, nil, `a`},
		{"'\\\n\\\npotato\\\nX\\\n'c", STRING, pytypes.String(`potatoX`), `c`},

		{`""""""a`, STRING, pytypes.String(``), `a`},
		{`u"""abc"""`, STRING, pytypes.String(`abc`), ``},
		{`"""a\nc"""`, STRING, pytypes.String("a\nc"), ``},
		{`r"""a\"""c"""`, STRING, pytypes.String(`a\"""c`), ``},
		{`"""a\"""c"""`, STRING, pytypes.String(`a"""c`), ``},
		{`"""a`, eofError, nil, `a`},
		{"\"\"\"a\nb\nc\n\"\"\"\n", STRING, pytypes.String("a\nb\nc\n"), "\n"},
		{"\"\"\"a\nb\nc\na", eofError, nil, "a"},
		{"\"\"\"a\\\nb\"\"\"c", STRING, pytypes.String(`ab`), `c`},

		{`''''''a`, STRING, pytypes.String(``), `a`},
		{`U'''abc'''`, STRING, pytypes.String(`abc`), ``},
		{`'''a\nc'''`, STRING, pytypes.String("a\nc"), ``},
		{`R'''a\nc'''`, STRING, pytypes.String(`a\nc`), ``},
		{`'''a\'''c'''`, STRING, pytypes.String(`a'''c`), ``},
		{`'''a`, eofError, nil, `a`},
		{"'''a\nb\nc\n'''\n", STRING, pytypes.String("a\nb\nc\n"), "\n"},
		{"'''a\nb\nc\na", eofError, nil, "a"},
		{"'''\\\na\\\nb\\\n'''c", STRING, pytypes.String(`ab`), `c`},

		{`b""a`, STRING, pytypes.Bytes{}, "a"},
		{`b'abc'`, STRING, pytypes.Bytes(string(`abc`)), ``},
		{`B"""a\nc"""`, STRING, pytypes.Bytes(string("a\nc")), ``},
		{`B'''a\"c'''`, STRING, pytypes.Bytes(string(`a"c`)), ``},

		{`rb""a`, STRING, pytypes.Bytes{}, "a"},
		{`bR'abc'`, STRING, pytypes.Bytes(string(`abc`)), ``},
		{`BR"""a\nc"""`, STRING, pytypes.Bytes(string(`a\nc`)), ``},
		{`rB'''a\"c'''`, STRING, pytypes.Bytes(string(`a\"c`)), ``},
	} {
		x, err := NewLex(bytes.NewBufferString(test.in), "<string>", "eval")
		if err != nil {
			t.Fatal(err)
		}
		x.refill()
		token, value := x.readString()
		equal := false
		if valueBytes, ok := value.(pytypes.Bytes); ok {
			if testValueBytes, ok := test.value.(pytypes.Bytes); !ok {
				t.Error("Expecting pytypes.Bytes")
			} else {
				equal = bytes.Equal(valueBytes, testValueBytes)
			}
		} else {
			equal = value == test.value
		}

		if token != test.token || !equal || x.line != test.out {
			t.Errorf("readString(%q) got (%q,%T,%#v) remainder %q, expected (%q,%T,%#v) remainder %q", test.in, tokenToString[token], value, value, x.line, tokenToString[test.token], test.value, test.value, test.out)
		}
	}
}
