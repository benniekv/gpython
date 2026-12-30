// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the host adapter for the pegen-generated parser in
// parser_gen.go: it maps the hand-written scanner's tokens to the
// pegenrt.Token stream the generated parser consumes, and provides the
// structural entry point beside Parse.  Parse dispatches to the pegen parser
// for all three compile modes; the goyacc parser remains as ParseGoyacc, the
// oracle the comparators measure against.

import (
	"bytes"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// ParsePeg parses src with the pegen-generated parser from
// Grammar/python.gram and reports whether the file start rule matched, the
// parser (for its furthest-failure position, rule trace and AltSpan), and
// any scanner or runtime error.
//
// The generated parser builds the ast nodes through the action layer in
// pegen_actions*.go.  It is the structural parser Parse dispatches to for the
// file start rule; ParseGoyacc is the goyacc oracle side of the comparators.
func ParsePeg(src []byte) (ok bool, p *PegParser, err error) {
	_, p, ok, err = pegenParseSource(src)
	return ok, p, err
}

// ParsePegAST parses src with the pegen-generated action parser for the exec
// mode (the file start rule) and returns the ast.Mod value.  It is
// ParsePegASTMode with pytypes.ExecMode.
func ParsePegAST(src []byte) (mod ast.Mod, p *PegParser, ok bool, err error) {
	return ParsePegASTMode(src, pytypes.ExecMode)
}

// unclosedParenError is _PyPegen_tokenize_full_source_to_check_for_errors:
// it overrides a parser SyntaxError with "'(' was never closed" when a
// bracket is still open at the end of the input.  An error located at the
// ENDMARKER is the tokenizer reaching EOF with the bracket open, so it is
// overridden even when the bracket is on the same line; a specific error at
// an earlier token wins.
func unclosedParenError(p *PegParser, err error, src []byte) error {
	se, ok := err.(*pegenrt.SyntaxError)
	if !ok {
		return nil
	}
	toks, serr := scanAllPegTokens(src)
	if serr != nil {
		return nil
	}
	type openBracket struct {
		tok pegenrt.Token
		ch  string
	}
	var stack []openBracket
	for _, tok := range toks {
		if tok.Kind != "OP" {
			continue
		}
		switch tok.Text {
		case "(", "[", "{":
			stack = append(stack, openBracket{tok: tok, ch: tok.Text})
		case ")", "]", "}":
			if len(stack) > 0 {
				top := stack[len(stack)-1].ch
				if (top == "(" && tok.Text == ")") ||
					(top == "[" && tok.Text == "]") ||
					(top == "{" && tok.Text == "}") {
					stack = stack[:len(stack)-1]
				}
			}
		}
	}
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	start, _, _ := p.TokenRange(top.tok)
	// An error raised at the ENDMARKER is the tokenizer reaching EOF with
	// the bracket still open; CPython's _Pypegen_tokenizer_error reports it
	// even when the bracket is on the same line.  A specific error at an
	// earlier token (for example the invalid conversion character at a
	// STRING token) wins and is not overridden.
	atEndmarker := false
	if len(toks) > 0 {
		last := toks[len(toks)-1]
		if last.Kind == "ENDMARKER" && (se.Line > last.Line || (se.Line == last.Line && se.Col >= last.Col)) {
			atEndmarker = true
		}
	}
	if !atEndmarker && se.Line <= start.Line {
		return nil
	}
	override := &pegenrt.SyntaxError{
		Type:    pegenrt.SyntaxErr,
		Line:    start.Line,
		Col:     start.Col + 1,
		EndLine: start.Line,
		EndCol:  0,
		Message: "'" + top.ch + "' was never closed",
	}
	override.Finalize(src)
	return override
}

// scanAllPegTokensMode scans src into a complete pegen token slice for mode.
func scanAllPegTokensMode(src []byte, mode pytypes.CompileMode) ([]pegenrt.Token, error) {
	var toks []pegenrt.Token
	if err := scanSourceMode(src, mode, func(tok pegenrt.Token) bool {
		toks = append(toks, tok)
		return true
	}); err != nil {
		return toks, err
	}
	return toks, nil
}

// scanAllPegTokens scans src into a complete pegen token slice.
func scanAllPegTokens(src []byte) ([]pegenrt.Token, error) {
	var toks []pegenrt.Token
	if err := scanSource(src, func(tok pegenrt.Token) bool {
		toks = append(toks, tok)
		return true
	}); err != nil {
		return toks, err
	}
	return toks, nil
}

// finalizePegError converts a parser error to the CPython SyntaxError
// coordinates and classifies a scanner error as a SyntaxError with the
// scanner's position.
func finalizePegError(err error, src []byte) error {
	switch e := err.(type) {
	case *pegenrt.SyntaxError:
		e.Finalize(src)
		return e
	case *scanError:
		line := e.pos.Lineno
		col := e.pos.ColOffset + 1
		endLine, endCol := line, -1
		if e.rangeSet {
			line = e.pos.Lineno
			col = e.startOffset
			endLine = e.endLine
			if endLine == 0 {
				endLine = line
			}
			endCol = e.endOffset
		}
		return &pegenrt.SyntaxError{
			Type:    e.errType,
			Line:    line,
			Col:     col,
			EndLine: endLine,
			EndCol:  endCol,
			Message: e.msg,
		}
	}
	return err
}

// genericPegError is _Pypegen_set_syntax_error: the error chosen when the
// second pass raised no specific invalid_* error.  An INDENT or DEDENT last
// token is an IndentationError; everything else is "invalid syntax" at the
// last token the first pass filled.
func genericPegError(p *PegParser, lastToken pegenrt.Token, hasLast bool, src []byte) error {
	if !hasLast {
		actRaiseSyntaxError(p.Parser, "error at start before reading any input")
		if se, ok := p.Err().(*pegenrt.SyntaxError); ok {
			se.Finalize(src)
			return se
		}
		return p.Err()
	}
	switch lastToken.Kind {
	case "INDENT":
		actSetError(p.Parser, pegenrt.IndentationErr, lastToken.Line,
			leadingIndentBytes(src, lastToken.Line), lastToken.Line, -1,
			"unexpected indent")
		if se, ok := p.Err().(*pegenrt.SyntaxError); ok {
			se.Finalize(src)
			return se
		}
		return p.Err()
	case "DEDENT":
		actSetError(p.Parser, pegenrt.IndentationErr, lastToken.Line,
			leadingIndentBytes(src, lastToken.Line), lastToken.Line, -1,
			"unexpected unindent")
		if se, ok := p.Err().(*pegenrt.SyntaxError); ok {
			se.Finalize(src)
			return se
		}
		return p.Err()
	}
	actRaiseSyntaxErrorAt(p.Parser, lastToken, "invalid syntax")
	if se, ok := p.Err().(*pegenrt.SyntaxError); ok {
		se.Finalize(src)
		return se
	}
	return p.Err()
}

// leadingIndentBytes returns the number of leading space and tab bytes on
// the 1-based line in src.
func leadingIndentBytes(src []byte, lineno int) int {
	line := 1
	i := 0
	for line < lineno && i < len(src) {
		if src[i] == '\n' {
			line++
		}
		i++
	}
	n := 0
	for i < len(src) && (src[i] == ' ' || src[i] == '	') {
		n++
		i++
	}
	return n
}

// scanSource scans src with the hand-written Scanner and hands every token,
// ending with ENDMARKER, to emit.  It stops early and returns nil when emit
// returns false.  A scanner error is returned directly.  It is the host
// hook the generated parser's slice path, pipeline and batch entry points
// call.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	return scanSourceMode(src, pytypes.ExecMode, emit)
}

