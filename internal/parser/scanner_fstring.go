// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file expands an f-string literal in the hand-written scanner into the
// token sequence Grammar/python.gram expects: FSTRING_START, FSTRING_MIDDLE
// pieces, the ordinary tokens of each replacement field (including its braces,
// '!', conversion NAME, ':' and format-spec pieces), and FSTRING_END.  It is
// the scanner counterpart of the goyacc lexer's scanFString, kept in step with
// its token shapes and error texts so the pegen path reaches the same AST.
//
// A t-string prefix is deliberately left to scanString as one STRING token:
// template strings are phase 31 and must never be mistaken for f-strings.

import (
	"bytes"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/py"
)

// isFStringPrefix reports whether prefix is an f-string prefix: an optional r
// or R combined with one f or F.  Bytes, unicode and t-string prefixes answer
// false.
func isFStringPrefix(prefix string) bool {
	hasF := false
	for i := 0; i < len(prefix); i++ {
		switch prefix[i] {
		case 'f', 'F':
			hasF = true
		case 'r', 'R':
		default:
			return false
		}
	}
	return hasF
}

// fsNewline reports whether the current logical position is the line break
// that fill stripped from the end of the previous physical line.
func (s *Scanner) fsNewline() bool {
	return len(s.line) == 0 && s.lineHasNewline && !s.eof
}

// fsSkipNewline consumes the line break at the current position and reads the
// next physical line.  It is called only when fsNewline is true.
func (s *Scanner) fsSkipNewline() {
	if s.lineHasNewline && !s.eof {
		_ = s.fill() // fill records EOF; a false return here is the end of input.
	}
}

// fsErr returns a scanner error at the current position.
func (s *Scanner) fsErr(msg string) error {
	return &scanError{msg: msg, pos: s.pos, filename: s.filename}
}

// fsConsume removes n bytes from the current line and returns them.
func (s *Scanner) fsConsume(n int) string {
	if n > len(s.line) {
		n = len(s.line)
	}
	out := s.line[:n]
	s.cut(n)
	return out
}

// pegenFStringScan is the state of one f-string expansion in the hand-written
// scanner.  It mirrors the goyacc lexer's fstringScan, emitting the pegen
// grammar's tokens rather than the goyacc ones: FSTRING_CONVERSION becomes
// OP '!' plus a NAME token, and the debug '=' prefix is emitted as an
// FSTRING_MIDDLE before the replacement field's '{'.
type pegenFStringScan struct {
	s         *Scanner
	quote     string
	multiLine bool
	raw       bool
	startLine int
	toks      []queuedToken
}

// add appends one token to the expansion.
func (f *pegenFStringScan) add(tok Token, text string, pos ast.Pos) {
	f.toks = append(f.toks, queuedToken{tok: tok, text: text, pos: pos})
}

// scanFString scans an f-string whose prefix has not yet been consumed.  On
// success it queues the whole expansion on the scanner and reports whether
// the literal ended at the end of a logical line (so the caller queues the
// line's NEWLINE).
func (s *Scanner) scanFString(prefix string, raw bool, startPos ast.Pos) (bool, error) {
	s.cut(len(prefix))
	quote := ""
	switch {
	case strings.HasPrefix(s.line, `"""`):
		quote = `"""`
	case strings.HasPrefix(s.line, `'''`):
		quote = `'''`
	case strings.HasPrefix(s.line, `"`):
		quote = `"`
	case strings.HasPrefix(s.line, `'`):
		quote = `'`
	default:
		return false, s.fsErr("invalid string prefix")
	}
	s.cut(len(quote))
	f := &pegenFStringScan{
		s:         s,
		quote:     quote,
		multiLine: len(quote) == 3,
		raw:       raw,
		startLine: startPos.Lineno,
	}
	f.add(tokFstringStart, prefix+quote, startPos)
	if err := f.scanBody(); err != nil {
		return false, err
	}
	s.pending = append(s.pending, f.toks...)
	endOfLine := len(s.line) == 0 && s.bracketDepth == 0
	if endOfLine {
		s.queueAt(tokNewline, "", s.pos)
	}
	return endOfLine, nil
}

// unterminatedMsg is CPython 3.15's message for an f-string that reaches EOF
// or the end of a single-quoted line before its closing quote.
func (f *pegenFStringScan) unterminatedMsg() string {
	kind := "f-string"
	if f.multiLine {
		kind = "triple-quoted f-string"
	}
	return "unterminated " + kind + " literal (detected at line " + itoa(f.startLine) + ")"
}

