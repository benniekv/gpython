// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegenrt

// This file is the runtime half of Parser/pegen_errors.c: the source
// positions of tokens, the error-token selection the RAISE_* macros use,
// the node-end table error ranges need, the two-pass error state reset and
// the byte-to-character conversion CPython applies when it builds a
// SyntaxError.  The action layer in package parser builds the messages and
// calls these primitives.

import (
	"unicode/utf8"
)

// Position is a source position with a 1-based line and a 0-based byte
// column, the convention of CPython's Token col_offset and gpython's
// ast.Pos ColOffset.
type Position struct {
	// Line is the 1-based line number.
	Line int
	// Col is the 0-based byte column.
	Col int
}

// ErrType is the Python exception class an error maps to.
type ErrType int

// The error types a generated parser raises.
const (
	// SyntaxErr maps to SyntaxError.
	SyntaxErr ErrType = iota
	// IndentationErr maps to IndentationError.
	IndentationErr
	// TabErr maps to TabError.
	TabErr
)

// String returns the Python exception name of t.
func (t ErrType) String() string {
	switch t {
	case IndentationErr:
		return "IndentationError"
	case TabErr:
		return "TabError"
	}
	return "SyntaxError"
}

// TokenRange returns the start and end positions of tok, the counterpart of
// a CPython parser Token's col_offset/end_col_offset.  hasEnd is false when
// CPython reports no end position (the INDENT and DEDENT tokens).  The
// ENDMARKER position is the empty line after the input, as CPython's
// tokenizer reports it, when the parser knows its source.
func (p *Parser) TokenRange(tok Token) (start, end Position, hasEnd bool) {
	start = Position{Line: tok.Line, Col: tok.Col - 1}
	if start.Col < 0 {
		start.Col = 0
	}
	switch tok.Kind {
	case "ENDMARKER":
		if p != nil && p.src != nil {
			line := endmarkerLine(p.src)
			start = Position{Line: line, Col: 0}
			return start, start, true
		}
		return start, start, true
	case "INDENT", "DEDENT":
		return start, Position{Line: start.Line, Col: -1}, false
	case "NEWLINE":
		return start, Position{Line: start.Line, Col: start.Col + 1}, true
	}
	line, col := start.Line, start.Col
	text := tok.Text
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			line++
			col = 0
			continue
		}
		col++
	}
	return start, Position{Line: line, Col: col}, true
}

// endmarkerLine returns the line CPython's tokenizer reports for the
// ENDMARKER token: one past the last line, counting the newline CPython's
// file tokenizer appends to input that does not end with one.
func endmarkerLine(src []byte) int {
	if len(src) == 0 {
		return 1
	}
	lines := 1
	for _, b := range src {
		if b == '\n' {
			lines++
		}
	}
	if src[len(src)-1] != '\n' {
		lines++
	}
	return lines
}

// TokenLevel computes the parenthesis/bracket nesting level of token i, the
// counterpart of CPython's Token level field.  It is computed on demand
// because only error actions ask for it.
func (p *Parser) TokenLevel(i int) int {
	if i < 0 || i >= len(p.toks) {
		return 0
	}
	level := 0
	for j := 0; j <= i; j++ {
		tok := p.toks[j]
		if tok.Kind != "OP" {
			continue
		}
		switch tok.Text {
		case ")", "]", "}":
			if level > 0 {
				level--
			}
		case "(", "[", "{":
			level++
		}
	}
	return level
}

// SetSource records the source the parser is reading.  Error construction
// uses it for the ENDMARKER position and Finalize uses it to convert byte
// offsets to the character offsets CPython reports.
func (p *Parser) SetSource(src []byte) {
	p.src = src
}

// Fill returns the number of tokens the parser has read, CPython's p->fill.
func (p *Parser) Fill() int {
	return p.fill
}

// ErrorToken returns the token a RAISE_* macro reports at.  useMark is the
// use_mark argument of _PyPegen_raise_error: false selects the last token
// the parser filled (tokens[fill-1]) and true selects the current token at
// the mark, filling it first when needed.  ok is false when no token has
// been filled yet (CPython reports 0:0 in that case).
func (p *Parser) ErrorToken(useMark bool) (tok Token, ok bool) {
	if useMark {
		p.ensure(p.pos)
		p.noteFill(p.pos)
		return p.Peek(), true
	}
	if p.fill == 0 {
		return Token{}, false
	}
	return p.TokenAt(p.fill - 1), true
}

// SourceLine returns the bytes of the 1-based source line, including its
// newline, with CPython's implicit newline on the last line when the input
// lacks one.
func (p *Parser) SourceLine(lineno int) []byte {
	return sourceLine(p.src, lineno)
}

// EndmarkerErrorPosition returns the location CPython reports for an
// ENDMARKER token error: _PyPegen_raise_error treats its col_offset as -1
// and uses the tokenizer cursor (the byte length of the current line,
// including the newline).
func (p *Parser) EndmarkerErrorPosition(tok Token) Position {
	line := tok.Line
	if line == 0 {
		line = 1
	}
	if p.src != nil {
		return Position{Line: line, Col: len(p.SourceLine(line))}
	}
	col := tok.Col - 1
	if col < 0 {
		col = 0
	}
	return Position{Line: line, Col: col}
}

