// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// This file holds the built-in corpus that the tokcmp command
// compares when no file is given.
//
// The corpus covers the token forms that differ between CPython
// versions, so that a scanner change that breaks one version is
// caught even when the rest of the repository is unchanged.

import (
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// scanTokens returns the token text that gpython's scanner produces
// for the given source.
//
// The text is compared, not the token name, because the two tokenizers
// name the same thing differently. CPython calls every operator OP and
// every keyword NAME, and keeps the source text beside it. gpython
// names the token after the source text.
//
// The scan stops at the end of the input. A scanner that does not
// terminate is reported as an error by ScanTokensWithText, so this
// cannot hang.
func scanTokens(src string) []string {
	tokens, texts, err := parser.ScanTokensWithText(src, pytypes.ExecMode)
	if err != nil {
		return []string{"ERR:" + err.Error()}
	}
	out := make([]string, 0, len(tokens))
	for i, tok := range tokens {
		switch tok {
		case parser.TokEOF:
			out = append(out, "EOF")
		case parser.TokNewline:
			out = append(out, "NEWLINE")
		case parser.TokIndent:
			out = append(out, "INDENT")
		case parser.TokDedent:
			out = append(out, "DEDENT")
		case parser.TokIllegal:
			out = append(out, "ERRORTOKEN")
		default:
			out = append(out, texts[i])
		}
	}
	return out
}

// corpus returns the built-in corpus.
func corpus() []source {
	return []source{
		{Name: "empty", Text: ""},
		{Name: "newline only", Text: "\n"},
		{Name: "name", Text: "x"},
		{Name: "name with newline", Text: "x\n"},
		{Name: "two names", Text: "x\ny"},
		{Name: "blank line", Text: "x\n\n"},
		{Name: "comment then name", Text: "# a comment\nx"},
		{Name: "comment only", Text: "# a comment"},
		{Name: "one indent", Text: "if x:\n    y\n"},
		{Name: "two indents", Text: "if x:\n    if y:\n        z\n"},
		{Name: "function", Text: "def f(a, b=1, *args, **kw):\n    return a\n"},
		{Name: "arithmetic", Text: "x = 1 + 2 * 3\n"},
		{Name: "list", Text: "x = [1, 2, 3]\n"},
		{Name: "dict", Text: "x = {1: 2}\n"},
		{Name: "tuple", Text: "x = (1,)\n"},
		{Name: "set", Text: "x = {1, 2}\n"},
		{Name: "class", Text: "class A(B):\n    pass\n"},
		{Name: "with", Text: "with open('f') as f:\n    pass\n"},
		{Name: "for", Text: "for i in range(10):\n    print(i)\n"},
		{Name: "try", Text: "try:\n    pass\nexcept ValueError as e:\n    raise\n"},
		{Name: "while", Text: "while True:\n    break\n"},
		{Name: "lambda", Text: "lambda x: x\n"},
		{Name: "f string", Text: "x = f'{a}{b}'\n"},
		{Name: "bytes", Text: "x = b'bytes'\n"},
		{Name: "raw string", Text: "x = r'raw\\n'\n"},
		{Name: "hex", Text: "x = 0x1f\n"},
		{Name: "underscores in number", Text: "x = 1_000\n"},
		{Name: "float", Text: "x = 1.5e3\n"},
		{Name: "complex", Text: "x = 1j\n"},
		{Name: "conditional", Text: "x = a if b else c\n"},
		{Name: "boolean operators", Text: "x = not a and b or c\n"},
		{Name: "augmented add", Text: "x += 1\n"},
		{Name: "augmented floor divide", Text: "x //= 2\n"},
		{Name: "augmented power", Text: "x **= 2\n"},
		{Name: "augmented matrix", Text: "x @= y\n"},
		{Name: "annotation", Text: "def f() -> int:\n    pass\n"},
		{Name: "async", Text: "async def f():\n    await g()\n"},
		{Name: "match", Text: "match x:\n    case 1:\n        pass\n"},
		{Name: "slice", Text: "x = a[1:2]\n"},
		{Name: "slice with step", Text: "x = a[::2]\n"},
		{Name: "delete", Text: "del x[0]\n"},
		{Name: "global", Text: "global x\n"},
		{Name: "nonlocal", Text: "nonlocal y\n"},
		{Name: "assert", Text: "assert x, 'm'\n"},
		{Name: "import", Text: "import os\nfrom os import path\n"},
		{Name: "starred assignment", Text: "x = *a,\n"},
		{Name: "dict unpacking", Text: "x = {**a, **b}\n"},
		{Name: "call with star args", Text: "print(*args, sep='')\n"},
		{Name: "chained conditional", Text: "x = a if b else c if d else e\n"},
		{Name: "decorator", Text: "@decorator\ndef f():\n    pass\n"},
		{Name: "number with all parts", Text: "x = 1_0.5_0e1_0\n"},
		{Name: "bytes with escape", Text: "x = b'\\x00'\n"},
		{Name: "adjacent strings", Text: "x = 'a' 'b'\n"},
		{Name: "two statements", Text: "x = 1; y = 2\n"},
		{Name: "simple statement on one line", Text: "if x: y = 1\n"},
		{Name: "multiline tuple", Text: "x = (\n  1,\n  2,\n)\n"},
		{Name: "multiline list", Text: "x = [\n  1,\n]\n"},
		{Name: "triple quoted", Text: "s = '''multi\nline'''\n"},
		{Name: "triple quoted double", Text: "s = \"\"\"multi\nline\"\"\"\n"},
		{Name: "line continuation", Text: "s = 'a\\\nb'\n"},
		{Name: "triple quoted then code", Text: "s = '''a\nb\nc'''\nx = 1\n"},
		{Name: "tab indent", Text: "if x:\n\tpass\n"},
		{Name: "escaped quote", Text: "x = 'it\\'s'\n"},
		{Name: "escaped double quote", Text: "x = \"say \\\"hi\\\"\"\n"},
		{Name: "empty triple quoted", Text: "x = '''\n'''\n"},
		{Name: "unterminated triple quoted", Text: "x = '''unterminated\n"},
	}
}