// itoa formats a small non-negative integer.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// flushLiteral decodes and emits an accumulated literal piece as one
// FSTRING_MIDDLE token at the end of the expansion being built.
func (f *pegenFStringScan) flushLiteral(lit *bytes.Buffer, pos ast.Pos) error {
	return f.flushLiteralInto(&f.toks, lit, pos)
}

// flushLiteralInto decodes an accumulated literal piece and appends it as one
// FSTRING_MIDDLE token to dst.  The text is already brace-collapsed by the
// caller; escapes are decoded only for non-raw f-strings, matching the goyacc
// scanner's flushLiteral.
func (f *pegenFStringScan) flushLiteralInto(dst *[]queuedToken, lit *bytes.Buffer, pos ast.Pos) error {
	if lit.Len() == 0 {
		return nil
	}
	text := lit.String()
	lit.Reset()
	if f.raw {
		*dst = append(*dst, queuedToken{tok: tokFstringMiddle, text: text, pos: pos})
		return nil
	}
	buf := bytes.NewBufferString(text)
	// An odd trailing backslash is kept as a literal backslash, as goyacc's
	// flushLiteral does for CPython's SyntaxWarning case.
	odd := 0
	for i := len(text) - 1; i >= 0 && text[i] == '\\'; i-- {
		odd++
	}
	if odd%2 == 1 {
		buf.WriteByte('\\')
	}
	out, err := DecodeEscape(buf, false)
	if err != nil {
		return f.s.fsErr("Decode error: " + err.Error())
	}
	*dst = append(*dst, queuedToken{tok: tokFstringMiddle, text: out.String(), pos: pos})
	return nil
}

// flushSpecLiteralInto appends one format-spec literal piece as an
// FSTRING_MIDDLE token whose text is left for the format-spec action to
// decode, as CPython's tokenizer does.  A raw f-string doubles its backslashes
// so the action's DecodeEscape restores the raw text unchanged.
func (f *pegenFStringScan) flushSpecLiteralInto(dst *[]queuedToken, lit *bytes.Buffer, pos ast.Pos) error {
	if lit.Len() == 0 {
		return nil
	}
	text := lit.String()
	lit.Reset()
	if f.raw {
		var sb strings.Builder
		for i := 0; i < len(text); i++ {
			if text[i] == '\\' {
				sb.WriteByte('\\')
			}
			sb.WriteByte(text[i])
		}
		text = sb.String()
	}
	*dst = append(*dst, queuedToken{tok: tokFstringMiddle, text: text, pos: pos})
	return nil
}

// scanBody scans the literal text of an f-string until its closing quote,
// expanding replacement fields and doubled-brace escapes.
func (f *pegenFStringScan) scanBody() error {
	s := f.s
	var lit bytes.Buffer
	litPos := s.pos
	for {
		if len(s.line) == 0 {
			if s.fsNewline() {
				if !f.multiLine {
					return s.fsErr(f.unterminatedMsg())
				}
				lit.WriteByte('\n')
				s.fsSkipNewline()
				continue
			}
			return s.fsErr(f.unterminatedMsg())
		}
		if strings.HasPrefix(s.line, f.quote) {
			if err := f.flushLiteral(&lit, litPos); err != nil {
				return err
			}
			pos := s.pos
			s.cut(len(f.quote))
			f.add(tokFstringEnd, f.quote, pos)
			return nil
		}
		c := s.line[0]
		if c == '\\' {
			lit.WriteByte('\\')
			s.cut(1)
			if len(s.line) == 0 {
				if s.fsNewline() {
					// Backslash-newline line continuation: drop both.
					lit.Truncate(lit.Len() - 1)
					s.fsSkipNewline()
					continue
				}
				return s.fsErr(f.unterminatedMsg())
			}
			nc := s.line[0]
			if !f.raw && nc == 'N' && len(s.line) >= 2 && s.line[1] == '{' {
				// \N{NAME} is one escape; keep its braces out of the
				// replacement-field scanner.
				lit.WriteByte('N')
				s.cut(1)
				lit.WriteByte('{')
				s.cut(1)
				for {
					if len(s.line) == 0 {
						if s.fsNewline() {
							lit.WriteByte('\n')
							s.fsSkipNewline()
							continue
						}
						return s.fsErr(f.unterminatedMsg())
					}
					b := s.line[0]
					lit.WriteByte(b)
					s.cut(1)
					if b == '}' {
						break
					}
				}
				continue
			}
			if nc == '{' || nc == '}' {
				// A backslash never escapes a brace in an f-string; the
				// brace is still a field delimiter.
				continue
			}
			lit.WriteByte(nc)
			s.cut(1)
			continue
		}
		if c == '{' {
			if len(s.line) >= 2 && s.line[1] == '{' {
				lit.WriteByte('{')
				s.cut(2)
				continue
			}
			if err := f.flushLiteral(&lit, litPos); err != nil {
				return err
			}
			fieldPos := s.pos
			s.cut(1)
			field, err := f.parseField(fieldPos)
			if err != nil {
				return err
			}
			f.toks = append(f.toks, field...)
			litPos = s.pos
			continue
		}
		if c == '}' {
			if len(s.line) >= 2 && s.line[1] == '}' {
				lit.WriteByte('}')
				s.cut(2)
				continue
			}
			return s.fsErr("f-string: single '}' is not allowed")
		}
		lit.WriteByte(c)
		s.cut(1)
	}
}