// CurrentEnd returns the end position of the last token the parser filled,
// the Go approximation of CPython's tokenizer cursor (tok->cur - line_start)
// for RAISE_SYNTAX_ERROR_STARTING_FROM.  The column is the raw 0-based column
// with no +1, because CPython's CURRENT_POS is not adjusted by the
// RAISE_ERROR_KNOWN_LOCATION macro.
func (p *Parser) CurrentEnd() (Position, bool) {
	if p.fill == 0 {
		return Position{}, false
	}
	tok := p.TokenAt(p.fill - 1)
	_, end, hasEnd := p.TokenRange(tok)
	if !hasEnd || end.Col < 0 {
		start, _, _ := p.TokenRange(tok)
		return start, true
	}
	return end, true
}

// NoteNodeEnd records the end position of an AST node built by an action.
// Error ranges ask for a node's end through NodeEnd; a node already recorded
// keeps its first (innermost) end so a parenthesised group does not widen it.
func (p *Parser) NoteNodeEnd(node any, end Position) {
	if node == nil || end.Line == 0 {
		return
	}
	if _, exists := p.nodeEnds[node]; exists {
		return
	}
	if p.nodeEnds == nil {
		p.nodeEnds = make(map[any]Position)
	}
	p.nodeEnds[node] = end
}

// NodeEnd returns the end position NoteNodeEnd recorded for node.
func (p *Parser) NodeEnd(node any) (Position, bool) {
	if p.nodeEnds == nil {
		return Position{}, false
	}
	end, ok := p.nodeEnds[node]
	return end, ok
}

// AltTokenEnd returns the end position of the alternative's last consumed
// token, as recorded by SetAltSpan.  An empty range reports its start token.
func (p *Parser) AltTokenEnd() (Position, bool) {
	if p.altEnd > p.altStart {
		tok := p.TokenAt(p.altEnd - 1)
		start, end, hasEnd := p.TokenRange(tok)
		if !hasEnd || end.Col < 0 {
			return start, true
		}
		return end, true
	}
	tok := p.TokenAt(p.altStart)
	start, _, _ := p.TokenRange(tok)
	return start, true
}

// ResetForErrorPass resets the parser for CPython's second error pass: the
// cursor returns to the start, the memo table and node-end table are
// cleared, and the invalid_* grammar rules are enabled.  The filled tokens
// and the source stay, as CPython's reset_parser_state_for_error_pass keeps
// its token buffer and tokenizer.
func (p *Parser) ResetForErrorPass() {
	p.pos = 0
	p.memo = nil
	p.nodeEnds = nil
	p.altStart, p.altEnd = 0, 0
	p.altSpan = AltSpan{}
	p.invalidRules = true
}

// Finalize converts the raw byte offsets stored in the error to the character
// offsets CPython reports in SyntaxError.offset and SyntaxError.end_offset.
// It mirrors _PyPegen_byte_offset_to_character_offset over the source line;
// calling it twice is a no-op.
func (e *SyntaxError) Finalize(src []byte) {
	if e.finalized {
		return
	}
	e.finalized = true
	if e.Line > 0 {
		line := sourceLine(src, e.Line)
		e.Col = byteOffsetToCharOffset(line, e.Col)
	}
	if e.EndCol > 0 {
		endLineNo := e.EndLine
		if endLineNo <= 0 {
			endLineNo = e.Line
		}
		line := sourceLine(src, endLineNo)
		e.EndCol = byteOffsetToCharOffset(line, e.EndCol)
	}
}

// sourceLine returns the bytes of the 1-based line in src, including its
// newline.  CPython's file tokenizer appends a newline to input that does not
// end with one, so the last line gets one; a line past the input returns nil.
func sourceLine(src []byte, lineno int) []byte {
	if lineno <= 0 {
		return nil
	}
	line := 1
	start := 0
	for i := 0; i < len(src); i++ {
		if line == lineno {
			if src[i] == '\n' {
				return src[start : i+1]
			}
			continue
		}
		if src[i] == '\n' {
			line++
			start = i + 1
		}
	}
	if line == lineno {
		if start < len(src) {
			// CPython appends a newline to file input that lacks one.
			out := make([]byte, len(src)-start+1)
			copy(out, src[start:])
			out[len(out)-1] = '\n'
			return out
		}
		if len(src) == 0 {
			return nil
		}
		return []byte{'\n'}
	}
	return nil
}

// byteOffsetToCharOffset mirrors _PyPegen_byte_offset_to_character_offset:
// it decodes the first col bytes of line (with UTF-8 replacement) and returns
// the character count.  CPython allows col == len(line)+1, which reads the
// terminating NUL as one more character.
func byteOffsetToCharOffset(line []byte, col int) int {
	if col < 0 {
		col = 0
	}
	if col > len(line)+1 {
		col = len(line) + 1
	}
	n := 0
	i := 0
	limit := col
	if limit > len(line) {
		limit = len(line)
	}
	for i < limit {
		r, size := utf8.DecodeRune(line[i:limit])
		if r == utf8.RuneError && size == 1 {
			// Invalid or incomplete byte decodes as one replacement char.
			i++
			n++
			continue
		}
		i += size
		n++
	}
	if col > len(line) {
		// The byte past the line is CPython's NUL terminator, decoded as one
		// character when col == len(line)+1.
		n++
	}
	return n
}