// scanSourceMode is scanSource with a compile mode, so single (interactive)
// mode gets its terminating NEWLINE after any DEDENTs.  The pegen eval and
// single entry points use it; the exec path and the structural comparator use
// scanSource.
func scanSourceMode(src []byte, mode pytypes.CompileMode, emit func(pegenrt.Token) bool) error {
	sc := NewScanner(bytes.NewReader(src), "<pegen>", mode)
	for {
		tok, err := sc.Scan()
		if err != nil {
			return err
		}
		pos := sc.TokenPos()
		line := pos.Lineno
		if line == 0 {
			line = 1
		}
		out := pegenrt.Token{
			Kind:         pegenTokenKind(tok),
			Text:         sc.Text(),
			Line:         line,
			Col:          pos.ColOffset + 1,
			Raw:          sc.Raw(),
			Metadata:     sc.Metadata(),
			StringPrefix: sc.StringPrefix(),
		}
		if tok == tokEOF {
			out.Kind = "ENDMARKER"
			out.Text = ""
		}
		if !emit(out) {
			return nil
		}
		if tok == tokEOF {
			return nil
		}
	}
}

// pegenTokenKind maps a hand-written scanner token to the Python token kind
// name the pegen grammar expects.  Keywords are NAME tokens to pegen (the
// runtime matches them by text), operators and punctuation are OP, and the
// scanner's EOF stands for the grammar's ENDMARKER.
func pegenTokenKind(tok Token) string {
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
	case tokEOF, tokEndMarker:
		return "ENDMARKER"
	case tokIllegal:
		return "ERRORTOKEN"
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
	}
	if _, ok := keywords[tok.String()]; ok {
		return "NAME"
	}
	if _, ok := softKeywords[tok.String()]; ok {
		return "NAME"
	}
	return "OP"
}