// parseField scans one replacement field after its '{' has been consumed.
// It returns the field's token sequence, with a leading FSTRING_MIDDLE token
// for the 3.8 debug '=' form when present.
func (f *pegenFStringScan) parseField(fieldPos ast.Pos) ([]queuedToken, error) {
	s := f.s
	exprPos := s.pos
	var expr bytes.Buffer
	depth := 0
	debug := false
	debugPos := ast.Pos{}
	var suffix strings.Builder
	delimiter := byte(0)

collect:
	for {
		if len(s.line) == 0 {
			if s.fsNewline() {
				if !f.multiLine {
					return nil, s.fsErr("f-string: expecting '}'")
				}
				expr.WriteByte('\n')
				s.fsSkipNewline()
				continue
			}
			return nil, s.fsErr("f-string: expecting '}'")
		}
		c := s.line[0]
		if c == '\'' || c == '"' {
			if err := f.copyExprString(&expr); err != nil {
				return nil, err
			}
			continue
		}
		if c == '#' {
			for {
				if len(s.line) == 0 {
					if s.fsNewline() {
						expr.WriteByte('\n')
						s.fsSkipNewline()
						break
					}
					break
				}
				b := s.line[0]
				expr.WriteByte(b)
				s.cut(1)
				if b == '\n' {
					break
				}
			}
			continue
		}
		if c == '\\' {
			expr.WriteByte(c)
			s.cut(1)
			if len(s.line) == 0 {
				if s.fsNewline() {
					expr.WriteByte('\n')
					s.fsSkipNewline()
					continue
				}
				return nil, s.fsErr("f-string: expecting '}'")
			}
			expr.WriteByte(s.line[0])
			s.cut(1)
			continue
		}
		if depth == 0 {
			switch c {
			case '}':
				delimiter = '}'
				break collect
			case ':':
				delimiter = ':'
				break collect
			case '!':
				if len(s.line) >= 2 && s.line[1] == '=' {
					expr.WriteString(s.fsConsume(2))
					continue
				}
				delimiter = '!'
				break collect
			case '=':
				if len(s.line) >= 2 && s.line[1] == '=' {
					expr.WriteString(s.fsConsume(2))
					continue
				}
				prev := byte(0)
				if expr.Len() > 0 {
					b := expr.Bytes()
					prev = b[len(b)-1]
				}
				if strings.ContainsRune("=!<>:+-*/%&|^@", rune(prev)) {
					expr.WriteByte(c)
					s.cut(1)
					continue
				}
				debug = true
				debugPos = s.pos
				s.cut(1)
				for {
					if len(s.line) == 0 {
						if s.fsNewline() {
							suffix.WriteByte('\n')
							s.fsSkipNewline()
							continue
						}
						break
					}
					b := s.line[0]
					if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
						suffix.WriteByte(b)
						s.cut(1)
					} else {
						break
					}
				}
				continue
			}
		}
		switch c {
		case '(', '[', '{':
			depth++
			expr.WriteByte(c)
			s.cut(1)
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
			expr.WriteByte(c)
			s.cut(1)
		default:
			expr.WriteByte(c)
			s.cut(1)
		}
	}

	exprText := expr.String()
	trimmed := strings.TrimSpace(exprText)
	if trimmed == "" {
		return nil, s.fsErr("f-string: valid expression required before '" + string(delimiter) + "'")
	}
	if strings.HasPrefix(trimmed, "lambda") &&
		(len(trimmed) == len("lambda") || !isIdentifierChar(rune(trimmed[len("lambda")]))) {
		return nil, s.fsErr("f-string: lambda expressions are not allowed without parentheses")
	}

	field := []queuedToken{{tok: tokLBrace, text: "{", pos: fieldPos}}
	exprToks, err := f.tokenizeFieldExpr(exprText, exprPos)
	if err != nil {
		return nil, err
	}
	field = append(field, exprToks...)
	if debug {
		field = append(field, queuedToken{tok: tokAssign, text: "=", pos: debugPos})
	}

	switch delimiter {
	case '}':
		pos := s.pos
		s.cut(1)
		field = append(field, queuedToken{tok: tokRBrace, text: "}", pos: pos})
	case ':':
		pos := s.pos
		s.cut(1)
		field = append(field, queuedToken{tok: tokColon, text: ":", pos: pos})
		spec, err := f.scanSpec()
		if err != nil {
			return nil, err
		}
		field = append(field, spec...)
	case '!':
		bangPos := s.pos
		s.cut(1)
		if len(s.line) == 0 {
			if s.fsNewline() {
				return nil, s.fsErr("f-string: missing conversion character")
			}
			return nil, s.fsErr("f-string: expecting '}'")
		}
		ch := s.line[0]
		if ch == '}' {
			return nil, s.fsErr("f-string: missing conversion character")
		}
		if ch == ' ' || ch == '\t' {
			return nil, s.fsErr("f-string: conversion type must come right after the exclamation mark")
		}
		if ch != 's' && ch != 'r' && ch != 'a' {
			return nil, s.fsErr("f-string: invalid conversion character '" + string(ch) + "': expected 's', 'r', or 'a'")
		}
		s.cut(1)
		field = append(field,
			queuedToken{tok: tokBang, text: "!", pos: bangPos},
			queuedToken{tok: tokName, text: string(ch), pos: bangPos})
		for {
			if len(s.line) == 0 {
				if s.fsNewline() {
					return nil, s.fsErr("f-string: expecting '}'")
				}
				return nil, s.fsErr("f-string: expecting '}'")
			}
			if s.line[0] == ' ' || s.line[0] == '\t' {
				s.cut(1)
				continue
			}
			break
		}
		switch s.line[0] {
		case '}':
			pos := s.pos
			s.cut(1)
			field = append(field, queuedToken{tok: tokRBrace, text: "}", pos: pos})
		case ':':
			pos := s.pos
			s.cut(1)
			field = append(field, queuedToken{tok: tokColon, text: ":", pos: pos})
			spec, err := f.scanSpec()
			if err != nil {
				return nil, err
			}
			field = append(field, spec...)
		default:
			return nil, s.fsErr("f-string: expecting ':' or '}'")
		}
	}

	if debug {
		prefix := exprText + "=" + suffix.String()
		return append([]queuedToken{{tok: tokFstringMiddle, text: prefix, pos: fieldPos}}, field...), nil
	}
	return field, nil
}

