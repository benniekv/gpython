// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the host adapter for the pegen-generated parser in
// parser_gen.go: it maps the hand-written scanner's tokens to the
// pegenrt.Token stream the generated parser consumes, and provides the
// structural entry point beside Parse.  The goyacc parser stays the build
// path; Parse's behaviour is unchanged.

import (
	"bytes"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/py"
)

// ParsePeg parses src with the pegen-generated parser from
// Grammar/python.gram and reports whether the file start rule matched, the
// parser (for its furthest-failure position, rule trace and AltSpan), and
// any scanner or runtime error.
//
// The generated parser builds the ast nodes through the action layer in
// pegen_actions*.go.  It is the competitor to Parse, which is the goyacc
// parser the build uses; the phase 92 performance gate measured it slower
// than goyacc on the corpus, so the build path stayed on goyacc.
func ParsePeg(src []byte) (ok bool, p *PegParser, err error) {
	_, p, ok, err = pegenParseSource(src)
	return ok, p, err
}

// ParsePegAST parses src with the pegen-generated action parser and returns
// the ast.Mod value of the file rule.  When the grammar rejects src without
// an action error it runs CPython's second pass with the invalid_* rules
// enabled and returns a *pegenrt.SyntaxError carrying the specific message
// and range, or the generic "invalid syntax" fallback located at the token
// the first pass stopped at.  It exists for the comparator of phase 90 and
// the error comparator of phase 91; the phase 92 gate measured it slower
// than goyacc, so it does not replace Parse and the build path stays on
// goyacc.
func ParsePegAST(src []byte) (mod ast.Mod, p *PegParser, ok bool, err error) {
	v, p, ok, err := pegenParseSource(src)
	if err != nil {
		if p != nil {
			if override := unclosedParenError(p, err, src); override != nil {
				return nil, p, false, override
			}
		}
		return nil, p, false, finalizePegError(err, src)
	}
	if ok {
		mod, _ = v.(ast.Mod)
		return mod, p, ok, nil
	}
	// First pass failed without an error.  CPython saves the last filled
	// token, resets the parser with the invalid_* rules enabled and parses
	// again; a rule that matches raises its specific error, otherwise the
	// generic error is located at the saved token.
	lastToken, hasLast := p.ErrorToken(false)
	if !p.CanSpeculate() {
		// A streaming parser has stopped its scanner; rebuild a complete
		// token slice for the error pass.
		toks, serr := scanAllPegTokens(src)
		if serr != nil {
			return nil, p, false, finalizePegError(serr, src)
		}
		p = NewPegParser(toks)
	}
	p.Parser.SetSource(src)
	p.Parser.ResetForErrorPass()
	p.Parse()
	if perr := p.Err(); perr != nil {
		if override := unclosedParenError(p, perr, src); override != nil {
			return nil, p, false, override
		}
		return nil, p, false, finalizePegError(perr, src)
	}
	gerr := genericPegError(p, lastToken, hasLast, src)
	if se, ok := gerr.(*pegenrt.SyntaxError); ok {
		if override := unclosedParenError(p, se, src); override != nil {
			return nil, p, false, override
		}
	}
	return nil, p, false, gerr
}

// unclosedParenError is _PyPegen_tokenize_full_source_to_check_for_errors:
// it overrides a parser SyntaxError with "'(' was never closed" when a
// bracket opened on an earlier line is still open at the end of the input.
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
	if se.Line <= start.Line {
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
	sc := NewScanner(bytes.NewReader(src), "<pegen>", py.ExecMode)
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
			Kind: pegenTokenKind(tok),
			Text: sc.Text(),
			Line: line,
			Col:  pos.ColOffset + 1,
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
	}
	if _, ok := keywords[tok.String()]; ok {
		return "NAME"
	}
	if _, ok := softKeywords[tok.String()]; ok {
		return "NAME"
	}
	return "OP"
}