// scanSpec scans an f-string format specification after its ':' has been
// consumed, ending at and consuming the field's closing '}'.
func (f *pegenFStringScan) scanSpec() ([]queuedToken, error) {
	s := f.s
	var out []queuedToken
	var lit bytes.Buffer
	litPos := s.pos
	for {
		if len(s.line) == 0 {
			if s.fsNewline() {
				if !f.multiLine {
					return nil, s.fsErr("f-string: expecting '}'")
				}
				lit.WriteByte('\n')
				s.fsSkipNewline()
				continue
			}
			return nil, s.fsErr("f-string: expecting '}'")
		}
		c := s.line[0]
		if c == '}' {
			if len(s.line) >= 2 && s.line[1] == '}' {
				lit.WriteByte('}')
				s.cut(2)
				continue
			}
			if err := f.flushSpecLiteralInto(&out, &lit, litPos); err != nil {
				return nil, err
			}
			pos := s.pos
			s.cut(1)
			out = append(out, queuedToken{tok: tokRBrace, text: "}", pos: pos})
			return out, nil
		}
		if c == '{' {
			if len(s.line) >= 2 && s.line[1] == '{' {
				lit.WriteByte('{')
				s.cut(2)
				continue
			}
			if err := f.flushSpecLiteralInto(&out, &lit, litPos); err != nil {
				return nil, err
			}
			fieldPos := s.pos
			s.cut(1)
			nested, err := f.parseField(fieldPos)
			if err != nil {
				return nil, err
			}
			out = append(out, nested...)
			litPos = s.pos
			continue
		}
		if c == '\\' {
			lit.WriteByte('\\')
			s.cut(1)
			if len(s.line) == 0 {
				if s.fsNewline() {
					lit.Truncate(lit.Len() - 1)
					s.fsSkipNewline()
					continue
				}
				return nil, s.fsErr("f-string: expecting '}'")
			}
			nc := s.line[0]
			if !f.raw && nc == 'N' && len(s.line) >= 2 && s.line[1] == '{' {
				lit.WriteByte('N')
				s.cut(1)
				lit.WriteByte('{')
				s.cut(1)
				for {
					if len(s.line) == 0 {
						if s.fsNewline() {
							lit.WriteByte('\n')
							s.fsSkipNewline()
							continue
						}
						return nil, s.fsErr("f-string: expecting '}'")
					}
					b := s.line[0]
					lit.WriteByte(b)
					s.cut(1)
					if b == '}' {
						break
					}
				}
				continue
			}
			lit.WriteByte(nc)
			s.cut(1)
			continue
		}
		lit.WriteByte(c)
		s.cut(1)
	}
}

// copyExprString copies one string literal nested inside a replacement-field
// expression into buf, so braces and colons inside it do not end the field.
func (f *pegenFStringScan) copyExprString(buf *bytes.Buffer) error {
	s := f.s
	q := s.line[0]
	delim := string(q)
	if len(s.line) >= 3 && s.line[1] == q && s.line[2] == q {
		delim = strings.Repeat(string(q), 3)
	}
	buf.WriteString(s.fsConsume(len(delim)))
	for {
		if len(s.line) == 0 {
			if s.fsNewline() {
				if !f.multiLine && len(delim) == 1 {
					return s.fsErr("f-string: expecting '}'")
				}
				buf.WriteByte('\n')
				s.fsSkipNewline()
				continue
			}
			return s.fsErr("f-string: expecting '}'")
		}
		if strings.HasPrefix(s.line, delim) {
			buf.WriteString(s.fsConsume(len(delim)))
			return nil
		}
		c := s.line[0]
		buf.WriteByte(c)
		s.cut(1)
		if c == '\\' {
			if len(s.line) == 0 {
				if s.fsNewline() {
					buf.WriteByte('\n')
					s.fsSkipNewline()
					continue
				}
				return s.fsErr("f-string: expecting '}'")
			}
			buf.WriteByte(s.line[0])
			s.cut(1)
		}
	}
}

// tokenizeFieldExpr lexes the collected expression text with a nested Scanner
// and shifts every token's position into the source coordinates of exprPos.
// Synthetic framing tokens are dropped, mirroring the goyacc scanner's
// appendExprTokens.
func (f *pegenFStringScan) tokenizeFieldExpr(src string, basePos ast.Pos) ([]queuedToken, error) {
	sub := NewScanner(strings.NewReader(src), f.s.filename, py.EvalMode)
	var out []queuedToken
	for {
		tok, err := sub.Scan()
		if err != nil {
			if se, ok := err.(*scanError); ok {
				pos := shiftSubPos(se.pos, basePos)
				se.pos = pos
				se.msg = "f-string: " + se.msg
				se.filename = f.s.filename
			}
			return nil, err
		}
		if tok == tokEOF {
			return out, nil
		}
		text := sub.Text()
		switch tok {
		case tokNewline, tokIndent, tokDedent, tokEndMarker:
			continue
		}
		pos := shiftSubPos(sub.TokenPos(), basePos)
		out = append(out, queuedToken{tok: tok, text: text, pos: pos})
	}
}

// shiftSubPos maps a position in a nested expression scanner to a position in
// the enclosing source: the base offset applies to the first line only, and
// later lines keep the column the nested scanner read from the copied source.
func shiftSubPos(p ast.Pos, base ast.Pos) ast.Pos {
	line := p.Lineno
	if line == 0 {
		line = 1
	}
	out := ast.Pos{Lineno: base.Lineno + line - 1, ColOffset: p.ColOffset}
	if line == 1 {
		out.ColOffset += base.ColOffset
	}
	return out
}
